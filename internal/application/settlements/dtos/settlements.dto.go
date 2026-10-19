package dtos

import "encoding/json"

type SettlementResponse struct {
	ID                string          `json:"id"`
	Reference         string          `json:"reference"`
	IdempotencyKey    string          `json:"idempotency_key"`
	Direction         string          `json:"direction"`
	Provider          string          `json:"provider"`
	ProviderReference string          `json:"provider_reference,omitempty"`
	AmountMinor       int64           `json:"amount_minor"`
	Currency          string          `json:"currency"`
	Status            string          `json:"status"`
	FailureCode       string          `json:"failure_code,omitempty"`
	FailureMessage    string          `json:"failure_message,omitempty"`
	ProviderResponse  json.RawMessage `json:"provider_response,omitempty"`
}
