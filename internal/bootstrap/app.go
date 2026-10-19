package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"recova/internal/adapters/email"
	"recova/internal/adapters/gateways/flutterwave"
	"recova/internal/adapters/gateways/korapay"
	"recova/internal/adapters/gateways/monnify"
	"recova/internal/adapters/gateways/nomba"
	"recova/internal/adapters/gateways/paystack"
	"recova/internal/adapters/gateways/safehaven"
	"recova/internal/adapters/metrics"
	"recova/internal/adapters/notifiers"
	"recova/internal/adapters/notifiers/termii"
	"recova/internal/adapters/notifiers/whatsapp"
	outboxadapter "recova/internal/adapters/outbox"
	"recova/internal/adapters/postgres"
	repo "recova/internal/adapters/postgres/repositories"
	analyticsapp "recova/internal/application/analytics"
	apikeyapp "recova/internal/application/apikey"
	authapp "recova/internal/application/auth"
	dashboardapp "recova/internal/application/dashboard"
	disputesapp "recova/internal/application/disputes"
	expectedapp "recova/internal/application/expected"
	exportsapp "recova/internal/application/exports"
	gatewaysapp "recova/internal/application/gateways"
	incidentsapp "recova/internal/application/incidents"
	"recova/internal/application/ports"
	profileapp "recova/internal/application/profile"
	recoveryapp "recova/internal/application/recovery"
	settlementopsapp "recova/internal/application/settlementops"
	settlementsapp "recova/internal/application/settlements"
	transactionsapp "recova/internal/application/transactions"
	webhooksapp "recova/internal/application/webhooks"
	"recova/internal/config"
	"recova/internal/domain/recovery"
	emailjobs "recova/internal/handlers/email"
	infraoutbox "recova/internal/infra/outbox"
	"recova/internal/shared/authjwt"
	"recova/internal/shared/crypto"
)

type App struct {
	Config  *config.Config
	Logger  *slog.Logger
	DB      *postgres.DB
	Metrics *metrics.Metrics
	Clock   ports.Clock

	Gateways             *ports.Registry
	PayoutGateways       *ports.PayoutRegistry
	Notifier             ports.Notifier
	Email                ports.EmailSender
	Auth                 authapp.AuthService
	GatewaysService      *gatewaysapp.Service
	Settlements          *settlementsapp.Service
	SettlementOpsService settlementopsapp.SettlementOpsService
	IncidentService      incidentsapp.IncidentService
	ExpectedService      expectedapp.ExpectedService
	AnalyticsService     analyticsapp.AnalyticsService
	APIKeyService        apikeyapp.APIKeyService
	DisputeService       disputesapp.DisputeService
	Exports              exportsapp.ExportService
	Profile              *profileapp.Service
	JWT                  authjwt.Manager
	Secrets              ports.SecretBox

	Merchants      *repo.MerchantRepository
	Transactions   *repo.TransactionRepository
	Attempts       *repo.AttemptRepository
	Webhooks       *repo.WebhookRepository
	Recoveries     *repo.RecoveryRepository
	Outbox         *repo.OutboxRepository
	OutboxJobs     *repo.OutboxJobRepository
	SettlementOps  *repo.SettlementOpsRepository
	SettlementRepo *repo.SettlementRepository
	LedgerRepo     *repo.LedgerRepository
	Incidents      *repo.IncidentRepository
	Expected       *repo.ExpectedPaymentRepository
	JobNotifier    ports.JobNotifier
	Retention      *repo.RetentionRepository
	OutboxRegistry *infraoutbox.Registry

	Ingest      *webhooksapp.IngestWebhook
	EventReader *webhooksapp.EventReader
	Process     *webhooksapp.ProcessWebhook
	Reconcile   *transactionsapp.ReconcileTransaction
	Schedule    *recoveryapp.ScheduleRecovery
	Execute     *recoveryapp.ExecuteRecovery
	Dashboard   *dashboardapp.GetMerchantDashboard
	Control     *recoveryapp.RecoveryControl
}

