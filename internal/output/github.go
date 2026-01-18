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

// GitHubFormatter formats output as GitHub markdown for PR comments.
type GitHubFormatter struct {
	// significantChanges contains resources with significant cost changes.
	significantChanges []SignificantChange
	// thresholdEval contains threshold evaluation result (if available).
	thresholdEval *threshold.Evaluation
	// overrideStatus contains override status (if available).
	overrideStatus *OverrideStatus
}

// OverrideStatus represents the status of a cost threshold override.
// This is a copy of github.OverrideStatus to avoid import cycles.
type OverrideStatus struct {
	// Approved indicates whether the threshold override is approved.
	Approved bool
	// Method is the method of approval: "label", "comment", or "" if not approved.
	Method string
	// Approver is the username of the person who approved (if available).
	Approver string
	// Reason is any reason provided in the approval (if available).
	Reason string
}

// SignificantChange represents a resource with a significant cost change.
type SignificantChange struct {
	Address string
	Cost    float64
	Action  string
}

// NewGitHubFormatter creates a new GitHub markdown formatter.
func NewGitHubFormatter() *GitHubFormatter {
	return &GitHubFormatter{
		significantChanges: make([]SignificantChange, 0),
	}
}

// GetSignificantChanges returns the significant changes. This is exported for testing purposes.
func (f *GitHubFormatter) GetSignificantChanges() []SignificantChange {
	return f.significantChanges
}

// SetSignificantChanges sets the list of significant changes to highlight.
func (f *GitHubFormatter) SetSignificantChanges(changes []SignificantChange) {
	f.significantChanges = changes
}

// SetThresholdEvaluation sets the threshold evaluation result and override status.
func (f *GitHubFormatter) SetThresholdEvaluation(eval *threshold.Evaluation, override *OverrideStatus) {
	f.thresholdEval = eval
	f.overrideStatus = override
}

// Format writes the estimate result as GitHub markdown.
func (f *GitHubFormatter) Format(w io.Writer, result *estimate.Result) error {
	if result == nil {
		return fmt.Errorf("result is nil")
	}

	// Handle no infrastructure changes.
	if len(result.ResourceEstimates) == 0 {
		fmt.Fprintf(w, "## 💰 Cost Estimate\n\n")
		fmt.Fprintf(w, "**No infrastructure changes detected in this PR.**\n\n")
		fmt.Fprintf(w, "This PR contains only code changes (variables, outputs, etc.) with no resource modifications.\n")
		return nil
	}

	// Header.
	fmt.Fprintf(w, "## 💰 Cost Estimate\n\n")

	// Cost summary.
	costChangeStr := FormatCostForGitHub(result.TotalCost)
	costEmoji := GetCostEmoji(result.TotalCost)
	fmt.Fprintf(w, "**Monthly Cost Change:** %s %s\n\n", costChangeStr, costEmoji)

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

	// Detailed breakdown (collapsible).
	f.formatDetailedBreakdown(w, result)

	// Unknown resources warning.
	if len(result.UnknownResources) > 0 {
		f.formatUnknownResources(w, result)
	}

	return nil
}

// formatSummary formats the summary section.
func (f *GitHubFormatter) formatSummary(w io.Writer, result *estimate.Result) {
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

	fmt.Fprintf(w, "### Summary\n\n")
	fmt.Fprintf(w, "- **New Resources:** %d\n", newCount)
	fmt.Fprintf(w, "- **Modified Resources:** %d\n", modifiedCount)
	fmt.Fprintf(w, "- **Deleted Resources:** %d\n\n", deletedCount)
}

// formatProviderBreakdown formats the cost breakdown by provider.
func (f *GitHubFormatter) formatProviderBreakdown(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "### Cost Breakdown by Provider\n\n")
	fmt.Fprintf(w, "| Provider | Monthly Cost Change |\n")
	fmt.Fprintf(w, "|----------|---------------------|\n")

	providers := []string{"aws", "azure", "gcp"}
	for _, provider := range providers {
		cost := result.ProviderCosts[provider]
		if cost != 0 {
			costStr := FormatCostForGitHub(cost)
			fmt.Fprintf(w, "| %s      | %s            |\n", strings.ToUpper(provider), costStr)
		} else {
			fmt.Fprintf(w, "| %s      | $0.00               |\n", strings.ToUpper(provider))
		}
	}
	fmt.Fprintf(w, "\n")
}

