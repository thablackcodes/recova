package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadWithEnv(t *testing.T) {
	t.Setenv("RECOVA_DATABASE_URL", "postgres://localhost:5432/recova")
	t.Setenv("RECOVA_ENCRYPTION_KEY", strings.Repeat("ab", 32))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Env != "development" {
		t.Errorf("Env = %q, want development", cfg.Env)
	}
	if cfg.HTTP.Port != 8080 {
		t.Errorf("HTTP.Port = %d, want 8080", cfg.HTTP.Port)
	}
	if cfg.HTTP.MaxBodyBytes != 1<<20 {
		t.Errorf("HTTP.MaxBodyBytes = %d, want %d", cfg.HTTP.MaxBodyBytes, 1<<20)
	}
	if cfg.Log.Level != "info" {
		t.Errorf("Log.Level = %q, want info", cfg.Log.Level)
	}
	if cfg.Worker.ReconcileInterval != 60*time.Second {
		t.Errorf("ReconcileInterval = %s, want 60s", cfg.Worker.ReconcileInterval)
	}
	if cfg.Paystack.BaseURL != "https://api.paystack.co" {
		t.Errorf("Paystack.BaseURL = %q", cfg.Paystack.BaseURL)
	}
	if len(cfg.EncryptionKey) != 32 {
		t.Errorf("EncryptionKey length = %d, want 32", len(cfg.EncryptionKey))
	}
}

func TestLoadRejectsMissingRequired(t *testing.T) {
	t.Setenv("RECOVA_DATABASE_URL", "")
	t.Setenv("RECOVA_ENCRYPTION_KEY", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when required variables are missing")
	}
}

func TestLoadRejectsBadKey(t *testing.T) {
	t.Setenv("RECOVA_DATABASE_URL", "postgres://localhost:5432/recova")
	t.Setenv("RECOVA_ENCRYPTION_KEY", "not-hex")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-hex encryption key")
	}
}
