-- name: CreateMerchant :one
INSERT INTO merchants (name, email, webhook_auth_token)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMerchantByID :one
SELECT * FROM merchants WHERE id = $1;

-- name: GetMerchantByEmail :one
SELECT * FROM merchants WHERE email = $1;

-- name: GetMerchantByAuthToken :one
SELECT * FROM merchants WHERE webhook_auth_token = $1;

-- name: ListMerchants :many
SELECT * FROM merchants ORDER BY created_at DESC LIMIT $1 OFFSET $2;
