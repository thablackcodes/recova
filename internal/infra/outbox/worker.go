package outbox

import (
	"context"
	"log/slog"
	"math"
	"time"
)

func StartWorkers(repo JobRepository, registry *Registry, count int, ctx context.Context, logger *slog.Logger) {
	if count <= 0 {
		count = 1
	}
	for i := 0; i < count; i++ {
		go runWorker(repo, registry, i, ctx, logger)
	}
}
func runWorker(repo JobRepository, registry *Registry, id int, ctx context.Context, logger *slog.Logger) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processBatch(repo, registry, id, ctx, logger)
		}
	}
}
func processBatch(repo JobRepository, registry *Registry, id int, ctx context.Context, logger *slog.Logger) {
	jobs, err := repo.FetchAndClaimJobs(ctx, id)
	if err != nil {
		if logger != nil {
			logger.Error("outbox_fetch_failed", "error", err)
		}
		return
	}
	for _, job := range jobs {
		err := registry.HandleMessageBytes(ctx, job.Payload)
		if err == nil {
			err = repo.MarkJobDone(ctx, job.ID)
		} else if IsPermanent(err) {
			_ = repo.MarkJobDead(ctx, job.ID, err.Error())
		} else {
			retries := job.Retries + 1
			if retries >= job.MaxRetries {
				_ = repo.MarkJobDead(ctx, job.ID, err.Error())
			} else {
				_ = repo.RescheduleJob(ctx, RescheduleJobParams{ID: job.ID, Retries: retries, NextRunAt: time.Now().Add(time.Duration(math.Pow(2, float64(retries))) * time.Second), LastError: err.Error()})
			}
		}
		if err != nil && logger != nil {
			logger.Error("outbox_job_failed", "job_id", job.ID, "error", err)
		}
	}
}
