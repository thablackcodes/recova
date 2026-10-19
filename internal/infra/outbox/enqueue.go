package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
)

var jobRepo JobRepository
var Queue *JobQueue
var jobRegistry *Registry

type JobQueue struct{ jobRepo JobRepository }

func Init(repo JobRepository)        { jobRepo = repo; Queue = &JobQueue{jobRepo: repo} }
func SetRegistry(registry *Registry) { jobRegistry = registry }
func (q *JobQueue) Publish(job PublishToQueue) error {
	if q == nil || q.jobRepo == nil {
		return fmt.Errorf("outbox: queue not initialized")
	}
	return Enqueue(context.Background(), job, nil)
}
func Enqueue(ctx context.Context, job PublishToQueue, idempotencyKey *string) error {
	if jobRepo == nil {
		return fmt.Errorf("outbox: repository not initialized")
	}
	payload, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("outbox: marshal job: %w", err)
	}
	key := ""
	if idempotencyKey != nil {
		key = *idempotencyKey
	}
	return jobRepo.CreateJob(ctx, CreateJobParams{Type: job.Type, Payload: payload, IdempotencyKey: key})
}
func Notify(userID string, params NotifyParams) error {
	channels := params.Channels
	if len(channels) == 0 {
		channels = []string{"in_app"}
	}
	return Enqueue(context.Background(), PublishToQueue{Type: "NOTIFICATION_EVENT", UserID: userID, Notification: &NotificationPayload{UserID: userID, Title: params.Title, Message: params.Message, Type: params.Type, Channels: channels, Metadata: params.Metadata}}, &params.Key)
}
func NewNotifier(repo JobRepository) Notifier { return &notifier{repo: repo} }

type Notifier interface {
	Notify(context.Context, string, NotifyParams) error
	Publish(context.Context, PublishToQueue) error
}
type notifier struct{ repo JobRepository }

func (n *notifier) Notify(ctx context.Context, userID string, p NotifyParams) error {
	return Enqueue(ctx, PublishToQueue{Type: "NOTIFICATION_EVENT", UserID: userID, Notification: &NotificationPayload{UserID: userID, Title: p.Title, Message: p.Message, Type: p.Type, Channels: p.Channels, Metadata: p.Metadata}}, &p.Key)
}
func (n *notifier) Publish(ctx context.Context, job PublishToQueue) error {
	key := uuid.NewString()
	return Enqueue(ctx, job, &key)
}
