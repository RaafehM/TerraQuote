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

// ELBHandler handles cost estimation for AWS Load Balancers (ALB, NLB, CLB).
// This handler supports multiple load balancer types through type detection.
type ELBHandler struct {
	*handlers.BaseHandler
}

// NewELBHandler creates a new ELB handler for Application Load Balancer.
func NewELBHandler() *ELBHandler {
	return &ELBHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_lb",
			[]string{"load_balancer_type", "region"},
		),
	}
}

// NewCLBHandler creates a new ELB handler for Classic Load Balancer.
func NewCLBHandler() *ELBHandler {
	return &ELBHandler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_elb",
			[]string{"load_balancer_type", "region"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS Load Balancer.
// It extracts the load balancer type and region from the resource configuration.
func (h *ELBHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract load balancer type.
	lbType := h.extractLoadBalancerType(resourceConfig)

	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Build lookup request.
	// AWS ELB pricing uses service="elb", SKU=lbType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "elb",
		SKU:      lbType,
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
		// Provide a base estimate using standard ELB pricing.
		baseCost := h.estimateBaseCost(lbType)

		return &handlers.Estimate{
			Cost:       baseCost,
			Confidence: handlers.ConfidenceEstimate,
			Source:     lookup.SourceUnknown,
			Details:    fmt.Sprintf("estimated base cost for %s load balancer (actual cost depends on usage)", lbType),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceEstimate
	}

	details := fmt.Sprintf("Load Balancer Type: %s, Region: %s", lbType, region)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractLoadBalancerType extracts the load balancer type from the resource configuration.
func (h *ELBHandler) extractLoadBalancerType(resourceConfig map[string]interface{}) string {
	// Try "load_balancer_type" attribute first.
	if lbType, ok := getStringValue(resourceConfig, "load_balancer_type"); ok && lbType != "" {
		return h.normalizeLoadBalancerType(lbType)
	}

	// Try "type" attribute.
	if lbType, ok := getStringValue(resourceConfig, "type"); ok && lbType != "" {
		return h.normalizeLoadBalancerType(lbType)
	}

	// Determine type based on resource type.
	// If handler is for "aws_elb", it's Classic Load Balancer.
	if h.ResourceType() == "aws_elb" {
		return "classic"
	}

	// Default to Application Load Balancer for "aws_lb".
	return "application"
}

// normalizeLoadBalancerType normalizes load balancer type names.
func (h *ELBHandler) normalizeLoadBalancerType(lbType string) string {
	lbType = strings.ToLower(strings.TrimSpace(lbType))

	// Map common type names to standard names.
	typeMap := map[string]string{
		"application": "application",
		"alb":         "application",
		"network":     "network",
		"nlb":         "network",
		"classic":     "classic",
		"clb":         "classic",
	}

	if normalized, ok := typeMap[lbType]; ok {
		return normalized
	}

	// Default to application.
	return "application"
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *ELBHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// calculateMonthlyCost calculates the monthly cost for ELB.
// ELB pricing is typically per hour or per month.
func (h *ELBHandler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for ELB).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		return amount * 730 // Convert hourly to monthly
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Default: assume hourly.
	return amount * 730
}

// estimateBaseCost provides a base cost estimate when pricing data is not available.
func (h *ELBHandler) estimateBaseCost(lbType string) float64 {
	// Standard ELB pricing (as of 2024):
	// Application Load Balancer: ~$0.0225 per hour = ~$16.43 per month
	// Network Load Balancer: ~$0.0225 per hour = ~$16.43 per month
	// Classic Load Balancer: ~$0.025 per hour = ~$18.25 per month
	lbType = strings.ToLower(lbType)

	switch lbType {
	case "classic":
		return 18.25
	case "network", "nlb":
		return 16.43
	case "application", "alb":
		return 16.43
	default:
		return 16.43 // Default to ALB pricing
	}
}
