package estimate

import (
	"github.com/raafeh/terraquote/internal/handlers"
)

// CalculateConfidence calculates the overall confidence level from resource estimates.
// This is a helper function that can be used independently or as part of the calculator.
//
// Confidence levels are determined using a conservative approach:
// - If any estimate has ConfidenceUnknown, overall is Unknown
// - If any estimate has ConfidenceEstimate (and none Unknown), overall is Estimate
// - If all estimates have ConfidenceExact, overall is Exact
func CalculateConfidence(estimates []ResourceEstimate) handlers.Confidence {
	if len(estimates) == 0 {
		return handlers.ConfidenceUnknown
	}

	hasUnknown := false
	hasEstimate := false
	allExact := true

	for _, resEst := range estimates {
		if resEst.Estimate == nil {
			hasUnknown = true
			allExact = false
			continue
		}

		switch resEst.Estimate.Confidence {
		case handlers.ConfidenceUnknown:
			hasUnknown = true
			allExact = false
		case handlers.ConfidenceEstimate:
			hasEstimate = true
			allExact = false
		case handlers.ConfidenceExact:
			// Continue checking - no action needed.
		default:
			// Unknown confidence type - treat as unknown.
			hasUnknown = true
			allExact = false
		}
	}

	if hasUnknown {
		return handlers.ConfidenceUnknown
	}
	if hasEstimate {
		return handlers.ConfidenceEstimate
	}
	if allExact {
		return handlers.ConfidenceExact
	}

	return handlers.ConfidenceUnknown
}

// AggregateConfidence aggregates confidence levels from multiple sources.
// This can be used when combining estimates from different providers or sources.
func AggregateConfidence(confidences []handlers.Confidence) handlers.Confidence {
	if len(confidences) == 0 {
		return handlers.ConfidenceUnknown
	}

	hasUnknown := false
	hasEstimate := false
	allExact := true

	for _, conf := range confidences {
		switch conf {
		case handlers.ConfidenceUnknown:
			hasUnknown = true
			allExact = false
		case handlers.ConfidenceEstimate:
			hasEstimate = true
			allExact = false
		case handlers.ConfidenceExact:
			// Continue checking.
		}
	}

	if hasUnknown {
		return handlers.ConfidenceUnknown
	}
	if hasEstimate {
		return handlers.ConfidenceEstimate
	}
	if allExact {
		return handlers.ConfidenceExact
	}

	return handlers.ConfidenceUnknown
}
