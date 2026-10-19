package worker

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlementops"
	infraoutbox "recova/internal/infra/outbox"
	"recova/internal/infra/safeurl"
	"time"
)

type RelayWorker struct {
	repo      settlementops.Repository
	client    *http.Client
	interval  time.Duration
	merchants merchant.Repository
	notifier  infraoutbox.Notifier
}

func NewRelayWorker(repo settlementops.Repository, merchants merchant.Repository, notifier infraoutbox.Notifier) *RelayWorker {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = safeurl.DialContext
	return &RelayWorker{repo: repo, client: &http.Client{Timeout: 12 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, interval: 2 * time.Second, merchants: merchants, notifier: notifier}
}
func (w *RelayWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}
func (w *RelayWorker) process(ctx context.Context) {
	jobs, err := w.repo.DueRelayJobs(ctx, 50)
	if err != nil {
		return
	}
	for _, job := range jobs {
		status := 0
		responseBody := ""
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, job.URL, bytes.NewReader(job.Payload))
		if e == nil {
			req.Header.Set("Content-Type", "application/json")
			if job.Signature != "" {
				switch job.Provider {
				case "paystack":
					req.Header.Set("x-paystack-signature", job.Signature)
				case "flutterwave":
					req.Header.Set("verif-hash", job.Signature)
				case "korapay":
					req.Header.Set("x-korapay-signature", job.Signature)
				case "nomba":
					req.Header.Set("x-nomba-signature", job.Signature)
				}
			}
			var resp *http.Response
			resp, e = w.client.Do(req)
			if e == nil {
				body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8192))
				resp.Body.Close()
				status, responseBody = resp.StatusCode, string(body)
				if readErr != nil {
					e = readErr
				}
				if resp.StatusCode < 200 || resp.StatusCode >= 300 {
					e = fmt.Errorf("relay endpoint returned %s", resp.Status)
				}
			}
		}
		if e != nil {
			_ = w.repo.RetryRelay(ctx, job.ID, e.Error(), status, responseBody)
			if job.Attempts >= 11 {
				_ = w.repo.AddAuditEvent(ctx, job.MerchantID, "", "webhook_relay_worker", "webhook_relay.permanently_failed", map[string]any{"event_id": job.EventID, "provider": job.Provider, "http_status": status, "error": e.Error(), "attempts": job.Attempts + 1})
				w.alert(ctx, job, "Company webhook delivery permanently failed after 12 attempts: "+e.Error())
			}
		} else {
			_ = w.repo.CompleteRelay(ctx, job.ID, status, responseBody)
		}
	}
}

func (w *RelayWorker) alert(ctx context.Context, job settlementops.RelayJob, message string) {
	if w.notifier == nil || w.merchants == nil || job.MerchantID == "" {
		return
	}
	m, err := w.merchants.GetByID(ctx, job.MerchantID)
	if err != nil || m.Email == "" {
		return
	}
	_ = w.notifier.Publish(ctx, infraoutbox.PublishToQueue{Type: "MERCHANT_ALERT", Email: m.Email, FullName: m.Name, Text: message})
}
