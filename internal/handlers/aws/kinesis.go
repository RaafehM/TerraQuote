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

// KinesisHandler handles cost estimation for AWS Kinesis streams.
// Kinesis has complex pricing: shard hours + data ingestion + data retrieval.
type KinesisHandler struct {
	*handlers.BaseHandler
}

// NewKinesisHandler creates a new Kinesis handler.
func NewKinesisHandler() *KinesisHandler {
	return &KinesisHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_kinesis_stream",
			[]string{"region", "shard_count"},
			[]string{"data_ingested_gb", "data_retrieval_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Kinesis stream.
// It extracts the shard count and region from the resource configuration.
// Note: Actual costs depend on data_ingested_gb and data_retrieval_gb from usage profile.
func (h *KinesisHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract shard count.
	shardCount, ok := h.extractShardCount(resourceConfig)
	if !ok {
		shardCount = 1 // Default to 1 shard
	}

	// Build lookup request for Kinesis shard pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "kinesis",
		SKU:      "shard-hour",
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

	// Calculate base shard cost (shard hours per month).
	var shardCost float64
	if result.Found {
		// Calculate: shard_count × shard_hourly_price × hours_per_month
		hoursPerMonth := 730.0 // Average hours per month
		shardCost = float64(shardCount) * result.Price.Amount * hoursPerMonth
	} else {
		// Provide a base estimate using standard Kinesis pricing.
		// Kinesis: $0.015 per shard per hour = ~$10.95 per shard per month
		hoursPerMonth := 730.0
		shardCost = float64(shardCount) * 0.015 * hoursPerMonth
	}

	details := fmt.Sprintf("Kinesis Stream - Shards: %d, Region: %s. Base shard cost: $%.2f/month. Provide a usage profile with data_ingested_gb and data_retrieval_gb to estimate full costs", shardCount, region, shardCost)

	confidence := handlers.ConfidenceEstimate
	if result.Found && result.Source != lookup.SourceUnknown {
		confidence = handlers.ConfidenceExact
	}

	return &handlers.Estimate{
		Cost:       shardCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractShardCount extracts the shard count from the resource configuration.
func (h *KinesisHandler) extractShardCount(resourceConfig map[string]interface{}) (int, bool) {
	// Try "shard_count" attribute first.
	if shards, ok := getStringValue(resourceConfig, "shard_count"); ok {
		if shardInt, err := strconv.Atoi(shards); err == nil && shardInt > 0 {
			return shardInt, true
		}
	}

	// Try numeric value directly.
	if shards, ok := resourceConfig["shard_count"]; ok {
		switch v := shards.(type) {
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
func (h *KinesisHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
