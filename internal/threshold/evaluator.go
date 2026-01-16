package threshold

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/raafeh/terraquote/internal/config"
	"github.com/raafeh/terraquote/internal/estimate"
)

// Evaluation represents the result of threshold evaluation.
type Evaluation struct {
	// Exceeded indicates whether any threshold was exceeded.
	Exceeded bool
	// Action is the action to take: "fail" or "warn".
	Action string
	// Rule is the threshold rule that was matched and evaluated.
	Rule config.ThresholdRule
	// MatchedPath is the path pattern that matched (if path-based).
	MatchedPath string
	// MatchedEnvironment is the environment that matched (if environment-based).
	MatchedEnvironment string
	// Details contains detailed information about the evaluation.
	Details EvaluationDetails
}

// EvaluationDetails contains detailed information about threshold evaluation.
type EvaluationDetails struct {
	// MonthlyCostChange is the actual monthly cost change.
	MonthlyCostChange float64
	// MonthlyThreshold is the monthly threshold that was checked.
	MonthlyThreshold float64
	// MonthlyExceeded indicates if monthly threshold was exceeded.
	MonthlyExceeded bool
	// MonthlyExceededBy is the amount by which monthly threshold was exceeded.
	MonthlyExceededBy float64
	// PercentageChange is the actual percentage cost change.
	PercentageChange float64
	// PercentageThreshold is the percentage threshold that was checked.
	PercentageThreshold float64
	// PercentageExceeded indicates if percentage threshold was exceeded.
	PercentageExceeded bool
	// PercentageExceededBy is the percentage points by which threshold was exceeded.
	PercentageExceededBy float64
	// BaselineCost is the baseline cost used for percentage calculation.
	BaselineCost float64
}

// Evaluator evaluates cost thresholds against estimation results.
type Evaluator struct{}

// NewEvaluator creates a new threshold evaluator.
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// EvaluateThresholds evaluates thresholds against a cost estimation result.
// It selects the appropriate threshold rule based on environment and path matching,
// then evaluates both absolute and percentage thresholds.
func (e *Evaluator) EvaluateThresholds(
	result *estimate.Result,
	thresholdConfig *config.ThresholdConfig,
	baseline *Baseline,
	environment string,
	resourceAddresses []string,
) (*Evaluation, error) {
	if result == nil {
		return nil, fmt.Errorf("result cannot be nil")
	}
	if thresholdConfig == nil {
		// No thresholds configured - always pass.
		return &Evaluation{
			Exceeded: false,
			Action:   "warn",
		}, nil
	}

	// Select the appropriate threshold rule.
	rule := e.selectThresholdRule(thresholdConfig, environment, resourceAddresses)

	// Evaluate thresholds.
	details := e.evaluateThresholds(result, rule, baseline)

	// Determine if threshold was exceeded.
	exceeded := details.MonthlyExceeded || details.PercentageExceeded

	return &Evaluation{
		Exceeded:           exceeded,
		Action:             rule.Action,
		Rule:               rule,
		MatchedPath:        e.findMatchedPath(thresholdConfig, resourceAddresses),
		MatchedEnvironment: environment,
		Details:            details,
	}, nil
}

// selectThresholdRule selects the most specific threshold rule based on environment and path matching.
// Priority: path match > environment match > default.
func (e *Evaluator) selectThresholdRule(
	config *config.ThresholdConfig,
	environment string,
	resourceAddresses []string,
) config.ThresholdRule {
	// Start with default rule.
	rule := config.Default

	// Check for environment match.
	if environment != "" {
		if envRule, ok := config.Environments[environment]; ok {
			rule = e.mergeRules(rule, envRule)
		}
	}

	// Check for path match (most specific wins).
	matchedPath := e.findMatchedPath(config, resourceAddresses)
	if matchedPath != "" {
		if pathRule, ok := config.Paths[matchedPath]; ok {
			rule = e.mergeRules(rule, pathRule)
		}
	}

	return rule
}

