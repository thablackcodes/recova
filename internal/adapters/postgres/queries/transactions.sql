-- name: CreateTransaction :one
INSERT INTO transactions (
    merchant_id, idempotency_key, amount_minor, currency, status,
    current_provider, customer_email, customer_phone, metadata
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetTransactionByID :one
SELECT * FROM transactions WHERE id = $1;

-- name: GetTransactionByIdempotencyKey :one
SELECT * FROM transactions WHERE merchant_id = $1 AND idempotency_key = $2;

-- name: UpdateTransactionStatus :execrows
UPDATE transactions
SET status = sqlc.arg(new_status), updated_at = now()
WHERE id = sqlc.arg(id) AND status = sqlc.arg(old_status);

-- name: SetTransactionProvider :exec
UPDATE transactions
SET current_provider = $2, updated_at = now()
WHERE id = $1;

-- name: SetTransactionCustomerContact :exec
UPDATE transactions
SET customer_email = $2, customer_phone = $3, updated_at = now()
WHERE id = $1;

-- name: ListTransactionsByMerchant :many
SELECT * FROM transactions
WHERE merchant_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPendingTransactionsOlderThan :many
SELECT * FROM transactions
WHERE status = 'pending_payment' AND updated_at < $1
ORDER BY updated_at ASC
LIMIT $2;

-- name: ListFailedTransactionsOlderThan :many
SELECT * FROM transactions
WHERE status = 'failed' AND updated_at < $1
ORDER BY updated_at ASC
LIMIT $2;

-- name: CountTransactionsByStatus :many
SELECT status, COUNT(*)::bigint AS count
FROM transactions
GROUP BY status;

-- name: ListReconciliableTransactions :many
SELECT * FROM transactions
WHERE merchant_id = $1
  AND status IN ('payment_confirmed', 'completed')
  AND updated_at >= $2
  AND updated_at < $3
ORDER BY updated_at ASC;

-- name: GetMerchantSummary :one
SELECT
    COUNT(*)::bigint                                                        AS total_count,
    COALESCE(SUM(amount_minor), 0)::bigint                                  AS total_volume_minor,
    COUNT(*) FILTER (WHERE status IN ('payment_confirmed','completed'))::bigint AS success_count,
    COUNT(*) FILTER (WHERE status = 'failed')::bigint                       AS failed_count,
    COUNT(*) FILTER (WHERE status = 'recovery_scheduled')::bigint           AS recovery_count
FROM transactions
WHERE merchant_id = $1;

-- name: GetRecoveredSummary :one
SELECT
    COALESCE(SUM(t.amount_minor), 0)::bigint AS recovered_volume_minor,
    COUNT(DISTINCT t.id)::bigint             AS recovered_count
FROM transactions t
JOIN recovery_jobs r ON r.transaction_id = t.id
WHERE t.merchant_id = $1 AND r.status = 'completed';
