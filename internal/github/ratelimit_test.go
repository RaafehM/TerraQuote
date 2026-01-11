package github

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()
	if config.MaxRetries != 3 {
		t.Errorf("DefaultRetryConfig() MaxRetries = %v, want 3", config.MaxRetries)
	}
	if config.InitialBackoff != 1*time.Second {
		t.Errorf("DefaultRetryConfig() InitialBackoff = %v, want 1s", config.InitialBackoff)
	}
	if config.MaxBackoff != 30*time.Second {
		t.Errorf("DefaultRetryConfig() MaxBackoff = %v, want 30s", config.MaxBackoff)
	}
	if config.Multiplier != 2.0 {
		t.Errorf("DefaultRetryConfig() Multiplier = %v, want 2.0", config.Multiplier)
	}
}

func TestRetryWithBackoff_Success(t *testing.T) {
	config := DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		return nil // Success on first attempt
	}

	err := RetryWithBackoff(ctx, config, fn)
	if err != nil {
		t.Errorf("RetryWithBackoff() error = %v, want nil", err)
	}
	if attempts != 1 {
		t.Errorf("RetryWithBackoff() attempts = %v, want 1", attempts)
	}
}

func TestRetryWithBackoff_RetrySuccess(t *testing.T) {
	config := DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary error")
		}
		return nil // Success on second attempt
	}

	err := RetryWithBackoff(ctx, config, fn)
	if err != nil {
		t.Errorf("RetryWithBackoff() error = %v, want nil", err)
	}
	if attempts != 2 {
		t.Errorf("RetryWithBackoff() attempts = %v, want 2", attempts)
	}
}

func TestRetryWithBackoff_MaxRetries(t *testing.T) {
	config := DefaultRetryConfig()
	ctx := context.Background()

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		return errors.New("persistent error")
	}

	err := RetryWithBackoff(ctx, config, fn)
	if err == nil {
		t.Error("RetryWithBackoff() error = nil, want error")
	}
	// Should retry MaxRetries times + initial attempt = MaxRetries + 1
	expectedAttempts := config.MaxRetries + 1
	if attempts != expectedAttempts {
		t.Errorf("RetryWithBackoff() attempts = %v, want %v", attempts, expectedAttempts)
	}
}

func TestRetryWithBackoff_ContextCanceled(t *testing.T) {
	config := DefaultRetryConfig()
	ctx, cancel := context.WithCancel(context.Background())

	attempts := 0
	fn := func(ctx context.Context) error {
		attempts++
		if attempts == 1 {
			cancel() // Cancel context after first attempt
		}
		return errors.New("error")
	}

	err := RetryWithBackoff(ctx, config, fn)
	if err == nil {
		t.Error("RetryWithBackoff() error = nil, want error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("RetryWithBackoff() error = %v, want context.Canceled", err)
	}
}

func TestCalculateBackoff(t *testing.T) {
	config := RetryConfig{
		InitialBackoff: 1 * time.Second,
		MaxBackoff:     30 * time.Second,
		Multiplier:     2.0,
	}

	tests := []struct {
		name    string
		attempt int
		wantMin time.Duration
		wantMax time.Duration
	}{
		{
			name:    "first retry",
			attempt: 0,
			wantMin: 1 * time.Second,
			wantMax: 1 * time.Second,
		},
		{
			name:    "second retry",
			attempt: 1,
			wantMin: 2 * time.Second,
			wantMax: 2 * time.Second,
		},
		{
			name:    "third retry",
			attempt: 2,
			wantMin: 4 * time.Second,
			wantMax: 4 * time.Second,
		},
		{
			name:    "capped at max",
			attempt: 10,
			wantMin: 1 * time.Second,
			wantMax: 30 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateBackoff(config, tt.attempt)
			if got < tt.wantMin || got > tt.wantMax {
				t.Errorf("calculateBackoff() = %v, want between %v and %v", got, tt.wantMin, tt.wantMax)
			}
		})
	}
}
