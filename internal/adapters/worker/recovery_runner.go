package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/adapters/metrics"
	recoveryapp "recova/internal/application/recovery"
	"recova/internal/domain/recovery"
)

type RecoveryRunner struct {
	recoveries recovery.Repository
	execute    *recoveryapp.ExecuteRecovery
	logger     *slog.Logger
	metrics    *metrics.Metrics

	interval time.Duration
	batch    int
}

type RecoveryRunnerConfig struct {
	Interval time.Duration
	Batch    int
}

func NewRecoveryRunner(
	r recovery.Repository,
	e *recoveryapp.ExecuteRecovery,
	logger *slog.Logger,
	m *metrics.Metrics,
	cfg RecoveryRunnerConfig,
) *RecoveryRunner {
	if cfg.Batch <= 0 {
		cfg.Batch = 50
	}
	return &RecoveryRunner{recoveries: r, execute: e, logger: logger, metrics: m, interval: cfg.Interval, batch: cfg.Batch}
}

func (w *RecoveryRunner) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "recovery_runner", w.interval, w.Tick)
}

func (w *RecoveryRunner) Tick(ctx context.Context) {
	jobs, err := w.recoveries.ClaimDue(ctx, w.batch)
	if err != nil {
		w.logger.ErrorContext(ctx, "recovery_claim_failed", slog.Any("error", err))
		return
	}
	for _, job := range jobs {
		err := w.execute.Execute(ctx, job)
		result := "success"
		if err != nil {
			result = "error"
			w.logger.ErrorContext(ctx, "recovery_execute_failed",
				slog.String("job_id", job.ID),
				slog.String("type", string(job.Type)),
				slog.Any("error", err))
		}
		if w.metrics != nil {
			w.metrics.RecoveryExecuted.WithLabelValues(string(job.Type), result).Inc()
		}
	}

	if w.metrics != nil {
		if depth, err := w.recoveries.PendingCount(ctx); err == nil {
			w.metrics.RecoveryQueueDepth.Set(float64(depth))
		}
	}
}
