//go:build integration

package http_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"recova/internal/adapters/gateways/paystack"
	httpadapter "recova/internal/adapters/http"
	"recova/internal/adapters/worker"
	"recova/internal/bootstrap"
	"recova/internal/config"
	"recova/internal/domain/merchant"
	"recova/internal/domain/transaction"
	"recova/internal/testutil"
	"recova/pkg/utils"
)

func buildApp(t *testing.T) *bootstrap.App {
	t.Helper()
	ctx := context.Background()
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	cfg := &config.Config{
		Env:              "test",
		DatabaseURL:      testutil.StartPostgres(t),
		EncryptionKeyHex: hex.EncodeToString(key),
		EncryptionKey:    key,
		CheckoutBaseURL:  "https://checkout.recova.test",
		Log:              config.LogConfig{Level: "error"},
		Paystack:         config.GatewayConfig{BaseURL: "https://api.paystack.co"},
		Flutterwave:      config.GatewayConfig{BaseURL: "https://api.flutterwave.com/v3"},
	}
	application, err := bootstrap.Build(ctx, cfg)
	if err != nil {
		t.Fatalf("app.Build: %v", err)
	}
	t.Cleanup(application.DB.Close)
	if err := application.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return application
}

func newTestServer(t *testing.T, application *bootstrap.App) *httptest.Server {
	t.Helper()
	router := gin.New()
	bootstrap.RegisterRoutes(router, bootstrap.RouteDependencies{
		Merchants:         application.Merchants,
		JWT:               application.JWT,
		RateLimitPerSec:   1000,
		MaxBodyBytes:      1 << 20,
		HealthPing:        func(ctx context.Context) error { return application.DB.Pool.Ping(ctx) },
		Metrics:           application.Metrics,
		Auth:              application.Auth,
		Dashboard:         application.Dashboard,
		RecoveryControl:   application.Control,
		Gateways:          application.GatewaysService,
		Profile:           application.Profile,
		SettlementOps:     application.SettlementOpsService,
		Settlements:       application.Settlements,
		Webhooks:          application.Ingest,
		WebhookDeliveries: application.Webhooks,
		SettlementRepo:    application.SettlementOps,
	})
	server := httpadapter.NewServer(httpadapter.Config{
		Addr:            ":0",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     30 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}, router, slog.New(slog.NewTextHandler(discard{}, nil)))

	ts := httptest.NewServer(server.Handler())
	t.Cleanup(ts.Close)
	return ts
}

type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }

func provisionMerchant(ctx context.Context, app *bootstrap.App, name, email, webhookSecret, secretKey string) (string, error) {
	m := &merchant.Merchant{Name: name, Email: email, WebhookAuthToken: utils.NewID(), IsActive: true}
	if err := app.Merchants.Create(ctx, m); err != nil {
		return "", err
	}
	webhook, err := app.Secrets.Encrypt(webhookSecret)
	if err != nil {
		return "", err
	}
	key, err := app.Secrets.Encrypt(secretKey)
	if err != nil {
		return "", err
	}
	if err := app.Merchants.UpsertGateway(ctx, &merchant.Gateway{MerchantID: m.ID, Provider: "paystack", WebhookSecret: webhook, SecretKey: key, IsActive: true}); err != nil {
		return "", err
	}
	return m.ID, nil
}

func TestEndToEndSuccessfulPayment(t *testing.T) {
	ctx := context.Background()
	application := buildApp(t)
	ts := newTestServer(t, application)

	const webhookSecret = "sk_test_e2e_secret"
	merchantID, err := provisionMerchant(ctx, application, "E2E Merchant", "e2e@example.com", webhookSecret, "sk_test_key")
	if err != nil {
		t.Fatalf("register merchant: %v", err)
	}

	payload := []byte(`{"event":"charge.success","data":{"id":99001,"reference":"e2e-ref-1","status":"success","amount":150025,"currency":"NGN","customer":{"email":"buyer@example.com"}}}`)
	sig := paystack.Sign(payload, webhookSecret)

	url := fmt.Sprintf("%s/v1/webhooks/paystack/%s", ts.URL, merchantID)
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	req.Header.Set("x-paystack-signature", sig)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post webhook: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("webhook status = %d, want 200", resp.StatusCode)
	}

	processor := worker.NewWebhookProcessor(application.Webhooks, application.Process, application.Logger, worker.WebhookProcessorConfig{Batch: 10})
	processor.Tick(ctx)

	tx, err := application.Transactions.GetByIdempotencyKey(ctx, merchantID, "e2e-ref-1")
	if err != nil {
		t.Fatalf("get transaction: %v", err)
	}
	if tx.Status != transaction.StatusPaymentConfirmed {
		t.Fatalf("status = %s, want payment_confirmed", tx.Status)
	}
	if tx.Amount.AmountMinor() != 150025 {
		t.Fatalf("amount = %d, want 150025", tx.Amount.AmountMinor())
	}

	attempts, err := application.Attempts.ListByTransaction(ctx, tx.ID)
	if err != nil {
		t.Fatalf("list attempts: %v", err)
	}
	if len(attempts) != 1 {
		t.Fatalf("attempts = %d, want 1", len(attempts))
	}

	jobs, err := application.Recoveries.ListByTransaction(ctx, tx.ID)
	if err != nil {
		t.Fatalf("list recovery jobs: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("expected no recovery jobs on success, got %d", len(jobs))
	}
}

func TestEndToEndDuplicateAndBadSignature(t *testing.T) {
	ctx := context.Background()
	application := buildApp(t)
	ts := newTestServer(t, application)

	const webhookSecret = "sk_test_dup_secret"
	merchantID, err := provisionMerchant(ctx, application, "Dup Merchant", "dup@example.com", webhookSecret, "sk")
	if err != nil {
		t.Fatalf("register merchant: %v", err)
	}

	payload := []byte(`{"event":"charge.success","data":{"id":99002,"reference":"dup-ref-1","status":"success","amount":1000,"currency":"NGN","customer":{"email":"b@example.com"}}}`)
	url := fmt.Sprintf("%s/v1/webhooks/paystack/%s", ts.URL, merchantID)

	post := func(sig string) int {
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
		req.Header.Set("x-paystack-signature", sig)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}

	if code := post("deadbeef"); code != http.StatusAccepted {
		t.Fatalf("bad signature status = %d, want 202", code)
	}

	good := paystack.Sign(payload, webhookSecret)
	if code := post(good); code != http.StatusOK {
		t.Fatalf("first delivery status = %d, want 200", code)
	}
	if code := post(good); code != http.StatusOK {
		t.Fatalf("duplicate delivery status = %d, want 200", code)
	}

	pending, err := application.Webhooks.ListUnprocessed(ctx, 10)
	if err != nil {
		t.Fatalf("list unprocessed: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("stored events = %d, want 1 (bad signature is upgraded by the valid delivery)", len(pending))
	}
}
