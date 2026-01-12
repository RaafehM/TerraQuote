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

// KinesisAnalyticsV2Handler handles cost estimation for AWS Kinesis Analytics V2 applications.
// Kinesis Analytics V2 charges per KPU (Kinesis Processing Unit) hour, similar to Kinesis Analytics.
type KinesisAnalyticsV2Handler struct {
	*handlers.BaseHandler
}

// NewKinesisAnalyticsV2Handler creates a new Kinesis Analytics V2 handler.
func NewKinesisAnalyticsV2Handler() *KinesisAnalyticsV2Handler {
	return &KinesisAnalyticsV2Handler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_kinesisanalyticsv2_application",
			[]string{"region"},
			[]string{"kpu_hours"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Kinesis Analytics V2 application.
// It extracts the KPU count and region from the resource configuration.
// Note: Actual costs depend on kpu_hours from usage profile.
func (h *KinesisAnalyticsV2Handler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Try to extract KPU count from application configuration.
	kpuCount, ok := h.extractKPUCount(resourceConfig)
	if !ok {
		// KPU count is typically not available in Terraform config.
		// Return an estimate indicating usage data is needed.
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("Kinesis Analytics V2 Application - Region: %s. KPU count not available in config. Provide a usage profile with kpu_hours to estimate costs", region),
		}, nil
	}

	// Build lookup request for Kinesis Analytics V2 pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "kinesisanalytics",
		SKU:      "kpu-hour",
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
		// Provide a base estimate using standard Kinesis Analytics pricing.
		// Kinesis Analytics V2: ~$0.11 per KPU per hour = ~$80.30 per KPU per month
		hoursPerMonth := 730.0
		baseCost := float64(kpuCount) * 0.11 * hoursPerMonth

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated cost for %d KPU in %s (using standard pricing: ~$0.11/KPU/hour)", kpuCount, region),
		}, nil
	}

	// Calculate monthly cost: kpu_count × kpu_hourly_price × hours_per_month
	hoursPerMonth := 730.0
	monthlyCost := float64(kpuCount) * result.Price.Amount * hoursPerMonth

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Kinesis Analytics V2 Application - KPUs: %d, Region: %s", kpuCount, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractKPUCount extracts the KPU count from the resource configuration.
// KPU count is typically found in the application configuration or runtime environment.
func (h *KinesisAnalyticsV2Handler) extractKPUCount(resourceConfig map[string]interface{}) (int, bool) {
	// Try "parallelism" attribute (Kinesis Analytics V2 uses parallelism to determine KPUs).
	if parallelism, ok := getStringValue(resourceConfig, "parallelism"); ok {
		if parallelismInt, err := strconv.Atoi(parallelism); err == nil && parallelismInt > 0 {
			// Parallelism typically maps 1:1 to KPUs.
			return parallelismInt, true
		}
	}

	// Try "parallelism_config" block.
	if parallelismConfig, ok := resourceConfig["parallelism_config"].(map[string]interface{}); ok {
		if parallelism, ok := getStringValue(parallelismConfig, "parallelism"); ok {
			if parallelismInt, err := strconv.Atoi(parallelism); err == nil && parallelismInt > 0 {
				return parallelismInt, true
			}
		}
		if count, ok := getStringValue(parallelismConfig, "count"); ok {
			if countInt, err := strconv.Atoi(count); err == nil && countInt > 0 {
				return countInt, true
			}
		}
	}

	// Try "kpu_count" or "kinesis_processing_units" attribute.
	if kpu, ok := getStringValue(resourceConfig, "kpu_count"); ok {
		if kpuInt, err := strconv.Atoi(kpu); err == nil && kpuInt > 0 {
			return kpuInt, true
		}
	}

	if kpu, ok := getStringValue(resourceConfig, "kinesis_processing_units"); ok {
		if kpuInt, err := strconv.Atoi(kpu); err == nil && kpuInt > 0 {
			return kpuInt, true
		}
	}

	// Try numeric value directly.
	if kpu, ok := resourceConfig["kpu_count"]; ok {
		switch v := kpu.(type) {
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

	// Try to extract from compute_configuration block.
	if computeConfig, ok := resourceConfig["compute_configuration"].(map[string]interface{}); ok {
		if kpu, ok := getStringValue(computeConfig, "kpu_count"); ok {
			if kpuInt, err := strconv.Atoi(kpu); err == nil && kpuInt > 0 {
				return kpuInt, true
			}
		}
		if parallelism, ok := getStringValue(computeConfig, "parallelism"); ok {
			if parallelismInt, err := strconv.Atoi(parallelism); err == nil && parallelismInt > 0 {
				return parallelismInt, true
			}
		}
	}

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *KinesisAnalyticsV2Handler) extractRegion(resourceConfig map[string]interface{}) string {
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
