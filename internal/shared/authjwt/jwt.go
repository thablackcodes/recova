package authjwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Manager struct {
	AccessSecret, RefreshSecret string
	AccessTTL, RefreshTTL       time.Duration
}
type Claims struct {
	MerchantID string
	Kind       string
	ExpiresAt  time.Time
}

func (m Manager) IssueAccess(id string) (string, error) {
	return m.issue(id, "access", m.AccessSecret, m.AccessTTL)
}
func (m Manager) IssueRefresh(id string) (string, error) {
	return m.issue(id, "refresh", m.RefreshSecret, m.RefreshTTL)
}
func (m Manager) issue(id, kind, secret string, ttl time.Duration) (string, error) {
	if secret == "" {
		return "", fmt.Errorf("JWT %s secret is not configured", kind)
	}
	now := time.Now()
	h := enc(map[string]string{"alg": "HS256", "typ": "JWT"})
	p := enc(map[string]any{"sub": id, "kind": kind, "iat": now.Unix(), "exp": now.Add(ttl).Unix()})
	return h + "." + p + "." + sign(h+"."+p, secret), nil
}
func (m Manager) ParseAccess(token string) (Claims, error) {
	return m.parse(token, "access", m.AccessSecret)
}
func (m Manager) ParseRefresh(token string) (Claims, error) {
	return m.parse(token, "refresh", m.RefreshSecret)
}
func (m Manager) parse(token, kind, secret string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, fmt.Errorf("invalid token")
	}
	if !hmac.Equal([]byte(parts[2]), []byte(sign(parts[0]+"."+parts[1], secret))) {
		return Claims{}, fmt.Errorf("invalid token signature")
	}
	var p struct {
		Sub, Kind string
		Exp       int64
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, err
	}
	if err = json.Unmarshal(raw, &p); err != nil || p.Sub == "" || p.Kind != kind || time.Now().After(time.Unix(p.Exp, 0)) {
		return Claims{}, fmt.Errorf("invalid or expired token")
	}
	return Claims{MerchantID: p.Sub, Kind: p.Kind, ExpiresAt: time.Unix(p.Exp, 0)}, nil
}
func Hash(token string) string { h := sha256.Sum256([]byte(token)); return fmt.Sprintf("%x", h[:]) }
func enc(v any) string         { b, _ := json.Marshal(v); return base64.RawURLEncoding.EncodeToString(b) }
func sign(v, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	_, _ = h.Write([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
