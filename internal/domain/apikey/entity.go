package apikey

import (
	"context"
	"time"
)

type Key struct {
	ID         string     `json:"id"`
	MerchantID string     `json:"merchant_id"`
	Label      string     `json:"label"`
	Prefix     string     `json:"prefix"`
	Scopes     []string   `json:"scopes"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type Repository interface {
	Create(ctx context.Context, k *Key, tokenHash string) (*Key, error)
	List(ctx context.Context, merchantID string) ([]*Key, error)
	Revoke(ctx context.Context, merchantID, id string) (*Key, error)
	Resolve(ctx context.Context, tokenHash string) (*Key, error)
}
