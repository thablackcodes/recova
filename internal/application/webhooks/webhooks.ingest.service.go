package webhooks

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"recova/internal/application/ports"
	"recova/internal/domain/merchant"
	"recova/internal/domain/webhook"
	"recova/pkg/utils"
)

type IngestWebhook struct {
	merchants merchant.Repository
	webhooks  webhook.Repository
	gateways  *ports.Registry
	secrets   ports.SecretBox
	clock     ports.Clock
}

func NewIngestWebhook(m merchant.Repository, w webhook.Repository, g *ports.Registry, s ports.SecretBox, c ports.Clock) *IngestWebhook {
	return &IngestWebhook{merchants: m, webhooks: w, gateways: g, secrets: s, clock: c}
}

type IngestWebhookInput struct {
	MerchantID string
	Provider   string
	RawBody    []byte
	Signature  string
}

type IngestWebhookResult struct {
	Accepted  bool
	Duplicate bool
	Reason    string
	EventID   string

	SignatureValid  bool
	EventType       string
	ProviderEventID string
}

func (uc *IngestWebhook) Execute(ctx context.Context, in IngestWebhookInput) (IngestWebhookResult, error) {
	gw, ok := uc.gateways.Get(in.Provider)
	if !ok {
		return IngestWebhookResult{Reason: "unknown provider"}, nil
	}

	m, err := uc.merchants.GetByID(ctx, in.MerchantID)
	if err != nil {
		return IngestWebhookResult{Reason: "unknown merchant"}, err
	}

	mg, err := uc.merchants.GetGateway(ctx, in.MerchantID, in.Provider)
	if err != nil {
		return IngestWebhookResult{Reason: "merchant has no connection for provider"}, err
	}
	secret, err := uc.secrets.Decrypt(mg.WebhookSecret)
	if err != nil {
		return IngestWebhookResult{}, err
	}

	valid := true
	if gw.WebhookSignatureRequired() {
		valid = gw.VerifyWebhookSignature(in.RawBody, in.Signature, secret)
	}

	eventID, eventType := "", ""
	if env, parseErr := gw.ParseWebhook(in.RawBody); parseErr == nil {
		eventID, eventType = env.EventID, env.EventType
	}
	if eventID == "" {
		sum := sha256.Sum256(in.RawBody)
		eventID = "sha256:" + hex.EncodeToString(sum[:])
	}

	ev := &webhook.Event{
		ID:              utils.NewID(),
		MerchantID:      m.ID,
		Provider:        in.Provider,
		ProviderEventID: eventID,
		EventType:       eventType,
		Payload:         in.RawBody,
		SignatureValid:  valid,
		CreatedAt:       uc.clock.Now(),
	}

	created, err := uc.webhooks.Create(ctx, ev)
	if err != nil {
		return IngestWebhookResult{}, err
	}
	if !created {
		return IngestWebhookResult{Accepted: valid, Duplicate: true, Reason: "duplicate", EventID: in.Provider + ":" + eventID, SignatureValid: valid, EventType: eventType, ProviderEventID: eventID}, nil
	}
	if !valid {
		return IngestWebhookResult{Accepted: false, Reason: "invalid signature", EventID: in.Provider + ":" + eventID, SignatureValid: valid, EventType: eventType, ProviderEventID: eventID}, nil
	}
	return IngestWebhookResult{Accepted: true, EventID: in.Provider + ":" + eventID, SignatureValid: valid, EventType: eventType, ProviderEventID: eventID}, nil
}
