package ports

import "context"

type Notifier interface {
	SendSMS(ctx context.Context, phone, message string) error
	SendWhatsApp(ctx context.Context, phone, template string, params map[string]string) error
}
