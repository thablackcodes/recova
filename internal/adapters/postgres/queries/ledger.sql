-- name: CreateLedgerEntry :one
INSERT INTO ledger_entries (merchant_id, settlement_id, provider, entry_type, direction, amount_minor, currency, reference, metadata)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT DO NOTHING RETURNING *;

-- name: CreateTransactionLedgerEntry :one
INSERT INTO ledger_entries (merchant_id, transaction_id, provider, entry_type, direction, amount_minor, currency, reference, metadata)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (transaction_id, entry_type) WHERE transaction_id IS NOT NULL DO NOTHING RETURNING *;

-- name: ListLedgerEntriesBySettlement :many
SELECT * FROM ledger_entries WHERE settlement_id=$1 ORDER BY created_at ASC;

-- name: ListLedgerEntriesByMerchant :many
SELECT * FROM ledger_entries WHERE merchant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;
