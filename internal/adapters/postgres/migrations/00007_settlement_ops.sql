-- +goose Up
ALTER TABLE settlements ADD COLUMN approval_required BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE settlements ADD COLUMN approved_by UUID;
ALTER TABLE settlements ADD COLUMN approved_at TIMESTAMPTZ;
ALTER TABLE settlements ADD COLUMN actual_fee_minor BIGINT NOT NULL DEFAULT 0;

CREATE TABLE webhook_relay_jobs (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), url TEXT NOT NULL, provider TEXT NOT NULL, signature TEXT NOT NULL DEFAULT '', payload BYTEA NOT NULL, attempts INT NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '', next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(), locked_until TIMESTAMPTZ, dead_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), completed_at TIMESTAMPTZ);
CREATE INDEX idx_webhook_relay_due ON webhook_relay_jobs(next_attempt_at) WHERE completed_at IS NULL;

CREATE TABLE provider_health (
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    total_requests BIGINT NOT NULL DEFAULT 0,
    failed_requests BIGINT NOT NULL DEFAULT 0,
    consecutive_failures INT NOT NULL DEFAULT 0,
    last_latency_ms BIGINT NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    is_healthy BOOLEAN NOT NULL DEFAULT true,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (merchant_id, provider)
);

CREATE TABLE settlement_reconciliation_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'completed',
    total_rows INT NOT NULL DEFAULT 0,
    matched_rows INT NOT NULL DEFAULT 0,
    mismatch_rows INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE settlement_reconciliation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id UUID NOT NULL REFERENCES settlement_reconciliation_runs(id) ON DELETE CASCADE,
    settlement_id UUID REFERENCES settlements(id) ON DELETE SET NULL,
    provider_reference TEXT NOT NULL,
    expected_amount_minor BIGINT NOT NULL DEFAULT 0,
    actual_amount_minor BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'NGN',
    result TEXT NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    raw JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_settlement_reconciliation_merchant_created ON settlement_reconciliation_runs (merchant_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS settlement_reconciliation_items;
DROP TABLE IF EXISTS settlement_reconciliation_runs;
DROP TABLE IF EXISTS provider_health;
DROP TABLE IF EXISTS webhook_relay_jobs;
ALTER TABLE settlements DROP COLUMN actual_fee_minor;
ALTER TABLE settlements DROP COLUMN approved_at;
ALTER TABLE settlements DROP COLUMN approved_by;
ALTER TABLE settlements DROP COLUMN approval_required;
