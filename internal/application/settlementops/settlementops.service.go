package settlementops

import (
	"context"
	"fmt"
	"log"
	"strings"

	"recova/internal/application/ports"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlementops"
)

type SettlementOpsService interface {
	Health(ctx context.Context, merchantID string) ([]settlementops.ProviderHealth, error)
	Reconcile(ctx context.Context, merchantID, actorID, provider string, rows []settlementops.ReconciliationRow) (settlementops.ReconciliationResult, error)
	Routes(ctx context.Context, merchantID, currency string, amount int64) ([]settlementops.RouteCandidate, error)
	SaveRoute(ctx context.Context, merchantID, actorID string, r settlementops.RouteCandidate) error
	RoutesFor(ctx context.Context, merchantID, currency string, amount int64) ([]settlementops.RouteCandidate, error)
	Policy(ctx context.Context, merchantID, currency string) (settlementops.PayoutPolicy, error)
	SetPolicy(ctx context.Context, merchantID, actorID string, p settlementops.PayoutPolicy) error
	ReservePayout(ctx context.Context, merchantID, reference, currency string, amount int64, p settlementops.PayoutPolicy) error
	ReleasePayout(ctx context.Context, merchantID, reference string) error
	SaveBeneficiary(ctx context.Context, b *settlementops.Beneficiary) error
	Beneficiaries(ctx context.Context, merchantID string) ([]settlementops.Beneficiary, error)
	Beneficiary(ctx context.Context, merchantID, id string) (*settlementops.Beneficiary, error)
	DeleteBeneficiary(ctx context.Context, merchantID, id string) error
	Audit(ctx context.Context, merchantID, settlementID string, limit int) ([]settlementops.AuditEvent, error)
	Report(ctx context.Context, merchantID string) ([]settlementops.SettlementReport, error)
	Deliveries(ctx context.Context, merchantID string, limit, offset int) ([]settlementops.RelayJob, error)
	ReplayDelivery(ctx context.Context, merchantID, deliveryID string) (*settlementops.RelayJob, error)
}

type Dependencies struct {
	Repo      settlementops.Repository
	Merchants merchant.Repository
	Notifier  ports.JobNotifier
}

type settlementOpsService struct {
	repo      settlementops.Repository
	merchants merchant.Repository
	notifier  ports.JobNotifier
}

func NewSettlementOpsService(deps Dependencies) SettlementOpsService {
	return &settlementOpsService{repo: deps.Repo, merchants: deps.Merchants, notifier: deps.Notifier}
}

func (s *settlementOpsService) Health(ctx context.Context, merchantID string) ([]settlementops.ProviderHealth, error) {
	return s.repo.Health(ctx, merchantID)
}

func (s *settlementOpsService) Reconcile(ctx context.Context, merchantID, actorID, provider string, rows []settlementops.ReconciliationRow) (settlementops.ReconciliationResult, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" || len(rows) == 0 {
		return settlementops.ReconciliationResult{}, fmt.Errorf("provider and reconciliation rows are required")
	}
	result, err := s.repo.Reconcile(ctx, merchantID, provider, rows)
	if err != nil {
		return result, err
	}
	event := "reconciliation.completed"
	if result.Mismatched > 0 {
		event = "reconciliation.mismatch"
	}
	if err := s.repo.AddAuditEvent(ctx, merchantID, "", actorID, event, map[string]any{"provider": provider, "run_id": result.RunID, "total": result.Total, "matched": result.Matched, "mismatched": result.Mismatched}); err != nil {
		return result, fmt.Errorf("record reconciliation audit event: %w", err)
	}
	if result.Mismatched > 0 {
		if s.notifier != nil && s.merchants != nil {
			if m, e := s.merchants.GetByID(ctx, merchantID); e == nil && m.Email != "" {
				_ = s.notifier.Publish(ctx, ports.OutboxJob{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: fmt.Sprintf("Reconciliation found %d mismatch(es) for %s. Run %s", result.Mismatched, provider, result.RunID)})
			}
		}
	}
	return result, nil
}

func (s *settlementOpsService) Routes(ctx context.Context, merchantID, currency string, amount int64) ([]settlementops.RouteCandidate, error) {
	return s.repo.RouteProviders(ctx, merchantID, currency, amount)
}

func (s *settlementOpsService) SaveRoute(ctx context.Context, merchantID, actorID string, r settlementops.RouteCandidate) error {
	r.Provider = strings.ToLower(strings.TrimSpace(r.Provider))
	r.Currency = strings.ToUpper(strings.TrimSpace(r.Currency))
	if r.Provider == "" || r.Currency == "" || r.MinAmountMinor < 0 || r.MaxAmountMinor < 0 || (r.MaxAmountMinor > 0 && r.MinAmountMinor > r.MaxAmountMinor) || r.FeeBPS < 0 || r.FeeBPS > 10000 || r.FixedFeeMinor < 0 {
		return fmt.Errorf("invalid provider route")
	}
	if err := s.repo.SaveRoute(ctx, merchantID, r); err != nil {
		return err
	}
	return s.repo.AddAuditEvent(ctx, merchantID, "", actorID, "provider_route.updated", map[string]any{"provider": r.Provider, "currency": r.Currency, "enabled": r.Enabled, "priority": r.Priority, "min_amount_minor": r.MinAmountMinor, "max_amount_minor": r.MaxAmountMinor, "fee_bps": r.FeeBPS, "fixed_fee_minor": r.FixedFeeMinor})
}

