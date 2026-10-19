package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/transaction"
	"recova/pkg/money"
)

type TransactionRepository struct {
	q *store.Queries
}

func NewTransactionRepository(q *store.Queries) *TransactionRepository {
	return &TransactionRepository{q: q}
}

var _ transaction.Repository = (*TransactionRepository)(nil)

func (r *TransactionRepository) Create(ctx context.Context, t *transaction.Transaction) error {
	row, err := r.q.CreateTransaction(ctx, store.CreateTransactionParams{
		MerchantID:      t.MerchantID,
		IdempotencyKey:  t.IdempotencyKey,
		AmountMinor:     t.Amount.AmountMinor(),
		Currency:        string(t.Amount.Currency()),
		Status:          string(t.Status),
		CurrentProvider: strPtr(t.CurrentProvider),
		CustomerEmail:   strPtr(t.CustomerEmail),
		CustomerPhone:   strPtr(t.CustomerPhone),
		Metadata:        marshalMeta(t.Metadata),
	})
	if err != nil {
		return err
	}
	*t = *toDomainTransaction(row)
	return nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id string) (*transaction.Transaction, error) {
	row, err := r.q.GetTransactionByID(ctx, id)
	if err != nil {
		return nil, mapTxErr(err)
	}
	return toDomainTransaction(row), nil
}

func (r *TransactionRepository) GetByIdempotencyKey(ctx context.Context, merchantID, key string) (*transaction.Transaction, error) {
	row, err := r.q.GetTransactionByIdempotencyKey(ctx, store.GetTransactionByIdempotencyKeyParams{
		MerchantID:     merchantID,
		IdempotencyKey: key,
	})
	if err != nil {
		return nil, mapTxErr(err)
	}
	return toDomainTransaction(row), nil
}

func (r *TransactionRepository) UpdateStatus(ctx context.Context, id string, from, to transaction.Status) error {
	rows, err := r.q.UpdateTransactionStatus(ctx, store.UpdateTransactionStatusParams{
		ID:        id,
		OldStatus: string(from),
		NewStatus: string(to),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return transaction.ErrConflict
	}
	return nil
}

func (r *TransactionRepository) SetProvider(ctx context.Context, id, provider string) error {
	return r.q.SetTransactionProvider(ctx, store.SetTransactionProviderParams{
		ID:              id,
		CurrentProvider: strPtr(provider),
	})
}

func (r *TransactionRepository) SetCustomerContact(ctx context.Context, id, email, phone string) error {
	return r.q.SetTransactionCustomerContact(ctx, store.SetTransactionCustomerContactParams{
		ID:            id,
		CustomerEmail: strPtr(email),
		CustomerPhone: strPtr(phone),
	})
}

func (r *TransactionRepository) ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*transaction.Transaction, error) {
	rows, err := r.q.ListTransactionsByMerchant(ctx, store.ListTransactionsByMerchantParams{
		MerchantID: merchantID,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
	if err != nil {
		return nil, err
	}
	return toDomainTransactions(rows), nil
}

func (r *TransactionRepository) ListPendingOlderThan(ctx context.Context, before time.Time, limit int) ([]*transaction.Transaction, error) {
	rows, err := r.q.ListPendingTransactionsOlderThan(ctx, store.ListPendingTransactionsOlderThanParams{
		UpdatedAt: before,
		Limit:     int32(limit),
	})
	if err != nil {
		return nil, err
	}
	return toDomainTransactions(rows), nil
}

func (r *TransactionRepository) ListFailedOlderThan(ctx context.Context, before time.Time, limit int) ([]*transaction.Transaction, error) {
	rows, err := r.q.ListFailedTransactionsOlderThan(ctx, store.ListFailedTransactionsOlderThanParams{
		UpdatedAt: before,
		Limit:     int32(limit),
	})
	if err != nil {
		return nil, err
	}
	return toDomainTransactions(rows), nil
}

func (r *TransactionRepository) CountByStatus(ctx context.Context) (map[transaction.Status]int64, error) {
	rows, err := r.q.CountTransactionsByStatus(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[transaction.Status]int64, len(rows))
	for _, row := range rows {
		out[transaction.Status(row.Status)] = row.Count
	}
	return out, nil
}

func (r *TransactionRepository) Summary(ctx context.Context, merchantID string) (transaction.Summary, error) {
	sum, err := r.q.GetMerchantSummary(ctx, merchantID)
	if err != nil {
		return transaction.Summary{}, err
	}
	rec, err := r.q.GetRecoveredSummary(ctx, merchantID)
	if err != nil {
		return transaction.Summary{}, err
	}
	return transaction.Summary{
		TotalCount:           sum.TotalCount,
		TotalVolumeMinor:     sum.TotalVolumeMinor,
		SuccessCount:         sum.SuccessCount,
		FailedCount:          sum.FailedCount,
		RecoveryCount:        sum.RecoveryCount,
		RecoveredVolumeMinor: rec.RecoveredVolumeMinor,
		RecoveredCount:       rec.RecoveredCount,
	}, nil
}

func mapTxErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.ErrNotFound
	}
	return err
}

func toDomainTransaction(row store.Transaction) *transaction.Transaction {
	return &transaction.Transaction{
		ID:              row.ID,
		MerchantID:      row.MerchantID,
		IdempotencyKey:  row.IdempotencyKey,
		Amount:          money.New(row.AmountMinor, money.Currency(row.Currency)),
		Status:          transaction.Status(row.Status),
		CurrentProvider: str(row.CurrentProvider),
		CustomerEmail:   str(row.CustomerEmail),
		CustomerPhone:   str(row.CustomerPhone),
		Metadata:        unmarshalMeta(row.Metadata),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func toDomainTransactions(rows []store.Transaction) []*transaction.Transaction {
	out := make([]*transaction.Transaction, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainTransaction(row))
	}
	return out
}
