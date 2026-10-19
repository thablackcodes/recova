package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"recova/internal/application/disputes"
	"recova/internal/application/expected"
	"recova/internal/application/incidents"
	"recova/internal/domain/incident"
)

type IncidentDetector struct {
	incidents   incidents.IncidentService
	expected    expected.ExpectedService
	disputes    disputes.DisputeService
	logger      *slog.Logger
	interval    time.Duration
	stuckAfter  time.Duration
	disputeSoon time.Duration
	batch       int
}

type IncidentDetectorConfig struct {
	Interval    time.Duration
	StuckAfter  time.Duration
	DisputeSoon time.Duration
	Batch       int
}

func NewIncidentDetector(svc incidents.IncidentService, exp expected.ExpectedService, disp disputes.DisputeService, logger *slog.Logger, cfg IncidentDetectorConfig) *IncidentDetector {
	if cfg.Interval <= 0 {
		cfg.Interval = time.Minute
	}
	if cfg.StuckAfter <= 0 {
		cfg.StuckAfter = 30 * time.Minute
	}
	if cfg.DisputeSoon <= 0 {
		cfg.DisputeSoon = 24 * time.Hour
	}
	if cfg.Batch <= 0 {
		cfg.Batch = 200
	}
	return &IncidentDetector{incidents: svc, expected: exp, disputes: disp, logger: logger, interval: cfg.Interval, stuckAfter: cfg.StuckAfter, disputeSoon: cfg.DisputeSoon, batch: cfg.Batch}
}

func (d *IncidentDetector) Run(ctx context.Context) {
	runLoop(ctx, d.logger, "incident_detector", d.interval, d.Tick)
}

func (d *IncidentDetector) Tick(ctx context.Context) {
	d.detectStuck(ctx)
	d.detectMissingExpected(ctx)
	d.detectDisputeDeadlines(ctx)
}

func (d *IncidentDetector) detectStuck(ctx context.Context) {
	items, err := d.incidents.StuckObserved(ctx, int(d.stuckAfter.Minutes()), d.batch)
	if err != nil {
		d.logger.ErrorContext(ctx, "incident_stuck_scan_failed", slog.Any("error", err))
		return
	}
	for _, it := range items {
		_, err := d.incidents.Open(ctx, incident.OpenParams{
			MerchantID:  it.MerchantID,
			Kind:        incident.KindStuckPayment,
			Severity:    incident.SeverityWarning,
			Title:       "Payment has no terminal status",
			Detail:      fmt.Sprintf("Reference %s (%s) has been pending since %s with no completion, failure, refund or reversal event.", it.Reference, formatAmount(it.AmountMinor, it.Currency), it.CreatedAt.Format(time.RFC3339)),
			Provider:    it.Provider,
			SubjectType: "provider_reference",
			SubjectID:   it.Reference,
			DedupKey:    "stuck:" + it.Provider + ":" + it.Reference,
		})
		if err != nil {
			d.logger.ErrorContext(ctx, "incident_open_failed", slog.String("kind", string(incident.KindStuckPayment)), slog.Any("error", err))
		}
	}
}

func (d *IncidentDetector) detectMissingExpected(ctx context.Context) {
	if d.expected == nil {
		return
	}
	items, err := d.expected.Due(ctx, d.batch)
	if err != nil {
		d.logger.ErrorContext(ctx, "incident_expected_scan_failed", slog.Any("error", err))
		return
	}
	for _, it := range items {
		_, err := d.incidents.Open(ctx, incident.OpenParams{
			MerchantID:  it.MerchantID,
			Kind:        incident.KindExpectedPaymentMissing,
			Severity:    incident.SeverityCritical,
			Title:       "Expected payment did not arrive",
			Detail:      fmt.Sprintf("No webhook was received for reference %s (%s) expected by %s.", it.Reference, formatAmount(it.AmountMinor, it.Currency), expectedBy(it.ExpectedBy)),
			Provider:    it.Provider,
			SubjectType: "expected_payment",
			SubjectID:   it.Reference,
			DedupKey:    "expected:" + it.Provider + ":" + it.Reference,
		})
		if err != nil {
			d.logger.ErrorContext(ctx, "incident_open_failed", slog.String("kind", string(incident.KindExpectedPaymentMissing)), slog.Any("error", err))
			continue
		}
		if _, err := d.expected.MarkMissing(ctx, it.ID); err != nil {
			d.logger.ErrorContext(ctx, "expected_mark_missing_failed", slog.String("id", it.ID), slog.Any("error", err))
		}
	}
}

func (d *IncidentDetector) detectDisputeDeadlines(ctx context.Context) {
	if d.disputes == nil {
		return
	}
	items, err := d.disputes.DueBefore(ctx, time.Now().Add(d.disputeSoon), d.batch)
	if err != nil {
		d.logger.ErrorContext(ctx, "incident_dispute_scan_failed", slog.Any("error", err))
		return
	}
	for _, it := range items {
		deadline := "soon"
		if it.RespondBy != nil {
			deadline = it.RespondBy.Format(time.RFC3339)
		}
		_, err := d.incidents.Open(ctx, incident.OpenParams{
			MerchantID:  it.MerchantID,
			Kind:        incident.KindDisputeDeadline,
			Severity:    incident.SeverityCritical,
			Title:       "Dispute response deadline approaching",
			Detail:      fmt.Sprintf("Dispute %s (%s) for %s must be answered by %s.", it.ProviderDisputeID, it.ReasonCode, formatAmount(it.AmountMinor, it.Currency), deadline),
			Provider:    it.Provider,
			SubjectType: "dispute",
			SubjectID:   it.ProviderDisputeID,
			DedupKey:    "dispute:" + it.Provider + ":" + it.ProviderDisputeID,
		})
		if err != nil {
			d.logger.ErrorContext(ctx, "incident_open_failed", slog.String("kind", string(incident.KindDisputeDeadline)), slog.Any("error", err))
		}
	}
}

func formatAmount(minor int64, currency string) string {
	if currency == "" {
		currency = "NGN"
	}
	return fmt.Sprintf("%s %.2f", currency, float64(minor)/100)
}

func expectedBy(t *time.Time) string {
	if t == nil {
		return "an unspecified time"
	}
	return t.Format(time.RFC3339)
}
