package safehaven

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

func Sign(payload []byte, secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	_, _ = m.Write(payload)
	return hex.EncodeToString(m.Sum(nil))
}

func ValidSignature(payload []byte, sig, secret string) bool {
	sig = strings.TrimSpace(sig)
	secret = strings.TrimSpace(secret)
	if sig == "" || secret == "" {
		return false
	}
	if len(payload) > 0 && hmac.Equal([]byte(Sign(payload, secret)), []byte(strings.ToLower(sig))) {
		return true
	}
	return subtle.ConstantTimeCompare([]byte(sig), []byte(secret)) == 1
}
