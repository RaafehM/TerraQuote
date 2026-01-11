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

// DynamoDBHandler handles cost estimation for AWS DynamoDB tables.
// Note: This handler estimates provisioned capacity costs. On-demand pricing
// and usage-based costs will be handled in US-1.4 (Usage-Based Cost Modeling).
type DynamoDBHandler struct {
	*handlers.BaseHandler
}

// NewDynamoDBHandler creates a new DynamoDB handler.
func NewDynamoDBHandler() *DynamoDBHandler {
	return &DynamoDBHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_dynamodb_table",
			[]string{"billing_mode", "region"},
			[]string{"read_requests", "write_requests", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS DynamoDB table.
// It extracts the billing mode, read/write capacity, and region from the resource configuration.
func (h *DynamoDBHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract billing mode (on-demand or provisioned).
	billingMode := h.extractBillingMode(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// For on-demand billing, we can't estimate without usage data.
	// Return an estimate indicating this limitation.
	if billingMode == "on-demand" || billingMode == "PAY_PER_REQUEST" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    "on-demand billing mode: cost depends on actual usage (not estimated)",
		}, nil
	}

	// For provisioned capacity, extract read and write capacity units.
	readCapacity, _ := h.extractCapacity(resourceConfig, "read_capacity")
	writeCapacity, _ := h.extractCapacity(resourceConfig, "write_capacity")

	// If no capacity specified, try to get from capacity_units or similar.
	if readCapacity == 0 && writeCapacity == 0 {
		// Try to get from provisioned_throughput block.
		if throughput, ok := resourceConfig["provisioned_throughput"].(map[string]interface{}); ok {
			readCapacity, _ = h.extractCapacity(throughput, "read_capacity_units")
			writeCapacity, _ = h.extractCapacity(throughput, "write_capacity_units")
		}
	}

	// If still no capacity, default to minimal capacity for estimate.
	if readCapacity == 0 {
		readCapacity = 5 // Default minimal read capacity
	}
	if writeCapacity == 0 {
		writeCapacity = 5 // Default minimal write capacity
	}

	// Build lookup request for DynamoDB pricing.
	// DynamoDB pricing is typically per capacity unit per month.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "dynamodb",
		SKU:      "provisioned",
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
		// Provide a base estimate using standard DynamoDB pricing.
		// Read capacity: ~$0.00013 per RCU per hour = ~$0.095 per RCU per month
		// Write capacity: ~$0.00065 per WCU per hour = ~$0.475 per WCU per month
		baseCost := h.estimateBaseCost(readCapacity, writeCapacity)

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated cost for %d RCU and %d WCU (provisioned capacity)", readCapacity, writeCapacity),
		}, nil
	}

	// Calculate monthly cost based on capacity units.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit, readCapacity, writeCapacity)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Billing Mode: %s, Read Capacity: %d, Write Capacity: %d, Region: %s", billingMode, readCapacity, writeCapacity, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractBillingMode extracts the billing mode from the resource configuration.
func (h *DynamoDBHandler) extractBillingMode(resourceConfig map[string]interface{}) string {
	// Try "billing_mode" attribute.
	if mode, ok := getStringValue(resourceConfig, "billing_mode"); ok && mode != "" {
		return strings.ToLower(mode)
	}

	// Default to provisioned if not specified.
	return "provisioned"
}

// extractCapacity extracts read or write capacity from the resource configuration.
func (h *DynamoDBHandler) extractCapacity(resourceConfig map[string]interface{}, key string) (int, bool) {
	// Try direct attribute.
	if capacity, ok := getStringValue(resourceConfig, key); ok {
		if capacityInt, err := strconv.Atoi(capacity); err == nil && capacityInt > 0 {
			return capacityInt, true
		}
	}

	// Try numeric value directly.
	if capacity, ok := resourceConfig[key]; ok {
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

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *DynamoDBHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost for DynamoDB provisioned capacity.
// DynamoDB charges separately for read and write capacity units.
func (h *DynamoDBHandler) calculateMonthlyCost(amount float64, unit string, readCapacity, writeCapacity int) float64 {
	unit = strings.ToLower(unit)

	// Handle per capacity unit pricing.
	// Standard DynamoDB pricing: ~$0.00013 per RCU/hour, ~$0.00065 per WCU/hour
	if strings.Contains(unit, "rcu") || strings.Contains(unit, "read") {
		// This is read capacity pricing.
		return amount * float64(readCapacity) * 730 // Convert hourly to monthly
	}

	if strings.Contains(unit, "wcu") || strings.Contains(unit, "write") {
		// This is write capacity pricing.
		return amount * float64(writeCapacity) * 730
	}

	// If unit is generic, assume it's per capacity unit (average of read and write).
	// For simplicity, use read capacity pricing as base.
	return amount * float64(readCapacity+writeCapacity) * 730
}

// estimateBaseCost provides a base cost estimate when pricing data is not available.
func (h *DynamoDBHandler) estimateBaseCost(readCapacity, writeCapacity int) float64 {
	// Standard DynamoDB pricing (as of 2024):
	// Read capacity: $0.00013 per RCU per hour = ~$0.095 per RCU per month
	// Write capacity: $0.00065 per WCU per hour = ~$0.475 per WCU per month
	readCostPerMonth := 0.095
	writeCostPerMonth := 0.475

	return (readCostPerMonth * float64(readCapacity)) + (writeCostPerMonth * float64(writeCapacity))
}
