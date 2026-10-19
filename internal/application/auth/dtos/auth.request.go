package dtos

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
	OTPLength         = 6
)

var (
	ErrPasswordTooShort                 = errors.New("password must be at least 8 characters long")
	ErrPasswordTooLong                  = errors.New("password must not exceed 72 characters")
	ErrPasswordNoUppercase              = errors.New("password must contain at least one uppercase letter")
	ErrPasswordNoNumber                 = errors.New("password must contain at least one number")
	ErrPasswordNoSpecialChar            = errors.New("password must contain at least one special character")
	ErrPasswordsDontMatch               = errors.New("passwords do not match")
	ErrInvalidEmail                     = errors.New("invalid email address")
	ErrOtpLength                        = errors.New("OTP must be exactly 6 characters")
	ErrFullNameRequired                 = errors.New("full name is required")
	ErrFullNameTooShort                 = errors.New("full name must be at least 2 characters")
	ErrEmailRequired                    = errors.New("email is required")
	ErrCurrentPasswordRequired          = errors.New("current password is required")
	ErrNewPasswordSameAsCurrentPassword = errors.New("new password must be different from current password")
	ErrUserIDRequired                   = errors.New("user ID is required")
	ErrVerificationCodeRequired         = errors.New("verification code is required")
)

type SignUpGatewayRequest struct {
	Provider      string `json:"provider" binding:"required"`
	WebhookSecret string `json:"webhook_secret" binding:"required"`
	SecretKey     string `json:"secret_key"`
}

type SignUpRequest struct {
	Name            string                 `json:"name" binding:"required,min=2,max=100" validate:"required,min=2,max=100"`
	Email           string                 `json:"email" binding:"required,email" validate:"required,email"`
	Password        string                 `json:"password" binding:"required" validate:"required"`
	ConfirmPassword string                 `json:"confirm_password" binding:"required" validate:"required,eqfield=Password"`
	Gateways        []SignUpGatewayRequest `json:"gateways"`
}

func (r *SignUpRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return ErrFullNameRequired
	}
	if len(strings.TrimSpace(r.Name)) < 2 {
		return ErrFullNameTooShort
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if r.Password != r.ConfirmPassword {
		return ErrPasswordsDontMatch
	}
	return validatePassword(r.Password)
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" validate:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (r *LoginRequest) Validate() error {
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	return validatePassword(r.Password)
}

type VerifyAccountRequest struct {
	Email            string `json:"email" binding:"required,email" validate:"required,email"`
	VerificationCode string `json:"verification_code" binding:"required,len=6" validate:"required,len=6"`
}

func (r *VerifyAccountRequest) Validate() error {
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	return validateOTP(r.VerificationCode)
}

type ResendOtpRequest struct {
	Email string `json:"email" binding:"required,email" validate:"required,email"`
}

func (r *ResendOtpRequest) Validate() error { return validateEmail(r.Email) }

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email" validate:"required,email"`
}

func (r *ForgotPasswordRequest) Validate() error { return validateEmail(r.Email) }

type VerifyPasswordForgotOtpRequest struct {
	Email            string `json:"email" binding:"required,email" validate:"required,email"`
	VerificationCode string `json:"verification_code" binding:"required,len=6" validate:"required,len=6"`
}

func (r *VerifyPasswordForgotOtpRequest) Validate() error {
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	return validateOTP(r.VerificationCode)
}

type ResetPasswordRequest struct {
	MerchantID         string `json:"merchant_id" binding:"required"`
	Email              string `json:"email" binding:"required,email"`
	NewPassword        string `json:"new_password" binding:"required"`
	ConfirmNewPassword string `json:"confirm_new_password" binding:"required"`
}

func (r *ResetPasswordRequest) Validate() error {
	if strings.TrimSpace(r.MerchantID) == "" {
		return ErrUserIDRequired
	}
	if err := validateEmail(r.Email); err != nil {
		return err
	}
	if r.NewPassword != r.ConfirmNewPassword {
		return ErrPasswordsDontMatch
	}
	return validatePassword(r.NewPassword)
}

type PasswordChangeRequest struct {
	CurrentPassword    string `json:"current_password" binding:"required"`
	NewPassword        string `json:"new_password" binding:"required"`
	ConfirmNewPassword string `json:"confirm_new_password" binding:"required"`
}

func (r *PasswordChangeRequest) Validate() error {
	if strings.TrimSpace(r.CurrentPassword) == "" {
		return ErrCurrentPasswordRequired
	}
	if r.NewPassword != r.ConfirmNewPassword {
		return ErrPasswordsDontMatch
	}
	if r.NewPassword == r.CurrentPassword {
		return ErrNewPasswordSameAsCurrentPassword
	}
	return validatePassword(r.NewPassword)
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (r *RefreshTokenRequest) Validate() error {
	if strings.TrimSpace(r.RefreshToken) == "" {
		return errors.New("refresh token is required")
	}
	return nil
}

type ResendOTPRequest = ResendOtpRequest
type VerifyPasswordForgotOTPRequest = VerifyPasswordForgotOtpRequest

func validatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return ErrPasswordTooShort
	}
	if len(password) > MaxPasswordLength {
		return ErrPasswordTooLong
	}
	var upper, number, special bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			upper = true
		case unicode.IsNumber(c):
			number = true
		case !unicode.IsLetter(c) && !unicode.IsNumber(c):
			special = true
		}
	}
	if !upper {
		return ErrPasswordNoUppercase
	}
	if !number {
		return ErrPasswordNoNumber
	}
	if !special {
		return ErrPasswordNoSpecialChar
	}
	return nil
}
func validateOTP(code string) error {
	if strings.TrimSpace(code) == "" {
		return ErrVerificationCodeRequired
	}
	if len(code) != OTPLength {
		return ErrOtpLength
	}
	return nil
}
func validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return ErrEmailRequired
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`).MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}
