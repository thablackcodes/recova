-- +goose Up
CREATE TABLE settlement_webhook_monitor (
    settlement_id UUID PRIMARY KEY REFERENCES settlements(id) ON DELETE CASCADE,
    webhook_received_at TIMESTAMPTZ,
    missing_alerted_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE IF EXISTS settlement_webhook_monitor;
