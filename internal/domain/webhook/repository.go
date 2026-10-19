package webhook

import (
	"context"
	"time"
)

type Repository interface {
	Create(ctx context.Context, e *Event) (created bool, err error)

	GetByID(ctx context.Context, id string) (*Event, error)
	ListForMerchant(ctx context.Context, merchantID, provider string, limit, offset int) ([]*Event, error)
	ListUnprocessed(ctx context.Context, limit int) ([]*Event, error)
	MarkProcessed(ctx context.Context, id string) error

	MerchantProviderStats(ctx context.Context, merchantID string) ([]ProviderStats, error)

	RecordDelivery(ctx context.Context, d *Delivery) error

	ListDeliveries(ctx context.Context, merchantID, provider string, limit, offset int) ([]*Delivery, error)
}

type ProviderStats struct {
	Provider       string
	Verified       int64
	Unverified     int64
	LastEventAt    *time.Time
	LastVerifiedAt *time.Time
}

type Delivery struct {
	ID               string
	MerchantID       string
	Provider         string
	ReceivedAt       time.Time
	SourceIP         string
	UserAgent        string
	BodySHA256       string
	BodySize         int
	SignaturePresent bool
	SignatureValid   bool
	EventType        string
	ProviderEventID  string
	Outcome          string
	Duplicate        bool
}
