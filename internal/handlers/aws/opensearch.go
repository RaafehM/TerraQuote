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

// OpenSearchHandler handles cost estimation for AWS OpenSearch domains.
type OpenSearchHandler struct {
	*handlers.BaseHandler
}

// NewOpenSearchHandler creates a new OpenSearch handler.
func NewOpenSearchHandler() *OpenSearchHandler {
	return &OpenSearchHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_opensearch_domain",
			[]string{"instance_type", "instance_count", "region"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS OpenSearch domain.
// It extracts the instance type, instance count, storage, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *OpenSearchHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type and count from cluster_config.
	instanceType, instanceCount := h.extractInstanceTypeAndCount(resourceConfig)
	if instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_type (must be specified in cluster_config)",
		}, nil
	}

	if instanceCount <= 0 {
		instanceCount = 1 // Default to 1 instance if not specified
	}

	// Extract storage from ebs_options.
	storageGB := h.extractStorageGB(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build lookup request for OpenSearch instance pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "opensearch",
		SKU:      instanceType,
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
			Details:    fmt.Sprintf("pricing not found for OpenSearch instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Calculate monthly cost per instance.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total instance cost = cost per instance × number of instances.
	totalInstanceCost := monthlyCostPerInstance * float64(instanceCount)

	// Add storage costs if applicable.
	var storageCost float64
	if storageGB > 0 {
		storageCost = h.calculateStorageCost(ctx, resourceConfig, lookupEngine, region, storageGB)
	}

	totalCost := totalInstanceCost + storageCost

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("OpenSearch Domain: Instance Type: %s, Instance Count: %d, Region: %s", instanceType, instanceCount, region)
	if storageCost > 0 {
		details += fmt.Sprintf(", Storage: %d GB (Cost: $%.2f/month)", storageGB, storageCost)
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceTypeAndCount extracts the instance type and count from cluster_config.
func (h *OpenSearchHandler) extractInstanceTypeAndCount(resourceConfig map[string]interface{}) (string, int) {
	// Try cluster_config block.
	if clusterConfig, ok := resourceConfig["cluster_config"].(map[string]interface{}); ok {
		// Extract instance_type.
		instanceType := ""
		if it, ok := getStringValue(clusterConfig, "instance_type"); ok && it != "" {
			instanceType = it
		}

		// Extract instance_count.
		instanceCount := 1
		if count, ok := getStringValue(clusterConfig, "instance_count"); ok {
			if countInt, err := strconv.Atoi(count); err == nil && countInt > 0 {
				instanceCount = countInt
			}
		} else if count, ok := clusterConfig["instance_count"]; ok {
			switch v := count.(type) {
			case int:
				if v > 0 {
					instanceCount = v
				}
			case int64:
				if v > 0 {
					instanceCount = int(v)
				}
			case float64:
				if v > 0 {
					instanceCount = int(v)
				}
			}
		}

		if instanceType != "" {
			return instanceType, instanceCount
		}
	}

	// Try direct attributes (fallback).
	if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
		instanceCount := 1
		if count, ok := getStringValue(resourceConfig, "instance_count"); ok {
			if countInt, err := strconv.Atoi(count); err == nil && countInt > 0 {
				instanceCount = countInt
			}
		}
		return instanceType, instanceCount
	}

	return "", 0
}

// extractStorageGB extracts the storage size in GB from ebs_options.
func (h *OpenSearchHandler) extractStorageGB(resourceConfig map[string]interface{}) int {
	// Try ebs_options block.
	if ebsOptions, ok := resourceConfig["ebs_options"].(map[string]interface{}); ok {
		// Check if EBS is enabled.
		if ebsEnabled, ok := getStringValue(ebsOptions, "ebs_enabled"); ok {
			if ebsEnabled == "false" || ebsEnabled == "0" {
				return 0 // EBS not enabled
			}
		} else if ebsEnabled, ok := ebsOptions["ebs_enabled"].(bool); ok && !ebsEnabled {
			return 0 // EBS not enabled
		}

		// Extract volume_size.
		if volumeSize, ok := getStringValue(ebsOptions, "volume_size"); ok {
			if sizeInt, err := strconv.Atoi(volumeSize); err == nil && sizeInt > 0 {
				return sizeInt
			}
		} else if volumeSize, ok := ebsOptions["volume_size"]; ok {
			switch v := volumeSize.(type) {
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
	}

	return 0
}

// calculateStorageCost calculates the storage cost for OpenSearch EBS volumes.
func (h *OpenSearchHandler) calculateStorageCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string, storageGB int) float64 {
	// Extract volume type from ebs_options (defaults to gp3).
	volumeType := "gp3"
	if ebsOptions, ok := resourceConfig["ebs_options"].(map[string]interface{}); ok {
		if vt, ok := getStringValue(ebsOptions, "volume_type"); ok && vt != "" {
			volumeType = strings.ToLower(vt)
		}
	}

	// Look up EBS storage pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ebs",
		SKU:      volumeType,
		Region:   region,
	}

	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil || !result.Found {
		// If EBS pricing not found, try generic storage pricing.
		req.Service = "opensearch"
		req.SKU = "storage"
		result, err = lookupEngine.Lookup(ctx, req)
		if err != nil || !result.Found {
			return 0
		}
	}

	// Calculate storage cost: price per GB-month * storage size.
	unit := strings.ToLower(result.Price.Unit)
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "mo") || strings.Contains(unit, "month")) {
		return result.Price.Amount * float64(storageGB)
	}

	// Handle per GB-hour pricing (convert to monthly).
	if strings.Contains(unit, "gb") && (strings.Contains(unit, "hr") || strings.Contains(unit, "hour")) {
		return result.Price.Amount * float64(storageGB) * 730
	}

	// Default: assume per GB-month.
	return result.Price.Amount * float64(storageGB)
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *OpenSearchHandler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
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
func (h *OpenSearchHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
