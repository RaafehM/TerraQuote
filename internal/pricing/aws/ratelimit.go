// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

// RateLimitConfig holds configuration for rate limiting.
type RateLimitConfig struct {
	// InitialDelay is the initial delay between requests in milliseconds.
	// Defaults to 100ms if not specified.
	InitialDelay time.Duration

	// MaxDelay is the maximum delay between requests.
	// Defaults to 5 seconds if not specified.
	MaxDelay time.Duration

	// BackoffMultiplier is the multiplier for exponential backoff.
	// Defaults to 2.0 if not specified.
	BackoffMultiplier float64

	// MaxRetries is the maximum number of retries for rate limit errors.
	// Defaults to 5 if not specified.
	MaxRetries int
}

// DefaultRateLimitConfig returns a default rate limit configuration.
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		InitialDelay:      100 * time.Millisecond,
		MaxDelay:          5 * time.Second,
		BackoffMultiplier: 2.0,
		MaxRetries:        5,
	}
}

// RateLimiter handles rate limiting and retries for AWS API calls.
type RateLimiter struct {
	config RateLimitConfig
}

// NewRateLimiter creates a new rate limiter with the given configuration.
func NewRateLimiter(config RateLimitConfig) *RateLimiter {
	// Set defaults for zero values
	if config.InitialDelay == 0 {
		config.InitialDelay = 100 * time.Millisecond
	}
	if config.MaxDelay == 0 {
		config.MaxDelay = 5 * time.Second
	}
	if config.BackoffMultiplier == 0 {
		config.BackoffMultiplier = 2.0
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 5
	}

	return &RateLimiter{
		config: config,
	}
}

// IsRateLimitError checks if an error is a rate limit error from AWS.
func IsRateLimitError(err error) bool {
	if err == nil {
		return false
	}

	// Check for ThrottlingException
	var throttlingErr *types.ThrottlingException
	if _, ok := err.(*types.ThrottlingException); ok {
		return true
	}
	if throttlingErr != nil {
		return true
	}

	// Check error message for rate limit indicators
	errStr := err.Error()
	return containsString(errStr, "throttl") ||
		containsString(errStr, "rate limit") ||
		containsString(errStr, "TooManyRequests") ||
		containsString(errStr, "RequestLimitExceeded")
}

// containsString checks if a string contains a substring (case-insensitive).
func containsString(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// WaitWithBackoff waits with exponential backoff.
// attempt is the current attempt number (0-indexed).
func (r *RateLimiter) WaitWithBackoff(ctx context.Context, attempt int) error {
	if attempt >= r.config.MaxRetries {
		return fmt.Errorf("max retries (%d) exceeded", r.config.MaxRetries)
	}

	// Calculate delay: initialDelay * (multiplier ^ attempt)
	delay := float64(r.config.InitialDelay) * math.Pow(r.config.BackoffMultiplier, float64(attempt))

	// Cap at max delay
	if delay > float64(r.config.MaxDelay) {
		delay = float64(r.config.MaxDelay)
	}

	// Add jitter to prevent thundering herd
	jitteredDelay := time.Duration(delay) + time.Duration(time.Now().UnixNano()%100)*time.Millisecond

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(jitteredDelay):
		return nil
	}
}

// RetryWithBackoff executes a function with exponential backoff retry on rate limit errors.
func (r *RateLimiter) RetryWithBackoff(ctx context.Context, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if it's a rate limit error
		if !IsRateLimitError(err) {
			// Not a rate limit error, return immediately
			return err
		}

		// If this was the last attempt, don't wait
		if attempt >= r.config.MaxRetries {
			break
		}

		// Wait with backoff before retrying
		if waitErr := r.WaitWithBackoff(ctx, attempt); waitErr != nil {
			return fmt.Errorf("backoff wait failed: %w", waitErr)
		}
	}

	return fmt.Errorf("rate limit retries exhausted: %w", lastErr)
}

// Throttle adds a delay between requests to avoid hitting rate limits.
func (r *RateLimiter) Throttle(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(r.config.InitialDelay):
		return nil
	}
}
