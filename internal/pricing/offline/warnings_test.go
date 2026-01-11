package offline

import (
	"testing"

	"github.com/raafeh/terraquote/internal/pricing"
)

func TestNewWarningGenerator(t *testing.T) {
	gen := NewWarningGenerator(30)
	if gen == nil {
		t.Fatal("Generator is nil")
	}

	if gen.toleranceDays != 30 {
		t.Errorf("Expected tolerance 30, got %d", gen.toleranceDays)
	}
}

func TestNewWarningGenerator_DefaultTolerance(t *testing.T) {
	gen := NewWarningGenerator(0)
	if gen.toleranceDays != 30 {
		t.Errorf("Expected default tolerance 30, got %d", gen.toleranceDays)
	}
}

func TestWarningGenerator_GenerateWarning_Fresh(t *testing.T) {
	gen := NewWarningGenerator(30)
	info := &FreshnessInfo{
		Provider:      pricing.ProviderAWS,
		Age:           7,
		Status:        FreshnessFresh,
		ToleranceDays: 30,
	}

	warning := gen.GenerateWarning(info)
	if warning != "" {
		t.Errorf("Expected no warning for fresh data, got: %s", warning)
	}
}

func TestWarningGenerator_GenerateWarning_Stale(t *testing.T) {
	gen := NewWarningGenerator(30)
	info := &FreshnessInfo{
		Provider:      pricing.ProviderAWS,
		Age:           35,
		Status:        FreshnessStale,
		ToleranceDays: 30,
	}

	warning := gen.GenerateWarning(info)
	if warning == "" {
		t.Error("Expected warning for stale data")
	}

	if !contains(warning, "Warning") {
		t.Error("Warning should contain 'Warning'")
	}
}

func TestWarningGenerator_GenerateWarning_VeryStale(t *testing.T) {
	gen := NewWarningGenerator(30)
	info := &FreshnessInfo{
		Provider:      pricing.ProviderAWS,
		Age:           70,
		Status:        FreshnessVeryStale,
		ToleranceDays: 30,
	}

	warning := gen.GenerateWarning(info)
	if warning == "" {
		t.Error("Expected warning for very stale data")
	}

	if !contains(warning, "Warning") {
		t.Error("Warning should contain 'Warning'")
	}
}

func TestWarningGenerator_ShouldWarn(t *testing.T) {
	gen := NewWarningGenerator(30)

	tests := []struct {
		name     string
		info     *FreshnessInfo
		expected bool
	}{
		{"Fresh", &FreshnessInfo{Status: FreshnessFresh}, false},
		{"Stale", &FreshnessInfo{Status: FreshnessStale}, true},
		{"VeryStale", &FreshnessInfo{Status: FreshnessVeryStale}, true},
		{"Nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.ShouldWarn(tt.info)
			if result != tt.expected {
				t.Errorf("ShouldWarn() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestWarningGenerator_GetStatusIcon(t *testing.T) {
	gen := NewWarningGenerator(30)

	tests := []struct {
		status   FreshnessStatus
		expected string
	}{
		{FreshnessFresh, "✅"},
		{FreshnessStale, "⚠️"},
		{FreshnessVeryStale, "❌"},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			icon := gen.getStatusIcon(tt.status)
			if icon != tt.expected {
				t.Errorf("getStatusIcon() = %s, want %s", icon, tt.expected)
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || 
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		containsMiddle(s, substr))))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
