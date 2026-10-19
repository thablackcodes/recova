package nomba

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"recova/internal/application/ports"
	"recova/internal/infra/circuitbreaker"
	"recova/internal/infra/retry"
	"recova/pkg/httpx"
)

var nombaClient *httpx.Client
var nombaBaseURL string
var nombaHTTPClient *http.Client
var nombaCB = circuitbreaker.New(circuitbreaker.WithMaxFailures(5), circuitbreaker.WithTimeout(60*time.Second), circuitbreaker.WithHalfOpenMaxSuccess(3))

func NewClient(baseURL string, httpClient *http.Client) Gateway {
	nombaBaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	nombaHTTPClient, nombaClient = httpClient, nil
	return Gateway(true)
}
func InitNombaClient() *httpx.Client {
	if nombaClient == nil {
		nombaClient = httpx.New(nombaBaseURL, httpx.WithHTTPClient(nombaHTTPClient), httpx.WithHeader("Content-Type", "application/json"))
	}
	return nombaClient
}

type Gateway bool

func (c Gateway) Name() string                   { return "nomba" }
func (c Gateway) WebhookSignatureRequired() bool { return true }

func parseCredentials(key string) (credentials, error) {
	var c credentials
	if strings.HasPrefix(strings.TrimSpace(key), "{") {
		if err := json.Unmarshal([]byte(key), &c); err != nil {
			return c, fmt.Errorf("nomba: invalid credentials: %w", err)
		}
		return c, nil
	}
	c.AccessToken = key
	return c, nil
}
func (c Gateway) headers(key string) (map[string]string, error) {
	v, err := parseCredentials(key)
	if err != nil {
		return nil, err
	}
	if v.AccessToken == "" {
		return nil, fmt.Errorf("nomba: access_token is required")
	}
	h := map[string]string{"Authorization": "Bearer " + v.AccessToken}
	if v.AccountID != "" {
		h["accountId"] = v.AccountID
	}
	return h, nil
}
func (c Gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	h, err := c.headers(req.SecretKey)
	if err != nil {
		return nil, err
	}
	var env *response
	err = nombaCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[response](InitNombaClient(), httpx.Request{Context: ctx, Method: http.MethodGet, Path: "/v1/transactions/" + url.PathEscape(req.Reference), Headers: h})
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("nomba: verify: %w", err)
	}
	return &ports.VerificationResult{Reference: firstNonEmpty(env.Data.TransactionRef, env.Data.OrderReference, req.Reference), Status: normalizeStatus(env.Data.Status), AmountMinor: env.Data.Amount, FeeMinor: env.Data.Fee, Currency: env.Data.Currency}, nil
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
		return nil, fmt.Errorf("nomba: parse webhook: %w", err)
	}
	return &ports.WebhookEnvelope{EventID: p.Event + ":" + firstNonEmpty(p.Data.TransactionRef, p.Data.OrderReference) + ":" + normalizeStatus(p.Data.Status), EventType: p.Event, Reference: firstNonEmpty(p.Data.TransactionRef, p.Data.OrderReference), Status: normalizeStatus(p.Data.Status), AmountMinor: p.Data.Amount, FeeMinor: p.Data.Fee, Currency: p.Data.Currency, Raw: payload}, nil
}
func (c Gateway) ParsePayoutWebhook(payload []byte) (*ports.PayoutWebhookEnvelope, error) {
	v, err := c.ParseWebhook(payload)
	if err != nil {
		return nil, err
	}
	return &ports.PayoutWebhookEnvelope{EventID: v.EventID, EventType: v.EventType, Reference: v.Reference, Status: v.Status, AmountMinor: v.AmountMinor, FeeMinor: v.FeeMinor, Currency: v.Currency, Raw: payload}, nil
}
func normalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "success", "successful", "completed", "paid":
		return ports.GwStatusSuccess
	case "reversed":
		return ports.GwStatusReversed
	case "failed", "cancelled":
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
