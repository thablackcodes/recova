package paystack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"recova/internal/application/ports"
)

const webhookFixture = `{
  "event": "charge.success",
  "data": {
    "id": 302961,
    "reference": "recova_test_ref_1",
    "status": "success",
    "amount": 150025,
    "currency": "NGN",
    "gateway_response": "Successful",
    "customer": { "email": "buyer@example.com", "phone": "08030000000" }
  }
}`

func TestValidSignature(t *testing.T) {
	secret := "sk_test_paystack_secret"
	payload := []byte(webhookFixture)
	sig := Sign(payload, secret)

	if !ValidSignature(payload, sig, secret) {
		t.Fatal("expected signature to be valid")
	}
	if ValidSignature(payload, sig, "wrong-secret") {
		t.Fatal("expected signature to be invalid with wrong secret")
	}
	tampered := append([]byte{}, payload...)
	tampered[0] = ' '
	if ValidSignature(tampered, sig, secret) {
		t.Fatal("expected signature to fail for tampered payload")
	}
	if ValidSignature(payload, "", secret) {
		t.Fatal("empty signature must be invalid")
	}
}

func TestParseWebhook(t *testing.T) {
	c := NewClient("https://api.paystack.co", nil)
	env, err := c.ParseWebhook([]byte(webhookFixture))
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}
	if env.EventID != "charge.success:302961:success" {
		t.Errorf("EventID = %q", env.EventID)
	}
	if env.Status != ports.GwStatusSuccess {
		t.Errorf("Status = %q, want success", env.Status)
	}
	if env.Reference != "recova_test_ref_1" || env.AmountMinor != 150025 {
		t.Errorf("bad reference/amount: %+v", env)
	}
	if env.CustomerEmail != "buyer@example.com" {
		t.Errorf("email = %q", env.CustomerEmail)
	}
}

func TestVerifyTransaction(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sk_test" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": true, "message": "ok",
			"data": map[string]any{
				"id": 302961, "reference": "recova_test_ref_1", "status": "success",
				"amount": 150025, "currency": "NGN",
			},
		})
	}))
	defer srv.Close()

	c := NewClient(srv.URL, nil)
	res, err := c.VerifyTransaction(context.Background(), ports.VerifyRequest{Reference: "recova_test_ref_1", SecretKey: "sk_test"})
	if err != nil {
		t.Fatalf("VerifyTransaction: %v", err)
	}
	if res.Status != ports.GwStatusSuccess || res.AmountMinor != 150025 {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestNormalizeStatus(t *testing.T) {
	cases := map[string]string{
		"success":   ports.GwStatusSuccess,
		"failed":    ports.GwStatusFailed,
		"reversed":  ports.GwStatusReversed,
		"abandoned": ports.GwStatusPending,
		"ongoing":   ports.GwStatusPending,
	}
	for in, want := range cases {
		if got := normalizeStatus(in); got != want {
			t.Errorf("normalizeStatus(%q) = %q, want %q", in, got, want)
		}
	}
}
