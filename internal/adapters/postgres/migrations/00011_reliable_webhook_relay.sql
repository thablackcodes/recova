-- +goose Up
ALTER TABLE webhook_events
    DROP CONSTRAINT IF EXISTS webhook_events_provider_provider_event_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_webhook_events_merchant_provider_event
    ON webhook_events(merchant_id, provider, provider_event_id);

WITH duplicate_relay AS (
    SELECT ctid, row_number() OVER (
        PARTITION BY merchant_id, provider, event_id ORDER BY created_at, id
    ) AS position
    FROM webhook_relay_jobs
    WHERE merchant_id IS NOT NULL AND event_id <> ''
)
DELETE FROM webhook_relay_jobs j
USING duplicate_relay d
WHERE j.ctid=d.ctid AND d.position > 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_webhook_relay_event_unique
    ON webhook_relay_jobs(merchant_id, provider, event_id)
    WHERE merchant_id IS NOT NULL AND event_id <> '';

-- +goose Down
DROP INDEX IF EXISTS idx_webhook_relay_event_unique;
DROP INDEX IF EXISTS idx_webhook_events_merchant_provider_event;
ALTER TABLE webhook_events
    ADD CONSTRAINT webhook_events_provider_provider_event_id_key
    UNIQUE(provider, provider_event_id);
