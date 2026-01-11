// Package github provides GitHub API integration for posting PR comments.
package github

import (
	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/output"
)

// ChangeThreshold holds thresholds for detecting significant changes.
type ChangeThreshold struct {
	// AbsoluteThreshold is the absolute cost change threshold in dollars.
	// Changes above this amount are considered significant.
	AbsoluteThreshold float64

	// PercentThreshold is the percentage change threshold (0-100).
	// Changes above this percentage are considered significant.
	PercentThreshold float64
}

// DefaultChangeThreshold returns the default change threshold.
// Default: > $50/month OR > 10% change.
func DefaultChangeThreshold() ChangeThreshold {
	return ChangeThreshold{
		AbsoluteThreshold: 50.0,
		PercentThreshold:   10.0,
	}
}

// DetectSignificantChanges detects resources with significant cost changes.
// A change is considered significant if it exceeds either the absolute threshold
// or the percentage threshold.
//
// The totalCost parameter is used for percentage calculations. If totalCost is 0,
// only absolute threshold is used.
//
// Returns a list of significant changes that can be used for highlighting in PR comments.
func DetectSignificantChanges(result *estimate.Result, threshold ChangeThreshold) []output.SignificantChange {
	if result == nil {
		return nil
	}

	significantChanges := make([]output.SignificantChange, 0)

	for _, resEst := range result.ResourceEstimates {
		// Calculate resource cost (fixed + usage).
		resourceCost := getResourceCost(resEst)

		// Skip zero or negative costs (deletions/savings are handled separately).
		if resourceCost <= 0 {
			continue
		}

		// Check absolute threshold.
		isSignificant := false
		if resourceCost >= threshold.AbsoluteThreshold {
			isSignificant = true
		}

		// Check percentage threshold (if total cost is available and non-zero).
		if !isSignificant && result.TotalCost > 0 && threshold.PercentThreshold > 0 {
			percentChange := (resourceCost / result.TotalCost) * 100.0
			if percentChange >= threshold.PercentThreshold {
				isSignificant = true
			}
		}

		if isSignificant {
			action := getPrimaryAction(resEst.Actions)
			significantChanges = append(significantChanges, output.SignificantChange{
				Address: resEst.Address,
				Cost:    resourceCost,
				Action:  action,
			})
		}
	}

	return significantChanges
}

// getResourceCost returns the total cost for a resource (fixed + usage).
func getResourceCost(resEst estimate.ResourceEstimate) float64 {
	cost := 0.0
	if resEst.Estimate != nil {
		cost = resEst.Estimate.Cost
	}
	if resEst.UsageCost != nil {
		cost += resEst.UsageCost.TotalCost
	}
	return cost
}

// getPrimaryAction returns the primary action from a list of actions.
// For replace operations (create + delete), returns "replace".
// Otherwise returns the first action.
func getPrimaryAction(actions []string) string {
	if len(actions) == 0 {
		return "unknown"
	}

	// Check for replace (has both create and delete).
	if len(actions) == 2 {
		hasCreate := false
		hasDelete := false
		for _, action := range actions {
			if action == "create" {
				hasCreate = true
			}
			if action == "delete" {
				hasDelete = true
			}
		}
		if hasCreate && hasDelete {
			return "replace"
		}
	}

	return actions[0]
}
