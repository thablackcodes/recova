package recoveryapp

import (
	"context"
	"encoding/json"
	"errors"

	"recova/internal/application/ports"
	"recova/internal/domain/outbox"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
	"recova/pkg/utils"
)

type ScheduleRecovery struct {
	transactions transaction.Repository
	recoveries   recovery.Repository
	outbox       outbox.Repository
	policy       recovery.RetryPolicy
	clock        ports.Clock
}

func NewScheduleRecovery(tx transaction.Repository, r recovery.Repository, o outbox.Repository, p recovery.RetryPolicy, c ports.Clock) *ScheduleRecovery {
	return &ScheduleRecovery{transactions: tx, recoveries: r, outbox: o, policy: p, clock: c}
}

func (uc *ScheduleRecovery) Execute(ctx context.Context, transactionID string, kind recovery.Kind, attemptCount int) ([]*recovery.Job, error) {
	tx, err := uc.transactions.GetByID(ctx, transactionID)
	if err != nil {
		return nil, err
	}

	plan := uc.policy.Plan(kind, attemptCount)
	if len(plan) == 0 {
		return nil, uc.exhaust(ctx, tx)
	}

	if tx.Status == transaction.StatusFailed {
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusFailed, transaction.StatusRecoveryScheduled); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return nil, err
		}
		tx.Status = transaction.StatusRecoveryScheduled
	}

	now := uc.clock.Now()
	jobs := make([]*recovery.Job, 0, len(plan))
	for _, action := range plan {
		j := &recovery.Job{
			ID:            utils.NewID(),
			TransactionID: tx.ID,
			Type:          action.Type,
			ScheduledAt:   now.Add(action.After),
			Status:        recovery.StatusPending,
			MaxAttempts:   uc.policy.MaxAttempts,
			CreatedAt:     now,
		}
		if err := uc.recoveries.Create(ctx, j); err != nil {
			return jobs, err
		}
		jobs = append(jobs, j)
	}

	payload, _ := json.Marshal(map[string]any{
		"transaction_id": tx.ID,
		"kind":           kind,
		"jobs":           len(jobs),
	})
	_ = uc.outbox.Create(ctx, &outbox.Event{
		ID:            utils.NewID(),
		AggregateType: "transaction",
		AggregateID:   tx.ID,
		EventType:     outbox.TypeRecoveryScheduled,
		Payload:       payload,
		CreatedAt:     now,
	})

	return jobs, nil
}

func (uc *ScheduleRecovery) exhaust(ctx context.Context, tx *transaction.Transaction) error {
	if tx.Status == transaction.StatusFailed {
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusFailed, transaction.StatusRecoveryScheduled); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
		tx.Status = transaction.StatusRecoveryScheduled
	}
	if tx.Status == transaction.StatusRecoveryScheduled {
		if err := uc.transactions.UpdateStatus(ctx, tx.ID, transaction.StatusRecoveryScheduled, transaction.StatusExhausted); err != nil && !errors.Is(err, transaction.ErrConflict) {
			return err
		}
	}
	payload, _ := json.Marshal(map[string]any{"transaction_id": tx.ID})
	return uc.outbox.Create(ctx, &outbox.Event{
		ID:            utils.NewID(),
		AggregateType: "transaction",
		AggregateID:   tx.ID,
		EventType:     outbox.TypeRecoveryExhausted,
		Payload:       payload,
		CreatedAt:     uc.clock.Now(),
	})
}
