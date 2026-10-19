package transaction

type Status string

const (
	StatusCreated           Status = "created"
	StatusPendingPayment    Status = "pending_payment"
	StatusPaymentConfirmed  Status = "payment_confirmed"
	StatusCompleted         Status = "completed"
	StatusFailed            Status = "failed"
	StatusRecoveryScheduled Status = "recovery_scheduled"
	StatusRefunded          Status = "refunded"
	StatusExhausted         Status = "exhausted"
)

var transitions = map[Status][]Status{
	StatusCreated:           {StatusPendingPayment},
	StatusPendingPayment:    {StatusPaymentConfirmed, StatusFailed},
	StatusPaymentConfirmed:  {StatusCompleted, StatusRefunded},
	StatusFailed:            {StatusRecoveryScheduled},
	StatusRecoveryScheduled: {StatusPendingPayment, StatusExhausted},
	StatusCompleted:         nil,
	StatusRefunded:          nil,
	StatusExhausted:         nil,
}

var validStatuses = func() map[Status]struct{} {
	m := make(map[Status]struct{}, len(transitions))
	for s := range transitions {
		m[s] = struct{}{}
	}
	return m
}()

func (s Status) Valid() bool {
	_, ok := validStatuses[s]
	return ok
}

func (s Status) String() string { return string(s) }

func (s Status) IsTerminal() bool {
	return len(transitions[s]) == 0 && s.Valid()
}

func (s Status) IsRecoverable() bool {
	return s == StatusFailed || s == StatusRecoveryScheduled
}

func AllowedTransitions(s Status) []Status {
	return transitions[s]
}

func CanTransition(from, to Status) bool {
	for _, candidate := range transitions[from] {
		if candidate == to {
			return true
		}
	}
	return false
}
