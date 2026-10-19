package repositories

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/apikey"
)

type APIKeyRepository struct{ q *store.Queries }

func NewAPIKeyRepository(q *store.Queries) *APIKeyRepository { return &APIKeyRepository{q: q} }

var _ apikey.Repository = (*APIKeyRepository)(nil)

func (r *APIKeyRepository) Create(ctx context.Context, k *apikey.Key, tokenHash string) (*apikey.Key, error) {
	scopes, _ := json.Marshal(k.Scopes)
	row, err := r.q.CreateAPIKey(ctx, store.CreateAPIKeyParams{
		MerchantID: k.MerchantID, Label: k.Label, Prefix: k.Prefix, TokenHash: tokenHash, Scopes: scopes,
	})
	if err != nil {
		return nil, err
	}
	return toAPIKey(row), nil
}

func (r *APIKeyRepository) List(ctx context.Context, merchantID string) ([]*apikey.Key, error) {
	rows, err := r.q.ListAPIKeys(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	out := make([]*apikey.Key, 0, len(rows))
	for _, row := range rows {
		out = append(out, toAPIKey(row))
	}
	return out, nil
}

func (r *APIKeyRepository) Revoke(ctx context.Context, merchantID, id string) (*apikey.Key, error) {
	row, err := r.q.RevokeAPIKey(ctx, store.RevokeAPIKeyParams{ID: id, MerchantID: merchantID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return toAPIKey(row), nil
}

func (r *APIKeyRepository) Resolve(ctx context.Context, tokenHash string) (*apikey.Key, error) {
	row, err := r.q.ResolveAPIKey(ctx, tokenHash)
	if err != nil {
		return nil, err
	}
	return toAPIKey(row), nil
}

func toAPIKey(row store.ApiKey) *apikey.Key {
	k := &apikey.Key{
		ID: row.ID, MerchantID: row.MerchantID, Label: row.Label, Prefix: row.Prefix,
		LastUsedAt: row.LastUsedAt, RevokedAt: row.RevokedAt, CreatedAt: row.CreatedAt,
	}
	_ = json.Unmarshal(row.Scopes, &k.Scopes)
	if len(k.Scopes) == 0 {
		k.Scopes = []string{"read"}
	}
	return k
}
