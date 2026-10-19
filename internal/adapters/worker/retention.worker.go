package worker

import (
	"context"
	"log/slog"
	"time"
)

type RetentionRepository interface {
	DeleteDeliveries(ctx context.Context, days int) (int64, error)
	ScrubPayloads(ctx context.Context, days int) (int64, error)
	DeleteResolvedIncidents(ctx context.Context, days int) (int64, error)
}

type RetentionWorker struct {
	repo         RetentionRepository
	logger       *slog.Logger
	interval     time.Duration
	deliveryDays int
	payloadDays  int
	incidentDays int
}

type RetentionConfig struct {
	Interval     time.Duration
	DeliveryDays int
	PayloadDays  int
	IncidentDays int
}

func NewRetentionWorker(repo RetentionRepository, logger *slog.Logger, cfg RetentionConfig) *RetentionWorker {
	if cfg.Interval <= 0 {
		cfg.Interval = 6 * time.Hour
	}
	if cfg.DeliveryDays <= 0 {
		cfg.DeliveryDays = 30
	}
	if cfg.PayloadDays <= 0 {
		cfg.PayloadDays = 90
	}
	if cfg.IncidentDays <= 0 {
		cfg.IncidentDays = 180
	}
	return &RetentionWorker{repo: repo, logger: logger, interval: cfg.Interval, deliveryDays: cfg.DeliveryDays, payloadDays: cfg.PayloadDays, incidentDays: cfg.IncidentDays}
}

func (w *RetentionWorker) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "retention", w.interval, w.Tick)
}

func (w *RetentionWorker) Tick(ctx context.Context) {
	if n, err := w.repo.DeleteDeliveries(ctx, w.deliveryDays); err != nil {
		w.logger.ErrorContext(ctx, "retention_delete_deliveries_failed", slog.Any("error", err))
	} else if n > 0 {
		w.logger.InfoContext(ctx, "retention_deleted_deliveries", slog.Int64("rows", n))
	}
	if n, err := w.repo.ScrubPayloads(ctx, w.payloadDays); err != nil {
		w.logger.ErrorContext(ctx, "retention_scrub_payloads_failed", slog.Any("error", err))
	} else if n > 0 {
		w.logger.InfoContext(ctx, "retention_scrubbed_payloads", slog.Int64("rows", n))
	}
	if n, err := w.repo.DeleteResolvedIncidents(ctx, w.incidentDays); err != nil {
		w.logger.ErrorContext(ctx, "retention_delete_incidents_failed", slog.Any("error", err))
	} else if n > 0 {
		w.logger.InfoContext(ctx, "retention_deleted_incidents", slog.Int64("rows", n))
	}
}
