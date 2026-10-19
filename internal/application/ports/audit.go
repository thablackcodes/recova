package ports

import "context"

type AuditLogger interface {
	AddAuditEvent(context.Context, string, string, string, string, map[string]any) error
}
