package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/expected"
)

type ExpectedPaymentRepository struct{ q *store.Queries }

func NewExpectedPaymentRepository(q *store.Queries) *ExpectedPaymentRepository {
	return &ExpectedPaymentRepository{q: q}
}

var _ expected.Repository = (*ExpectedPaymentRepository)(nil)

func (r *ExpectedPaymentRepository) Upsert(ctx context.Context, p expected.UpsertParams) (*expected.Payment, error) {
	row, err := r.q.UpsertExpectedPayment(ctx, store.UpsertExpectedPaymentParams{
		MerchantID: p.MerchantID, Provider: p.Provider, Reference: p.Reference,
		Direction: p.Direction, AmountMinor: p.AmountMinor, Currency: p.Currency,
		ExpectedBy: p.ExpectedBy, Detail: p.Detail,
	})
	if err != nil {
		return nil, err
	}
	return toExpectedPayment(row), nil
}

func (r *ExpectedPaymentRepository) List(ctx context.Context, merchantID, status string, limit, offset int) ([]*expected.Payment, error) {
	rows, err := r.q.ListExpectedPayments(ctx, store.ListExpectedPaymentsParams{
		MerchantID: merchantID, Status: optional(status), Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*expected.Payment, 0, len(rows))
	for _, row := range rows {
		out = append(out, toExpectedPayment(row))
	}
	return out, nil
}

func (r *ExpectedPaymentRepository) Due(ctx context.Context, limit int) ([]*expected.Payment, error) {
	rows, err := r.q.ListDueExpectedPaymentsGlobal(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]*expected.Payment, 0, len(rows))
	for _, row := range rows {
		out = append(out, toExpectedPayment(row))
	}
	return out, nil
}

func (r *ExpectedPaymentRepository) Match(ctx context.Context, merchantID, provider, reference, eventID string) (*expected.Payment, error) {
	row, err := r.q.MatchExpectedPayment(ctx, store.MatchExpectedPaymentParams{
		MerchantID: merchantID, Provider: provider, Reference: reference, EventID: optional(eventID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return toExpectedPayment(row), nil
}

func (r *ExpectedPaymentRepository) MarkMissing(ctx context.Context, id string) (*expected.Payment, error) {
	row, err := r.q.MarkExpectedPaymentMissing(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return toExpectedPayment(row), nil
}

func toExpectedPayment(row store.ExpectedPayment) *expected.Payment {
	return &expected.Payment{
		ID: row.ID, MerchantID: row.MerchantID, Provider: row.Provider, Reference: row.Reference,
		Direction: row.Direction, AmountMinor: row.AmountMinor, Currency: row.Currency,
		ExpectedBy: row.ExpectedBy, Status: expected.Status(row.Status),
		MatchedEventID: row.MatchedEventID, MatchedAt: row.MatchedAt, Detail: row.Detail,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}
