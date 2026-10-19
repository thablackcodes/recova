package dtos

import (
	"time"

	domain "recova/internal/domain/apikey"
)

type KeyResponse struct {
	ID         string     `json:"id"`
	MerchantID string     `json:"merchant_id"`
	Label      string     `json:"label"`
	Prefix     string     `json:"prefix"`
	Scopes     []string   `json:"scopes"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type CreateResponse struct {
	Key   KeyResponse `json:"key"`
	Token string      `json:"token"`
}

func FromKey(k *domain.Key) KeyResponse {
	if k == nil {
		return KeyResponse{}
	}
	return KeyResponse{
		ID: k.ID, MerchantID: k.MerchantID, Label: k.Label, Prefix: k.Prefix,
		Scopes: k.Scopes, LastUsedAt: k.LastUsedAt, RevokedAt: k.RevokedAt, CreatedAt: k.CreatedAt,
	}
}

func FromKeys(items []*domain.Key) []KeyResponse {
	out := make([]KeyResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromKey(item))
	}
	return out
}
