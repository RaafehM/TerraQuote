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

// VPCEndpointHandler handles cost estimation for AWS VPC Endpoints.
// VPC Endpoints have different pricing for Gateway vs Interface endpoints.
type VPCEndpointHandler struct {
	*handlers.BaseHandler
}

// NewVPCEndpointHandler creates a new VPC Endpoint handler.
func NewVPCEndpointHandler() *VPCEndpointHandler {
	return &VPCEndpointHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_vpc_endpoint",
			[]string{"vpc_endpoint_type", "region"},
			[]string{"data_processed_gb"}, // For Interface endpoints
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS VPC Endpoint.
// Gateway endpoints are free for S3 and DynamoDB, $7.20/month for others.
// Interface endpoints cost $0.01/hour (~$7.20/month) plus data transfer.
func (h *VPCEndpointHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract endpoint type (Gateway or Interface).
	endpointType := h.extractEndpointType(resourceConfig)

	// Extract service name (for Gateway endpoints, S3 and DynamoDB are free).
	serviceName := h.extractServiceName(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Calculate cost based on endpoint type.
	var monthlyCost float64
	var details string
	var confidence handlers.Confidence

	if endpointType == "Gateway" || endpointType == "gateway" {
		// Gateway endpoints: Free for S3 and DynamoDB, $7.20/month for others.
		// Service name format: com.amazonaws.region.service (e.g., com.amazonaws.us-east-1.s3)
		serviceNameLower := strings.ToLower(serviceName)
		if strings.Contains(serviceNameLower, ".s3") || strings.Contains(serviceNameLower, "s3") && !strings.Contains(serviceNameLower, "s3-") {
			monthlyCost = 0
			details = fmt.Sprintf("VPC Gateway Endpoint for %s (free)", serviceName)
			confidence = handlers.ConfidenceExact
		} else if strings.Contains(serviceNameLower, ".dynamodb") || strings.Contains(serviceNameLower, "dynamodb") {
			monthlyCost = 0
			details = fmt.Sprintf("VPC Gateway Endpoint for %s (free)", serviceName)
			confidence = handlers.ConfidenceExact
		} else {
			// Try to lookup pricing, but default to $7.20/month if not found.
			req := lookup.Request{
				Provider: pricing.ProviderAWS,
				Service:  "vpc",
				SKU:      "vpc-endpoint-gateway",
				Region:   region,
			}

			result, err := lookupEngine.Lookup(ctx, req)
			if err == nil && result.Found {
				monthlyCost = h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
				confidence = handlers.ConfidenceExact
			} else {
				monthlyCost = 7.20 // Default Gateway endpoint cost
				confidence = handlers.ConfidenceEstimate
			}
			details = fmt.Sprintf("VPC Gateway Endpoint for %s, Region: %s", serviceName, region)
		}
	} else {
		// Interface endpoints: $0.01/hour (~$7.20/month) plus data transfer.
		req := lookup.Request{
			Provider: pricing.ProviderAWS,
			Service:  "vpc",
			SKU:      "vpc-endpoint-interface",
			Region:   region,
		}

		result, err := lookupEngine.Lookup(ctx, req)
		if err == nil && result.Found {
			monthlyCost = h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)
			confidence = handlers.ConfidenceExact
		} else {
			monthlyCost = 7.20 // Default Interface endpoint cost ($0.01/hour * 730 hours)
			confidence = handlers.ConfidenceEstimate
		}
		details = fmt.Sprintf("VPC Interface Endpoint for %s, Region: %s (data transfer costs not included)", serviceName, region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     lookup.SourceBundled,
		Details:    details,
	}, nil
}

// extractEndpointType extracts the VPC endpoint type from the resource configuration.
func (h *VPCEndpointHandler) extractEndpointType(resourceConfig map[string]interface{}) string {
	// Try vpc_endpoint_type first.
	if endpointType, ok := getStringValue(resourceConfig, "vpc_endpoint_type"); ok && endpointType != "" {
		return endpointType
	}

	// Try type attribute.
	if endpointType, ok := getStringValue(resourceConfig, "type"); ok && endpointType != "" {
		return endpointType
	}

	// Default to Interface (more common and has costs).
	return "Interface"
}

// extractServiceName extracts the service name from the resource configuration.
func (h *VPCEndpointHandler) extractServiceName(resourceConfig map[string]interface{}) string {
	// Try service_name first.
	if serviceName, ok := getStringValue(resourceConfig, "service_name"); ok && serviceName != "" {
		return serviceName
	}

	// Try service attribute.
	if serviceName, ok := getStringValue(resourceConfig, "service"); ok && serviceName != "" {
		return serviceName
	}

	return "unknown"
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *VPCEndpointHandler) extractRegion(resourceConfig map[string]interface{}) string {
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
func (h *VPCEndpointHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730
	}

	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	return amount * 730
}
