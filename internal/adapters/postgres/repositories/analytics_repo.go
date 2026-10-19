package repositories

import (
	"context"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/analytics"
)

type AnalyticsRepository struct{ q *store.Queries }

func NewAnalyticsRepository(q *store.Queries) *AnalyticsRepository {
	return &AnalyticsRepository{q: q}
}

var _ analytics.Repository = (*AnalyticsRepository)(nil)

func (r *AnalyticsRepository) Providers(ctx context.Context, merchantID string, minutes int) ([]*analytics.ProviderOutcome, error) {
	rows, err := r.q.ProviderOutcomeStats(ctx, store.ProviderOutcomeStatsParams{MerchantID: merchantID, Minutes: int32(minutes)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.ProviderOutcome, 0, len(rows))
	for _, row := range rows {
		total := row.Completed + row.Failed
		rate := 0.0
		if total > 0 {
			rate = float64(row.Completed) / float64(total) * 100
		}
		bps := 0.0
		if row.CompletedMinor > 0 {
			bps = float64(row.FeesMinor) / float64(row.CompletedMinor) * 10000
		}
		out = append(out, &analytics.ProviderOutcome{
			Provider: row.Provider, Completed: row.Completed, Failed: row.Failed,
			Pending: row.Pending, ReversedOrRefunded: row.ReversedOrRefunded,
			CompletedMinor: row.CompletedMinor, FeesMinor: row.FeesMinor,
			SuccessRate: rate, EffectiveFeeBPS: bps,
		})
	}
	return out, nil
}

func (r *AnalyticsRepository) Failures(ctx context.Context, merchantID string, minutes, limit int) ([]*analytics.FailureReason, error) {
	rows, err := r.q.FailurePareto(ctx, store.FailureParetoParams{MerchantID: merchantID, Minutes: int32(minutes), Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.FailureReason, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analytics.FailureReason{Provider: row.Provider, Reason: row.Reason, Failures: row.Failures, AmountMinor: row.AmountMinor})
	}
	return out, nil
}

func (r *AnalyticsRepository) Banks(ctx context.Context, merchantID string, minutes, limit int) ([]*analytics.BankReliability, error) {
	rows, err := r.q.BankReliability(ctx, store.BankReliabilityParams{MerchantID: merchantID, Minutes: int32(minutes), Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.BankReliability, 0, len(rows))
	for _, row := range rows {
		rate := 0.0
		if total := row.Completed + row.Failed; total > 0 {
			rate = float64(row.Completed) / float64(total) * 100
		}
		out = append(out, &analytics.BankReliability{Provider: row.Provider, Bank: row.Bank, Completed: row.Completed, Failed: row.Failed, SuccessRate: rate})
	}
	return out, nil
}

func (r *AnalyticsRepository) Latency(ctx context.Context, merchantID string, minutes int) ([]*analytics.Latency, error) {
	rows, err := r.q.LatencyStats(ctx, store.LatencyStatsParams{MerchantID: merchantID, Minutes: int32(minutes)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.Latency, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analytics.Latency{Provider: row.Provider, P50Seconds: row.P50Seconds, P95Seconds: row.P95Seconds, Samples: row.Samples})
	}
	return out, nil
}

func (r *AnalyticsRepository) Payers(ctx context.Context, merchantID string, minutes, limit int) ([]*analytics.Payer, error) {
	rows, err := r.q.PayerStats(ctx, store.PayerStatsParams{MerchantID: merchantID, Minutes: int32(minutes), Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.Payer, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analytics.Payer{Provider: row.Provider, Payer: row.Payer, Completed: row.Completed, Failed: row.Failed, VolumeMinor: row.VolumeMinor})
	}
	return out, nil
}

func (r *AnalyticsRepository) Series(ctx context.Context, merchantID string, days int) ([]*analytics.DailyPoint, error) {
	rows, err := r.q.DailyVolumeSeries(ctx, store.DailyVolumeSeriesParams{MerchantID: merchantID, Days: int32(days)})
	if err != nil {
		return nil, err
	}
	out := make([]*analytics.DailyPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analytics.DailyPoint{Bucket: row.Bucket, Provider: row.Provider, Completed: row.Completed, Failed: row.Failed, CompletedMinor: row.CompletedMinor})
	}
	return out, nil
}
