package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"recova/internal/adapters/worker"
	"recova/internal/bootstrap"
	"recova/internal/config"
	domainoutbox "recova/internal/domain/outbox"
	infraoutbox "recova/internal/infra/outbox"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "worker: fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		return err
	}
	defer application.DB.Close()

	if err := application.Migrate(ctx); err != nil {
		return err
	}

	logger := application.Logger
	wcfg := cfg.Worker

	webhookProcessor := worker.NewWebhookProcessor(application.Webhooks, application.Process, logger, worker.WebhookProcessorConfig{
		Interval: 2 * time.Second,
		Batch:    200,
	})
	logOutboxEvent := func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		logger.InfoContext(ctx, "outbox_event", "type", job.Type, "user_id", job.UserID)
		return nil
	}
	application.OutboxRegistry.Register(domainoutbox.TypeTransactionSucceeded, logOutboxEvent)
	application.OutboxRegistry.Register(domainoutbox.TypeTransactionFailed, logOutboxEvent)
	infraoutbox.StartWorkers(application.OutboxJobs, application.OutboxRegistry, 1, ctx, logger)
	stats := worker.NewStats(application.Transactions, logger, application.Metrics, worker.StatsConfig{
		Interval: wcfg.OutboxInterval,
	})
	workerNotifier := infraoutbox.NewNotifier(application.OutboxJobs)
	relayWorker := worker.NewRelayWorker(application.SettlementOps, application.Merchants, workerNotifier)
	settlementReconciler := worker.NewSettlementReconciler(application.SettlementOps, application.SettlementRepo, application.Merchants, application.Gateways, application.PayoutGateways, application.Secrets, application.LedgerRepo, workerNotifier)
	incidentDetector := worker.NewIncidentDetector(application.IncidentService, application.ExpectedService, application.DisputeService, logger, worker.IncidentDetectorConfig{
		Interval:    time.Minute,
		StuckAfter:  30 * time.Minute,
		DisputeSoon: 24 * time.Hour,
		Batch:       200,
	})

	retentionWorker := worker.NewRetentionWorker(application.Retention, logger, worker.RetentionConfig{
		Interval:     6 * time.Hour,
		DeliveryDays: cfg.Retention.DeliveryDays,
		PayloadDays:  cfg.Retention.PayloadDays,
		IncidentDays: cfg.Retention.IncidentDays,
	})

	runners := []interface{ Run(context.Context) }{
		webhookProcessor, stats, relayWorker, settlementReconciler, incidentDetector, retentionWorker,
	}

	var wg sync.WaitGroup
	for _, r := range runners {
		wg.Add(1)
		go func(r interface{ Run(context.Context) }) {
			defer wg.Done()
			r.Run(ctx)
		}(r)
	}

	<-ctx.Done()
	logger.Info("worker_shutdown_signal_received")
	wg.Wait()
	return nil
}
