// Package parser provides functionality for calculating confidence levels for HCL-based estimates.
// This file contains confidence calculation logic based on variable resolution status.
package parser

import (
	"github.com/raafeh/terraquote/internal/handlers"
)

// CalculateHCLConfidence determines the overall confidence level for HCL-based cost estimates.
// It considers variable resolution status and returns the appropriate confidence level.
func CalculateHCLConfidence(resourceChanges []ResourceChange, unresolvedVars []string) handlers.Confidence {
	// If there are unresolved variables, confidence is reduced.
	if len(unresolvedVars) > 0 {
		// Check if any unresolved variables are critical (used in resources).
		// For MVP, we'll use a simple heuristic: if any variables are unresolved,
		// mark as estimate. If many are unresolved, mark as unknown.
		if len(unresolvedVars) > len(resourceChanges) {
			return handlers.ConfidenceUnknown
		}
		return handlers.ConfidenceEstimate
	}

	// If all variables are resolved and we have resource changes, confidence is exact.
	if len(resourceChanges) > 0 {
		return handlers.ConfidenceExact
	}

	// No resources found - unknown.
	return handlers.ConfidenceUnknown
}
