// Package estimate provides cost calculation and aggregation functionality.
// It processes Terraform resource changes through handlers and aggregates.
// cost estimates across all resources in a plan.
package estimate

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// Calculator processes resource changes and calculates cost estimates.
type Calculator struct {
	// registry is the handler registry for looking up resource handlers.
	registry *handlers.Registry

	// lookupEngine is the pricing lookup engine for handlers to use.
	lookupEngine *lookup.Engine
}

// Config holds configuration for the cost calculator.
type Config struct {
	// Registry is the handler registry containing registered resource handlers.
	Registry *handlers.Registry

	// LookupEngine is the pricing lookup engine.
	LookupEngine *lookup.Engine
}

// NewCalculator creates a new cost calculator.
func NewCalculator(config Config) (*Calculator, error) {
	if config.Registry == nil {
		return nil, fmt.Errorf("registry is required")
	}
	if config.LookupEngine == nil {
		return nil, fmt.Errorf("lookup engine is required")
	}

	return &Calculator{
		registry:     config.Registry,
		lookupEngine: config.LookupEngine,
	}, nil
}

// ResourceEstimate represents a cost estimate for a single resource change.
type ResourceEstimate struct {
	// Address is the resource address (e.g., "aws_instance.example").
	Address string

	// Type is the resource type (e.g., "aws_instance").
	Type string

	// Actions are the actions being performed (create, update, delete, etc.).
	Actions []string

	// Estimate is the cost estimate for this resource.
	Estimate *handlers.Estimate

	// Error is any error that occurred during estimation.
	Error error
}

// Result represents the result of cost calculation for a plan.
type Result struct {
	// ResourceEstimates contains estimates for each resource change.
	ResourceEstimates []ResourceEstimate

	// TotalCost is the total monthly cost change across all resources.
	TotalCost float64

	// ProviderCosts contains cost breakdown by provider.
	ProviderCosts map[string]float64

	// Confidence indicates the overall confidence level of the estimate.
	Confidence handlers.Confidence

	// UnknownResources contains resource types that don't have handlers.
	UnknownResources []string

	// CoverageReport contains coverage statistics for resource handler support.
	CoverageReport *handlers.CoverageReport
}

// Calculate processes resource changes and calculates cost estimates.
// It iterates through all resource changes, finds appropriate handlers,.
// and aggregates the results.
func (c *Calculator) Calculate(ctx context.Context, resourceChanges []parser.ResourceChange) (*Result, error) {
	result := &Result{
		ResourceEstimates: make([]ResourceEstimate, 0, len(resourceChanges)),
		ProviderCosts:     make(map[string]float64),
		UnknownResources:  make([]string, 0),
	}

	// Create coverage tracker.
	coverageTracker := handlers.NewCoverageTracker()

	// Track unknown resource types.
	unknownTypes := make(map[string]bool)

	// Process each resource change.
	for _, change := range resourceChanges {
		resourceEstimate := ResourceEstimate{
			Address: change.Address,
			Type:    change.Type,
			Actions: change.Change.Actions,
		}

		// Skip no-op changes.
		if parser.IsNoOpAction(change.Change.Actions) {
			resourceEstimate.Estimate = &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceExact,
				Source:     lookup.SourceUnknown,
				Details:    "no-op change",
			}
			result.ResourceEstimates = append(result.ResourceEstimates, resourceEstimate)
			// Track no-op as supported (has handler, just no cost change).
			coverageTracker.TrackResource(change.Type, true)
			continue
		}

		// Find handler for this resource type.
		handler, found := c.registry.Get(change.Type)
		if !found {
			// Try fallback.
			handler, found = c.registry.GetWithFallback(change.Type)
		}

		if !found {
			// No handler available.
			resourceEstimate.Estimate = &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("no handler available for resource type: %s", change.Type),
			}
			result.ResourceEstimates = append(result.ResourceEstimates, resourceEstimate)

			// Track unknown resource type.
			if !unknownTypes[change.Type] {
				unknownTypes[change.Type] = true
				result.UnknownResources = append(result.UnknownResources, change.Type)
			}

			// Track as unsupported.
			coverageTracker.TrackResource(change.Type, false)
			continue
		}

		// Track as supported.
		coverageTracker.TrackResource(change.Type, true)

		// Determine which resource config to use based on action.
		resourceConfig := c.getResourceConfig(change)

		// Estimate cost using the handler.
		estimate, err := handler.EstimateCost(ctx, resourceConfig, c.lookupEngine)
		if err != nil {
			resourceEstimate.Error = err
			resourceEstimate.Estimate = &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("estimation error: %v", err),
			}
			estimate = resourceEstimate.Estimate
		} else {
			resourceEstimate.Estimate = estimate
		}

		// Adjust cost based on action.
		// estimate is guaranteed to be non-nil here (either from handler or error case above).
		adjustedCost := c.adjustCostForAction(estimate, change.Change.Actions)

		// Aggregate costs.
		result.TotalCost += adjustedCost

		// Extract provider and aggregate by provider.
		provider, _, err := parser.ParseResourceAddress(change.Address)
		if err != nil {
			provider = "unknown"
		}
		result.ProviderCosts[provider] += adjustedCost

		result.ResourceEstimates = append(result.ResourceEstimates, resourceEstimate)
	}

	// Calculate overall confidence.
	result.Confidence = c.calculateOverallConfidence(result.ResourceEstimates)

	// Generate coverage report.
	result.CoverageReport = coverageTracker.GenerateReport()

	return result, nil
}

