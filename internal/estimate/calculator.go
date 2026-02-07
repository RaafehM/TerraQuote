// Package estimate provides cost calculation and aggregation functionality.
// It processes Terraform resource changes through handlers and aggregates.
// cost estimates across all resources in a plan.
package estimate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/parser"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
	"github.com/raafeh/terraquote/internal/usage"
)

// Calculator processes resource changes and calculates cost estimates.
type Calculator struct {
	// registry is the handler registry for looking up resource handlers.
	registry *handlers.Registry

	// lookupEngine is the pricing lookup engine for handlers to use.
	lookupEngine lookup.Engine

	// usageProfile is the optional usage profile for usage-based cost modeling.
	usageProfile *usage.Profile

	// usageCalculator is the usage cost calculator.
	usageCalculator *usage.Calculator
}

// Config holds configuration for the cost calculator.
type Config struct {
	// Registry is the handler registry containing registered resource handlers.
	Registry *handlers.Registry

	// LookupEngine is the pricing lookup engine.
	LookupEngine lookup.Engine

	// UsageProfile is an optional usage profile for usage-based cost modeling.
	UsageProfile *usage.Profile
}

// NewCalculator creates a new cost calculator.
func NewCalculator(config Config) (*Calculator, error) {
	if config.Registry == nil {
		return nil, fmt.Errorf("registry is required")
	}
	if config.LookupEngine == nil {
		return nil, fmt.Errorf("lookup engine is required")
	}

	calc := &Calculator{
		registry:     config.Registry,
		lookupEngine: config.LookupEngine,
		usageProfile: config.UsageProfile,
	}

	// Create usage calculator if usage profile is provided.
	if config.UsageProfile != nil {
		calc.usageCalculator = usage.NewCalculator(config.LookupEngine)
	}

	return calc, nil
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

	// UsageCost is the usage-based cost for this resource (if usage profile is provided).
	UsageCost *usage.ResourceUsageCost

	// Error is any error that occurred during estimation.
	Error error
}

