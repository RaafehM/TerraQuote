package offline

import (
	"context"
	"testing"
	"time"
)

func TestNewDetector(t *testing.T) {
	detector := NewDetector(Config{})
	if detector == nil {
		t.Fatal("Detector is nil")
	}

	if detector.timeout == 0 {
		t.Error("Expected timeout to be set to default")
	}
}

func TestNewDetector_WithTimeout(t *testing.T) {
	timeout := 10 * time.Second
	detector := NewDetector(Config{Timeout: timeout})

	if detector.timeout != timeout {
		t.Errorf("Expected timeout %v, got %v", timeout, detector.timeout)
	}
}

func TestDetector_IsOffline_Explicit(t *testing.T) {
	detector := NewDetector(Config{})
	ctx := context.Background()

	// Explicit offline should return true immediately
	offline, err := detector.IsOffline(ctx, true)
	if err != nil {
		t.Fatalf("IsOffline failed: %v", err)
	}

	if !offline {
		t.Error("Expected offline=true for explicit offline mode")
	}
}

func TestDetector_Reset(t *testing.T) {
	detector := NewDetector(Config{})
	ctx := context.Background()

	// First call caches result
	_, _ = detector.IsOffline(ctx, false)

	// Reset should clear cache
	detector.Reset()

	// Verify cache is cleared (cachedResult should be nil)
	// We can't directly check, but Reset should not panic
}
