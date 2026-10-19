package transaction

import "errors"

var (
	ErrNotFound = errors.New("transaction: not found")

	ErrInvalidTransition = errors.New("transaction: invalid status transition")

	ErrConflict = errors.New("transaction: concurrent modification")

	ErrEmptyIdempotencyKey = errors.New("transaction: idempotency key is required")

	ErrInvalidAmount = errors.New("transaction: amount must be positive")

	ErrUnsupportedCurrency = errors.New("transaction: unsupported currency")
)
