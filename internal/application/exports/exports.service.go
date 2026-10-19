package exports

import (
	"context"

	"recova/internal/application/exports/dtos"
	"recova/internal/application/incidents"
	incidentsdtos "recova/internal/application/incidents/dtos"
	"recova/internal/application/settlements"
	"recova/internal/domain/webhook"
)

type ExportService interface {
	Ledger(ctx context.Context, merchantID string, limit, offset int) ([]dtos.LedgerRow, error)
	Deliveries(ctx context.Context, merchantID string, limit, offset int) ([]dtos.DeliveryRow, error)
	Incidents(ctx context.Context, merchantID, status string, limit int) ([]dtos.IncidentRow, error)
}

type Dependencies struct {
	Ledger    *settlements.Service
	Incidents incidents.IncidentService
	Webhooks  webhook.Repository
}

type exportService struct {
	ledger    *settlements.Service
	incidents incidents.IncidentService
	webhooks  webhook.Repository
}

func NewExportService(deps Dependencies) ExportService {
	return &exportService{ledger: deps.Ledger, incidents: deps.Incidents, webhooks: deps.Webhooks}
}

func (s *exportService) Ledger(ctx context.Context, merchantID string, limit, offset int) ([]dtos.LedgerRow, error) {
	items, err := s.ledger.ListLedger(ctx, merchantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return dtos.FromLedgerEntries(items), nil
}

func (s *exportService) Deliveries(ctx context.Context, merchantID string, limit, offset int) ([]dtos.DeliveryRow, error) {
	items, err := s.webhooks.ListDeliveries(ctx, merchantID, "", limit, offset)
	if err != nil {
		return nil, err
	}
	return dtos.FromDeliveries(items), nil
}

func (s *exportService) Incidents(ctx context.Context, merchantID, status string, limit int) ([]dtos.IncidentRow, error) {
	items, err := s.incidents.List(ctx, merchantID, incidentsdtos.ListFilter{Limit: limit, Status: status})
	if err != nil {
		return nil, err
	}
	return dtos.FromIncidents(items), nil
}
