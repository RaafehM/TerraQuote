// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// GKEHandler handles cost estimation for Google Kubernetes Engine clusters and node pools.
// This handler supports both google_container_cluster and google_container_node_pool resources.
type GKEHandler struct {
	*handlers.BaseHandler
}

// NewGKEClusterHandler creates a new GKE handler for clusters.
func NewGKEClusterHandler() *GKEHandler {
	return &GKEHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_container_cluster",
			[]string{"name", "location"},
		),
	}
}

// NewGKENodePoolHandler creates a new GKE handler for node pools.
func NewGKENodePoolHandler() *GKEHandler {
	return &GKEHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_container_node_pool",
			[]string{"node_config", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a GKE cluster or node pool.
// For clusters, it estimates the cluster management cost.
// For node pools, it estimates the node instance costs.
func (h *GKEHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	resourceType := h.ResourceType()

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-central1 if region cannot be determined.
		region = "us-central1"
	}

	if resourceType == "google_container_cluster" {
		return h.estimateClusterCost(ctx, resourceConfig, lookupEngine, region)
	}

	// Handle node pool.
	return h.estimateNodePoolCost(ctx, resourceConfig, lookupEngine, region)
}

// estimateClusterCost estimates the cost for a GKE cluster.
// GKE charges $0.10 per hour per cluster (~$73/month), similar to EKS/AKS.
func (h *GKEHandler) estimateClusterCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) (*handlers.Estimate, error) {
	// Build lookup request for GKE cluster pricing.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "gke",
		SKU:      "cluster",
		Region:   region,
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
		// GKE cluster cost: $0.10 per hour = ~$73 per month
		baseCost := 73.0

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    "estimated GKE cluster management cost (~$73/month per cluster)",
		}, nil
	}

	// Calculate monthly cost.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("GKE Cluster, Region: %s", region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// estimateNodePoolCost estimates the cost for a GKE node pool.
// Node costs are based on the GCP machine types used.
func (h *GKEHandler) estimateNodePoolCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) (*handlers.Estimate, error) {
	// Extract machine type from node pool configuration.
	machineType := h.extractMachineType(resourceConfig)
	if machineType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing machine type configuration",
		}, nil
	}

	// Extract node count.
	nodeCount := h.extractNodeCount(resourceConfig)

	// Look up GCP Compute Engine pricing for the machine type.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "compute",
		SKU:      machineType,
		Region:   region,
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
			Details:    fmt.Sprintf("pricing not found for machine type %s in region %s", machineType, region),
		}, nil
	}

	// Calculate monthly cost per node, then multiply by node count.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
	totalCost := monthlyCostPerNode * float64(nodeCount)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("GKE Node Pool: %d nodes of type %s, Region: %s", nodeCount, machineType, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractMachineType extracts the machine type from the node pool configuration.
func (h *GKEHandler) extractMachineType(resourceConfig map[string]interface{}) string {
	// Try node_config.machine_type first (most common).
	if nodeConfig, ok := resourceConfig["node_config"].(map[string]interface{}); ok {
		if machineType, ok := getStringValue(nodeConfig, "machine_type"); ok && machineType != "" {
			return machineType
		}
	}

	// Try direct machine_type attribute.
	if machineType, ok := getStringValue(resourceConfig, "machine_type"); ok && machineType != "" {
		return machineType
	}

	return ""
}

// extractNodeCount extracts the node count from the node pool configuration.
func (h *GKEHandler) extractNodeCount(resourceConfig map[string]interface{}) int {
	// Try initial_node_count first.
	if count := h.extractCountValue(resourceConfig, "initial_node_count"); count > 0 {
		return count
	}

	// Try autoscaling.min_node_count.
	if autoscaling, ok := resourceConfig["autoscaling"].(map[string]interface{}); ok {
		if count := h.extractCountValue(autoscaling, "min_node_count"); count > 0 {
			return count
		}
	}

	// Try node_count.
	if count := h.extractCountValue(resourceConfig, "node_count"); count > 0 {
		return count
	}

	// Default to 1 node.
	return 1
}

// extractCountValue extracts a count value (initial_node_count, node_count, min_node_count, etc.).
func (h *GKEHandler) extractCountValue(resourceConfig map[string]interface{}, key string) int {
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

// extractRegion extracts the GCP region from the resource configuration.
func (h *GKEHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try location attribute first (can be zone or region).
	if location, ok := getStringValue(resourceConfig, "location"); ok && location != "" {
		return normalizeZoneToRegion(location)
	}

	// Try zone attribute.
	if zone, ok := getStringValue(resourceConfig, "zone"); ok && zone != "" {
		return normalizeZoneToRegion(zone)
	}

	// Try region attribute.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if location, ok := getStringValue(provider, "location"); ok && location != "" {
			return normalizeZoneToRegion(location)
		}
		if zone, ok := getStringValue(provider, "zone"); ok && zone != "" {
			return normalizeZoneToRegion(zone)
		}
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *GKEHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first (check for "/s" or "1/s" format).
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing (most common for GCP Compute Engine).
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730 // Convert hourly to monthly
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}
