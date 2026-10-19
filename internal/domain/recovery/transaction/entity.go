package transaction

import (
	"fmt"
	"time"

	"recova/pkg/money"
)

type Transaction struct {
	ID              string
	MerchantID      string
	IdempotencyKey  string
	Amount          money.Money
	Status          Status
	CurrentProvider string
	CustomerEmail   string
	CustomerPhone   string
	Metadata        map[string]any
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func New(merchantID, idempotencyKey string, amount money.Money) (*Transaction, error) {
	if idempotencyKey == "" {
		return nil, ErrEmptyIdempotencyKey
	}
	if merchantID == "" {
		return nil, fmt.Errorf("transaction: merchant id is required")
	}
	if amount.AmountMinor() <= 0 {
		return nil, ErrInvalidAmount
	}
	if amount.Currency() != money.NGN {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedCurrency, amount.Currency())
	}
	return &Transaction{
		MerchantID:     merchantID,
		IdempotencyKey: idempotencyKey,
		Amount:         amount,
		Status:         StatusCreated,
		Metadata:       map[string]any{},
	}, nil
}

func (t *Transaction) CanTransitionTo(next Status) bool {
	return CanTransition(t.Status, next)
}

func (t *Transaction) TransitionTo(next Status) error {
	if !next.Valid() {
		return fmt.Errorf("%w: unknown target status %q", ErrInvalidTransition, next)
	}
	if !t.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, t.Status, next)
	}
	t.Status = next
	return nil
}

func (t *Transaction) IsTerminal() bool { return t.Status.IsTerminal() }
