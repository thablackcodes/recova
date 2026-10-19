package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
)

type Registry struct {
	mu       sync.RWMutex
	handlers map[JobType]JobHandler
	logger   *slog.Logger
}

func NewRegistry(logger *slog.Logger) *Registry {
	return &Registry{handlers: make(map[JobType]JobHandler), logger: logger}
}
func (r *Registry) Register(jobType JobType, handler JobHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[jobType] = handler
}
func (r *Registry) Handle(ctx context.Context, job PublishToQueue) error {
	r.mu.RLock()
	handler, ok := r.handlers[JobType(job.Type)]
	r.mu.RUnlock()
	if !ok {
		if r.logger != nil {
			r.logger.Warn("outbox_handler_missing", "type", job.Type)
		}
		return nil
	}
	return handler(ctx, job)
}
func (r *Registry) HandleMessageBytes(ctx context.Context, body []byte) error {
	var job PublishToQueue
	if err := json.Unmarshal(body, &job); err != nil {
		return fmt.Errorf("invalid outbox message: %w", err)
	}
	return r.Handle(ctx, job)
}
