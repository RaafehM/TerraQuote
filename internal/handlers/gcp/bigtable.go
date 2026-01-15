// Package gcp provides GCP resource handlers for cost estimation.
package gcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// BigtableHandler handles cost estimation for Google Cloud Bigtable instances.
// Bigtable uses node-based pricing + storage costs.
type BigtableHandler struct {
	*handlers.BaseHandler
}

// NewBigtableHandler creates a new Bigtable instance handler.
func NewBigtableHandler() *BigtableHandler {
	return &BigtableHandler{
		BaseHandler: handlers.NewBaseHandler(
			"google_bigtable_instance",
			[]string{"instance_type", "location"},
		),
	}
}

// EstimateCost estimates the monthly cost for a Bigtable instance.
// Bigtable charges per node per hour + storage costs.
func (h *BigtableHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type (PRODUCTION, DEVELOPMENT).
	instanceType, ok := getStringValue(resourceConfig, "instance_type")
	if !ok || instanceType == "" {
		instanceType = "PRODUCTION" // Default
	}
	instanceType = strings.ToUpper(instanceType)

	// Extract clusters to get node counts and zones.
	clusters, ok := resourceConfig["cluster"].([]interface{})
	if !ok {
		clusters = []interface{}{}
	}

	if len(clusters) == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: cluster",
		}, nil
	}

	// Extract region from first cluster.
	region := ""
	totalNodes := 0
	for _, cluster := range clusters {
		if clusterMap, ok := cluster.(map[string]interface{}); ok {
			// Extract zone and convert to region.
			if zone, ok := getStringValue(clusterMap, "zone"); ok && zone != "" {
				if region == "" {
					region = normalizeZoneToRegion(zone)
				}
			}

			// Extract node count.
			if numNodes, ok := getIntValue(clusterMap, "num_nodes"); ok && numNodes > 0 {
				totalNodes += numNodes
			}
		}
	}

	if totalNodes == 0 {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing or invalid num_nodes in cluster configuration",
		}, nil
	}

	if region == "" {
		region = "us-central1" // Default region
	}

	// Build SKU for lookup: bigtable-{instanceType}
	sku := fmt.Sprintf("bigtable-%s", instanceType)

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderGCP,
		Service:  "bigtable",
		SKU:      sku,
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for Bigtable instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Calculate monthly cost: (node_price × total_nodes × hours_per_month)
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit) * float64(totalNodes)

	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Bigtable Instance - Type: %s, Nodes: %d, Region: %s. Note: Storage costs are usage-based", instanceType, totalNodes, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// UsageCostKeys returns the list of usage cost keys that this resource supports.
func (h *BigtableHandler) UsageCostKeys() []string {
	return []string{"nodes", "storage_gb"}
}

// calculateMonthlyCost calculates the monthly cost based on hourly pricing.
func (h *BigtableHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle per-second pricing first.
	if strings.Contains(unit, "/s") || strings.Contains(unit, "sec") || strings.Contains(unit, "second") {
		if !strings.Contains(unit, "request") {
			return amount * 2592000
		}
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle hourly pricing.
	if strings.Contains(unit, "h") && !strings.Contains(unit, "/s") && !strings.Contains(unit, "month") && !strings.Contains(unit, "mo") {
		return amount * 730
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}
