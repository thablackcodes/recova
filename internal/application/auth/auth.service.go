package auth

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"recova/internal/application/auth/dtos"
	"recova/internal/application/ports"
	authdomain "recova/internal/domain/auth"
	"recova/internal/domain/merchant"
	"recova/internal/shared/authjwt"
	"recova/internal/shared/crypto"
	"recova/pkg/utils"
)

type AuthService interface {
	SignUp(context.Context, dtos.SignUpRequest) (*dtos.SignUpResponse, error)
	VerifyAccount(context.Context, dtos.VerifyAccountRequest, string, map[string]any) (*dtos.VerifyAccountResponse, error)
	Login(context.Context, dtos.LoginRequest, string, map[string]any) (*dtos.LoginResponse, error)
	ResendOTP(context.Context, dtos.ResendOTPRequest) (*dtos.ResendOTPResponse, error)
	ForgotPassword(context.Context, dtos.ForgotPasswordRequest) (*dtos.ForgotPasswordResponse, error)
	VerifyPasswordForgotOTP(context.Context, dtos.VerifyPasswordForgotOTPRequest) (*dtos.VerifyPasswordForgotOTPResponse, error)
	ResetPassword(context.Context, dtos.ResetPasswordRequest) (*dtos.ResetPasswordResponse, error)
	ChangePassword(context.Context, string, dtos.PasswordChangeRequest) (*dtos.ChangePasswordResponse, error)
	Logout(context.Context, string) error
	RefreshToken(context.Context, dtos.RefreshTokenRequest) (*dtos.RefreshTokenResponse, error)
}

type authService struct {
	repo      authdomain.Repository
	jwt       authjwt.Manager
	merchants merchant.Repository
	secrets   ports.SecretBox
	clock     ports.Clock
	notifier  ports.JobNotifier
	audit     ports.AuditLogger
}

type Dependencies struct {
	Repository authdomain.Repository
	JWT        authjwt.Manager
	Merchants  merchant.Repository
	Secrets    ports.SecretBox
	Clock      ports.Clock
	Notifier   ports.JobNotifier
	Audit      ports.AuditLogger
}

func NewAuthService(deps Dependencies) AuthService {
	return &authService{repo: deps.Repository, jwt: deps.JWT, merchants: deps.Merchants, secrets: deps.Secrets, clock: deps.Clock, notifier: deps.Notifier, audit: deps.Audit}
}

const (
	OTPResendCooldown       = 60 * time.Second
	MaxOTPAttempts          = 5
	OTPLockoutDuration      = 15 * time.Minute
	PasswordMaxAttempts     = 5
	PasswordLockoutDuration = 15 * time.Minute
)

var _ AuthService = (*authService)(nil)

