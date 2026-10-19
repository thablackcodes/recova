package disputes

import (
	"context"
	"fmt"
	"log"
	"time"

	"recova/internal/application/disputes/dtos"
	"recova/internal/application/ports"
	"recova/internal/domain/dispute"
	"recova/internal/domain/merchant"
)

type DisputeService interface {
	Register(ctx context.Context, merchantID string, req dtos.RegisterRequest) (*dtos.DisputeResponse, error)
	List(ctx context.Context, merchantID string, limit, offset int) ([]dtos.DisputeResponse, error)
	Get(ctx context.Context, merchantID, id string) (*dtos.DisputeResponse, error)
	Summary(ctx context.Context, merchantID string) (dtos.SummaryResponse, error)
	SetStatus(ctx context.Context, merchantID, id string, req dtos.SetStatusRequest) (*dtos.DisputeResponse, error)
	Resolve(ctx context.Context, merchantID, id string, req dtos.ResolveRequest) (*dtos.DisputeResponse, error)
	AddEvidence(ctx context.Context, merchantID, id string, req dtos.AddEvidenceRequest) (*dtos.EvidenceResponse, error)
	DueBefore(ctx context.Context, t time.Time, limit int) ([]*dispute.Dispute, error)
	Evidence(ctx context.Context, merchantID, id string) ([]dtos.EvidenceResponse, error)
}

type Dependencies struct {
	Repo      dispute.Repository
	Merchants merchant.Repository
	Notifier  ports.JobNotifier
}

type disputeService struct {
	repo      dispute.Repository
	merchants merchant.Repository
	notifier  ports.JobNotifier
}

func NewDisputeService(deps Dependencies) DisputeService {
	return &disputeService{repo: deps.Repo, merchants: deps.Merchants, notifier: deps.Notifier}
}

func (s *disputeService) Register(ctx context.Context, merchantID string, req dtos.RegisterRequest) (*dtos.DisputeResponse, error) {
	currency := req.Currency
	if currency == "" {
		currency = "NGN"
	}
	d, err := dispute.New(merchantID, req.TransactionID, req.Provider, req.ProviderDisputeID, req.ProviderReference, req.AmountMinor, currency)
	if err != nil {
		return nil, err
	}
	d.ReasonCode = req.ReasonCode
	d.Reason = req.Reason
	d.RespondBy = req.RespondBy
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	s.notifyLogged(ctx, d)
	resp := dtos.FromDispute(d)
	return &resp, nil
}

func (s *disputeService) notifyLogged(ctx context.Context, d *dispute.Dispute) {
	if s.notifier == nil || s.merchants == nil {
		return
	}
	m, err := s.merchants.GetByID(ctx, d.MerchantID)
	if err != nil || m.Email == "" {
		return
	}
	disputeType := d.ReasonCode
	if disputeType == "" {
		disputeType = "payment"
	}
	description := d.Reason
	if description == "" {
		description = d.ReasonCode
	}
	if err := s.notifier.Publish(ctx, ports.OutboxJob{Type: "DISPUTE_LOGGED", Email: m.Email, FullName: m.Name, TicketID: d.ID, DisputeType: disputeType, Text: description}); err != nil {
		log.Printf("failed to queue dispute email: dispute_id=%s error=%v", d.ID, err)
	}
}

func (s *disputeService) List(ctx context.Context, merchantID string, limit, offset int) ([]dtos.DisputeResponse, error) {
	if limit <= 0 {
		limit = 50
	}
	items, err := s.repo.ListByMerchant(ctx, merchantID, limit, offset)
	if err != nil {
		return nil, err
	}
	return dtos.FromDisputes(items), nil
}

func (s *disputeService) Get(ctx context.Context, merchantID, id string) (*dtos.DisputeResponse, error) {
	d, err := s.get(ctx, merchantID, id)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromDispute(d)
	return &resp, nil
}

func (s *disputeService) Summary(ctx context.Context, merchantID string) (dtos.SummaryResponse, error) {
	summary, err := s.repo.Summary(ctx, merchantID)
	if err != nil {
		return dtos.SummaryResponse{}, err
	}
	return dtos.FromSummary(summary), nil
}

func (s *disputeService) SetStatus(ctx context.Context, merchantID, id string, req dtos.SetStatusRequest) (*dtos.DisputeResponse, error) {
	d, err := s.get(ctx, merchantID, id)
	if err != nil {
		return nil, err
	}
	if d.IsTerminal() {
		return nil, fmt.Errorf("%w: dispute already resolved", dispute.ErrAlreadyResolved)
	}
	from := d.Status
	next := dispute.Status(req.Status)
	if err := d.TransitionTo(next); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateStatus(ctx, id, from, next); err != nil {
		return nil, err
	}
	updated, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromDispute(updated)
	return &resp, nil
}

func (s *disputeService) Resolve(ctx context.Context, merchantID, id string, req dtos.ResolveRequest) (*dtos.DisputeResponse, error) {
	d, err := s.get(ctx, merchantID, id)
	if err != nil {
		return nil, err
	}
	if err := d.MarkResolved(req.Outcome, req.RecoveredMinor, time.Now()); err != nil {
		return nil, err
	}
	if err := s.repo.Resolve(ctx, id, d.Status, req.Outcome, req.RecoveredMinor, time.Now()); err != nil {
		return nil, err
	}
	updated, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromDispute(updated)
	return &resp, nil
}

func (s *disputeService) AddEvidence(ctx context.Context, merchantID, id string, req dtos.AddEvidenceRequest) (*dtos.EvidenceResponse, error) {
	if _, err := s.get(ctx, merchantID, id); err != nil {
		return nil, err
	}
	e := &dispute.Evidence{
		DisputeID: id, Kind: dispute.EvidenceKind(req.Kind), Label: req.Label,
		ContentType: req.ContentType, Content: req.Content, URL: req.URL, Source: "merchant",
	}
	if !dispute.ValidEvidenceKind(e.Kind) {
		return nil, dispute.ErrInvalidEvidence
	}
	if err := s.repo.AddEvidence(ctx, e); err != nil {
		return nil, err
	}
	resp := dtos.FromEvidence(e)
	return &resp, nil
}

func (s *disputeService) DueBefore(ctx context.Context, t time.Time, limit int) ([]*dispute.Dispute, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.ListOpenDueBefore(ctx, t, limit)
}

func (s *disputeService) Evidence(ctx context.Context, merchantID, id string) ([]dtos.EvidenceResponse, error) {
	if _, err := s.get(ctx, merchantID, id); err != nil {
		return nil, err
	}
	items, err := s.repo.ListEvidence(ctx, id)
	if err != nil {
		return nil, err
	}
	return dtos.FromEvidenceList(items), nil
}

func (s *disputeService) get(ctx context.Context, merchantID, id string) (*dispute.Dispute, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.MerchantID != merchantID {
		return nil, dispute.ErrDisputeNotFound
	}
	return d, nil
}