// formatSignificantChanges formats the significant changes section.
func (f *GitHubFormatter) formatSignificantChanges(w io.Writer) {
	fmt.Fprintf(w, "### Significant Changes (> $50/month or > 10%%)\n\n")
	for _, change := range f.significantChanges {
		costStr := FormatCostForGitHub(change.Cost)
		actionEmoji := getActionEmoji(change.Action)
		fmt.Fprintf(w, "- %s `%s`: %s\n", actionEmoji, change.Address, costStr)
	}
	fmt.Fprintf(w, "\n")
}

// formatConfidenceWarning formats the confidence warning section.
func (f *GitHubFormatter) formatConfidenceWarning(w io.Writer, result *estimate.Result) {
	confidenceStr := FormatConfidenceForGitHub(result.Confidence)
	fmt.Fprintf(w, "### Confidence: %s\n\n", confidenceStr)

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
			fmt.Fprintf(w, "- `%s`: Pricing unknown\n", addr)
		}
		fmt.Fprintf(w, "\n")
	}
}

// formatDetailedBreakdown formats the detailed breakdown in a collapsible section.
func (f *GitHubFormatter) formatDetailedBreakdown(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "<details>\n")
	fmt.Fprintf(w, "<summary>View Detailed Breakdown</summary>\n\n")
	fmt.Fprintf(w, "| Resource | Change | Monthly Cost | Confidence |\n")
	fmt.Fprintf(w, "|----------|--------|--------------|------------|\n")

	for _, resEst := range result.ResourceEstimates {
		actionSymbol := GetActionSymbolForGitHub(resEst.Actions)
		costStr := FormatCostForGitHub(getResourceCost(resEst))
		confidenceStr := formatConfidenceShort(resEst.Estimate.Confidence)

		fmt.Fprintf(w, "| `%s` | %s | %s | %s |\n",
			resEst.Address, actionSymbol, costStr, confidenceStr)
	}

	fmt.Fprintf(w, "\n</details>\n\n")
}

// formatUnknownResources formats the unknown resources warning.
func (f *GitHubFormatter) formatUnknownResources(w io.Writer, result *estimate.Result) {
	fmt.Fprintf(w, "### ⚠️ Unsupported Resources\n\n")
	fmt.Fprintf(w, "%d resource type(s) not supported for cost estimation:\n\n", len(result.UnknownResources))
	for _, resourceType := range result.UnknownResources {
		fmt.Fprintf(w, "- `%s`\n", resourceType)
	}
	fmt.Fprintf(w, "\nTo add support for these resource types, please contribute handlers at:\n")
	fmt.Fprintf(w, "https://github.com/raafeh/terraquote\n\n")
}

// formatCostForGitHub formats a cost value for GitHub markdown.
// FormatCostForGitHub formats a cost value for GitHub output.
// This function is exported for testing purposes.
func FormatCostForGitHub(cost float64) string {
	if cost == 0 {
		return "$0.00"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f", -cost)
	}
	return fmt.Sprintf("+$%.2f", cost)
}

