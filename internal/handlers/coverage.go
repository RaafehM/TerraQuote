// Package handlers provides resource handlers for cost estimation.
// This file contains coverage tracking functionality.
package handlers

import (
	"fmt"
	"strings"
)

// CoverageTracker tracks supported vs unsupported resources during cost estimation.
type CoverageTracker struct {
	// supported tracks resource types that have handlers.
	supported map[string]int

	// unsupported tracks resource types that don't have handlers.
	unsupported map[string]int

	// totalResources is the total number of resources analyzed.
	totalResources int
}

// NewCoverageTracker creates a new coverage tracker.
func NewCoverageTracker() *CoverageTracker {
	return &CoverageTracker{
		supported:      make(map[string]int),
		unsupported:    make(map[string]int),
		totalResources: 0,
	}
}

// TrackResource records a resource type and whether it's supported.
// resourceType is the Terraform resource type (e.g., "aws_instance").
// isSupported indicates whether a handler exists for this resource type.
func (ct *CoverageTracker) TrackResource(resourceType string, isSupported bool) {
	ct.totalResources++

	if isSupported {
		ct.supported[resourceType]++
	} else {
		ct.unsupported[resourceType]++
	}
}

// CalculateCoverage computes the coverage percentage.
// Returns a value between 0.0 and 100.0.
func (ct *CoverageTracker) CalculateCoverage() float64 {
	if ct.totalResources == 0 {
		return 0.0
	}

	supportedCount := ct.getSupportedCount()
	return (float64(supportedCount) / float64(ct.totalResources)) * 100.0
}

// getSupportedCount returns the total number of supported resources.
func (ct *CoverageTracker) getSupportedCount() int {
	count := 0
	for _, v := range ct.supported {
		count += v
	}
	return count
}

// getUnsupportedCount returns the total number of unsupported resources.
func (ct *CoverageTracker) getUnsupportedCount() int {
	count := 0
	for _, v := range ct.unsupported {
		count += v
	}
	return count
}

// CoverageReport represents a coverage report with detailed statistics.
type CoverageReport struct {
	// TotalResources is the total number of resources analyzed.
	TotalResources int

	// SupportedCount is the number of resources with handlers.
	SupportedCount int

	// UnsupportedCount is the number of resources without handlers.
	UnsupportedCount int

	// CoveragePercentage is the percentage of resources that are supported (0-100).
	CoveragePercentage float64

	// SupportedTypes is a list of supported resource types.
	SupportedTypes []string

	// UnsupportedTypes is a list of unsupported resource types.
	UnsupportedTypes []string

	// ProviderBreakdown contains coverage statistics by provider.
	ProviderBreakdown map[string]ProviderCoverage
}

// ProviderCoverage contains coverage statistics for a specific provider.
type ProviderCoverage struct {
	// Total is the total number of resources for this provider.
	Total int

	// Supported is the number of supported resources for this provider.
	Supported int

	// Unsupported is the number of unsupported resources for this provider.
	Unsupported int

	// CoveragePercentage is the coverage percentage for this provider (0-100).
	CoveragePercentage float64
}

// GenerateReport creates a coverage report with detailed statistics.
func (ct *CoverageTracker) GenerateReport() *CoverageReport {
	supportedCount := ct.getSupportedCount()
	unsupportedCount := ct.getUnsupportedCount()
	coveragePercentage := ct.CalculateCoverage()

	// Build lists of supported and unsupported types.
	supportedTypes := make([]string, 0, len(ct.supported))
	for resourceType := range ct.supported {
		supportedTypes = append(supportedTypes, resourceType)
	}

	unsupportedTypes := make([]string, 0, len(ct.unsupported))
	for resourceType := range ct.unsupported {
		unsupportedTypes = append(unsupportedTypes, resourceType)
	}

	// Calculate provider breakdown.
	providerBreakdown := ct.calculateProviderBreakdown()

	return &CoverageReport{
		TotalResources:     ct.totalResources,
		SupportedCount:     supportedCount,
		UnsupportedCount:    unsupportedCount,
		CoveragePercentage: coveragePercentage,
		SupportedTypes:     supportedTypes,
		UnsupportedTypes:   unsupportedTypes,
		ProviderBreakdown:  providerBreakdown,
	}
}

// calculateProviderBreakdown calculates coverage statistics by provider.
func (ct *CoverageTracker) calculateProviderBreakdown() map[string]ProviderCoverage {
	providerStats := make(map[string]map[string]int) // provider -> {supported, unsupported}

	// Aggregate by provider.
	for resourceType, count := range ct.supported {
		provider := extractProvider(resourceType)
		if providerStats[provider] == nil {
			providerStats[provider] = make(map[string]int)
		}
		providerStats[provider]["supported"] += count
		providerStats[provider]["total"] += count
	}

	for resourceType, count := range ct.unsupported {
		provider := extractProvider(resourceType)
		if providerStats[provider] == nil {
			providerStats[provider] = make(map[string]int)
		}
		providerStats[provider]["unsupported"] += count
		providerStats[provider]["total"] += count
	}

	// Build provider coverage map.
	providerBreakdown := make(map[string]ProviderCoverage)
	for provider, stats := range providerStats {
		total := stats["total"]
		supported := stats["supported"]
		unsupported := stats["unsupported"]

		var coveragePercentage float64
		if total > 0 {
			coveragePercentage = (float64(supported) / float64(total)) * 100.0
		}

		providerBreakdown[provider] = ProviderCoverage{
			Total:              total,
			Supported:          supported,
			Unsupported:        unsupported,
			CoveragePercentage: coveragePercentage,
		}
	}

	return providerBreakdown
}

// extractProvider extracts the provider name from a resource type.
// For example, "aws_instance" -> "aws", "azurerm_virtual_machine" -> "azurerm".
func extractProvider(resourceType string) string {
	parts := strings.SplitN(resourceType, "_", 2)
	if len(parts) > 0 {
		return parts[0]
	}
	return "unknown"
}

// FormatReport formats a coverage report as a human-readable string.
func FormatReport(report *CoverageReport) string {
	var b strings.Builder

	b.WriteString("Resource Coverage Report\n")
	b.WriteString("========================\n\n")

	b.WriteString(fmt.Sprintf("Total Resources: %d\n", report.TotalResources))
	b.WriteString(fmt.Sprintf("Supported: %d\n", report.SupportedCount))
	b.WriteString(fmt.Sprintf("Unsupported: %d\n", report.UnsupportedCount))
	b.WriteString(fmt.Sprintf("Coverage: %.1f%%\n\n", report.CoveragePercentage))

	if len(report.SupportedTypes) > 0 {
		b.WriteString("Supported Resource Types:\n")
		for _, resourceType := range report.SupportedTypes {
			b.WriteString(fmt.Sprintf("  - %s\n", resourceType))
		}
		b.WriteString("\n")
	}

	if len(report.UnsupportedTypes) > 0 {
		b.WriteString("Unsupported Resource Types:\n")
		for _, resourceType := range report.UnsupportedTypes {
			b.WriteString(fmt.Sprintf("  - %s\n", resourceType))
		}
		b.WriteString("\n")
	}

	if len(report.ProviderBreakdown) > 0 {
		b.WriteString("Coverage by Provider:\n")
		for provider, coverage := range report.ProviderBreakdown {
			b.WriteString(fmt.Sprintf("  %s: %.1f%% (%d/%d supported)\n",
				strings.ToUpper(provider),
				coverage.CoveragePercentage,
				coverage.Supported,
				coverage.Total))
		}
	}

	return b.String()
}
