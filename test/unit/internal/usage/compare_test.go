//go:build unit
// +build unit

package usage_test

import (
	"context"
	"testing"

	"github.com/raafeh/terraquote/internal/usage"
)

func TestCompareScenarios(t *testing.T) {
	ctx := context.Background()

	profiles := map[string]*usage.Profile{
		"low":    usage.LowProfile(),
		"medium": usage.MediumProfile(),
		"high":   usage.HighProfile(),
	}

	// Mock calculate function that returns different costs for each profile.
	calculateFunc := func(ctx context.Context, profile *usage.Profile) (*usage.CostResult, error) {
		// Simulate different costs based on profile.
		fixedCost := 100.0
		usageCost := 0.0

		if profile == profiles["low"] {
			usageCost = 10.0
		} else if profile == profiles["medium"] {
			usageCost = 50.0
		} else if profile == profiles["high"] {
			usageCost = 200.0
		}

		return &usage.CostResult{
			FixedCost: fixedCost,
			UsageCost: usageCost,
			TotalCost: fixedCost + usageCost,
		}, nil
	}

	result, err := usage.CompareScenarios(ctx, profiles, calculateFunc)
	if err != nil {
		t.Fatalf("usage.CompareScenarios() error = %v", err)
	}

	if result == nil {
		t.Fatal("usage.CompareScenarios() returned nil result")
	}

	if len(result.Scenarios) != 3 {
		t.Errorf("usage.CompareScenarios() returned %d scenarios, want 3", len(result.Scenarios))
	}

	// Check that costs increase from low to high.
	lowCost := 0.0
	mediumCost := 0.0
	highCost := 0.0

	for _, scenario := range result.Scenarios {
		switch scenario.ProfileName {
		case "low":
			lowCost = scenario.TotalCost
		case "medium":
			mediumCost = scenario.TotalCost
		case "high":
			highCost = scenario.TotalCost
		}
	}

	if lowCost >= mediumCost || mediumCost >= highCost {
		t.Errorf("Costs should increase: low=%.2f, medium=%.2f, high=%.2f", lowCost, mediumCost, highCost)
	}

	// Check summary.
	if result.Summary.MinTotalCost != lowCost {
		t.Errorf("Summary.MinTotalCost = %.2f, want %.2f", result.Summary.MinTotalCost, lowCost)
	}

	if result.Summary.MaxTotalCost != highCost {
		t.Errorf("Summary.MaxTotalCost = %.2f, want %.2f", result.Summary.MaxTotalCost, highCost)
	}

	if result.Summary.CostRange != (highCost - lowCost) {
		t.Errorf("Summary.CostRange = %.2f, want %.2f", result.Summary.CostRange, highCost-lowCost)
	}
}

func TestCompareScenarios_EmptyProfiles(t *testing.T) {
	ctx := context.Background()

	profiles := map[string]*usage.Profile{}

	calculateFunc := func(ctx context.Context, profile *usage.Profile) (*usage.CostResult, error) {
		return &usage.CostResult{}, nil
	}

	_, err := usage.CompareScenarios(ctx, profiles, calculateFunc)
	if err == nil {
		t.Error("usage.CompareScenarios() with empty profiles should return error")
	}
}

func TestFormatComparison(t *testing.T) {
	result := &usage.ComparisonResult{
		Scenarios: []usage.ScenarioResult{
			{
				ProfileName:  "low",
				FixedCost:    100.0,
				UsageCost:    10.0,
				TotalCost:    110.0,
				UsagePercent: 9.1,
			},
			{
				ProfileName:  "high",
				FixedCost:    100.0,
				UsageCost:    200.0,
				TotalCost:    300.0,
				UsagePercent: 66.7,
			},
		},
		Summary: usage.ComparisonSummary{
			MinTotalCost:    110.0,
			MaxTotalCost:    300.0,
			CostRange:       190.0,
			MinUsagePercent: 9.1,
			MaxUsagePercent: 66.7,
		},
	}

	output := usage.FormatComparison(result)
	if output == "" {
		t.Error("usage.FormatComparison() returned empty string")
	}

	if !contains(output, "low") || !contains(output, "high") {
		t.Error("usage.FormatComparison() output should contain scenario names")
	}

	if !contains(output, "110.00") || !contains(output, "300.00") {
		t.Error("usage.FormatComparison() output should contain costs")
	}
}

func TestFormatComparison_NilResult(t *testing.T) {
	output := usage.FormatComparison(nil)
	if output == "" {
		t.Error("usage.FormatComparison() with nil should return message")
	}
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
