package ports

import "context"

type PayoutGateway interface {
	Name() string
	VerifyPayout(context.Context, VerifyRequest) (*VerificationResult, error)
	VerifyWebhookSignature([]byte, string, string) bool
	ParsePayoutWebhook([]byte) (*PayoutWebhookEnvelope, error)
}

type PayoutWebhookEnvelope struct {
	EventID               string
	EventType             string
	Reference             string
	ProviderTransactionID string
	Status                string
	FailureCode           string
	FailureMessage        string
	AmountMinor           int64
	FeeMinor              int64
	Currency              string
	Raw                   []byte
	ProviderData          map[string]any
}

type PayoutRegistry struct{ gateways map[string]PayoutGateway }

func NewPayoutRegistry(gateways ...PayoutGateway) *PayoutRegistry {
	m := make(map[string]PayoutGateway, len(gateways))
	for _, gateway := range gateways {
		m[gateway.Name()] = gateway
	}
	return &PayoutRegistry{gateways: m}
}

func (r *PayoutRegistry) Get(provider string) (PayoutGateway, bool) {
	g, ok := r.gateways[provider]
	return g, ok
}
