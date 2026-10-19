package attempt

import "context"

type Repository interface {
	Create(ctx context.Context, a *Attempt) error
	ListByTransaction(ctx context.Context, transactionID string) ([]*Attempt, error)
	NextAttemptNumber(ctx context.Context, transactionID string) (int, error)

	FindByProviderReference(ctx context.Context, provider, reference string) (*Attempt, error)
}
