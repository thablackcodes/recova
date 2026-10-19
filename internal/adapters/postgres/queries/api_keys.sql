-- name: CreateAPIKey :one
INSERT INTO api_keys (merchant_id, label, prefix, token_hash, scopes)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListAPIKeys :many
SELECT * FROM api_keys WHERE merchant_id = $1 ORDER BY created_at DESC;

-- name: RevokeAPIKey :one
UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND merchant_id = $2 AND revoked_at IS NULL RETURNING *;

-- name: ResolveAPIKey :one
UPDATE api_keys SET last_used_at = now()
WHERE token_hash = $1 AND revoked_at IS NULL
RETURNING *;
