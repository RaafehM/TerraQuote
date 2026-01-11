// Package output provides output formatting functionality for cost estimates.
package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/threshold"
)

// JenkinsFormatter formats output as plain text for Jenkins console output.
// Jenkins doesn't support markdown in console output, so we use plain text formatting.
type JenkinsFormatter struct {
	// significantChanges contains resources with significant cost changes.
	significantChanges []SignificantChange
	// thresholdEval contains threshold evaluation result (if available).
	thresholdEval *threshold.Evaluation
	// overrideStatus contains override status (if available).
	overrideStatus *OverrideStatus
}

// NewJenkinsFormatter creates a new Jenkins plain text formatter.
func NewJenkinsFormatter() *JenkinsFormatter {
	return &JenkinsFormatter{
		significantChanges: make([]SignificantChange, 0),
	}
}

// SetSignificantChanges sets the list of significant changes to highlight.
func (f *JenkinsFormatter) SetSignificantChanges(changes []SignificantChange) {
	f.significantChanges = changes
}

// SetThresholdEvaluation sets the threshold evaluation result and override status.
func (f *JenkinsFormatter) SetThresholdEvaluation(eval *threshold.Evaluation, override *OverrideStatus) {
	f.thresholdEval = eval
	f.overrideStatus = override
}

// Format writes the estimate result as plain text for Jenkins console.
func (f *JenkinsFormatter) Format(w io.Writer, result *estimate.Result) error {
	if result == nil {
		return fmt.Errorf("result is nil")
	}

	// Handle no infrastructure changes.
	if len(result.ResourceEstimates) == 0 {
		fmt.Fprintf(w, "=== Cost Estimate ===\n\n")
		fmt.Fprintf(w, "No infrastructure changes detected.\n")
		fmt.Fprintf(w, "This build contains only code changes (variables, outputs, etc.) with no resource modifications.\n")
		return nil
	}

	// Header.
	fmt.Fprintf(w, "=== Cost Estimate ===\n\n")

	// Cost summary.
	costChangeStr := formatCostForJenkins(result.TotalCost)
	costIndicator := getCostIndicator(result.TotalCost)
	fmt.Fprintf(w, "Monthly Cost Change: %s %s\n\n", costChangeStr, costIndicator)

	// Summary section.
	f.formatSummary(w, result)

	// Cost breakdown by provider.
	if len(result.ProviderCosts) > 0 {
		f.formatProviderBreakdown(w, result)
	}

	// Significant changes section.
	if len(f.significantChanges) > 0 {
		f.formatSignificantChanges(w)
	}

	// Threshold status section.
	if f.thresholdEval != nil {
		f.formatThresholdStatus(w)
	}

	// Confidence warning.
	if result.Confidence == handlers.ConfidenceUnknown || result.Confidence == handlers.ConfidenceEstimate {
		f.formatConfidenceWarning(w, result)
	}

	// Detailed breakdown.
	f.formatDetailedBreakdown(w, result)

	// Unknown resources warning.
	if len(result.UnknownResources) > 0 {
		f.formatUnknownResources(w, result)
	}

	return nil
}

// formatSummary formats the summary section.
func (f *JenkinsFormatter) formatSummary(w io.Writer, result *estimate.Result) {
	newCount := 0
	modifiedCount := 0
	deletedCount := 0

	for _, resEst := range result.ResourceEstimates {
		for _, action := range resEst.Actions {
			switch action {
			case "create":
				newCount++
			case "update", "replace":
				modifiedCount++
			case "delete":
				deletedCount++
			}
		}
	}

	fmt.Fprintf(w, "Summary:\n")
	fmt.Fprintf(w, "  - New Resources: %d\n", newCount)
	fmt.Fprintf(w, "  - Modified Resources: %d\n", modifiedCount)
	fmt.Fprintf(w, "  - Deleted Resources: %d\n\n", deletedCount)
}

// formatProviderBreakdown formats the cost breakdown by provider.
func (f *JenkinsFormatter) formatProviderBreakdown(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "Cost Breakdown by Provider:\n")
	fmt.Fprintf(w, "  %-10s %20s\n", "Provider", "Monthly Cost Change")
	fmt.Fprintf(w, "  %-10s %20s\n", "--------", "-------------------")

	providers := []string{"aws", "azure", "gcp"}
	for _, provider := range providers {
		cost := result.ProviderCosts[provider]
		if cost != 0 {
			costStr := formatCostForJenkins(cost)
			fmt.Fprintf(w, "  %-10s %20s\n", strings.ToUpper(provider), costStr)
		} else {
			fmt.Fprintf(w, "  %-10s %20s\n", strings.ToUpper(provider), "$0.00")
		}
	}
	fmt.Fprintf(w, "\n")
}

