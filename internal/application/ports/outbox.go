package ports

import (
	"context"
	"encoding/json"
)

type OutboxJob struct {
	Type        string
	UserID      string
	Email       string
	FullName    string
	Text        string
	TicketID    string
	DisputeType string
	Payload     json.RawMessage
}

type JobNotifier interface {
	Publish(context.Context, OutboxJob) error
}
