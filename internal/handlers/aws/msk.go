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

// MSKHandler handles cost estimation for AWS MSK (Managed Streaming for Kafka) clusters.
type MSKHandler struct {
	*handlers.BaseHandler
}

// NewMSKHandler creates a new MSK handler.
func NewMSKHandler() *MSKHandler {
	return &MSKHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_msk_cluster",
			[]string{"instance_type", "broker_count", "region"},
			[]string{"storage_gb"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS MSK cluster.
// It extracts the broker instance type, broker count, storage, and region from the resource configuration.
func (h *MSKHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract broker instance type.
	instanceType, ok := h.extractInstanceType(resourceConfig)
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: broker_node_group_info.instance_type",
		}, nil
	}

	// Extract broker count.
	brokerCount, ok := h.extractBrokerCount(resourceConfig)
	if !ok || brokerCount <= 0 {
		// Default to 1 broker if not specified.
		brokerCount = 1
	}

	// Extract storage size (optional, for EBS volume).
	storageGB, _ := h.extractStorageSize(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request for broker instance pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "kafka",
		SKU:      instanceType,
		Region:   region,
	}

	// Look up pricing for broker instances.
	result, err := lookupEngine.Lookup(ctx, req)
	if err != nil {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing lookup error: %v", err),
		}, nil
	}

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceUnknown
	var details string

	if result.Found {
		// Calculate cost for broker instances.
		instanceMonthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
		monthlyCost = instanceMonthlyCost * float64(brokerCount)
		confidence = handlers.ConfidenceExact
		if result.Source == lookup.SourceUnknown {
			confidence = handlers.ConfidenceUnknown
		}
		details = fmt.Sprintf("MSK Cluster - Instance Type: %s, Brokers: %d, Region: %s", instanceType, brokerCount, region)
	} else {
		details = fmt.Sprintf("pricing not found for MSK instance type %s in region %s", instanceType, region)
	}

	// Add storage cost if storage size is specified.
	if storageGB > 0 {
		storageReq := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "kafka",
			SKU:      "storage",
			Region:   region,
		}
		storageResult, err := lookupEngine.Lookup(ctx, storageReq)
		if err == nil && storageResult.Found {
			storageCost := storageResult.Price.Amount * float64(storageGB) * float64(brokerCount)
			monthlyCost += storageCost
			if details != "" {
				details += fmt.Sprintf(", Storage: %d GB", storageGB*brokerCount)
			}
		}
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceType extracts the broker instance type from the resource configuration.
func (h *MSKHandler) extractInstanceType(resourceConfig map[string]interface{}) (string, bool) {
	// Try broker_node_group_info.instance_type.
	if brokerNodeGroup, ok := resourceConfig["broker_node_group_info"].(map[string]interface{}); ok {
		if instanceType, ok := getStringValue(brokerNodeGroup, "instance_type"); ok && instanceType != "" {
			return instanceType, true
		}
	}

	// Try instance_type directly.
	if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
		return instanceType, true
	}

	return "", false
}

// extractBrokerCount extracts the broker count from the resource configuration.
func (h *MSKHandler) extractBrokerCount(resourceConfig map[string]interface{}) (int, bool) {
	// Try broker_node_group_info.broker_count.
	if brokerNodeGroup, ok := resourceConfig["broker_node_group_info"].(map[string]interface{}); ok {
		if count, ok := getIntValue(brokerNodeGroup, "broker_count"); ok && count > 0 {
			return count, true
		}
	}

	// Try number_of_broker_nodes.
	if count, ok := getIntValue(resourceConfig, "number_of_broker_nodes"); ok && count > 0 {
		return count, true
	}

	// Try broker_count directly.
	if count, ok := getIntValue(resourceConfig, "broker_count"); ok && count > 0 {
		return count, true
	}

	return 0, false
}

// extractStorageSize extracts the EBS volume size from the resource configuration.
func (h *MSKHandler) extractStorageSize(resourceConfig map[string]interface{}) (int, bool) {
	// Try broker_node_group_info.ebs_volume_size.
	if brokerNodeGroup, ok := resourceConfig["broker_node_group_info"].(map[string]interface{}); ok {
		if size, ok := getIntValue(brokerNodeGroup, "ebs_volume_size"); ok && size > 0 {
			return size, true
		}
	}

	// Try ebs_volume_size directly.
	if size, ok := getIntValue(resourceConfig, "ebs_volume_size"); ok && size > 0 {
		return size, true
	}

	return 0, false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *MSKHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *MSKHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for MSK).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Default: assume hourly.
	return amount * 730
}

// getIntValue safely extracts an integer value from a map.
func getIntValue(m map[string]interface{}, key string) (int, bool) {
	value, ok := m[key]
	if !ok {
		return 0, false
	}

	switch v := value.(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	case string:
		if intVal, err := strconv.Atoi(v); err == nil {
			return intVal, true
		}
	}

	return 0, false
}
