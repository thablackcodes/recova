package config

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Env         string `envconfig:"RECOVA_ENV" default:"development"`
	DatabaseURL string `envconfig:"RECOVA_DATABASE_URL" required:"true"`

	EncryptionKeyHex string `envconfig:"RECOVA_ENCRYPTION_KEY" required:"true"`
	EncryptionKey    []byte `envconfig:"-"`

	CheckoutBaseURL string `envconfig:"RECOVA_CHECKOUT_BASE_URL"`

	Log       LogConfig       `envconfig:"RECOVA_LOG"`
	Retention RetentionConfig `envconfig:"RECOVA_RETENTION"`
	HTTP      HTTPConfig      `envconfig:"RECOVA_HTTP"`
	Worker    WorkerConfig    `envconfig:"RECOVA_WORKER"`

	Paystack    GatewayConfig  `envconfig:"RECOVA_PAYSTACK"`
	Flutterwave GatewayConfig  `envconfig:"RECOVA_FLUTTERWAVE"`
	Korapay     GatewayConfig  `envconfig:"RECOVA_KORAPAY"`
	Nomba       GatewayConfig  `envconfig:"RECOVA_NOMBA"`
	SafeHaven   GatewayConfig  `envconfig:"RECOVA_SAFEHAVEN"`
	Monnify     GatewayConfig  `envconfig:"RECOVA_MONNIFY"`
	Termii      TermiiConfig   `envconfig:"RECOVA_TERMII"`
	WhatsApp    WhatsAppConfig `envconfig:"RECOVA_WHATSAPP"`
	Resend      ResendConfig   `envconfig:"RESEND"`
	Auth        AuthConfig     `envconfig:"RECOVA_AUTH"`
}

var AppConfig Config

type RetentionConfig struct {
	DeliveryDays int `envconfig:"DELIVERY_DAYS" default:"30"`
	PayloadDays  int `envconfig:"PAYLOAD_DAYS" default:"90"`
	IncidentDays int `envconfig:"INCIDENT_DAYS" default:"180"`
}

type HTTPConfig struct {
	Port            int           `envconfig:"PORT" default:"8080"`
	ReadTimeout     time.Duration `envconfig:"READ_TIMEOUT" default:"15s"`
	WriteTimeout    time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
	IdleTimeout     time.Duration `envconfig:"IDLE_TIMEOUT" default:"60s"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"20s"`
	MaxBodyBytes    int64         `envconfig:"MAX_BODY_BYTES" default:"1048576"`
	RateLimitPerSec int           `envconfig:"RATE_LIMIT_PER_SEC" default:"100"`
}

type LogConfig struct {
	Level string `envconfig:"LEVEL" default:"info"`
}

type GatewayConfig struct {
	BaseURL   string `envconfig:"BASE_URL"`
	SecretKey string `envconfig:"SECRET_KEY"`
}

type TermiiConfig struct {
	BaseURL string `envconfig:"BASE_URL" default:"https://api.ng.termii.com"`
	APIKey  string `envconfig:"API_KEY"`
	Sender  string `envconfig:"SENDER" default:"Recova"`
}

type WhatsAppConfig struct {
	BaseURL string `envconfig:"BASE_URL" default:"https://graph.facebook.com/v20.0"`
	APIKey  string `envconfig:"API_KEY"`
}

type ResendConfig struct {
	APIKey    string `envconfig:"API_KEY"`
	FromEmail string `envconfig:"FROM_EMAIL"`
}

type AuthConfig struct {
	AccessSecret  string        `envconfig:"ACCESS_SECRET"`
	RefreshSecret string        `envconfig:"REFRESH_SECRET"`
	AccessTTL     time.Duration `envconfig:"ACCESS_TTL" default:"15m"`
	RefreshTTL    time.Duration `envconfig:"REFRESH_TTL" default:"720h"`
}

type WorkerConfig struct {
	ReconcileInterval   time.Duration `envconfig:"RECONCILE_INTERVAL" default:"60s"`
	ReconcileBatch      int           `envconfig:"RECONCILE_BATCH" default:"100"`
	RecoveryInterval    time.Duration `envconfig:"RECOVERY_INTERVAL" default:"30s"`
	RecoveryBatch       int           `envconfig:"RECOVERY_BATCH" default:"50"`
	OutboxInterval      time.Duration `envconfig:"OUTBOX_INTERVAL" default:"10s"`
	OutboxBatch         int           `envconfig:"OUTBOX_BATCH" default:"100"`
	PendingAgeThreshold time.Duration `envconfig:"PENDING_AGE_THRESHOLD" default:"2m"`
}

func (c *Config) IsProduction() bool { return c.Env == "production" }

func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}

	key, err := hex.DecodeString(strings.TrimSpace(cfg.EncryptionKeyHex))
	if err != nil {
		return nil, fmt.Errorf("config: RECOVA_ENCRYPTION_KEY must be hex: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("config: RECOVA_ENCRYPTION_KEY must decode to 32 bytes, got %d", len(key))
	}
	cfg.EncryptionKey = key

	if cfg.Paystack.BaseURL == "" {
		cfg.Paystack.BaseURL = "https://api.paystack.co"
	}
	if cfg.Flutterwave.BaseURL == "" {
		cfg.Flutterwave.BaseURL = "https://api.flutterwave.com/v3"
	}
	if cfg.Korapay.BaseURL == "" {
		cfg.Korapay.BaseURL = "https://api.korapay.com"
	}
	if cfg.Nomba.BaseURL == "" {
		cfg.Nomba.BaseURL = "https://sandbox.nomba.com"
	}
	if cfg.SafeHaven.BaseURL == "" {
		cfg.SafeHaven.BaseURL = "https://api.sandbox.safehavenmfb.com"
	}
	if cfg.Monnify.BaseURL == "" {
		cfg.Monnify.BaseURL = "https://sandbox.monnify.com"
	}
	AppConfig = cfg

	return &cfg, nil
}
