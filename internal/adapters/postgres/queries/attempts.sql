-- name: CreateAttempt :one
INSERT INTO transaction_attempts (
    transaction_id, attempt_number, provider, provider_reference,
    status, failure_code, failure_message, raw_response
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetAttemptByID :one
SELECT * FROM transaction_attempts WHERE id = $1;

-- name: ListAttemptsByTransaction :many
SELECT * FROM transaction_attempts
WHERE transaction_id = $1
ORDER BY attempt_number ASC;

-- name: GetAttemptByProviderReference :one
SELECT * FROM transaction_attempts
WHERE provider = $1 AND provider_reference = $2;

-- name: CountAttemptsByTransaction :one
SELECT COUNT(*)::bigint AS attempt_count
FROM transaction_attempts
WHERE transaction_id = $1;

-- name: NextAttemptNumber :one
SELECT COALESCE(MAX(attempt_number), 0)::int + 1 AS next_attempt_number
FROM transaction_attempts
WHERE transaction_id = $1;

-- name: UpdateAttemptResult :exec
UPDATE transaction_attempts
SET status = $2, failure_code = $3, failure_message = $4, raw_response = $5
WHERE id = $1;
