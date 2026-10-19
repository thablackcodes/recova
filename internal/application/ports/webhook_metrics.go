package ports

type WebhookMetrics interface {
	ObserveWebhook(provider, result string)
	ObserveWebhookSignatureFailure(provider string)
}
