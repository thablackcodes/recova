package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/webhook"
)

type WebhookRepository struct {
	q *store.Queries
}

func NewWebhookRepository(q *store.Queries) *WebhookRepository {
	return &WebhookRepository{q: q}
}

var _ webhook.Repository = (*WebhookRepository)(nil)

func (r *WebhookRepository) Create(ctx context.Context, e *webhook.Event) (bool, error) {
	row, err := r.q.CreateWebhookEvent(ctx, store.CreateWebhookEventParams{
		MerchantID:      e.MerchantID,
		Provider:        e.Provider,
		ProviderEventID: e.ProviderEventID,
		EventType:       e.EventType,
		Payload:         e.Payload,
		SignatureValid:  e.SignatureValid,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	e.ID = row.ID
	e.CreatedAt = row.CreatedAt
	return true, nil
}

func (r *WebhookRepository) GetByID(ctx context.Context, id string) (*webhook.Event, error) {
	row, err := r.q.GetWebhookEventByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, webhook.ErrNotFound
		}
		return nil, err
	}
	return toDomainWebhook(row), nil
}

func (r *WebhookRepository) ListForMerchant(ctx context.Context, merchantID, provider string, limit, offset int) ([]*webhook.Event, error) {
	rows, err := r.q.ListMerchantWebhookEvents(ctx, store.ListMerchantWebhookEventsParams{MerchantID: merchantID, Provider: provider, RowLimit: int32(limit), RowOffset: int32(offset)})
	if err != nil {
		return nil, err
	}
	out := make([]*webhook.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainWebhook(row))
	}
	return out, nil
}

func (r *WebhookRepository) ListUnprocessed(ctx context.Context, limit int) ([]*webhook.Event, error) {
	rows, err := r.q.ListUnprocessedWebhookEvents(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]*webhook.Event, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainWebhook(row))
	}
	return out, nil
}

func (r *WebhookRepository) MarkProcessed(ctx context.Context, id string) error {
	return r.q.MarkWebhookProcessed(ctx, id)
}

func (r *WebhookRepository) MerchantProviderStats(ctx context.Context, merchantID string) ([]webhook.ProviderStats, error) {
	rows, err := r.q.MerchantWebhookStats(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	out := make([]webhook.ProviderStats, 0, len(rows))
	for _, row := range rows {
		out = append(out, webhook.ProviderStats{
			Provider:       row.Provider,
			Verified:       row.Verified,
			Unverified:     row.Unverified,
			LastEventAt:    asTimePtr(row.LastEventAt),
			LastVerifiedAt: asTimePtr(row.LastVerifiedAt),
		})
	}
	return out, nil
}

func (r *WebhookRepository) RecordDelivery(ctx context.Context, d *webhook.Delivery) error {
	return r.q.CreateWebhookDelivery(ctx, store.CreateWebhookDeliveryParams{
		MerchantID:       d.MerchantID,
		Provider:         d.Provider,
		ReceivedAt:       d.ReceivedAt,
		SourceIp:         d.SourceIP,
		UserAgent:        d.UserAgent,
		BodySha256:       d.BodySHA256,
		BodySize:         int32(d.BodySize),
		SignaturePresent: d.SignaturePresent,
		SignatureValid:   d.SignatureValid,
		EventType:        d.EventType,
		ProviderEventID:  d.ProviderEventID,
		Outcome:          d.Outcome,
		Duplicate:        d.Duplicate,
	})
}

func (r *WebhookRepository) ListDeliveries(ctx context.Context, merchantID, provider string, limit, offset int) ([]*webhook.Delivery, error) {
	rows, err := r.q.ListWebhookDeliveries(ctx, store.ListWebhookDeliveriesParams{
		MerchantID: merchantID,
		Provider:   provider,
		RowLimit:   int32(limit),
		RowOffset:  int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*webhook.Delivery, 0, len(rows))
	for _, row := range rows {
		out = append(out, &webhook.Delivery{
			ID:               row.ID,
			MerchantID:       row.MerchantID,
			Provider:         row.Provider,
			ReceivedAt:       row.ReceivedAt,
			SourceIP:         row.SourceIp,
			UserAgent:        row.UserAgent,
			BodySHA256:       row.BodySha256,
			BodySize:         int(row.BodySize),
			SignaturePresent: row.SignaturePresent,
			SignatureValid:   row.SignatureValid,
			EventType:        row.EventType,
			ProviderEventID:  row.ProviderEventID,
			Outcome:          row.Outcome,
			Duplicate:        row.Duplicate,
		})
	}
	return out, nil
}

func asTimePtr(v any) *time.Time {
	if t, ok := v.(time.Time); ok {
		return &t
	}
	return nil
}

func toDomainWebhook(row store.WebhookEvent) *webhook.Event {
	return &webhook.Event{
		ID:              row.ID,
		MerchantID:      row.MerchantID,
		Provider:        row.Provider,
		ProviderEventID: row.ProviderEventID,
		EventType:       row.EventType,
		Payload:         row.Payload,
		SignatureValid:  row.SignatureValid,
		ProcessedAt:     row.ProcessedAt,
		CreatedAt:       row.CreatedAt,
	}
}
