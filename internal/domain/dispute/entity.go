package dispute

import (
	"fmt"
	"time"
)

type Dispute struct {
	ID                   string
	MerchantID           string
	TransactionID        string
	Provider             string
	ProviderDisputeID    string
	ProviderReference    string
	AmountMinor          int64
	Currency             string
	Status               Status
	ReasonCode           string
	Reason               string
	RespondBy            *time.Time
	EvidenceSubmittedAt  *time.Time
	ResolvedAt           *time.Time
	Outcome              string
	RecoveredAmountMinor int64
	Metadata             map[string]any
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func New(merchantID, transactionID, provider, providerDisputeID, providerReference string, amountMinor int64, currency string) (*Dispute, error) {
	if merchantID == "" {
		return nil, fmt.Errorf("dispute: merchant id is required")
	}
	if provider == "" || providerDisputeID == "" {
		return nil, fmt.Errorf("dispute: provider and provider dispute id are required")
	}
	if amountMinor <= 0 {
		return nil, fmt.Errorf("dispute: amount must be > 0")
	}
	if currency == "" {
		currency = "NGN"
	}
	d := &Dispute{
		MerchantID:        merchantID,
		TransactionID:     transactionID,
		Provider:          provider,
		ProviderDisputeID: providerDisputeID,
		ProviderReference: providerReference,
		AmountMinor:       amountMinor,
		Currency:          currency,
		Status:            StatusReceived,
		Metadata:          map[string]any{},
	}
	return d, nil
}

func (d *Dispute) CanTransitionTo(next Status) bool {
	return CanTransition(d.Status, next)
}

func (d *Dispute) TransitionTo(next Status) error {
	if !next.Valid() {
		return fmt.Errorf("%w: unknown target status %q", ErrInvalidStatus, next)
	}
	if !d.CanTransitionTo(next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidStatus, d.Status, next)
	}
	d.Status = next
	return nil
}

func (d *Dispute) IsTerminal() bool { return d.Status.IsTerminal() }

func (d *Dispute) NeedsEvidence() bool {
	switch d.Status {
	case StatusReceived, StatusEvidenceRequired:
		return true
	default:
		return false
	}
}

func (d *Dispute) OpenForEvidence() bool {
	if d.IsTerminal() {
		return false
	}
	switch d.Status {
	case StatusReceived, StatusEvidenceRequired, StatusUnderReview:
		return true
	default:
		return false
	}
}

func (d *Dispute) MarkEvidenceSubmitted(now time.Time) error {
	if !d.OpenForEvidence() && d.Status != StatusEvidenceRequired && d.Status != StatusReceived {
		return ErrNotOpenForEvidence
	}
	d.EvidenceSubmittedAt = &now
	if d.Status == StatusReceived || d.Status == StatusEvidenceRequired {
		if err := d.TransitionTo(StatusUnderReview); err != nil {
			return err
		}
	}
	return nil
}

func (d *Dispute) MarkResolved(outcome string, recoveredMinor int64, now time.Time) error {
	if d.IsTerminal() {
		return ErrAlreadyResolved
	}
	switch outcome {
	case "won":
		if err := d.TransitionTo(StatusWon); err != nil {
			return err
		}
	case "lost":
		if err := d.TransitionTo(StatusLost); err != nil {
			return err
		}
	case "accepted", "refunded":
		if err := d.TransitionTo(StatusAccepted); err != nil {
			return err
		}
	case "expired":
		if err := d.TransitionTo(StatusExpired); err != nil {
			return err
		}
	default:
		if err := d.TransitionTo(StatusLost); err != nil {
			return err
		}
	}
	d.Outcome = outcome
	d.RecoveredAmountMinor = recoveredMinor
	d.ResolvedAt = &now
	return nil
}
