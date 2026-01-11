package usage

import (
	"context"
	"fmt"
)

// CostResult represents cost calculation results for comparison.
type CostResult struct {
	// FixedCost is the total fixed cost (provisioned capacity).
	FixedCost float64

	// UsageCost is the total usage-based cost.
	UsageCost float64

	// TotalCost is the total cost (fixed + usage).
	TotalCost float64
}

// ComparisonResult represents the result of comparing multiple usage scenarios.
type ComparisonResult struct {
	// Scenarios contains cost results for each scenario.
	Scenarios []ScenarioResult

	// Summary contains summary statistics.
	Summary ComparisonSummary
}

// ScenarioResult represents the cost result for a single usage scenario.
type ScenarioResult struct {
	// ProfileName is the name of the usage profile.
	ProfileName string

	// FixedCost is the total fixed cost (provisioned capacity).
	FixedCost float64

	// UsageCost is the total usage-based cost.
	UsageCost float64

	// TotalCost is the total cost (fixed + usage).
	TotalCost float64

	// UsagePercent is the percentage of total cost that is usage-based.
	UsagePercent float64
}

// ComparisonSummary contains summary statistics for the comparison.
type ComparisonSummary struct {
	// MinTotalCost is the minimum total cost across all scenarios.
	MinTotalCost float64

	// MaxTotalCost is the maximum total cost across all scenarios.
	MaxTotalCost float64

	// CostRange is the difference between max and min costs.
	CostRange float64

	// MinUsagePercent is the minimum usage percentage.
	MinUsagePercent float64

	// MaxUsagePercent is the maximum usage percentage.
	MaxUsagePercent float64
}

// CompareScenarios compares costs across multiple usage profiles.
// It calculates costs for each profile and returns a comparison result.
func CompareScenarios(
	ctx context.Context,
	profiles map[string]*Profile,
	calculateFunc func(ctx context.Context, profile *Profile) (*CostResult, error),
) (*ComparisonResult, error) {
	if len(profiles) == 0 {
		return nil, fmt.Errorf("no profiles provided for comparison")
	}

	scenarios := make([]ScenarioResult, 0, len(profiles))

	// Calculate costs for each profile.
	for profileName, profile := range profiles {
		result, err := calculateFunc(ctx, profile)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate costs for profile %s: %w", profileName, err)
		}

		usagePercent := 0.0
		if result.TotalCost != 0 {
			usagePercent = (result.UsageCost / result.TotalCost) * 100
		}

		scenarios = append(scenarios, ScenarioResult{
			ProfileName:   profileName,
			FixedCost:     result.FixedCost,
			UsageCost:     result.UsageCost,
			TotalCost:     result.TotalCost,
			UsagePercent: usagePercent,
		})
	}

	// Calculate summary statistics.
	summary := calculateSummary(scenarios)

	return &ComparisonResult{
		Scenarios: scenarios,
		Summary:   summary,
	}, nil
}

// calculateSummary calculates summary statistics from scenario results.
func calculateSummary(scenarios []ScenarioResult) ComparisonSummary {
	if len(scenarios) == 0 {
		return ComparisonSummary{}
	}

	minTotal := scenarios[0].TotalCost
	maxTotal := scenarios[0].TotalCost
	minUsagePercent := scenarios[0].UsagePercent
	maxUsagePercent := scenarios[0].UsagePercent

	for _, scenario := range scenarios {
		if scenario.TotalCost < minTotal {
			minTotal = scenario.TotalCost
		}
		if scenario.TotalCost > maxTotal {
			maxTotal = scenario.TotalCost
		}
		if scenario.UsagePercent < minUsagePercent {
			minUsagePercent = scenario.UsagePercent
		}
		if scenario.UsagePercent > maxUsagePercent {
			maxUsagePercent = scenario.UsagePercent
		}
	}

	return ComparisonSummary{
		MinTotalCost:    minTotal,
		MaxTotalCost:    maxTotal,
		CostRange:       maxTotal - minTotal,
		MinUsagePercent: minUsagePercent,
		MaxUsagePercent: maxUsagePercent,
	}
}

// FormatComparison formats a comparison result as a human-readable table.
func FormatComparison(result *ComparisonResult) string {
	if result == nil || len(result.Scenarios) == 0 {
		return "No comparison data available"
	}

	var output string
	output += "Cost Comparison by Usage Profile\n"
	output += "================================\n\n"
	output += fmt.Sprintf("%-15s %12s %12s %12s %8s\n", "Scenario", "Fixed", "Usage", "Total", "% Usage")
	output += "------------------------------------------------\n"

	for _, scenario := range result.Scenarios {
		output += fmt.Sprintf("%-15s $%10.2f $%10.2f $%10.2f %7.1f%%\n",
			scenario.ProfileName,
			scenario.FixedCost,
			scenario.UsageCost,
			scenario.TotalCost,
			scenario.UsagePercent)
	}

	output += "\n"
	output += fmt.Sprintf("Cost Range: $%.2f (%.1f%% - %.1f%% usage)\n",
		result.Summary.CostRange,
		result.Summary.MinUsagePercent,
		result.Summary.MaxUsagePercent)

	return output
}