// getResourceConfig extracts the appropriate resource configuration based on the change action.
// For create operations, uses the "after" configuration.
// For delete operations, uses the "before" configuration.
// For update operations, uses the "after" configuration (cost of new state).
func (c *Calculator) getResourceConfig(change parser.ResourceChange) map[string]interface{} {
	// Determine which config to use based on action type.
	switch {
	case parser.IsCreateAction(change.Change.Actions):
		if change.Change.After != nil {
			return change.Change.After
		}
	case parser.IsDeleteAction(change.Change.Actions):
		if change.Change.Before != nil {
			return change.Change.Before
		}
	case parser.IsUpdateAction(change.Change.Actions) || parser.IsReplaceAction(change.Change.Actions):
		if change.Change.After != nil {
			return change.Change.After
		}
	}

	// Fallback: try "after" first, then "before"
	if change.Change.After != nil {
		return change.Change.After
	}
	if change.Change.Before != nil {
		return change.Change.Before
	}

	// No configuration available.
	return make(map[string]interface{})
}

// adjustCostForAction adjusts the cost based on the action being performed.
// For create operations, cost is positive (new expense).
// For delete operations, cost is negative (savings).
// For update operations, cost is the delta (positive for increases, negative for decreases).
// For replace operations, cost is the net change (new cost - old cost).
func (c *Calculator) adjustCostForAction(estimate *handlers.Estimate, actions []string) float64 {
	if estimate == nil {
		return 0
	}

	cost := estimate.Cost

	// For replace operations, check first (before delete check).
	// Replace = create + delete, so net cost is new - old.
	// For MVP, we'll use the new cost as an approximation.
	if parser.IsReplaceAction(actions) {
		return cost
	}

	// For delete operations, cost is negative (savings).
	if parser.IsDeleteAction(actions) {
		return -cost
	}

	// For create and update operations, cost is positive.
	return cost
}

// calculateOverallConfidence calculates the overall confidence level based on individual estimates.
// Uses the lowest confidence level found (most conservative approach).
func (c *Calculator) calculateOverallConfidence(estimates []ResourceEstimate) handlers.Confidence {
	if len(estimates) == 0 {
		return handlers.ConfidenceUnknown
	}

	// Find the lowest confidence level.
	// Order: ConfidenceUnknown < ConfidenceEstimate < ConfidenceExact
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
