package outbox

import (
	"context"

	"recova/internal/application/ports"
	infraoutbox "recova/internal/infra/outbox"
)

type notifierAdapter struct{ notifier infraoutbox.Notifier }

func NewNotifier(notifier infraoutbox.Notifier) ports.JobNotifier {
	return notifierAdapter{notifier: notifier}
}

func (a notifierAdapter) Publish(ctx context.Context, job ports.OutboxJob) error {
	return a.notifier.Publish(ctx, infraoutbox.PublishToQueue{
		Type: job.Type, UserID: job.UserID, Email: job.Email, FullName: job.FullName, Text: job.Text,
		TicketID: job.TicketID, DisputeType: job.DisputeType, Payload: job.Payload,
	})
}
