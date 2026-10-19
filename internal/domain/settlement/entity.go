package settlement

import (
	"errors"
	"fmt"
	"time"

	"recova/pkg/money"
)

var ErrNotFound = errors.New("settlement not found")

type Direction string

const (
	DirectionPayin  Direction = "payin"
	DirectionPayout Direction = "payout"
)

type Status string

const (
	StatusCreated          Status = "created"
	StatusAwaitingApproval Status = "awaiting_approval"
	StatusPending          Status = "pending"
	StatusProcessing       Status = "processing"
	StatusSuccessful       Status = "successful"
	StatusFailed           Status = "failed"
	StatusReversed         Status = "reversed"
	StatusRefunded         Status = "refunded"
)

type Settlement struct {
	ID                string
	MerchantID        string
	Direction         Direction
	IdempotencyKey    string
	Provider          string
	ProviderReference string
	Amount            money.Money
	Status            Status
	CustomerEmail     string
	CustomerPhone     string
	RecipientName     string
	RecipientAccount  string
	RecipientBankCode string
	FailureCode       string
	FailureMessage    string
	ApprovalRequired  bool
	Metadata          map[string]any
	RawResponse       []byte
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func New(merchantID, idempotencyKey string, direction Direction, amount money.Money) (*Settlement, error) {
	if merchantID == "" || idempotencyKey == "" {
		return nil, fmt.Errorf("settlement: merchant and idempotency key are required")
	}
	if direction != DirectionPayin && direction != DirectionPayout {
		return nil, fmt.Errorf("settlement: invalid direction %q", direction)
	}
	if amount.AmountMinor() <= 0 {
		return nil, fmt.Errorf("settlement: amount must be positive")
	}
	return &Settlement{MerchantID: merchantID, IdempotencyKey: idempotencyKey, Direction: direction, Amount: amount, Status: StatusCreated, Metadata: map[string]any{}}, nil
}
