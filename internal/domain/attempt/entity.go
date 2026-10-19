package attempt

import "time"

type Status string

const (
	StatusInitiated Status = "initiated"
	StatusPending   Status = "pending"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

type Attempt struct {
	ID                string
	TransactionID     string
	AttemptNumber     int
	Provider          string
	ProviderReference string
	Status            Status
	FailureCode       string
	FailureMessage    string
	RawResponse       []byte
	CreatedAt         time.Time
}

func (a *Attempt) IsFailure() bool { return a.Status == StatusFailed }
