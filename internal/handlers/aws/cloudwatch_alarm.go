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

// CloudWatchAlarmHandler handles cost estimation for AWS CloudWatch Metric Alarms.
type CloudWatchAlarmHandler struct {
	*handlers.BaseHandler
}

// NewCloudWatchAlarmHandler creates a new CloudWatch Alarm handler.
func NewCloudWatchAlarmHandler() *CloudWatchAlarmHandler {
	return &CloudWatchAlarmHandler{
		BaseHandler: handlers.NewBaseHandlerWithUsageCostKeys(
			"aws_cloudwatch_metric_alarm",
			[]string{"region"},
			[]string{"custom_metrics", "alarm_evaluations"},
		),
	}
}

// EstimateCost estimates the monthly cost for an AWS CloudWatch Metric Alarm.
// Basic metrics are free; custom metrics cost $0.30 per metric per month.
func (h *CloudWatchAlarmHandler) EstimateCost(ctx context.Context, resourceConfig map[string]interface{}, lookupEngine *lookup.Engine) (*handlers.Estimate, error) {
	// Extract region.
	region := h.extractRegion(resourceConfig)
	if region == "" {
		region = "us-east-1"
	}

	// Extract metric name to determine if it's a custom metric.
	metricName, _ := h.extractMetricName(resourceConfig)
	isCustomMetric := h.isCustomMetric(metricName)

	// Build lookup request for custom metric pricing.
	req := lookup.Request{
		Provider: pricing.ProviderAWS,
		Service:  "cloudwatch",
		SKU:      "custom-metric",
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

	var monthlyCost float64
	var confidence handlers.Confidence = handlers.ConfidenceExact
	var details string

	if isCustomMetric {
		if result.Found {
			monthlyCost = result.Price.Amount
			confidence = handlers.ConfidenceExact
			if result.Source == lookup.SourceUnknown {
				confidence = handlers.ConfidenceUnknown
			}
			details = fmt.Sprintf("CloudWatch Alarm - Custom Metric: %s, Region: %s ($0.30 per metric/month)", metricName, region)
		} else {
			// Default custom metric pricing: $0.30 per metric per month.
			monthlyCost = 0.30
			confidence = handlers.ConfidenceEstimate
			details = fmt.Sprintf("CloudWatch Alarm - Custom Metric: %s, Region: %s (estimated $0.30 per metric/month)", metricName, region)
		}
	} else {
		// Basic metrics are free.
		monthlyCost = 0
		confidence = handlers.ConfidenceExact
		details = fmt.Sprintf("CloudWatch Alarm - Basic Metric: %s, Region: %s (free)", metricName, region)
	}

	return &handlers.Estimate{
		Cost:       monthlyCost,
		Confidence: confidence,
		Source:     result.Source,
		Details:    details,
	}, nil
}

// extractRegion extracts the AWS region from the resource configuration.
func (h *CloudWatchAlarmHandler) extractRegion(resourceConfig map[string]interface{}) string {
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

// extractMetricName extracts the metric name from the resource configuration.
func (h *CloudWatchAlarmHandler) extractMetricName(resourceConfig map[string]interface{}) (string, bool) {
	// Try metric_name attribute.
	if metricName, ok := getStringValue(resourceConfig, "metric_name"); ok && metricName != "" {
		return metricName, true
	}

	// Try metric_query block.
	if metricQueries, ok := resourceConfig["metric_query"].([]interface{}); ok && len(metricQueries) > 0 {
		if firstQuery, ok := metricQueries[0].(map[string]interface{}); ok {
			if metricName, ok := getStringValue(firstQuery, "metric_name"); ok && metricName != "" {
				return metricName, true
			}
		}
	}

	return "", false
}

// isCustomMetric determines if a metric is a custom metric.
// Custom metrics are those not in the AWS namespace (e.g., not AWS/EC2, AWS/S3, etc.).
func (h *CloudWatchAlarmHandler) isCustomMetric(metricName string) bool {
	if metricName == "" {
		return false
	}

	// AWS namespaces start with "AWS/".
	// Custom metrics typically don't have this prefix or have application-specific namespaces.
	metricName = strings.ToLower(metricName)
	if strings.HasPrefix(metricName, "aws/") {
		return false
	}

	// If metric name doesn't start with AWS/, it's likely a custom metric.
	return true
}