// Result represents the result of cost calculation for a plan.
type Result struct {
	// ResourceEstimates contains estimates for each resource change.
	ResourceEstimates []ResourceEstimate

	// TotalCost is the total monthly cost change across all resources (fixed + usage).
	TotalCost float64

	// FixedCost is the total fixed cost (provisioned capacity).
	FixedCost float64

	// UsageCost is the total usage-based cost.
	UsageCost float64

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

	// #region agent log
	{
		payload := map[string]interface{}{
			"sessionId":    "debug-session",
			"runId":        "pre-fix",
			"hypothesisId": "H1",
			"location":     "internal/estimate/calculator.go:129",
			"message":      "calculator_start",
			"data": map[string]interface{}{
				"resource_changes_count": len(resourceChanges),
			},
			"timestamp": time.Now().UnixMilli(),
		}
		if b, err := json.Marshal(payload); err == nil {
			if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}
	// #endregion

	// Create coverage tracker.
	coverageTracker := handlers.NewCoverageTracker()

	// Track unknown resource types.
	unknownTypes := make(map[string]bool)

	// Process each resource change.
	for idx, change := range resourceChanges {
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

			// #region agent log
			if idx < 5 {
				payload := map[string]interface{}{
					"sessionId":    "debug-session",
					"runId":        "pre-fix",
					"hypothesisId": "H2",
					"location":     "internal/estimate/calculator.go:179",
					"message":      "resource_handler_missing",
					"data": map[string]interface{}{
						"address":       change.Address,
						"type":          change.Type,
						"actions":       change.Change.Actions,
						"handler_found": false,
					},
					"timestamp": time.Now().UnixMilli(),
				}
				if b, err := json.Marshal(payload); err == nil {
					if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
						_, _ = f.Write(append(b, '\n'))
						_ = f.Close()
					}
				}
			}
			// #endregion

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
		resourceConfig := c.GetResourceConfig(change)

		// Estimate fixed cost using the handler.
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

		// #region agent log
		if idx < 5 {
			payload := map[string]interface{}{
				"sessionId":    "debug-session",
				"runId":        "pre-fix",
				"hypothesisId": "H4",
				"location":     "internal/estimate/calculator.go:213",
				"message":      "resource_estimate_result",
				"data": map[string]interface{}{
					"address":         change.Address,
					"type":            change.Type,
					"actions":         change.Change.Actions,
					"handler_found":   true,
					"config_key_count": len(resourceConfig),
					"estimate_cost":   estimate.Cost,
					"confidence":      string(estimate.Confidence),
					"source":          string(estimate.Source),
					"details":         estimate.Details,
				},
				"timestamp": time.Now().UnixMilli(),
			}
			if b, err := json.Marshal(payload); err == nil {
				if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
					_, _ = f.Write(append(b, '\n'))
					_ = f.Close()
				}
			}
		}
		// #endregion

		// Calculate usage costs if usage profile is provided.
		var usageCost *usage.ResourceUsageCost
		if c.usageProfile != nil && c.usageCalculator != nil {
			usageCost = c.calculateUsageCost(ctx, handler, change.Type, resourceConfig)
			resourceEstimate.UsageCost = usageCost
		}

		// Adjust fixed cost based on action.
		adjustedFixedCost := c.AdjustCostForAction(estimate, change.Change.Actions)

		// Adjust usage cost based on action (usage costs are always positive for create/update).
		adjustedUsageCost := 0.0
		if usageCost != nil {
			adjustedUsageCost = usageCost.TotalCost
			// For delete operations, usage costs are also savings (negative).
			if parser.IsDeleteAction(change.Change.Actions) {
				adjustedUsageCost = -adjustedUsageCost
			}
		}

		// Aggregate costs.
		result.FixedCost += adjustedFixedCost
		result.UsageCost += adjustedUsageCost
		result.TotalCost += adjustedFixedCost + adjustedUsageCost

		// Extract provider and aggregate by provider.
		provider, _, err := parser.ParseResourceAddress(change.Address)
		if err != nil {
			provider = "unknown"
		}
		result.ProviderCosts[provider] += adjustedFixedCost + adjustedUsageCost

		result.ResourceEstimates = append(result.ResourceEstimates, resourceEstimate)
	}

	// Calculate overall confidence.
	result.Confidence = c.CalculateOverallConfidence(result.ResourceEstimates)

	// Generate coverage report.
	result.CoverageReport = coverageTracker.GenerateReport()

	// #region agent log
	{
		unknownSample := result.UnknownResources
		if len(unknownSample) > 10 {
			unknownSample = unknownSample[:10]
		}
		payload := map[string]interface{}{
			"sessionId":    "debug-session",
			"runId":        "pre-fix",
			"hypothesisId": "H2",
			"location":     "internal/estimate/calculator.go:249",
			"message":      "calculator_summary",
			"data": map[string]interface{}{
				"total_cost":              result.TotalCost,
				"fixed_cost":              result.FixedCost,
				"usage_cost":              result.UsageCost,
				"resource_estimates":      len(result.ResourceEstimates),
				"unknown_resources_count": len(result.UnknownResources),
				"unknown_resources":       unknownSample,
				"confidence":              string(result.Confidence),
			},
			"timestamp": time.Now().UnixMilli(),
		}
		if b, err := json.Marshal(payload); err == nil {
			if f, err := os.OpenFile("/Users/raafeh/Documents/Projects/TerraQuote/.cursor/debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
				_, _ = f.Write(append(b, '\n'))
				_ = f.Close()
			}
		}
	}
	// #endregion

	return result, nil
}

