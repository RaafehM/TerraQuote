// Package azure provides Azure resource handlers for cost estimation.
package azure

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// AKSHandler handles cost estimation for Azure Kubernetes Service clusters and node pools.
// This handler supports both azurerm_kubernetes_cluster and azurerm_kubernetes_cluster_node_pool resources.
type AKSHandler struct {
	*handlers.BaseHandler
}

// NewAKSClusterHandler creates a new AKS handler for clusters.
func NewAKSClusterHandler() *AKSHandler {
	return &AKSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_kubernetes_cluster",
			[]string{"name", "location"},
		),
	}
}

// NewAKSNodePoolHandler creates a new AKS handler for node pools.
func NewAKSNodePoolHandler() *AKSHandler {
	return &AKSHandler{
		BaseHandler: handlers.NewBaseHandler(
			"azurerm_kubernetes_cluster_node_pool",
			[]string{"vm_size", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for an Azure Kubernetes Service cluster or node pool.
// For clusters, it estimates the cluster management cost.
// For node pools, it estimates the node instance costs.
func (h *AKSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	resourceType := h.ResourceType()

	// Extract location.
	location := h.extractLocation(resourceConfig)
	if location == "" {
		// Default to eastus if location cannot be determined.
		location = "eastus"
	}

	if resourceType == "azurerm_kubernetes_cluster" {
		return h.estimateClusterCost(ctx, resourceConfig, lookupEngine, location)
	}

	// Handle node pool.
	return h.estimateNodePoolCost(ctx, resourceConfig, lookupEngine, location)
}

// estimateClusterCost estimates the cost for an AKS cluster.
// AKS charges $0.10 per hour per cluster (~$73/month), similar to EKS.
func (h *AKSHandler) estimateClusterCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, location string) (*handlers.Estimate, error) {
	// Build lookup request for AKS cluster pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "aks",
		SKU:      "cluster",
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
		// AKS cluster cost: $0.10 per hour = ~$73 per month
		baseCost := 73.0

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    "estimated AKS cluster management cost (~$73/month per cluster)",
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("AKS Cluster, Location: %s", location)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// estimateNodePoolCost estimates the cost for an AKS node pool.
// Node costs are based on the Azure VM sizes used.
func (h *AKSHandler) estimateNodePoolCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, location string) (*handlers.Estimate, error) {
	// Extract VM size from node pool configuration.
	vmSize, ok := getStringValue(resourceConfig, "vm_size")
	if !ok || vmSize == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing vm_size configuration",
		}, nil
	}

	// Extract node count.
	nodeCount := h.extractNodeCount(resourceConfig)

	// Look up Azure VM pricing for the VM size.
	req := lookup.Request{
		Provider: pricing.ProviderAzure,
		Service:  "vm",
		SKU:      vmSize,
		Region:   location,
	}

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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for VM size %s in location %s", vmSize, location),
		}, nil
	}

	// Calculate monthly cost per node, then multiply by node count.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	totalCost := monthlyCostPerNode * float64(nodeCount)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("AKS Node Pool: %d nodes of size %s, Location: %s", nodeCount, vmSize, location)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractNodeCount extracts the node count from the node pool configuration.
// Tries node_count, min_count, max_count in that order.
func (h *AKSHandler) extractNodeCount(resourceConfig map[string]interface{}) int {
	// Try node_count first.
	if count := h.extractCountValue(resourceConfig, "node_count"); count > 0 {
		return count
	}

	// Try min_count.
	if count := h.extractCountValue(resourceConfig, "min_count"); count > 0 {
		return count
	}

	// Try max_count.
	if count := h.extractCountValue(resourceConfig, "max_count"); count > 0 {
		return count
	}

	// Default to 1 node.
	return 1
}

// extractCountValue extracts a count value (node_count, min_count, max_count).
func (h *AKSHandler) extractCountValue(resourceConfig map[string]interface{}, key string) int {
	// Try direct attribute as string.
	if value, ok := getStringValue(resourceConfig, key); ok {
		if intValue, err := strconv.Atoi(value); err == nil && intValue > 0 {
			return intValue
		}
	}

	// Try numeric value directly.
	if value, ok := resourceConfig[key]; ok {
		switch v := value.(type) {
		case int:
			if v > 0 {
				return v
			}
		case int64:
			if v > 0 {
				return int(v)
			}
		case float64:
			if v > 0 {
				return int(v)
			}
		}
	}

	return 0
}

// extractLocation extracts the Azure location from the resource configuration.
func (h *AKSHandler) extractLocation(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *AKSHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for Azure VMs).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730 // Convert hourly to monthly
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle per-second pricing (rare but possible).
	if (strings.Contains(unit, "sec") || strings.Contains(unit, "second")) && !strings.Contains(unit, "request") {
		// Convert per-second to monthly: seconds per month = 2,592,000
		return amount * 2592000
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}
