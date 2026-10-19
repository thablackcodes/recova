package merchant

import "context"

type Repository interface {
	Create(ctx context.Context, m *Merchant) error
	GetByID(ctx context.Context, id string) (*Merchant, error)
	GetByEmail(ctx context.Context, email string) (*Merchant, error)
	GetByAuthToken(ctx context.Context, token string) (*Merchant, error)

	UpsertGateway(ctx context.Context, g *Gateway) error
	GetGateway(ctx context.Context, merchantID, provider string) (*Gateway, error)
	ListGateways(ctx context.Context, merchantID string) ([]*Gateway, error)
	SetGatewayActive(ctx context.Context, merchantID, provider string, active bool) error
}
