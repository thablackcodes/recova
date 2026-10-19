package ports

import (
	"context"
	"time"
)

type DeviceVerificationInfo struct {
	DeviceName string
	Location   string
	IPAddress  string
}

type EmailSender interface {
	SendEmailVerificationOTP(ctx context.Context, recipient, fullName, userID string) error
	SendNewAccountEmailOTP(ctx context.Context, recipient, fullName, userID string) error
	SendForgotPasswordEmailOTP(ctx context.Context, recipient, fullName, userID string) error
	SendGenericNotification(ctx context.Context, recipient, fullName, title, message string) error
	SendDisputeLogged(ctx context.Context, recipient, fullName, ticketID, disputeType, description string) error
	SendDeviceVerification(ctx context.Context, recipient, fullName, userID string, info DeviceVerificationInfo) error
}

type OTPStore interface {
	SaveOTP(ctx context.Context, merchantID, purpose, codeHash string, expiresAt time.Time) error
}
