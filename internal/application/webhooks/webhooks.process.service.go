package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"recova/internal/application/ports"
	recoveryapp "recova/internal/application/recovery"
	"recova/internal/domain/attempt"
	"recova/internal/domain/expected"
	"recova/internal/domain/ledger"
	"recova/internal/domain/merchant"
	"recova/internal/domain/outbox"
	"recova/internal/domain/recovery"
	"recova/internal/domain/settlement"
	"recova/internal/domain/settlementops"
	"recova/internal/domain/transaction"
	"recova/internal/domain/webhook"
	"recova/pkg/money"
	"recova/pkg/utils"
)

type ProcessWebhook struct {
	webhooks      webhook.Repository
	transactions  transaction.Repository
	attempts      attempt.Repository
	outbox        outbox.Repository
	gateways      *ports.Registry
	payouts       *ports.PayoutRegistry
	settlements   settlement.Repository
	schedule      *recoveryapp.ScheduleRecovery
	clock         ports.Clock
	ledger        ledger.Repository
	settlementOps settlementops.Repository
	merchants     merchant.Repository
	notifier      ports.JobNotifier
	expected      expected.Repository
}

func NewProcessWebhook(
	w webhook.Repository,
	tx transaction.Repository,
	a attempt.Repository,
	o outbox.Repository,
	g *ports.Registry,
	pg *ports.PayoutRegistry,
	sr settlement.Repository,
	s *recoveryapp.ScheduleRecovery,
	c ports.Clock,
	l ledger.Repository,
	ops settlementops.Repository,
	merchants merchant.Repository,
	notifier ports.JobNotifier,
	expected expected.Repository,
) *ProcessWebhook {
	return &ProcessWebhook{webhooks: w, transactions: tx, attempts: a, outbox: o, gateways: g, payouts: pg, settlements: sr, schedule: s, clock: c, ledger: l, settlementOps: ops, merchants: merchants, notifier: notifier, expected: expected}
}

func (uc *ProcessWebhook) Execute(ctx context.Context, eventID string) error {
	ev, err := uc.webhooks.GetByID(ctx, eventID)
	if err != nil {
		return err
	}
	if ev.ProcessedAt != nil {
		return nil
	}

	gw, ok := uc.gateways.Get(ev.Provider)
	if !ok {
		_ = uc.webhooks.MarkProcessed(ctx, eventID)
		return nil
	}

	env, err := gw.ParseWebhook(ev.Payload)
	if err != nil {
		_ = uc.webhooks.MarkProcessed(ctx, eventID)
		return err
	}
	if uc.expected != nil && env.Reference != "" {
		if _, err := uc.expected.Match(ctx, ev.MerchantID, ev.Provider, env.Reference, ev.ID); err != nil {
			log.Printf("expected payment match failed: merchant=%s ref=%s error=%v", ev.MerchantID, env.Reference, err)
		}
	}
	item, lookupErr := uc.settlements.GetByProviderReference(ctx, ev.MerchantID, ev.Provider, env.Reference)
	if lookupErr == nil {
		return uc.processSettlement(ctx, ev.ID, item, env)
	}
	if errors.Is(lookupErr, settlement.ErrNotFound) {
		if err := uc.recordObservedEvent(ctx, ev, env); err != nil {
			return err
		}
		if err := uc.webhooks.MarkProcessed(ctx, eventID); err != nil {
			return err
		}
		if ev.SignatureValid && (env.Status == ports.GwStatusFailed || env.Status == ports.GwStatusReversed || env.Status == ports.GwStatusRefunded) {
			uc.alert(ctx, ev.MerchantID, "Provider activity needs attention", fmt.Sprintf("%s event %s for reference %s has status %s", ev.Provider, env.EventType, env.Reference, env.Status))
		}
		return nil
	}
	return lookupErr
}

