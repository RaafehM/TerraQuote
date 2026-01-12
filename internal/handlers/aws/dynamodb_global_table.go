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

// DynamoDBGlobalTableHandler handles cost estimation for AWS DynamoDB global tables.
// Global tables replicate data across multiple regions, adding replication costs.
type DynamoDBGlobalTableHandler struct {
	*handlers.BaseHandler
}

// NewDynamoDBGlobalTableHandler creates a new DynamoDB global table handler.
func NewDynamoDBGlobalTableHandler() *DynamoDBGlobalTableHandler {
	return &DynamoDBGlobalTableHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_dynamodb_global_table",
			[]string{"region", "replica_regions"},
			[]string{"read_requests", "write_requests", "storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS DynamoDB global table.
// It extracts the replica regions and calculates base table cost plus replication costs.
func (h *DynamoDBGlobalTableHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region (primary region).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1" // Default region
	}

	// Extract replica regions.
	replicaRegions := h.extractReplicaRegions(resourceConfig)
	
	// Total number of regions = 1 (primary) + number of replicas.
	totalRegions := 1 + len(replicaRegions)

	// Extract billing mode (on-demand or provisioned).
	billingMode := h.extractBillingMode(resourceConfig)

	// For on-demand billing, we can't estimate without usage data.
	if billingMode == "ON-DEMAND" || billingMode == "PAY_PER_REQUEST" || billingMode == "on-demand" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("on-demand billing mode: cost depends on actual usage (not estimated). Global table with %d regions", totalRegions),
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
		readCostPerMonth := 0.095
		writeCostPerMonth := 0.475
		
		baseCost := (readCostPerMonth * float64(readCapacity)) + (writeCostPerMonth * float64(writeCapacity))
		
		// Apply replication multiplier: ~20% cost increase per additional region.
		replicationMultiplier := 1.0 + (float64(len(replicaRegions)) * 0.20)
		totalCost := baseCost * replicationMultiplier

		return &handlers.Estimate{
			Cost:       totalCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("DynamoDB Global Table: %d regions (primary: %s, replicas: %v), Read: %d RCU, Write: %d WCU (estimated pricing)", totalRegions, region, replicaRegions, readCapacity, writeCapacity),
		}, nil
	}

	// Calculate base cost from pricing data.
	// DynamoDB pricing is typically per capacity unit per month.
	unit := strings.ToLower(result.Price.Unit)
	baseCost := 0.0

	if strings.Contains(unit, "rcu") || strings.Contains(unit, "read") {
		// Price is per read capacity unit.
		readCostPerMonth := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
		baseCost += readCostPerMonth * float64(readCapacity)
	} else if strings.Contains(unit, "wcu") || strings.Contains(unit, "write") {
		// Price is per write capacity unit.
		writeCostPerMonth := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
		baseCost += writeCostPerMonth * float64(writeCapacity)
	} else {
		// Generic capacity unit pricing - assume it applies to both.
		capacityCostPerMonth := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
		baseCost = capacityCostPerMonth * float64(readCapacity+writeCapacity)
	}

	// If we only got one type of pricing, try to get the other.
	if !strings.Contains(unit, "read") && !strings.Contains(unit, "write") {
		// Try to get write capacity pricing separately.
		writeReq := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "dynamodb",
			SKU:      "provisioned-write",
			Region:   region,
		}
		writeResult, err := lookupEngine.Lookup(ctx, writeReq)
		if err == nil && writeResult.Found {
			writeCostPerMonth := h.calculateMonthlyCost(writeResult.Price.Amount, writeResult.Price.Unit)
			baseCost = (h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit) * float64(readCapacity)) + (writeCostPerMonth * float64(writeCapacity))
		}
	}

	// Apply replication multiplier: ~20% cost increase per additional region.
	replicationMultiplier := 1.0 + (float64(len(replicaRegions)) * 0.20)
	totalCost := baseCost * replicationMultiplier

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("DynamoDB Global Table: %d regions (primary: %s, replicas: %v), Read: %d RCU, Write: %d WCU", totalRegions, region, replicaRegions, readCapacity, writeCapacity)
	if len(replicaRegions) > 0 {
		details += fmt.Sprintf(", Replication multiplier: %.2fx", replicationMultiplier)
	}

	return &handlers.Estimate{
		Cost:       totalCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractReplicaRegions extracts the replica regions from the resource configuration.
func (h *DynamoDBGlobalTableHandler) extractReplicaRegions(resourceConfig map[string]interface{}) []string {
	var regions []string

	// Try replica blocks.
	if replicas, ok := resourceConfig["replica"].([]interface{}); ok {
		for _, replica := range replicas {
			if replicaMap, ok := replica.(map[string]interface{}); ok {
				if region, ok := getStringValue(replicaMap, "region_name"); ok && region != "" {
					regions = append(regions, normalizeRegion(region))
				}
			}
		}
	}

	// Try replica_regions attribute.
	if replicaRegions, ok := resourceConfig["replica_regions"].([]interface{}); ok {
		for _, region := range replicaRegions {
			if regionStr, ok := region.(string); ok && regionStr != "" {
				regions = append(regions, normalizeRegion(regionStr))
			}
		}
	}

	return regions
}

// extractBillingMode extracts the billing mode from the resource configuration.
func (h *DynamoDBGlobalTableHandler) extractBillingMode(resourceConfig map[string]interface{}) string {
	if billingMode, ok := getStringValue(resourceConfig, "billing_mode"); ok && billingMode != "" {
		return strings.ToUpper(billingMode)
	}

	// Default to provisioned if not specified.
	return "PROVISIONED"
}

// extractCapacity extracts capacity units from the resource configuration.
func (h *DynamoDBGlobalTableHandler) extractCapacity(resourceConfig map[string]interface{}, key string) (int, bool) {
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
func (h *DynamoDBGlobalTableHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *DynamoDBGlobalTableHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	ec2Handler := &EC2Handler{}
	return ec2Handler.calculateMonthlyCost(amount, unit)
}
