package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"recova/internal/domain/outbox"
	infraoutbox "recova/internal/infra/outbox"
)

type OutboxJobRepository struct {
	events *OutboxRepository
	pool   *pgxpool.Pool
}

func NewOutboxJobRepository(events *OutboxRepository, pool *pgxpool.Pool) *OutboxJobRepository {
	return &OutboxJobRepository{events: events, pool: pool}
}

var _ infraoutbox.JobRepository = (*OutboxJobRepository)(nil)

func (r *OutboxJobRepository) CreateJob(ctx context.Context, p infraoutbox.CreateJobParams) error {
	id := p.IdempotencyKey
	if id == "" {
		id = uuid.NewString()
	}
	return r.events.Create(ctx, &outbox.Event{AggregateType: "job", AggregateID: id, EventType: p.Type, Payload: p.Payload})
}

func (r *OutboxJobRepository) FetchAndClaimJobs(ctx context.Context, limit int) ([]infraoutbox.Job, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx, `
		UPDATE outbox_events
		SET locked_until = now() + interval '1 minute',
		    attempts = attempts + 1
		WHERE id IN (
			SELECT id FROM outbox_events
			WHERE published_at IS NULL
			  AND dead_at IS NULL
			  AND next_attempt_at <= now()
			  AND (locked_until IS NULL OR locked_until < now())
			ORDER BY next_attempt_at ASC
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, event_type, payload, attempts, max_attempts, last_error`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []infraoutbox.Job
	for rows.Next() {
		var (
			id       uuid.UUID
			evType   string
			payload  []byte
			attempts int32
			max      int32
			lastErr  string
		)
		if err := rows.Scan(&id, &evType, &payload, &attempts, &max, &lastErr); err != nil {
			return nil, err
		}
		jobs = append(jobs, infraoutbox.Job{
			ID:         id.String(),
			Type:       evType,
			Payload:    payload,
			Status:     "processing",
			Retries:    attempts - 1,
			MaxRetries: max,
			NextRunAt:  time.Now(),
			LastError:  lastErr,
		})
	}
	return jobs, rows.Err()
}

func (r *OutboxJobRepository) MarkJobDone(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox_events SET published_at = now(), locked_until = NULL WHERE id = $1`, id)
	return err
}

func (r *OutboxJobRepository) MarkJobDead(ctx context.Context, id, lastError string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox_events SET published_at = now(), dead_at = now(), last_error = $2, locked_until = NULL WHERE id = $1`,
		id, lastError)
	return err
}

func (r *OutboxJobRepository) RescheduleJob(ctx context.Context, p infraoutbox.RescheduleJobParams) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox_events SET next_attempt_at = $2, last_error = $3, locked_until = NULL WHERE id = $1`,
		p.ID, p.NextRunAt, p.LastError)
	return err
}

func (r *OutboxJobRepository) ResetStuckJobs(ctx context.Context) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE outbox_events SET locked_until = NULL
		 WHERE published_at IS NULL AND dead_at IS NULL AND locked_until IS NOT NULL AND locked_until < now()`)
	return err
}

func (r *OutboxJobRepository) DeleteOldJobs(ctx context.Context) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM outbox_events WHERE (published_at IS NOT NULL OR dead_at IS NOT NULL) AND created_at < now() - interval '30 days'`)
	return err
}

func (r *OutboxJobRepository) Ping(ctx context.Context) error { return r.pool.Ping(ctx) }
