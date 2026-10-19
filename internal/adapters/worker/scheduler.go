package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/application/ports"
	recoveryapp "recova/internal/application/recovery"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
)

type Scheduler struct {
	transactions transaction.Repository
	recoveries   recovery.Repository
	schedule     *recoveryapp.ScheduleRecovery
	clock        ports.Clock
	logger       *slog.Logger

	interval  time.Duration
	batch     int
	threshold time.Duration
}

type SchedulerConfig struct {
	Interval  time.Duration
	Batch     int
	Threshold time.Duration
}

func NewScheduler(
	tx transaction.Repository,
	r recovery.Repository,
	s *recoveryapp.ScheduleRecovery,
	clock ports.Clock,
	logger *slog.Logger,
	cfg SchedulerConfig,
) *Scheduler {
	if cfg.Batch <= 0 {
		cfg.Batch = 100
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = 5 * time.Minute
	}
	return &Scheduler{transactions: tx, recoveries: r, schedule: s, clock: clock, logger: logger,
		interval: cfg.Interval, batch: cfg.Batch, threshold: cfg.Threshold}
}

func (w *Scheduler) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "scheduler", w.interval, w.Tick)
}

func (w *Scheduler) Tick(ctx context.Context) {
	cutoff := w.clock.Now().Add(-w.threshold)
	txs, err := w.transactions.ListFailedOlderThan(ctx, cutoff, w.batch)
	if err != nil {
		w.logger.ErrorContext(ctx, "scheduler_list_failed", slog.Any("error", err))
		return
	}
	for _, tx := range txs {
		jobs, err := w.recoveries.ListByTransaction(ctx, tx.ID)
		if err != nil {
			w.logger.ErrorContext(ctx, "scheduler_jobs_failed",
				slog.String("transaction_id", tx.ID), slog.Any("error", err))
			continue
		}
		if len(jobs) > 0 {
			continue
		}
		if _, err := w.schedule.Execute(ctx, tx.ID, recovery.KindNetworkTimeout, 0); err != nil {
			w.logger.ErrorContext(ctx, "scheduler_enqueue_failed",
				slog.String("transaction_id", tx.ID), slog.Any("error", err))
		}
	}
}
