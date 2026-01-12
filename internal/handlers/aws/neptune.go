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

// NeptuneHandler handles cost estimation for AWS Neptune clusters.
type NeptuneHandler struct {
	*handlers.BaseHandler
}

// NewNeptuneHandler creates a new Neptune handler.
func NewNeptuneHandler() *NeptuneHandler {
	return &NeptuneHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_neptune_cluster",
			[]string{"instance_class", "region"},
			[]string{"io_requests", "backup_storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Neptune cluster.
// It extracts the instance class, instance count, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *NeptuneHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance class from cluster instances.
	// For Neptune clusters, instance class is typically specified in cluster instances.
	instanceClass, instanceCount := h.extractInstanceClassAndCount(resourceConfig)
	if instanceClass == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_class (must be specified in cluster instances)",
		}, nil
	}

	if instanceCount <= 0 {
		instanceCount = 1 // Default to 1 instance if not specified
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build SKU for Neptune pricing lookup.
	// Neptune SKU format: "instanceClass" or "instanceClass-neptune"
	sku := instanceClass

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "neptune",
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
		// Try with neptune suffix.
		req.SKU = fmt.Sprintf("%s-neptune", instanceClass)
		result, err = lookupEngine.Lookup(ctx, req)
		if err == nil && result.Found {
			// Found with neptune suffix.
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("pricing not found for Neptune instance class %s in region %s", instanceClass, region),
			}, nil
		}
	}

	// Calculate monthly cost per instance.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per instance × number of instances.
	totalCost := monthlyCostPerInstance * float64(instanceCount)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Neptune Cluster: Instance Class: %s, Instance Count: %d, Region: %s", instanceClass, instanceCount, region)

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceClassAndCount extracts the instance class and count from cluster instances.
// For Neptune clusters, instance class is typically specified in aws_neptune_cluster_instance resources,
// but we can also try to extract it from the cluster configuration if available.
func (h *NeptuneHandler) extractInstanceClassAndCount(resourceConfig map[string]interface{}) (string, int) {
	// Try to get instance class from cluster configuration directly (if specified).
	if instanceClass, ok := getStringValue(resourceConfig, "instance_class"); ok && instanceClass != "" {
		// Try to get instance count.
		instanceCount := 1
		if count, ok := getStringValue(resourceConfig, "instance_count"); ok {
			if countInt, err := strconv.Atoi(count); err == nil && countInt > 0 {
				instanceCount = countInt
			}
		}
		return instanceClass, instanceCount
	}

	// Try to extract from cluster_instances (if available in the config).
	if clusterInstances, ok := resourceConfig["cluster_instances"].([]interface{}); ok && len(clusterInstances) > 0 {
		// Get instance class from first instance.
		if firstInstance, ok := clusterInstances[0].(map[string]interface{}); ok {
			if instanceClass, ok := getStringValue(firstInstance, "instance_class"); ok && instanceClass != "" {
				return instanceClass, len(clusterInstances)
			}
		}
	}

	// Try to get from cluster_instance_class attribute.
	if instanceClass, ok := getStringValue(resourceConfig, "cluster_instance_class"); ok && instanceClass != "" {
		instanceCount := 1
		if count, ok := getStringValue(resourceConfig, "cluster_instance_count"); ok {
			if countInt, err := strconv.Atoi(count); err == nil && countInt > 0 {
				instanceCount = countInt
			}
		}
		return instanceClass, instanceCount
	}

	return "", 0
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *NeptuneHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zones (extract region from first AZ).
	if azs, ok := resourceConfig["availability_zones"].([]interface{}); ok && len(azs) > 0 {
		if az, ok := azs[0].(string); ok && az != "" {
			az = strings.TrimSpace(az)
			// Extract region from availability zone (e.g., "us-east-1a" -> "us-east-1").
			lastDash := strings.LastIndex(az, "-")
			if lastDash > 0 {
				for i := lastDash + 1; i < len(az); i++ {
					if az[i] < '0' || az[i] > '9' {
						return az[:i]
					}
				}
				// No letter found, return the full string up to last dash + number.
				parts := strings.Split(az, "-")
				if len(parts) >= 3 {
					return strings.Join(parts[:3], "-")
				}
			}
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
func (h *NeptuneHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
