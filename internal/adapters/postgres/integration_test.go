//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"recova/internal/adapters/postgres"
	repositories "recova/internal/adapters/postgres/repositories"
	"recova/internal/domain/merchant"
	"recova/internal/domain/outbox"
	"recova/internal/domain/recovery"
	"recova/internal/domain/settlementops"
	"recova/internal/domain/transaction"
	"recova/internal/domain/webhook"
	"recova/internal/testutil"
	"recova/pkg/money"
)

func setup(t *testing.T) *postgres.DB {
	t.Helper()
	ctx := context.Background()

	db, err := postgres.Connect(ctx, testutil.StartPostgres(t))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(db.Close)

	if err := db.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func newMerchant(t *testing.T, db *postgres.DB, email string) *merchant.Merchant {
	t.Helper()
	repo := repositories.NewMerchantRepository(db.Queries)
	m := &merchant.Merchant{Name: "Acme", Email: email, WebhookAuthToken: "tok_" + email}
	if err := repo.Create(context.Background(), m); err != nil {
		t.Fatalf("create merchant: %v", err)
	}
	if m.ID == "" {
		t.Fatal("merchant ID was not populated after Create")
	}
	return m
}

func TestMerchantCreateAndFetch(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	repo := repositories.NewMerchantRepository(db.Queries)

	m := newMerchant(t, db, "acme@example.com")

	got, err := repo.GetByID(ctx, m.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Email != m.Email || got.WebhookAuthToken != m.WebhookAuthToken {
		t.Fatalf("round trip mismatch: %+v", got)
	}

	if _, err := repo.GetByAuthToken(ctx, m.WebhookAuthToken); err != nil {
		t.Fatalf("GetByAuthToken: %v", err)
	}

	gw := &merchant.Gateway{MerchantID: m.ID, Provider: "paystack", WebhookSecret: "enc1", SecretKey: "enc2", IsActive: true}
	if err := repo.UpsertGateway(ctx, gw); err != nil {
		t.Fatalf("UpsertGateway: %v", err)
	}
	gotGw, err := repo.GetGateway(ctx, m.ID, "paystack")
	if err != nil {
		t.Fatalf("GetGateway: %v", err)
	}
	if gotGw.WebhookSecret != "enc1" || gotGw.SecretKey != "enc2" {
		t.Fatalf("gateway mismatch: %+v", gotGw)
	}
}

func TestTransactionLifecycleAndOptimisticLock(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	m := newMerchant(t, db, "tx@example.com")
	repo := repositories.NewTransactionRepository(db.Queries)

	tx, err := transaction.New(m.ID, "idem-1", money.New(150025, money.NGN))
	if err != nil {
		t.Fatalf("new transaction: %v", err)
	}
	if err := repo.Create(ctx, tx); err != nil {
		t.Fatalf("create transaction: %v", err)
	}
	if tx.ID == "" {
		t.Fatal("transaction ID not populated")
	}

	if _, err := repo.GetByIdempotencyKey(ctx, m.ID, "idem-1"); err != nil {
		t.Fatalf("GetByIdempotencyKey: %v", err)
	}

	dupe, _ := transaction.New(m.ID, "idem-1", money.New(150025, money.NGN))
	if err := repo.Create(ctx, dupe); err == nil {
		t.Fatal("expected duplicate idempotency key to fail")
	}

	if err := repo.UpdateStatus(ctx, tx.ID, transaction.StatusCreated, transaction.StatusPendingPayment); err != nil {
		t.Fatalf("update status: %v", err)
	}
	if err := repo.UpdateStatus(ctx, tx.ID, transaction.StatusCreated, transaction.StatusFailed); err != transaction.ErrConflict {
		t.Fatalf("stale transition err = %v, want ErrConflict", err)
	}

	counts, err := repo.CountByStatus(ctx)
	if err != nil {
		t.Fatalf("CountByStatus: %v", err)
	}
	if counts[transaction.StatusPendingPayment] != 1 {
		t.Fatalf("pending_payment count = %d, want 1", counts[transaction.StatusPendingPayment])
	}
}

func TestWebhookDeduplication(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	m := newMerchant(t, db, "wh@example.com")
	repo := repositories.NewWebhookRepository(db.Queries)

	e := &webhook.Event{
		MerchantID:      m.ID,
		Provider:        "paystack",
		ProviderEventID: "charge.success:1",
		EventType:       "charge.success",
		Payload:         []byte(`{"event":"charge.success"}`),
		SignatureValid:  true,
	}
	created, err := repo.Create(ctx, e)
	if err != nil || !created {
		t.Fatalf("first create: created=%v err=%v", created, err)
	}

	dup := *e
	created, err = repo.Create(ctx, &dup)
	if err != nil {
		t.Fatalf("duplicate create err: %v", err)
	}
	if created {
		t.Fatal("expected duplicate webhook to be rejected")
	}

	pending, err := repo.ListUnprocessed(ctx, 10)
	if err != nil {
		t.Fatalf("ListUnprocessed: %v", err)
	}
	if len(pending) != 1 {
		t.Fatalf("unprocessed = %d, want 1", len(pending))
	}
	if err := repo.MarkProcessed(ctx, e.ID); err != nil {
		t.Fatalf("MarkProcessed: %v", err)
	}
	pending, _ = repo.ListUnprocessed(ctx, 10)
	if len(pending) != 0 {
		t.Fatalf("unprocessed after mark = %d, want 0", len(pending))
	}
}

func TestWebhookRelayReplayPreservesHistoryAndScopesMerchant(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	m := newMerchant(t, db, "relay-replay@example.com")
	repo := repositories.NewSettlementOpsRepository(db.Pool)
	payload := []byte(`{"event":"payment.success"}`)
	if err := repo.EnqueueRelay(ctx, &settlementops.RelayJob{MerchantID: m.ID, EventID: "evt-replay-1", URL: "https://old.example/hooks", Provider: "safehaven", Signature: "sig", Payload: payload}); err != nil {
		t.Fatalf("enqueue relay: %v", err)
	}
	deliveries, err := repo.ListRelayJobs(ctx, m.ID, 10, 0)
	if err != nil || len(deliveries) != 1 {
		t.Fatalf("list relay: count=%d err=%v", len(deliveries), err)
	}
	original := deliveries[0]
	for i := 0; i < 12; i++ {
		if err := repo.RetryRelay(ctx, original.ID, "endpoint unavailable", 502, "bad gateway"); err != nil {
			t.Fatalf("mark failed attempt %d: %v", i+1, err)
		}
	}

	replay, err := repo.ReplayFailedRelay(ctx, m.ID, original.ID, "https://fixed.example/hooks")
	if err != nil {
		t.Fatalf("replay failed delivery: %v", err)
	}
	if replay.ID == original.ID || replay.ReplayOfID != original.ID || replay.ReplayNumber != 1 || replay.URL != "https://fixed.example/hooks" || string(replay.Payload) != string(payload) || replay.Signature != "sig" {
		t.Fatalf("replay did not preserve/link original delivery correctly: %+v", replay)
	}

	if _, err := repo.ReplayFailedRelay(ctx, m.ID, original.ID, "https://fixed.example/hooks"); err == nil {
		t.Fatal("expected a duplicate replay request for the same failed delivery to be rejected")
	}
	other := newMerchant(t, db, "other-relay@example.com")
	if _, err := repo.ReplayFailedRelay(ctx, other.ID, original.ID, "https://attacker.example/hooks"); err == nil {
		t.Fatal("expected cross-merchant replay to be rejected")
	}
}

func TestRecoveryClaimDue(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	m := newMerchant(t, db, "rec@example.com")
	txRepo := repositories.NewTransactionRepository(db.Queries)
	repo := repositories.NewRecoveryRepository(db.Queries)

	tx, _ := transaction.New(m.ID, "idem-rec", money.New(5000, money.NGN))
	if err := txRepo.Create(ctx, tx); err != nil {
		t.Fatalf("create tx: %v", err)
	}

	future := &recovery.Job{TransactionID: tx.ID, Type: recovery.TypeNotifyMerchant, ScheduledAt: time.Now().Add(time.Hour), MaxAttempts: 3}
	if err := repo.Create(ctx, future); err != nil {
		t.Fatalf("create future job: %v", err)
	}
	due := &recovery.Job{TransactionID: tx.ID, Type: recovery.TypeNotifyMerchant, ScheduledAt: time.Now().Add(-time.Minute), MaxAttempts: 3}
	if err := repo.Create(ctx, due); err != nil {
		t.Fatalf("create due job: %v", err)
	}

	claimed, err := repo.ClaimDue(ctx, 10)
	if err != nil {
		t.Fatalf("ClaimDue: %v", err)
	}
	if len(claimed) != 1 {
		t.Fatalf("claimed = %d, want 1", len(claimed))
	}
	if claimed[0].ID != due.ID || claimed[0].Status != recovery.StatusProcessing {
		t.Fatalf("claimed wrong job: %+v", claimed[0])
	}

	count, err := repo.PendingCount(ctx)
	if err != nil {
		t.Fatalf("PendingCount: %v", err)
	}
	if count != 1 {
		t.Fatalf("pending count = %d, want 1 (the future job)", count)
	}
}

func TestOutbox(t *testing.T) {
	db := setup(t)
	ctx := context.Background()
	repo := repositories.NewOutboxRepository(db.Queries)

	e := &outbox.Event{
		AggregateType: "transaction",
		AggregateID:   "11111111-1111-1111-1111-111111111111",
		EventType:     outbox.TypeTransactionSucceeded,
		Payload:       []byte(`{}`),
	}
	if err := repo.Create(ctx, e); err != nil {
		t.Fatalf("create outbox event: %v", err)
	}
	events, err := repo.ListUnpublished(ctx, 10)
	if err != nil {
		t.Fatalf("ListUnpublished: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("unpublished = %d, want 1", len(events))
	}
	if err := repo.MarkPublished(ctx, e.ID); err != nil {
		t.Fatalf("MarkPublished: %v", err)
	}
	events, _ = repo.ListUnpublished(ctx, 10)
	if len(events) != 0 {
		t.Fatalf("unpublished after mark = %d, want 0", len(events))
	}
}
