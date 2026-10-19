-- +goose Up
ALTER TABLE alert_rules ADD COLUMN IF NOT EXISTS channel_config JSONB NOT NULL DEFAULT '{}'::jsonb;

-- +goose Down
ALTER TABLE alert_rules DROP COLUMN IF EXISTS channel_config;
