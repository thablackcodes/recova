package transactions

import (
	"context"
	"encoding/json"
	"errors"

	"recova/internal/application/ports"
	recoveryapp "recova/internal/application/recovery"
	"recova/internal/domain/attempt"
	"recova/internal/domain/merchant"
	"recova/internal/domain/outbox"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
	"recova/pkg/utils"
)

type ReconcileTransaction struct {
	transactions transaction.Repository
	attempts     attempt.Repository
	merchants    merchant.Repository
	outbox       outbox.Repository
	gateways     *ports.Registry
	secrets      ports.SecretBox
	schedule     *recoveryapp.ScheduleRecovery
	clock        ports.Clock
}

func NewReconcileTransaction(
	tx transaction.Repository,
	a attempt.Repository,
	m merchant.Repository,
	o outbox.Repository,
	g *ports.Registry,
	s ports.SecretBox,
	sch *recoveryapp.ScheduleRecovery,
	c ports.Clock,
) *ReconcileTransaction {
	return &ReconcileTransaction{transactions: tx, attempts: a, merchants: m, outbox: o, gateways: g, secrets: s, schedule: sch, clock: c}
}

func (uc *ReconcileTransaction) Execute(ctx context.Context, transactionID string) error {
	tx, err := uc.transactions.GetByID(ctx, transactionID)
	if err != nil {
		return err
	}
	if tx.Status != transaction.StatusPendingPayment {
		return nil
	}

	provider := tx.CurrentProvider
	if provider == "" {
		provider = uc.firstProvider(ctx, tx)
	}
	if provider == "" {
		return nil
	}
	gw, ok := uc.gateways.Get(provider)
	if !ok {
		return nil
	}
	mg, err := uc.merchants.GetGateway(ctx, tx.MerchantID, provider)
	if err != nil {
		return err
	}
	secretKey, err := uc.secrets.Decrypt(mg.SecretKey)
	if err != nil {
		return err
	}

	res, err := gw.VerifyTransaction(ctx, ports.VerifyRequest{Reference: tx.IdempotencyKey, SecretKey: secretKey})
	if err != nil {
		return err
	}

	switch res.Status {
	case ports.GwStatusSuccess:
		return uc.resolveSuccess(ctx, tx, provider, res)
	case ports.GwStatusFailed:
		return uc.resolveFailure(ctx, tx, provider, res)
	default:
		return nil
	}
}

func (uc *ReconcileTransaction) resolveSuccess(ctx context.Context, tx *transaction.Transaction, provider string, res *ports.VerificationResult) error {
	n, _ := uc.attempts.NextAttemptNumber(ctx, tx.ID)
	_ = uc.attempts.Create(ctx, &attempt.Attempt{
		ID: utils.NewID(), TransactionID: tx.ID, AttemptNumber: n, Provider: provider,
		ProviderReference: res.Reference, Status: attempt.StatusSucceeded,
		RawResponse: res.Raw, CreatedAt: uc.clock.Now(),
	})
	if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusPendingPayment, transaction.StatusPaymentConfirmed); err != nil && !errors.Is(err, transaction.ErrConflict) {
		return err
	}
	return uc.emit(ctx, outbox.TypeTransactionSucceeded, tx.ID, map[string]any{
		"transaction_id": tx.ID, "reference": res.Reference, "source": "reconciler",
	})
}

func (uc *ReconcileTransaction) resolveFailure(ctx context.Context, tx *transaction.Transaction, provider string, res *ports.VerificationResult) error {
	n, _ := uc.attempts.NextAttemptNumber(ctx, tx.ID)
	_ = uc.attempts.Create(ctx, &attempt.Attempt{
		ID: utils.NewID(), TransactionID: tx.ID, AttemptNumber: n, Provider: provider,
		ProviderReference: res.Reference, Status: attempt.StatusFailed,
		FailureCode: res.FailureCode, FailureMessage: res.FailureMessage,
		RawResponse: res.Raw, CreatedAt: uc.clock.Now(),
	})
	if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusPendingPayment, transaction.StatusFailed); err != nil && !errors.Is(err, transaction.ErrConflict) {
		return err
	}
	if err := uc.emit(ctx, outbox.TypeTransactionFailed, tx.ID, map[string]any{
		"transaction_id": tx.ID, "failure_code": res.FailureCode, "source": "reconciler",
	}); err != nil {
		return err
	}
	_, err := uc.schedule.Execute(ctx, tx.ID, recovery.Classify(res.FailureCode), n)
	return err
}

func (uc *ReconcileTransaction) firstProvider(ctx context.Context, tx *transaction.Transaction) string {
	gws, err := uc.merchants.ListGateways(ctx, tx.MerchantID)
	if err != nil {
		return ""
	}
	for _, g := range gws {
		if g.IsActive {
			if _, ok := uc.gateways.Get(g.Provider); ok {
				return g.Provider
			}
		}
	}
	return ""
}

func (uc *ReconcileTransaction) emit(ctx context.Context, eventType, aggregateID string, payload map[string]any) error {
	b, _ := json.Marshal(payload)
	return uc.outbox.Create(ctx, &outbox.Event{
		ID: utils.NewID(), AggregateType: "transaction", AggregateID: aggregateID,
		EventType: eventType, Payload: b, CreatedAt: uc.clock.Now(),
	})
}
