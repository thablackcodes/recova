package repositories

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"recova/internal/adapters/postgres/store"
	"recova/internal/domain/incident"
)

type IncidentRepository struct{ q *store.Queries }

func NewIncidentRepository(q *store.Queries) *IncidentRepository {
	return &IncidentRepository{q: q}
}

var _ incident.Repository = (*IncidentRepository)(nil)

func (r *IncidentRepository) Upsert(ctx context.Context, p incident.OpenParams) (*incident.Incident, error) {
	row, err := r.q.UpsertIncidentByDedup(ctx, store.UpsertIncidentByDedupParams{
		MerchantID: p.MerchantID, Kind: string(p.Kind), Severity: string(p.Severity),
		Title: p.Title, Detail: p.Detail, Provider: p.Provider,
		SubjectType: p.SubjectType, SubjectID: p.SubjectID, DedupKey: p.DedupKey,
	})
	if err != nil {
		return nil, err
	}
	return toIncident(row), nil
}

func (r *IncidentRepository) Get(ctx context.Context, merchantID, id string) (*incident.Incident, error) {
	row, err := r.q.GetIncident(ctx, store.GetIncidentParams{ID: id, MerchantID: merchantID})
	if err != nil {
		return nil, err
	}
	return toIncident(row), nil
}

func (r *IncidentRepository) List(ctx context.Context, merchantID, status, kind, severity string, limit, offset int) ([]*incident.Incident, error) {
	rows, err := r.q.ListIncidents(ctx, store.ListIncidentsParams{
		MerchantID: merchantID, Limit: int32(limit), Offset: int32(offset),
		Status: optional(status), Kind: optional(kind), Severity: optional(severity),
	})
	if err != nil {
		return nil, err
	}
	out := make([]*incident.Incident, 0, len(rows))
	for _, row := range rows {
		out = append(out, toIncident(row))
	}
	return out, nil
}

func (r *IncidentRepository) Counts(ctx context.Context, merchantID string) (incident.Counts, error) {
	row, err := r.q.CountOpenIncidents(ctx, merchantID)
	if err != nil {
		return incident.Counts{}, err
	}
	return incident.Counts{Open: row.Open, Acknowledged: row.Acknowledged, Critical: row.Critical}, nil
}

func (r *IncidentRepository) Acknowledge(ctx context.Context, merchantID, id, actorID string) (*incident.Incident, error) {
	row, err := r.q.AcknowledgeIncident(ctx, store.AcknowledgeIncidentParams{ID: id, MerchantID: merchantID, AcknowledgedBy: optional(actorID)})
	if err != nil {
		return nil, err
	}
	return toIncident(row), nil
}

func (r *IncidentRepository) Resolve(ctx context.Context, merchantID, id, actorID, note string) (*incident.Incident, error) {
	row, err := r.q.ResolveIncident(ctx, store.ResolveIncidentParams{ID: id, MerchantID: merchantID, ResolvedBy: optional(actorID), ResolutionNote: note})
	if err != nil {
		return nil, err
	}
	return toIncident(row), nil
}

func (r *IncidentRepository) GetConfig(ctx context.Context, merchantID string) (*incident.AlertConfig, error) {
	row, err := r.q.GetAlertRules(ctx, merchantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &incident.AlertConfig{MerchantID: merchantID, Rules: incident.DefaultRules(), Channels: []string{"email"}}, nil
		}
		return nil, err
	}
	return toAlertConfig(row), nil
}

func (r *IncidentRepository) SaveConfig(ctx context.Context, cfg *incident.AlertConfig) (*incident.AlertConfig, error) {
	rules, _ := json.Marshal(cfg.Rules)
	channels, _ := json.Marshal(cfg.Channels)
	channelConfig, _ := json.Marshal(cfg.ChannelConfig)
	quiet, _ := json.Marshal(cfg.QuietHours)
	row, err := r.q.UpsertAlertRules(ctx, store.UpsertAlertRulesParams{
		MerchantID: cfg.MerchantID, Rules: rules, Channels: channels, ChannelConfig: channelConfig, QuietHours: quiet,
	})
	if err != nil {
		return nil, err
	}
	return toAlertConfig(row), nil
}

func (r *IncidentRepository) StuckObserved(ctx context.Context, minutes, limit int) ([]incident.StuckPayment, error) {
	rows, err := r.q.ListStuckObservedEntries(ctx, store.ListStuckObservedEntriesParams{
		Minutes: int32(minutes), Limit: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]incident.StuckPayment, 0, len(rows))
	for _, row := range rows {
		out = append(out, incident.StuckPayment{
			MerchantID: row.MerchantID, Provider: row.Provider, Reference: row.Reference,
			AmountMinor: row.AmountMinor, Currency: row.Currency, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

func toIncident(row store.Incident) *incident.Incident {
	return &incident.Incident{
		ID: row.ID, MerchantID: row.MerchantID, Kind: incident.Kind(row.Kind),
		Severity: incident.Severity(row.Severity), Status: incident.Status(row.Status),
		Title: row.Title, Detail: row.Detail, Provider: row.Provider,
		SubjectType: row.SubjectType, SubjectID: row.SubjectID, DedupKey: row.DedupKey,
		Occurrences: row.Occurrences, FirstSeenAt: row.FirstSeenAt, LastSeenAt: row.LastSeenAt,
		AcknowledgedAt: row.AcknowledgedAt, AcknowledgedBy: row.AcknowledgedBy,
		ResolvedAt: row.ResolvedAt, ResolvedBy: row.ResolvedBy, ResolutionNote: row.ResolutionNote,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func toAlertConfig(row store.AlertRule) *incident.AlertConfig {
	cfg := &incident.AlertConfig{MerchantID: row.MerchantID, UpdatedAt: row.UpdatedAt}
	_ = json.Unmarshal(row.Rules, &cfg.Rules)
	_ = json.Unmarshal(row.Channels, &cfg.Channels)
	_ = json.Unmarshal(row.ChannelConfig, &cfg.ChannelConfig)
	_ = json.Unmarshal(row.QuietHours, &cfg.QuietHours)
	if len(cfg.Rules) == 0 {
		cfg.Rules = incident.DefaultRules()
	}
	if len(cfg.Channels) == 0 {
		cfg.Channels = []string{"email"}
	}
	return cfg
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
