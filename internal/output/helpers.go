// Package output provides output formatting functionality for cost estimates.
package output

import (
	"fmt"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
)

// GetCostEmoji returns an emoji based on cost change.
// This function is exported for testing purposes.
func GetCostEmoji(cost float64) string {
	if cost < 0 {
		return "✅" // Savings
	}
	if cost > 50 {
		return "⚠️" // High cost increase
	}
	return ""
}

// getActionEmoji returns an emoji for an action.
func getActionEmoji(action string) string {
	switch action {
	case "create":
		return "➕"
	case "delete":
		return "➖"
	case "update", "replace":
		return "🔄"
	default:
		return "⚠️"
	}
}

// formatConfidenceShort returns a short confidence string.
func formatConfidenceShort(confidence handlers.Confidence) string {
	switch confidence {
	case handlers.ConfidenceExact:
		return "High"
	case handlers.ConfidenceEstimate:
		return "Est"
	case handlers.ConfidenceUnknown:
		return "Low"
	default:
		return "?"
	}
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

// formatCostForMarkdown formats a cost value for markdown output.
func formatCostForMarkdown(cost float64) string {
	if cost == 0 {
		return "$0.00"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f", -cost)
	}
	return fmt.Sprintf("+$%.2f", cost)
}
