package ports

import "context"

const (
	GwStatusSuccess  = "success"
	GwStatusFailed   = "failed"
	GwStatusPending  = "pending"
	GwStatusReversed = "reversed"
	GwStatusRefunded = "refunded"
)

type PaymentGateway interface {
	Name() string

	VerifyTransaction(ctx context.Context, req VerifyRequest) (*VerificationResult, error)

	VerifyWebhookSignature(payload []byte, signature, secret string) bool

	WebhookSignatureRequired() bool

	ParseWebhook(payload []byte) (*WebhookEnvelope, error)
}

type DisputeGateway interface {
	Name() string

	ParseDisputeWebhook(payload []byte) (*DisputeWebhookEnvelope, error)

	SubmitEvidence(ctx context.Context, req SubmitEvidenceRequest) (*SubmitEvidenceResult, error)

	AcceptDispute(ctx context.Context, req AcceptDisputeRequest) (*AcceptDisputeResult, error)
}

type VerifyRequest struct {
	Reference string
	SecretKey string
}

type VerificationResult struct {
	Reference             string
	ProviderTransactionID string
	Status                string
	AmountMinor           int64
	FeeMinor              int64
	Currency              string
	CustomerEmail         string
	CustomerPhone         string
	FailureCode           string
	FailureMessage        string
	Raw                   []byte
}

type WebhookEnvelope struct {
	EventID               string
	EventType             string
	Reference             string
	ProviderTransactionID string
	Status                string
	Direction             string
	AmountMinor           int64
	FeeMinor              int64
	Currency              string
	CustomerEmail         string
	CustomerPhone         string
	FailureCode           string
	FailureMessage        string
	Raw                   []byte
	ProviderData          map[string]any
}

type DisputeWebhookEnvelope struct {
	EventID           string
	EventType         string
	DisputeID         string
	Reference         string
	ProviderReference string
	TransactionID     string
	AmountMinor       int64
	Currency          string
	Status            string
	ReasonCode        string
	Reason            string
	RespondBy         int64
	CustomerEmail     string
	CustomerPhone     string
	Raw               []byte
}

type SubmitEvidenceRequest struct {
	SecretKey string
	DisputeID string
	Reference string
	Evidence  []DisputeEvidenceItem
	Notes     string
}

type DisputeEvidenceItem struct {
	Kind        string
	Label       string
	ContentType string
	Content     string
	URL         string
}

type SubmitEvidenceResult struct {
	Success bool
	Message string
	Raw     []byte
}

type AcceptDisputeRequest struct {
	SecretKey string
	DisputeID string
	Reference string
	Notes     string
}

type AcceptDisputeResult struct {
	Success bool
	Message string
	Raw     []byte
}

type Registry struct {
	gateways map[string]PaymentGateway
}

func NewRegistry(gateways ...PaymentGateway) *Registry {
	m := make(map[string]PaymentGateway, len(gateways))
	for _, g := range gateways {
		m[g.Name()] = g
	}
	return &Registry{gateways: m}
}

func (r *Registry) Get(provider string) (PaymentGateway, bool) {
	g, ok := r.gateways[provider]
	return g, ok
}

func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.gateways))
	for name := range r.gateways {
		names = append(names, name)
	}
	return names
}
