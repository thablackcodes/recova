package circuitbreaker

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type State string

const (
	StateClosed   State = "closed"
	StateOpen     State = "open"
	StateHalfOpen State = "halfopen"
)

type CircuitBreaker struct {
	mu              sync.RWMutex
	state           State
	failureCount    int
	successCount    int
	lastFailureTime time.Time

	maxFailures        int
	timeout            time.Duration
	halfOpenMaxSuccess int
}

type Option func(*CircuitBreaker)

func WithMaxFailures(n int) Option {
	return func(cb *CircuitBreaker) { cb.maxFailures = n }
}

func WithTimeout(d time.Duration) Option {
	return func(cb *CircuitBreaker) { cb.timeout = d }
}

func WithHalfOpenMaxSuccess(n int) Option {
	return func(cb *CircuitBreaker) { cb.halfOpenMaxSuccess = n }
}

func New(opts ...Option) *CircuitBreaker {
	cb := &CircuitBreaker{
		state:              StateClosed,
		maxFailures:        3,
		timeout:            30 * time.Second,
		halfOpenMaxSuccess: 2,
	}
	for _, opt := range opts {
		opt(cb)
	}
	return cb
}

func (cb *CircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

func (cb *CircuitBreaker) Execute(operation func() error) error {
	if err := cb.allow(); err != nil {
		return err
	}

	err := operation()
	if err != nil {
		if isServerError(err) {
			cb.recordFailure()
		}
		return err
	}

	cb.recordSuccess()
	return nil
}

func (cb *CircuitBreaker) allow() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()

	switch cb.state {
	case StateClosed:
		return nil
	case StateOpen:
		if now.Sub(cb.lastFailureTime) > cb.timeout {
			cb.state = StateHalfOpen
			cb.successCount = 0
			return nil
		}
		return fmt.Errorf("circuit breaker is OPEN: %s unavailable since %s",
			cb.timeout.String(), cb.lastFailureTime.Format(time.RFC3339))
	case StateHalfOpen:
		return nil
	default:
		return fmt.Errorf("unknown circuit breaker state: %s", cb.state)
	}
}

func (cb *CircuitBreaker) recordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		cb.failureCount = 0
	case StateHalfOpen:
		cb.successCount++
		if cb.successCount >= cb.halfOpenMaxSuccess {
			cb.state = StateClosed
			cb.failureCount = 0
			cb.successCount = 0
		}
	}
}

func (cb *CircuitBreaker) recordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.lastFailureTime = time.Now()

	switch cb.state {
	case StateClosed:
		cb.failureCount++
		if cb.failureCount >= cb.maxFailures {
			cb.state = StateOpen
		}
	case StateHalfOpen:
		cb.state = StateOpen
	}
}

func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = StateClosed
	cb.failureCount = 0
	cb.successCount = 0
}

func isServerError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()

	if strings.Contains(msg, "send request") ||
		strings.Contains(msg, "read response body") ||
		strings.Contains(msg, "decode response") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "i/o timeout") ||
		strings.Contains(msg, "context deadline exceeded") ||
		strings.Contains(msg, "EOF") {
		return true
	}

	if strings.Contains(msg, "returned status 5") {
		return true
	}

	return false
}
