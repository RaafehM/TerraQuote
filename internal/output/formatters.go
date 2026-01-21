// Package output provides output formatting functionality for cost estimates.
// It supports multiple output formats: table, JSON, and detailed.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/handlers"
	"github.com/raafeh/terraquote/internal/parser"
)

// Formatter is the interface for output formatters.
type Formatter interface {
	// Format writes the formatted output to the given writer.
	Format(w io.Writer, result *estimate.Result) error
}

// TableFormatter formats output as a human-readable table.
type TableFormatter struct{}

// NewTableFormatter creates a new table formatter.
func NewTableFormatter() *TableFormatter {
	return &TableFormatter{}
}

// Format writes the estimate result as a table.
func (f *TableFormatter) Format(w io.Writer, result *estimate.Result) error {
	if result == nil {
		return fmt.Errorf("result is nil")
	}

	// Header.
	fmt.Fprintf(w, "Monthly Cost Estimate\n")
	fmt.Fprintf(w, "====================\n\n")

	if len(result.ResourceEstimates) == 0 {
		fmt.Fprintf(w, "No resource changes found in plan.\n")
		return nil
	}

	// Resource changes table.
	fmt.Fprintf(w, "Resource Changes:\n")
	for _, resEst := range result.ResourceEstimates {
		actionSymbol := GetActionSymbol(resEst.Actions)
		confidenceStr := FormatConfidence(resEst.Estimate.Confidence)

		// Determine if this is a delete action (saving money - green).
		isDelete := parser.IsDeleteAction(resEst.Actions)

		// Format fixed cost with color coding.
		var fixedCostStr string
		if resEst.Estimate != nil {
			if isDelete {
				// Delete actions save money - show in green.
				fixedCostStr = ApplyGreen(FormatCost(resEst.Estimate.Cost))
			} else if resEst.Estimate.Cost > 0 {
				// Positive costs - show in red.
				fixedCostStr = ApplyRed(FormatCost(resEst.Estimate.Cost))
			} else {
				// Zero or negative (already handled by delete case).
				fixedCostStr = FormatCost(resEst.Estimate.Cost)
			}
		} else {
			fixedCostStr = FormatCost(0)
		}

		// Show fixed cost.
		fmt.Fprintf(w, "  %s %-40s %12s", actionSymbol, resEst.Address, fixedCostStr)
		if resEst.Estimate != nil && resEst.Estimate.Confidence == handlers.ConfidenceUnknown {
			fmt.Fprintf(w, " (%s)", confidenceStr)
		}

		// Show usage cost if available.
		if resEst.UsageCost != nil && resEst.UsageCost.TotalCost != 0 {
			var usageCostStr string
			if isDelete {
				usageCostStr = ApplyGreen(FormatCost(resEst.UsageCost.TotalCost))
			} else if resEst.UsageCost.TotalCost > 0 {
				usageCostStr = ApplyRed(FormatCost(resEst.UsageCost.TotalCost))
			} else {
				usageCostStr = FormatCost(resEst.UsageCost.TotalCost)
			}
			fmt.Fprintf(w, " + usage: %s", usageCostStr)
		}
		fmt.Fprintf(w, "\n")
	}

	// Summary.
	fmt.Fprintf(w, "\n")

	// Show fixed vs usage cost breakdown if usage costs exist.
	if result.UsageCost != 0 {
		fmt.Fprintf(w, "Fixed Costs (Provisioned): %s\n", ColorCost(result.FixedCost))
		fmt.Fprintf(w, "Usage-Based Costs: %s\n", ColorCost(result.UsageCost))
		fmt.Fprintf(w, "Total Monthly Cost Change: %s\n", ColorCost(result.TotalCost))

		// Show percentage breakdown.
		if result.TotalCost != 0 {
			fixedPercent := (result.FixedCost / result.TotalCost) * 100
			usagePercent := (result.UsageCost / result.TotalCost) * 100
			fmt.Fprintf(w, "  Fixed: %.1f%% | Usage: %.1f%%\n", fixedPercent, usagePercent)
		}
	} else {
		fmt.Fprintf(w, "Total Monthly Cost Change: %s\n", ColorCost(result.TotalCost))
	}

	// Provider breakdown.
	if len(result.ProviderCosts) > 0 {
		fmt.Fprintf(w, "\nBy Provider:\n")
		for provider, cost := range result.ProviderCosts {
			if cost != 0 {
				fmt.Fprintf(w, "  %s: %s\n", strings.ToUpper(provider), ColorCost(cost))
			}
		}
	}

	// Confidence.
	fmt.Fprintf(w, "Confidence: %s\n", FormatConfidence(result.Confidence))

	// Unknown resources warning.
	if len(result.UnknownResources) > 0 {
		fmt.Fprintf(w, "\n⚠️  Warning: %d resource type(s) not supported for cost estimation:\n", len(result.UnknownResources))
		for _, resourceType := range result.UnknownResources {
			fmt.Fprintf(w, "  - %s\n", resourceType)
		}
		fmt.Fprintf(w, "\n  To add support for these resource types, please contribute handlers at:\n")
		fmt.Fprintf(w, "  %s\n", "https://github.com/raafeh/terraquote")
	}

	return nil
}

