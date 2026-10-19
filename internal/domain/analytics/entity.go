package analytics

import (
	"context"
	"time"
)

type ProviderOutcome struct {
	Provider           string  `json:"provider"`
	Completed          int64   `json:"completed"`
	Failed             int64   `json:"failed"`
	Pending            int64   `json:"pending"`
	ReversedOrRefunded int64   `json:"reversed_or_refunded"`
	CompletedMinor     int64   `json:"completed_minor"`
	FeesMinor          int64   `json:"fees_minor"`
	SuccessRate        float64 `json:"success_rate"`
	EffectiveFeeBPS    float64 `json:"effective_fee_bps"`
}

type FailureReason struct {
	Provider    string `json:"provider"`
	Reason      string `json:"reason"`
	Failures    int64  `json:"failures"`
	AmountMinor int64  `json:"amount_minor"`
}

type BankReliability struct {
	Provider    string  `json:"provider"`
	Bank        string  `json:"bank"`
	Completed   int64   `json:"completed"`
	Failed      int64   `json:"failed"`
	SuccessRate float64 `json:"success_rate"`
}

type Latency struct {
	Provider   string  `json:"provider"`
	P50Seconds float64 `json:"p50_seconds"`
	P95Seconds float64 `json:"p95_seconds"`
	Samples    int64   `json:"samples"`
}

type Payer struct {
	Provider    string `json:"provider"`
	Payer       string `json:"payer"`
	Completed   int64  `json:"completed"`
	Failed      int64  `json:"failed"`
	VolumeMinor int64  `json:"volume_minor"`
}

type DailyPoint struct {
	Bucket         time.Time `json:"bucket"`
	Provider       string    `json:"provider"`
	Completed      int64     `json:"completed"`
	Failed         int64     `json:"failed"`
	CompletedMinor int64     `json:"completed_minor"`
}

type Repository interface {
	Providers(ctx context.Context, merchantID string, minutes int) ([]*ProviderOutcome, error)
	Failures(ctx context.Context, merchantID string, minutes, limit int) ([]*FailureReason, error)
	Banks(ctx context.Context, merchantID string, minutes, limit int) ([]*BankReliability, error)
	Latency(ctx context.Context, merchantID string, minutes int) ([]*Latency, error)
	Payers(ctx context.Context, merchantID string, minutes, limit int) ([]*Payer, error)
	Series(ctx context.Context, merchantID string, days int) ([]*DailyPoint, error)
}
