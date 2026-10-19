-- +goose Up
-- Observed provider events are recorded in the ledger without a settlement or
-- transaction source (both columns NULL); see idx_ledger_observed_event_unique
-- in migration 00014. The original constraint required exactly one source and
-- therefore rejected every observed entry, so relax it to allow zero or one.
ALTER TABLE ledger_entries
    DROP CONSTRAINT IF EXISTS ledger_entries_exactly_one_source;
ALTER TABLE ledger_entries
    ADD CONSTRAINT ledger_entries_exactly_one_source
    CHECK ((settlement_id IS NOT NULL)::int + (transaction_id IS NOT NULL)::int <= 1);

-- +goose Down
ALTER TABLE ledger_entries
    DROP CONSTRAINT IF EXISTS ledger_entries_exactly_one_source;
ALTER TABLE ledger_entries
    ADD CONSTRAINT ledger_entries_exactly_one_source
    CHECK ((settlement_id IS NOT NULL)::int + (transaction_id IS NOT NULL)::int = 1);
