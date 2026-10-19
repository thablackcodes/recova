package flutterwave

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"recova/internal/application/ports"
	"recova/internal/config"
	"recova/internal/infra/circuitbreaker"
	"recova/internal/infra/retry"
	"recova/pkg/httpx"
)

var flutterwaveClient *httpx.Client
var flutterwaveHTTPClient *http.Client
var flutterwaveCB = circuitbreaker.New(
	circuitbreaker.WithMaxFailures(3),
	circuitbreaker.WithTimeout(30*time.Second),
	circuitbreaker.WithHalfOpenMaxSuccess(2),
)

func NewClient(baseURL string, httpClient *http.Client) gateway {
	config.AppConfig.Flutterwave.BaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	flutterwaveHTTPClient = httpClient
	flutterwaveClient = nil
	return gateway(true)
}

func InitFlutterwaveClient() *httpx.Client {
	if flutterwaveClient == nil {
		flutterwaveClient = httpx.New(
			strings.TrimRight(config.AppConfig.Flutterwave.BaseURL, "/"),
			httpx.WithHTTPClient(flutterwaveHTTPClient),
			httpx.WithHeader("Content-Type", "application/json"),
		)
	}
	return flutterwaveClient
}

type gateway bool

func (c gateway) Name() string                   { return "flutterwave" }
func (c gateway) WebhookSignatureRequired() bool { return true }

func (c gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	log.Println("INFO: Verifying Flutterwave transaction...")

	var env *envelope
	err := flutterwaveCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[envelope](InitFlutterwaveClient(), httpx.Request{
				Context: ctx,
				Method:  http.MethodGet,
				Path:    "/transactions/verify_by_reference?tx_ref=" + url.QueryEscape(req.Reference),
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
		return nil, fmt.Errorf("flutterwave: verify: %w", err)
	}
	result := &ports.VerificationResult{
		Reference:             firstNonEmpty(env.Data.TxRef, req.Reference),
		ProviderTransactionID: firstNonEmpty(env.Data.FlwRef, env.Data.ID.String()),
		Status:                normalizeStatus(env.Data.Status),
		AmountMinor:           toMinor(env.Data.Amount),
		FeeMinor:              toMinor(env.Data.Fee),
		Currency:              env.Data.Currency,
		CustomerEmail:         env.Data.Customer.Email,
		CustomerPhone:         env.Data.Customer.PhoneNumber,
		FailureMessage:        env.Data.ProcessorResponse,
	}
	if result.Status == ports.GwStatusFailed {
		result.FailureCode = env.Data.ProcessorResponse
	}
	log.Println("INFO: Flutterwave transaction verified successfully.")
	return result, nil
}

func (c gateway) VerifyPayout(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	var env *transferEnvelope
	err := flutterwaveCB.Execute(func() error {
		return retry.Do(func() error {
			var err error
			env, err = httpx.Do[transferEnvelope](InitFlutterwaveClient(), httpx.Request{Context: ctx, Method: http.MethodGet, Path: "/transfers/" + url.PathEscape(req.Reference), Headers: map[string]string{"Authorization": "Bearer " + req.SecretKey}})
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("flutterwave: verify payout: %w", err)
	}
	return &ports.VerificationResult{Reference: firstNonEmpty(env.Data.Reference, req.Reference), ProviderTransactionID: env.Data.ID.String(), Status: normalizeTransferStatus(env.Data.Status), AmountMinor: toMinor(env.Data.Amount), Currency: env.Data.Currency, FailureMessage: env.Data.CompleteMessage}, nil
}

func (c gateway) ParsePayoutWebhook(payload []byte) (*ports.PayoutWebhookEnvelope, error) {
	var p struct {
		Event string `json:"event"`
		Data  struct {
			ID              json.Number `json:"id"`
			Reference       string      `json:"reference"`
			Status          string      `json:"status"`
			CompleteMessage string      `json:"complete_message"`
			Amount          float64     `json:"amount"`
			Currency        string      `json:"currency"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("flutterwave: parse payout webhook: %w", err)
	}
	return &ports.PayoutWebhookEnvelope{EventID: p.Event + ":" + p.Data.ID.String(), EventType: p.Event, Reference: p.Data.Reference, ProviderTransactionID: p.Data.ID.String(), Status: normalizeTransferStatus(p.Data.Status), FailureMessage: p.Data.CompleteMessage, AmountMinor: toMinor(p.Data.Amount), Currency: p.Data.Currency, Raw: payload}, nil
}

func normalizeTransferStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "successful", "success", "completed":
		return ports.GwStatusSuccess
	case "reversed":
		return ports.GwStatusReversed
	case "failed", "cancelled":
		return ports.GwStatusFailed
	default:
		return ports.GwStatusPending
	}
}

func (c gateway) VerifyWebhookSignature(payload []byte, signature, secret string) bool {
	return ValidSignature(signature, secret)
}

func (c gateway) ParseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	var p webhookPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return nil, fmt.Errorf("flutterwave: parse webhook: %w", err)
	}
	eventType := firstNonEmpty(p.Event, p.EventType)
	id := firstNonEmpty(p.Data.ID.String(), p.Data.TxRef, p.ID.String(), p.TxRef, p.FlwRef)
	reference := firstNonEmpty(p.Data.TxRef, p.TxRef)
	providerReference := firstNonEmpty(p.Data.FlwRef, p.FlwRef, p.Data.ID.String(), p.ID.String())
	status := firstNonEmpty(p.Data.Status, p.Status)
	currency := firstNonEmpty(p.Data.Currency, p.Currency)
	customerEmail := firstNonEmpty(p.Data.Customer.Email, p.Customer.Email)
	customerPhone := firstNonEmpty(p.Data.Customer.PhoneNumber, p.Customer.PhoneNumber)
	processorResponse := firstNonEmpty(p.Data.ProcessorResponse, p.ProcessorResponse)
	amount := p.Data.Amount
	if amount == 0 {
		amount = p.Amount
	}
	eventID := strings.TrimSpace(eventType + ":" + id)
	eventID += ":" + normalizeStatus(status)
	env := &ports.WebhookEnvelope{
		EventID:               eventID,
		EventType:             eventType,
		Reference:             reference,
		ProviderTransactionID: providerReference,
		Status:                normalizeStatus(status),
		AmountMinor:           toMinor(amount),
		FeeMinor:              toMinor(firstNonZero(p.Data.Fee, p.Fee)),
		Currency:              currency,
		CustomerEmail:         customerEmail,
		CustomerPhone:         customerPhone,
		Raw:                   payload,
	}
	if env.Status == ports.GwStatusFailed {
		env.FailureCode = processorResponse
		env.FailureMessage = processorResponse
	}
	return env, nil
}

func isServerError(err error) bool {
	return strings.Contains(err.Error(), "returned status 5") ||
		strings.Contains(err.Error(), "send request") ||
		strings.Contains(err.Error(), "i/o timeout")
}

func normalizeStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "successful", "success", "completed":
		return ports.GwStatusSuccess
	case "failed", "cancelled":
		return ports.GwStatusFailed
	default:
		return ports.GwStatusPending
	}
}

func toMinor(major float64) int64 { return int64(math.Round(major * 100)) }
func firstNonZero(values ...float64) float64 {
	for _, value := range values {
		if value != 0 {
			return value
		}
	}
	return 0
}

func fromMinor(minor int64) string {
	neg := minor < 0
	if neg {
		minor = -minor
	}
	s := fmt.Sprintf("%d.%02d", minor/100, minor%100)
	if neg {
		return "-" + s
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
