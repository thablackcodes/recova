package auth

import (
	"context"
	"time"

	"recova/internal/domain/merchant"
)

type Repository interface {
	Create(ctx context.Context, m *merchant.Merchant) error
	GetByEmail(ctx context.Context, email string) (*merchant.Merchant, error)
	GetByID(ctx context.Context, id string) (*merchant.Merchant, error)
	UpdatePassword(ctx context.Context, id, passwordHash string) error
	SetVerified(ctx context.Context, id string, verified bool) error
	SetActive(ctx context.Context, id string, active bool) error
	CompleteVerification(ctx context.Context, id string) error
	SaveOTP(ctx context.Context, merchantID, purpose, codeHash string, expiresAt time.Time) error
	VerifyOTP(ctx context.Context, merchantID, purpose, codeHash string, now time.Time) error
	MarkOTPVerified(ctx context.Context, merchantID, purpose string) error
	ClearOTP(ctx context.Context, merchantID, purpose string) error
	CanResetPassword(ctx context.Context, merchantID string, now time.Time) error
	OTPState(ctx context.Context, merchantID, purpose string) (createdAt, lockedUntil, expiresAt time.Time, attempts int, err error)
	LockOTP(ctx context.Context, merchantID, purpose string, until time.Time) error
	UpdateOTPRetryCount(ctx context.Context, merchantID, purpose string, lockedUntil time.Time) error
	GetPasswordAttempts(ctx context.Context, merchantID string) (attempts int, resetAt time.Time, err error)
	UpdatePasswordAttempts(ctx context.Context, merchantID string, attempts int, resetAt time.Time) error
	ResetPasswordAttempts(ctx context.Context, merchantID string) error
	RegisterDevice(ctx context.Context, merchantID, ip string, headers map[string]any) error
	DeviceSeen(ctx context.Context, merchantID, ip, userAgent string) (bool, error)
	SaveRefreshToken(ctx context.Context, merchantID, tokenHash string, expiresAt time.Time) error
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	GetRefreshToken(ctx context.Context, tokenHash string) (string, time.Time, error)
}
