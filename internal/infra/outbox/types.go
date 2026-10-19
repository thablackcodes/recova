package outbox

import (
	"context"
	"encoding/json"
)

type JobType string
type JobHandler func(context.Context, PublishToQueue) error

type PublishToQueue struct {
	Type         string               `json:"type"`
	UserID       string               `json:"user_id,omitempty"`
	Email        string               `json:"email,omitempty"`
	Phone        string               `json:"phone,omitempty"`
	FullName     string               `json:"full_name,omitempty"`
	Text         string               `json:"text,omitempty"`
	TicketID     string               `json:"ticket_id,omitempty"`
	DisputeType  string               `json:"dispute_type,omitempty"`
	Notification *NotificationPayload `json:"notification,omitempty"`
	Payload      json.RawMessage      `json:"payload,omitempty"`
}

type NotificationPayload struct {
	UserID   string         `json:"user_id"`
	Title    string         `json:"title"`
	Message  string         `json:"message"`
	Type     string         `json:"type"`
	Channels []string       `json:"channels,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}
type NotifyParams struct {
	Key      string
	Title    string
	Message  string
	Type     string
	Channels []string
	Metadata map[string]any
}
