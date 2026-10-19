-- name: CreateDispute :one
INSERT INTO disputes (
    merchant_id, transaction_id, provider, provider_dispute_id, provider_reference,
    amount_minor, currency, status, reason_code, reason, respond_by, metadata
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
ON CONFLICT (provider, provider_dispute_id) DO UPDATE
SET reason_code = EXCLUDED.reason_code,
    reason      = EXCLUDED.reason,
    respond_by  = COALESCE(EXCLUDED.respond_by, disputes.respond_by),
    updated_at  = now()
RETURNING *;

-- name: GetDisputeByID :one
SELECT * FROM disputes WHERE id = $1;

-- name: GetDisputeByProviderDisputeID :one
SELECT * FROM disputes WHERE provider = $1 AND provider_dispute_id = $2;

-- name: ListDisputesByMerchant :many
SELECT * FROM disputes
WHERE merchant_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListOpenDisputesDueBefore :many
SELECT * FROM disputes
WHERE status IN ('received', 'evidence_required')
  AND respond_by IS NOT NULL
  AND respond_by <= $1
ORDER BY respond_by ASC
LIMIT $2;

-- name: UpdateDisputeStatus :execrows
UPDATE disputes
SET status = $3, updated_at = now()
WHERE id = $1 AND status = $2;

-- name: SetDisputeRespondBy :exec
UPDATE disputes
SET respond_by = $2, updated_at = now()
WHERE id = $1;

-- name: MarkDisputeEvidenceSubmitted :execrows
UPDATE disputes
SET evidence_submitted_at = $2,
    status = CASE WHEN status IN ('received', 'evidence_required') THEN 'under_review' ELSE status END,
    updated_at = now()
WHERE id = $1;

-- name: ResolveDispute :execrows
UPDATE disputes
SET status = $2,
    outcome = $3,
    recovered_amount_minor = $4,
    resolved_at = $5,
    updated_at = now()
WHERE id = $1 AND resolved_at IS NULL;

-- name: CountOpenDisputes :one
SELECT COUNT(*)::bigint AS open_count
FROM disputes
WHERE merchant_id = $1
  AND status IN ('received', 'evidence_required', 'under_review');

-- name: DisputeSummary :one
SELECT
    COUNT(*)::bigint                                              AS total_count,
    COALESCE(SUM(amount_minor), 0)::bigint                        AS total_amount_minor,
    COALESCE(SUM(recovered_amount_minor), 0)::bigint              AS recovered_amount_minor,
    COUNT(*) FILTER (WHERE status = 'won')::bigint               AS won_count,
    COUNT(*) FILTER (WHERE status = 'lost')::bigint              AS lost_count,
    COUNT(*) FILTER (WHERE status IN ('received', 'evidence_required', 'under_review'))::bigint AS open_count
FROM disputes
WHERE merchant_id = $1;

-- name: CreateDisputeEvidence :one
INSERT INTO dispute_evidence (
    dispute_id, kind, label, content_type, content, url, source
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListDisputeEvidence :many
SELECT * FROM dispute_evidence
WHERE dispute_id = $1
ORDER BY created_at ASC;

-- name: CountDisputeEvidence :one
SELECT COUNT(*)::bigint AS evidence_count
FROM dispute_evidence
WHERE dispute_id = $1;
