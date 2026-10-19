package email

import (
	"context"
	"encoding/json"

	"recova/internal/application/ports"
	infraoutbox "recova/internal/infra/outbox"
)

func RegisterJobs(registry *infraoutbox.Registry, sender ports.EmailSender) {
	registry.Register("NEW_ACCOUNT_VERIFICATION", func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		return sender.SendNewAccountEmailOTP(ctx, job.Email, job.FullName, job.UserID)
	})

	registry.Register("FORGOT_PASSWORD_OTP", func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		return sender.SendForgotPasswordEmailOTP(ctx, job.Email, job.FullName, job.UserID)
	})

	registry.Register("DEVICE_VERIFICATION", func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		return handleDeviceVerification(ctx, job, sender)
	})

	registry.Register("DISPUTE_LOGGED", func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		return sender.SendDisputeLogged(ctx, job.Email, job.FullName, job.TicketID, job.DisputeType, job.Text)
	})

	registry.Register("MERCHANT_ALERT", func(ctx context.Context, job infraoutbox.PublishToQueue) error {
		return sender.SendGenericNotification(ctx, job.Email, job.FullName, "Recova settlement alert", job.Text)
	})
}

func handleDeviceVerification(ctx context.Context, job infraoutbox.PublishToQueue, sender ports.EmailSender) error {
	var payload struct {
		Recipient  string `json:"recipient"`
		FullName   string `json:"fullname"`
		UserID     string `json:"userId"`
		IPAddress  string `json:"ipAddress"`
		DeviceInfo struct {
			DeviceName string `json:"deviceName"`
			Location   string `json:"location"`
		} `json:"deviceInfo"`
	}
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return infraoutbox.Permanent(err)
	}
	return sender.SendDeviceVerification(ctx, payload.Recipient, payload.FullName, payload.UserID, ports.DeviceVerificationInfo{
		DeviceName: payload.DeviceInfo.DeviceName,
		Location:   payload.DeviceInfo.Location,
		IPAddress:  payload.IPAddress,
	})
}
