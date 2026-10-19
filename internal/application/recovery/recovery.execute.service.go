package recoveryapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"recova/internal/application/ports"
	"recova/internal/domain/attempt"
	"recova/internal/domain/merchant"
	"recova/internal/domain/outbox"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
	"recova/pkg/utils"
)

type ExecuteRecovery struct {
	transactions transaction.Repository
	attempts     attempt.Repository
	recoveries   recovery.Repository
	merchants    merchant.Repository
	outbox       outbox.Repository
	gateways     *ports.Registry
	jobNotifier  ports.JobNotifier
	secrets      ports.SecretBox
	clock        ports.Clock

	checkoutBaseURL string
	baseBackoff     time.Duration
	maxBackoff      time.Duration
}

type ExecuteRecoveryConfig struct {
	CheckoutBaseURL string
	BaseBackoff     time.Duration
	MaxBackoff      time.Duration
}

func NewExecuteRecovery(
	tx transaction.Repository,
	a attempt.Repository,
	r recovery.Repository,
	m merchant.Repository,
	o outbox.Repository,
	g *ports.Registry,
	n ports.JobNotifier,
	s ports.SecretBox,
	c ports.Clock,
	cfg ExecuteRecoveryConfig,
) *ExecuteRecovery {
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = time.Minute
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 30 * time.Minute
	}
	return &ExecuteRecovery{
		transactions: tx, attempts: a, recoveries: r, merchants: m, outbox: o,
		gateways: g, jobNotifier: n, secrets: s, clock: c,
		checkoutBaseURL: cfg.CheckoutBaseURL, baseBackoff: cfg.BaseBackoff, maxBackoff: cfg.MaxBackoff,
	}
}

func (uc *ExecuteRecovery) Execute(ctx context.Context, job *recovery.Job) error {
	switch job.Type {
	case recovery.TypeNotifyMerchant:
		return uc.executeNotifyMerchant(ctx, job)
	default:
		return uc.recoveries.Exhaust(ctx, job.ID, "unknown recovery type")
	}
}

func (uc *ExecuteRecovery) executeNotifyMerchant(ctx context.Context, job *recovery.Job) error {
	tx, err := uc.transactions.GetByID(ctx, job.TransactionID)
	if err != nil {
		return uc.fail(ctx, job, err)
	}
	if uc.jobNotifier == nil {
		return uc.recoveries.Complete(ctx, job.ID)
	}
	m, err := uc.merchants.GetByID(ctx, tx.MerchantID)
	if err != nil || m.Email == "" {
		return uc.recoveries.Complete(ctx, job.ID)
	}
	text := fmt.Sprintf(
		"Transaction %s of %s failed at %s (status: %s). Review it in your dashboard.",
		tx.IdempotencyKey, tx.Amount.String(), tx.CurrentProvider, tx.Status,
	)
	if err := uc.jobNotifier.Publish(ctx, ports.OutboxJob{
		Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: text,
	}); err != nil {
		return uc.fail(ctx, job, err)
	}
	return uc.complete(ctx, job, tx, "merchant_notified")
}

func (uc *ExecuteRecovery) complete(ctx context.Context, job *recovery.Job, tx *transaction.Transaction, reason string) error {
	if err := uc.recoveries.Complete(ctx, job.ID); err != nil {
		return err
	}
	return uc.emit(ctx, outbox.TypeRecoveryCompleted, tx.ID, map[string]any{
		"transaction_id": tx.ID, "recovery_type": string(job.Type), "reason": reason,
	})
}

func (uc *ExecuteRecovery) fail(ctx context.Context, job *recovery.Job, cause error) error {
	if job.CanRetry() {
		next := job.NextScheduledAt(uc.clock.Now(), uc.baseBackoff, uc.maxBackoff)
		return uc.recoveries.Reschedule(ctx, job.ID, next, cause.Error())
	}
	if err := uc.recoveries.Exhaust(ctx, job.ID, cause.Error()); err != nil {
		return err
	}
	if tx, err := uc.transactions.GetByID(ctx, job.TransactionID); err == nil && tx.Status == transaction.StatusRecoveryScheduled {
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusRecoveryScheduled, transaction.StatusExhausted); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
		_ = uc.emit(ctx, outbox.TypeRecoveryExhausted, tx.ID, map[string]any{"transaction_id": tx.ID})
	}
	return nil
}

func (uc *ExecuteRecovery) emit(ctx context.Context, eventType, aggregateID string, payload map[string]any) error {
	b, _ := json.Marshal(payload)
	return uc.outbox.Create(ctx, &outbox.Event{
		ID: utils.NewID(), AggregateType: "transaction", AggregateID: aggregateID,
		EventType: eventType, Payload: b, CreatedAt: uc.clock.Now(),
	})
}
