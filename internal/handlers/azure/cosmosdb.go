// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CosmosDBHandler handles cost estimation for Azure Cosmos DB accounts.
// Note: Most Cosmos DB costs are usage-based (RU/s, storage, requests).
// For MVP, this handler provides a placeholder estimate.
type CosmosDBHandler struct {
	*handlers.BaseHandler
}

// NewCosmosDBHandler creates a new Cosmos DB handler.
func NewCosmosDBHandler() *CosmosDBHandler {
	return &CosmosDBHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_cosmosdb_account",
			[]string{"kind", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Cosmos DB account.
// Most Cosmos DB costs are usage-based (RU/s, storage, requests), so this
// provides a placeholder estimate noting that usage-based modeling is required.
func (h *CosmosDBHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract API type (kind).
	apiType := h.extractAPIType(resourceConfig)

	// Extract consistency level.
	consistencyLevel := h.extractConsistencyLevel(resourceConfig)

	// Build SKU for lookup: {api_type}-{consistency_level} or just api_type
	sku := apiType
	if consistencyLevel != "" {
		sku = fmt.Sprintf("%s-%s", apiType, consistencyLevel)
	}

	// Try to look up base pricing (if available).
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "cosmosdb",
		SKU:      sku,
		Region:   location,
	}

	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		// Return placeholder estimate with usage-based note.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Cosmos DB pricing lookup error: %v. Note: Most Cosmos DB costs are usage-based (RU/s, storage, requests) and require usage-based modeling.", err),
		}, nil
	}

	if !result.Found {
		// Return placeholder estimate noting usage-based costs.
		details := fmt.Sprintf("Cosmos DB Account - API: %s, Consistency: %s, Location: %s. Note: Most Cosmos DB costs are usage-based (RU/s, storage, requests). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", apiType, consistencyLevel, location)
		if apiType == "" {
			details = fmt.Sprintf("Cosmos DB Account - Location: %s. Note: Most Cosmos DB costs are usage-based (RU/s, storage, requests). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", location)
		}

		return &handlers.Estimate{
			Cost:       0, // Placeholder - requires usage data
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    details,
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	// This would typically be a base cost, with usage costs handled separately.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceEstimate // Even with pricing, usage costs are unknown
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Cosmos DB Account - API: %s, Consistency: %s, Location: %s. Base cost only - usage costs (RU/s, storage, requests) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", apiType, consistencyLevel, location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractAPIType extracts the API type (kind) from the Cosmos DB account configuration.
func (h *CosmosDBHandler) extractAPIType(resourceConfig map[string]interface{}) string {
	// Try kind attribute.
	if kind, ok := getStringValue(resourceConfig, "kind"); ok && kind != "" {
		// Normalize common API types.
		kind = strings.ToLower(kind)
		switch kind {
		case "globaldocumentdb", "sql":
			return "GlobalDocumentDB"
		case "mongodb":
			return "MongoDB"
		case "table":
			return "Table"
		case "gremlin":
			return "Gremlin"
		case "cassandra":
			return "Cassandra"
		default:
			return kind
		}
	}

	return ""
}

// extractConsistencyLevel extracts the consistency level from the consistency policy.
func (h *CosmosDBHandler) extractConsistencyLevel(resourceConfig map[string]interface{}) string {
	// Try consistency_policy block.
	if consistencyPolicy, ok := resourceConfig["consistency_policy"].(map[string]interface{}); ok {
		if level, ok := getStringValue(consistencyPolicy, "consistency_level"); ok && level != "" {
			// Normalize consistency level.
			level = cases.Title(language.English).String(strings.ToLower(level))
			return level
		}
	}

	return ""
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *CosmosDBHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try geo_location blocks (first location).
	if geoLocations, ok := resourceConfig["geo_location"].([]interface{}); ok && len(geoLocations) > 0 {
		if firstGeo, ok := geoLocations[0].(map[string]interface{}); ok {
			if location, ok := getStringValue(firstGeo, "location"); ok && location != "" {
				return normalizeLocation(location)
			}
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *CosmosDBHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing.
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730 // Convert hourly to monthly
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle per-second pricing.
	if (strings.Contains(unit, "sec") || strings.Contains(unit, "second")) && !strings.Contains(unit, "request") {
		return amount * 2592000
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}
