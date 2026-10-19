package worker

import (
	"context"
	"strings"
	"time"

	"fmt"
	"recova/internal/application/ports"
	"recova/internal/domain/ledger"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlement"
	"recova/internal/domain/settlementops"
	"recova/internal/infra/outbox"
)

type SettlementReconciler struct {
	ops         settlementops.Repository
	settlements settlement.Repository
	merchants   merchant.Repository
	payins      *ports.Registry
	payouts     *ports.PayoutRegistry
	secrets     ports.SecretBox
	ledger      ledger.Repository
	notifier    outbox.Notifier
	interval    time.Duration
}

func NewSettlementReconciler(ops settlementops.Repository, settlements settlement.Repository, merchants merchant.Repository, payins *ports.Registry, payouts *ports.PayoutRegistry, secrets ports.SecretBox, entries ledger.Repository, notifier outbox.Notifier) *SettlementReconciler {
	return &SettlementReconciler{ops: ops, settlements: settlements, merchants: merchants, payins: payins, payouts: payouts, secrets: secrets, ledger: entries, notifier: notifier, interval: 30 * time.Second}
}

func (w *SettlementReconciler) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.reconcile(ctx)
		}
	}
}

func (w *SettlementReconciler) reconcile(ctx context.Context) {
	items, err := w.ops.ListUnresolvedSettlements(ctx, 50)
	if err != nil {
		return
	}
	for _, item := range items {
		if ctx.Err() != nil {
			return
		}
		w.reconcileOne(ctx, item)
	}
}

func (w *SettlementReconciler) reconcileOne(ctx context.Context, item *settlement.Settlement) {
	missingWebhook := time.Since(item.CreatedAt) >= 5*time.Minute
	mg, err := w.merchants.GetGateway(ctx, item.MerchantID, item.Provider)
	if err != nil {
		if missingWebhook {
			w.alertMissingWebhook(ctx, item, "Recova could not check the provider status.")
		}
		return
	}
	secret, err := w.secrets.Decrypt(mg.SecretKey)
	if err != nil {
		if missingWebhook {
			w.alertMissingWebhook(ctx, item, "Recova could not check the provider status.")
		}
		return
	}
	req := ports.VerifyRequest{Reference: item.ProviderReference, SecretKey: secret}
	var result *ports.VerificationResult
	started := time.Now()
	if item.Direction == settlement.DirectionPayout {
		gw, ok := w.payouts.Get(item.Provider)
		if !ok {
			if missingWebhook {
				w.alertMissingWebhook(ctx, item, "Recova could not check the provider status.")
			}
			return
		}
		result, err = gw.VerifyPayout(ctx, req)
	} else {
		gw, ok := w.payins.Get(item.Provider)
		if !ok {
			if missingWebhook {
				w.alertMissingWebhook(ctx, item, "Recova could not check the provider status.")
			}
			return
		}
		result, err = gw.VerifyTransaction(ctx, req)
	}
	if err != nil || result == nil {
		if err == nil {
			err = fmt.Errorf("provider returned an empty verification result")
		}
		w.recordProviderHealth(ctx, item.MerchantID, item.Provider, time.Since(started), err)
		if missingWebhook {
			w.alertMissingWebhook(ctx, item, "The provider status check failed; Recova will continue retrying.")
		}
		return
	}
	w.recordProviderHealth(ctx, item.MerchantID, item.Provider, time.Since(started), nil)
	next := item.Status
	switch result.Status {
	case ports.GwStatusSuccess:
		next = settlement.StatusSuccessful
	case ports.GwStatusFailed:
		next = settlement.StatusFailed
	case ports.GwStatusReversed:
		next = settlement.StatusReversed
	case ports.GwStatusRefunded:
		next = settlement.StatusRefunded
	}
	if missingWebhook {
		statusText := string(next)
		if result.Status == ports.GwStatusPending {
			statusText = "still pending"
		}
		w.alertMissingWebhook(ctx, item, "Recova checked the provider directly; the current status is "+statusText+".")
	}
	if next == item.Status {
		return
	}
	if err = w.settlements.UpdateStatus(ctx, item.ID, item.Status, next, result.FailureCode, result.FailureMessage, result.Raw); err != nil {
		return
	}
	actual := result.AmountMinor
	if actual <= 0 {
		actual = item.Amount.AmountMinor()
	}
	_ = w.ops.RecordSettlementOutcome(ctx, item.ID, actual, result.FeeMinor, string(next))
	direction := "credit"
	if item.Direction == settlement.DirectionPayout {
		direction = "debit"
	}
	entryType := "completed"
	switch next {
	case settlement.StatusFailed:
		entryType = "failed"
	case settlement.StatusReversed:
		entryType = "reversal"
		if direction == "credit" {
			direction = "debit"
		} else {
			direction = "credit"
		}
	case settlement.StatusRefunded:
		entryType = "refund"
		if direction == "credit" {
			direction = "debit"
		} else {
			direction = "credit"
		}
	}
	if w.ledger != nil {
		_ = w.ledger.Create(ctx, &ledger.Entry{MerchantID: item.MerchantID, SettlementID: item.ID, Provider: item.Provider, EntryType: entryType, Direction: direction, AmountMinor: actual, Currency: string(item.Amount.Currency()), Reference: item.ProviderReference})
		if next == settlement.StatusSuccessful && result.FeeMinor > 0 {
			_ = w.ledger.Create(ctx, &ledger.Entry{MerchantID: item.MerchantID, SettlementID: item.ID, Provider: item.Provider, EntryType: "fee", Direction: "debit", AmountMinor: result.FeeMinor, Currency: string(item.Amount.Currency()), Reference: item.ProviderReference})
		}
	}
	_ = w.ops.AddAuditEvent(ctx, item.MerchantID, item.ID, "reconciliation_worker", "settlement."+string(next), map[string]any{"provider": item.Provider, "reference": item.ProviderReference, "amount_minor": actual, "fee_minor": result.FeeMinor})
	if (next == settlement.StatusFailed || next == settlement.StatusReversed || next == settlement.StatusRefunded) && w.notifier != nil {
		if m, e := w.merchants.GetByID(ctx, item.MerchantID); e == nil && m.Email != "" {
			_ = w.notifier.Publish(ctx, outbox.PublishToQueue{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: fmt.Sprintf("Settlement %s: %s", next, item.ProviderReference)})
		}
	}
}

