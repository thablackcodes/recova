package recovery

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, j *Job) error
	GetByID(ctx context.Context, id string) (*Job, error)
	ListByTransaction(ctx context.Context, transactionID string) ([]*Job, error)
	ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*Job, error)

	ClaimDue(ctx context.Context, limit int) ([]*Job, error)

	Complete(ctx context.Context, id string) error
	Reschedule(ctx context.Context, id string, at time.Time, lastErr string) error
	Exhaust(ctx context.Context, id, lastErr string) error
	Cancel(ctx context.Context, id string) error

	PendingCount(ctx context.Context) (int64, error)
}