func (uc *ProcessWebhook) recordObservedEvent(ctx context.Context, ev *webhook.Event, env *ports.WebhookEnvelope) error {
	if env.Direction == "" || env.Direction == "unknown" {
		env.Direction = inferDirection(env.EventType)
	}
	if uc.ledger == nil || env.Direction != "credit" && env.Direction != "debit" {
		return nil
	}
	entryType := "pending"
	switch env.Status {
	case ports.GwStatusSuccess:
		entryType = "completed"
	case ports.GwStatusFailed:
		entryType = "failed"
	case ports.GwStatusReversed:
		entryType = "reversal"
	case ports.GwStatusRefunded:
		entryType = "refund"
	}
	metadata, err := json.Marshal(map[string]any{
		"provider_event_id":       ev.ProviderEventID,
		"event_type":              env.EventType,
		"provider_reference":      env.Reference,
		"provider_transaction_id": env.ProviderTransactionID,
		"signature_valid":         ev.SignatureValid,
		"failure_code":            env.FailureCode,
		"failure_message":         env.FailureMessage,
		"provider_data":           env.ProviderData,
	})
	if err != nil {
		return err
	}
	if err := uc.ledger.Create(ctx, &ledger.Entry{
		MerchantID: ev.MerchantID, Provider: ev.Provider, EntryType: entryType,
		Direction: env.Direction, AmountMinor: env.AmountMinor, Currency: env.Currency,
		Reference: ev.ProviderEventID, Metadata: metadata,
	}); err != nil {
		return fmt.Errorf("record provider event in ledger: %w", err)
	}
	if env.Status == ports.GwStatusSuccess && env.FeeMinor > 0 {
		if err := uc.ledger.Create(ctx, &ledger.Entry{
			MerchantID: ev.MerchantID, Provider: ev.Provider, EntryType: "fee", Direction: "debit",
			AmountMinor: env.FeeMinor, Currency: env.Currency, Reference: ev.ProviderEventID + ":fee", Metadata: metadata,
		}); err != nil {
			return fmt.Errorf("record provider fee in ledger: %w", err)
		}
	}
	return nil
}

func isPayoutEvent(eventType string) bool {
	e := strings.ToLower(eventType)
	return strings.Contains(e, "transfer") || strings.Contains(e, "payout") || strings.Contains(e, "disbursement")
}

func (uc *ProcessWebhook) processPayout(ctx context.Context, ev *webhook.Event) error {
	gw, ok := uc.payouts.Get(ev.Provider)
	if !ok {
		_ = uc.webhooks.MarkProcessed(ctx, ev.ID)
		return nil
	}
	env, err := gw.ParsePayoutWebhook(ev.Payload)
	if err != nil {
		_ = uc.webhooks.MarkProcessed(ctx, ev.ID)
		return err
	}
	item, err := uc.settlements.GetByProviderReference(ctx, ev.MerchantID, ev.Provider, env.Reference)
	if err != nil {
		_ = uc.webhooks.MarkProcessed(ctx, ev.ID)
		return err
	}
	return uc.processSettlement(ctx, ev.ID, item, &ports.WebhookEnvelope{EventID: env.EventID, EventType: env.EventType, Reference: env.Reference, Status: env.Status, AmountMinor: env.AmountMinor, FeeMinor: env.FeeMinor, FailureCode: env.FailureCode, FailureMessage: env.FailureMessage, Raw: env.Raw})
}

