package dashboard

import (
	"context"

	"recova/internal/domain/attempt"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
)

type GetMerchantDashboard struct {
	transactions transaction.Repository
	attempts     attempt.Repository
	recoveries   recovery.Repository
}

func NewGetMerchantDashboard(tx transaction.Repository, a attempt.Repository, r recovery.Repository) *GetMerchantDashboard {
	return &GetMerchantDashboard{transactions: tx, attempts: a, recoveries: r}
}

func (uc *GetMerchantDashboard) Summary(ctx context.Context, merchantID string) (transaction.Summary, error) {
	return uc.transactions.Summary(ctx, merchantID)
}

func (uc *GetMerchantDashboard) ListTransactions(ctx context.Context, merchantID string, limit, offset int) ([]*transaction.Transaction, error) {
	return uc.transactions.ListByMerchant(ctx, merchantID, clampLimit(limit), clampOffset(offset))
}

func (uc *GetMerchantDashboard) ListRecoveryJobs(ctx context.Context, merchantID string, limit, offset int) ([]*recovery.Job, error) {
	return uc.recoveries.ListByMerchant(ctx, merchantID, clampLimit(limit), clampOffset(offset))
}

type TransactionDetail struct {
	Transaction *transaction.Transaction
	Attempts    []*attempt.Attempt
}

func (uc *GetMerchantDashboard) GetTransaction(ctx context.Context, merchantID, transactionID string) (*TransactionDetail, error) {
	tx, err := uc.transactions.GetByID(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	if tx.MerchantID != merchantID {
		return nil, transaction.ErrNotFound
	}
	attempts, err := uc.attempts.ListByTransaction(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	return &TransactionDetail{Transaction: tx, Attempts: attempts}, nil
}

func (uc *GetMerchantDashboard) GetRecoveryJob(ctx context.Context, merchantID, jobID string) (*recovery.Job, error) {
	job, err := uc.recoveries.GetByID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	tx, err := uc.transactions.GetByID(ctx, job.TransactionID)
	if err != nil {
		return nil, err
	}
	if tx.MerchantID != merchantID {
		return nil, transaction.ErrNotFound
	}
	return job, nil
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 500 {
		return 500
	}
	return limit
}

func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}
