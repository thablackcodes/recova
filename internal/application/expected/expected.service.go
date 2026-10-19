package expected

import (
	"context"
	"fmt"

	"recova/internal/application/expected/dtos"
	domain "recova/internal/domain/expected"
)

type ExpectedService interface {
	Register(ctx context.Context, merchantID string, req dtos.RegisterRequest) ([]dtos.ExpectedPaymentResponse, error)
	List(ctx context.Context, merchantID, status string, limit, offset int) ([]dtos.ExpectedPaymentResponse, error)
	Match(ctx context.Context, merchantID, provider, reference, eventID string) (*domain.Payment, error)
	Due(ctx context.Context, limit int) ([]*domain.Payment, error)
	MarkMissing(ctx context.Context, id string) (*domain.Payment, error)
}

type Dependencies struct {
	Repo domain.Repository
}

type expectedService struct {
	repo domain.Repository
}

func NewExpectedService(deps Dependencies) ExpectedService {
	return &expectedService{repo: deps.Repo}
}

func (s *expectedService) Register(ctx context.Context, merchantID string, req dtos.RegisterRequest) ([]dtos.ExpectedPaymentResponse, error) {
	out := make([]*domain.Payment, 0, len(req.Payments))
	for _, item := range req.Payments {
		params := domain.UpsertParams{
			MerchantID: merchantID, Provider: item.Provider, Reference: item.Reference,
			Direction: item.Direction, AmountMinor: item.AmountMinor, Currency: item.Currency,
			ExpectedBy: item.ExpectedBy, Detail: item.Detail,
		}
		if params.Direction == "" {
			params.Direction = "debit"
		}
		if params.Currency == "" {
			params.Currency = "NGN"
		}
		if params.Reference == "" {
			return nil, fmt.Errorf("expected payment reference is required")
		}
		p, err := s.repo.Upsert(ctx, params)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return dtos.FromExpectedPayments(out), nil
}

func (s *expectedService) List(ctx context.Context, merchantID, status string, limit, offset int) ([]dtos.ExpectedPaymentResponse, error) {
	if limit <= 0 {
		limit = 51
	}
	items, err := s.repo.List(ctx, merchantID, status, limit, offset)
	if err != nil {
		return nil, err
	}
	return dtos.FromExpectedPayments(items), nil
}

func (s *expectedService) Match(ctx context.Context, merchantID, provider, reference, eventID string) (*domain.Payment, error) {
	return s.repo.Match(ctx, merchantID, provider, reference, eventID)
}

func (s *expectedService) Due(ctx context.Context, limit int) ([]*domain.Payment, error) {
	if limit <= 0 {
		limit = 100
	}
	return s.repo.Due(ctx, limit)
}

func (s *expectedService) MarkMissing(ctx context.Context, id string) (*domain.Payment, error) {
	return s.repo.MarkMissing(ctx, id)
}
