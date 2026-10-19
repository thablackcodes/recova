package settlements

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"recova/internal/application/ports"
	"recova/internal/application/settlements/dtos"
	"recova/internal/domain/ledger"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlement"
	"recova/internal/domain/settlementops"
)

type Service struct {
	settlements settlement.Repository
	merchants   merchant.Repository
	payins      *ports.Registry
	gateways    *ports.PayoutRegistry
	secrets     ports.SecretBox
	ledger      ledger.Repository
	ops         settlementops.Repository
	jobNotifier ports.JobNotifier
}

func NewService(s settlement.Repository, m merchant.Repository, payins *ports.Registry, g *ports.PayoutRegistry, secrets ports.SecretBox, l ledger.Repository, ops settlementops.Repository, notifier ports.JobNotifier) *Service {
	return &Service{settlements: s, merchants: m, payins: payins, gateways: g, secrets: secrets, ledger: l, ops: ops, jobNotifier: notifier}
}

func (s *Service) recordProviderCall(ctx context.Context, merchantID, provider string, started time.Time, callErr error) {
	if s.ops != nil {
		healthErr := callErr
		if definitiveProviderRejection(callErr) {
			healthErr = nil
		}
		_ = s.ops.RecordHealth(ctx, merchantID, provider, time.Since(started), healthErr)
		if healthErr != nil {
			if health, err := s.ops.Health(ctx, merchantID); err == nil {
				for _, h := range health {
					if h.Provider == provider && !h.Healthy && h.ConsecutiveFailures == 5 {
						s.audit(ctx, merchantID, "", merchantID, "provider.disabled", map[string]any{"provider": provider, "last_error": h.LastError})
						s.alert(ctx, merchantID, "Provider temporarily disabled", fmt.Sprintf("%s has been disabled after repeated failures. Recova will route new requests to another healthy provider.", provider))
					}
				}
			}
		}
	}
}

func definitiveProviderRejection(err error) bool {
	if err == nil {
		return false
	}
	for status := 400; status < 500; status++ {
		if strings.Contains(err.Error(), fmt.Sprintf("returned status %d:", status)) {
			return true
		}
	}
	return false
}

func (s *Service) candidates(ctx context.Context, merchantID, preferred, currency string, amount int64) ([]settlementops.RouteCandidate, error) {
	if s.ops == nil {
		if preferred == "" {
			return nil, fmt.Errorf("provider routing is unavailable")
		}
		return []settlementops.RouteCandidate{{Provider: preferred}}, nil
	}
	routes, err := s.ops.RouteProviders(ctx, merchantID, currency, amount)
	if err != nil {
		return nil, err
	}
	if preferred != "" {
		for i := range routes {
			if routes[i].Provider == preferred {
				routes[0], routes[i] = routes[i], routes[0]
				return routes, nil
			}
		}
	}
	if len(routes) == 0 {
		return nil, fmt.Errorf("no active healthy providers support %s", currency)
	}
	return routes, nil
}

func (s *Service) resolveGateway(ctx context.Context, merchantID, provider string) (string, error) {
	mg, err := s.merchants.GetGateway(ctx, merchantID, provider)
	if err != nil {
		return "", fmt.Errorf("get %s gateway: %w", provider, err)
	}
	if !mg.IsActive {
		return "", fmt.Errorf("%s gateway is inactive", provider)
	}
	secret, err := s.secrets.Decrypt(mg.SecretKey)
	if err != nil {
		return "", fmt.Errorf("decrypt %s key: %w", provider, err)
	}
	return secret, nil
}

func (s *Service) audit(ctx context.Context, merchantID, settlementID, actor, event string, details map[string]any) {
	if s.ops != nil {
		if err := s.ops.AddAuditEvent(ctx, merchantID, settlementID, actor, event, details); err != nil {
			log.Printf("audit write failed: merchant_id=%s event=%s error=%v", merchantID, event, err)
		}
	}
}
func (s *Service) alert(ctx context.Context, merchantID, title, message string) {
	if s.jobNotifier == nil {
		return
	}
	m, err := s.merchants.GetByID(ctx, merchantID)
	if err != nil || m.Email == "" {
		return
	}
	_ = s.jobNotifier.Publish(ctx, ports.OutboxJob{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: title + "\n" + message})
}

func (s *Service) postLedger(ctx context.Context, item *settlement.Settlement, entryType, direction string) {
	s.postLedgerAmount(ctx, item, entryType, direction, item.Amount.AmountMinor())
}

func (s *Service) postLedgerAmount(ctx context.Context, item *settlement.Settlement, entryType, direction string, amount int64) {
	if s.ledger == nil {
		return
	}
	if amount <= 0 {
		return
	}
	_ = s.ledger.Create(ctx, &ledger.Entry{MerchantID: item.MerchantID, SettlementID: item.ID, Provider: item.Provider, EntryType: entryType, Direction: direction, AmountMinor: amount, Currency: string(item.Amount.Currency()), Reference: item.ProviderReference})
}

func (s *Service) Get(ctx context.Context, merchantID, id string) (*dtos.SettlementResponse, error) {
	item, err := s.settlements.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item.MerchantID != merchantID {
		return nil, fmt.Errorf("settlement not found")
	}
	return toResponse(item), nil
}

func (s *Service) List(ctx context.Context, merchantID string, limit, offset int) ([]*dtos.SettlementResponse, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	items, err := s.settlements.ListByMerchant(ctx, merchantID, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]*dtos.SettlementResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toResponse(item))
	}
	return out, nil
}

func (s *Service) ListLedger(ctx context.Context, merchantID string, limit, offset int) ([]*ledger.Entry, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	if s.ledger == nil {
		return nil, fmt.Errorf("ledger is unavailable")
	}
	return s.ledger.ListByMerchant(ctx, merchantID, limit, offset)
}

func toResponse(s *settlement.Settlement) *dtos.SettlementResponse {
	return &dtos.SettlementResponse{ID: s.ID, Reference: s.ProviderReference, IdempotencyKey: s.IdempotencyKey, Direction: string(s.Direction), Provider: s.Provider, ProviderReference: s.ProviderReference, AmountMinor: s.Amount.AmountMinor(), Currency: string(s.Amount.Currency()), Status: string(s.Status), FailureCode: s.FailureCode, FailureMessage: s.FailureMessage, ProviderResponse: s.RawResponse}
}
