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

// RDSHandler handles cost estimation for AWS RDS database instances.
type RDSHandler struct {
	*handlers.BaseHandler
}

// NewRDSHandler creates a new RDS handler.
func NewRDSHandler() *RDSHandler {
	return &RDSHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_db_instance",
			[]string{"instance_class", "engine", "region"},
			[]string{"io_requests", "backup_storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS RDS database instance.
// It extracts the instance class, engine, and region from the resource configuration.
// and looks up pricing from the lookup engine.
func (h *RDSHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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
	engine := h.extractEngine(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build SKU for RDS pricing lookup.
	// RDS SKU format: "instanceClass-engine" or just "instanceClass"
	sku := instanceClass
	if engine != "" {
		sku = fmt.Sprintf("%s-%s", instanceClass, engine)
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
					Details:    fmt.Sprintf("pricing not found for RDS instance class %s (engine: %s) in region %s", instanceClass, engine, region),
				}, nil
			}
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("pricing not found for RDS instance class %s in region %s", instanceClass, region),
			}, nil
		}
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("RDS Instance: %s, Engine: %s, Region: %s", instanceClass, engine, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractEngine extracts the RDS engine from the resource configuration.
// Returns empty string if not found.
func (h *RDSHandler) extractEngine(resourceConfig map[string]interface{}) string {
	if engine, ok := getStringValue(resourceConfig, "engine"); ok && engine != "" {
		return engine
	}

	// Engine might be specified in engine_version (e.g., "mysql", "postgres")
	if engineVersion, ok := getStringValue(resourceConfig, "engine_version"); ok && engineVersion != "" {
		// Extract engine from version string (e.g., "5.7.mysql_aurora.2.07.2" -> "mysql")
		// This is a simplified extraction.
		parts := []string{"mysql", "postgres", "mariadb", "oracle", "sqlserver"}
		for _, part := range parts {
			if contains(engineVersion, part) {
				return part
			}
		}
	}

	return ""
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *RDSHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
// Reuses the same logic as EC2 handler.
func (h *RDSHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}

// contains checks if a string contains a substring (case-insensitive).
func contains(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}
