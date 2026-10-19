package email

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"text/template"
	"time"

	"recova/internal/application/ports"
)

type EmailService struct {
	otpRepo   ports.OTPStore
	apiKey    string
	fromEmail string
	http      *http.Client
}

func NewEmailService(otpRepo ports.OTPStore, apiKey, fromEmail string, client *http.Client) *EmailService {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &EmailService{otpRepo: otpRepo, apiKey: apiKey, fromEmail: fromEmail, http: client}
}

func (es *EmailService) GetEmailTemplate(templateName string, data map[string]string) (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, "internal", "templates", templateName+".html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}
	data["year"] = fmt.Sprintf("%d", time.Now().Year())
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	return buf.String(), nil
}

func (es *EmailService) SendEmailVerificationOTP(ctx context.Context, recipient, fullName, userID string) error {
	return es.sendOTP(ctx, recipient, fullName, userID, "verify", "email-verification", "Verify Your Email", "Verify Your Email", 5*time.Minute)
}

func (es *EmailService) SendNewAccountEmailOTP(ctx context.Context, recipient, fullName, userID string) error {
	return es.sendOTP(ctx, recipient, fullName, userID, "verify", "verify-new-account", "Account Verification", "New Account Verification", 5*time.Minute)
}

func (es *EmailService) SendForgotPasswordEmailOTP(ctx context.Context, recipient, fullName, userID string) error {
	return es.sendOTP(ctx, recipient, fullName, userID, "reset", "forgot-password", "Reset Your Password", "Reset Your Password", 5*time.Minute)
}

func (es *EmailService) sendOTP(ctx context.Context, recipient, fullName, userID, purpose, templateName, title, subject string, ttl time.Duration) error {
	if recipient == "" {
		return fmt.Errorf("recipient email is required")
	}
	code, err := GenerateOTP()
	if err != nil {
		return err
	}
	hash := HashOTP(code)
	if err := es.otpRepo.SaveOTP(ctx, userID, purpose, hash, time.Now().Add(ttl)); err != nil {
		return fmt.Errorf("failed to save OTP: %w", err)
	}
	html, err := es.GetEmailTemplate(templateName, map[string]string{"title": title, "message": title, "name": fullName, "otp": code})
	if err != nil {
		return err
	}
	return es.sendEmailResend(ctx, recipient, subject, html)
}

func (es *EmailService) SendGenericNotification(ctx context.Context, recipient, fullName, title, message string) error {
	html, err := es.GetEmailTemplate("generic-notification", map[string]string{"title": title, "message": message, "name": fullName})
	if err != nil {
		return err
	}
	return es.sendEmailResend(ctx, recipient, title, html)
}

func (es *EmailService) SendDisputeLogged(ctx context.Context, recipient, fullName, ticketID, disputeType, description string) error {
	if recipient == "" {
		return fmt.Errorf("recipient email is required")
	}
	html, err := es.GetEmailTemplate("dispute-logged", map[string]string{
		"name":        fullName,
		"ticket_id":   ticketID,
		"type":        disputeType,
		"description": description,
	})
	if err != nil {
		return err
	}
	return es.sendEmailResend(ctx, recipient, "Dispute Logged - "+ticketID, html)
}

func (es *EmailService) SendDeviceVerification(ctx context.Context, recipient, fullName, userID string, info ports.DeviceVerificationInfo) error {
	device := info.DeviceName
	if device == "" {
		device = "Unknown device"
	}
	location := info.Location
	if location == "" {
		location = "Unknown location"
	}
	message := fmt.Sprintf("A new login attempt was detected from %s in %s (IP: %s). Use the code below to verify this device.", device, location, info.IPAddress)
	return es.sendOTP(ctx, recipient, fullName, userID, "device", "device-verification", "New Device Verification", message, 10*time.Minute)
}

func (es *EmailService) sendEmailResend(ctx context.Context, to, subject, html string) error {
	if es.apiKey == "" {
		return fmt.Errorf("resend: api key not configured")
	}
	if es.fromEmail == "" {
		return fmt.Errorf("resend: from email not configured")
	}
	log.Printf("INFO: sending email via Resend to %s, subject %s", to, subject)
	return send(ctx, es.http, es.apiKey, es.fromEmail, to, subject, html)
}
