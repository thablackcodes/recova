package settlementops

import (
	"context"
	"recova/internal/domain/settlement"
	"time"
)

type RelayJob struct {
	ID           string    `json:"id"`
	ReplayOfID   string    `json:"replay_of_id,omitempty"`
	ReplayNumber int       `json:"replay_number"`
	MerchantID   string    `json:"merchant_id"`
	EventID      string    `json:"event_id"`
	URL          string    `json:"url"`
	Provider     string    `json:"provider"`
	Status       string    `json:"status"`
	LastError    string    `json:"last_error,omitempty"`
	ResponseBody string    `json:"response_body,omitempty"`
	HTTPStatus   int       `json:"http_status,omitempty"`
	Attempts     int       `json:"attempts"`
	CreatedAt    time.Time `json:"created_at"`
	DeliveredAt  time.Time `json:"delivered_at,omitempty"`
	Signature    string    `json:"-"`
	Payload      []byte    `json:"-"`
}
type ProviderHealth struct {
	Provider            string    `json:"provider"`
	TotalRequests       int64     `json:"total_requests"`
	FailedRequests      int64     `json:"failed_requests"`
	ConsecutiveFailures int32     `json:"consecutive_failures"`
	SuccessRequests     int64     `json:"success_requests"`
	SuccessRate         float64   `json:"success_rate"`
	FailureRate         float64   `json:"failure_rate"`
	DowntimeSeconds     int64     `json:"downtime_seconds"`
	LastLatencyMS       int64     `json:"last_latency_ms"`
	LastError           string    `json:"last_error,omitempty"`
	Healthy             bool      `json:"healthy"`
	UpdatedAt           time.Time `json:"updated_at"`
}
type ReconciliationRow struct {
	Reference   string `json:"reference" binding:"required"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	FeeMinor    int64  `json:"fee_minor"`
	Status      string `json:"status"`
	Raw         []byte `json:"raw,omitempty"`
}
type ReconciliationResult struct {
	RunID      string                `json:"run_id"`
	Total      int                   `json:"total"`
	Matched    int                   `json:"matched"`
	Mismatched int                   `json:"mismatched"`
	Issues     []ReconciliationIssue `json:"issues,omitempty"`
}
type ReconciliationIssue struct {
	Reference           string `json:"reference"`
	Result              string `json:"result"`
	Detail              string `json:"detail"`
	ExpectedAmountMinor int64  `json:"expected_amount_minor"`
	ActualAmountMinor   int64  `json:"actual_amount_minor"`
	Currency            string `json:"currency"`
	ExpectedStatus      string `json:"expected_status,omitempty"`
	ActualStatus        string `json:"actual_status,omitempty"`
}
type RouteCandidate struct {
	Provider       string  `json:"provider"`
	Currency       string  `json:"currency,omitempty"`
	MinAmountMinor int64   `json:"min_amount_minor,omitempty"`
	MaxAmountMinor int64   `json:"max_amount_minor,omitempty"`
	Priority       int     `json:"priority"`
	FeeBPS         int     `json:"fee_bps"`
	FixedFeeMinor  int64   `json:"fixed_fee_minor"`
	SuccessRate    float64 `json:"success_rate"`
	Enabled        bool    `json:"enabled"`
}
type PayoutPolicy struct {
	Currency               string `json:"currency"`
	DailyLimitMinor        int64  `json:"daily_limit_minor"`
	HourlyCountLimit       int    `json:"hourly_count_limit"`
	RequireApproval        bool   `json:"require_approval"`
	ApprovalThresholdMinor int64  `json:"approval_threshold_minor"`
}
type Beneficiary struct {
	ID            string    `json:"id"`
	MerchantID    string    `json:"merchant_id"`
	Provider      string    `json:"provider"`
	Name          string    `json:"name"`
	AccountNumber string    `json:"account_number"`
	BankCode      string    `json:"bank_code"`
	BankName      string    `json:"bank_name"`
	Currency      string    `json:"currency"`
	VerifiedName  string    `json:"verified_name"`
	CreatedAt     time.Time `json:"created_at"`
}
type SettlementReport struct {
	Currency           string     `json:"currency"`
	Direction          string     `json:"direction"`
	SettlementDate     *time.Time `json:"settlement_date,omitempty"`
	GrossMinor         int64      `json:"gross_minor"`
	ActualSettledMinor int64      `json:"actual_settled_minor"`
	VarianceMinor      int64      `json:"variance_minor"`
	FeesMinor          int64      `json:"fees_minor"`
	NetMinor           int64      `json:"net_minor"`
	UnsettledMinor     int64      `json:"unsettled_minor"`
	FailedMinor        int64      `json:"failed_minor"`
	ReversedMinor      int64      `json:"reversed_minor"`
	SettledCount       int64      `json:"settled_count"`
}
type AuditEvent struct {
	ID           string         `json:"id"`
	SettlementID string         `json:"settlement_id,omitempty"`
	ActorID      string         `json:"actor_id,omitempty"`
	EventType    string         `json:"event_type"`
	Details      map[string]any `json:"details"`
	CreatedAt    time.Time      `json:"created_at"`
}
type Repository interface {
	EnqueueRelay(context.Context, *RelayJob) error
	RelayProvider(context.Context, string, string) (string, error)
	ReplayFailedRelay(context.Context, string, string, string) (*RelayJob, error)
	DueRelayJobs(context.Context, int) ([]RelayJob, error)
	CompleteRelay(context.Context, string, int, string) error
	RetryRelay(context.Context, string, string, int, string) error
	ListRelayJobs(context.Context, string, int, int) ([]RelayJob, error)
	RecordHealth(context.Context, string, string, time.Duration, error) error
	Health(context.Context, string) ([]ProviderHealth, error)
	Reconcile(context.Context, string, string, []ReconciliationRow) (ReconciliationResult, error)
	RouteProviders(context.Context, string, string, int64) ([]RouteCandidate, error)
	SaveRoute(context.Context, string, RouteCandidate) error
	GetPayoutPolicy(context.Context, string, string) (PayoutPolicy, error)
	SetPayoutPolicy(context.Context, string, PayoutPolicy) error
	ReservePayout(context.Context, string, string, string, int64, PayoutPolicy) error
	ReleasePayoutReservation(context.Context, string, string) error
	SaveBeneficiary(context.Context, *Beneficiary) error
	GetBeneficiary(context.Context, string, string) (*Beneficiary, error)
	ListBeneficiaries(context.Context, string) ([]Beneficiary, error)
	DeleteBeneficiary(context.Context, string, string) error
	AddAuditEvent(context.Context, string, string, string, string, map[string]any) error
	ListAuditEvents(context.Context, string, string, int) ([]AuditEvent, error)
	SettlementReport(context.Context, string) ([]SettlementReport, error)
	RecordSettlementOutcome(context.Context, string, int64, int64, string) error
	ListUnresolvedSettlements(context.Context, int) ([]*settlement.Settlement, error)
	MarkSettlementWebhookReceived(context.Context, string) error
	ClaimMissingWebhookAlert(context.Context, string) (bool, error)
}
