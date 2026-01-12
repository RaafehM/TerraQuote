// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// SynapseHandler handles cost estimation for Azure Synapse Analytics Workspaces.
// Synapse has complex pricing with dedicated SQL pools, serverless SQL, and Spark pools.
type SynapseHandler struct {
	*handlers.BaseHandler
}

// NewSynapseHandler creates a new Synapse Workspace handler.
func NewSynapseHandler() *SynapseHandler {
	return &SynapseHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_synapse_workspace",
			[]string{"location"},
		),
	}
}

// UsageCostKeys returns the usage cost keys for Synapse.
// Synapse supports compute_hours and storage_gb as usage-based cost components.
func (h *SynapseHandler) UsageCostKeys() []string {
	return []string{"compute_hours", "storage_gb"}
}

// EstimateCost estimates the monthly cost for an Azure Synapse Analytics Workspace.
// Synapse pricing is complex with multiple compute types (dedicated SQL pools, serverless SQL, Spark pools).
func (h *SynapseHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default location
	}

	// Build lookup request.
	// Azure Synapse pricing uses service="Azure Synapse Analytics", SKU based on compute type.
	// For workspace-level estimation, we use a generic SKU.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Azure Synapse Analytics",
		SKU:      "Workspace",
		Region:   location,
	}

	// Look up pricing.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !result.Found {
		// Synapse has complex pricing with multiple compute types, so return a placeholder.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Synapse Workspace: Location %s. Cost depends on compute type (dedicated SQL pools, serverless SQL, Spark pools) and usage. Use --usage-profile with compute_hours and storage_gb for accurate estimation.", location),
		}, nil
	}

	// If pricing is found, calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Synapse Workspace: Location %s. Base workspace cost. Additional costs apply for compute (dedicated SQL pools, serverless SQL, Spark pools) and storage (usage-based). Use --usage-profile with compute_hours and storage_gb for accurate estimation.", location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *SynapseHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *SynapseHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	return calculateMonthlyCost(amount, unit)
}
