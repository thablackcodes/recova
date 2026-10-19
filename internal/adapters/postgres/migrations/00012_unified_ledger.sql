-- +goose Up
ALTER TABLE ledger_entries
    ADD COLUMN IF NOT EXISTS transaction_id UUID REFERENCES transactions(id) ON DELETE CASCADE;
ALTER TABLE ledger_entries
    ALTER COLUMN settlement_id DROP NOT NULL;
ALTER TABLE ledger_entries
    DROP CONSTRAINT IF EXISTS ledger_entries_settlement_id_entry_type_key;
ALTER TABLE ledger_entries
    DROP CONSTRAINT IF EXISTS ledger_entries_check;
ALTER TABLE ledger_entries
    ADD CONSTRAINT ledger_entries_exactly_one_source
    CHECK ((settlement_id IS NOT NULL)::int + (transaction_id IS NOT NULL)::int = 1);
CREATE UNIQUE INDEX IF NOT EXISTS idx_ledger_settlement_type
    ON ledger_entries(settlement_id,entry_type) WHERE settlement_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_ledger_transaction_type
    ON ledger_entries(transaction_id,entry_type) WHERE transaction_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_ledger_transaction_type;
DROP INDEX IF EXISTS idx_ledger_settlement_type;
ALTER TABLE ledger_entries DROP CONSTRAINT IF EXISTS ledger_entries_exactly_one_source;
DELETE FROM ledger_entries WHERE settlement_id IS NULL;
ALTER TABLE ledger_entries ALTER COLUMN settlement_id SET NOT NULL;
ALTER TABLE ledger_entries ADD CONSTRAINT ledger_entries_settlement_id_entry_type_key UNIQUE(settlement_id,entry_type);
ALTER TABLE ledger_entries DROP COLUMN transaction_id;
