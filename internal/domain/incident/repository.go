package incident

import (
	"context"
	"time"
)

type Repository interface {
	Upsert(ctx context.Context, p OpenParams) (*Incident, error)
	Get(ctx context.Context, merchantID, id string) (*Incident, error)
	List(ctx context.Context, merchantID string, status, kind, severity string, limit, offset int) ([]*Incident, error)
	Counts(ctx context.Context, merchantID string) (Counts, error)
	Acknowledge(ctx context.Context, merchantID, id, actorID string) (*Incident, error)
	Resolve(ctx context.Context, merchantID, id, actorID, note string) (*Incident, error)

	GetConfig(ctx context.Context, merchantID string) (*AlertConfig, error)
	SaveConfig(ctx context.Context, cfg *AlertConfig) (*AlertConfig, error)

	StuckObserved(ctx context.Context, minutes, limit int) ([]StuckPayment, error)
}

type StuckPayment struct {
	MerchantID  string
	Provider    string
	Reference   string
	AmountMinor int64
	Currency    string
	CreatedAt   time.Time
}

type Filters struct {
	Status   string
	Kind     string
	Severity string
	Limit    int
	Offset   int
}

func Now() time.Time { return time.Now().UTC() }
