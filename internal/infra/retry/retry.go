package retry

import (
	"math"
	"time"
)

type Config struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Factor       float64
}

var DefaultConfig = Config{
	MaxAttempts:  3,
	InitialDelay: 500 * time.Millisecond,
	MaxDelay:     10 * time.Second,
	Factor:       2.0,
}

type Option func(*Config)

func WithMaxAttempts(n int) Option {
	return func(c *Config) { c.MaxAttempts = n }
}

func WithInitialDelay(d time.Duration) Option {
	return func(c *Config) { c.InitialDelay = d }
}

func WithMaxDelay(d time.Duration) Option {
	return func(c *Config) { c.MaxDelay = d }
}

func WithFactor(f float64) Option {
	return func(c *Config) { c.Factor = f }
}

func Do(operation func() error) error {
	return DoWithConfig(operation, DefaultConfig)
}

func DoWithConfig(operation func() error, cfg Config) error {
	var err error

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		if attempt > 0 {
			delay := backoff(attempt, cfg)
			time.Sleep(delay)
		}

		err = operation()
		if err == nil {
			return nil
		}

		if !isRetryable(err) {
			return err
		}
	}

	return err
}

func backoff(attempt int, cfg Config) time.Duration {
	delay := float64(cfg.InitialDelay) * math.Pow(cfg.Factor, float64(attempt-1))
	if delay > float64(cfg.MaxDelay) {
		delay = float64(cfg.MaxDelay)
	}
	return time.Duration(delay)
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()

	if containsAny(msg, []string{
		"send request",
		"read response body",
		"decode response",
		"connection refused",
		"no such host",
		"i/o timeout",
		"context deadline exceeded",
		"EOF",
	}) {
		return true
	}

	if containsAny(msg, []string{"returned status 5"}) {
		return true
	}

	return false
}

func containsAny(s string, substrs []string) bool {
	for _, sub := range substrs {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
	}
	return false
}
