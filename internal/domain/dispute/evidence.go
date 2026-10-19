package dispute

import "time"

type Evidence struct {
	ID          string
	DisputeID   string
	Kind        EvidenceKind
	Label       string
	ContentType string
	Content     string
	URL         string
	Source      string
	CreatedAt   time.Time
}
