package flutterwave

import (
	"testing"

	"recova/internal/application/ports"
)

const webhookFixture = `{
  "event": "charge.completed",
  "data": {
    "id": 12345,
    "tx_ref": "recova_flw_ref_1",
    "flw_ref": "FLW-MOCK-123",
    "status": "successful",
    "amount": 1500.25,
    "currency": "NGN",
    "processor_response": "Approved",
    "customer": { "email": "buyer@example.com", "phonenumber": "08030000000" }
  }
}`

func TestValidSignature(t *testing.T) {
	secret := "flw_verif_hash"
	if !ValidSignature(secret, secret) {
		t.Fatal("expected matching verif-hash to be valid")
	}
	if ValidSignature("nope", secret) {
		t.Fatal("expected mismatched verif-hash to be invalid")
	}
	if ValidSignature("", secret) || ValidSignature(secret, "") {
		t.Fatal("empty values must be invalid")
	}
}

func TestParseWebhook(t *testing.T) {
	c := NewClient("https://api.flutterwave.com/v3", nil)
	env, err := c.ParseWebhook([]byte(webhookFixture))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if env.Status != ports.GwStatusSuccess {
		t.Errorf("Status = %q, want success", env.Status)
	}
	if env.Reference != "recova_flw_ref_1" {
		t.Errorf("Reference = %q", env.Reference)
	}
	if env.AmountMinor != 150025 {
		t.Errorf("AmountMinor = %d, want 150025", env.AmountMinor)
	}
	if env.ProviderTransactionID != "FLW-MOCK-123" {
		t.Errorf("ProviderTransactionID = %q", env.ProviderTransactionID)
	}
}

func TestFromMinor(t *testing.T) {
	cases := map[int64]string{
		0:      "0.00",
		1:      "0.01",
		100:    "1.00",
		150025: "1500.25",
		-210:   "-2.10",
	}
	for in, want := range cases {
		if got := fromMinor(in); got != want {
			t.Errorf("fromMinor(%d) = %q, want %q", in, got, want)
		}
	}
}
