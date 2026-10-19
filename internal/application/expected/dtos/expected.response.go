package dtos

import (
	"time"

	domain "recova/internal/domain/expected"
)

type ExpectedPaymentResponse struct {
	ID             string     `json:"id"`
	Provider       string     `json:"provider"`
	Reference      string     `json:"reference"`
	Direction      string     `json:"direction"`
	AmountMinor    int64      `json:"amount_minor"`
	Currency       string     `json:"currency"`
	Status         string     `json:"status"`
	ExpectedBy     *time.Time `json:"expected_by,omitempty"`
	MatchedEventID *string    `json:"matched_event_id,omitempty"`
	MatchedAt      *time.Time `json:"matched_at,omitempty"`
	Detail         string     `json:"detail"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func FromExpectedPayment(p *domain.Payment) ExpectedPaymentResponse {
	if p == nil {
		return ExpectedPaymentResponse{}
	}
	return ExpectedPaymentResponse{
		ID: p.ID, Provider: p.Provider, Reference: p.Reference, Direction: p.Direction,
		AmountMinor: p.AmountMinor, Currency: p.Currency, Status: string(p.Status),
		ExpectedBy: p.ExpectedBy, MatchedEventID: p.MatchedEventID, MatchedAt: p.MatchedAt,
		Detail: p.Detail, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

func FromExpectedPayments(items []*domain.Payment) []ExpectedPaymentResponse {
	out := make([]ExpectedPaymentResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromExpectedPayment(item))
	}
	return out
}
