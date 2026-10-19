-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS idx_ledger_observed_event_unique
    ON ledger_entries (merchant_id, provider, reference, entry_type)
    WHERE settlement_id IS NULL AND transaction_id IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_ledger_observed_event_unique;
