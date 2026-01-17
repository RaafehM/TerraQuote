// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strings"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// RDSClusterInstanceHandler handles cost estimation for AWS RDS cluster instances.
type RDSClusterInstanceHandler struct {
	*handlers.BaseHandler
}

// NewRDSClusterInstanceHandler creates a new RDS cluster instance handler.
func NewRDSClusterInstanceHandler() *RDSClusterInstanceHandler {
	return &RDSClusterInstanceHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_rds_cluster_instance",
			[]string{"instance_class", "engine", "region"},
			[]string{"io_requests", "backup_storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS RDS cluster instance.
// It extracts the instance class, engine, and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *RDSClusterInstanceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance class.
	instanceClass, ok := getStringValue(resourceConfig, "instance_class")
	if !ok || instanceClass == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_class",
		}, nil
	}

	// Extract engine (optional, but helps with pricing lookup).
	// For cluster instances, engine is typically inherited from the cluster.
	engine := h.extractEngine(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build lookup request.
	// Try with engine first if specified, then fall back to instance class only.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "rds",
		Region:   region,
	}

	// Build SKU for RDS cluster instance pricing lookup.
	// Aurora SKU format: "instanceClass-aurora" or just "instanceClass"
	var result *lookup.Result
	var err error
	if engine != "" {
		// Normalize engine name for SKU (aurora-mysql -> aurora, aurora-postgresql -> aurora)
		normalizedEngine := h.normalizeAuroraEngine(engine)
		req.SKU = fmt.Sprintf("%s-%s", instanceClass, normalizedEngine)
		result, err = lookupEngine.Lookup(ctx, req)
		if err == nil && result.Found {
			// Found with engine.
		} else {
			// Try without engine.
			req.SKU = instanceClass
			result, err = lookupEngine.Lookup(ctx, req)
		}
	} else {
		// Try instance class directly.
		req.SKU = instanceClass
		result, err = lookupEngine.Lookup(ctx, req)
	}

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
			Details:    fmt.Sprintf("pricing not found for RDS cluster instance class %s (engine: %s) in region %s", instanceClass, engine, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("RDS Cluster Instance: %s, Engine: %s, Region: %s", instanceClass, engine, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEngine extracts the RDS cluster instance engine from the resource configuration.
// For cluster instances, engine is typically inherited from the cluster.
func (h *RDSClusterInstanceHandler) extractEngine(resourceConfig map[string]interface{}) string {
	if engine, ok := getStringValue(resourceConfig, "engine"); ok && engine != "" {
		return engine
	}

	// Try to get engine from cluster reference.
	if clusterIdentifier, ok := getStringValue(resourceConfig, "cluster_identifier"); ok && clusterIdentifier != "" {
		// Engine would be inherited from cluster, but we can't access it here.
		// Return empty and let the pricing lookup try without engine.
		_ = clusterIdentifier // Placeholder for future cluster-based engine detection
	}

	// Engine might be specified in engine_version.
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

// normalizeAuroraEngine normalizes Aurora engine names for SKU lookup.
// aurora-mysql and aurora-postgresql both use "aurora" in the SKU.
func (h *RDSClusterInstanceHandler) normalizeAuroraEngine(engine string) string {
	engine = strings.ToLower(engine)
	if strings.Contains(engine, "aurora") {
		return "aurora"
	}
	return engine
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *RDSClusterInstanceHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *RDSClusterInstanceHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
