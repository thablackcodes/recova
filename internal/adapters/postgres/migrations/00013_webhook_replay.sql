-- +goose Up
ALTER TABLE webhook_relay_jobs
    ADD COLUMN replay_number INT NOT NULL DEFAULT 0;
ALTER TABLE webhook_relay_jobs
    ADD COLUMN replay_of_id UUID REFERENCES webhook_relay_jobs(id);

DROP INDEX IF EXISTS idx_webhook_relay_event_unique;
CREATE UNIQUE INDEX idx_webhook_relay_event_generation_unique
    ON webhook_relay_jobs(merchant_id, provider, event_id, replay_number)
    WHERE merchant_id IS NOT NULL AND event_id <> '';

-- +goose Down
DROP INDEX IF EXISTS idx_webhook_relay_event_generation_unique;
CREATE UNIQUE INDEX idx_webhook_relay_event_unique
    ON webhook_relay_jobs(merchant_id, provider, event_id)
    WHERE merchant_id IS NOT NULL AND event_id <> '';
ALTER TABLE webhook_relay_jobs DROP COLUMN replay_of_id;
ALTER TABLE webhook_relay_jobs DROP COLUMN replay_number;
