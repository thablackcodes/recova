package dtos

import (
	"recova/internal/domain/merchant"
	"time"
)

type AuthUser struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	FullName   string    `json:"full_name"`
	IsActive   bool      `json:"is_active"`
	IsVerified bool      `json:"is_verified"`
	CreatedAt  time.Time `json:"created_at,omitempty"`
}

type AuthUserWithTokens struct {
	ID           string     `json:"id"`
	Email        string     `json:"email"`
	FullName     string     `json:"full_name"`
	IsActive     bool       `json:"is_active"`
	IsVerified   bool       `json:"is_verified"`
	CreatedAt    time.Time  `json:"created_at,omitempty"`
	LastLogin    *time.Time `json:"last_login,omitempty"`
	AccessToken  string     `json:"access_token"`
	RefreshToken string     `json:"refresh_token"`
}

func ToAuthUser(m *merchant.Merchant) AuthUser {
	return AuthUser{ID: m.ID, Email: m.Email, FullName: m.Name, IsActive: m.IsActive, IsVerified: m.IsVerified, CreatedAt: m.CreatedAt}
}
func ToAuthUserWithTokens(m *merchant.Merchant, lastLogin *time.Time, accessToken, refreshToken string) AuthUserWithTokens {
	return AuthUserWithTokens{ID: m.ID, Email: m.Email, FullName: m.Name, IsActive: m.IsActive, IsVerified: m.IsVerified, CreatedAt: m.CreatedAt, LastLogin: lastLogin, AccessToken: accessToken, RefreshToken: refreshToken}
}

type SignUpResponse struct {
	User    AuthUser `json:"user"`
	Message string   `json:"message"`
}

func NewSignUpResponse(m *merchant.Merchant, message string) SignUpResponse {
	return SignUpResponse{User: ToAuthUser(m), Message: message}
}

type VerifyAccountResponse struct {
	Message string             `json:"message"`
	User    AuthUserWithTokens `json:"user"`
}

func NewVerifyAccountResponse(m *merchant.Merchant, accessToken, refreshToken, message string) VerifyAccountResponse {
	return VerifyAccountResponse{Message: message, User: ToAuthUserWithTokens(m, nil, accessToken, refreshToken)}
}

type ResendOtpResponse struct {
	Message string   `json:"message"`
	User    AuthUser `json:"user"`
}

type ResendOTPResponse = ResendOtpResponse

func NewResendOtpResponse(m *merchant.Merchant, message string) ResendOtpResponse {
	return ResendOtpResponse{Message: message, User: ToAuthUser(m)}
}

type LoginResponse struct {
	Message string             `json:"message"`
	User    AuthUserWithTokens `json:"user"`
}

func NewLoginResponse(m *merchant.Merchant, lastLogin time.Time, accessToken, refreshToken, message string) LoginResponse {
	return LoginResponse{Message: message, User: ToAuthUserWithTokens(m, &lastLogin, accessToken, refreshToken)}
}

type ChangePasswordResponse struct {
	Message string `json:"message"`
	User    struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"user"`
}

func NewChangePasswordResponse(accessToken, refreshToken, message string) ChangePasswordResponse {
	var r ChangePasswordResponse
	r.Message = message
	r.User.AccessToken = accessToken
	r.User.RefreshToken = refreshToken
	return r
}

type ForgotPasswordResponse struct {
	Message string   `json:"message"`
	User    AuthUser `json:"user"`
}

func NewForgotPasswordResponse(m *merchant.Merchant, message string) ForgotPasswordResponse {
	return ForgotPasswordResponse{Message: message, User: ToAuthUser(m)}
}

type VerifyPasswordForgotOtpResponse struct {
	Message string `json:"message"`
	UserID  string `json:"user_id"`
	Email   string `json:"email"`
}

type VerifyPasswordForgotOTPResponse = VerifyPasswordForgotOtpResponse

func NewVerifyPasswordForgotOtpResponse(id, email, message string) VerifyPasswordForgotOtpResponse {
	return VerifyPasswordForgotOtpResponse{Message: message, UserID: id, Email: email}
}

type ResetPasswordResponse struct {
	Message string   `json:"message"`
	User    AuthUser `json:"user"`
}

func NewResetPasswordResponse(m *merchant.Merchant, message string) ResetPasswordResponse {
	return ResetPasswordResponse{Message: message, User: ToAuthUser(m)}
}

type LogoutResponse struct {
	Message string `json:"message"`
}

func NewLogoutResponse(message string) LogoutResponse { return LogoutResponse{Message: message} }

type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
}

func NewRefreshTokenResponse(token string) RefreshTokenResponse {
	return RefreshTokenResponse{AccessToken: token}
}

type MessageResponse struct {
	Message string `json:"message"`
}
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	MerchantID   string `json:"merchant_id"`
	Message      string `json:"message"`
}
