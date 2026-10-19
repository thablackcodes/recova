package safehaven

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"recova/internal/application/ports"
	"recova/internal/infra/circuitbreaker"
	"recova/internal/infra/retry"
	"recova/pkg/httpx"
	"strings"
	"time"
)

var safehavenClient *httpx.Client
var safehavenBaseURL string
var safehavenHTTPClient *http.Client
var safehavenCB = circuitbreaker.New(circuitbreaker.WithMaxFailures(5), circuitbreaker.WithTimeout(60*time.Second), circuitbreaker.WithHalfOpenMaxSuccess(3))

func NewClient(baseURL string, httpClient *http.Client) Gateway {
	safehavenBaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	safehavenHTTPClient, safehavenClient = httpClient, nil
	return Gateway(true)
}
func InitSafeHavenClient() *httpx.Client {
	if safehavenClient == nil {
		safehavenClient = httpx.New(safehavenBaseURL, httpx.WithHTTPClient(safehavenHTTPClient), httpx.WithHeader("Content-Type", "application/json"))
	}
	return safehavenClient
}

type Gateway bool

func (c Gateway) Name() string                   { return "safehaven" }
func (c Gateway) WebhookSignatureRequired() bool { return false }

func credentialsFor(key string) (credentials, error) {
	var c credentials
	if strings.HasPrefix(strings.TrimSpace(key), "{") {
		if err := json.Unmarshal([]byte(key), &c); err != nil {
			return c, fmt.Errorf("safehaven: invalid credentials: %w", err)
		}
		return c, nil
	}
	c.AccessToken = key
	return c, nil
}
func (c Gateway) headers(key string) (map[string]string, error) {
	v, e := credentialsFor(key)
	if e != nil {
		return nil, e
	}
	if v.AccessToken == "" {
		return nil, fmt.Errorf("safehaven: access_token is required")
	}
	h := map[string]string{"Authorization": "Bearer " + v.AccessToken}
	if v.ClientID != "" {
		h["ClientID"] = v.ClientID
	}
	return h, nil
}
func (c Gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	h, e := c.headers(req.SecretKey)
	if e != nil {
		return nil, e
	}
	var env *response
	e = safehavenCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[response](InitSafeHavenClient(), httpx.Request{Context: ctx, Method: http.MethodPost, Path: "/transfers/status", Headers: h, Body: map[string]string{"paymentReference": req.Reference}})
			return err
		})
	})
	if e != nil {
		return nil, fmt.Errorf("safehaven: verify: %w", e)
	}
	return &ports.VerificationResult{Reference: firstNonEmpty(env.Data.PaymentReference, req.Reference), ProviderTransactionID: env.Data.ID, Status: normalizeStatus(env.Data.Status), AmountMinor: int64(env.Data.Amount * 100), Currency: env.Data.Currency, FailureMessage: env.Data.ResponseMessage}, nil
}
func (c Gateway) VerifyPayout(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	return c.VerifyTransaction(ctx, req)
}
func (c Gateway) VerifyWebhookSignature(payload []byte, sig, secret string) bool {
	return ValidSignature(payload, sig, secret)
}
func (c Gateway) ParseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	var p webhookPayload
	if e := json.Unmarshal(payload, &p); e != nil {
		return nil, e
	}
	ref := firstNonEmpty(p.Data.PaymentReference, p.Data.Reference, p.Data.SessionID)
	direction := "unknown"
	lowerType := strings.ToLower(p.Data.Type)
	switch {
	case strings.HasSuffix(strings.ToLower(p.EventType), ".credit") || lowerType == "inwards":
		direction = "credit"
	case strings.HasSuffix(strings.ToLower(p.EventType), ".debit") || lowerType == "outwards" || lowerType == "debit":
		direction = "debit"
	}
	status := normalizeStatus(p.Data.Status)
	if p.Data.IsReversed {
		status = ports.GwStatusReversed
	} else if status == ports.GwStatusPending && strings.TrimSpace(p.Data.ResponseCode) == "00" {
		status = ports.GwStatusSuccess
	}
	currency := strings.TrimSpace(p.Data.Currency)
	if currency == "" {
		currency = "NGN"
	}
	eventID := p.EventType + ":" + ref + ":" + status
	if u := strings.TrimSpace(p.Data.UpdatedAt); u != "" {
		eventID += ":" + u
	}
	return &ports.WebhookEnvelope{
		EventID:               eventID,
		EventType:             p.EventType,
		Reference:             ref,
		ProviderTransactionID: p.Data.ID,
		Status:                status,
		Direction:             direction,
		AmountMinor:           int64(math.Round(p.Data.Amount * 100)),
		FeeMinor:              int64(math.Round(p.Data.Fees * 100)),
		Currency:              currency,
		FailureMessage:        strings.TrimSpace(p.Data.ResponseMessage),
		Raw:                   payload,
		ProviderData: map[string]any{
			"type":                         p.Data.Type,
			"narration":                    p.Data.Narration,
			"rail":                         p.Data.Provider,
			"channel":                      p.Data.ProviderChannel,
			"session_id":                   p.Data.SessionID,
			"fees_minor":                   int64(math.Round(p.Data.Fees * 100)),
			"vat_minor":                    int64(math.Round(p.Data.VAT * 100)),
			"stamp_duty_minor":             int64(math.Round(p.Data.StampDuty * 100)),
			"is_reversed":                  p.Data.IsReversed,
			"limit_exceeded":               p.Data.LimitExceeded,
			"response_code":                p.Data.ResponseCode,
			"response_message":             p.Data.ResponseMessage,
			"debit_account_name":           p.Data.DebitAccountName,
			"debit_account_number":         p.Data.DebitAccountNumber,
			"debit_kyc_level":              p.Data.DebitKYCLevel,
			"credit_account_name":          p.Data.CreditAccountName,
			"credit_account_number":        p.Data.CreditAccountNumber,
			"credit_kyc_level":             p.Data.CreditKYCLevel,
			"destination_institution_code": p.Data.DestinationInstitutionCode,
			"name_enquiry_reference":       p.Data.NameEnquiryReference,
			"provider_created_at":          p.Data.CreatedAt,
			"provider_updated_at":          p.Data.UpdatedAt,
		},
	}, nil
}
func (c Gateway) ParsePayoutWebhook(payload []byte) (*ports.PayoutWebhookEnvelope, error) {
	v, e := c.ParseWebhook(payload)
	if e != nil {
		return nil, e
	}
	return &ports.PayoutWebhookEnvelope{EventID: v.EventID, EventType: v.EventType, Reference: v.Reference, ProviderTransactionID: v.ProviderTransactionID, Status: v.Status, AmountMinor: v.AmountMinor, FeeMinor: v.FeeMinor, Currency: v.Currency, Raw: payload}, nil
}
func normalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "completed", "success", "successful":
		return ports.GwStatusSuccess
	case "reversed":
		return ports.GwStatusReversed
	case "failed", "canceled", "cancelled":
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
