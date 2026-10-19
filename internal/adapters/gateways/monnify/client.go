package monnify

import (
	"context"
	"encoding/base64"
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

var monnifyClient *httpx.Client
var monnifyBaseURL string
var monnifyHTTPClient *http.Client
var monnifyCB = circuitbreaker.New(
	circuitbreaker.WithMaxFailures(5),
	circuitbreaker.WithTimeout(60*time.Second),
	circuitbreaker.WithHalfOpenMaxSuccess(3),
)

func NewClient(baseURL string, httpClient *http.Client) Gateway {
	monnifyBaseURL = strings.TrimRight(baseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	monnifyHTTPClient = httpClient
	monnifyClient = nil
	return Gateway(true)
}

func InitMonnifyClient() *httpx.Client {
	if monnifyClient == nil {
		monnifyClient = httpx.New(
			monnifyBaseURL,
			httpx.WithHTTPClient(monnifyHTTPClient),
			httpx.WithHeader("Content-Type", "application/json"),
		)
	}
	return monnifyClient
}

type Gateway bool

func (Gateway) Name() string                   { return "monnify" }
func (Gateway) WebhookSignatureRequired() bool { return true }

func (Gateway) VerifyTransaction(ctx context.Context, req ports.VerifyRequest) (*ports.VerificationResult, error) {
	creds, err := parseCredentials(req.SecretKey)
	if err != nil {
		return nil, err
	}
	var token *authResponse
	err = monnifyCB.Execute(func() error {
		return retry.Do(func() error {
			var callErr error
			token, callErr = httpx.Do[authResponse](InitMonnifyClient(), httpx.Request{
				Context: ctx, Method: http.MethodPost, Path: "/api/v1/auth/login",
				Headers: map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(creds.APIKey+":"+creds.SecretKey))},
			})
			if callErr != nil {
				return callErr
			}
			if token == nil || token.ResponseBody.AccessToken == "" {
				return fmt.Errorf("monnify: authentication returned no access token")
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("monnify: authenticate: %w", err)
	}

	var response *transactionResponse
	path := "/api/v2/merchant/transactions/query?paymentReference=" + url.QueryEscape(req.Reference)
	err = monnifyCB.Execute(func() error {
		return retry.Do(func() error {
			var callErr error
			response, callErr = httpx.Do[transactionResponse](InitMonnifyClient(), httpx.Request{
				Context: ctx, Method: http.MethodGet, Path: path,
				Headers: map[string]string{"Authorization": "Bearer " + token.ResponseBody.AccessToken},
			})
			return callErr
		})
	})
	if err != nil {
		return nil, fmt.Errorf("monnify: verify: %w", err)
	}
	d := response.ResponseBody
	return &ports.VerificationResult{
		Reference:             first(d.PaymentReference, req.Reference),
		ProviderTransactionID: d.TransactionReference,
		Status:                normalizeStatus(d.PaymentStatus), AmountMinor: toMinor(d.AmountPaid),
		FeeMinor: toMinor(d.Fee), Currency: first(d.CurrencyCode, d.Currency),
		CustomerEmail: d.Customer.Email, CustomerPhone: d.Customer.MobileNumber,
	}, nil
}

func (Gateway) VerifyWebhookSignature(payload []byte, signature, secret string) bool {
	return ValidSignature(payload, signature, secret)
}

func (Gateway) ParseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	return parseWebhook(payload)
}

func parseCredentials(raw string) (credentials, error) {
	var c credentials
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		if err := json.Unmarshal([]byte(raw), &c); err != nil {
			return c, fmt.Errorf("monnify: invalid credentials: %w", err)
		}
		if c.APIKey == "" {
			c.APIKey = c.APIKeyCamel
		}
		if c.SecretKey == "" {
			c.SecretKey = c.SecretKeyCamel
		}
	} else {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) == 2 {
			c.APIKey, c.SecretKey = parts[0], parts[1]
		}
	}
	if c.APIKey == "" || c.SecretKey == "" {
		return c, fmt.Errorf("monnify: credentials must contain api_key and secret_key")
	}
	return c, nil
}
