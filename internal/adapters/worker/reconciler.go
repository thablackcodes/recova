package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/application/ports"
	"recova/internal/application/transactions"
	"recova/internal/domain/transaction"
)

type Reconciler struct {
	transactions transaction.Repository
	reconcile    *transactions.ReconcileTransaction
	clock        ports.Clock
	logger       *slog.Logger

	interval  time.Duration
	batch     int
	threshold time.Duration
}

type ReconcilerConfig struct {
	Interval  time.Duration
	Batch     int
	Threshold time.Duration
}

func NewReconciler(
	tx transaction.Repository,
	r *transactions.ReconcileTransaction,
	clock ports.Clock,
	logger *slog.Logger,
	cfg ReconcilerConfig,
) *Reconciler {
	if cfg.Batch <= 0 {
		cfg.Batch = 100
	}
	if cfg.Threshold <= 0 {
		cfg.Threshold = 2 * time.Minute
	}
	return &Reconciler{
		transactions: tx, reconcile: r, clock: clock, logger: logger,
		interval: cfg.Interval, batch: cfg.Batch, threshold: cfg.Threshold,
	}
}

func (w *Reconciler) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "reconciler", w.interval, w.Tick)
}

func (w *Reconciler) Tick(ctx context.Context) {
	cutoff := w.clock.Now().Add(-w.threshold)
	txs, err := w.transactions.ListPendingOlderThan(ctx, cutoff, w.batch)
	if err != nil {
		w.logger.ErrorContext(ctx, "reconciler_list_failed", slog.Any("error", err))
		return
	}
	for _, tx := range txs {
		if err := w.reconcile.Execute(ctx, tx.ID); err != nil {
			w.logger.ErrorContext(ctx, "reconcile_failed",
				slog.String("transaction_id", tx.ID), slog.Any("error", err))
		}
	}
	if len(txs) > 0 {
		w.logger.InfoContext(ctx, "reconciled", slog.Int("count", len(txs)))
	}
}
