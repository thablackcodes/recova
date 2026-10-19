package ledger

import "context"

type Repository interface {
	Create(context.Context, *Entry) error
	ListBySettlement(context.Context, string) ([]*Entry, error)
	ListByMerchant(context.Context, string, int, int) ([]*Entry, error)
}
