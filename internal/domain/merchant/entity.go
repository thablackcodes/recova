package merchant

import "time"

type Merchant struct {
	ID               string
	Name             string
	Email            string
	PasswordHash     string
	IsVerified       bool
	IsActive         bool
	WebhookAuthToken string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Gateway struct {
	ID                   string
	MerchantID           string
	Provider             string
	WebhookSecret        string
	SecretKey            string
	IsActive             bool
	DownstreamWebhookURL string
	CreatedAt            time.Time
}
