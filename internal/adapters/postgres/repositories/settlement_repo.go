package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/settlement"
	"recova/pkg/money"
)

type SettlementRepository struct{ q *store.Queries }

func NewSettlementRepository(q *store.Queries) *SettlementRepository {
	return &SettlementRepository{q: q}
}

var _ settlement.Repository = (*SettlementRepository)(nil)

func (r *SettlementRepository) Create(ctx context.Context, s *settlement.Settlement) error {
	row, err := r.q.CreateSettlement(ctx, store.CreateSettlementParams{
		MerchantID: s.MerchantID, Direction: string(s.Direction), IdempotencyKey: s.IdempotencyKey,
		Provider: strPtr(s.Provider), ProviderReference: strPtr(s.ProviderReference), AmountMinor: s.Amount.AmountMinor(), Currency: string(s.Amount.Currency()), Status: string(s.Status),
		CustomerEmail: strPtr(s.CustomerEmail), CustomerPhone: strPtr(s.CustomerPhone), RecipientName: strPtr(s.RecipientName), RecipientAccount: strPtr(s.RecipientAccount), RecipientBankCode: strPtr(s.RecipientBankCode), Metadata: marshalMeta(s.Metadata), RawResponse: normalizeJSON(s.RawResponse), ApprovalRequired: s.ApprovalRequired,
	})
	if err != nil {
		return err
	}
	*s = *toDomainSettlement(row)
	return nil
}
func (r *SettlementRepository) GetByID(ctx context.Context, id string) (*settlement.Settlement, error) {
	row, err := r.q.GetSettlementByID(ctx, id)
	if err != nil {
		return nil, mapSettlementErr(err)
	}
	return toDomainSettlement(row), nil
}
func (r *SettlementRepository) GetByIdempotencyKey(ctx context.Context, m, k string) (*settlement.Settlement, error) {
	row, err := r.q.GetSettlementByIdempotencyKey(ctx, store.GetSettlementByIdempotencyKeyParams{MerchantID: m, IdempotencyKey: k})
	if err != nil {
		return nil, mapSettlementErr(err)
	}
	return toDomainSettlement(row), nil
}

func (r *SettlementRepository) GetByProviderReference(ctx context.Context, m, p, ref string) (*settlement.Settlement, error) {
	row, err := r.q.GetSettlementByProviderReference(ctx, store.GetSettlementByProviderReferenceParams{MerchantID: m, Provider: strPtr(p), ProviderReference: strPtr(ref)})
	if err != nil {
		return nil, mapSettlementErr(err)
	}
	return toDomainSettlement(row), nil
}
func (r *SettlementRepository) UpdateStatus(ctx context.Context, id string, from, to settlement.Status, code, msg string, raw []byte) error {
	n, err := r.q.UpdateSettlementStatus(ctx, store.UpdateSettlementStatusParams{ID: id, Status: string(to), FailureCode: strPtr(code), FailureMessage: strPtr(msg), RawResponse: normalizeJSON(raw), Status_2: string(from)})
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("settlement: status conflict")
	}
	return nil
}

func normalizeJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return []byte("{}")
	}
	return raw
}
func (r *SettlementRepository) SetProvider(ctx context.Context, id, p, ref string) error {
	return r.q.SetSettlementProvider(ctx, store.SetSettlementProviderParams{ID: id, Provider: strPtr(p), ProviderReference: strPtr(ref)})
}
func (r *SettlementRepository) ApprovePayout(ctx context.Context, id, actor string) error {
	n, err := r.q.ApproveSettlementPayout(ctx, store.ApproveSettlementPayoutParams{ID: id, ApprovedBy: strPtr(actor)})
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("payout is not awaiting approval")
	}
	return nil
}
func (r *SettlementRepository) ListByMerchant(ctx context.Context, m string, l, o int) ([]*settlement.Settlement, error) {
	rows, err := r.q.ListSettlementsByMerchant(ctx, store.ListSettlementsByMerchantParams{MerchantID: m, Limit: int32(l), Offset: int32(o)})
	if err != nil {
		return nil, err
	}
	out := make([]*settlement.Settlement, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainSettlement(row))
	}
	return out, nil
}
func mapSettlementErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return settlement.ErrNotFound
	}
	return err
}
func toDomainSettlement(r store.Settlement) *settlement.Settlement {
	return &settlement.Settlement{ID: r.ID, MerchantID: r.MerchantID, Direction: settlement.Direction(r.Direction), IdempotencyKey: r.IdempotencyKey, Provider: str(r.Provider), ProviderReference: str(r.ProviderReference), Amount: money.New(r.AmountMinor, money.Currency(r.Currency)), Status: settlement.Status(r.Status), CustomerEmail: str(r.CustomerEmail), CustomerPhone: str(r.CustomerPhone), RecipientName: str(r.RecipientName), RecipientAccount: str(r.RecipientAccount), RecipientBankCode: str(r.RecipientBankCode), FailureCode: str(r.FailureCode), FailureMessage: str(r.FailureMessage), ApprovalRequired: r.ApprovalRequired, Metadata: unmarshalMeta(r.Metadata), RawResponse: r.RawResponse, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}