// getResourceConfig extracts the appropriate resource configuration based on the change action.
// For create operations, uses the "after" configuration.
// For delete operations, uses the "before" configuration.
// For update operations, uses the "after" configuration (cost of new state).
func (c *Calculator) GetResourceConfig(change parser.ResourceChange) map[string]interface{} {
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

// AdjustCostForAction adjusts the cost based on the action being performed.
// For create operations, cost is positive (new expense).
// For delete operations, cost is negative (savings).
// For update operations, cost is the delta (positive for increases, negative for decreases).
// For replace operations, cost is the net change (new cost - old cost).
// This function is exported for testing purposes.
func (c *Calculator) AdjustCostForAction(estimate *handlers.Estimate, actions []string) float64 {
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

// CalculateOverallConfidence calculates the overall confidence level based on individual estimates.
// Uses the lowest confidence level found (most conservative approach).
// This function is exported for testing purposes.
func (c *Calculator) CalculateOverallConfidence(estimates []ResourceEstimate) handlers.Confidence {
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

// calculateUsageCost calculates usage-based costs for a resource.
func (c *Calculator) calculateUsageCost(
	ctx context.Context,
	handler handlers.ResourceHandler,
	resourceType string,
	resourceConfig map[string]interface{},
) *usage.ResourceUsageCost {
	// Get usage cost keys from handler.
	usageCostKeys := handler.UsageCostKeys()
	if len(usageCostKeys) == 0 {
		// Handler doesn't support usage-based cost modeling.
		return nil
	}

	// Extract provider and service from resource type.
	provider, service, region := c.extractProviderInfo(resourceType, resourceConfig)

	// Calculate usage cost using usage calculator.
	usageCost, err := c.usageCalculator.CalculateUsageCostFromProfile(
		ctx,
		provider,
		service,
		region,
		resourceType,
		usageCostKeys,
		c.usageProfile,
	)
	if err != nil {
		// Return nil on error (usage cost calculation failed).
		return nil
	}

	return usageCost
}

// extractProviderInfo extracts provider, service, and region from resource type and config.
func (c *Calculator) extractProviderInfo(resourceType string, resourceConfig map[string]interface{}) (pricing.Provider, string, string) {
	// Extract provider from resource type prefix.
	var provider pricing.Provider
	var service string

	if len(resourceType) > 4 && resourceType[:4] == "aws_" {
		provider = pricing.ProviderAWS
		service = c.mapResourceTypeToService(resourceType)
	} else if len(resourceType) > 8 && resourceType[:8] == "azurerm_" {
		provider = pricing.ProviderAzure
		service = c.mapResourceTypeToService(resourceType)
	} else if len(resourceType) > 7 && resourceType[:7] == "google_" {
		provider = pricing.ProviderGCP
		service = c.mapResourceTypeToService(resourceType)
	} else {
		provider = pricing.ProviderAWS // Default
		service = "unknown"
	}

	// Extract region from resource config.
	region := c.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	return provider, service, region
}

// mapResourceTypeToService maps resource type to service name for pricing lookup.
func (c *Calculator) mapResourceTypeToService(resourceType string) string {
	// Map common resource types to service names.
	serviceMap := map[string]string{
		"aws_s3_bucket":           "s3",
		"aws_lambda_function":     "lambda",
		"aws_dynamodb_table":      "dynamodb",
		"aws_db_instance":         "rds",
		"aws_instance":            "ec2",
		"aws_ebs_volume":          "ebs",
		"azurerm_storage_account": "storage",
		"azurerm_virtual_machine": "vm",
		"google_storage_bucket":   "storage",
		"google_compute_instance": "compute",
	}

	if service, ok := serviceMap[resourceType]; ok {
		return service
	}

	// Default: extract service from resource type (remove provider prefix).
	if len(resourceType) > 4 {
		parts := []rune(resourceType)
		for i, r := range parts {
			if r == '_' && i > 0 {
				return string(parts[i+1:])
			}
		}
	}

	return "unknown"
}

// extractRegion extracts region from resource configuration.
func (c *Calculator) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return region
	}

	// Try location attribute (Azure/GCP).
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return location
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return region
		}
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return location
		}
	}

	return ""
}

// getStringValue extracts a string value from a map.
func getStringValue(m map[string]interface{}, key string) (string, bool) {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str, true
		}
	}
	return "", false
}
