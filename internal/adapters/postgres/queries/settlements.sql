-- name: CreateSettlement :one
INSERT INTO settlements (
    merchant_id, direction, idempotency_key, provider, provider_reference,
    amount_minor, currency, status, customer_email, customer_phone,
    recipient_name, recipient_account, recipient_bank_code, metadata, raw_response, approval_required
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
RETURNING *;

-- name: GetSettlementByID :one
SELECT * FROM settlements WHERE id = $1;

-- name: GetSettlementByIdempotencyKey :one
SELECT * FROM settlements WHERE merchant_id = $1 AND idempotency_key = $2;

-- name: UpdateSettlementStatus :execrows
UPDATE settlements SET status=$2, failure_code=$3, failure_message=$4, raw_response=$5, updated_at=now()
WHERE id=$1 AND status=$6;

-- name: GetSettlementByProviderReference :one
SELECT * FROM settlements WHERE merchant_id=$1 AND provider=$2 AND provider_reference=$3;

-- name: SetSettlementProvider :exec
UPDATE settlements SET provider=$2, provider_reference=$3, updated_at=now() WHERE id=$1;

-- name: ApproveSettlementPayout :execrows
UPDATE settlements SET status='created', approved_by=$2, approved_at=now(), updated_at=now()
WHERE id=$1 AND direction='payout' AND status='awaiting_approval' AND approval_required=true;


-- name: ListSettlementsByMerchant :many
SELECT * FROM settlements WHERE merchant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3;
