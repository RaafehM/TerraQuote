// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// CosmosDBSQLDatabaseHandler handles cost estimation for Azure Cosmos DB SQL Databases.
// Cosmos DB SQL databases use Request Units (RU/s) pricing, which is primarily usage-based.
type CosmosDBSQLDatabaseHandler struct {
	*handlers.BaseHandler
}

// NewCosmosDBSQLDatabaseHandler creates a new Cosmos DB SQL Database handler.
func NewCosmosDBSQLDatabaseHandler() *CosmosDBSQLDatabaseHandler {
	return &CosmosDBSQLDatabaseHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_cosmosdb_sql_database",
			[]string{"account_name", "location"},
			[]string{"request_units_per_second", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Cosmos DB SQL Database.
// Most Cosmos DB costs are usage-based (RU/s, storage), so this provides a placeholder estimate.
func (h *CosmosDBSQLDatabaseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Extract account name.
	accountName, _ := getStringValue(resourceConfig, "account_name")

	// Extract throughput (RU/s).
	throughput := h.extractThroughput(resourceConfig)

	// Build lookup request for Cosmos DB pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "cosmosdb",
		SKU:      "sql",
		Region:   location,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Cosmos DB SQL Database pricing lookup error: %v. Note: Most Cosmos DB costs are usage-based (RU/s, storage). Provide a usage profile with --usage-profile or --usage-file", err),
		}, nil
	}

	if !result.Found {
		details := fmt.Sprintf("Cosmos DB SQL Database - Account: %s, Location: %s. Note: Most Cosmos DB costs are usage-based (RU/s, storage). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", accountName, location)
		if throughput > 0 {
			details = fmt.Sprintf("Cosmos DB SQL Database - Account: %s, Location: %s, Throughput: %d RU/s. Note: Most Cosmos DB costs are usage-based (RU/s, storage). Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", accountName, location, throughput)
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
	monthlyCost := calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceEstimate // Even with pricing, usage costs are unknown
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Cosmos DB SQL Database - Account: %s, Location: %s. Base cost only - usage costs (RU/s, storage) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", accountName, location)
	if throughput > 0 {
		details = fmt.Sprintf("Cosmos DB SQL Database - Account: %s, Location: %s, Throughput: %d RU/s. Base cost only - usage costs (RU/s, storage) require a usage profile. Use --usage-profile or --usage-file to estimate usage costs", accountName, location, throughput)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *CosmosDBSQLDatabaseHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try account_name to extract location from account (if available).
	// For MVP, we'll skip this complex resolution and just use default.
	// In a full implementation, we would resolve the account resource.

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// extractThroughput extracts the throughput (RU/s) from the resource configuration.
func (h *CosmosDBSQLDatabaseHandler) extractThroughput(resourceConfig map[string]interface{}) int {
	// Try throughput attribute.
	if throughput, ok := getIntValue(resourceConfig, "throughput"); ok && throughput > 0 {
		return throughput
	}

	// Try autoscale_settings.max_throughput.
	if autoscaleSettings, ok := resourceConfig["autoscale_settings"].(map[string]interface{}); ok {
		if maxThroughput, ok := getIntValue(autoscaleSettings, "max_throughput"); ok && maxThroughput > 0 {
			return maxThroughput
		}
	}

	return 0
}
