package dispute

import (
	"context"
	"time"
)

type Summary struct {
	TotalCount           int64
	TotalAmountMinor     int64
	RecoveredAmountMinor int64
	WonCount             int64
	LostCount            int64
	OpenCount            int64
}

type Repository interface {
	Create(ctx context.Context, d *Dispute) error
	GetByID(ctx context.Context, id string) (*Dispute, error)
	GetByProviderDisputeID(ctx context.Context, provider, providerDisputeID string) (*Dispute, error)
	ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*Dispute, error)
	ListOpenDueBefore(ctx context.Context, before time.Time, limit int) ([]*Dispute, error)

	UpdateStatus(ctx context.Context, id string, from, to Status) error
	SetRespondBy(ctx context.Context, id string, respondBy *time.Time) error
	MarkEvidenceSubmitted(ctx context.Context, id string, submittedAt time.Time) error
	Resolve(ctx context.Context, id string, status Status, outcome string, recoveredMinor int64, resolvedAt time.Time) error
	Summary(ctx context.Context, merchantID string) (Summary, error)

	AddEvidence(ctx context.Context, e *Evidence) error
	ListEvidence(ctx context.Context, disputeID string) ([]*Evidence, error)
	CountEvidence(ctx context.Context, disputeID string) (int64, error)
}
