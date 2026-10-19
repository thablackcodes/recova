package dtos

import "recova/internal/domain/incident"

type ListFilter struct {
	Status   string
	Kind     string
	Severity string
	Limit    int
	Offset   int
}

type ResolveRequest struct {
	Note string `json:"note"`
}

type SaveAlertRulesRequest struct {
	Rules         []incident.AlertRule `json:"rules"`
	Channels      []string             `json:"channels"`
	ChannelConfig map[string]any       `json:"channel_config"`
	QuietHours    map[string]any       `json:"quiet_hours"`
}
