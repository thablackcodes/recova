package gateways

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"recova/internal/application/gateways/dtos"
	"recova/internal/application/ports"
	"recova/internal/domain/merchant"
	"recova/internal/domain/webhook"
	"recova/internal/infra/safeurl"
)

type Service struct {
	merchants merchant.Repository
	secrets   ports.SecretBox
	webhooks  webhook.Repository
	audit     ports.AuditLogger
}

func NewService(merchants merchant.Repository, secrets ports.SecretBox, webhooks webhook.Repository, audit ...ports.AuditLogger) *Service {
	s := &Service{merchants: merchants, secrets: secrets, webhooks: webhooks}
	if len(audit) > 0 {
		s.audit = audit[0]
	}
	return s
}

func (s *Service) List(ctx context.Context, merchantID string) ([]dtos.GatewayResponse, error) {
	rows, err := s.merchants.ListGateways(ctx, merchantID)
	if err != nil {
		return nil, fmt.Errorf("gateways: list: %w", err)
	}
	stats := s.statsByProvider(ctx, merchantID)
	result := make([]dtos.GatewayResponse, 0, len(rows))
	for _, row := range rows {
		resp := dtos.GatewayResponse{Provider: row.Provider, Active: row.IsActive, DownstreamWebhookURL: row.DownstreamWebhookURL}
		if st, ok := stats[row.Provider]; ok {
			resp.VerifiedCount = st.Verified
			resp.UnverifiedCount = st.Unverified
			resp.LastEventAt = st.LastEventAt
			resp.LastVerifiedAt = st.LastVerifiedAt
		}
		result = append(result, resp)
	}
	return result, nil
}

func (s *Service) statsByProvider(ctx context.Context, merchantID string) map[string]webhook.ProviderStats {
	out := map[string]webhook.ProviderStats{}
	if s.webhooks == nil {
		return out
	}
	stats, err := s.webhooks.MerchantProviderStats(ctx, merchantID)
	if err != nil {
		return out
	}
	for _, st := range stats {
		out[st.Provider] = st
	}
	return out
}

func (s *Service) Connect(ctx context.Context, merchantID string, req dtos.ConnectGatewayRequest) (dtos.GatewayResponse, error) {
	req.Normalize()
	if err := validateRequest(req); err != nil {
		return dtos.GatewayResponse{}, err
	}

	reveal := ""
	encryptedSecret := ""
	if req.WebhookSecret != "" {
		reveal = req.WebhookSecret
		enc, err := s.secrets.Encrypt(req.WebhookSecret)
		if err != nil {
			return dtos.GatewayResponse{}, fmt.Errorf("gateways: encrypt webhook secret: %w", err)
		}
		encryptedSecret = enc
	} else if existing, err := s.merchants.GetGateway(ctx, merchantID, req.Provider); err == nil && existing.WebhookSecret != "" {
		encryptedSecret = existing.WebhookSecret
	} else {
		generated, err := generateWebhookSecret()
		if err != nil {
			return dtos.GatewayResponse{}, fmt.Errorf("gateways: generate webhook secret: %w", err)
		}
		reveal = generated
		enc, err := s.secrets.Encrypt(generated)
		if err != nil {
			return dtos.GatewayResponse{}, fmt.Errorf("gateways: encrypt webhook secret: %w", err)
		}
		encryptedSecret = enc
	}

	secretKey, err := s.secrets.Encrypt(req.SecretKey)
	if err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: encrypt secret key: %w", err)
	}
	if err := s.merchants.UpsertGateway(ctx, &merchant.Gateway{
		MerchantID: merchantID, Provider: req.Provider, WebhookSecret: encryptedSecret,
		SecretKey: secretKey, IsActive: true, DownstreamWebhookURL: req.DownstreamWebhookURL,
	}); err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: save: %w", err)
	}
	if s.audit != nil {
		if err := s.audit.AddAuditEvent(ctx, merchantID, "", merchantID, "gateway.connected", map[string]any{"provider": req.Provider, "active": true, "downstream_webhook_configured": req.DownstreamWebhookURL != ""}); err != nil {
			return dtos.GatewayResponse{}, fmt.Errorf("gateways: record audit event: %w", err)
		}
	}
	return dtos.GatewayResponse{Provider: req.Provider, Active: true, DownstreamWebhookURL: req.DownstreamWebhookURL, WebhookSecret: reveal}, nil
}

func (s *Service) Rotate(ctx context.Context, merchantID, provider string) (dtos.GatewayResponse, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if !supported(provider) {
		return dtos.GatewayResponse{}, fmt.Errorf("unsupported gateway provider: %s", provider)
	}
	existing, err := s.merchants.GetGateway(ctx, merchantID, provider)
	if err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: load: %w", err)
	}
	generated, err := generateWebhookSecret()
	if err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: generate webhook secret: %w", err)
	}
	enc, err := s.secrets.Encrypt(generated)
	if err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: encrypt webhook secret: %w", err)
	}
	existing.WebhookSecret = enc
	if err := s.merchants.UpsertGateway(ctx, existing); err != nil {
		return dtos.GatewayResponse{}, fmt.Errorf("gateways: save: %w", err)
	}
	if s.audit != nil {
		if err := s.audit.AddAuditEvent(ctx, merchantID, "", merchantID, "gateway.secret_rotated", map[string]any{"provider": provider}); err != nil {
			return dtos.GatewayResponse{}, fmt.Errorf("gateways: record audit event: %w", err)
		}
	}
	return dtos.GatewayResponse{Provider: provider, Active: existing.IsActive, DownstreamWebhookURL: existing.DownstreamWebhookURL, WebhookSecret: generated}, nil
}

func (s *Service) Remove(ctx context.Context, merchantID, provider string) error {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if !supported(provider) {
		return fmt.Errorf("unsupported gateway provider: %s", provider)
	}
	if err := s.merchants.SetGatewayActive(ctx, merchantID, provider, false); err != nil {
		return fmt.Errorf("gateways: disable: %w", err)
	}
	if s.audit != nil {
		if err := s.audit.AddAuditEvent(ctx, merchantID, "", merchantID, "gateway.disabled", map[string]any{"provider": provider}); err != nil {
			return fmt.Errorf("gateways: record audit event: %w", err)
		}
	}
	return nil
}

func validateRequest(req dtos.ConnectGatewayRequest) error {
	if !supported(req.Provider) {
		return fmt.Errorf("unsupported gateway provider: %s", req.Provider)
	}
	if req.SecretKey == "" && req.Provider != "safehaven" {
		return fmt.Errorf("secret_key is required")
	}
	if req.DownstreamWebhookURL != "" {
		if err := safeurl.Validate(req.DownstreamWebhookURL); err != nil {
			return err
		}
	}
	return nil
}

func generateWebhookSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func supported(provider string) bool {
	switch provider {
	case "paystack", "flutterwave", "korapay", "nomba", "safehaven", "monnify":
		return true
	default:
		return false
	}
}
