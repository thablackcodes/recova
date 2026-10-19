-- +goose Up
ALTER TABLE merchant_gateways ADD COLUMN downstream_webhook_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE merchant_gateways DROP COLUMN downstream_webhook_url;
