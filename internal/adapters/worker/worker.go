package worker

import (
	"context"
	"log/slog"
	"time"
)

func runLoop(ctx context.Context, logger *slog.Logger, name string, interval time.Duration, tick func(ctx context.Context)) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	logger.Info("worker_started", slog.String("worker", name), slog.Duration("interval", interval))

	tick(ctx)
	for {
		select {
		case <-ctx.Done():
			logger.Info("worker_stopped", slog.String("worker", name))
			return
		case <-ticker.C:
			tick(ctx)
		}
	}
}
