-- +goose Up
CREATE TABLE settlements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    direction TEXT NOT NULL CHECK (direction IN ('payin','payout')),
    idempotency_key TEXT NOT NULL,
    provider TEXT,
    provider_reference TEXT,
    amount_minor BIGINT NOT NULL CHECK (amount_minor > 0),
    currency TEXT NOT NULL DEFAULT 'NGN',
    status TEXT NOT NULL,
    customer_email TEXT,
    customer_phone TEXT,
    recipient_name TEXT,
    recipient_account TEXT,
    recipient_bank_code TEXT,
    failure_code TEXT,
    failure_message TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    raw_response JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, idempotency_key)
);
CREATE INDEX idx_settlements_merchant_created ON settlements (merchant_id, created_at DESC);
CREATE INDEX idx_settlements_provider_reference ON settlements (provider, provider_reference);

-- +goose Down
DROP TABLE IF EXISTS settlements;
