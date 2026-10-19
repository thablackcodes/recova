package recovery

import (
	"strings"
	"time"
)

type Kind string

const (
	KindNetworkTimeout    Kind = "network_timeout"
	KindInsufficientFunds Kind = "insufficient_funds"
	KindCardDeclined      Kind = "card_declined"
	KindProviderOutage    Kind = "provider_outage"
	KindHardFailure       Kind = "hard_failure"
	KindUnknown           Kind = "unknown"
)

type Action struct {
	Type  Type
	After time.Duration
}

const DefaultMaxAttempts = 3

type RetryPolicy struct {
	MaxAttempts int
}

func NewRetryPolicy(max int) RetryPolicy {
	if max <= 0 {
		max = DefaultMaxAttempts
	}
	return RetryPolicy{MaxAttempts: max}
}

func (p RetryPolicy) Plan(kind Kind, attemptCount int) []Action {
	if attemptCount >= p.MaxAttempts {
		return nil
	}
	return []Action{{Type: TypeNotifyMerchant, After: 0}}
}

func Backoff(attempt int, base, cap time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := base
	for i := 1; i < attempt; i++ {
		d *= 2
		if d >= cap {
			return cap
		}
	}
	if d > cap {
		return cap
	}
	return d
}

var failureCodeMap = map[string]Kind{
	"TIMEOUT":          KindNetworkTimeout,
	"REQUEST_TIMEOUT":  KindNetworkTimeout,
	"GATEWAY_TIMEOUT":  KindNetworkTimeout,
	"NETWORK_ERROR":    KindNetworkTimeout,
	"CONNECTION_RESET": KindNetworkTimeout,
	"PROCESSING":       KindNetworkTimeout,
	"UPSTREAM_TIMEOUT": KindNetworkTimeout,
	"FLW_TIMEOUT":      KindNetworkTimeout,

	"INSUFFICIENT_FUNDS":    KindInsufficientFunds,
	"INSUFFICIENT_BALANCE":  KindInsufficientFunds,
	"NOT_ENOUGH_FUNDS":      KindInsufficientFunds,
	"51":                    KindInsufficientFunds,
	"CC_INSUFFICIENT_FUNDS": KindInsufficientFunds,

	"CARD_DECLINED": KindCardDeclined,
	"DECLINED":      KindCardDeclined,
	"DO_NOT_HONOR":  KindCardDeclined,
	"INVALID_CARD":  KindCardDeclined,
	"5":             KindCardDeclined,
	"CC_DECLINED":   KindCardDeclined,

	"PROVIDER_UNAVAILABLE":  KindProviderOutage,
	"SERVICE_UNAVAILABLE":   KindProviderOutage,
	"MAINTENANCE":           KindProviderOutage,
	"GATEWAY_DOWN":          KindProviderOutage,
	"INTERNAL_SERVER_ERROR": KindProviderOutage,
	"503":                   KindProviderOutage,
	"502":                   KindProviderOutage,

	"INVALID_AMOUNT":        KindHardFailure,
	"INVALID_ACCOUNT":       KindHardFailure,
	"DUPLICATE_TRANSACTION": KindHardFailure,
	"FRAUD":                 KindHardFailure,
	"CHARGEBACK":            KindHardFailure,
}

func Classify(failureCode string) Kind {
	code := strings.ToUpper(strings.TrimSpace(failureCode))
	code = strings.ReplaceAll(code, " ", "_")
	if k, ok := failureCodeMap[code]; ok {
		return k
	}
	if strings.Contains(code, "TIMEOUT") {
		return KindNetworkTimeout
	}
	if strings.Contains(code, "INSUFFICIENT") {
		return KindInsufficientFunds
	}
	if strings.Contains(code, "DECLINE") {
		return KindCardDeclined
	}
	if strings.Contains(code, "UNAVAILABLE") || strings.Contains(code, "MAINTENANCE") {
		return KindProviderOutage
	}
	return KindUnknown
}

func (p RetryPolicy) IsRecoverable(kind Kind) bool {
	switch kind {
	case KindNetworkTimeout, KindProviderOutage, KindInsufficientFunds, KindCardDeclined:
		return true
	default:
		return false
	}
}
