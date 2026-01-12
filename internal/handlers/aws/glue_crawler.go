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

// GlueCrawlerHandler handles cost estimation for AWS Glue crawlers.
// Glue crawlers charge per DPU (Data Processing Unit) hour, similar to Glue jobs.
type GlueCrawlerHandler struct {
	*handlers.BaseHandler
}

// NewGlueCrawlerHandler creates a new Glue crawler handler.
func NewGlueCrawlerHandler() *GlueCrawlerHandler {
	return &GlueCrawlerHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_glue_crawler",
			[]string{"region"},
			[]string{"dpu_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Glue crawler.
// It extracts DPU allocation and region from the resource configuration.
// Note: Actual costs depend on dpu_hours from usage profile.
func (h *GlueCrawlerHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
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
			Details:    fmt.Sprintf("Glue Crawler - Region: %s. DPU count not available in config. Provide a usage profile with dpu_hours to estimate costs", region),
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
		// Note: Actual cost depends on crawler execution time (usage-based).
		hoursPerMonth := 730.0
		baseCost := float64(dpuCount) * 0.44 * hoursPerMonth

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated cost for %d DPU in %s (using standard pricing: ~$0.44/DPU/hour). Actual cost depends on crawler execution time", dpuCount, region),
		}, nil
	}

	// Calculate monthly cost: dpu_count × dpu_hourly_price × hours_per_month
	// Note: This assumes 24/7 operation. Actual cost depends on crawler execution time.
	hoursPerMonth := 730.0
	monthlyCost := float64(dpuCount) * result.Price.Amount * hoursPerMonth

	// Determine confidence based on source.
	confidence := handlers.ConfidenceEstimate // Always estimate since actual cost depends on execution time

	details := fmt.Sprintf("Glue Crawler - DPUs: %d, Region: %s. Actual cost depends on crawler execution time (provide dpu_hours in usage profile)", dpuCount, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractDPUCount extracts the DPU count from the resource configuration.
func (h *GlueCrawlerHandler) extractDPUCount(resourceConfig map[string]interface{}) (int, bool) {
	// Try "classifiers" or "schema_change_policy" blocks for DPU configuration.
	// Most commonly, crawlers use default DPU allocation (typically 2 DPUs).

	// Try "classifiers" block.
	if classifiers, ok := resourceConfig["classifiers"].([]interface{}); ok && len(classifiers) > 0 {
		// Default to 2 DPUs for crawlers with classifiers.
		return 2, true
	}

	// Try "schema_change_policy" block.
	if _, ok := resourceConfig["schema_change_policy"]; ok {
		// Default to 2 DPUs for crawlers with schema change policy.
		return 2, true
	}

	// Try explicit "dpu_count" or "allocated_capacity" if available.
	if dpu, ok := getStringValue(resourceConfig, "dpu_count"); ok {
		if dpuInt, err := strconv.Atoi(dpu); err == nil && dpuInt > 0 {
			return dpuInt, true
		}
	}

	if capacity, ok := getStringValue(resourceConfig, "allocated_capacity"); ok {
		if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
			return capacityInt, true
		}
	}

	// Try numeric value directly.
	if dpu, ok := resourceConfig["dpu_count"]; ok {
		switch v := dpu.(type) {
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

	// Default: crawlers typically use 2 DPUs by default.
	// Return false to indicate DPU count is not explicitly configured.
	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *GlueCrawlerHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
