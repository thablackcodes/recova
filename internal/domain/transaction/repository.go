package transaction

import (
	"context"
	"time"
)

type Summary struct {
	TotalCount           int64
	TotalVolumeMinor     int64
	SuccessCount         int64
	FailedCount          int64
	RecoveryCount        int64
	RecoveredVolumeMinor int64
	RecoveredCount       int64
}

type Repository interface {
	Create(ctx context.Context, t *Transaction) error
	GetByID(ctx context.Context, id string) (*Transaction, error)
	GetByIdempotencyKey(ctx context.Context, merchantID, key string) (*Transaction, error)

	UpdateStatus(ctx context.Context, id string, from, to Status) error
	SetProvider(ctx context.Context, id, provider string) error
	SetCustomerContact(ctx context.Context, id, email, phone string) error

	ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*Transaction, error)
	ListPendingOlderThan(ctx context.Context, before time.Time, limit int) ([]*Transaction, error)
	ListFailedOlderThan(ctx context.Context, before time.Time, limit int) ([]*Transaction, error)
	CountByStatus(ctx context.Context) (map[Status]int64, error)

	Summary(ctx context.Context, merchantID string) (Summary, error)
}