// JSONFormatter formats output as JSON.
type JSONFormatter struct{}

// NewJSONFormatter creates a new JSON formatter.
func NewJSONFormatter() *JSONFormatter {
	return &JSONFormatter{}
}

// JSONResult represents the JSON output structure.
type JSONResult struct {
	TotalCost        float64                `json:"total_cost"`
	FixedCost        float64                `json:"fixed_cost,omitempty"`
	UsageCost        float64                `json:"usage_cost,omitempty"`
	Confidence       string                 `json:"confidence"`
	ProviderCosts    map[string]float64     `json:"provider_costs"`
	Resources        []JSONResourceEstimate `json:"resources"`
	UnknownResources []string               `json:"unknown_resources,omitempty"`
}

// JSONResourceEstimate represents a resource estimate in JSON format.
type JSONResourceEstimate struct {
	Address    string         `json:"address"`
	Type       string         `json:"type"`
	Actions    []string       `json:"actions"`
	Cost       float64        `json:"cost"`
	UsageCost  *JSONUsageCost `json:"usage_cost,omitempty"`
	Confidence string         `json:"confidence"`
	Source     string         `json:"source"`
	Details    string         `json:"details,omitempty"`
	Error      string         `json:"error,omitempty"`
}

// JSONUsageCost represents usage cost in JSON format.
type JSONUsageCost struct {
	TotalCost      float64             `json:"total_cost"`
	ComponentCosts []JSONComponentCost `json:"component_costs"`
}

// JSONComponentCost represents a usage component cost in JSON format.
type JSONComponentCost struct {
	Component string  `json:"component"`
	Usage     float64 `json:"usage"`
	UnitPrice float64 `json:"unit_price"`
	Cost      float64 `json:"cost"`
	Found     bool    `json:"found"`
}

