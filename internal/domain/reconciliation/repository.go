package reconciliation

import (
	"context"
	"time"

	"recova/internal/domain/transaction"
)

type Summary struct {
	DiscrepancyCount       int64
	MissingSettlementCount int64
	AmountMismatchCount    int64
	UnexpectedFeeCount     int64
	TotalDifferenceMinor   int64
}

type Repository interface {
	CreateImport(ctx context.Context, imp *SettlementImport) error
	CompleteImport(ctx context.Context, imp *SettlementImport) error
	GetImportByID(ctx context.Context, id string) (*SettlementImport, error)
	ListImportsByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*SettlementImport, error)

	CreateEntry(ctx context.Context, e *SettlementEntry) error
	ListEntriesByImport(ctx context.Context, importID string) ([]*SettlementEntry, error)

	CreateRun(ctx context.Context, r *ReconciliationRun) error
	CreateDiscrepancy(ctx context.Context, d *Discrepancy) error
	ListDiscrepanciesByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*Discrepancy, error)
	Summary(ctx context.Context, merchantID string) (Summary, error)

	ReconciliableTransactions(ctx context.Context, merchantID string, from, to time.Time) ([]*transaction.Transaction, error)
}
