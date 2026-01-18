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

// EC2Handler handles cost estimation for AWS EC2 instances.
type EC2Handler struct {
	*handlers.BaseHandler
}

// NewEC2Handler creates a new EC2 handler.
func NewEC2Handler() *EC2Handler {
	return &EC2Handler{
		BaseHandler: handlers.NewBaseHandler(
			"aws_instance",
			[]string{"instance_type", "region", "availability_zone"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS EC2 instance.
// It extracts the instance type, region, and operating system from the resource configuration.
// and looks up pricing from the lookup engine.
func (h *EC2Handler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract instance type.
	instanceType, ok := getStringValue(resourceConfig, "instance_type")
	if !ok || instanceType == "" {
		return &handlers.Estimate{
			Cost:       0,
			Confidence: handlers.ConfidenceUnknown,
			Source:     lookup.SourceUnknown,
			Details:    "missing required attribute: instance_type",
		}, nil
	}

	// Extract region (can be from region, availability_zone, or provider config).
	region := h.extractRegion(resourceConfig)
	if region == "" {
		// Default to us-east-1 if region cannot be determined.
		region = "us-east-1"
	}

	// Extract operating system (optional, defaults to Linux).
	os := h.extractOperatingSystem(resourceConfig)

	// Build lookup request.
	// AWS EC2 pricing uses service="ec2", SKU=instanceType, Region=region.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "ec2",
		SKU:      instanceType,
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
			Details:    fmt.Sprintf("pricing not found for instance type %s in region %s", instanceType, region),
		}, nil
	}

	// Calculate monthly cost based on unit.
	monthlyCost := h.calculateMonthlyCost(result.Price.Amount, result.Price.Unit)

	// Determine confidence based on source.
	confidence := handlers.ConfidenceExact
	if result.Source == lookup.SourceUnknown {
		confidence = handlers.ConfidenceUnknown
	}

	details := fmt.Sprintf("Instance: %s, Region: %s, OS: %s", instanceType, region, os)

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
// It checks multiple possible locations: region, availability_zone, or provider config.
func (h *EC2Handler) extractRegion(resourceConfig map[string]interface{}) string {
	// Try region attribute first.
	if region, ok := getStringValue(resourceConfig, "region"); ok && region != "" {
		return normalizeRegion(region)
	}

	// Try availability_zone (extract region from AZ).
	if az, ok := getStringValue(resourceConfig, "availability_zone"); ok && az != "" {
		// Availability zones are like "us-east-1a", extract "us-east-1".
		az = strings.TrimSpace(az)
		// Find the last dash.
		lastDash := strings.LastIndex(az, "-")
		if lastDash > 0 {
			// Extract region by finding where the number ends.
			// e.g., "us-east-1a" -> find "1", return "us-east-1"
			for i := lastDash + 1; i < len(az); i++ {
				if az[i] < '0' || az[i] > '9' {
					// Found non-digit (the zone letter), return up to this point.
					return az[:i]
				}
			}
			// All digits after dash, return as-is.
			return az
		}
		// Fallback: try splitting by dash
		parts := strings.Split(az, "-")
		if len(parts) >= 3 {
			return strings.Join(parts[:3], "-")
		}
	}

	// Try provider config (nested structure).
	if provider, ok := resourceConfig["provider"].(map[string]interface{}); ok {
		if region, ok := getStringValue(provider, "region"); ok && region != "" {
			return normalizeRegion(region)
		}
	}

	return ""
}

// extractOperatingSystem extracts the operating system from the resource configuration.
// Defaults to "Linux" if not specified.
func (h *EC2Handler) extractOperatingSystem(resourceConfig map[string]interface{}) string {
	// Check for ami (Amazon Machine Image) which might indicate OS.
	if ami, ok := getStringValue(resourceConfig, "ami"); ok && ami != "" {
		// AMI IDs starting with "ami-" don't directly indicate OS, but we can check
		// for Windows-specific attributes.
		_ = ami // Placeholder for future OS detection logic
	}

	// Check for user_data which might indicate Windows (often contains PowerShell).
	if userData, ok := getStringValue(resourceConfig, "user_data"); ok {
		if strings.Contains(strings.ToLower(userData), "powershell") {
			return "Windows"
		}
	}

	// Check for get_password_data which is Windows-specific.
	if _, ok := resourceConfig["get_password_data"]; ok {
		return "Windows"
	}

	// Default to Linux.
	return "Linux"
}

// calculateMonthlyCost calculates the monthly cost based on the hourly price and unit.
// Handles different unit types: "Hrs" (hourly), "GB-Mo" (monthly), etc.
func (h *EC2Handler) calculateMonthlyCost(amount float64, unit string) float64 {
	unit = strings.ToLower(unit)

	// Handle hourly pricing (most common for EC2).
	if strings.Contains(unit, "hr") || strings.Contains(unit, "hour") {
		// Convert hourly to monthly: hours per month = 730 (average)
		return amount * 730
	}

	// Handle monthly pricing.
	if strings.Contains(unit, "mo") || strings.Contains(unit, "month") {
		return amount
	}

	// Handle per-second pricing (rare but possible).
	// NOTE: "Requests" unit is typically per-request, not per-second.
	if (strings.Contains(unit, "sec") || strings.Contains(unit, "second")) && !strings.Contains(unit, "request") {
		// Convert per-second to monthly: seconds per month = 2,592,000
		return amount * 2592000
	}

	// Default: assume hourly if unit is unclear
	return amount * 730
}

// normalizeRegion normalizes AWS region codes.
// Handles variations like "us-east-1", "US East (N. Virginia)", etc.
func normalizeRegion(region string) string {
	region = strings.ToLower(strings.TrimSpace(region))

	// If already in standard format (e.g., "us-east-1"), return as-is
	if strings.Contains(region, "-") && len(region) >= 9 {
		return region
	}

	// Map common region descriptions to codes.
	regionMap := map[string]string{
		"us east (n. virginia)":    "us-east-1",
		"us east (ohio)":           "us-east-2",
		"us west (n. california)":  "us-west-1",
		"us west (oregon)":         "us-west-2",
		"eu west (ireland)":        "eu-west-1",
		"eu west (london)":         "eu-west-2",
		"eu central (frankfurt)":   "eu-central-1",
		"ap southeast (singapore)": "ap-southeast-1",
		"ap northeast (tokyo)":     "ap-northeast-1",
	}

	if normalized, ok := regionMap[region]; ok {
		return normalized
	}

	// Return as-is if no mapping found.
	return region
}

// getStringValue safely extracts a string value from a map.
// Handles nested maps and type conversions.
func getStringValue(m map[string]interface{}, key string) (string, bool) {
	value, ok := m[key]
	if !ok {
		return "", false
	}

	switch v := value.(type) {
	case string:
		return v, true
	case *string:
		if v != nil {
			return *v, true
		}
		return "", false
	case float64:
		// Handle numeric values that might be stored as numbers.
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	default:
		return "", false
	}
}
