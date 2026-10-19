package monnify

import (
	"strings"
	"testing"
)

func TestMonnifyWebhookSignatureRequiresSignatureAndSecret(t *testing.T) {
	body := []byte(`{"eventType":"SUCCESSFUL_TRANSACTION"}`)
	signature := Sign(body, "test-secret")
	if !ValidSignature(body, signature, "test-secret") {
		t.Fatal("valid signature was rejected")
	}
	if ValidSignature(body, "", "test-secret") {
		t.Fatal("missing signature was accepted")
	}
	if ValidSignature(body, signature, "") {
		t.Fatal("missing secret was accepted")
	}
	if ValidSignature(body, strings.Repeat("0", len(signature)), "test-secret") {
		t.Fatal("invalid signature was accepted")
	}
}

func TestParseWebhookNormalizesCreditAndDebitEvents(t *testing.T) {
	tests := []struct{ name, eventType, kind, direction string }{
		{"collection", "SUCCESSFUL_TRANSACTION", "", "credit"},
		{"disbursement", "SUCCESSFUL_DISBURSEMENT", "", "debit"},
		{"wallet debit", "WALLET_ACTIVITY", "DEBIT", "debit"},
		{"wallet credit", "WALLET_ACTIVITY", "CREDIT", "credit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := `{"eventType":"` + tt.eventType + `","eventData":{"paymentReference":"pay-123","transactionReference":"txn-456","amountPaid":120.5,"currency":"NGN","paymentStatus":"PAID","type":"` + tt.kind + `"}}`
			env, err := parseWebhook([]byte(body))
			if err != nil {
				t.Fatal(err)
			}
			if env.Direction != tt.direction {
				t.Fatalf("direction=%q want %q", env.Direction, tt.direction)
			}
			if env.AmountMinor != 12050 {
				t.Fatalf("amount_minor=%d want 12050", env.AmountMinor)
			}
			if env.Reference != "txn-456" && env.Reference != "pay-123" {
				t.Fatalf("unexpected reference %q", env.Reference)
			}
		})
	}
}
