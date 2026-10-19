-- +goose Up
-- +goose StatementBegin
CREATE TABLE disputes (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_disputes_merchant ON disputes (merchant_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_disputes_open_deadline ON disputes (respond_by)
    WHERE status IN ('received', 'evidence_required');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_disputes_transaction ON disputes (transaction_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE dispute_evidence (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_dispute_evidence_dispute ON dispute_evidence (dispute_id, created_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE settlement_imports (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_settlement_imports_merchant ON settlement_imports (merchant_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE settlement_entries (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_settlement_entries_import ON settlement_entries (import_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_settlement_entries_merchant_ref ON settlement_entries (merchant_id, provider_reference);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE reconciliation_runs (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id        UUID NOT NULL REFERENCES merchants(id),
    import_id          UUID REFERENCES settlement_imports(id) ON DELETE CASCADE,
    status             TEXT NOT NULL DEFAULT 'completed',
    matched_count      INT NOT NULL DEFAULT 0,
    discrepancy_count  INT NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at       TIMESTAMPTZ
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_recon_runs_merchant ON reconciliation_runs (merchant_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE reconciliation_discrepancies (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_recon_discrepancies_merchant ON reconciliation_discrepancies (merchant_id, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS reconciliation_discrepancies;
DROP TABLE IF EXISTS reconciliation_runs;
DROP TABLE IF EXISTS settlement_entries;
DROP TABLE IF EXISTS settlement_imports;
DROP TABLE IF EXISTS dispute_evidence;
DROP TABLE IF EXISTS disputes;
-- +goose StatementEnd
