package settlement

import "context"

type Repository interface {
	Create(context.Context, *Settlement) error
	GetByID(context.Context, string) (*Settlement, error)
	GetByIdempotencyKey(context.Context, string, string) (*Settlement, error)
	GetByProviderReference(context.Context, string, string, string) (*Settlement, error)
	UpdateStatus(context.Context, string, Status, Status, string, string, []byte) error
	SetProvider(context.Context, string, string, string) error
	ApprovePayout(context.Context, string, string) error
	ListByMerchant(context.Context, string, int, int) ([]*Settlement, error)
}
