package reconciliation

import (
	"fmt"
	"time"
)

type DiscrepancyKind string

const (
	KindMissingSettlement   DiscrepancyKind = "missing_settlement"
	KindMissingTransaction  DiscrepancyKind = "missing_transaction"
	KindAmountMismatch      DiscrepancyKind = "amount_mismatch"
	KindDuplicateSettlement DiscrepancyKind = "duplicate_settlement"
	KindUnexpectedFee       DiscrepancyKind = "unexpected_fee"
	KindCurrencyMismatch    DiscrepancyKind = "currency_mismatch"
)

type SettlementImport struct {
	ID          string
	MerchantID  string
	Provider    string
	Source      string
	Filename    string
	PeriodStart *time.Time
	PeriodEnd   *time.Time
	RowCount    int
	Status      string
	Error       string
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type SettlementEntry struct {
	ID                string
	ImportID          string
	MerchantID        string
	Provider          string
	ProviderReference string
	GrossMinor        int64
	FeeMinor          int64
	NetMinor          int64
	Currency          string
	SettledAt         *time.Time
	Raw               map[string]any
	CreatedAt         time.Time
}

type ReconciliationRun struct {
	ID               string
	MerchantID       string
	ImportID         string
	Status           string
	MatchedCount     int
	DiscrepancyCount int
	CreatedAt        time.Time
	CompletedAt      *time.Time
}

type Discrepancy struct {
	ID                string
	RunID             string
	MerchantID        string
	TransactionID     string
	SettlementEntryID string
	ProviderReference string
	Kind              DiscrepancyKind
	ExpectedMinor     int64
	ActualMinor       int64
	DifferenceMinor   int64
	Detail            string
	CreatedAt         time.Time
}

func ValidDiscrepancyKind(k DiscrepancyKind) bool {
	switch k {
	case KindMissingSettlement, KindMissingTransaction, KindAmountMismatch,
		KindDuplicateSettlement, KindUnexpectedFee, KindCurrencyMismatch:
		return true
	default:
		return false
	}
}

func NewSettlementEntry(importID, merchantID, provider, providerReference string, gross, fee, net int64, currency string) (*SettlementEntry, error) {
	if importID == "" || merchantID == "" {
		return nil, fmt.Errorf("reconciliation: import and merchant id are required")
	}
	if providerReference == "" {
		return nil, fmt.Errorf("reconciliation: provider reference is required")
	}
	if currency == "" {
		currency = "NGN"
	}
	return &SettlementEntry{
		ImportID:          importID,
		MerchantID:        merchantID,
		Provider:          provider,
		ProviderReference: providerReference,
		GrossMinor:        gross,
		FeeMinor:          fee,
		NetMinor:          net,
		Currency:          currency,
		Raw:               map[string]any{},
	}, nil
}
