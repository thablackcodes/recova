package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"recova/internal/domain/dispute"
)

type DisputeRepository struct{ pool *pgxpool.Pool }

func NewDisputeRepository(pool *pgxpool.Pool) *DisputeRepository {
	return &DisputeRepository{pool: pool}
}

var _ dispute.Repository = (*DisputeRepository)(nil)

func (r *DisputeRepository) Create(ctx context.Context, d *dispute.Dispute) error {
	meta, _ := json.Marshal(d.Metadata)
	row := r.pool.QueryRow(ctx, `INSERT INTO disputes
		(merchant_id, transaction_id, provider, provider_dispute_id, provider_reference, amount_minor, currency, status, reason_code, reason, respond_by, metadata)
		VALUES ($1, NULLIF($2,'')::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id, created_at, updated_at`,
		d.MerchantID, d.TransactionID, d.Provider, d.ProviderDisputeID, d.ProviderReference,
		d.AmountMinor, d.Currency, string(d.Status), d.ReasonCode, d.Reason, d.RespondBy, meta)
	return row.Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *DisputeRepository) GetByID(ctx context.Context, id string) (*dispute.Dispute, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, merchant_id, coalesce(transaction_id::text,''), provider, provider_dispute_id,
		provider_reference, amount_minor, currency, status, reason_code, reason, respond_by,
		evidence_submitted_at, resolved_at, outcome, recovered_amount_minor, metadata, created_at, updated_at
		FROM disputes WHERE id=$1`, id)
	d, err := scanDispute(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, dispute.ErrDisputeNotFound
	}
	return d, err
}

func (r *DisputeRepository) GetByProviderDisputeID(ctx context.Context, provider, providerDisputeID string) (*dispute.Dispute, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, merchant_id, coalesce(transaction_id::text,''), provider, provider_dispute_id,
		provider_reference, amount_minor, currency, status, reason_code, reason, respond_by,
		evidence_submitted_at, resolved_at, outcome, recovered_amount_minor, metadata, created_at, updated_at
		FROM disputes WHERE provider=$1 AND provider_dispute_id=$2`, provider, providerDisputeID)
	d, err := scanDispute(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, dispute.ErrDisputeNotFound
	}
	return d, err
}

func (r *DisputeRepository) ListByMerchant(ctx context.Context, merchantID string, limit, offset int) ([]*dispute.Dispute, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, merchant_id, coalesce(transaction_id::text,''), provider, provider_dispute_id,
		provider_reference, amount_minor, currency, status, reason_code, reason, respond_by,
		evidence_submitted_at, resolved_at, outcome, recovered_amount_minor, metadata, created_at, updated_at
		FROM disputes WHERE merchant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, merchantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*dispute.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DisputeRepository) ListOpenDueBefore(ctx context.Context, before time.Time, limit int) ([]*dispute.Dispute, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, merchant_id, coalesce(transaction_id::text,''), provider, provider_dispute_id,
		provider_reference, amount_minor, currency, status, reason_code, reason, respond_by,
		evidence_submitted_at, resolved_at, outcome, recovered_amount_minor, metadata, created_at, updated_at
		FROM disputes WHERE respond_by IS NOT NULL AND respond_by <= $1 AND status IN ('received','evidence_required')
		ORDER BY respond_by ASC LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*dispute.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DisputeRepository) UpdateStatus(ctx context.Context, id string, from, to dispute.Status) error {
	tag, err := r.pool.Exec(ctx, `UPDATE disputes SET status=$3, updated_at=now() WHERE id=$1 AND status=$2`, id, string(from), string(to))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return dispute.ErrInvalidStatus
	}
	return nil
}

func (r *DisputeRepository) SetRespondBy(ctx context.Context, id string, respondBy *time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE disputes SET respond_by=$2, updated_at=now() WHERE id=$1`, id, respondBy)
	return err
}

func (r *DisputeRepository) MarkEvidenceSubmitted(ctx context.Context, id string, submittedAt time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE disputes SET evidence_submitted_at=$2, status='under_review', updated_at=now() WHERE id=$1`, id, submittedAt)
	return err
}

func (r *DisputeRepository) Resolve(ctx context.Context, id string, status dispute.Status, outcome string, recoveredMinor int64, resolvedAt time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE disputes SET status=$2, outcome=$3, recovered_amount_minor=$4, resolved_at=$5, updated_at=now() WHERE id=$1`,
		id, string(status), outcome, recoveredMinor, resolvedAt)
	return err
}

func (r *DisputeRepository) Summary(ctx context.Context, merchantID string) (dispute.Summary, error) {
	var s dispute.Summary
	err := r.pool.QueryRow(ctx, `SELECT count(*), coalesce(sum(amount_minor),0), coalesce(sum(recovered_amount_minor),0),
		count(*) FILTER (WHERE status='won'), count(*) FILTER (WHERE status='lost'),
		count(*) FILTER (WHERE status IN ('received','evidence_required','under_review'))
		FROM disputes WHERE merchant_id=$1`, merchantID).
		Scan(&s.TotalCount, &s.TotalAmountMinor, &s.RecoveredAmountMinor, &s.WonCount, &s.LostCount, &s.OpenCount)
	return s, err
}

func (r *DisputeRepository) AddEvidence(ctx context.Context, e *dispute.Evidence) error {
	return r.pool.QueryRow(ctx, `INSERT INTO dispute_evidence (dispute_id, kind, label, content_type, content, url, source)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at`,
		e.DisputeID, string(e.Kind), e.Label, e.ContentType, e.Content, e.URL, e.Source).Scan(&e.ID, &e.CreatedAt)
}

func (r *DisputeRepository) ListEvidence(ctx context.Context, disputeID string) ([]*dispute.Evidence, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, dispute_id, kind, label, content_type, content, url, source, created_at
		FROM dispute_evidence WHERE dispute_id=$1 ORDER BY created_at ASC`, disputeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*dispute.Evidence
	for rows.Next() {
		var e dispute.Evidence
		if err := rows.Scan(&e.ID, &e.DisputeID, &e.Kind, &e.Label, &e.ContentType, &e.Content, &e.URL, &e.Source, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

func (r *DisputeRepository) CountEvidence(ctx context.Context, disputeID string) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM dispute_evidence WHERE dispute_id=$1`, disputeID).Scan(&n)
	return n, err
}

func scanDispute(row pgx.Row) (*dispute.Dispute, error) {
	d := &dispute.Dispute{}
	var status string
	var meta []byte
	err := row.Scan(&d.ID, &d.MerchantID, &d.TransactionID, &d.Provider, &d.ProviderDisputeID,
		&d.ProviderReference, &d.AmountMinor, &d.Currency, &status, &d.ReasonCode, &d.Reason, &d.RespondBy,
		&d.EvidenceSubmittedAt, &d.ResolvedAt, &d.Outcome, &d.RecoveredAmountMinor, &meta, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	d.Status = dispute.Status(status)
	_ = json.Unmarshal(meta, &d.Metadata)
	if d.Metadata == nil {
		d.Metadata = map[string]any{}
	}
	return d, nil
}
