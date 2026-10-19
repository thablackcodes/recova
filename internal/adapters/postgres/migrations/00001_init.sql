-- +goose Up
-- +goose StatementBegin
CREATE TABLE merchants (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT NOT NULL,
    email               TEXT NOT NULL UNIQUE,
    webhook_auth_token  TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE merchant_gateways (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id     UUID NOT NULL REFERENCES merchants(id) ON DELETE CASCADE,
    provider        TEXT NOT NULL,
    webhook_secret  TEXT NOT NULL,
    secret_key      TEXT NOT NULL DEFAULT '',
    is_active       BOOLEAN NOT NULL DEFAULT true,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (merchant_id, provider)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE transactions (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_transactions_status ON transactions (status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_transactions_merchant_created ON transactions (merchant_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_transactions_pending ON transactions (updated_at) WHERE status = 'pending_payment';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE transaction_attempts (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_attempts_provider_ref ON transaction_attempts (provider, provider_reference);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE webhook_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_id         UUID NOT NULL REFERENCES merchants(id),
    provider            TEXT NOT NULL,
    provider_event_id   TEXT NOT NULL,
    event_type          TEXT NOT NULL,
    payload             JSONB NOT NULL,
    signature_valid     BOOLEAN NOT NULL,
    processed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (provider, provider_event_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_webhook_unprocessed ON webhook_events (created_at) WHERE processed_at IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE recovery_jobs (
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_recovery_pending ON recovery_jobs (scheduled_at) WHERE status = 'pending';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_recovery_transaction ON recovery_jobs (transaction_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE outbox_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_type  TEXT NOT NULL,
    aggregate_id    UUID NOT NULL,
    event_type      TEXT NOT NULL,
    payload         JSONB NOT NULL,
    published_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_outbox_unpublished ON outbox_events (created_at) WHERE published_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS outbox_events;
DROP TABLE IF EXISTS recovery_jobs;
DROP TABLE IF EXISTS webhook_events;
DROP TABLE IF EXISTS transaction_attempts;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS merchant_gateways;
DROP TABLE IF EXISTS merchants;
-- +goose StatementEnd