// getActionSymbolForGitHub returns a symbol for the action.
// GetActionSymbolForGitHub returns the symbol for actions in GitHub format.
// This function is exported for testing purposes.
func GetActionSymbolForGitHub(actions []string) string {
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

// formatConfidenceForGitHub formats confidence for GitHub markdown.
// FormatConfidenceForGitHub formats a confidence level for GitHub output.
// This function is exported for testing purposes.
func FormatConfidenceForGitHub(confidence handlers.Confidence) string {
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
func (f *GitHubFormatter) formatThresholdStatus(w io.Writer) {
	eval := f.thresholdEval
	details := eval.Details

	fmt.Fprintf(w, "### Cost Threshold Status\n\n")

	// Check if override is approved.
	if f.overrideStatus != nil && f.overrideStatus.Approved {
		fmt.Fprintf(w, "✅ **Threshold Override Approved**\n\n")
		if f.overrideStatus.Approver != "" {
			fmt.Fprintf(w, "Approved by: @%s\n", f.overrideStatus.Approver)
		}
		if f.overrideStatus.Reason != "" {
			fmt.Fprintf(w, "Reason: %s\n", f.overrideStatus.Reason)
		}
		if f.overrideStatus.Method == "label" {
			fmt.Fprintf(w, "Method: PR label\n")
		} else if f.overrideStatus.Method == "comment" {
			fmt.Fprintf(w, "Method: PR comment\n")
		}
		fmt.Fprintf(w, "\n")
		return
	}

	// Show threshold status.
	if eval.Exceeded {
		if eval.Action == "fail" {
			fmt.Fprintf(w, "❌ **Cost Threshold Exceeded**\n\n")
		} else {
			fmt.Fprintf(w, "⚠️ **Cost Threshold Warning**\n\n")
		}

		// Monthly threshold info.
		if eval.Rule.MonthlyIncrease > 0 {
			fmt.Fprintf(w, "**Monthly Cost Change:** %s\n", FormatCostForGitHub(details.MonthlyCostChange))
			fmt.Fprintf(w, "**Threshold:** %s\n", FormatCostForGitHub(eval.Rule.MonthlyIncrease))
			if details.MonthlyExceeded {
				fmt.Fprintf(w, "**Exceeded by:** %s\n", FormatCostForGitHub(details.MonthlyExceededBy))
			}
			fmt.Fprintf(w, "\n")
		}

		// Percentage threshold info.
		if eval.Rule.PercentageIncrease > 0 && details.BaselineCost > 0 {
			fmt.Fprintf(w, "**Current Monthly Cost:** %s\n", FormatCostForGitHub(details.BaselineCost))
			fmt.Fprintf(w, "**Proposed Monthly Cost:** %s\n", FormatCostForGitHub(details.BaselineCost+details.MonthlyCostChange))
			fmt.Fprintf(w, "**Increase:** %s (%.1f%%)\n", FormatCostForGitHub(details.MonthlyCostChange), details.PercentageChange)
			fmt.Fprintf(w, "**Threshold:** %.1f%%\n", eval.Rule.PercentageIncrease)
			if details.PercentageExceeded {
				fmt.Fprintf(w, "**Exceeded by:** %.1f percentage points\n", details.PercentageExceededBy)
			}
			fmt.Fprintf(w, "\n")
		}

		// Matched rule info.
		if eval.MatchedPath != "" {
			fmt.Fprintf(w, "**Matched path pattern:** `%s`\n", eval.MatchedPath)
		}
		if eval.MatchedEnvironment != "" {
			fmt.Fprintf(w, "**Matched environment:** `%s`\n", eval.MatchedEnvironment)
		}

		// Action and override instructions.
		fmt.Fprintf(w, "\n**Action:** %s", eval.Action)
		if eval.Action == "fail" {
			fmt.Fprintf(w, " (CI/CD check will fail)\n\n")
			fmt.Fprintf(w, "To override this threshold, add the `cost-approval` label to this PR or comment `/cost-approve` with a reason.\n\n")
		} else {
			fmt.Fprintf(w, " (warning only)\n\n")
		}
	} else {
		fmt.Fprintf(w, "✅ **Cost within thresholds**\n\n")
		if eval.Rule.MonthlyIncrease > 0 {
			fmt.Fprintf(w, "Monthly threshold: %s\n", FormatCostForGitHub(eval.Rule.MonthlyIncrease))
		}
		if eval.Rule.PercentageIncrease > 0 {
			fmt.Fprintf(w, "Percentage threshold: %.1f%%\n", eval.Rule.PercentageIncrease)
		}
		fmt.Fprintf(w, "\n")
	}
}
