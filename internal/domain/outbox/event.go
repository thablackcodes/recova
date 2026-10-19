package outbox

import "time"

type Event struct {
	ID            string
	AggregateType string
	AggregateID   string
	EventType     string
	Payload       []byte
	PublishedAt   *time.Time
	CreatedAt     time.Time
}

const (
	TypeTransactionSucceeded = "transaction.succeeded"
	TypeTransactionFailed    = "transaction.failed"
	TypeRecoveryScheduled    = "recovery.scheduled"
	TypeRecoveryCompleted    = "recovery.completed"
	TypeRecoveryExhausted    = "recovery.exhausted"
)
