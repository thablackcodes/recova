package dtos

import (
	"time"

	"recova/internal/domain/dispute"
)

type DisputeResponse struct {
	ID                   string     `json:"id"`
	Provider             string     `json:"provider"`
	ProviderDisputeID    string     `json:"provider_dispute_id"`
	ProviderReference    string     `json:"provider_reference"`
	TransactionID        string     `json:"transaction_id,omitempty"`
	AmountMinor          int64      `json:"amount_minor"`
	Currency             string     `json:"currency"`
	Status               string     `json:"status"`
	ReasonCode           string     `json:"reason_code"`
	Reason               string     `json:"reason"`
	RespondBy            *time.Time `json:"respond_by,omitempty"`
	EvidenceSubmittedAt  *time.Time `json:"evidence_submitted_at,omitempty"`
	ResolvedAt           *time.Time `json:"resolved_at,omitempty"`
	Outcome              string     `json:"outcome,omitempty"`
	RecoveredAmountMinor int64      `json:"recovered_amount_minor"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func FromDispute(d *dispute.Dispute) DisputeResponse {
	if d == nil {
		return DisputeResponse{}
	}
	return DisputeResponse{
		ID: d.ID, Provider: d.Provider, ProviderDisputeID: d.ProviderDisputeID,
		ProviderReference: d.ProviderReference, TransactionID: d.TransactionID,
		AmountMinor: d.AmountMinor, Currency: d.Currency, Status: string(d.Status),
		ReasonCode: d.ReasonCode, Reason: d.Reason, RespondBy: d.RespondBy,
		EvidenceSubmittedAt: d.EvidenceSubmittedAt, ResolvedAt: d.ResolvedAt,
		Outcome: d.Outcome, RecoveredAmountMinor: d.RecoveredAmountMinor,
		CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	}
}

func FromDisputes(items []*dispute.Dispute) []DisputeResponse {
	out := make([]DisputeResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromDispute(item))
	}
	return out
}

type EvidenceResponse struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Label       string    `json:"label"`
	ContentType string    `json:"content_type"`
	Content     string    `json:"content,omitempty"`
	URL         string    `json:"url,omitempty"`
	Source      string    `json:"source"`
	CreatedAt   time.Time `json:"created_at"`
}

func FromEvidence(e *dispute.Evidence) EvidenceResponse {
	if e == nil {
		return EvidenceResponse{}
	}
	return EvidenceResponse{
		ID: e.ID, Kind: string(e.Kind), Label: e.Label, ContentType: e.ContentType,
		Content: e.Content, URL: e.URL, Source: e.Source, CreatedAt: e.CreatedAt,
	}
}

func FromEvidenceList(items []*dispute.Evidence) []EvidenceResponse {
	out := make([]EvidenceResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromEvidence(item))
	}
	return out
}

type SummaryResponse struct {
	TotalCount           int64 `json:"total_count"`
	TotalAmountMinor     int64 `json:"total_amount_minor"`
	RecoveredAmountMinor int64 `json:"recovered_amount_minor"`
	WonCount             int64 `json:"won_count"`
	LostCount            int64 `json:"lost_count"`
	OpenCount            int64 `json:"open_count"`
}

func FromSummary(s dispute.Summary) SummaryResponse {
	return SummaryResponse{
		TotalCount: s.TotalCount, TotalAmountMinor: s.TotalAmountMinor,
		RecoveredAmountMinor: s.RecoveredAmountMinor, WonCount: s.WonCount,
		LostCount: s.LostCount, OpenCount: s.OpenCount,
	}
}