func (uc *ProcessWebhook) processSettlement(ctx context.Context, eventID string, item *settlement.Settlement, env *ports.WebhookEnvelope) error {
	if uc.settlementOps != nil {
		if err := uc.settlementOps.MarkSettlementWebhookReceived(ctx, item.ID); err != nil {
			return err
		}
	}
	next := settlement.StatusPending
	if strings.Contains(strings.ToLower(env.EventType), "refund") || env.Status == ports.GwStatusRefunded {
		next = settlement.StatusRefunded
	} else if env.Status == ports.GwStatusReversed || strings.Contains(strings.ToLower(env.EventType), "reversed") {
		next = settlement.StatusReversed
	}
	switch env.Status {
	case ports.GwStatusSuccess:
		if next == settlement.StatusPending {
			next = settlement.StatusSuccessful
		}
	case ports.GwStatusFailed:
		if next == settlement.StatusPending {
			next = settlement.StatusFailed
		}
	}
	changed := item.Status != next
	if item.Status == settlement.StatusSuccessful && next != settlement.StatusReversed && next != settlement.StatusRefunded {
		next = item.Status
		changed = false
	}
	if (item.Status == settlement.StatusReversed || item.Status == settlement.StatusRefunded) && next != item.Status {
		next = item.Status
		changed = false
	}
	if changed {
		if err := uc.settlements.UpdateStatus(ctx, item.ID, item.Status, next, env.FailureCode, env.FailureMessage, env.Raw); err != nil {
			return err
		}
	}
	actual := env.AmountMinor
	if actual <= 0 {
		actual = item.Amount.AmountMinor()
	}
	if uc.settlementOps != nil && changed {
		if err := uc.settlementOps.RecordSettlementOutcome(ctx, item.ID, actual, env.FeeMinor, string(next)); err != nil {
			return err
		}
	}
	if uc.ledger != nil {
		entryType, direction := "", "credit"
		if item.Direction == settlement.DirectionPayout {
			direction = "debit"
		}
		switch next {
		case settlement.StatusSuccessful:
			entryType = "completed"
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
		if entryType != "" {
			if err := uc.ledger.Create(ctx, &ledger.Entry{MerchantID: item.MerchantID, SettlementID: item.ID, Provider: item.Provider, EntryType: entryType, Direction: direction, AmountMinor: actual, Currency: string(item.Amount.Currency()), Reference: env.Reference}); err != nil {
				return err
			}
		}
		if next == settlement.StatusSuccessful && env.FeeMinor > 0 {
			if err := uc.ledger.Create(ctx, &ledger.Entry{MerchantID: item.MerchantID, SettlementID: item.ID, Provider: item.Provider, EntryType: "fee", Direction: "debit", AmountMinor: env.FeeMinor, Currency: string(item.Amount.Currency()), Reference: env.Reference}); err != nil {
				return err
			}
		}
	}
	if uc.settlementOps != nil && changed {
		if err := uc.settlementOps.AddAuditEvent(ctx, item.MerchantID, item.ID, "system", "settlement."+string(next), map[string]any{"provider": item.Provider, "reference": env.Reference, "amount_minor": actual, "fee_minor": env.FeeMinor, "webhook_event_id": eventID}); err != nil {
			log.Printf("audit write failed: merchant_id=%s event=settlement.%s error=%v", item.MerchantID, next, err)
		}
	}
	if changed && (next == settlement.StatusFailed || next == settlement.StatusReversed || next == settlement.StatusRefunded) {
		uc.alert(ctx, item.MerchantID, "Settlement "+string(next), fmt.Sprintf("%s reference %s is %s", item.Direction, env.Reference, next))
	}
	return uc.webhooks.MarkProcessed(ctx, eventID)
}

func (uc *ProcessWebhook) alert(ctx context.Context, merchantID, title, message string) {
	if uc.notifier == nil || uc.merchants == nil {
		return
	}
	m, err := uc.merchants.GetByID(ctx, merchantID)
	if err != nil || m.Email == "" {
		return
	}
	_ = uc.notifier.Publish(ctx, ports.OutboxJob{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: title + "\n" + message})
}

func (uc *ProcessWebhook) findOrCreateTransaction(ctx context.Context, ev *webhook.Event, env *ports.WebhookEnvelope) (*transaction.Transaction, error) {
	if env.Reference != "" {
		if a, err := uc.attempts.FindByProviderReference(ctx, ev.Provider, env.Reference); err == nil {
			if tx, err := uc.transactions.GetByID(ctx, a.TransactionID); err == nil {
				return tx, nil
			}
		}
	}

	ref := env.Reference
	if ref == "" {
		ref = ev.ProviderEventID
	}

	if tx, err := uc.transactions.GetByIdempotencyKey(ctx, ev.MerchantID, ref); err == nil {
		return tx, nil
	} else if !errors.Is(err, transaction.ErrNotFound) {
		return nil, err
	}

	currency := env.Currency
	if currency == "" {
		currency = string(money.NGN)
	}
	amount := env.AmountMinor
	if amount <= 0 {
		amount = 1
	}

	tx, err := transaction.New(ev.MerchantID, ref, money.New(amount, money.Currency(currency)))
	if err != nil {
		return nil, err
	}
	tx.ID = utils.NewID()
	tx.CurrentProvider = ev.Provider
	tx.CustomerEmail = env.CustomerEmail
	tx.CustomerPhone = env.CustomerPhone
	tx.Status = transaction.StatusPendingPayment
	tx.CreatedAt = uc.clock.Now()
	tx.UpdatedAt = tx.CreatedAt
	if err := uc.transactions.Create(ctx, tx); err != nil {
		if existing, getErr := uc.transactions.GetByIdempotencyKey(ctx, ev.MerchantID, ref); getErr == nil {
			return existing, nil
		}
		return nil, err
	}
	return tx, nil
}

func (uc *ProcessWebhook) recordAttempt(ctx context.Context, tx *transaction.Transaction, env *ports.WebhookEnvelope) error {
	n, err := uc.attempts.NextAttemptNumber(ctx, tx.ID)
	if err != nil {
		return err
	}
	status := attempt.StatusFailed
	switch env.Status {
	case ports.GwStatusSuccess:
		status = attempt.StatusSucceeded
	case ports.GwStatusPending:
		status = attempt.StatusPending
	}
	a := &attempt.Attempt{
		ID:                utils.NewID(),
		TransactionID:     tx.ID,
		AttemptNumber:     n,
		Provider:          tx.CurrentProvider,
		ProviderReference: env.Reference,
		Status:            status,
		FailureCode:       env.FailureCode,
		FailureMessage:    env.FailureMessage,
		RawResponse:       env.Raw,
		CreatedAt:         uc.clock.Now(),
	}
	if a.Provider == "" {
		a.Provider = "unknown"
	}
	return uc.attempts.Create(ctx, a)
}

func (uc *ProcessWebhook) applySuccess(ctx context.Context, tx *transaction.Transaction, env *ports.WebhookEnvelope) error {
	switch tx.Status {
	case transaction.StatusPendingPayment:
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusPendingPayment, transaction.StatusPaymentConfirmed); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
	case transaction.StatusRecoveryScheduled:
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusRecoveryScheduled, transaction.StatusPendingPayment); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusPendingPayment, transaction.StatusPaymentConfirmed); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
	}
	if uc.ledger != nil {
		if err := uc.ledger.Create(ctx, &ledger.Entry{MerchantID: tx.MerchantID, TransactionID: tx.ID, Provider: tx.CurrentProvider, EntryType: "completed", Direction: "credit", AmountMinor: tx.Amount.AmountMinor(), Currency: string(tx.Amount.Currency()), Reference: env.Reference}); err != nil {
			return err
		}
	}
	return uc.emit(ctx, outbox.TypeTransactionSucceeded, tx.ID, map[string]any{
		"transaction_id": tx.ID,
		"reference":      env.Reference,
	})
}

