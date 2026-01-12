// Package aws provides AWS resource handlers for cost estimation.
package aws

import (
	"context"
	"fmt"
	"strconv"

	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// GlueHandler handles cost estimation for AWS Glue jobs.
// Glue charges per DPU (Data Processing Unit) hour.
type GlueHandler struct {
	*handlers.BaseHandler
}

// NewGlueHandler creates a new Glue job handler.
func NewGlueHandler() *GlueHandler {
	return &GlueHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_glue_job",
			[]string{"region"},
			[]string{"dpu_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Glue job.
// It extracts DPU allocation and region from the resource configuration.
// Note: Actual costs depend on dpu_hours from usage profile.
func (h *GlueHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract DPU allocation.
	dpuCount, ok := h.extractDPUCount(resourceConfig)
	if !ok {
		// DPU count is typically not available in Terraform config.
		// Return an estimate indicating usage data is needed.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Glue Job - Region: %s. DPU count not available in config. Provide a usage profile with dpu_hours to estimate costs", region),
		}, nil
	}

	// Build lookup request for Glue pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "glue",
		SKU:      "dpu-hour",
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
		// Provide a base estimate using standard Glue pricing.
		// Glue: ~$0.44 per DPU per hour = ~$321.20 per DPU per month (if running 24/7)
		// Note: Actual cost depends on job execution time (usage-based).
		hoursPerMonth := 730.0
		baseCost := float64(dpuCount) * 0.44 * hoursPerMonth

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated cost for %d DPU in %s (using standard pricing: ~$0.44/DPU/hour). Actual cost depends on job execution time", dpuCount, region),
		}, nil
	}

	// Calculate monthly cost: dpu_count × dpu_hourly_price × hours_per_month
	// Note: This assumes 24/7 operation. Actual cost depends on job execution time.
	hoursPerMonth := 730.0
	monthlyCost := float64(dpuCount) * result.Price.Amount * hoursPerMonth

	// Determine confidence based on source.
	confidence := handlers.ConfidenceEstimate // Always estimate since actual cost depends on execution time
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Glue Job - DPUs: %d, Region: %s. Actual cost depends on job execution time (provide dpu_hours in usage profile)", dpuCount, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractDPUCount extracts the DPU count from the resource configuration.
func (h *GlueHandler) extractDPUCount(resourceConfig map[string]interface{}) (int, bool) {
	// Try "allocated_capacity" attribute (legacy).
	if capacity, ok := getStringValue(resourceConfig, "allocated_capacity"); ok {
		if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
			return capacityInt, true
		}
	}

	// Try "max_capacity" attribute.
	if capacity, ok := getStringValue(resourceConfig, "max_capacity"); ok {
		if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
			return capacityInt, true
		}
	}

	// Try numeric value directly.
	if capacity, ok := resourceConfig["allocated_capacity"]; ok {
		switch v := capacity.(type) {
		case int:
			if v > 0 {
				return v, true
			}
		case int64:
			if v > 0 {
				return int(v), true
			}
		case float64:
			if v > 0 {
				return int(v), true
			}
		}
	}

	if capacity, ok := resourceConfig["max_capacity"]; ok {
		switch v := capacity.(type) {
		case int:
			if v > 0 {
				return v, true
			}
		case int64:
			if v > 0 {
				return int(v), true
			}
		case float64:
			if v > 0 {
				return int(v), true
			}
		}
	}

	// Try command block for DPU configuration.
	if command, ok := resourceConfig["command"].(map[string]interface{}); ok {
		if capacity, ok := getStringValue(command, "allocated_capacity"); ok {
			if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
				return capacityInt, true
			}
		}
	}

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *GlueHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
