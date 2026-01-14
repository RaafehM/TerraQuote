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

// MQHandler handles cost estimation for AWS MQ brokers.
type MQHandler struct {
	*handlers.BaseHandler
}

// NewMQHandler creates a new MQ handler.
func NewMQHandler() *MQHandler {
	return &MQHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_mq_broker",
			[]string{"broker_instance_type", "engine_type", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS MQ broker.
// It extracts the broker instance type, engine type, and region from the resource configuration.
func (h *MQHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract broker instance type.
	instanceType, ok := h.extractInstanceType(resourceConfig)
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: host_instance_type",
		}, nil
	}

	// Extract engine type (ActiveMQ or RabbitMQ).
	engineType, ok := h.extractEngineType(resourceConfig)
	if !ok || engineType == "" {
		// Default to ActiveMQ if not specified.
		engineType = "ACTIVE_MQ"
	}

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS MQ pricing uses service="mq", SKU=instanceType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "mq",
		SKU:      fmt.Sprintf("%s-%s", engineType, instanceType),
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
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("pricing not found for MQ broker instance type %s (engine: %s) in region %s", instanceType, engineType, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("MQ Broker - Instance Type: %s, Engine: %s, Region: %s", instanceType, engineType, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractInstanceType extracts the broker instance type from the resource configuration.
func (h *MQHandler) extractInstanceType(resourceConfig map[string]interface{}) (string, bool) {
	// Try host_instance_type attribute.
	if instanceType, ok := getStringValue(resourceConfig, "host_instance_type"); ok && instanceType != "" {
		return strings.ToUpper(instanceType), true
	}

	// Try instance_type attribute.
	if instanceType, ok := getStringValue(resourceConfig, "instance_type"); ok && instanceType != "" {
		return strings.ToUpper(instanceType), true
	}

	return "", false
}

// extractEngineType extracts the engine type from the resource configuration.
func (h *MQHandler) extractEngineType(resourceConfig map[string]interface{}) (string, bool) {
	// Try engine_type attribute.
	if engineType, ok := getStringValue(resourceConfig, "engine_type"); ok && engineType != "" {
		return strings.ToUpper(strings.ReplaceAll(engineType, "-", "_")), true
	}

	return "", false
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *MQHandler) extractRegion(resourceConfig map[string]interface{}) string {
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
func (h *MQHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for MQ).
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
