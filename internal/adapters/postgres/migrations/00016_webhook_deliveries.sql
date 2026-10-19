-- +goose Up
-- Raw receipt log for every inbound webhook delivery, recorded BEFORE the
-- deduplication that collapses repeats in webhook_events. This makes it
-- possible to answer "was this webhook sent to us, and how many times?" even
-- when the event itself is a duplicate or fails verification.
CREATE TABLE webhook_deliveries (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id       TEXT NOT NULL DEFAULT '',
    provider          TEXT NOT NULL,
    received_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    source_ip         TEXT NOT NULL DEFAULT '',
    user_agent        TEXT NOT NULL DEFAULT '',
    body_sha256       TEXT NOT NULL,
    body_size         INTEGER NOT NULL DEFAULT 0,
    signature_present BOOLEAN NOT NULL DEFAULT false,
    signature_valid   BOOLEAN NOT NULL DEFAULT false,
    event_type        TEXT NOT NULL DEFAULT '',
    provider_event_id TEXT NOT NULL DEFAULT '',
    outcome           TEXT NOT NULL DEFAULT '',
    duplicate         BOOLEAN NOT NULL DEFAULT false
);
CREATE INDEX idx_webhook_deliveries_merchant_time
    ON webhook_deliveries (merchant_id, received_at DESC);
CREATE INDEX idx_webhook_deliveries_provider_hash
    ON webhook_deliveries (provider, body_sha256);
CREATE INDEX idx_webhook_deliveries_merchant_provider
    ON webhook_deliveries (merchant_id, provider, received_at DESC);

-- +goose Down
DROP TABLE IF EXISTS webhook_deliveries;