func (s *authService) SignUp(ctx context.Context, req dtos.SignUpRequest) (*dtos.SignUpResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return nil, fmt.Errorf("an account with this email already exists")
	}
	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}
	m := &merchant.Merchant{Name: req.Name, Email: email, PasswordHash: hash, IsActive: true, WebhookAuthToken: utils.NewID()}
	if err = s.repo.Create(ctx, m); err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}
	s.recordAudit(ctx, m.ID, "merchant.signed_up", map[string]any{"email": m.Email})
	if s.merchants != nil && s.secrets != nil {
		for _, gateway := range req.Gateways {
			if strings.TrimSpace(gateway.Provider) == "" {
				continue
			}
			webhookSecret, err := s.secrets.Encrypt(gateway.WebhookSecret)
			if err != nil {
				return nil, fmt.Errorf("failed to encrypt webhook secret: %w", err)
			}
			secretKey, err := s.secrets.Encrypt(gateway.SecretKey)
			if err != nil {
				return nil, fmt.Errorf("failed to encrypt gateway secret: %w", err)
			}
			if err := s.merchants.UpsertGateway(ctx, &merchant.Gateway{MerchantID: m.ID, Provider: gateway.Provider, WebhookSecret: webhookSecret, SecretKey: secretKey, IsActive: true, CreatedAt: m.CreatedAt}); err != nil {
				return nil, fmt.Errorf("failed to save %s gateway: %w", gateway.Provider, err)
			}
		}
	}
	job := ports.OutboxJob{Type: "NEW_ACCOUNT_VERIFICATION", Email: m.Email, FullName: m.Name, UserID: m.ID}
	go func() { _ = s.notifier.Publish(context.Background(), job) }()
	response := dtos.NewSignUpResponse(m, "Account created successfully. Please verify the OTP sent to your email.")
	return &response, nil
}
func (s *authService) VerifyAccount(ctx context.Context, req dtos.VerifyAccountRequest, ip string, headers map[string]any) (*dtos.VerifyAccountResponse, error) {
	m, err := s.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if m.IsVerified {
		return nil, fmt.Errorf("user already verified")
	}
	if err = s.verifyOTP(ctx, m, req.VerificationCode, "verify"); err != nil {
		return nil, err
	}
	if err = s.repo.CompleteVerification(ctx, m.ID); err != nil {
		return nil, fmt.Errorf("failed to update verification status: %w", err)
	}
	s.recordAudit(ctx, m.ID, "merchant.verified", map[string]any{"ip_address": ip})
	m.IsVerified = true
	if err := s.repo.RegisterDevice(ctx, m.ID, ip, headers); err != nil {
		log.Printf("failed to register initial device for merchant %s: %v", m.ID, err)
	}
	tokens, err := s.tokens(ctx, m)
	if err != nil {
		return nil, fmt.Errorf("failed to generate authentication tokens: %w", err)
	}
	response := dtos.NewVerifyAccountResponse(m, tokens.AccessToken, tokens.RefreshToken, "User verified account successfully.")
	log.Printf("merchant account verified: merchant_id=%s email=%s ip=%s", m.ID, m.Email, ip)
	return &response, nil
}
func (s *authService) Login(ctx context.Context, req dtos.LoginRequest, ip string, headers map[string]any) (*dtos.LoginResponse, error) {
	m, err := s.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("invalid email or password")
	}
	attempts, resetAt, stateErr := s.repo.GetPasswordAttempts(ctx, m.ID)
	if stateErr != nil {
		log.Printf("failed to load security state for merchant %s: %v", m.ID, stateErr)
		return nil, fmt.Errorf("failed to initialize security state. Please try again")
	}
	if !resetAt.IsZero() && time.Now().Before(resetAt) {
		remaining := int(time.Until(resetAt).Minutes())
		if remaining <= 0 {
			remaining = 1
		}
		return nil, fmt.Errorf("too many incorrect password attempts. Please try again in %d minute(s)", remaining)
	}
	if !resetAt.IsZero() && !time.Now().Before(resetAt) {
		if err := s.repo.ResetPasswordAttempts(ctx, m.ID); err != nil {
			log.Printf("failed to reset password attempts for merchant %s: %v", m.ID, err)
		}
		attempts = 0
	}
	if !crypto.ComparePassword(m.PasswordHash, req.Password) {
		attempts++
		if attempts >= PasswordMaxAttempts {
			resetAt := time.Now().Add(PasswordLockoutDuration)
			if err := s.repo.UpdatePasswordAttempts(ctx, m.ID, attempts, resetAt); err != nil {
				log.Printf("failed to update password attempts for merchant %s: %v", m.ID, err)
			}
			if err := s.repo.SetActive(ctx, m.ID, false); err != nil {
				log.Printf("failed to deactivate merchant %s: %v", m.ID, err)
			}
			log.Printf("merchant account deactivated after failed login attempts: merchant_id=%s email=%s", m.ID, m.Email)
			s.recordAudit(ctx, m.ID, "merchant.login_locked", map[string]any{"ip_address": ip, "attempts": attempts})
			return nil, fmt.Errorf("too many incorrect password attempts. Your account has been deactivated due to security concerns. Please contact support")
		}
		if err := s.repo.UpdatePasswordAttempts(ctx, m.ID, attempts, time.Time{}); err != nil {
			log.Printf("failed to update password attempts for merchant %s: %v", m.ID, err)
		}
		s.recordAudit(ctx, m.ID, "merchant.login_failed", map[string]any{"ip_address": ip, "attempts": attempts})
		remaining := PasswordMaxAttempts - attempts
		return nil, fmt.Errorf("invalid email or password. %d attempt(s) remaining", remaining)
	}
	if !m.IsActive {
		return nil, fmt.Errorf("account is inactive")
	}
	if !m.IsVerified {
		job := ports.OutboxJob{Type: "NEW_ACCOUNT_VERIFICATION", Email: m.Email, FullName: m.Name, UserID: m.ID}
		go func() { _ = s.notifier.Publish(context.Background(), job) }()
		return nil, fmt.Errorf("USER_NOT_VERIFIED")
	}
	if err := s.repo.ResetPasswordAttempts(ctx, m.ID); err != nil {
		log.Printf("failed to reset password attempts for merchant %s: %v", m.ID, err)
	}
	userAgent := headerValue(headers, "User-Agent")
	knownDevice, deviceErr := s.repo.DeviceSeen(ctx, m.ID, ip, userAgent)
	if err := s.repo.RegisterDevice(ctx, m.ID, ip, headers); err != nil {
		log.Printf("failed to register login device for merchant %s: %v", m.ID, err)
	}
	if deviceErr == nil && !knownDevice {
		s.publishDeviceVerification(ctx, m, ip, userAgent)
	}
	tokens, err := s.tokens(ctx, m)
	if err != nil {
		return nil, err
	}
	response := dtos.NewLoginResponse(m, time.Now(), tokens.AccessToken, tokens.RefreshToken, "User logged in successfully")
	s.recordAudit(ctx, m.ID, "merchant.logged_in", map[string]any{"ip_address": ip})
	log.Printf("merchant logged in: merchant_id=%s email=%s ip=%s", m.ID, m.Email, ip)
	return &response, nil
}
func (s *authService) ResendOTP(ctx context.Context, req dtos.ResendOTPRequest) (*dtos.ResendOTPResponse, error) {
	m, err := s.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if m.IsVerified {
		return nil, fmt.Errorf("account already verified")
	}
	created, locked, _, attempts, err := s.repo.OTPState(ctx, m.ID, "verify")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if !locked.IsZero() && now.Before(locked) {
		remaining := int(locked.Sub(now).Minutes()) + 1
		return nil, fmt.Errorf("please wait %d minute(s) before requesting a new OTP", remaining)
	}
	if !created.IsZero() && now.Sub(created) < OTPResendCooldown {
		remaining := int(OTPResendCooldown.Seconds() - now.Sub(created).Seconds())
		return nil, fmt.Errorf("please wait %d seconds before requesting a new OTP", remaining)
	}
	if attempts >= MaxOTPAttempts {
		_ = s.repo.LockOTP(ctx, m.ID, "verify", now.Add(OTPLockoutDuration))
		return nil, fmt.Errorf("too many OTP attempts. Please try again later")
	}
	job := ports.OutboxJob{Type: "NEW_ACCOUNT_VERIFICATION", Email: m.Email, FullName: m.Name, UserID: m.ID}
	go func() { _ = s.notifier.Publish(context.Background(), job) }()
	if !created.IsZero() {
		_ = s.repo.UpdateOTPRetryCount(ctx, m.ID, "verify", now.Add(5*time.Minute))
	}
	response := dtos.NewResendOtpResponse(m, "A new verification code was sent.")
	return &response, nil
}
func (s *authService) ForgotPassword(ctx context.Context, req dtos.ForgotPasswordRequest) (*dtos.ForgotPasswordResponse, error) {
	m, err := s.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	if !m.IsVerified {
		return nil, fmt.Errorf("please verify your account before resetting password")
	}
	_, locked, expires, attempts, err := s.repo.OTPState(ctx, m.ID, "reset")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if !locked.IsZero() && now.Before(locked) {
		remaining := int(locked.Sub(now).Minutes()) + 1
		return nil, fmt.Errorf("please wait %d minute(s) before requesting a new OTP", remaining)
	}
	if !expires.IsZero() && now.Before(expires) {
		remaining := int(expires.Sub(now).Minutes())
		return nil, fmt.Errorf("an active OTP already exists. Please wait %d minute(s) before requesting a new OTP", remaining)
	}
	if attempts >= MaxOTPAttempts {
		_ = s.repo.LockOTP(ctx, m.ID, "reset", now.Add(OTPLockoutDuration))
		return nil, fmt.Errorf("you have exceeded the maximum OTP attempts. Please wait before trying again")
	}
	job := ports.OutboxJob{Type: "FORGOT_PASSWORD_OTP", Email: m.Email, FullName: m.Name, UserID: m.ID}
	go func() { _ = s.notifier.Publish(context.Background(), job) }()
	_ = s.repo.UpdateOTPRetryCount(ctx, m.ID, "reset", now.Add(5*time.Minute))
	response := dtos.NewForgotPasswordResponse(m, "If the email exists, a password reset code has been sent.")
	return &response, nil
}

