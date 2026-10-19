package dtos

import "time"

type RegisterRequest struct {
	Payments []ExpectedPaymentItem `json:"payments" binding:"required,dive"`
}

type ExpectedPaymentItem struct {
	Provider    string     `json:"provider"`
	Reference   string     `json:"reference" binding:"required"`
	Direction   string     `json:"direction"`
	AmountMinor int64      `json:"amount_minor"`
	Currency    string     `json:"currency"`
	ExpectedBy  *time.Time `json:"expected_by"`
	Detail      string     `json:"detail"`
}
