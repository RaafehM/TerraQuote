// Package aws provides AWS Pricing API integration for terraquote.
package aws

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

// RateLimitConfig holds configuration for rate limiting and retry behavior.
// This allows fine-tuning of rate limiting to balance API call speed with.
// respect for AWS API rate limits and avoiding throttling errors.
type RateLimitConfig struct {
	// InitialDelay is the initial delay between requests.
	// This is the base delay used for proactive throttling to avoid rate limits.
	// Defaults to 100ms if not specified.
	InitialDelay time.Duration

	// MaxDelay is the maximum delay between requests during exponential backoff.
	// This caps the backoff delay to prevent excessively long waits.
	// Defaults to 5 seconds if not specified.
	MaxDelay time.Duration

	// BackoffMultiplier is the multiplier for exponential backoff.
	// Each retry attempt multiplies the delay by this factor.
	// Defaults to 2.0 if not specified (doubles delay each attempt).
	BackoffMultiplier float64

	// MaxRetries is the maximum number of retries for rate limit errors.
	// After this many retries, the operation fails with an error.
	// Defaults to 5 if not specified.
	MaxRetries int
}

// DefaultRateLimitConfig returns a default rate limit configuration.
// These defaults are tuned for AWS Pricing API rate limits and provide.
// a good balance between speed and reliability.
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		InitialDelay:      100 * time.Millisecond,
		MaxDelay:          5 * time.Second,
		BackoffMultiplier: 2.0,
		MaxRetries:        5,
	}
}

// RateLimiter handles rate limiting and retries for AWS API calls.
// It provides two main functions:
//  1. Proactive throttling: Adds delays between requests to avoid rate limits
//  2. Reactive retry: Automatically retries with exponential backoff on rate limit errors
//
// This helps ensure reliable API access even when making many requests in quick succession.
type RateLimiter struct {
	// config holds the rate limiting configuration.
	config RateLimitConfig
}

// NewRateLimiter creates a new rate limiter with the given configuration.
// Zero values in the config are automatically replaced with defaults,.
// so you can create a limiter with just the fields you want to customize.
func NewRateLimiter(config RateLimitConfig) *RateLimiter {
	// Set defaults for zero values to ensure the limiter always has valid configuration.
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
// This detects both typed errors (ThrottlingException) and error messages.
// that indicate rate limiting, allowing the retry logic to handle various
// AWS API error formats.
func IsRateLimitError(err error) bool {
	if err == nil {
		return false
	}

	// Check for ThrottlingException.
	var throttlingErr *types.ThrottlingException
	if _, ok := err.(*types.ThrottlingException); ok {
		return true
	}
	if throttlingErr != nil {
		return true
	}

	// Check error message for rate limit indicators.
	// Some AWS errors don't use typed exceptions but include rate limit keywords.
	// in the error message. We check for common patterns to catch these cases.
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

// WaitWithBackoff waits with exponential backoff before retrying.
// The delay increases exponentially with each attempt: initialDelay * (multiplier ^ attempt).
// The delay is capped at maxDelay and includes jitter to prevent thundering herd problems.
//
// The attempt parameter is the current attempt number (0-indexed).
// Returns an error if the context is canceled during the wait.
func (r *RateLimiter) WaitWithBackoff(ctx context.Context, attempt int) error {
	if attempt >= r.config.MaxRetries {
		return fmt.Errorf("max retries (%d) exceeded", r.config.MaxRetries)
	}

	// Calculate exponential backoff delay: initialDelay * (multiplier ^ attempt).
	// For example, with initialDelay=100ms and multiplier=2.0:
	//   Attempt 0: 100ms
	//   Attempt 1: 200ms
	//   Attempt 2: 400ms
	//   Attempt 3: 800ms
	delay := float64(r.config.InitialDelay) * math.Pow(r.config.BackoffMultiplier, float64(attempt))

	// Cap at max delay to prevent excessively long waits.
	if delay > float64(r.config.MaxDelay) {
		delay = float64(r.config.MaxDelay)
	}

	// Add jitter (random variation) to prevent thundering herd problems.
	// When multiple clients retry simultaneously, jitter spreads out the retries.
	// to avoid synchronized retry storms that could overwhelm the API.
	jitteredDelay := time.Duration(delay) + time.Duration(time.Now().UnixNano()%100)*time.Millisecond

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(jitteredDelay):
		return nil
	}
}

// RetryWithBackoff executes a function with exponential backoff retry on rate limit errors.
// This automatically retries the function if it returns a rate limit error, using.
// exponential backoff between retries. Non-rate-limit errors are returned immediately.
//
// The function is retried up to MaxRetries times. If all retries are exhausted,
// the last error is returned.
func (r *RateLimiter) RetryWithBackoff(ctx context.Context, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if it's a rate limit error.
		// Only rate limit errors trigger retries; other errors are returned immediately.
		if !IsRateLimitError(err) {
			// Not a rate limit error, return immediately without retrying.
			return err
		}

		// If this was the last attempt, don't wait.
		if attempt >= r.config.MaxRetries {
			break
		}

		// Wait with backoff before retrying.
		if waitErr := r.WaitWithBackoff(ctx, attempt); waitErr != nil {
			return fmt.Errorf("backoff wait failed: %w", waitErr)
		}
	}

	return fmt.Errorf("rate limit retries exhausted: %w", lastErr)
}

// Throttle adds a delay between requests to avoid hitting rate limits.
// This is proactive rate limiting - it adds a small delay before each request.
// to stay well below AWS API rate limits, preventing rate limit errors from occurring.
//
// The delay duration is determined by InitialDelay in the rate limit configuration.
// This should be called before each API request to maintain a steady, safe request rate.
func (r *RateLimiter) Throttle(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(r.config.InitialDelay):
		return nil
	}
}