// formatSignificantChanges formats the significant changes section.
func (f *JenkinsFormatter) formatSignificantChanges(w io.Writer) {
	fmt.Fprintf(w, "Significant Changes (> $50/month or > 10%%):\n")
	for _, change := range f.significantChanges {
		costStr := formatCostForJenkins(change.Cost)
		actionSymbol := getActionSymbolForJenkins([]string{change.Action})
		fmt.Fprintf(w, "  %s %s: %s\n", actionSymbol, change.Address, costStr)
	}
	fmt.Fprintf(w, "\n")
}

// formatConfidenceWarning formats the confidence warning section.
func (f *JenkinsFormatter) formatConfidenceWarning(w io.Writer, result *estimate.Result) {
	confidenceStr := formatConfidenceForJenkins(result.Confidence)
	fmt.Fprintf(w, "Confidence: %s\n\n", confidenceStr)

	// Find resources with unknown confidence.
	unknownResources := make([]string, 0)
	for _, resEst := range result.ResourceEstimates {
		if resEst.Estimate != nil && resEst.Estimate.Confidence == handlers.ConfidenceUnknown {
			unknownResources = append(unknownResources, resEst.Address)
		}
	}

	if len(unknownResources) > 0 {
		fmt.Fprintf(w, "Some resources have approximate pricing:\n")
		for _, addr := range unknownResources {
			fmt.Fprintf(w, "  - %s: Pricing unknown\n", addr)
		}
		fmt.Fprintf(w, "\n")
	}
}

// formatDetailedBreakdown formats the detailed breakdown.
func (f *JenkinsFormatter) formatDetailedBreakdown(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "Detailed Breakdown:\n")
	fmt.Fprintf(w, "  %-40s %-8s %15s %10s\n", "Resource", "Change", "Monthly Cost", "Confidence")
	fmt.Fprintf(w, "  %-40s %-8s %15s %10s\n", strings.Repeat("-", 40), strings.Repeat("-", 8), strings.Repeat("-", 15), strings.Repeat("-", 10))

	for _, resEst := range result.ResourceEstimates {
		actionSymbol := getActionSymbolForJenkins(resEst.Actions)
		costStr := formatCostForJenkins(getResourceCost(resEst))
		confidenceStr := formatConfidenceShort(resEst.Estimate.Confidence)

		// Truncate long resource addresses for readability
		address := resEst.Address
		if len(address) > 38 {
			address = address[:35] + "..."
		}

		fmt.Fprintf(w, "  %-40s %-8s %15s %10s\n", address, actionSymbol, costStr, confidenceStr)
	}
	fmt.Fprintf(w, "\n")
}

// formatUnknownResources formats the unknown resources warning.
func (f *JenkinsFormatter) formatUnknownResources(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "WARNING: Unsupported Resources\n")
	fmt.Fprintf(w, "%d resource type(s) not supported for cost estimation:\n\n", len(result.UnknownResources))
	for _, resourceType := range result.UnknownResources {
		fmt.Fprintf(w, "  - %s\n", resourceType)
	}
	fmt.Fprintf(w, "\nTo add support for these resource types, please contribute handlers at:\n")
	fmt.Fprintf(w, "https://github.com/raafeh/terraquote\n\n")
}

// formatCostForJenkins formats a cost value for Jenkins console output.
func formatCostForJenkins(cost float64) string {
	if cost == 0 {
		return "$0.00"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f", -cost)
	}
	return fmt.Sprintf("+$%.2f", cost)
}

// getCostIndicator returns a text indicator based on cost change.
func getCostIndicator(cost float64) string {
	if cost < 0 {
		return "(SAVINGS)"
	}
	if cost > 50 {
		return "(HIGH INCREASE)"
	}
	return ""
}

