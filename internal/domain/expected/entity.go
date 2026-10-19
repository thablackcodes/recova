package expected

import (
	"context"
	"time"
)

type Status string

const (
	StatusAwaiting Status = "awaiting"
	StatusMatched  Status = "matched"
	StatusMissing  Status = "missing"
)

type Payment struct {
	ID             string
	MerchantID     string
	Provider       string
	Reference      string
	Direction      string
	AmountMinor    int64
	Currency       string
	ExpectedBy     *time.Time
	Status         Status
	MatchedEventID *string
	MatchedAt      *time.Time
	Detail         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type UpsertParams struct {
	MerchantID  string
	Provider    string
	Reference   string
	Direction   string
	AmountMinor int64
	Currency    string
	ExpectedBy  *time.Time
	Detail      string
}

type Repository interface {
	Upsert(ctx context.Context, p UpsertParams) (*Payment, error)
	List(ctx context.Context, merchantID, status string, limit, offset int) ([]*Payment, error)
	Due(ctx context.Context, limit int) ([]*Payment, error)
	Match(ctx context.Context, merchantID, provider, reference, eventID string) (*Payment, error)
	MarkMissing(ctx context.Context, id string) (*Payment, error)
}
