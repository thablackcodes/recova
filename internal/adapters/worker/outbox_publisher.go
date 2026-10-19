package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/domain/outbox"
)

type EventHandler func(ctx context.Context, e *outbox.Event) error

type OutboxPublisher struct {
	outbox   outbox.Repository
	logger   *slog.Logger
	handlers map[string]EventHandler

	interval time.Duration
	batch    int
}

type OutboxPublisherConfig struct {
	Interval time.Duration
	Batch    int
}

func NewOutboxPublisher(o outbox.Repository, logger *slog.Logger, cfg OutboxPublisherConfig, handlers map[string]EventHandler) *OutboxPublisher {
	if cfg.Batch <= 0 {
		cfg.Batch = 100
	}
	if handlers == nil {
		handlers = map[string]EventHandler{}
	}
	return &OutboxPublisher{outbox: o, logger: logger, handlers: handlers, interval: cfg.Interval, batch: cfg.Batch}
}

func (w *OutboxPublisher) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "outbox_publisher", w.interval, w.Tick)
}

func (w *OutboxPublisher) Tick(ctx context.Context) {
	events, err := w.outbox.ListUnpublished(ctx, w.batch)
	if err != nil {
		w.logger.ErrorContext(ctx, "outbox_list_failed", slog.Any("error", err))
		return
	}
	for _, e := range events {
		if handler, ok := w.handlers[e.EventType]; ok {
			if err := handler(ctx, e); err != nil {
				w.logger.ErrorContext(ctx, "outbox_handler_failed",
					slog.String("event_type", e.EventType),
					slog.String("event_id", e.ID),
					slog.Any("error", err))
				continue
			}
		}
		if err := w.outbox.MarkPublished(ctx, e.ID); err != nil {
			w.logger.ErrorContext(ctx, "outbox_mark_failed",
				slog.String("event_id", e.ID), slog.Any("error", err))
		}
	}
}

func LoggingHandler(logger *slog.Logger) EventHandler {
	return func(ctx context.Context, e *outbox.Event) error {
		logger.InfoContext(ctx, "outbox_event",
			slog.String("event_type", e.EventType),
			slog.String("aggregate_id", e.AggregateID),
		)
		return nil
	}
}
