-- +goose Up
CREATE TABLE IF NOT EXISTS incidents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    severity TEXT NOT NULL DEFAULT 'warning',
    status TEXT NOT NULL DEFAULT 'open',
    title TEXT NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    provider TEXT NOT NULL DEFAULT '',
    subject_type TEXT NOT NULL DEFAULT '',
    subject_id TEXT NOT NULL DEFAULT '',
    dedup_key TEXT NOT NULL,
    occurrences INT NOT NULL DEFAULT 1,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    acknowledged_at TIMESTAMPTZ,
    acknowledged_by UUID,
    resolved_at TIMESTAMPTZ,
    resolved_by UUID,
    resolution_note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_incidents_open_dedup ON incidents(merchant_id, dedup_key) WHERE status <> 'resolved';
CREATE INDEX IF NOT EXISTS idx_incidents_merchant_status ON incidents(merchant_id, status, last_seen_at DESC);

CREATE TABLE IF NOT EXISTS alert_rules (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id) ON DELETE CASCADE,
    rules JSONB NOT NULL DEFAULT '[]'::jsonb,
    channels JSONB NOT NULL DEFAULT '["email"]'::jsonb,
    quiet_hours JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS expected_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider TEXT NOT NULL DEFAULT '',
    reference TEXT NOT NULL,
    direction TEXT NOT NULL DEFAULT 'debit',
    amount_minor BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'NGN',
    expected_by TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'awaiting',
    matched_event_id UUID,
    matched_at TIMESTAMPTZ,
    detail TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_expected_payments_ref ON expected_payments(merchant_id, provider, reference, direction);
CREATE INDEX IF NOT EXISTS idx_expected_payments_awaiting ON expected_payments(merchant_id, expected_by) WHERE status = 'awaiting';

-- +goose Down
DROP TABLE IF EXISTS expected_payments;
DROP TABLE IF EXISTS alert_rules;
DROP TABLE IF EXISTS incidents;
