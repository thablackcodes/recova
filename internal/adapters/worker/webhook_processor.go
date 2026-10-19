package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/application/webhooks"
	"recova/internal/domain/webhook"
)

type WebhookProcessor struct {
	webhooks webhook.Repository
	process  *webhooks.ProcessWebhook
	logger   *slog.Logger

	interval time.Duration
	batch    int
}

type WebhookProcessorConfig struct {
	Interval time.Duration
	Batch    int
}

func NewWebhookProcessor(w webhook.Repository, p *webhooks.ProcessWebhook, logger *slog.Logger, cfg WebhookProcessorConfig) *WebhookProcessor {
	if cfg.Batch <= 0 {
		cfg.Batch = 100
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 2 * time.Second
	}
	return &WebhookProcessor{webhooks: w, process: p, logger: logger, interval: cfg.Interval, batch: cfg.Batch}
}

func (w *WebhookProcessor) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "webhook_processor", w.interval, w.Tick)
}

func (w *WebhookProcessor) Tick(ctx context.Context) {
	events, err := w.webhooks.ListUnprocessed(ctx, w.batch)
	if err != nil {
		w.logger.ErrorContext(ctx, "webhook_list_failed", slog.Any("error", err))
		return
	}
	for _, e := range events {
		if err := w.process.Execute(ctx, e.ID); err != nil {
			w.logger.ErrorContext(ctx, "webhook_process_failed",
				slog.String("event_id", e.ID), slog.Any("error", err))
		}
	}
}
