package worker

import (
	"context"
	"log/slog"
	"time"

	"recova/internal/adapters/metrics"
	"recova/internal/domain/transaction"
)

type Stats struct {
	transactions transaction.Repository
	logger       *slog.Logger
	metrics      *metrics.Metrics

	interval time.Duration
}

type StatsConfig struct {
	Interval time.Duration
}

func NewStats(tx transaction.Repository, logger *slog.Logger, m *metrics.Metrics, cfg StatsConfig) *Stats {
	return &Stats{transactions: tx, logger: logger, metrics: m, interval: cfg.Interval}
}

func (w *Stats) Run(ctx context.Context) {
	runLoop(ctx, w.logger, "stats", w.interval, w.Tick)
}

func (w *Stats) Tick(ctx context.Context) {
	if w.metrics == nil {
		return
	}
	counts, err := w.transactions.CountByStatus(ctx)
	if err != nil {
		w.logger.ErrorContext(ctx, "stats_count_failed", slog.Any("error", err))
		return
	}
	for status, count := range counts {
		w.metrics.TransactionsByStatus.WithLabelValues(string(status)).Set(float64(count))
	}
}