// findMatchedPath finds the most specific path pattern that matches any resource address.
// Returns the longest matching path pattern, or empty string if no match.
func (e *Evaluator) findMatchedPath(
	config *config.ThresholdConfig,
	resourceAddresses []string,
) string {
	if len(config.Paths) == 0 {
		return ""
	}

	var bestMatch string
	var bestMatchLen int

	for pathPattern, _ := range config.Paths {
		// Check if any resource address matches this path pattern.
		for _, address := range resourceAddresses {
			if e.matchesPath(address, pathPattern) {
				// Use longest match (most specific).
				if len(pathPattern) > bestMatchLen {
					bestMatch = pathPattern
					bestMatchLen = len(pathPattern)
				}
			}
		}
	}

	return bestMatch
}

// matchesPath checks if a resource address matches a path pattern.
// Supports prefix matching and glob patterns.
func (e *Evaluator) matchesPath(address, pattern string) bool {
	// Normalize paths.
	pattern = strings.TrimSuffix(pattern, "/")
	pattern = strings.TrimPrefix(pattern, "/")

	// Check if address contains the pattern as a prefix.
	// For example, "production/" matches "module.production.aws_instance.web"
	// or "production/aws_instance.web"
	if strings.Contains(address, pattern) {
		// More specific: check if it's a module path or resource path.
		// Match if pattern appears as a module segment or path segment.
		parts := strings.Split(address, ".")
		for _, part := range parts {
			if part == pattern || strings.HasPrefix(part, pattern+"/") {
				return true
			}
		}

		// Also check if address starts with pattern (for direct path matching).
		if strings.HasPrefix(address, pattern) {
			return true
		}
	}

	// Support glob patterns (simple wildcard matching).
	if strings.Contains(pattern, "*") {
		matched, _ := filepath.Match(pattern, address)
		return matched
	}

	return false
}

// mergeRules merges two threshold rules, with the second rule taking precedence for non-zero values.
func (e *Evaluator) mergeRules(base, override config.ThresholdRule) config.ThresholdRule {
	merged := base

	if override.MonthlyIncrease > 0 {
		merged.MonthlyIncrease = override.MonthlyIncrease
	}
	if override.PercentageIncrease > 0 {
		merged.PercentageIncrease = override.PercentageIncrease
	}
	if override.Action != "" {
		merged.Action = override.Action
	}
	if override.BaselineFile != "" {
		merged.BaselineFile = override.BaselineFile
	}

	return merged
}

// evaluateThresholds evaluates both absolute and percentage thresholds.
func (e *Evaluator) evaluateThresholds(
	result *estimate.Result,
	rule config.ThresholdRule,
	baseline *Baseline,
) EvaluationDetails {
	details := EvaluationDetails{
		MonthlyCostChange:   result.TotalCost,
		MonthlyThreshold:    rule.MonthlyIncrease,
		PercentageThreshold: rule.PercentageIncrease,
	}

	// Evaluate absolute threshold.
	if rule.MonthlyIncrease > 0 {
		// Use absolute value of cost change for threshold comparison.
		costChange := result.TotalCost
		if costChange < 0 {
			costChange = -costChange // Use absolute value for increases.
		}

		details.MonthlyExceeded = costChange > rule.MonthlyIncrease
		if details.MonthlyExceeded {
			details.MonthlyExceededBy = costChange - rule.MonthlyIncrease
		}
	}

	// Evaluate percentage threshold.
	if rule.PercentageIncrease > 0 && baseline != nil && baseline.TotalCost > 0 {
		baselineCost := baseline.TotalCost
		costChange := result.TotalCost

		// Calculate percentage change.
		if costChange < 0 {
			// For decreases, calculate as positive percentage of baseline.
			details.PercentageChange = (-costChange / baselineCost) * 100.0
		} else {
			details.PercentageChange = (costChange / baselineCost) * 100.0
		}

		details.BaselineCost = baselineCost
		details.PercentageExceeded = details.PercentageChange > rule.PercentageIncrease
		if details.PercentageExceeded {
			details.PercentageExceededBy = details.PercentageChange - rule.PercentageIncrease
		}
	}

	return details
}

// GetResourceAddresses extracts resource addresses from an estimate result.
func GetResourceAddresses(result *estimate.Result) []string {
	if result == nil {
		return nil
	}

	addresses := make([]string, 0, len(result.ResourceEstimates))
	for _, resEst := range result.ResourceEstimates {
		addresses = append(addresses, resEst.Address)
	}

	return addresses
}
