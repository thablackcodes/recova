package dtos

import "time"

type RegisterRequest struct {
	Provider          string     `json:"provider" binding:"required"`
	ProviderDisputeID string     `json:"provider_dispute_id" binding:"required"`
	ProviderReference string     `json:"provider_reference"`
	TransactionID     string     `json:"transaction_id"`
	AmountMinor       int64      `json:"amount_minor" binding:"required"`
	Currency          string     `json:"currency"`
	ReasonCode        string     `json:"reason_code"`
	Reason            string     `json:"reason"`
	RespondBy         *time.Time `json:"respond_by"`
}

type SetStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type ResolveRequest struct {
	Outcome        string `json:"outcome" binding:"required"`
	RecoveredMinor int64  `json:"recovered_amount_minor"`
}

type AddEvidenceRequest struct {
	Kind        string `json:"kind" binding:"required"`
	Label       string `json:"label"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	URL         string `json:"url"`
}
