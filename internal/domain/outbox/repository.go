package outbox

import "context"

type Repository interface {
	Create(ctx context.Context, e *Event) error
	ListUnpublished(ctx context.Context, limit int) ([]*Event, error)
	MarkPublished(ctx context.Context, id string) error
}
