package ledger

import (
	"encoding/json"
	"time"
)

type Entry struct {
	ID            string          `json:"id"`
	MerchantID    string          `json:"merchant_id"`
	SettlementID  string          `json:"settlement_id,omitempty"`
	TransactionID string          `json:"transaction_id,omitempty"`
	Provider      string          `json:"provider"`
	EntryType     string          `json:"entry_type"`
	Direction     string          `json:"direction"`
	AmountMinor   int64           `json:"amount_minor"`
	Currency      string          `json:"currency"`
	Reference     string          `json:"reference"`
	Metadata      json.RawMessage `json:"metadata"`
	CreatedAt     time.Time       `json:"created_at"`
}
