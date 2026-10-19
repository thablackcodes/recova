-- Recova consolidated schema.
--
-- This file is the canonical DDL consumed by sqlc. It is kept in lock-step with
-- the goose migrations in ./migrations. All monetary values are BIGINT minor
-- units (kobo). No FLOAT, REAL, or NUMERIC for money.

CREATE TABLE IF NOT EXISTS merchants (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT NOT NULL,
    email               TEXT NOT NULL UNIQUE,
    password_hash       TEXT NOT NULL DEFAULT '',
    is_verified         BOOLEAN NOT NULL DEFAULT false,
    is_active           BOOLEAN NOT NULL DEFAULT true,
    webhook_auth_token  TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth_otps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    purpose TEXT NOT NULL,
    code_hash TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, purpose)
);

CREATE TABLE IF NOT EXISTS auth_security_states (
    merchant_id UUID PRIMARY KEY REFERENCES merchants(id),
    password_attempts INT NOT NULL DEFAULT 0,
    password_attempts_reset_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth_devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id),
    ip_address TEXT NOT NULL DEFAULT '',
    headers JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS auth_refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS merchant_gateways (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider        TEXT NOT NULL,
    webhook_secret  TEXT NOT NULL,
    secret_key      TEXT NOT NULL DEFAULT '',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    downstream_webhook_url TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, provider)
);

CREATE TABLE IF NOT EXISTS transactions (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    idempotency_key     TEXT NOT NULL,
    amount_minor        BIGINT NOT NULL,
    currency            TEXT NOT NULL DEFAULT 'NGN',
    status              TEXT NOT NULL,
    current_provider    TEXT,
    customer_email      TEXT,
    customer_phone      TEXT,
    metadata            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, idempotency_key)
);

CREATE TABLE IF NOT EXISTS settlements (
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

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    settlement_id UUID REFERENCES settlements(id) ON DELETE CASCADE,
    transaction_id UUID REFERENCES transactions(id) ON DELETE CASCADE,
    provider TEXT NOT NULL DEFAULT '',
    entry_type TEXT NOT NULL,
    direction TEXT NOT NULL CHECK (direction IN ('credit','debit')),
    amount_minor BIGINT NOT NULL CHECK (amount_minor >= 0),
    currency TEXT NOT NULL DEFAULT 'NGN',
    reference TEXT NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((settlement_id IS NOT NULL)::int + (transaction_id IS NOT NULL)::int <= 1)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ledger_settlement_type ON ledger_entries(settlement_id,entry_type) WHERE settlement_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_ledger_transaction_type ON ledger_entries(transaction_id,entry_type) WHERE transaction_id IS NOT NULL;

ALTER TABLE settlements ADD COLUMN IF NOT EXISTS approval_required BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS approved_by UUID;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS actual_fee_minor BIGINT NOT NULL DEFAULT 0;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS actual_amount_minor BIGINT NOT NULL DEFAULT 0;
ALTER TABLE settlements ADD COLUMN IF NOT EXISTS settled_at TIMESTAMPTZ;
CREATE TABLE IF NOT EXISTS provider_health (merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, provider TEXT NOT NULL, total_requests BIGINT NOT NULL DEFAULT 0, failed_requests BIGINT NOT NULL DEFAULT 0, success_requests BIGINT NOT NULL DEFAULT 0, consecutive_failures INT NOT NULL DEFAULT 0, last_latency_ms BIGINT NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '', is_healthy BOOLEAN NOT NULL DEFAULT true, last_success_at TIMESTAMPTZ, disabled_at TIMESTAMPTZ, updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY (merchant_id,provider));
CREATE TABLE IF NOT EXISTS settlement_reconciliation_runs (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, provider TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'completed', total_rows INT NOT NULL DEFAULT 0, matched_rows INT NOT NULL DEFAULT 0, mismatch_rows INT NOT NULL DEFAULT 0, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS settlement_reconciliation_items (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), run_id UUID NOT NULL REFERENCES settlement_reconciliation_runs(id) ON DELETE CASCADE, settlement_id UUID REFERENCES settlements(id) ON DELETE SET NULL, provider_reference TEXT NOT NULL, expected_amount_minor BIGINT NOT NULL DEFAULT 0, actual_amount_minor BIGINT NOT NULL DEFAULT 0, currency TEXT NOT NULL DEFAULT 'NGN', result TEXT NOT NULL, detail TEXT NOT NULL DEFAULT '', raw JSONB NOT NULL DEFAULT '{}'::jsonb, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS webhook_relay_jobs (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), url TEXT NOT NULL, provider TEXT NOT NULL, signature TEXT NOT NULL DEFAULT '', payload BYTEA NOT NULL, attempts INT NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '', next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(), locked_until TIMESTAMPTZ, dead_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), completed_at TIMESTAMPTZ);
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS merchant_id UUID REFERENCES merchants(id) ON DELETE CASCADE;
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS event_id TEXT NOT NULL DEFAULT '';
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS http_status INT NOT NULL DEFAULT 0;
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS response_body TEXT NOT NULL DEFAULT '';
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS replay_number INT NOT NULL DEFAULT 0;
ALTER TABLE webhook_relay_jobs ADD COLUMN IF NOT EXISTS replay_of_id UUID REFERENCES webhook_relay_jobs(id);
CREATE TABLE IF NOT EXISTS merchant_provider_routes (merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, provider TEXT NOT NULL, currency TEXT NOT NULL, min_amount_minor BIGINT NOT NULL DEFAULT 0, max_amount_minor BIGINT NOT NULL DEFAULT 0, priority INT NOT NULL DEFAULT 100, fee_bps INT NOT NULL DEFAULT 0, fee_fixed_minor BIGINT NOT NULL DEFAULT 0, enabled BOOLEAN NOT NULL DEFAULT true, PRIMARY KEY (merchant_id,provider,currency));
CREATE TABLE IF NOT EXISTS merchant_payout_policies (merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, currency TEXT NOT NULL DEFAULT 'NGN', daily_limit_minor BIGINT NOT NULL DEFAULT 0, hourly_count_limit INT NOT NULL DEFAULT 0, require_approval BOOLEAN NOT NULL DEFAULT false, approval_threshold_minor BIGINT NOT NULL DEFAULT 0, updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY(merchant_id,currency));
CREATE TABLE IF NOT EXISTS payout_reservations (merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, reference TEXT NOT NULL, currency TEXT NOT NULL DEFAULT 'NGN', amount_minor BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY(merchant_id,reference));
CREATE TABLE IF NOT EXISTS settlement_webhook_monitor (settlement_id UUID PRIMARY KEY REFERENCES settlements(id) ON DELETE CASCADE, webhook_received_at TIMESTAMPTZ, missing_alerted_at TIMESTAMPTZ);
CREATE TABLE IF NOT EXISTS merchant_beneficiaries (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, provider TEXT NOT NULL, name TEXT NOT NULL, account_number TEXT NOT NULL, bank_code TEXT NOT NULL, bank_name TEXT NOT NULL DEFAULT '', currency TEXT NOT NULL DEFAULT 'NGN', verified_name TEXT NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(merchant_id,provider,account_number,bank_code));
CREATE TABLE IF NOT EXISTS settlement_audit_events (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE, settlement_id UUID REFERENCES settlements(id) ON DELETE SET NULL, actor_id TEXT NOT NULL DEFAULT '', event_type TEXT NOT NULL, details JSONB NOT NULL DEFAULT '{}'::jsonb, created_at TIMESTAMPTZ NOT NULL DEFAULT now());

CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions (status);
CREATE INDEX IF NOT EXISTS idx_transactions_merchant_created ON transactions (merchant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_pending ON transactions (updated_at) WHERE status = 'pending_payment';

CREATE TABLE IF NOT EXISTS transaction_attempts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id      UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    attempt_number      INT NOT NULL,
    provider            TEXT NOT NULL,
    provider_reference  TEXT,
    status              TEXT NOT NULL,
    failure_code        TEXT,
    failure_message     TEXT,
    raw_response        JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (transaction_id, attempt_number)
);

CREATE INDEX IF NOT EXISTS idx_attempts_provider_ref ON transaction_attempts (provider, provider_reference);

CREATE TABLE IF NOT EXISTS webhook_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    provider            TEXT NOT NULL,
    provider_event_id   TEXT NOT NULL,
    event_type          TEXT NOT NULL,
    payload             JSONB NOT NULL,
    signature_valid     BOOLEAN NOT NULL,
    processed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, provider, provider_event_id)
);

CREATE INDEX IF NOT EXISTS idx_webhook_unprocessed ON webhook_events (created_at) WHERE processed_at IS NULL;

CREATE TABLE IF NOT EXISTS webhook_deliveries (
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

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_merchant_time ON webhook_deliveries (merchant_id, received_at DESC);
CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_provider_hash ON webhook_deliveries (provider, body_sha256);
CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_merchant_provider ON webhook_deliveries (merchant_id, provider, received_at DESC);

CREATE TABLE IF NOT EXISTS recovery_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id  UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    recovery_type   TEXT NOT NULL,
    scheduled_at    TIMESTAMPTZ NOT NULL,
    attempted_at    TIMESTAMPTZ,
    status          TEXT NOT NULL DEFAULT 'pending',
    attempt_count   INT NOT NULL DEFAULT 0,
    max_attempts    INT NOT NULL DEFAULT 3,
    last_error      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_recovery_pending ON recovery_jobs (scheduled_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_recovery_transaction ON recovery_jobs (transaction_id);

CREATE TABLE IF NOT EXISTS outbox_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type  TEXT NOT NULL,
    aggregate_id    UUID NOT NULL,
    event_type      TEXT NOT NULL,
    payload         JSONB NOT NULL,
    published_at    TIMESTAMPTZ,
    attempts        INT NOT NULL DEFAULT 0,
    max_attempts    INT NOT NULL DEFAULT 5,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_error      TEXT NOT NULL DEFAULT '',
    dead_at         TIMESTAMPTZ,
    locked_until    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_outbox_unpublished ON outbox_events (created_at) WHERE published_at IS NULL;

-- ---------------------------------------------------------------------------
-- Disputes and chargebacks
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS disputes (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id             UUID NOT NULL REFERENCES merchants(id),
    transaction_id          UUID REFERENCES transactions(id),
    provider                TEXT NOT NULL,
    provider_dispute_id     TEXT NOT NULL,
    provider_reference      TEXT NOT NULL DEFAULT '',
    amount_minor            BIGINT NOT NULL,
    currency                TEXT NOT NULL DEFAULT 'NGN',
    status                  TEXT NOT NULL,
    reason_code             TEXT NOT NULL DEFAULT '',
    reason                  TEXT NOT NULL DEFAULT '',
    respond_by              TIMESTAMPTZ,
    evidence_submitted_at   TIMESTAMPTZ,
    resolved_at             TIMESTAMPTZ,
    outcome                 TEXT NOT NULL DEFAULT '',
    recovered_amount_minor  BIGINT NOT NULL DEFAULT 0,
    metadata                JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_dispute_id)
);

CREATE INDEX IF NOT EXISTS idx_disputes_merchant ON disputes (merchant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_disputes_open_deadline ON disputes (respond_by)
    WHERE status IN ('received', 'evidence_required');
CREATE INDEX IF NOT EXISTS idx_disputes_transaction ON disputes (transaction_id);

CREATE TABLE IF NOT EXISTS dispute_evidence (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dispute_id    UUID NOT NULL REFERENCES disputes(id) ON DELETE CASCADE,
    kind          TEXT NOT NULL,
    label         TEXT NOT NULL DEFAULT '',
    content_type  TEXT NOT NULL DEFAULT 'text/plain',
    content       TEXT NOT NULL DEFAULT '',
    url           TEXT NOT NULL DEFAULT '',
    source        TEXT NOT NULL DEFAULT 'system',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_dispute_evidence_dispute ON dispute_evidence (dispute_id, created_at);

-- ---------------------------------------------------------------------------
-- Automated reconciliation
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS settlement_imports (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id   UUID NOT NULL REFERENCES merchants(id),
    provider      TEXT NOT NULL DEFAULT '',
    source        TEXT NOT NULL DEFAULT 'upload',
    filename      TEXT NOT NULL DEFAULT '',
    period_start  TIMESTAMPTZ,
    period_end    TIMESTAMPTZ,
    row_count     INT NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'processing',
    error         TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_settlement_imports_merchant ON settlement_imports (merchant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS settlement_entries (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    import_id           UUID NOT NULL REFERENCES settlement_imports(id) ON DELETE CASCADE,
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    provider            TEXT NOT NULL DEFAULT '',
    provider_reference  TEXT NOT NULL DEFAULT '',
    gross_minor         BIGINT NOT NULL DEFAULT 0,
    fee_minor           BIGINT NOT NULL DEFAULT 0,
    net_minor           BIGINT NOT NULL DEFAULT 0,
    currency            TEXT NOT NULL DEFAULT 'NGN',
    settled_at          TIMESTAMPTZ,
    raw                 JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_settlement_entries_import ON settlement_entries (import_id);
CREATE INDEX IF NOT EXISTS idx_settlement_entries_merchant_ref ON settlement_entries (merchant_id, provider_reference);

CREATE TABLE IF NOT EXISTS reconciliation_runs (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id        UUID NOT NULL REFERENCES merchants(id),
    import_id          UUID REFERENCES settlement_imports(id) ON DELETE CASCADE,
    status             TEXT NOT NULL DEFAULT 'completed',
    matched_count      INT NOT NULL DEFAULT 0,
    discrepancy_count  INT NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at       TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_recon_runs_merchant ON reconciliation_runs (merchant_id, created_at DESC);

CREATE TABLE IF NOT EXISTS reconciliation_discrepancies (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id              UUID NOT NULL REFERENCES reconciliation_runs(id) ON DELETE CASCADE,
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    transaction_id      UUID REFERENCES transactions(id),
    settlement_entry_id UUID REFERENCES settlement_entries(id) ON DELETE CASCADE,
    provider_reference  TEXT NOT NULL DEFAULT '',
    kind                TEXT NOT NULL,
    expected_minor      BIGINT NOT NULL DEFAULT 0,
    actual_minor        BIGINT NOT NULL DEFAULT 0,
    difference_minor    BIGINT NOT NULL DEFAULT 0,
    detail              TEXT NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_recon_discrepancies_merchant ON reconciliation_discrepancies (merchant_id, created_at DESC);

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
    channel_config JSONB NOT NULL DEFAULT '{}'::jsonb,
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

CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    label TEXT NOT NULL DEFAULT '',
    prefix TEXT NOT NULL DEFAULT '',
    token_hash TEXT NOT NULL UNIQUE,
    scopes JSONB NOT NULL DEFAULT '["read"]'::jsonb,
    last_used_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_api_keys_merchant ON api_keys (merchant_id, created_at DESC);
