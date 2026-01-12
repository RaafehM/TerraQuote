// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RedshiftHandler handles cost estimation for AWS Redshift clusters.
type RedshiftHandler struct {
	*handlers.BaseHandler
}

// NewRedshiftHandler creates a new Redshift handler.
func NewRedshiftHandler() *RedshiftHandler {
	return &RedshiftHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_redshift_cluster",
			[]string{"node_type", "region", "number_of_nodes"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Redshift cluster.
// It extracts the node type, node count, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *RedshiftHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract node type (dc2.large, ra3.xlplus, etc.).
	nodeType, ok := getStringValue(resourceConfig, "node_type")
	if !ok || nodeType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: node_type",
		}, nil
	}

	// Extract number of nodes.
	numberOfNodes := h.extractNumberOfNodes(resourceConfig)
	if numberOfNodes <= 0 {
		numberOfNodes = 1 // Default to 1 node if not specified
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build lookup request for Redshift pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "redshift",
		SKU:      nodeType,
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
			Details:    fmt.Sprintf("pricing not found for Redshift node type %s in region %s", nodeType, region),
		}, nil
	}

	// Calculate monthly cost per node.
	monthlyCostPerNode := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per node × number of nodes.
	totalCost := monthlyCostPerNode * float64(numberOfNodes)

	// Add storage costs for managed storage (ra3 nodes).
	// ra3 nodes use managed storage which is billed separately.
	if h.isRA3NodeType(nodeType) {
		storageCost := h.calculateStorageCost(ctx, resourceConfig, lookupEngine, region)
		totalCost += storageCost
	}

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Redshift Cluster: Node Type: %s, Node Count: %d, Region: %s", nodeType, numberOfNodes, region)
	if h.isRA3NodeType(nodeType) {
		details += " (RA3 with managed storage)"
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractNumberOfNodes extracts the number of nodes from the resource configuration.
func (h *RedshiftHandler) extractNumberOfNodes(resourceConfig map[string]interface{}) int {
	// Try number_of_nodes attribute.
	if numNodes, ok := getStringValue(resourceConfig, "number_of_nodes"); ok {
		if numNodesInt, err := strconv.Atoi(numNodes); err == nil && numNodesInt > 0 {
			return numNodesInt
		}
	}

	// Try numeric value directly.
	if numNodes, ok := resourceConfig["number_of_nodes"]; ok {
		switch v := numNodes.(type) {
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

// isRA3NodeType checks if the node type is an RA3 node type (uses managed storage).
func (h *RedshiftHandler) isRA3NodeType(nodeType string) bool {
	nodeType = strings.ToLower(nodeType)
	return strings.HasPrefix(nodeType, "ra3.")
}

// calculateStorageCost calculates the storage cost for RA3 nodes.
// RA3 nodes use managed storage which is billed separately.
func (h *RedshiftHandler) calculateStorageCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) float64 {
	// Extract allocated storage (optional, may not be specified).
	var allocatedStorage int
	if storage, ok := getStringValue(resourceConfig, "allocated_storage"); ok {
		if storageInt, err := strconv.Atoi(storage); err == nil && storageInt > 0 {
			allocatedStorage = storageInt
		}
	} else if storage, ok := resourceConfig["allocated_storage"]; ok {
		switch v := storage.(type) {
		case int:
			if v > 0 {
				allocatedStorage = v
			}
		case int64:
			if v > 0 {
				allocatedStorage = int(v)
			}
		case float64:
			if v > 0 {
				allocatedStorage = int(v)
			}
		}
	}

	// If no storage specified, return 0 (storage will be usage-based).
	if allocatedStorage <= 0 {
		return 0
	}

	// Look up storage pricing for Redshift managed storage.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "redshift",
		SKU:      "managed-storage",
		Region:   region,
	}

	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil || !result.Found {
		return 0
	}

	// Calculate storage cost: price per GB-month * allocated storage.
	unit := strings.ToLower(result.Price.Unit)
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return result.Price.Amount * float64(allocatedStorage)
	}

	// Handle per GB-hour pricing (convert to monthly).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return result.Price.Amount * float64(allocatedStorage) * 730
	}

	// Default: assume per GB-month.
	return result.Price.Amount * float64(allocatedStorage)
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *RedshiftHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zone (extract region from AZ).
	if az, ok := getStringValue(resourceConfig, "availability_zone"); ok && az != "" {
		az = strings.TrimSpace(az)
		lastDash := strings.LastIndex(az, "-")
		if lastDash > 0 {
			for i := lastDash + 1; i < len(az); i++ {
				if az[i] < '0' || az[i] > '9' {
					return az[:i]
				}
			}
			return az
		}
		parts := strings.Split(az, "-")
		if len(parts) >= 3 {
			return strings.Join(parts[:3], "-")
		}
	}

	// Try provider config.
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *RedshiftHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
