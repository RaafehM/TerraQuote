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

// LambdaHandler handles cost estimation for AWS Lambda functions.
// Note: This handler estimates base costs only. Usage-based costs (invocations, duration)
// will be handled in US-1.4 (Usage-Based Cost Modeling).
type LambdaHandler struct {
	*handlers.BaseHandler
}

// NewLambdaHandler creates a new Lambda handler.
func NewLambdaHandler() *LambdaHandler {
	return &LambdaHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_lambda_function",
			[]string{"memory_size", "region"},
			[]string{"invocations", "duration_gb_seconds"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Lambda function.
// It extracts the memory allocation and region from the resource configuration.
// This provides a base cost estimate; actual costs depend on invocations and duration.
func (h *LambdaHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract memory size in MB.
	memorySize, ok := h.extractMemorySize(resourceConfig)
	if !ok || memorySize <= 0 {
		// Default to 128 MB if not specified (AWS Lambda default).
		memorySize = 128
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS Lambda pricing uses service="lambda", SKU=memorySize, Region=region.
	// For MVP, we'll use a simplified pricing model based on memory allocation.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "lambda",
		SKU:      fmt.Sprintf("%dMB", memorySize),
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
		// If no specific pricing found, provide a base estimate based on memory.
		// Lambda charges $0.0000166667 per GB-second, so for 128MB (0.125GB) running 24/7:
		// Monthly cost = 0.0000166667 * 0.125 * 2592000 seconds = ~$5.40/month
		// This is a rough estimate for always-on functions.
		baseCost := h.estimateBaseCost(memorySize)

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for %dMB memory (actual cost depends on invocations and duration)", memorySize),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit, memorySize)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Memory: %d MB, Region: %s (base cost only; usage costs not included)", memorySize, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractMemorySize extracts the memory size in MB from the resource configuration.
func (h *LambdaHandler) extractMemorySize(resourceConfig map[string]interface{}) (int, bool) {
	// Try "memory_size" attribute first.
	if memory, ok := getStringValue(resourceConfig, "memory_size"); ok {
		if memoryInt, err := strconv.Atoi(memory); err == nil && memoryInt > 0 {
			return memoryInt, true
		}
	}

	// Try numeric value directly.
	if memory, ok := resourceConfig["memory_size"]; ok {
		switch v := memory.(type) {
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

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *LambdaHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost for Lambda.
// Lambda pricing is typically per GB-second, so we need to estimate based on memory.
func (h *LambdaHandler) calculateMonthlyCost(amount float64, unit string, memorySizeMB int) float64 {
	// Convert memory from MB to GB.
	memorySizeGB := float64(memorySizeMB) / 1024.0

	// Handle per GB-second pricing (standard Lambda pricing).
	// For base cost estimate, assume 24/7 operation: 2592000 seconds per month.
	if unit == "GB-Second" || unit == "GB-Sec" {
		return amount * memorySizeGB * 2592000
	}

	// Handle per GB-month pricing.
	if unit == "GB-Mo" || unit == "GB-Month" {
		return amount * memorySizeGB
	}

	// Default: assume per GB-second.
	return amount * memorySizeGB * 2592000
}

// estimateBaseCost provides a base cost estimate when pricing data is not available.
// This is a rough estimate assuming 24/7 operation.
func (h *LambdaHandler) estimateBaseCost(memorySizeMB int) float64 {
	// AWS Lambda pricing: $0.0000166667 per GB-second
	// For 128MB (0.125GB) running 24/7: 0.0000166667 * 0.125 * 2592000 = ~$5.40/month
	memorySizeGB := float64(memorySizeMB) / 1024.0
	pricePerGBSecond := 0.0000166667
	secondsPerMonth := 2592000.0

	return pricePerGBSecond * memorySizeGB * secondsPerMonth
}
