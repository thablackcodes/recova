package incident

import "time"

type Kind string

const (
	KindStuckPayment           Kind = "stuck_payment"
	KindMissingWebhook         Kind = "missing_webhook"
	KindExpectedPaymentMissing Kind = "expected_payment_missing"
	KindProviderOutage         Kind = "provider_outage"
	KindReconciliationMismatch Kind = "reconciliation_mismatch"
	KindFeeMismatch            Kind = "fee_mismatch"
	KindAnomalySuccessDrop     Kind = "anomaly_success_drop"
	KindRefundSpike            Kind = "refund_spike"
	KindDisputeDeadline        Kind = "dispute_deadline"
	KindRelayDead              Kind = "relay_dead"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type Status string

const (
	StatusOpen         Status = "open"
	StatusAcknowledged Status = "acknowledged"
	StatusResolved     Status = "resolved"
)

type Incident struct {
	ID             string
	MerchantID     string
	Kind           Kind
	Severity       Severity
	Status         Status
	Title          string
	Detail         string
	Provider       string
	SubjectType    string
	SubjectID      string
	DedupKey       string
	Occurrences    int32
	FirstSeenAt    time.Time
	LastSeenAt     time.Time
	AcknowledgedAt *time.Time
	AcknowledgedBy *string
	ResolvedAt     *time.Time
	ResolvedBy     *string
	ResolutionNote string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type OpenParams struct {
	MerchantID  string
	Kind        Kind
	Severity    Severity
	Title       string
	Detail      string
	Provider    string
	SubjectType string
	SubjectID   string
	DedupKey    string
}

type AlertRule struct {
	Kind          Kind     `json:"kind"`
	Enabled       bool     `json:"enabled"`
	Severity      Severity `json:"severity"`
	Threshold     float64  `json:"threshold"`
	WindowMinutes int      `json:"window_minutes"`
}

type AlertConfig struct {
	MerchantID    string
	Rules         []AlertRule
	Channels      []string
	ChannelConfig map[string]any
	QuietHours    map[string]any
	UpdatedAt     time.Time
}

func DefaultRules() []AlertRule {
	kinds := []Kind{
		KindStuckPayment, KindMissingWebhook, KindExpectedPaymentMissing,
		KindProviderOutage, KindReconciliationMismatch, KindFeeMismatch,
		KindAnomalySuccessDrop, KindRefundSpike, KindDisputeDeadline, KindRelayDead,
	}
	rules := make([]AlertRule, 0, len(kinds))
	for _, k := range kinds {
		rules = append(rules, AlertRule{Kind: k, Enabled: true, Severity: SeverityWarning})
	}
	return rules
}

func (c AlertConfig) RuleFor(kind Kind) AlertRule {
	for _, r := range c.Rules {
		if r.Kind == kind {
			return r
		}
	}
	return AlertRule{Kind: kind, Enabled: true, Severity: SeverityWarning}
}

type Counts struct {
	Open         int64
	Acknowledged int64
	Critical     int64
}
