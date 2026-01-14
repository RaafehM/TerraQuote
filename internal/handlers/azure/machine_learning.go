// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// MachineLearningWorkspaceHandler handles cost estimation for Azure Machine Learning Workspace.
// Machine Learning pricing is complex, involving compute instances, compute clusters, and storage.
// Costs are primarily usage-based (compute hours and storage GB).
type MachineLearningWorkspaceHandler struct {
	*handlers.BaseHandler
}

// NewMachineLearningWorkspaceHandler creates a new Machine Learning Workspace handler.
func NewMachineLearningWorkspaceHandler() *MachineLearningWorkspaceHandler {
	return &MachineLearningWorkspaceHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"azurerm_machine_learning_workspace",
			[]string{"location"},
			[]string{"compute_hours", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Machine Learning Workspace.
// It extracts the location from the resource configuration.
// Actual costs depend on compute usage and storage, which require usage-based modeling.
func (h *MachineLearningWorkspaceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract location (region).
	location := h.extractLocation(resourceConfig)
	if location == "" {
		location = "eastus" // Default region
	}

	// Build lookup request for Azure Machine Learning compute pricing.
	reqCompute := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Machine Learning",
		SKU:      "Compute",
		Region:   location,
	}

	// Build lookup request for Azure Machine Learning storage pricing.
	reqStorage := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "Machine Learning",
		SKU:      "Storage",
		Region:   location,
	}

	// Look up compute pricing.
	resultCompute, err := lookupEngine.Lookup(ctx, reqCompute)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	// Look up storage pricing.
	resultStorage, err := lookupEngine.Lookup(ctx, reqStorage)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	if !resultCompute.Found && !resultStorage.Found {
		// Machine Learning pricing not found - return unknown estimate.
		// Actual cost calculation requires usage data (compute hours and storage).
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Azure Machine Learning pricing requires usage-based modeling. Region: %s. Provide a usage profile with --usage-profile or --usage-file. Note: Costs include compute instances, compute clusters, and storage", location),
		}, nil
	}

	// Determine source (prefer the one that was found).
	source := lookup.SourceUnknown
	if resultCompute.Found {
		source = resultCompute.Source
	} else if resultStorage.Found {
		source = resultStorage.Source
	}

	// Return a placeholder estimate.
	// Actual cost calculation requires compute hours and storage volume via usage profile.
	details := fmt.Sprintf("Azure Machine Learning Workspace - Region: %s. Note: Actual costs depend on compute usage (hours) and storage (GB). Costs include compute instances, compute clusters, and storage. Provide a usage profile with --usage-profile or --usage-file to estimate usage costs", location)

	return &handlers.Estimate{
		Cost:       0, // Placeholder - requires usage data
		Confidence: handlers.ConfidenceUnknown,
		Source:     source,
		Details:    details,
	}, nil
}

// extractLocation extracts the Azure location (region) from the resource configuration.
func (h *MachineLearningWorkspaceHandler) extractLocation(resourceConfig map[string]interface{}) string {
	// Try location attribute first.
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeLocation(location)
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeLocation(location)
		}
	}

	return ""
}
