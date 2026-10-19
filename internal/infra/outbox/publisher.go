package outbox

import (
	"context"
	"encoding/json"
	"fmt"
)

type DomainEvent struct {
	Name          string
	AggregateID   string
	CorrelationID string
	Payload       any
}
type OutboxPublisher struct{}

func NewOutboxPublisher() *OutboxPublisher { return &OutboxPublisher{} }
func (p *OutboxPublisher) Publish(ctx context.Context, event DomainEvent) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("domain_event_%s_%s_%s", event.Name, event.AggregateID, event.CorrelationID)
	return Enqueue(ctx, PublishToQueue{Type: event.Name, Payload: payload}, &key)
}
