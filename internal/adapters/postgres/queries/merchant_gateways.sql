-- name: CreateMerchantGateway :one
INSERT INTO merchant_gateways (merchant_id, provider, webhook_secret, secret_key, downstream_webhook_url)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (merchant_id, provider) DO UPDATE
SET webhook_secret = EXCLUDED.webhook_secret,
    secret_key = EXCLUDED.secret_key,
    is_active = true
RETURNING *;

-- name: GetMerchantGateway :one
SELECT * FROM merchant_gateways WHERE merchant_id = $1 AND provider = $2;

-- name: ListMerchantGateways :many
SELECT * FROM merchant_gateways WHERE merchant_id = $1 ORDER BY provider ASC;

-- name: SetMerchantGatewayActive :exec
UPDATE merchant_gateways SET is_active = $3 WHERE merchant_id = $1 AND provider = $2;
