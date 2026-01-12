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

// RDSClusterHandler handles cost estimation for AWS RDS clusters (Aurora).
type RDSClusterHandler struct {
	*handlers.BaseHandler
}

// NewRDSClusterHandler creates a new RDS cluster handler.
func NewRDSClusterHandler() *RDSClusterHandler {
	return &RDSClusterHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_rds_cluster",
			[]string{"engine", "instance_class", "region"},
			[]string{"io_requests", "backup_storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS RDS cluster.
// It extracts the engine, instance class, instance count, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *RDSClusterHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract engine (aurora, aurora-mysql, aurora-postgresql).
	engine := h.extractEngine(resourceConfig)
	if engine == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: engine",
		}, nil
	}

	// Extract instance class from cluster instances.
	// For Aurora clusters, instance class is typically specified in cluster instances.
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

	// Build SKU for RDS cluster pricing lookup.
	// Aurora SKU format: "instanceClass-engine" or "instanceClass-aurora"
	sku := instanceClass
	if engine != "" {
		// Normalize engine name for SKU (aurora-mysql -> aurora, aurora-postgresql -> aurora)
		normalizedEngine := h.normalizeAuroraEngine(engine)
		sku = fmt.Sprintf("%s-%s", instanceClass, normalizedEngine)
	}

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "rds",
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
		// Try without engine in SKU.
		if engine != "" {
			req.SKU = instanceClass
			result, err = lookupEngine.Lookup(ctx, req)
			if err == nil && result.Found {
				// Found with instance class only.
			} else {
				return &handlers.Estimate{
					Cost:       0,
					Confidence: handlers.ConfidenceUnknown,
					Source:     lookup.SourceUnknown,
					Details:    fmt.Sprintf("pricing not found for RDS cluster instance class %s (engine: %s) in region %s", instanceClass, engine, region),
				}, nil
			}
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("pricing not found for RDS cluster instance class %s in region %s", instanceClass, region),
			}, nil
		}
	}

	// Calculate monthly cost per instance.
	monthlyCostPerInstance := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Total cost = cost per instance × number of instances.
	totalCost := monthlyCostPerInstance * float64(instanceCount)

	// Add storage costs if applicable.
	storageCost := h.calculateStorageCost(ctx, resourceConfig, lookupEngine, region)
	totalCost += storageCost

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("RDS Cluster: Engine: %s, Instance Class: %s, Instance Count: %d, Region: %s", engine, instanceClass, instanceCount, region)
	if storageCost > 0 {
		details += fmt.Sprintf(", Storage Cost: $%.2f/month", storageCost)
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEngine extracts the RDS cluster engine from the resource configuration.
func (h *RDSClusterHandler) extractEngine(resourceConfig map[string]interface{}) string {
	if engine, ok := getStringValue(resourceConfig, "engine"); ok && engine != "" {
		return engine
	}

	// Engine might be specified in engine_version (e.g., "aurora-mysql", "aurora-postgresql")
	if engineVersion, ok := getStringValue(resourceConfig, "engine_version"); ok && engineVersion != "" {
		// Extract engine from version string.
		engineVersion = strings.ToLower(engineVersion)
		// Check for aurora-mysql first (more specific)
		if strings.Contains(engineVersion, "aurora-mysql") || (strings.Contains(engineVersion, "mysql") && strings.Contains(engineVersion, "aurora")) {
			return "aurora-mysql"
		}
		if strings.Contains(engineVersion, "aurora-postgresql") || (strings.Contains(engineVersion, "postgres") && strings.Contains(engineVersion, "aurora")) {
			return "aurora-postgresql"
		}
		if strings.Contains(engineVersion, "aurora") {
			return "aurora"
		}
		if strings.Contains(engineVersion, "mysql") {
			return "aurora-mysql"
		}
		if strings.Contains(engineVersion, "postgres") {
			return "aurora-postgresql"
		}
	}

	return ""
}

// extractInstanceClassAndCount extracts the instance class and count from cluster instances.
// For Aurora clusters, instance class is typically specified in aws_rds_cluster_instance resources,
// but we can also try to extract it from the cluster configuration if available.
func (h *RDSClusterHandler) extractInstanceClassAndCount(resourceConfig map[string]interface{}) (string, int) {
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

// normalizeAuroraEngine normalizes Aurora engine names for SKU lookup.
// aurora-mysql and aurora-postgresql both use "aurora" in the SKU.
func (h *RDSClusterHandler) normalizeAuroraEngine(engine string) string {
	engine = strings.ToLower(engine)
	if strings.Contains(engine, "aurora") {
		return "aurora"
	}
	return engine
}

// calculateStorageCost calculates the storage cost for the RDS cluster.
func (h *RDSClusterHandler) calculateStorageCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine, region string) float64 {
	// Extract allocated storage.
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

	if allocatedStorage <= 0 {
		return 0
	}

	// Look up storage pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "rds",
		SKU:      "storage",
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
func (h *RDSClusterHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *RDSClusterHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
