package outbox

import (
	"context"
	"time"
)

type Job struct {
	ID         string
	Type       string
	Payload    []byte
	Status     string
	Retries    int32
	MaxRetries int32
	NextRunAt  time.Time
	LastError  string
}
type CreateJobParams struct {
	Type           string
	Payload        []byte
	IdempotencyKey string
}
type RescheduleJobParams struct {
	ID        string
	Retries   int32
	NextRunAt time.Time
	LastError string
}
type JobRepository interface {
	CreateJob(context.Context, CreateJobParams) error
	FetchAndClaimJobs(context.Context, int) ([]Job, error)
	MarkJobDone(context.Context, string) error
	MarkJobDead(context.Context, string, string) error
	RescheduleJob(context.Context, RescheduleJobParams) error
	ResetStuckJobs(context.Context) error
	DeleteOldJobs(context.Context) error
	Ping(context.Context) error
}