// Format writes the estimate result as JSON.
func (f *JSONFormatter) Format(w io.Writer, result *estimate.Result) error {
	if result == nil {
		return fmt.Errorf("result is nil")
	}

	jsonResult := JSONResult{
		TotalCost:        result.TotalCost,
		FixedCost:        result.FixedCost,
		UsageCost:        result.UsageCost,
		Confidence:       string(result.Confidence),
		ProviderCosts:    result.ProviderCosts,
		Resources:        make([]JSONResourceEstimate, 0, len(result.ResourceEstimates)),
		UnknownResources: result.UnknownResources,
	}

	for _, resEst := range result.ResourceEstimates {
		jsonRes := JSONResourceEstimate{
			Address:    resEst.Address,
			Type:       resEst.Type,
			Actions:    resEst.Actions,
			Confidence: string(resEst.Estimate.Confidence),
			Source:     string(resEst.Estimate.Source),
		}

		if resEst.Estimate != nil {
			jsonRes.Cost = resEst.Estimate.Cost
			jsonRes.Details = resEst.Estimate.Details
		}

		// Add usage cost if available.
		if resEst.UsageCost != nil && resEst.UsageCost.TotalCost != 0 {
			jsonUsageCost := JSONUsageCost{
				TotalCost:      resEst.UsageCost.TotalCost,
				ComponentCosts: make([]JSONComponentCost, 0, len(resEst.UsageCost.ComponentCosts)),
			}
			for _, compCost := range resEst.UsageCost.ComponentCosts {
				jsonUsageCost.ComponentCosts = append(jsonUsageCost.ComponentCosts, JSONComponentCost{
					Component: compCost.Component,
					Usage:     compCost.Usage,
					UnitPrice: compCost.UnitPrice,
					Cost:      compCost.Cost,
					Found:     compCost.Found,
				})
			}
			jsonRes.UsageCost = &jsonUsageCost
		}

		if resEst.Error != nil {
			jsonRes.Error = resEst.Error.Error()
		}

		jsonResult.Resources = append(jsonResult.Resources, jsonRes)
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(jsonResult)
}

// DetailedFormatter formats output as a detailed human-readable report.
type DetailedFormatter struct{}

// NewDetailedFormatter creates a new detailed formatter.
func NewDetailedFormatter() *DetailedFormatter {
	return &DetailedFormatter{}
}

// Format writes the estimate result as a detailed report.
func (f *DetailedFormatter) Format(w io.Writer, result *estimate.Result) error {
	if result == nil {
		return fmt.Errorf("result is nil")
	}

	// Header.
	fmt.Fprintf(w, "Monthly Cost Estimate - Detailed Report\n")
	fmt.Fprintf(w, "=======================================\n\n")

	if len(result.ResourceEstimates) == 0 {
		fmt.Fprintf(w, "No resource changes found in plan.\n")
		return nil
	}

	// Group by provider.
	providerGroups := make(map[string][]estimate.ResourceEstimate)
	for _, resEst := range result.ResourceEstimates {
		provider, _, _ := parseProviderFromAddress(resEst.Address)
		providerGroups[provider] = append(providerGroups[provider], resEst)
	}

	// Output by provider.
	for provider, resources := range providerGroups {
		fmt.Fprintf(w, "%s Resources:\n", strings.ToUpper(provider))
		providerTotal := 0.0
		for _, resEst := range resources {
			actionSymbol := GetActionSymbol(resEst.Actions)
			fixedCostStr := FormatCost(resEst.Estimate.Cost)
			confidenceStr := FormatConfidence(resEst.Estimate.Confidence)

			fmt.Fprintf(w, "  %s %-40s %12s (%s)\n", actionSymbol, resEst.Address, fixedCostStr, confidenceStr)

			// Show usage cost breakdown if available.
			if resEst.UsageCost != nil && resEst.UsageCost.TotalCost != 0 {
				fmt.Fprintf(w, "      Usage Costs:\n")
				for _, compCost := range resEst.UsageCost.ComponentCosts {
					if compCost.Found && compCost.Cost > 0 {
						fmt.Fprintf(w, "        - %s: %s (%.2f × $%.4f)\n",
							compCost.Component,
							FormatCost(compCost.Cost),
							compCost.Usage,
							compCost.UnitPrice)
					}
				}
				fmt.Fprintf(w, "      Total Usage: %s\n", FormatCost(resEst.UsageCost.TotalCost))
			}

			if resEst.Estimate.Details != "" {
				fmt.Fprintf(w, "      %s\n", resEst.Estimate.Details)
			}
			if resEst.Error != nil {
				fmt.Fprintf(w, "      Error: %v\n", resEst.Error)
			}

			totalResourceCost := resEst.Estimate.Cost
			if resEst.UsageCost != nil {
				totalResourceCost += resEst.UsageCost.TotalCost
			}
			providerTotal += totalResourceCost
		}
		fmt.Fprintf(w, "  Total %s: %s\n\n", strings.ToUpper(provider), FormatCost(providerTotal))
	}

	// Grand total.
	fmt.Fprintf(w, "Grand Total Monthly Cost Change: %s\n", FormatCost(result.TotalCost))
	if result.UsageCost != 0 {
		fmt.Fprintf(w, "  Fixed: %s | Usage: %s\n", FormatCost(result.FixedCost), FormatCost(result.UsageCost))
		if result.TotalCost != 0 {
			fixedPercent := (result.FixedCost / result.TotalCost) * 100
			usagePercent := (result.UsageCost / result.TotalCost) * 100
			fmt.Fprintf(w, "  Fixed: %.1f%% | Usage: %.1f%%\n", fixedPercent, usagePercent)
		}
	}
	fmt.Fprintf(w, "Overall Confidence: %s\n", FormatConfidence(result.Confidence))

	// Unknown resources.
	if len(result.UnknownResources) > 0 {
		fmt.Fprintf(w, "\n⚠️  Warning: %d resource type(s) not supported for cost estimation:\n", len(result.UnknownResources))
		for _, resourceType := range result.UnknownResources {
			fmt.Fprintf(w, "  - %s\n", resourceType)
		}
		fmt.Fprintf(w, "\n  To add support for these resource types, please contribute handlers at:\n")
		fmt.Fprintf(w, "  %s\n", "https://github.com/raafeh/terraquote")
	}

	return nil
}

// getActionSymbol returns a symbol for the action.
// GetActionSymbol returns the symbol for a list of actions.
// This function is exported for testing purposes.
func GetActionSymbol(actions []string) string {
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

// formatCost formats a cost value as a currency string.
// FormatCost formats a cost value as a string.
// This function is exported for testing purposes.
func FormatCost(cost float64) string {
	if cost == 0 {
		return "$0.00/month"
	}
	if cost < 0 {
		return fmt.Sprintf("-$%.2f/month", -cost)
	}
	return fmt.Sprintf("$%.2f/month", cost)
}

// formatConfidence formats a confidence level as a human-readable string.
// FormatConfidence formats a confidence level as a human-readable string.
// This function is exported for testing purposes.
func FormatConfidence(confidence handlers.Confidence) string {
	switch confidence {
	case handlers.ConfidenceExact:
		return "High (exact pricing)"
	case handlers.ConfidenceEstimate:
		return "Medium (estimated pricing)"
	case handlers.ConfidenceUnknown:
		return "Low (pricing unknown)"
	default:
		return "Unknown"
	}
}

// parseProviderFromAddress extracts the provider from a resource address.
func parseProviderFromAddress(address string) (provider, resourceType string, err error) {
	parts := strings.Split(address, ".")
	if len(parts) == 0 {
		return "unknown", "", fmt.Errorf("invalid address format")
	}

	// First part might be "module" or the resource type.
	firstPart := parts[0]
	if firstPart == "module" {
		// Module address, skip to resource part.
		if len(parts) < 3 {
			return "unknown", "", fmt.Errorf("invalid module address format")
		}
		// Find the resource type part (contains underscore).
		for i := 1; i < len(parts); i++ {
			if strings.Contains(parts[i], "_") {
				resourceType = parts[i]
				providerParts := strings.SplitN(resourceType, "_", 2)
				if len(providerParts) >= 1 {
					provider = providerParts[0]
				}
				return provider, resourceType, nil
			}
		}
		return "unknown", "", fmt.Errorf("could not extract provider from module address")
	}

	// Direct resource address.
	if strings.Contains(firstPart, "_") {
		resourceType = firstPart
		providerParts := strings.SplitN(resourceType, "_", 2)
		if len(providerParts) >= 1 {
			provider = providerParts[0]
		}
		return provider, resourceType, nil
	}

	return "unknown", "", fmt.Errorf("could not parse address")
}
