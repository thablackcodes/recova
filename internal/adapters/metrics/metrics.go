package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	registry *prometheus.Registry

	WebhooksReceived     *prometheus.CounterVec
	SignatureFailures    *prometheus.CounterVec
	RecoveryExecuted     *prometheus.CounterVec
	RecoveryQueueDepth   prometheus.Gauge
	TransactionsByStatus *prometheus.GaugeVec
}

func New() *Metrics {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	factory := promauto.With(reg)

	return &Metrics{
		registry: reg,
		WebhooksReceived: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "recova_webhooks_received_total",
			Help: "Inbound webhooks by provider and outcome.",
		}, []string{"provider", "result"}),
		SignatureFailures: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "recova_webhook_signature_failures_total",
			Help: "Webhooks rejected due to an invalid signature.",
		}, []string{"provider"}),
		RecoveryExecuted: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "recova_recovery_jobs_executed_total",
			Help: "Recovery jobs executed by type and result.",
		}, []string{"type", "result"}),
		RecoveryQueueDepth: factory.NewGauge(prometheus.GaugeOpts{
			Name: "recova_recovery_queue_depth",
			Help: "Number of pending recovery jobs.",
		}),
		TransactionsByStatus: factory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "recova_transactions_by_status",
			Help: "Transaction count by status.",
		}, []string{"status"}),
	}
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) ObserveWebhook(provider, result string) {
	m.WebhooksReceived.WithLabelValues(provider, result).Inc()
}

func (m *Metrics) ObserveWebhookSignatureFailure(provider string) {
	m.SignatureFailures.WithLabelValues(provider).Inc()
}
