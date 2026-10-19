package profile

import (
	"context"
	"fmt"
	"strings"

	"recova/internal/application/ports"
	"recova/internal/application/profile/dtos"
	"recova/internal/domain/merchant"
)

type Repository interface {
	GetByID(context.Context, string) (*merchant.Merchant, error)
	UpdateProfile(context.Context, string, string, string) (*merchant.Merchant, error)
}

type Service struct {
	repo  Repository
	audit ports.AuditLogger
}

func NewService(repo Repository, audit ...ports.AuditLogger) *Service {
	s := &Service{repo: repo}
	if len(audit) > 0 {
		s.audit = audit[0]
	}
	return s
}

func (s *Service) Get(ctx context.Context, merchantID string) (*dtos.ProfileResponse, error) {
	m, err := s.repo.GetByID(ctx, merchantID)
	if err != nil {
		return nil, fmt.Errorf("profile: get merchant: %w", err)
	}
	return dtos.NewProfileResponse(m), nil
}

func (s *Service) Update(ctx context.Context, merchantID string, req dtos.UpdateProfileRequest) (*dtos.ProfileResponse, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	m, err := s.repo.UpdateProfile(ctx, merchantID, strings.TrimSpace(req.Name), strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		return nil, fmt.Errorf("profile: update merchant: %w", err)
	}
	if s.audit != nil {
		if err := s.audit.AddAuditEvent(ctx, merchantID, "", merchantID, "merchant.profile_updated", map[string]any{"name_changed": true, "email": m.Email}); err != nil {
			return nil, fmt.Errorf("profile: record audit event: %w", err)
		}
	}
	return dtos.NewProfileResponse(m), nil
}
