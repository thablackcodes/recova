-- +goose Up
ALTER TABLE webhook_relay_jobs ADD COLUMN merchant_id UUID REFERENCES merchants(id) ON DELETE CASCADE;
ALTER TABLE webhook_relay_jobs ADD COLUMN event_id TEXT NOT NULL DEFAULT '';
ALTER TABLE webhook_relay_jobs ADD COLUMN http_status INT NOT NULL DEFAULT 0;
ALTER TABLE webhook_relay_jobs ADD COLUMN response_body TEXT NOT NULL DEFAULT '';
ALTER TABLE settlements ADD COLUMN actual_amount_minor BIGINT NOT NULL DEFAULT 0;
ALTER TABLE settlements ADD COLUMN settled_at TIMESTAMPTZ;

ALTER TABLE provider_health ADD COLUMN success_requests BIGINT NOT NULL DEFAULT 0;
ALTER TABLE provider_health ADD COLUMN last_success_at TIMESTAMPTZ;
ALTER TABLE provider_health ADD COLUMN disabled_at TIMESTAMPTZ;

CREATE TABLE merchant_provider_routes (
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    currency TEXT NOT NULL,
    min_amount_minor BIGINT NOT NULL DEFAULT 0,
    max_amount_minor BIGINT NOT NULL DEFAULT 0,
    priority INT NOT NULL DEFAULT 100,
    fee_bps INT NOT NULL DEFAULT 0,
    fee_fixed_minor BIGINT NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT true,
    PRIMARY KEY (merchant_id, provider, currency)
);

CREATE TABLE merchant_payout_policies (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    daily_limit_minor BIGINT NOT NULL DEFAULT 0,
    hourly_count_limit INT NOT NULL DEFAULT 0,
    require_approval BOOLEAN NOT NULL DEFAULT false,
    approval_threshold_minor BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE payout_reservations (
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    reference TEXT NOT NULL,
    amount_minor BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(merchant_id,reference)
);

CREATE TABLE merchant_beneficiaries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    name TEXT NOT NULL,
    account_number TEXT NOT NULL,
    bank_code TEXT NOT NULL,
    bank_name TEXT NOT NULL DEFAULT '',
    currency TEXT NOT NULL DEFAULT 'NGN',
    verified_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(merchant_id, provider, account_number, bank_code)
);
CREATE INDEX idx_beneficiaries_merchant ON merchant_beneficiaries(merchant_id, created_at DESC);

CREATE TABLE settlement_audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    settlement_id UUID REFERENCES settlements(id) ON DELETE SET NULL,
    actor_id TEXT NOT NULL DEFAULT '',
    event_type TEXT NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_settlement_audit_merchant ON settlement_audit_events(merchant_id, created_at DESC);
CREATE INDEX idx_settlement_audit_settlement ON settlement_audit_events(settlement_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS settlement_audit_events;
DROP TABLE IF EXISTS merchant_beneficiaries;
DROP TABLE IF EXISTS payout_reservations;
DROP TABLE IF EXISTS merchant_payout_policies;
DROP TABLE IF EXISTS merchant_provider_routes;
ALTER TABLE provider_health DROP COLUMN disabled_at;
ALTER TABLE provider_health DROP COLUMN last_success_at;
ALTER TABLE provider_health DROP COLUMN success_requests;
ALTER TABLE settlements DROP COLUMN settled_at;
ALTER TABLE settlements DROP COLUMN actual_amount_minor;
ALTER TABLE webhook_relay_jobs DROP COLUMN response_body;
ALTER TABLE webhook_relay_jobs DROP COLUMN http_status;
ALTER TABLE webhook_relay_jobs DROP COLUMN event_id;
ALTER TABLE webhook_relay_jobs DROP COLUMN merchant_id;
