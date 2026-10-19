package nomba

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func Sign(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
func ValidSignature(payload []byte, signature, secret string) bool {
	signature = strings.TrimSpace(signature)
	return signature != "" && secret != "" && hmac.Equal([]byte(Sign(payload, secret)), []byte(strings.ToLower(signature)))
}