func (w *SettlementReconciler) alertMissingWebhook(ctx context.Context, item *settlement.Settlement, detail string) {
	if w.ops == nil || w.notifier == nil || w.merchants == nil {
		return
	}
	m, err := w.merchants.GetByID(ctx, item.MerchantID)
	if err != nil || m.Email == "" {
		return
	}
	claimed, err := w.ops.ClaimMissingWebhookAlert(ctx, item.ID)
	if err != nil || !claimed {
		return
	}
	_ = w.ops.AddAuditEvent(ctx, item.MerchantID, item.ID, "webhook_monitor", "settlement.webhook_missing", map[string]any{"provider": item.Provider, "reference": item.ProviderReference, "direction": item.Direction})
	message := fmt.Sprintf("We have not received a provider webhook for your %s %s transaction (%s) after five minutes. %s", item.Direction, item.Amount.String(), item.ProviderReference, detail)
	_ = w.notifier.Publish(ctx, outbox.PublishToQueue{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: message})
}

func (w *SettlementReconciler) recordProviderHealth(ctx context.Context, merchantID, provider string, latency time.Duration, callErr error) {
	if w.ops == nil {
		return
	}
	if isProviderClientError(callErr) {
		callErr = nil
	}
	if err := w.ops.RecordHealth(ctx, merchantID, provider, latency, callErr); err != nil || callErr == nil {
		return
	}
	health, err := w.ops.Health(ctx, merchantID)
	if err != nil {
		return
	}
	for _, status := range health {
		if status.Provider != provider || status.Healthy || status.ConsecutiveFailures != 5 {
			continue
		}
		_ = w.ops.AddAuditEvent(ctx, merchantID, "", "provider_health_monitor", "provider.disabled", map[string]any{"provider": provider, "last_error": status.LastError})
		if w.notifier == nil || w.merchants == nil {
			return
		}
		m, lookupErr := w.merchants.GetByID(ctx, merchantID)
		if lookupErr == nil && m.Email != "" {
			_ = w.notifier.Publish(ctx, outbox.PublishToQueue{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: fmt.Sprintf("%s has been disabled after repeated provider failures. Recova will route new transactions to another healthy provider.", provider)})
		}
		return
	}
}

func isProviderClientError(err error) bool {
	if err == nil {
		return false
	}
	for status := 400; status < 500; status++ {
		if strings.Contains(err.Error(), fmt.Sprintf("returned status %d:", status)) {
			return true
		}
	}
	return false
}
