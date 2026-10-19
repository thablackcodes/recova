package dtos

import (
	"encoding/json"
	"strings"
	"time"
)

type ConnectGatewayRequest struct {
	Provider             string `json:"provider" binding:"required"`
	WebhookSecret        string `json:"webhook_secret"`
	SecretKey            string `json:"secret_key"`
	DownstreamWebhookURL string `json:"downstream_webhook_url"`
}

func (r *ConnectGatewayRequest) Normalize() {
	r.Provider = strings.ToLower(strings.TrimSpace(r.Provider))
	r.WebhookSecret = strings.TrimSpace(r.WebhookSecret)
	r.SecretKey = strings.TrimSpace(r.SecretKey)
	if r.Provider == "korapay" && r.WebhookSecret == "" {
		r.WebhookSecret = r.SecretKey
	}
	if r.Provider == "monnify" && r.WebhookSecret == "" {
		var credentials struct {
			SecretKey      string `json:"secret_key"`
			SecretKeyCamel string `json:"secretKey"`
		}
		if json.Unmarshal([]byte(r.SecretKey), &credentials) == nil {
			r.WebhookSecret = credentials.SecretKey
			if r.WebhookSecret == "" {
				r.WebhookSecret = credentials.SecretKeyCamel
			}
		}
		if r.WebhookSecret == "" {
			if parts := strings.SplitN(r.SecretKey, ":", 2); len(parts) == 2 {
				r.WebhookSecret = parts[1]
			}
		}
	}
}

type GatewayResponse struct {
	Provider             string     `json:"provider"`
	Active               bool       `json:"active"`
	DownstreamWebhookURL string     `json:"downstream_webhook_url,omitempty"`
	WebhookSecret        string     `json:"webhook_secret,omitempty"`
	VerifiedCount        int64      `json:"verified_count"`
	UnverifiedCount      int64      `json:"unverified_count"`
	LastEventAt          *time.Time `json:"last_event_at,omitempty"`
	LastVerifiedAt       *time.Time `json:"last_verified_at,omitempty"`
}
