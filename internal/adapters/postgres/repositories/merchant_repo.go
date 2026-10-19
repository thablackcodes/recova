package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/merchant"
)

type MerchantRepository struct {
	q *store.Queries
}

func NewMerchantRepository(q *store.Queries) *MerchantRepository {
	return &MerchantRepository{q: q}
}

var _ merchant.Repository = (*MerchantRepository)(nil)

func (r *MerchantRepository) Create(ctx context.Context, m *merchant.Merchant) error {
	row, err := r.q.CreateMerchant(ctx, store.CreateMerchantParams{
		Name:             m.Name,
		Email:            m.Email,
		WebhookAuthToken: m.WebhookAuthToken,
	})
	if err != nil {
		return err
	}
	m.ID = row.ID
	m.CreatedAt = row.CreatedAt
	m.UpdatedAt = row.UpdatedAt
	return nil
}

func (r *MerchantRepository) GetByID(ctx context.Context, id string) (*merchant.Merchant, error) {
	row, err := r.q.GetMerchantByID(ctx, id)
	if err != nil {
		return nil, mapMerchantErr(err)
	}
	return toDomainMerchant(row), nil
}

func (r *MerchantRepository) GetByEmail(ctx context.Context, email string) (*merchant.Merchant, error) {
	row, err := r.q.GetMerchantByEmail(ctx, email)
	if err != nil {
		return nil, mapMerchantErr(err)
	}
	return toDomainMerchant(row), nil
}

func (r *MerchantRepository) GetByAuthToken(ctx context.Context, token string) (*merchant.Merchant, error) {
	row, err := r.q.GetMerchantByAuthToken(ctx, token)
	if err != nil {
		return nil, mapMerchantErr(err)
	}
	return toDomainMerchant(row), nil
}

func (r *MerchantRepository) UpsertGateway(ctx context.Context, g *merchant.Gateway) error {
	row, err := r.q.CreateMerchantGateway(ctx, store.CreateMerchantGatewayParams{
		MerchantID:           g.MerchantID,
		Provider:             g.Provider,
		WebhookSecret:        g.WebhookSecret,
		SecretKey:            g.SecretKey,
		DownstreamWebhookUrl: g.DownstreamWebhookURL,
	})
	if err != nil {
		return err
	}
	g.ID = row.ID
	g.CreatedAt = row.CreatedAt
	return nil
}

func (r *MerchantRepository) GetGateway(ctx context.Context, merchantID, provider string) (*merchant.Gateway, error) {
	row, err := r.q.GetMerchantGateway(ctx, store.GetMerchantGatewayParams{
		MerchantID: merchantID,
		Provider:   provider,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, merchant.ErrGatewayNotFound
		}
		return nil, err
	}
	return toDomainGateway(row), nil
}

func (r *MerchantRepository) ListGateways(ctx context.Context, merchantID string) ([]*merchant.Gateway, error) {
	rows, err := r.q.ListMerchantGateways(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	out := make([]*merchant.Gateway, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainGateway(row))
	}
	return out, nil
}

func (r *MerchantRepository) SetGatewayActive(ctx context.Context, merchantID, provider string, active bool) error {
	return r.q.SetMerchantGatewayActive(ctx, store.SetMerchantGatewayActiveParams{
		MerchantID: merchantID,
		Provider:   provider,
		IsActive:   active,
	})
}

func mapMerchantErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return merchant.ErrNotFound
	}
	return err
}

func toDomainMerchant(row store.Merchant) *merchant.Merchant {
	return &merchant.Merchant{
		ID:               row.ID,
		Name:             row.Name,
		Email:            row.Email,
		WebhookAuthToken: row.WebhookAuthToken,
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func toDomainGateway(row store.MerchantGateway) *merchant.Gateway {
	return &merchant.Gateway{
		ID:                   row.ID,
		MerchantID:           row.MerchantID,
		Provider:             row.Provider,
		WebhookSecret:        row.WebhookSecret,
		SecretKey:            row.SecretKey,
		IsActive:             row.IsActive,
		DownstreamWebhookURL: row.DownstreamWebhookUrl,
		CreatedAt:            row.CreatedAt,
	}
}
