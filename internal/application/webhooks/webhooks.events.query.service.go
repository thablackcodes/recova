package webhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"recova/internal/application/ports"
	"recova/internal/domain/webhook"
)

type EventReader struct {
	repo     webhook.Repository
	gateways *ports.Registry
}

func NewEventReader(repo webhook.Repository, gateways *ports.Registry) *EventReader {
	return &EventReader{repo: repo, gateways: gateways}
}

type ProviderEvent struct {
	ID                    string          `json:"id"`
	Provider              string          `json:"provider"`
	ProviderEventID       string          `json:"provider_event_id"`
	EventType             string          `json:"event_type"`
	Reference             string          `json:"reference,omitempty"`
	ProviderTransactionID string          `json:"provider_transaction_id,omitempty"`
	Direction             string          `json:"direction,omitempty"`
	Status                string          `json:"status,omitempty"`
	AmountMinor           int64           `json:"amount_minor,omitempty"`
	FeeMinor              int64           `json:"fee_minor,omitempty"`
	Currency              string          `json:"currency,omitempty"`
	SignatureValid        bool            `json:"signature_valid"`
	ProcessedAt           *time.Time      `json:"processed_at,omitempty"`
	ReceivedAt            time.Time       `json:"received_at"`
	Details               map[string]any  `json:"details,omitempty"`
	Payload               json.RawMessage `json:"payload"`
}

func (r *EventReader) List(ctx context.Context, merchantID, provider string, limit, offset int) ([]ProviderEvent, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	events, err := r.repo.ListForMerchant(ctx, merchantID, provider, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list provider events: %w", err)
	}
	out := make([]ProviderEvent, 0, len(events))
	for _, ev := range events {
		item := ProviderEvent{ID: ev.ID, Provider: ev.Provider, ProviderEventID: ev.ProviderEventID, EventType: ev.EventType, SignatureValid: ev.SignatureValid, ProcessedAt: ev.ProcessedAt, ReceivedAt: ev.CreatedAt, Payload: json.RawMessage(ev.Payload)}
		if gateway, ok := r.gateways.Get(ev.Provider); ok {
			if normalized, parseErr := gateway.ParseWebhook(ev.Payload); parseErr == nil {
				item.Reference = normalized.Reference
				item.ProviderTransactionID = normalized.ProviderTransactionID
				item.Direction = normalized.Direction
				item.Status = normalized.Status
				item.AmountMinor = normalized.AmountMinor
				item.FeeMinor = normalized.FeeMinor
				item.Currency = normalized.Currency
				if len(normalized.ProviderData) > 0 {
					item.Details = normalized.ProviderData
				}
			}
		}
		if item.Direction == "" || item.Direction == "unknown" {
			item.Direction = inferDirection(ev.EventType)
		}
		out = append(out, item)
	}
	return out, nil
}

func inferDirection(eventType string) string {
	v := strings.ToLower(eventType)
	for _, marker := range []string{"debit", "transfer", "payout", "disbursement", "refund", "outward", "chargeback", "reversal"} {
		if strings.Contains(v, marker) {
			return "debit"
		}
	}
	for _, marker := range []string{"credit", "charge", "payin", "collection", "successful_transaction", "inward"} {
		if strings.Contains(v, marker) {
			return "credit"
		}
	}
	return "unknown"
}
