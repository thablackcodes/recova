package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RetentionRepository struct{ pool *pgxpool.Pool }

func NewRetentionRepository(pool *pgxpool.Pool) *RetentionRepository {
	return &RetentionRepository{pool: pool}
}

func (r *RetentionRepository) DeleteDeliveries(ctx context.Context, days int) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM webhook_deliveries WHERE received_at < now() - make_interval(days => $1)`, days)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *RetentionRepository) ScrubPayloads(ctx context.Context, days int) (int64, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE webhook_events SET payload = '{}'::jsonb WHERE created_at < now() - make_interval(days => $1) AND payload <> '{}'::jsonb`, days)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func (r *RetentionRepository) DeleteResolvedIncidents(ctx context.Context, days int) (int64, error) {
	tag, err := r.pool.Exec(ctx, `DELETE FROM incidents WHERE status = 'resolved' AND resolved_at IS NOT NULL AND resolved_at < now() - make_interval(days => $1)`, days)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
