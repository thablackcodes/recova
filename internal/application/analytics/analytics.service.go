package analytics

import (
	"context"
	"math"

	"recova/internal/application/analytics/dtos"
	"recova/internal/domain/analytics"
)

type AnalyticsService interface {
	Overview(ctx context.Context, merchantID string, p dtos.Params) (*dtos.Overview, error)
}

type Dependencies struct {
	Repo analytics.Repository
}

type analyticsService struct {
	repo analytics.Repository
}

func NewAnalyticsService(deps Dependencies) AnalyticsService {
	return &analyticsService{repo: deps.Repo}
}

func (s *analyticsService) Overview(ctx context.Context, merchantID string, p dtos.Params) (*dtos.Overview, error) {
	if p.Minutes <= 0 {
		p.Minutes = 7 * 24 * 60
	}
	if p.Days <= 0 {
		p.Days = 14
	}
	if p.Limit <= 0 {
		p.Limit = 10
	}
	providers, err := s.repo.Providers(ctx, merchantID, p.Minutes)
	if err != nil {
		return nil, err
	}
	failures, err := s.repo.Failures(ctx, merchantID, p.Minutes, p.Limit)
	if err != nil {
		return nil, err
	}
	banks, err := s.repo.Banks(ctx, merchantID, p.Minutes, p.Limit)
	if err != nil {
		return nil, err
	}
	latency, err := s.repo.Latency(ctx, merchantID, p.Minutes)
	if err != nil {
		return nil, err
	}
	payers, err := s.repo.Payers(ctx, merchantID, p.Minutes, p.Limit)
	if err != nil {
		return nil, err
	}
	series, err := s.repo.Series(ctx, merchantID, p.Days)
	if err != nil {
		return nil, err
	}
	return &dtos.Overview{
		WindowMinutes: p.Minutes,
		Providers:     providers,
		Failures:      failures,
		Banks:         banks,
		Latency:       latency,
		Payers:        payers,
		Series:        series,
		Anomalies:     detectAnomalies(series),
	}, nil
}

func detectAnomalies(points []*analytics.DailyPoint) []dtos.Anomaly {
	type acc struct {
		baselineAttempts, baselineFailures int64
		days                               int
		lastBucket                         int64
		todayFailures, todayAttempts       int64
	}
	byProvider := map[string]*acc{}
	for _, p := range points {
		a := byProvider[p.Provider]
		if a == nil {
			a = &acc{}
			byProvider[p.Provider] = a
		}
		bucket := p.Bucket.UTC().Unix()
		if bucket > a.lastBucket {
			a.lastBucket = bucket
		}
	}
	for _, p := range points {
		a := byProvider[p.Provider]
		attempts := p.Completed + p.Failed
		if p.Bucket.UTC().Unix() == a.lastBucket {
			a.todayFailures += p.Failed
			a.todayAttempts += attempts
		} else {
			a.baselineFailures += p.Failed
			a.baselineAttempts += attempts
			a.days++
		}
	}
	out := make([]dtos.Anomaly, 0)
	for provider, a := range byProvider {
		if a.todayFailures < 5 || a.todayAttempts == 0 {
			continue
		}
		todayRate := float64(a.todayFailures) / float64(a.todayAttempts)
		baseline := 0.0
		if a.baselineAttempts > 0 {
			baseline = float64(a.baselineFailures) / float64(a.baselineAttempts)
		}
		if todayRate <= 0.15 || todayRate < math.Max(baseline*2, 0.15) {
			continue
		}
		out = append(out, dtos.Anomaly{
			Provider: provider, TodayFailures: a.todayFailures, TodayFailureRate: todayRate * 100,
			BaselineFailureRate: baseline * 100, WindowDays: a.days,
		})
	}
	return out
}