func (s *settlementOpsService) RoutesFor(ctx context.Context, merchantID, currency string, amount int64) ([]settlementops.RouteCandidate, error) {
	return s.repo.RouteProviders(ctx, merchantID, currency, amount)
}

func (s *settlementOpsService) Policy(ctx context.Context, merchantID, currency string) (settlementops.PayoutPolicy, error) {
	return s.repo.GetPayoutPolicy(ctx, merchantID, currency)
}

func (s *settlementOpsService) SetPolicy(ctx context.Context, merchantID, actorID string, p settlementops.PayoutPolicy) error {
	p.Currency = strings.ToUpper(strings.TrimSpace(p.Currency))
	if p.Currency == "" {
		return fmt.Errorf("payout policy currency is required")
	}
	if p.DailyLimitMinor < 0 || p.HourlyCountLimit < 0 || p.ApprovalThresholdMinor < 0 {
		return fmt.Errorf("payout limits cannot be negative")
	}
	if err := s.repo.SetPayoutPolicy(ctx, merchantID, p); err != nil {
		return err
	}
	return s.repo.AddAuditEvent(ctx, merchantID, "", actorID, "payout_policy.updated", map[string]any{"currency": p.Currency, "daily_limit_minor": p.DailyLimitMinor, "hourly_count_limit": p.HourlyCountLimit, "require_approval": p.RequireApproval, "approval_threshold_minor": p.ApprovalThresholdMinor})
}

func (s *settlementOpsService) ReservePayout(ctx context.Context, merchantID, reference, currency string, amount int64, p settlementops.PayoutPolicy) error {
	return s.repo.ReservePayout(ctx, merchantID, reference, currency, amount, p)
}

func (s *settlementOpsService) ReleasePayout(ctx context.Context, merchantID, reference string) error {
	return s.repo.ReleasePayoutReservation(ctx, merchantID, reference)
}

func (s *settlementOpsService) SaveBeneficiary(ctx context.Context, b *settlementops.Beneficiary) error {
	return s.repo.SaveBeneficiary(ctx, b)
}

func (s *settlementOpsService) Beneficiaries(ctx context.Context, merchantID string) ([]settlementops.Beneficiary, error) {
	return s.repo.ListBeneficiaries(ctx, merchantID)
}

func (s *settlementOpsService) Beneficiary(ctx context.Context, merchantID, id string) (*settlementops.Beneficiary, error) {
	return s.repo.GetBeneficiary(ctx, merchantID, id)
}

func (s *settlementOpsService) DeleteBeneficiary(ctx context.Context, merchantID, id string) error {
	return s.repo.DeleteBeneficiary(ctx, merchantID, id)
}

func (s *settlementOpsService) Audit(ctx context.Context, merchantID, settlementID string, limit int) ([]settlementops.AuditEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.repo.ListAuditEvents(ctx, merchantID, settlementID, limit)
}

func (s *settlementOpsService) Report(ctx context.Context, merchantID string) ([]settlementops.SettlementReport, error) {
	return s.repo.SettlementReport(ctx, merchantID)
}

func (s *settlementOpsService) Deliveries(ctx context.Context, merchantID string, limit, offset int) ([]settlementops.RelayJob, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListRelayJobs(ctx, merchantID, limit, offset)
}

func (s *settlementOpsService) ReplayDelivery(ctx context.Context, merchantID, deliveryID string) (*settlementops.RelayJob, error) {
	if s.merchants == nil {
		return nil, fmt.Errorf("merchant gateway service is unavailable")
	}
	provider, err := s.repo.RelayProvider(ctx, merchantID, deliveryID)
	if err != nil {
		return nil, err
	}
	deliveryGateway, err := s.merchants.GetGateway(ctx, merchantID, provider)
	if err != nil {
		return nil, err
	}
	if deliveryGateway.DownstreamWebhookURL == "" {
		return nil, fmt.Errorf("configure a company webhook URL before replaying this delivery")
	}
	job, err := s.repo.ReplayFailedRelay(ctx, merchantID, deliveryID, deliveryGateway.DownstreamWebhookURL)
	if err != nil {
		return nil, err
	}
	if err := s.repo.AddAuditEvent(ctx, merchantID, "", merchantID, "webhook_relay.replayed", map[string]any{"delivery_id": deliveryID, "replay_delivery_id": job.ID, "provider": job.Provider, "event_id": job.EventID}); err != nil {
		log.Printf("audit write failed: merchant_id=%s event=webhook_relay.replayed error=%v", merchantID, err)
	}
	return job, nil
}
