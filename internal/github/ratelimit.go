// Package github provides GitHub API integration for posting PR comments.
package github

import (
	"context"
	"fmt"
	"math"
	"time"
)

// RetryConfig holds configuration for retry logic.
type RetryConfig struct {
	// MaxRetries is the maximum number of retries.
	MaxRetries int

	// InitialBackoff is the initial backoff duration.
	InitialBackoff time.Duration

	// MaxBackoff is the maximum backoff duration.
	MaxBackoff time.Duration

	// Multiplier is the backoff multiplier (exponential backoff).
	Multiplier float64
}

// DefaultRetryConfig returns the default retry configuration.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:     3,
		InitialBackoff: 1 * time.Second,
		MaxBackoff:     30 * time.Second,
		Multiplier:     2.0,
	}
}

// RetryFunc is a function that can be retried.
type RetryFunc func(ctx context.Context) error

// RetryWithBackoff retries a function with exponential backoff.
// It handles rate limit errors and other transient errors.
//
// The function will be retried up to MaxRetries times. If the error is a rate limit error,
// it will wait until the rate limit resets before retrying.
func RetryWithBackoff(ctx context.Context, config RetryConfig, fn RetryFunc) error {
	var lastErr error

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Execute the function.
		err := fn(ctx)
		if err == nil {
			return nil
		}

		lastErr = err

		// If this is the last attempt, don't retry.
		if attempt >= config.MaxRetries {
			break
		}

		// Check if it's a rate limit error.
		if IsRateLimitError(err) {
			rateLimitInfo := GetRateLimitInfo(err)
			if rateLimitInfo != nil && rateLimitInfo.Reset > 0 {
				// Wait until rate limit resets.
				resetTime := time.Unix(rateLimitInfo.Reset, 0)
				waitDuration := time.Until(resetTime)
				if waitDuration > 0 {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(waitDuration):
						// Rate limit reset, retry immediately.
						continue
					}
				}
			}
		}

		// Calculate backoff duration.
		backoffDuration := calculateBackoff(config, attempt)

		// Wait before retrying.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoffDuration):
			// Continue to next retry.
		}
	}

	return fmt.Errorf("retry failed after %d attempts: %w", config.MaxRetries+1, lastErr)
}

// calculateBackoff calculates the backoff duration for a given attempt.
func calculateBackoff(config RetryConfig, attempt int) time.Duration {
	// Exponential backoff: initial * (multiplier ^ attempt)
	backoff := float64(config.InitialBackoff) * math.Pow(config.Multiplier, float64(attempt))

	// Cap at max backoff.
	if backoff > float64(config.MaxBackoff) {
		backoff = float64(config.MaxBackoff)
	}

	return time.Duration(backoff)
}
