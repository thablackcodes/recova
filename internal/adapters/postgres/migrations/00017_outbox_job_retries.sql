-- +goose Up
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS max_attempts INT NOT NULL DEFAULT 5;
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS dead_at TIMESTAMPTZ;
ALTER TABLE outbox_events ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_outbox_claimable ON outbox_events (next_attempt_at) WHERE published_at IS NULL AND dead_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_outbox_claimable;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS locked_until;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS dead_at;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS last_error;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS next_attempt_at;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS max_attempts;
ALTER TABLE outbox_events DROP COLUMN IF EXISTS attempts;
