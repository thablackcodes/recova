package monnify

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"recova/internal/application/ports"
)

func Sign(payload []byte, secret string) string {
	mac := hmac.New(sha512.New, []byte(secret))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func ValidSignature(payload []byte, signature, secret string) bool {
	if len(payload) == 0 || strings.TrimSpace(signature) == "" || strings.TrimSpace(secret) == "" {
		return false
	}
	provided, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return false
	}
	expected, _ := hex.DecodeString(Sign(payload, secret))
	return hmac.Equal(expected, provided)
}

func parseWebhook(payload []byte) (*ports.WebhookEnvelope, error) {
	var body webhookPayload
	if err := json.Unmarshal(payload, &body); err != nil {
		return nil, fmt.Errorf("monnify: parse webhook: %w", err)
	}
	event := strings.ToUpper(strings.TrimSpace(body.EventType))
	d := body.EventData
	reference := first(d.TransactionReference, d.PaymentReference, d.RefundReference, d.MandateReference, d.Reference)
	amount := firstNumber(d.AmountPaid, d.SettlementAmount, d.RefundAmount, d.TotalPayable, d.Amount)
	statusText := first(d.PaymentStatus, d.RefundStatus, d.Status, event)
	eventID := ""
	if reference != "" {
		eventID = event + ":" + reference
	}
	return &ports.WebhookEnvelope{
		EventID:   eventID,
		EventType: event, Reference: reference,
		ProviderTransactionID: first(d.TransactionReference, d.PaymentReference, d.RefundReference),
		Status:                normalizeStatus(statusText), Direction: classifyDirection(event, first(d.Direction, d.TransactionType, d.Type)),
		AmountMinor: toMinor(amount), FeeMinor: toMinor(numberFloat(d.Fee)),
		Currency: first(d.Currency, d.CurrencyCode), CustomerEmail: d.Customer.Email,
		CustomerPhone: d.Customer.MobileNumber, Raw: payload,
	}, nil
}

func classifyDirection(event, bodyType string) string {
	v := strings.ToUpper(event + " " + bodyType)
	switch {
	case strings.Contains(v, "DEBIT"), strings.Contains(v, "DISBURSEMENT"), strings.Contains(v, "REFUND"), strings.Contains(v, "OUTWARD"):
		return "debit"
	case strings.Contains(v, "CREDIT"), strings.Contains(v, "COLLECTION"), strings.Contains(v, "TRANSACTION"), strings.Contains(v, "OFFLINE_PAYMENT"), strings.Contains(v, "INWARD"):
		return "credit"
	default:
		return "unknown"
	}
}

func normalizeStatus(v string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	switch {
	case strings.Contains(v, "REVERSED"), strings.Contains(v, "REVERSAL"):
		return ports.GwStatusReversed
	case strings.Contains(v, "REFUND") && (strings.Contains(v, "SUCCESS") || strings.Contains(v, "COMPLETED")):
		return ports.GwStatusRefunded
	case strings.Contains(v, "SUCCESS"), v == "PAID", strings.Contains(v, "COMPLETED"), v == "SETTLED":
		return ports.GwStatusSuccess
	case strings.Contains(v, "FAILED"), strings.Contains(v, "REJECTED"):
		return ports.GwStatusFailed
	default:
		return ports.GwStatusPending
	}
}

func firstNumber(values ...json.Number) float64 {
	for _, value := range values {
		if number := numberFloat(value); number != 0 {
			return number
		}
	}
	return 0
}
func numberFloat(value json.Number) float64 { n, _ := value.Float64(); return n }
func toMinor(value float64) int64           { return int64(value*100 + 0.5) }
func first(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
