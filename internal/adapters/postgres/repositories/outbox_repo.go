package repositories

import (
	"context"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/outbox"
)

type OutboxRepository struct {
	q *store.Queries
}

func NewOutboxRepository(q *store.Queries) *OutboxRepository {
	return &OutboxRepository{q: q}
}

var _ outbox.Repository = (*OutboxRepository)(nil)

func (r *OutboxRepository) Create(ctx context.Context, e *outbox.Event) error {
	row, err := r.q.CreateOutboxEvent(ctx, store.CreateOutboxEventParams{
		AggregateType: e.AggregateType,
		AggregateID:   e.AggregateID,
		EventType:     e.EventType,
		Payload:       e.Payload,
	})
	if err != nil {
		return err
	}
	e.ID = row.ID
	e.CreatedAt = row.CreatedAt
	return nil
}

func (r *OutboxRepository) ListUnpublished(ctx context.Context, limit int) ([]*outbox.Event, error) {
	rows, err := r.q.ListUnpublishedOutboxEvents(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]*outbox.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, &outbox.Event{
			ID:            row.ID,
			AggregateType: row.AggregateType,
			AggregateID:   row.AggregateID,
			EventType:     row.EventType,
			Payload:       row.Payload,
			PublishedAt:   row.PublishedAt,
			CreatedAt:     row.CreatedAt,
		})
	}
	return out, nil
}

func (r *OutboxRepository) MarkPublished(ctx context.Context, id string) error {
	return r.q.MarkOutboxPublished(ctx, id)
}
