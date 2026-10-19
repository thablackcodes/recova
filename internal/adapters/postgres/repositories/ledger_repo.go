package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/ledger"
)

type LedgerRepository struct{ q *store.Queries }

func NewLedgerRepository(q *store.Queries) *LedgerRepository { return &LedgerRepository{q: q} }

var _ ledger.Repository = (*LedgerRepository)(nil)

func (r *LedgerRepository) Create(ctx context.Context, e *ledger.Entry) error {
	var row store.LedgerEntry
	var err error
	if e.TransactionID != "" {
		row, err = r.q.CreateTransactionLedgerEntry(ctx, store.CreateTransactionLedgerEntryParams{MerchantID: e.MerchantID, TransactionID: stringPtr(e.TransactionID), Provider: e.Provider, EntryType: e.EntryType, Direction: e.Direction, AmountMinor: e.AmountMinor, Currency: e.Currency, Reference: e.Reference, Metadata: normalizeJSON(e.Metadata)})
	} else {
		row, err = r.q.CreateLedgerEntry(ctx, store.CreateLedgerEntryParams{MerchantID: e.MerchantID, SettlementID: stringPtr(e.SettlementID), Provider: e.Provider, EntryType: e.EntryType, Direction: e.Direction, AmountMinor: e.AmountMinor, Currency: e.Currency, Reference: e.Reference, Metadata: normalizeJSON(e.Metadata)})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	e.ID = row.ID
	e.CreatedAt = row.CreatedAt
	return nil
}
func (r *LedgerRepository) ListBySettlement(ctx context.Context, id string) ([]*ledger.Entry, error) {
	rows, err := r.q.ListLedgerEntriesBySettlement(ctx, stringPtr(id))
	if err != nil {
		return nil, err
	}
	out := make([]*ledger.Entry, 0, len(rows))
	for _, v := range rows {
		out = append(out, fromLedgerRow(v))
	}
	return out, nil
}

func (r *LedgerRepository) ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*ledger.Entry, error) {
	rows, err := r.q.ListLedgerEntriesByMerchant(ctx, store.ListLedgerEntriesByMerchantParams{MerchantID: merchantID, Limit: int32(limit), Offset: int32(offset)})
	if err != nil {
		return nil, err
	}
	out := make([]*ledger.Entry, 0, len(rows))
	for _, row := range rows {
		out = append(out, fromLedgerRow(row))
	}
	return out, nil
}

func fromLedgerRow(v store.LedgerEntry) *ledger.Entry {
	e := &ledger.Entry{ID: v.ID, MerchantID: v.MerchantID, Provider: v.Provider, EntryType: v.EntryType, Direction: v.Direction, AmountMinor: v.AmountMinor, Currency: v.Currency, Reference: v.Reference, Metadata: json.RawMessage(v.Metadata), CreatedAt: v.CreatedAt}
	if v.SettlementID != nil {
		e.SettlementID = *v.SettlementID
	}
	if v.TransactionID != nil {
		e.TransactionID = *v.TransactionID
	}
	return e
}

func stringPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
