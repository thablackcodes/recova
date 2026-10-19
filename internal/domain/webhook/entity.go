package webhook

import "time"

type Event struct {
	ID              string
	MerchantID      string
	Provider        string
	ProviderEventID string
	EventType       string
	Payload         []byte
	SignatureValid  bool
	ProcessedAt     *time.Time
	CreatedAt       time.Time
}
