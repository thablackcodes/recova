package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/recovery"
)

type RecoveryRepository struct {
	q *store.Queries
}

func NewRecoveryRepository(q *store.Queries) *RecoveryRepository {
	return &RecoveryRepository{q: q}
}

var _ recovery.Repository = (*RecoveryRepository)(nil)

func (r *RecoveryRepository) Create(ctx context.Context, j *recovery.Job) error {
	row, err := r.q.CreateRecoveryJob(ctx, store.CreateRecoveryJobParams{
		TransactionID: j.TransactionID,
		RecoveryType:  string(j.Type),
		ScheduledAt:   j.ScheduledAt,
		MaxAttempts:   int32(j.MaxAttempts),
	})
	if err != nil {
		return err
	}
	j.ID = row.ID
	j.Status = recovery.Status(row.Status)
	j.CreatedAt = row.CreatedAt
	return nil
}

func (r *RecoveryRepository) GetByID(ctx context.Context, id string) (*recovery.Job, error) {
	row, err := r.q.GetRecoveryJobByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, recovery.ErrNotFound
		}
		return nil, err
	}
	return toDomainRecovery(row), nil
}

func (r *RecoveryRepository) ListByTransaction(ctx context.Context, transactionID string) ([]*recovery.Job, error) {
	rows, err := r.q.ListRecoveryJobsByTransaction(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	return toDomainRecoveries(rows), nil
}

func (r *RecoveryRepository) ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*recovery.Job, error) {
	rows, err := r.q.ListRecoveryJobsByMerchant(ctx, store.ListRecoveryJobsByMerchantParams{
		MerchantID: merchantID,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
	if err != nil {
		return nil, err
	}
	return toDomainRecoveries(rows), nil
}

func (r *RecoveryRepository) ClaimDue(ctx context.Context, limit int) ([]*recovery.Job, error) {
	rows, err := r.q.ClaimDueRecoveryJobs(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	return toDomainRecoveries(rows), nil
}

func (r *RecoveryRepository) Complete(ctx context.Context, id string) error {
	return r.q.CompleteRecoveryJob(ctx, id)
}

func (r *RecoveryRepository) Reschedule(ctx context.Context, id string, at time.Time, lastErr string) error {
	return r.q.RescheduleRecoveryJob(ctx, store.RescheduleRecoveryJobParams{
		ID:          id,
		ScheduledAt: at,
		LastError:   strPtr(lastErr),
	})
}

func (r *RecoveryRepository) Exhaust(ctx context.Context, id, lastErr string) error {
	return r.q.ExhaustRecoveryJob(ctx, store.ExhaustRecoveryJobParams{
		ID:        id,
		LastError: strPtr(lastErr),
	})
}

func (r *RecoveryRepository) Cancel(ctx context.Context, id string) error {
	rows, err := r.q.CancelRecoveryJob(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return recovery.ErrNotFound
	}
	return nil
}

func (r *RecoveryRepository) PendingCount(ctx context.Context) (int64, error) {
	return r.q.CountPendingRecoveryJobs(ctx)
}

func toDomainRecovery(row store.RecoveryJob) *recovery.Job {
	return &recovery.Job{
		ID:            row.ID,
		TransactionID: row.TransactionID,
		Type:          recovery.Type(row.RecoveryType),
		ScheduledAt:   row.ScheduledAt,
		AttemptedAt:   row.AttemptedAt,
		Status:        recovery.Status(row.Status),
		AttemptCount:  int(row.AttemptCount),
		MaxAttempts:   int(row.MaxAttempts),
		LastError:     str(row.LastError),
		CreatedAt:     row.CreatedAt,
	}
}

func toDomainRecoveries(rows []store.RecoveryJob) []*recovery.Job {
	out := make([]*recovery.Job, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainRecovery(row))
	}
	return out
}
