package dtos

import (
	"time"

	"recova/internal/domain/incident"
)

type IncidentResponse struct {
	ID             string     `json:"id"`
	Kind           string     `json:"kind"`
	Severity       string     `json:"severity"`
	Status         string     `json:"status"`
	Title          string     `json:"title"`
	Detail         string     `json:"detail"`
	Provider       string     `json:"provider"`
	SubjectType    string     `json:"subject_type"`
	SubjectID      string     `json:"subject_id"`
	Occurrences    int32      `json:"occurrences"`
	FirstSeenAt    time.Time  `json:"first_seen_at"`
	LastSeenAt     time.Time  `json:"last_seen_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	ResolutionNote string     `json:"resolution_note,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func FromIncident(i *incident.Incident) IncidentResponse {
	if i == nil {
		return IncidentResponse{}
	}
	return IncidentResponse{
		ID: i.ID, Kind: string(i.Kind), Severity: string(i.Severity), Status: string(i.Status),
		Title: i.Title, Detail: i.Detail, Provider: i.Provider,
		SubjectType: i.SubjectType, SubjectID: i.SubjectID, Occurrences: i.Occurrences,
		FirstSeenAt: i.FirstSeenAt, LastSeenAt: i.LastSeenAt,
		AcknowledgedAt: i.AcknowledgedAt, ResolvedAt: i.ResolvedAt,
		ResolutionNote: i.ResolutionNote, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
	}
}

func FromIncidents(items []*incident.Incident) []IncidentResponse {
	out := make([]IncidentResponse, 0, len(items))
	for _, item := range items {
		out = append(out, FromIncident(item))
	}
	return out
}

type CountsResponse struct {
	Open         int64 `json:"open"`
	Acknowledged int64 `json:"acknowledged"`
	Critical     int64 `json:"critical"`
}

func FromCounts(c incident.Counts) CountsResponse {
	return CountsResponse{Open: c.Open, Acknowledged: c.Acknowledged, Critical: c.Critical}
}

type AlertConfigResponse struct {
	MerchantID    string               `json:"merchant_id"`
	Rules         []incident.AlertRule `json:"rules"`
	Channels      []string             `json:"channels"`
	ChannelConfig map[string]any       `json:"channel_config"`
	QuietHours    map[string]any       `json:"quiet_hours"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

func FromAlertConfig(c *incident.AlertConfig) AlertConfigResponse {
	if c == nil {
		return AlertConfigResponse{}
	}
	return AlertConfigResponse{
		MerchantID: c.MerchantID, Rules: c.Rules, Channels: c.Channels,
		ChannelConfig: c.ChannelConfig, QuietHours: c.QuietHours, UpdatedAt: c.UpdatedAt,
	}
}
