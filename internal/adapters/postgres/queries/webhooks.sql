-- name: CreateWebhookEvent :one
-- Deduplicate on (merchant_id, provider, provider_event_id). A row that was previously
-- stored with an invalid signature but is still unprocessed is upgraded to a
-- valid delivery, so a bad-signature delivery cannot poison the idempotency
-- key for a later legitimate webhook. Duplicates of an already-valid or
-- already-processed event return no rows (treated as duplicates upstream).
INSERT INTO webhook_events (
    merchant_id, provider, provider_event_id, event_type, payload, signature_valid
) VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (merchant_id, provider, provider_event_id) DO UPDATE
SET signature_valid = EXCLUDED.signature_valid,
    payload         = EXCLUDED.payload,
    event_type      = EXCLUDED.event_type
WHERE webhook_events.signature_valid = false
  AND webhook_events.processed_at IS NULL
  AND EXCLUDED.signature_valid = true
RETURNING *;

-- name: GetWebhookEventByID :one
SELECT * FROM webhook_events WHERE id = $1;

-- name: ListUnprocessedWebhookEvents :many
SELECT * FROM webhook_events
WHERE processed_at IS NULL
ORDER BY created_at ASC
LIMIT $1;

-- name: ListMerchantWebhookEvents :many
SELECT * FROM webhook_events
WHERE merchant_id = sqlc.arg(merchant_id)
  AND (sqlc.arg(provider)::text = '' OR provider = sqlc.arg(provider)::text)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: MarkWebhookProcessed :exec
UPDATE webhook_events SET processed_at = now() WHERE id = $1;

-- name: MerchantWebhookStats :many
SELECT provider,
       count(*) FILTER (WHERE signature_valid)::bigint  AS verified,
       count(*) FILTER (WHERE NOT signature_valid)::bigint AS unverified,
       max(created_at) AS last_event_at,
       max(created_at) FILTER (WHERE signature_valid) AS last_verified_at
FROM webhook_events
WHERE merchant_id = $1
GROUP BY provider;

-- name: CreateWebhookDelivery :exec
INSERT INTO webhook_deliveries (
    merchant_id, provider, received_at, source_ip, user_agent,
    body_sha256, body_size, signature_present, signature_valid,
    event_type, provider_event_id, outcome, duplicate
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: ListWebhookDeliveries :many
SELECT * FROM webhook_deliveries
WHERE merchant_id = sqlc.arg(merchant_id)
  AND (sqlc.arg(provider)::text = '' OR provider = sqlc.arg(provider)::text)
ORDER BY received_at DESC, id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: DeliveryStats :many
SELECT provider,
       count(*)::bigint AS deliveries,
       count(*) FILTER (WHERE duplicate)::bigint AS duplicates,
       count(*) FILTER (WHERE NOT signature_valid)::bigint AS unverified
FROM webhook_deliveries
WHERE merchant_id = $1
GROUP BY provider;
