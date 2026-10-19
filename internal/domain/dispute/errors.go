package dispute

import "errors"

var (
	ErrInvalidStatus      = errors.New("dispute: invalid status transition")
	ErrInvalidReason      = errors.New("dispute: invalid dispute reason")
	ErrInvalidEvidence    = errors.New("dispute: invalid evidence payload")
	ErrDisputeNotFound    = errors.New("dispute: not found")
	ErrDisputeExists      = errors.New("dispute: already exists")
	ErrAlreadyResolved    = errors.New("dispute: already resolved")
	ErrNotOpenForEvidence = errors.New("dispute: dispute is not open for evidence submission")
	ErrNotInEvidenceState = errors.New("dispute: dispute not in evidence required state")
)