func (s *authService) VerifyPasswordForgotOTP(ctx context.Context, req dtos.VerifyPasswordForgotOTPRequest) (*dtos.VerifyPasswordForgotOTPResponse, error) {
	m, err := s.repo.GetByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return nil, fmt.Errorf("invalid verification code")
	}
	if !m.IsVerified {
		return nil, fmt.Errorf("please verify your account before resetting password")
	}
	if err = s.verifyOTP(ctx, m, req.VerificationCode, "reset"); err != nil {
		return nil, err
	}
	response := dtos.NewVerifyPasswordForgotOtpResponse(m.ID, m.Email, "OTP verified successfully. You can now reset your password.")
	return &response, nil
}
func (s *authService) ResetPassword(ctx context.Context, req dtos.ResetPasswordRequest) (*dtos.ResetPasswordResponse, error) {
	merchantID := req.MerchantID
	m, err := s.repo.GetByID(ctx, merchantID)
	if err != nil || !strings.EqualFold(m.Email, req.Email) {
		return nil, fmt.Errorf("invalid password reset request")
	}
	if err := s.repo.CanResetPassword(ctx, merchantID, time.Now()); err != nil {
		return nil, err
	}
	hash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}
	if err = s.repo.UpdatePassword(ctx, m.ID, hash); err != nil {
		return nil, err
	}
	if err := s.repo.ClearOTP(ctx, m.ID, "reset"); err != nil {
		log.Printf("failed to clear reset OTP for merchant %s: %v", m.ID, err)
	}
	if err := s.repo.ResetPasswordAttempts(ctx, m.ID); err != nil {
		log.Printf("failed to reset password attempts for merchant %s: %v", m.ID, err)
	}
	response := dtos.NewResetPasswordResponse(m, "Password reset successfully.")
	s.recordAudit(ctx, m.ID, "merchant.password_reset", nil)
	return &response, nil
}
func (s *authService) ChangePassword(ctx context.Context, id string, req dtos.PasswordChangeRequest) (*dtos.ChangePasswordResponse, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil || !crypto.ComparePassword(m.PasswordHash, req.CurrentPassword) {
		return nil, fmt.Errorf("current password is incorrect")
	}
	if !m.IsVerified {
		return nil, fmt.Errorf("only verified accounts can change password")
	}
	hash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}
	if err = s.repo.UpdatePassword(ctx, id, hash); err != nil {
		return nil, err
	}
	if err := s.repo.ResetPasswordAttempts(ctx, id); err != nil {
		log.Printf("failed to reset password attempts for merchant %s: %v", id, err)
	}
	tokens, err := s.tokens(ctx, m)
	if err != nil {
		return nil, err
	}
	response := dtos.NewChangePasswordResponse(tokens.AccessToken, tokens.RefreshToken, "Password changed successfully.")
	s.recordAudit(ctx, m.ID, "merchant.password_changed", nil)
	return &response, nil
}
func (s *authService) Logout(ctx context.Context, token string) error {
	if claims, err := s.jwt.ParseRefresh(token); err == nil {
		if err := s.repo.RevokeRefreshToken(ctx, authjwt.Hash(token)); err != nil {
			return err
		}
		s.recordAudit(ctx, claims.MerchantID, "merchant.logged_out", nil)
		return nil
	}
	claims, err := s.jwt.ParseAccess(token)
	if err == nil {
		s.recordAudit(ctx, claims.MerchantID, "merchant.logged_out", nil)
	}
	return err
}
func (s *authService) RefreshToken(ctx context.Context, req dtos.RefreshTokenRequest) (*dtos.RefreshTokenResponse, error) {
	c, err := s.jwt.ParseRefresh(req.RefreshToken)
	if err != nil {
		return nil, err
	}
	id, _, err := s.repo.GetRefreshToken(ctx, authjwt.Hash(req.RefreshToken))
	if err != nil || id != c.MerchantID {
		return nil, fmt.Errorf("session expired or invalid")
	}
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	tokens, err := s.tokens(ctx, m)
	if err != nil {
		return nil, err
	}
	response := dtos.NewRefreshTokenResponse(tokens.AccessToken)
	return &response, nil
}
func (s *authService) tokens(ctx context.Context, m *merchant.Merchant) (*dtos.TokenResponse, error) {
	a, err := s.jwt.IssueAccess(m.ID)
	if err != nil {
		return nil, err
	}
	r, err := s.jwt.IssueRefresh(m.ID)
	if err != nil {
		return nil, err
	}
	if err = s.repo.SaveRefreshToken(ctx, m.ID, authjwt.Hash(r), time.Now().Add(s.jwt.RefreshTTL)); err != nil {
		return nil, err
	}
	return &dtos.TokenResponse{AccessToken: a, RefreshToken: r, MerchantID: m.ID, Message: "Authentication successful."}, nil
}
func (s *authService) verifyOTP(ctx context.Context, m *merchant.Merchant, code, purpose string) error {
	h := sha256.Sum256([]byte(code))
	if err := s.repo.VerifyOTP(ctx, m.ID, purpose, fmt.Sprintf("%x", h[:]), time.Now()); err != nil {
		return err
	}
	return s.repo.MarkOTPVerified(ctx, m.ID, purpose)
}

func headerValue(headers map[string]any, key string) string {
	values, ok := headers[key].([]string)
	if !ok || len(values) == 0 {
		return ""
	}
	return values[0]
}

func (s *authService) publishDeviceVerification(ctx context.Context, m *merchant.Merchant, ip, userAgent string) {
	if s.notifier == nil || userAgent == "" {
		return
	}
	payload, err := json.Marshal(map[string]any{
		"recipient": m.Email,
		"fullname":  m.Name,
		"userId":    m.ID,
		"deviceInfo": map[string]any{
			"deviceName": userAgent,
			"location":   "",
		},
		"ipAddress": ip,
	})
	if err != nil {
		return
	}
	job := ports.OutboxJob{Type: "DEVICE_VERIFICATION", Payload: payload}
	go func() { _ = s.notifier.Publish(context.Background(), job) }()
}

func (s *authService) recordAudit(ctx context.Context, merchantID, event string, details map[string]any) {
	if s.audit != nil {
		if err := s.audit.AddAuditEvent(ctx, merchantID, "", merchantID, event, details); err != nil {
			log.Printf("audit write failed: merchant_id=%s event=%s error=%v", merchantID, event, err)
		}
	}
}
