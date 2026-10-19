package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/attempt"
)

type AttemptRepository struct {
	q *store.Queries
}

func NewAttemptRepository(q *store.Queries) *AttemptRepository {
	return &AttemptRepository{q: q}
}

var _ attempt.Repository = (*AttemptRepository)(nil)

func (r *AttemptRepository) Create(ctx context.Context, a *attempt.Attempt) error {
	row, err := r.q.CreateAttempt(ctx, store.CreateAttemptParams{
		TransactionID:     a.TransactionID,
		AttemptNumber:     int32(a.AttemptNumber),
		Provider:          a.Provider,
		ProviderReference: strPtr(a.ProviderReference),
		Status:            string(a.Status),
		FailureCode:       strPtr(a.FailureCode),
		FailureMessage:    strPtr(a.FailureMessage),
		RawResponse:       a.RawResponse,
	})
	if err != nil {
		return err
	}
	a.ID = row.ID
	a.CreatedAt = row.CreatedAt
	return nil
}

func (r *AttemptRepository) ListByTransaction(ctx context.Context, transactionID string) ([]*attempt.Attempt, error) {
	rows, err := r.q.ListAttemptsByTransaction(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	out := make([]*attempt.Attempt, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainAttempt(row))
	}
	return out, nil
}

func (r *AttemptRepository) NextAttemptNumber(ctx context.Context, transactionID string) (int, error) {
	n, err := r.q.NextAttemptNumber(ctx, transactionID)
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func (r *AttemptRepository) FindByProviderReference(ctx context.Context, provider, reference string) (*attempt.Attempt, error) {
	row, err := r.q.GetAttemptByProviderReference(ctx, store.GetAttemptByProviderReferenceParams{
		Provider:          provider,
		ProviderReference: ptr(reference),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, attempt.ErrNotFound
		}
		return nil, err
	}
	return toDomainAttempt(row), nil
}

func toDomainAttempt(row store.TransactionAttempt) *attempt.Attempt {
	return &attempt.Attempt{
		ID:                row.ID,
		TransactionID:     row.TransactionID,
		AttemptNumber:     int(row.AttemptNumber),
		Provider:          row.Provider,
		ProviderReference: str(row.ProviderReference),
		Status:            attempt.Status(row.Status),
		FailureCode:       str(row.FailureCode),
		FailureMessage:    str(row.FailureMessage),
		RawResponse:       row.RawResponse,
		CreatedAt:         row.CreatedAt,
	}
}
