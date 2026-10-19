package dtos

import domain "recova/internal/domain/analytics"

type Overview struct {
	WindowMinutes int                       `json:"window_minutes"`
	Providers     []*domain.ProviderOutcome `json:"providers"`
	Failures      []*domain.FailureReason   `json:"failures"`
	Banks         []*domain.BankReliability `json:"banks"`
	Latency       []*domain.Latency         `json:"latency"`
	Payers        []*domain.Payer           `json:"payers"`
	Series        []*domain.DailyPoint      `json:"series"`
	Anomalies     []Anomaly                 `json:"anomalies"`
}

type Anomaly struct {
	Provider            string  `json:"provider"`
	TodayFailures       int64   `json:"today_failures"`
	TodayFailureRate    float64 `json:"today_failure_rate"`
	BaselineFailureRate float64 `json:"baseline_failure_rate"`
	WindowDays          int     `json:"window_days"`
}
