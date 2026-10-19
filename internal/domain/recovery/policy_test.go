package recovery

import (
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := map[string]Kind{
		"timeout":             KindNetworkTimeout,
		"GATEWAY_TIMEOUT":     KindNetworkTimeout,
		"insufficient_funds":  KindInsufficientFunds,
		"51":                  KindInsufficientFunds,
		"card declined":       KindCardDeclined,
		"DO_NOT_HONOR":        KindCardDeclined,
		"service_unavailable": KindProviderOutage,
		"503":                 KindProviderOutage,
		"invalid_amount":      KindHardFailure,
		"totally_unknown":     KindUnknown,
	}
	for in, want := range cases {
		if got := Classify(in); got != want {
			t.Errorf("Classify(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestPlanRules(t *testing.T) {
	p := NewRetryPolicy(3)

	t.Run("any failure notifies the merchant immediately", func(t *testing.T) {
		for _, kind := range []Kind{KindNetworkTimeout, KindProviderOutage, KindInsufficientFunds, KindCardDeclined, KindHardFailure, KindUnknown} {
			plan := p.Plan(kind, 0)
			if len(plan) != 1 {
				t.Fatalf("%s: want 1 action, got %d", kind, len(plan))
			}
			if plan[0].Type != TypeNotifyMerchant || plan[0].After != 0 {
				t.Fatalf("%s: unexpected action: %+v", kind, plan[0])
			}
		}
	})

	t.Run("attempts exhausted returns nil", func(t *testing.T) {
		if plan := p.Plan(KindNetworkTimeout, 3); plan != nil {
			t.Fatalf("want nil plan at max attempts, got %+v", plan)
		}
	})
}

func TestBackoff(t *testing.T) {
	base := time.Minute
	cap := 10 * time.Minute
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{1, time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
		{4, 8 * time.Minute},
		{5, 10 * time.Minute},
		{6, 10 * time.Minute},
	}
	for _, c := range cases {
		if got := Backoff(c.attempt, base, cap); got != c.want {
			t.Errorf("Backoff(%d) = %s, want %s", c.attempt, got, c.want)
		}
	}
}