func (uc *ProcessWebhook) applyFailure(ctx context.Context, tx *transaction.Transaction, env *ports.WebhookEnvelope) error {
	attemptCount := 0
	if list, err := uc.attempts.ListByTransaction(ctx, tx.ID); err == nil {
		attemptCount = len(list)
	}

	if tx.Status == transaction.StatusPendingPayment {
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusPendingPayment, transaction.StatusFailed); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
	}
	if uc.ledger != nil {
		if err := uc.ledger.Create(ctx, &ledger.Entry{MerchantID: tx.MerchantID, TransactionID: tx.ID, Provider: tx.CurrentProvider, EntryType: "failed", Direction: "debit", AmountMinor: tx.Amount.AmountMinor(), Currency: string(tx.Amount.Currency()), Reference: env.Reference}); err != nil {
			return err
		}
	}
	if err := uc.emit(ctx, outbox.TypeTransactionFailed, tx.ID, map[string]any{
		"transaction_id": tx.ID,
		"failure_code":   env.FailureCode,
	}); err != nil {
		return err
	}
	_, err := uc.schedule.Execute(ctx, tx.ID, recovery.Classify(env.FailureCode), attemptCount)
	return err
}

func (uc *ProcessWebhook) emit(ctx context.Context, eventType, aggregateID string, payload map[string]any) error {
	b, _ := json.Marshal(payload)
	return uc.outbox.Create(ctx, &outbox.Event{
		ID:            utils.NewID(),
		AggregateType: "transaction",
		AggregateID:   aggregateID,
		EventType:     eventType,
		Payload:       b,
		CreatedAt:     uc.clock.Now(),
	})
}