func Build(ctx context.Context, cfg *config.Config) (*App, error) {
	config.AppConfig = *cfg
	logger := NewLogger(cfg.Log.Level)

	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	secretBox, err := crypto.NewAESGCM(cfg.EncryptionKey)
	if err != nil {
		db.Close()
		return nil, err
	}

	httpClient := &http.Client{Timeout: 15 * time.Second}
	gateways := ports.NewRegistry(
		paystack.NewClient(cfg.Paystack.BaseURL, httpClient),
		flutterwave.NewClient(cfg.Flutterwave.BaseURL, httpClient),
		korapay.NewClient(cfg.Korapay.BaseURL, httpClient),
		nomba.NewClient(cfg.Nomba.BaseURL, httpClient),
		safehaven.NewClient(cfg.SafeHaven.BaseURL, httpClient),
		monnify.NewClient(cfg.Monnify.BaseURL, httpClient),
	)
	payoutGateways := ports.NewPayoutRegistry(
		paystack.NewClient(cfg.Paystack.BaseURL, httpClient),
		flutterwave.NewClient(cfg.Flutterwave.BaseURL, httpClient),
		korapay.NewClient(cfg.Korapay.BaseURL, httpClient),
		nomba.NewClient(cfg.Nomba.BaseURL, httpClient),
		safehaven.NewClient(cfg.SafeHaven.BaseURL, httpClient),
	)

	notifier := notifiers.NewRouter(
		termii.NewClient(cfg.Termii.BaseURL, cfg.Termii.APIKey, cfg.Termii.Sender, httpClient),
		whatsapp.NewClient(cfg.WhatsApp.BaseURL, cfg.WhatsApp.APIKey, httpClient),
	)
	jwtManager := authjwt.Manager{AccessSecret: cfg.Auth.AccessSecret, RefreshSecret: cfg.Auth.RefreshSecret, AccessTTL: cfg.Auth.AccessTTL, RefreshTTL: cfg.Auth.RefreshTTL}

	clock := ports.SystemClock{}

	q := db.Queries
	merchants := repo.NewMerchantRepository(q)
	authRepo := repo.NewAuthRepository(db.Pool)
	emailSender := email.NewEmailService(authRepo, cfg.Resend.APIKey, cfg.Resend.FromEmail, httpClient)
	transactions := repo.NewTransactionRepository(q)
	settlementRepo := repo.NewSettlementRepository(q)
	ledgerRepo := repo.NewLedgerRepository(q)
	settlementOpsRepo := repo.NewSettlementOpsRepository(db.Pool)
	profileService := profileapp.NewService(authRepo, settlementOpsRepo)
	attempts := repo.NewAttemptRepository(q)
	webhooks := repo.NewWebhookRepository(q)
	recoveries := repo.NewRecoveryRepository(q)
	incidentsRepo := repo.NewIncidentRepository(q)
	expectedRepo := repo.NewExpectedPaymentRepository(q)
	analyticsRepo := repo.NewAnalyticsRepository(q)
	apiKeyRepo := repo.NewAPIKeyRepository(q)
	disputeRepo := repo.NewDisputeRepository(db.Pool)
	outbox := repo.NewOutboxRepository(q)
	outboxJobs := repo.NewOutboxJobRepository(outbox, db.Pool)
	retentionRepo := repo.NewRetentionRepository(db.Pool)
	outboxRegistry := infraoutbox.NewRegistry(logger)
	emailjobs.RegisterJobs(outboxRegistry, emailSender)
	infraoutbox.Init(outboxJobs)
	infraoutbox.SetRegistry(outboxRegistry)
	outboxNotifier := outboxadapter.NewNotifier(infraoutbox.NewNotifier(outboxJobs))

	policy := recovery.NewRetryPolicy(recovery.DefaultMaxAttempts)

	schedule := recoveryapp.NewScheduleRecovery(transactions, recoveries, outbox, policy, clock)
	ingest := webhooksapp.NewIngestWebhook(merchants, webhooks, gateways, secretBox, clock)
	eventReader := webhooksapp.NewEventReader(webhooks, gateways)
	process := webhooksapp.NewProcessWebhook(webhooks, transactions, attempts, outbox, gateways, payoutGateways, settlementRepo, schedule, clock, ledgerRepo, settlementOpsRepo, merchants, outboxNotifier, expectedRepo)
	reconcile := transactionsapp.NewReconcileTransaction(transactions, attempts, merchants, outbox, gateways, secretBox, schedule, clock)
	execute := recoveryapp.NewExecuteRecovery(transactions, attempts, recoveries, merchants, outbox, gateways, outboxNotifier, secretBox, clock, recoveryapp.ExecuteRecoveryConfig{
		CheckoutBaseURL: cfg.CheckoutBaseURL,
		BaseBackoff:     time.Minute,
		MaxBackoff:      30 * time.Minute,
	})
	dashboard := dashboardapp.NewGetMerchantDashboard(transactions, attempts, recoveries)
	control := recoveryapp.NewRecoveryControl(dashboard, attempts, recoveries, schedule)
	authService := authapp.NewAuthService(authapp.Dependencies{Repository: authRepo, JWT: jwtManager, Merchants: merchants, Secrets: secretBox, Clock: clock, Notifier: outboxNotifier, Audit: settlementOpsRepo})
	gatewayService := gatewaysapp.NewService(merchants, secretBox, webhooks, settlementOpsRepo)
	settlementService := settlementsapp.NewService(settlementRepo, merchants, gateways, payoutGateways, secretBox, ledgerRepo, settlementOpsRepo, outboxNotifier)
	settlementOpsService := settlementopsapp.NewSettlementOpsService(settlementopsapp.Dependencies{Repo: settlementOpsRepo, Merchants: merchants, Notifier: outboxNotifier})
	incidentService := incidentsapp.NewIncidentService(incidentsapp.Dependencies{Repo: incidentsRepo, Merchants: merchants, Notifier: outboxNotifier})
	expectedService := expectedapp.NewExpectedService(expectedapp.Dependencies{Repo: expectedRepo})
	analyticsService := analyticsapp.NewAnalyticsService(analyticsapp.Dependencies{Repo: analyticsRepo})
	apiKeyService := apikeyapp.NewAPIKeyService(apikeyapp.Dependencies{Repo: apiKeyRepo})
	disputeService := disputesapp.NewDisputeService(disputesapp.Dependencies{Repo: disputeRepo, Merchants: merchants, Notifier: outboxNotifier})
	exportsService := exportsapp.NewExportService(exportsapp.Dependencies{Ledger: settlementService, Incidents: incidentService, Webhooks: webhooks})

	return &App{
		Config: cfg, Logger: logger, DB: db, Metrics: metrics.New(), Clock: clock,
		Gateways: gateways, PayoutGateways: payoutGateways, Notifier: notifier, Email: emailSender, Auth: authService, GatewaysService: gatewayService, Settlements: settlementService, SettlementOpsService: settlementOpsService, IncidentService: incidentService, ExpectedService: expectedService, AnalyticsService: analyticsService, APIKeyService: apiKeyService, DisputeService: disputeService, Exports: exportsService, Profile: profileService, JWT: jwtManager, Secrets: secretBox,
		Merchants: merchants, Transactions: transactions, Attempts: attempts,
		Webhooks: webhooks, Recoveries: recoveries, Outbox: outbox, OutboxJobs: outboxJobs, OutboxRegistry: outboxRegistry, Retention: retentionRepo, SettlementOps: settlementOpsRepo, SettlementRepo: settlementRepo, LedgerRepo: ledgerRepo, Incidents: incidentsRepo, Expected: expectedRepo, JobNotifier: outboxNotifier,
		Ingest: ingest, EventReader: eventReader, Process: process, Reconcile: reconcile, Schedule: schedule,
		Execute: execute, Dashboard: dashboard, Control: control,
	}, nil
}

func NewLogger(level string) *slog.Logger {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return slog.New(handler)
}

func (a *App) Migrate(ctx context.Context) error {
	if err := a.DB.Migrate(ctx); err != nil {
		return fmt.Errorf("app: migrate: %w", err)
	}
	return nil
}
