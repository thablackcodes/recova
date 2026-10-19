package dtos

import (
	"time"

	incidentdtos "recova/internal/application/incidents/dtos"
	"recova/internal/domain/ledger"
	"recova/internal/domain/webhook"
)

type LedgerRow struct {
	ID          string
	Provider    string
	EntryType   string
	Direction   string
	AmountMinor int64
	Currency    string
	Reference   string
	CreatedAt   time.Time
}

func FromLedgerEntry(e *ledger.Entry) LedgerRow {
	return LedgerRow{
		ID: e.ID, Provider: e.Provider, EntryType: e.EntryType, Direction: e.Direction,
		AmountMinor: e.AmountMinor, Currency: e.Currency, Reference: e.Reference, CreatedAt: e.CreatedAt,
	}
}

func FromLedgerEntries(items []*ledger.Entry) []LedgerRow {
	out := make([]LedgerRow, 0, len(items))
	for _, item := range items {
		out = append(out, FromLedgerEntry(item))
	}
	return out
}

type DeliveryRow struct {
	ID               string
	Provider         string
	ReceivedAt       time.Time
	EventType        string
	ProviderEventID  string
	SignaturePresent bool
	SignatureValid   bool
	Outcome          string
	Duplicate        bool
	BodySHA256       string
	BodySize         int
}

func FromDelivery(d *webhook.Delivery) DeliveryRow {
	return DeliveryRow{
		ID: d.ID, Provider: d.Provider, ReceivedAt: d.ReceivedAt, EventType: d.EventType,
		ProviderEventID: d.ProviderEventID, SignaturePresent: d.SignaturePresent,
		SignatureValid: d.SignatureValid, Outcome: d.Outcome, Duplicate: d.Duplicate,
		BodySHA256: d.BodySHA256, BodySize: d.BodySize,
	}
}

func FromDeliveries(items []*webhook.Delivery) []DeliveryRow {
	out := make([]DeliveryRow, 0, len(items))
	for _, item := range items {
		out = append(out, FromDelivery(item))
	}
	return out
}

type IncidentRow struct {
	ID          string
	Kind        string
	Severity    string
	Status      string
	Provider    string
	SubjectType string
	SubjectID   string
	Occurrences int32
	Title       string
	CreatedAt   time.Time
	ResolvedAt  *time.Time
}

func FromIncident(i incidentdtos.IncidentResponse) IncidentRow {
	return IncidentRow{
		ID: i.ID, Kind: i.Kind, Severity: i.Severity, Status: i.Status, Provider: i.Provider,
		SubjectType: i.SubjectType, SubjectID: i.SubjectID, Occurrences: i.Occurrences,
		Title: i.Title, CreatedAt: i.CreatedAt, ResolvedAt: i.ResolvedAt,
	}
}

func FromIncidents(items []incidentdtos.IncidentResponse) []IncidentRow {
	out := make([]IncidentRow, 0, len(items))
	for _, item := range items {
		out = append(out, FromIncident(item))
	}
	return out
}
