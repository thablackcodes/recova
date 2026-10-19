package dispute

type Status string

const (
	StatusReceived         Status = "received"
	StatusEvidenceRequired Status = "evidence_required"
	StatusUnderReview      Status = "under_review"
	StatusWon              Status = "won"
	StatusLost             Status = "lost"
	StatusAccepted         Status = "accepted"
	StatusExpired          Status = "expired"
)

var transitions = map[Status][]Status{
	StatusReceived:         {StatusEvidenceRequired, StatusUnderReview, StatusAccepted, StatusExpired, StatusWon, StatusLost},
	StatusEvidenceRequired: {StatusUnderReview, StatusAccepted, StatusExpired, StatusWon, StatusLost},
	StatusUnderReview:      {StatusWon, StatusLost, StatusAccepted, StatusExpired},
	StatusWon:              nil,
	StatusLost:             nil,
	StatusAccepted:         nil,
	StatusExpired:          nil,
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

func (s Status) IsTerminal() bool {
	return len(transitions[s]) == 0 && s.Valid()
}

func CanTransition(from, to Status) bool {
	for _, candidate := range transitions[from] {
		if candidate == to {
			return true
		}
	}
	return false
}
