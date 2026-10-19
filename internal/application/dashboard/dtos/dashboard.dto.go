package dto

import (
	"time"

	"recova/internal/domain/attempt"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
)

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type TransactionResponse struct {
	ID              string    `json:"id"`
	MerchantID      string    `json:"merchant_id"`
	IdempotencyKey  string    `json:"idempotency_key"`
	AmountMinor     int64     `json:"amount_minor"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	CurrentProvider string    `json:"current_provider,omitempty"`
	CustomerEmail   string    `json:"customer_email,omitempty"`
	CustomerPhone   string    `json:"customer_phone,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type AttemptResponse struct {
	ID                string    `json:"id"`
	TransactionID     string    `json:"transaction_id"`
	AttemptNumber     int       `json:"attempt_number"`
	Provider          string    `json:"provider"`
	ProviderReference string    `json:"provider_reference,omitempty"`
	Status            string    `json:"status"`
	FailureCode       string    `json:"failure_code,omitempty"`
	FailureMessage    string    `json:"failure_message,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type RecoveryJobResponse struct {
	ID            string     `json:"id"`
	TransactionID string     `json:"transaction_id"`
	RecoveryType  string     `json:"recovery_type"`
	ScheduledAt   time.Time  `json:"scheduled_at"`
	AttemptedAt   *time.Time `json:"attempted_at,omitempty"`
	Status        string     `json:"status"`
	AttemptCount  int        `json:"attempt_count"`
	MaxAttempts   int        `json:"max_attempts"`
	LastError     string     `json:"last_error,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

type SummaryResponse struct {
	TotalCount           int64   `json:"total_count"`
	TotalVolumeMinor     int64   `json:"total_volume_minor"`
	Currency             string  `json:"currency"`
	SuccessCount         int64   `json:"success_count"`
	FailedCount          int64   `json:"failed_count"`
	RecoveryCount        int64   `json:"recovery_count"`
	RecoveredVolumeMinor int64   `json:"recovered_volume_minor"`
	RecoveredCount       int64   `json:"recovered_count"`
	SuccessRate          float64 `json:"success_rate"`
}

type TransactionDetailResponse struct {
	Transaction TransactionResponse `json:"transaction"`
	Attempts    []AttemptResponse   `json:"attempts"`
}

type ListResponse struct {
	Data    any  `json:"data"`
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	Page    int  `json:"page"`
	HasMore bool `json:"has_more"`
}

type HealthResponse struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func FromTransaction(t *transaction.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:              t.ID,
		MerchantID:      t.MerchantID,
		IdempotencyKey:  t.IdempotencyKey,
		AmountMinor:     t.Amount.AmountMinor(),
		Currency:        string(t.Amount.Currency()),
		Status:          string(t.Status),
		CurrentProvider: t.CurrentProvider,
		CustomerEmail:   t.CustomerEmail,
		CustomerPhone:   t.CustomerPhone,
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
}

func FromAttempt(a *attempt.Attempt) AttemptResponse {
	return AttemptResponse{
		ID:                a.ID,
		TransactionID:     a.TransactionID,
		AttemptNumber:     a.AttemptNumber,
		Provider:          a.Provider,
		ProviderReference: a.ProviderReference,
		Status:            string(a.Status),
		FailureCode:       a.FailureCode,
		FailureMessage:    a.FailureMessage,
		CreatedAt:         a.CreatedAt,
	}
}

func FromRecoveryJob(j *recovery.Job) RecoveryJobResponse {
	return RecoveryJobResponse{
		ID:            j.ID,
		TransactionID: j.TransactionID,
		RecoveryType:  string(j.Type),
		ScheduledAt:   j.ScheduledAt,
		AttemptedAt:   j.AttemptedAt,
		Status:        string(j.Status),
		AttemptCount:  j.AttemptCount,
		MaxAttempts:   j.MaxAttempts,
		LastError:     j.LastError,
		CreatedAt:     j.CreatedAt,
	}
}

func FromSummary(s transaction.Summary) SummaryResponse {
	rate := 0.0
	if s.TotalCount > 0 {
		rate = float64(s.SuccessCount) / float64(s.TotalCount)
	}
	return SummaryResponse{
		TotalCount:           s.TotalCount,
		TotalVolumeMinor:     s.TotalVolumeMinor,
		Currency:             "NGN",
		SuccessCount:         s.SuccessCount,
		FailedCount:          s.FailedCount,
		RecoveryCount:        s.RecoveryCount,
		RecoveredVolumeMinor: s.RecoveredVolumeMinor,
		RecoveredCount:       s.RecoveredCount,
		SuccessRate:          rate,
	}
}
