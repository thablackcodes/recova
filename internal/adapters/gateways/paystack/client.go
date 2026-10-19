package paystack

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

var paystackClient *httpx.Client
var paystackBaseURL string
var paystackHTTPClient *http.Client
var paystackCB = circuitbreaker.New(
	circuitbreaker.WithMaxFailures(5),
	circuitbreaker.WithTimeout(60*time.Second),
	circuitbreaker.WithHalfOpenMaxSuccess(3),
)

func NewClient(baseURL string, httpClient *http.Client) Gateway {
	paystackBaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	paystackHTTPClient = httpClient
	paystackClient = nil
	return Gateway(true)
}

func InitPaystackClient() *httpx.Client {
	if paystackClient == nil {
		paystackClient = httpx.New(
			paystackBaseURL,
			httpx.WithHTTPClient(paystackHTTPClient),
			httpx.WithHeader("Content-Type", "application/json"),
		)
	}
	return paystackClient
}

type Gateway bool

func (c Gateway) Name() string                   { return "paystack" }
func (c Gateway) WebhookSignatureRequired() bool { return true }

func (c Gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	log.Println("INFO: Verifying Paystack transaction...")

	var env *envelope
	err := paystackCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[envelope](InitPaystackClient(), httpx.Request{
				Context: ctx,
				Method:  http.MethodGet,
				Path:    "/transaction/verify/" + url.PathEscape(req.Reference),
				Headers: map[string]string{
					"Authorization": "Bearer " + req.SecretKey,
				},
			})
			return err
		})
	})
	if err != nil {
		if isServerError(err) {
			return &ports.VerificationResult{Reference: req.Reference, Status: ports.GwStatusPending}, nil
		}
		return nil, fmt.Errorf("paystack: verify: %w", err)
	}
	result := &ports.VerificationResult{
		Reference:             firstNonEmpty(env.Data.Reference, req.Reference),
		ProviderTransactionID: fmt.Sprintf("%d", env.Data.ID),
		Status:                normalizeStatus(env.Data.Status),
		AmountMinor:           env.Data.Amount,
		FeeMinor:              env.Data.Fees,
		Currency:              env.Data.Currency,
		CustomerEmail:         env.Data.Customer.Email,
		CustomerPhone:         env.Data.Customer.Phone,
		FailureMessage:        env.Data.GatewayResponse,
	}
	if result.Status == ports.GwStatusFailed {
		result.FailureCode = result.FailureMessage
	}
	log.Println("INFO: Paystack transaction verified successfully.")
	return result, nil
}

func (c Gateway) VerifyPayout(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	var result *transferResponse
	err := paystackCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			result, err = httpx.Do[transferResponse](InitPaystackClient(), httpx.Request{Context: ctx, Method: http.MethodGet, Path: "/transfer/verify/" + url.PathEscape(req.Reference), Headers: map[string]string{"Authorization": "Bearer " + req.SecretKey}})
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("paystack: verify payout: %w", err)
	}
	return &ports.VerificationResult{Reference: firstNonEmpty(result.Data.Reference, req.Reference), ProviderTransactionID: fmt.Sprintf("%d", result.Data.ID), Status: normalizeTransferStatus(result.Data.Status), FailureMessage: result.Data.Reason}, nil
}

func (c Gateway) ParsePayoutWebhook(payload []byte) (*ports.PayoutWebhookEnvelope, error) {
	var p struct {
		Event string `json:"event"`
		Data  struct {
			ID        int64  `json:"id"`
			Reference string `json:"reference"`
			Status    string `json:"status"`
			Reason    string `json:"reason"`
			Amount    int64  `json:"amount"`
			Currency  string `json:"currency"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("paystack: parse payout webhook: %w", err)
	}
	return &ports.PayoutWebhookEnvelope{EventID: p.Event + ":" + fmt.Sprintf("%d", p.Data.ID), EventType: p.Event, Reference: p.Data.Reference, ProviderTransactionID: fmt.Sprintf("%d", p.Data.ID), Status: normalizeTransferStatus(p.Data.Status), FailureMessage: p.Data.Reason, AmountMinor: p.Data.Amount, Currency: p.Data.Currency, Raw: payload}, nil
}

func normalizeTransferStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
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

func isServerError(err error) bool {
	return strings.Contains(err.Error(), "returned status 5") ||
		strings.Contains(err.Error(), "send request") ||
		strings.Contains(err.Error(), "i/o timeout")
}

func (c Gateway) VerifyWebhookSignature(payload []byte, signature, secret string) bool {
	return ValidSignature(payload, signature, secret)
}

func (c Gateway) ParseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	var p webhookPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("paystack: parse webhook: %w", err)
	}
	eventID := strings.TrimSpace(p.Event + ":" + fmt.Sprintf("%d", p.Data.ID))
	if fmt.Sprintf("%d", p.Data.ID) == "" {
		eventID = p.Event + ":" + p.Data.Reference
	}
	eventID += ":" + normalizeStatus(p.Data.Status)
	env := &ports.WebhookEnvelope{
		EventID:               eventID,
		EventType:             p.Event,
		Reference:             p.Data.Reference,
		ProviderTransactionID: fmt.Sprintf("%d", p.Data.ID),
		Status:                normalizeStatus(p.Data.Status),
		AmountMinor:           p.Data.Amount,
		FeeMinor:              p.Data.Fees,
		Currency:              p.Data.Currency,
		CustomerEmail:         p.Data.Customer.Email,
		CustomerPhone:         firstNonEmpty(p.Data.Customer.Phone, metadataString(p.Data.Metadata, "phone")),
		Raw:                   payload,
	}
	if env.Status == ports.GwStatusFailed {
		env.FailureCode = p.Data.GatewayResponse
		env.FailureMessage = p.Data.GatewayResponse
	}
	return env, nil
}

func normalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "success":
		return ports.GwStatusSuccess
	case "reversed":
		return ports.GwStatusReversed
	case "failed":
		return ports.GwStatusFailed
	default:
		return ports.GwStatusPending
	}
}

func metadataString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
