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

// DocumentDBInstanceHandler handles cost estimation for AWS DocumentDB cluster instances.
type DocumentDBInstanceHandler struct {
	*handlers.BaseHandler
}

// NewDocumentDBInstanceHandler creates a new DocumentDB cluster instance handler.
func NewDocumentDBInstanceHandler() *DocumentDBInstanceHandler {
	return &DocumentDBInstanceHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_docdb_cluster_instance",
			[]string{"instance_class", "region"},
			[]string{"io_requests", "backup_storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS DocumentDB cluster instance.
// It extracts the instance class and region from the resource configuration
// and looks up pricing from the lookup engine.
func (h *DocumentDBInstanceHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Build SKU for DocumentDB cluster instance pricing lookup.
	// DocumentDB SKU format: "instanceClass" or "instanceClass-docdb"
	sku := instanceClass

	// Build lookup request.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "docdb",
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
		// Try with docdb suffix.
		req.SKU = fmt.Sprintf("%s-docdb", instanceClass)
		result, err = lookupEngine.Lookup(ctx, req)
		if err == nil && result.Found {
			// Found with docdb suffix.
		} else {
			return &handlers.Estimate{
				Cost:       0,
				Confidence: handlers.ConfidenceUnknown,
				Source:     lookup.SourceUnknown,
				Details:    fmt.Sprintf("pricing not found for DocumentDB cluster instance class %s in region %s", instanceClass, region),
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

	details := fmt.Sprintf("DocumentDB Cluster Instance: %s, Region: %s", instanceClass, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *DocumentDBInstanceHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *DocumentDBInstanceHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
