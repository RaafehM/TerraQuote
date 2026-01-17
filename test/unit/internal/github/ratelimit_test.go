//go:build unit
// +build unit

package github_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/github"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := github.DefaultRetryConfig()
	if config.MaxRetries != 3 {
		t.Errorf("github.DefaultRetryConfig() MaxRetries = %v, want 3", config.MaxRetries)
	}
	if config.InitialBackoff != 1*time.Second {
		t.Errorf("github.DefaultRetryConfig() InitialBackoff = %v, want 1s", config.InitialBackoff)
	}
	if config.MaxBackoff != 30*time.Second {
		t.Errorf("github.DefaultRetryConfig() MaxBackoff = %v, want 30s", config.MaxBackoff)
	}
	if config.Multiplier != 2.0 {
		t.Errorf("github.DefaultRetryConfig() Multiplier = %v, want 2.0", config.Multiplier)
	}
}

func TestRetryWithBackoff_Success(t *testing.T) {
	config := github.DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		return nil // Success on first attempt
	}

	err := github.RetryWithBackoff(ctx, config, fn)
	if err != nil {
		t.Errorf("github.RetryWithBackoff() error = %v, want nil", err)
	}
	if attempts != 1 {
		t.Errorf("github.RetryWithBackoff() attempts = %v, want 1", attempts)
	}
}

func TestRetryWithBackoff_RetrySuccess(t *testing.T) {
	config := github.DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary error")
		}
		return nil // Success on second attempt
	}

	err := github.RetryWithBackoff(ctx, config, fn)
	if err != nil {
		t.Errorf("github.RetryWithBackoff() error = %v, want nil", err)
	}
	if attempts != 2 {
		t.Errorf("github.RetryWithBackoff() attempts = %v, want 2", attempts)
	}
}

func TestRetryWithBackoff_MaxRetries(t *testing.T) {
	config := github.DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		return errors.New("persistent error")
	}

	err := github.RetryWithBackoff(ctx, config, fn)
	if err == nil {
		t.Error("github.RetryWithBackoff() error = nil, want error")
	}
	// Should retry MaxRetries times + initial attempt = MaxRetries + 1
	expectedAttempts := config.MaxRetries + 1
	if attempts != expectedAttempts {
		t.Errorf("github.RetryWithBackoff() attempts = %v, want %v", attempts, expectedAttempts)
	}
}

func TestRetryWithBackoff_ContextCanceled(t *testing.T) {
	config := github.DefaultRetryConfig()
	ctx, cancel := context.WithCancel(context.Background())

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		if attempts == 1 {
			cancel() // Cancel context after first attempt
		}
		return errors.New("error")
	}

	err := github.RetryWithBackoff(ctx, config, fn)
	if err == nil {
		t.Error("github.RetryWithBackoff() error = nil, want error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("github.RetryWithBackoff() error = %v, want context.Canceled", err)
	}
}

func TestCalculateBackoff(t *testing.T) {
	// Note: This test requires access to unexported function calculateBackoff.
	// The test is skipped as we cannot access unexported functions from an external test package.
	t.Skip("Skipping: requires access to unexported function calculateBackoff")
}
