package transaction

import (
	"errors"
	"testing"

	"recova/pkg/money"
)

func TestCanTransition(t *testing.T) {
	cases := []struct {
		from, to Status
		want     bool
	}{
		{StatusCreated, StatusPendingPayment, true},
		{StatusPendingPayment, StatusPaymentConfirmed, true},
		{StatusPendingPayment, StatusFailed, true},
		{StatusPaymentConfirmed, StatusCompleted, true},
		{StatusPaymentConfirmed, StatusRefunded, true},
		{StatusFailed, StatusRecoveryScheduled, true},
		{StatusRecoveryScheduled, StatusPendingPayment, true},
		{StatusRecoveryScheduled, StatusExhausted, true},

		{StatusCreated, StatusCompleted, false},
		{StatusPendingPayment, StatusPendingPayment, false},
		{StatusFailed, StatusCompleted, false},
		{StatusCompleted, StatusPendingPayment, false},
		{StatusRefunded, StatusCompleted, false},
		{StatusExhausted, StatusRecoveryScheduled, false},
		{StatusPaymentConfirmed, StatusFailed, false},
	}
	for _, c := range cases {
		if got := CanTransition(c.from, c.to); got != c.want {
			t.Errorf("CanTransition(%s, %s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestStatusValidation(t *testing.T) {
	if !StatusPendingPayment.Valid() {
		t.Fatal("pending_payment should be valid")
	}
	if Status("bogus").Valid() {
		t.Fatal("bogus status should be invalid")
	}
	if !StatusCompleted.IsTerminal() {
		t.Fatal("completed should be terminal")
	}
	if StatusPendingPayment.IsTerminal() {
		t.Fatal("pending_payment should not be terminal")
	}
}

func TestTransitionToRejectsInvalid(t *testing.T) {
	tx, err := New("m1", "idem-1", money.New(150000, money.NGN))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := tx.TransitionTo(StatusCompleted); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition, got %v", err)
	}
	if tx.Status != StatusCreated {
		t.Fatalf("status changed despite invalid transition: %s", tx.Status)
	}

	if err := tx.TransitionTo(StatusPendingPayment); err != nil {
		t.Fatalf("valid transition failed: %v", err)
	}
	if tx.Status != StatusPendingPayment {
		t.Fatalf("status = %s, want pending_payment", tx.Status)
	}
}

func TestNewRejectsBadInput(t *testing.T) {
	if _, err := New("m1", "", money.New(100, money.NGN)); !errors.Is(err, ErrEmptyIdempotencyKey) {
		t.Fatalf("expected ErrEmptyIdempotencyKey, got %v", err)
	}
	if _, err := New("m1", "k", money.New(0, money.NGN)); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected ErrInvalidAmount, got %v", err)
	}
	if _, err := New("m1", "k", money.New(100, money.Currency("USD"))); !errors.Is(err, ErrUnsupportedCurrency) {
		t.Fatalf("expected ErrUnsupportedCurrency, got %v", err)
	}
}

func TestRecoveryLifecycle(t *testing.T) {
	tx, _ := New("m1", "idem-2", money.New(500000, money.NGN))
	steps := []Status{
		StatusPendingPayment,
		StatusFailed,
		StatusRecoveryScheduled,
		StatusPendingPayment,
		StatusPaymentConfirmed,
		StatusCompleted,
	}
	for _, s := range steps {
		if err := tx.TransitionTo(s); err != nil {
			t.Fatalf("transition to %s failed: %v", s, err)
		}
	}
	if !tx.IsTerminal() {
		t.Fatal("expected terminal after completed")
	}
}