// getActionSymbolForJenkins returns a symbol for the action.
func getActionSymbolForJenkins(actions []string) string {
	if len(actions) == 0 {
		return "?"
	}

	// Check for replace first (has both create and delete).
	if len(actions) == 2 {
		hasCreate := false
		hasDelete := false
		for _, action := range actions {
			if action == "create" {
				hasCreate = true
			}
			if action == "delete" {
				hasDelete = true
			}
		}
		if hasCreate && hasDelete {
			return "~" // Replace
		}
	}

	// Single action.
	switch actions[0] {
	case "create":
		return "+"
	case "delete":
		return "-"
	case "update":
		return "~"
	case "no-op":
		return "="
	default:
		return "?"
	}
}

// formatConfidenceForJenkins formats confidence for Jenkins console output.
func formatConfidenceForJenkins(confidence handlers.Confidence) string {
	switch confidence {
	case handlers.ConfidenceExact:
		return "High"
	case handlers.ConfidenceEstimate:
		return "Partial"
	case handlers.ConfidenceUnknown:
		return "Low"
	default:
		return "Unknown"
	}
}

// formatThresholdStatus formats the threshold status section.
func (f *JenkinsFormatter) formatThresholdStatus(w io.Writer) {
	eval := f.thresholdEval
	details := eval.Details

	fmt.Fprintf(w, "Cost Threshold Status:\n")

	// Check if override is approved.
	if f.overrideStatus != nil && f.overrideStatus.Approved {
		fmt.Fprintf(w, "  [APPROVED] Threshold Override Approved\n")
		if f.overrideStatus.Approver != "" {
			fmt.Fprintf(w, "  Approved by: %s\n", f.overrideStatus.Approver)
		}
		if f.overrideStatus.Reason != "" {
			fmt.Fprintf(w, "  Reason: %s\n", f.overrideStatus.Reason)
		}
		fmt.Fprintf(w, "\n")
		return
	}

	// Show threshold status.
	if eval.Exceeded {
		if eval.Action == "fail" {
			fmt.Fprintf(w, "  [FAILED] Cost Threshold Exceeded\n")
		} else {
			fmt.Fprintf(w, "  [WARNING] Cost Threshold Warning\n")
		}

		// Monthly threshold info.
		if eval.Rule.MonthlyIncrease > 0 {
			fmt.Fprintf(w, "  Monthly Cost Change: %s\n", formatCostForJenkins(details.MonthlyCostChange))
			fmt.Fprintf(w, "  Threshold: %s\n", formatCostForJenkins(eval.Rule.MonthlyIncrease))
			if details.MonthlyExceeded {
				fmt.Fprintf(w, "  Exceeded by: %s\n", formatCostForJenkins(details.MonthlyExceededBy))
			}
		}

		// Percentage threshold info.
		if eval.Rule.PercentageIncrease > 0 && details.BaselineCost > 0 {
			fmt.Fprintf(w, "  Current Monthly Cost: %s\n", formatCostForJenkins(details.BaselineCost))
			fmt.Fprintf(w, "  Proposed Monthly Cost: %s\n", formatCostForJenkins(details.BaselineCost+details.MonthlyCostChange))
			fmt.Fprintf(w, "  Increase: %s (%.1f%%)\n", formatCostForJenkins(details.MonthlyCostChange), details.PercentageChange)
			fmt.Fprintf(w, "  Threshold: %.1f%%\n", eval.Rule.PercentageIncrease)
			if details.PercentageExceeded {
				fmt.Fprintf(w, "  Exceeded by: %.1f percentage points\n", details.PercentageExceededBy)
			}
		}

		// Action.
		fmt.Fprintf(w, "  Action: %s", eval.Action)
		if eval.Action == "fail" {
			fmt.Fprintf(w, " (CI/CD check will fail)\n")
		} else {
			fmt.Fprintf(w, " (warning only)\n")
		}
		fmt.Fprintf(w, "\n")
	} else {
		fmt.Fprintf(w, "  [OK] Cost within thresholds\n")
		if eval.Rule.MonthlyIncrease > 0 {
			fmt.Fprintf(w, "  Monthly threshold: %s\n", formatCostForJenkins(eval.Rule.MonthlyIncrease))
		}
		if eval.Rule.PercentageIncrease > 0 {
			fmt.Fprintf(w, "  Percentage threshold: %.1f%%\n", eval.Rule.PercentageIncrease)
		}
		fmt.Fprintf(w, "\n")
	}
}
