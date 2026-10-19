package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	httpadapter "recova/internal/adapters/http"
	"recova/internal/bootstrap"
	"recova/internal/config"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "apply database migrations and exit")
	flag.Parse()

	if err := run(*migrateOnly); err != nil {
		fmt.Fprintf(os.Stderr, "api: fatal: %v\n", err)
		os.Exit(1)
	}
}

func run(migrateOnly bool) error {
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
	if migrateOnly {
		application.Logger.Info("migrations_applied")
		return nil
	}

	logger := application.Logger

	router := gin.New()
	bootstrap.RegisterRoutes(router, bootstrap.RouteDependencies{
		Merchants:         application.Merchants,
		JWT:               application.JWT,
		RateLimitPerSec:   cfg.HTTP.RateLimitPerSec,
		MaxBodyBytes:      cfg.HTTP.MaxBodyBytes,
		HealthPing:        func(ctx context.Context) error { return application.DB.Pool.Ping(ctx) },
		Metrics:           application.Metrics,
		Auth:              application.Auth,
		Dashboard:         application.Dashboard,
		RecoveryControl:   application.Control,
		Gateways:          application.GatewaysService,
		Profile:           application.Profile,
		SettlementOps:     application.SettlementOpsService,
		Settlements:       application.Settlements,
		Incidents:         application.IncidentService,
		Expected:          application.ExpectedService,
		Analytics:         application.AnalyticsService,
		APIKeys:           application.APIKeyService,
		Disputes:          application.DisputeService,
		Exports:           application.Exports,
		Webhooks:          application.Ingest,
		WebhookEvents:     application.EventReader,
		WebhookDeliveries: application.Webhooks,
		SettlementRepo:    application.SettlementOps,
	})
	server := httpadapter.NewServer(httpadapter.Config{
		Addr:            fmt.Sprintf(":%d", cfg.HTTP.Port),
		ReadTimeout:     cfg.HTTP.ReadTimeout,
		WriteTimeout:    cfg.HTTP.WriteTimeout,
		IdleTimeout:     cfg.HTTP.IdleTimeout,
		ShutdownTimeout: cfg.HTTP.ShutdownTimeout,
	}, router, logger)

	errCh := make(chan error, 1)
	go func() { errCh <- server.Start() }()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutdown_signal_received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
