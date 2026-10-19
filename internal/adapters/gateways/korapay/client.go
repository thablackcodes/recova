package korapay

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"recova/internal/application/ports"
	"recova/internal/infra/circuitbreaker"
	"recova/internal/infra/retry"
	"recova/pkg/httpx"
)

var korapayClient *httpx.Client
var korapayBaseURL string
var korapayHTTPClient *http.Client
var korapayCB = circuitbreaker.New(circuitbreaker.WithMaxFailures(5), circuitbreaker.WithTimeout(60*time.Second), circuitbreaker.WithHalfOpenMaxSuccess(3))

func NewClient(baseURL string, httpClient *http.Client) Gateway {
	korapayBaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	korapayHTTPClient, korapayClient = httpClient, nil
	return Gateway(true)
}

func InitKorapayClient() *httpx.Client {
	if korapayClient == nil {
		korapayClient = httpx.New(korapayBaseURL, httpx.WithHTTPClient(korapayHTTPClient), httpx.WithHeader("Content-Type", "application/json"))
	}
	return korapayClient
}

type Gateway bool

func (c Gateway) Name() string                   { return "korapay" }
func (c Gateway) WebhookSignatureRequired() bool { return true }

func (c Gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	log.Println("INFO: Verifying Korapay transaction...")
	var env *response
	err := korapayCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[response](InitKorapayClient(), httpx.Request{Context: ctx, Method: http.MethodGet, Path: "/merchant/api/v1/charges/" + url.PathEscape(req.Reference), Headers: map[string]string{"Authorization": "Bearer " + req.SecretKey}})
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("korapay: verify: %w", err)
	}
	return &ports.VerificationResult{Reference: firstNonEmpty(env.Data.Reference, req.Reference), ProviderTransactionID: env.Data.ID, Status: normalizeStatus(env.Data.Status), AmountMinor: int64(env.Data.Amount * 100), FeeMinor: int64(env.Data.Fee * 100), Currency: env.Data.Currency, FailureMessage: env.Message}, nil
}

func (c Gateway) VerifyPayout(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	return c.VerifyTransaction(ctx, req)
}
func (c Gateway) VerifyWebhookSignature(payload []byte, signature, secret string) bool {
	return ValidSignature(payload, signature, secret)
}
func (c Gateway) ParseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	var p webhookPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("korapay: parse webhook: %w", err)
	}
	return &ports.WebhookEnvelope{EventID: p.Event + ":" + p.Data.Reference + ":" + normalizeStatus(p.Data.Status), EventType: p.Event, Reference: p.Data.Reference, ProviderTransactionID: p.Data.ID, Status: normalizeStatus(p.Data.Status), AmountMinor: int64(p.Data.Amount * 100), FeeMinor: int64(p.Data.Fee * 100), Currency: p.Data.Currency, Raw: payload}, nil
}
func (c Gateway) ParsePayoutWebhook(payload []byte) (*ports.PayoutWebhookEnvelope, error) {
	v, err := c.ParseWebhook(payload)
	if err != nil {
		return nil, err
	}
	return &ports.PayoutWebhookEnvelope{EventID: v.EventID, EventType: v.EventType, Reference: v.Reference, ProviderTransactionID: v.ProviderTransactionID, Status: v.Status, AmountMinor: v.AmountMinor, FeeMinor: v.FeeMinor, Currency: v.Currency, Raw: payload}, nil
}
func normalizeStatus(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "success", "successful", "completed":
		return ports.GwStatusSuccess
	case "reversed":
		return ports.GwStatusReversed
	case "failed":
		return ports.GwStatusFailed
	default:
		return ports.GwStatusPending
	}
}
func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}
