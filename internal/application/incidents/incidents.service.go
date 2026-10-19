package incidents

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"recova/internal/application/incidents/dtos"
	"recova/internal/application/ports"
	"recova/internal/domain/incident"
	"recova/internal/domain/merchant"
)

type IncidentService interface {
	Open(ctx context.Context, p incident.OpenParams) (*incident.Incident, error)
	Get(ctx context.Context, merchantID, id string) (*dtos.IncidentResponse, error)
	List(ctx context.Context, merchantID string, f dtos.ListFilter) ([]dtos.IncidentResponse, error)
	Counts(ctx context.Context, merchantID string) (dtos.CountsResponse, error)
	Acknowledge(ctx context.Context, merchantID, id, actorID string) (*dtos.IncidentResponse, error)
	Resolve(ctx context.Context, merchantID, id, actorID, note string) (*dtos.IncidentResponse, error)
	Config(ctx context.Context, merchantID string) (*dtos.AlertConfigResponse, error)
	SaveConfig(ctx context.Context, merchantID string, req dtos.SaveAlertRulesRequest) (*dtos.AlertConfigResponse, error)
	StuckObserved(ctx context.Context, minutes, limit int) ([]incident.StuckPayment, error)
}

type Dependencies struct {
	Repo      incident.Repository
	Merchants merchant.Repository
	Notifier  ports.JobNotifier
}

type incidentService struct {
	repo      incident.Repository
	merchants merchant.Repository
	notifier  ports.JobNotifier
}

func NewIncidentService(deps Dependencies) IncidentService {
	return &incidentService{repo: deps.Repo, merchants: deps.Merchants, notifier: deps.Notifier}
}

func (s *incidentService) Open(ctx context.Context, p incident.OpenParams) (*incident.Incident, error) {
	if p.DedupKey == "" {
		p.DedupKey = fmt.Sprintf("%s:%s:%s", p.Kind, p.SubjectType, p.SubjectID)
	}
	cfg, err := s.repo.GetConfig(ctx, p.MerchantID)
	if err != nil {
		return nil, err
	}
	rule := cfg.RuleFor(p.Kind)
	if rule.Severity != "" {
		p.Severity = rule.Severity
	}
	if p.Severity == "" {
		p.Severity = incident.SeverityWarning
	}
	inc, err := s.repo.Upsert(ctx, p)
	if err != nil {
		return nil, err
	}
	if !rule.Enabled {
		return inc, nil
	}
	if quietNow(cfg.QuietHours, time.Now()) {
		return inc, nil
	}
	if inc.Occurrences > 1 {
		return inc, nil
	}
	text := fmt.Sprintf("[%s] %s\n%s\nProvider: %s", inc.Severity, inc.Title, inc.Detail, inc.Provider)
	if s.notifier != nil && contains(cfg.Channels, "email") {
		if m, e := s.merchants.GetByID(ctx, p.MerchantID); e == nil && m.Email != "" {
			_ = s.notifier.Publish(ctx, ports.OutboxJob{
				Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: text,
			})
		}
	}
	s.dispatchChannels(cfg, inc, text)
	return inc, nil
}

func (s *incidentService) Get(ctx context.Context, merchantID, id string) (*dtos.IncidentResponse, error) {
	item, err := s.repo.Get(ctx, merchantID, id)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromIncident(item)
	return &resp, nil
}

func (s *incidentService) List(ctx context.Context, merchantID string, f dtos.ListFilter) ([]dtos.IncidentResponse, error) {
	items, err := s.repo.List(ctx, merchantID, f.Status, f.Kind, f.Severity, f.Limit, f.Offset)
	if err != nil {
		return nil, err
	}
	return dtos.FromIncidents(items), nil
}

func (s *incidentService) Counts(ctx context.Context, merchantID string) (dtos.CountsResponse, error) {
	counts, err := s.repo.Counts(ctx, merchantID)
	if err != nil {
		return dtos.CountsResponse{}, err
	}
	return dtos.FromCounts(counts), nil
}

func (s *incidentService) Acknowledge(ctx context.Context, merchantID, id, actorID string) (*dtos.IncidentResponse, error) {
	item, err := s.repo.Acknowledge(ctx, merchantID, id, actorID)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromIncident(item)
	return &resp, nil
}

func (s *incidentService) Resolve(ctx context.Context, merchantID, id, actorID, note string) (*dtos.IncidentResponse, error) {
	item, err := s.repo.Resolve(ctx, merchantID, id, actorID, note)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromIncident(item)
	return &resp, nil
}

func (s *incidentService) Config(ctx context.Context, merchantID string) (*dtos.AlertConfigResponse, error) {
	cfg, err := s.repo.GetConfig(ctx, merchantID)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromAlertConfig(cfg)
	return &resp, nil
}

func (s *incidentService) SaveConfig(ctx context.Context, merchantID string, req dtos.SaveAlertRulesRequest) (*dtos.AlertConfigResponse, error) {
	cfg := &incident.AlertConfig{
		MerchantID: merchantID, Rules: req.Rules, Channels: req.Channels,
		ChannelConfig: req.ChannelConfig, QuietHours: req.QuietHours,
	}
	if len(cfg.Rules) == 0 {
		cfg.Rules = incident.DefaultRules()
	}
	if len(cfg.Channels) == 0 {
		cfg.Channels = []string{"email"}
	}
	saved, err := s.repo.SaveConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	resp := dtos.FromAlertConfig(saved)
	return &resp, nil
}

func (s *incidentService) StuckObserved(ctx context.Context, minutes, limit int) ([]incident.StuckPayment, error) {
	return s.repo.StuckObserved(ctx, minutes, limit)
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func quietNow(q map[string]any, now time.Time) bool {
	if len(q) == 0 {
		return false
	}
	start, ok1 := hourValue(q["start_hour"])
	end, ok2 := hourValue(q["end_hour"])
	if !ok1 || !ok2 {
		return false
	}
	h := now.Hour()
	if start == end {
		return false
	}
	if start < end {
		return h >= start && h < end
	}
	return h >= start || h < end
}

func hourValue(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}

func (s *incidentService) dispatchChannels(cfg *incident.AlertConfig, inc *incident.Incident, text string) {
	if cfg == nil || len(cfg.ChannelConfig) == 0 {
		return
	}
	str := func(key string) string {
		if v, ok := cfg.ChannelConfig[key].(string); ok {
			return v
		}
		return ""
	}
	if contains(cfg.Channels, "slack") {
		if url := str("slack_webhook"); url != "" {
			go postJSON(url, "", map[string]any{"text": text})
		}
	}
	if contains(cfg.Channels, "telegram") {
		token, chat := str("telegram_bot_token"), str("telegram_chat_id")
		if token != "" && chat != "" {
			go postJSON("https://api.telegram.org/bot"+token+"/sendMessage", "", map[string]any{"chat_id": chat, "text": text})
		}
	}
	if contains(cfg.Channels, "webhook") {
		if url := str("webhook_url"); url != "" {
			go postJSON(url, str("webhook_secret"), map[string]any{
				"type": "incident.opened", "incident": inc, "text": text,
			})
		}
	}
}

func postJSON(url, secret string, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Recova-Alerts/1.0")
	if secret != "" {
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write(body)
		req.Header.Set("X-Recova-Signature", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
}
