package recovery

import "time"

type Type string

const (
	TypeNotifyMerchant Type = "notify_merchant"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusCompleted  Status = "completed"
	StatusExhausted  Status = "exhausted"
	StatusCancelled  Status = "cancelled"
)

type Job struct {
	ID            string
	TransactionID string
	Type          Type
	ScheduledAt   time.Time
	AttemptedAt   *time.Time
	Status        Status
	AttemptCount  int
	MaxAttempts   int
	LastError     string
	CreatedAt     time.Time
}

func (j *Job) CanRetry() bool {
	return j.AttemptCount < j.MaxAttempts &&
		(j.Status == StatusPending || j.Status == StatusProcessing)
}

func (j *Job) IsTerminal() bool {
	switch j.Status {
	case StatusCompleted, StatusExhausted, StatusCancelled:
		return true
	default:
		return false
	}
}

func (j *Job) NextScheduledAt(now time.Time, base, cap time.Duration) time.Time {
	return now.Add(Backoff(j.AttemptCount+1, base, cap))
}
