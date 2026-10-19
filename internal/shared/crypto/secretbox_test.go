package crypto

import "testing"

func testKey() []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = byte(i)
	}
	return k
}

func TestRoundTrip(t *testing.T) {
	box, err := NewAESGCM(testKey())
	if err != nil {
		t.Fatalf("NewAESGCM: %v", err)
	}
	for _, pt := range []string{"", "sk_test_12345", "a-very-long-secret-with-symbols-!@#$%^&*()"} {
		ct, err := box.Encrypt(pt)
		if err != nil {
			t.Fatalf("Encrypt(%q): %v", pt, err)
		}
		got, err := box.Decrypt(ct)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if got != pt {
			t.Errorf("round trip = %q, want %q", got, pt)
		}
	}
}

func TestNonceIsRandom(t *testing.T) {
	box, _ := NewAESGCM(testKey())
	a, _ := box.Encrypt("same")
	b, _ := box.Encrypt("same")
	if a == b {
		t.Fatal("expected distinct ciphertexts due to random nonce")
	}
}

func TestKeyLength(t *testing.T) {
	if _, err := NewAESGCM(make([]byte, 16)); err == nil {
		t.Fatal("expected error for 16-byte key")
	}
}

func TestDecryptRejectsTampered(t *testing.T) {
	box, _ := NewAESGCM(testKey())
	ct, _ := box.Encrypt("secret")
	tampered := []byte(ct)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := box.Decrypt(string(tampered)); err == nil {
		t.Fatal("expected tampered ciphertext to fail")
	}
}
