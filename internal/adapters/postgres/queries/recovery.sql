-- name: CreateRecoveryJob :one
INSERT INTO recovery_jobs (
    transaction_id, recovery_type, scheduled_at, max_attempts
) VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetRecoveryJobByID :one
SELECT * FROM recovery_jobs WHERE id = $1;

-- name: ListRecoveryJobsByTransaction :many
SELECT * FROM recovery_jobs
WHERE transaction_id = $1
ORDER BY created_at ASC;

-- name: ListRecoveryJobsByMerchant :many
SELECT r.* FROM recovery_jobs r
JOIN transactions t ON t.id = r.transaction_id
WHERE t.merchant_id = $1
ORDER BY r.scheduled_at DESC
LIMIT $2 OFFSET $3;

-- name: ClaimDueRecoveryJobs :many
WITH due AS (
    SELECT id FROM recovery_jobs
    WHERE status = 'pending' AND scheduled_at <= now()
    ORDER BY scheduled_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE recovery_jobs r
SET status = 'processing', attempted_at = now()
FROM due
WHERE r.id = due.id
RETURNING r.*;

-- name: CompleteRecoveryJob :exec
UPDATE recovery_jobs
SET status = 'completed', attempted_at = now(), attempt_count = attempt_count + 1
WHERE id = $1;

-- name: RescheduleRecoveryJob :exec
UPDATE recovery_jobs
SET status = 'pending',
    attempt_count = attempt_count + 1,
    scheduled_at = $2,
    last_error = $3
WHERE id = $1;

-- name: ExhaustRecoveryJob :exec
UPDATE recovery_jobs
SET status = 'exhausted', attempt_count = attempt_count + 1, last_error = $2
WHERE id = $1;

-- name: CancelRecoveryJob :execrows
UPDATE recovery_jobs
SET status = 'cancelled'
WHERE id = $1 AND status = 'pending';

-- name: CountPendingRecoveryJobs :one
SELECT COUNT(*)::bigint AS pending_count
FROM recovery_jobs
WHERE status = 'pending';
