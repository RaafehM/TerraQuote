// Package handlers provides resource handler coverage tracking functionality.
package handlers

import (
	"fmt"
	"strings"
)

// CoverageTracker tracks resource handler coverage statistics.
// It counts supported and unsupported resources to generate coverage reports.
type CoverageTracker struct {
	// totalResources is the total number of resources tracked.
	totalResources int

	// supported maps resource types to their count (how many times each supported type was seen).
	supported map[string]int

	// unsupported maps resource types to their count (how many times each unsupported type was seen).
	unsupported map[string]int
}

// NewCoverageTracker creates a new coverage tracker.
func NewCoverageTracker() *CoverageTracker {
	return &CoverageTracker{
		supported:   make(map[string]int),
		unsupported: make(map[string]int),
	}
}

// TrackResource tracks a resource type and whether it's supported.
// This is called for each resource in a Terraform plan to build coverage statistics.
func (ct *CoverageTracker) TrackResource(resourceType string, supported bool) {
	ct.totalResources++

	if supported {
		ct.supported[resourceType]++
	} else {
		ct.unsupported[resourceType]++
	}
}

// CalculateCoverage calculates the coverage percentage.
// Returns the percentage of supported resources (0-100).
func (ct *CoverageTracker) CalculateCoverage() float64 {
	if ct.totalResources == 0 {
		return 0.0
	}

	supportedCount := 0
	for _, count := range ct.supported {
		supportedCount += count
	}

	return (float64(supportedCount) / float64(ct.totalResources)) * 100.0
}

// ProviderCoverage represents coverage statistics for a specific provider.
type ProviderCoverage struct {
	// Total is the total number of resources for this provider.
	Total int

	// Supported is the number of supported resources for this provider.
	Supported int

	// Unsupported is the number of unsupported resources for this provider.
	Unsupported int
}

// CoverageReport contains the complete coverage analysis results.
type CoverageReport struct {
	// TotalResources is the total number of resources analyzed.
	TotalResources int `json:"total_resources"`

	// SupportedCount is the number of supported resources.
	SupportedCount int `json:"supported_count"`

	// UnsupportedCount is the number of unsupported resources.
	UnsupportedCount int `json:"unsupported_count"`

	// CoveragePercentage is the percentage of supported resources (0-100).
	CoveragePercentage float64 `json:"coverage_percentage"`

	// SupportedTypes is a map of supported resource types to their counts.
	SupportedTypes map[string]int `json:"supported_types"`

	// UnsupportedTypes is a map of unsupported resource types to their counts.
	UnsupportedTypes map[string]int `json:"unsupported_types"`

	// ProviderBreakdown contains coverage statistics grouped by provider.
	ProviderBreakdown map[string]ProviderCoverage `json:"provider_breakdown"`
}

// GenerateReport generates a coverage report from the tracked resources.
func (ct *CoverageTracker) GenerateReport() *CoverageReport {
	supportedCount := 0
	for _, count := range ct.supported {
		supportedCount += count
	}

	unsupportedCount := 0
	for _, count := range ct.unsupported {
		unsupportedCount += count
	}

	coveragePercentage := ct.CalculateCoverage()

	// Build provider breakdown.
	providerBreakdown := make(map[string]ProviderCoverage)

	// Process supported resources by provider.
	for resourceType, count := range ct.supported {
		provider := extractProvider(resourceType)
		pc := providerBreakdown[provider]
		pc.Total += count
		pc.Supported += count
		providerBreakdown[provider] = pc
	}

	// Process unsupported resources by provider.
	for resourceType, count := range ct.unsupported {
		provider := extractProvider(resourceType)
		pc := providerBreakdown[provider]
		pc.Total += count
		pc.Unsupported += count
		providerBreakdown[provider] = pc
	}

	// Create copies of the maps for the report.
	supportedTypes := make(map[string]int)
	for k, v := range ct.supported {
		supportedTypes[k] = v
	}

	unsupportedTypes := make(map[string]int)
	for k, v := range ct.unsupported {
		unsupportedTypes[k] = v
	}

	return &CoverageReport{
		TotalResources:     ct.totalResources,
		SupportedCount:     supportedCount,
		UnsupportedCount:   unsupportedCount,
		CoveragePercentage: coveragePercentage,
		SupportedTypes:     supportedTypes,
		UnsupportedTypes:   unsupportedTypes,
		ProviderBreakdown:   providerBreakdown,
	}
}

// extractProvider extracts the provider name from a resource type.
// For example, "aws_instance" -> "aws", "azurerm_virtual_machine" -> "azurerm".
func extractProvider(resourceType string) string {
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) < 2 {
		return resourceType
	}
	return parts[0]
}

// FormatReport formats a coverage report as a human-readable string.
func FormatReport(report *CoverageReport) string {
	if report == nil {
		return "No coverage data available."
	}

	var sb strings.Builder

	sb.WriteString("Resource Coverage Report\n")
	sb.WriteString("========================\n\n")

	sb.WriteString(fmt.Sprintf("Total Resources: %d\n", report.TotalResources))
	sb.WriteString(fmt.Sprintf("Supported: %d\n", report.SupportedCount))
	sb.WriteString(fmt.Sprintf("Unsupported: %d\n", report.UnsupportedCount))
	sb.WriteString(fmt.Sprintf("Coverage: %.2f%%\n\n", report.CoveragePercentage))

	if len(report.SupportedTypes) > 0 {
		sb.WriteString("Supported Resource Types:\n")
		for resourceType, count := range report.SupportedTypes {
			sb.WriteString(fmt.Sprintf("  ✓ %s (%d)\n", resourceType, count))
		}
		sb.WriteString("\n")
	}

	if len(report.UnsupportedTypes) > 0 {
		sb.WriteString("Unsupported Resource Types:\n")
		for resourceType, count := range report.UnsupportedTypes {
			sb.WriteString(fmt.Sprintf("  ✗ %s (%d)\n", resourceType, count))
		}
		sb.WriteString("\n")
	}

	if len(report.ProviderBreakdown) > 0 {
		sb.WriteString("Coverage by Provider:\n")
		for provider, coverage := range report.ProviderBreakdown {
			providerCoverage := 0.0
			if coverage.Total > 0 {
				providerCoverage = (float64(coverage.Supported) / float64(coverage.Total)) * 100.0
			}
			sb.WriteString(fmt.Sprintf("  %s: %d/%d supported (%.2f%%)\n",
				provider, coverage.Supported, coverage.Total, providerCoverage))
		}
	}

	return sb.String()
}
