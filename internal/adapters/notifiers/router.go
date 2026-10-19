package notifiers

import (
	"context"

	"recova/internal/application/ports"
)

type SMS interface {
	SendSMS(ctx context.Context, phone, message string) error
}

type WhatsApp interface {
	SendWhatsApp(ctx context.Context, phone, template string, params map[string]string) error
}

type Router struct {
	sms      SMS
	whatsapp WhatsApp
}

func NewRouter(sms SMS, whatsapp WhatsApp) *Router {
	return &Router{sms: sms, whatsapp: whatsapp}
}

var _ ports.Notifier = (*Router)(nil)

func (r *Router) SendSMS(ctx context.Context, phone, message string) error {
	return r.sms.SendSMS(ctx, phone, message)
}

func (r *Router) SendWhatsApp(ctx context.Context, phone, template string, params map[string]string) error {
	return r.whatsapp.SendWhatsApp(ctx, phone, template, params)
}
