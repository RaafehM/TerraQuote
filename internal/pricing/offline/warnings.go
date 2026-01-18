package offline

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/raafeh/terraquote/internal/pricing"
)

// WarningGenerator generates warning messages for stale pricing data.
type WarningGenerator struct {
	// toleranceDays is the tolerance threshold in days.
	toleranceDays int
}

// NewWarningGenerator creates a new warning generator.
func NewWarningGenerator(toleranceDays int) *WarningGenerator {
	if toleranceDays <= 0 {
		toleranceDays = 30 // Default to 30 days
	}

	return &WarningGenerator{
		toleranceDays: toleranceDays,
	}
}

// GenerateWarning generates a warning message for stale pricing data.
func (g *WarningGenerator) GenerateWarning(info *FreshnessInfo) string {
	if info == nil {
		return ""
	}

	switch info.Status {
	case FreshnessFresh:
		return "" // No warning for fresh data
	case FreshnessStale:
		return fmt.Sprintf("⚠️  Warning: Pricing data for %s is %d days old (exceeds %d-day tolerance). Estimates may be inaccurate.",
			info.Provider, info.Age, info.ToleranceDays)
	case FreshnessVeryStale:
		return fmt.Sprintf("❌ Warning: Pricing data for %s is %d days old (exceeds %d-day tolerance). Estimates may be significantly inaccurate.",
			info.Provider, info.Age, info.ToleranceDays)
	default:
		return ""
	}
}

// GenerateWarnings generates warning messages for all providers with stale data.
func (g *WarningGenerator) GenerateWarnings(infos map[pricing.Provider]*FreshnessInfo) []string {
	var warnings []string

	for _, info := range infos {
		if warning := g.GenerateWarning(info); warning != "" {
			warnings = append(warnings, warning)
		}
	}

	return warnings
}

// GenerateSummary generates a summary message about pricing data freshness.
func (g *WarningGenerator) GenerateSummary(infos map[pricing.Provider]*FreshnessInfo) string {
	if len(infos) == 0 {
		return "No pricing data available."
	}

	var parts []string
	parts = append(parts, "Pricing Data Freshness:")

	for _, provider := range []pricing.Provider{
		pricing.ProviderAWS,
		pricing.ProviderAzure,
		pricing.ProviderGCP,
	} {
		info, ok := infos[provider]
		if !ok {
			continue
		}

		statusIcon := g.getStatusIcon(info.Status)
		parts = append(parts, fmt.Sprintf("  %s %s: %d days old (%s)",
			statusIcon, provider, info.Age, cases.Title(language.English).String(string(info.Status))))
	}

	parts = append(parts, fmt.Sprintf("Tolerance: %d days", g.toleranceDays))

	return strings.Join(parts, "\n")
}

// getStatusIcon returns an icon for the freshness status.
func (g *WarningGenerator) getStatusIcon(status FreshnessStatus) string {
	switch status {
	case FreshnessFresh:
		return "✅"
	case FreshnessStale:
		return "⚠️"
	case FreshnessVeryStale:
		return "❌"
	default:
		return "❓"
	}
}

// ShouldWarn returns whether a warning should be shown for the given freshness info.
func (g *WarningGenerator) ShouldWarn(info *FreshnessInfo) bool {
	if info == nil {
		return false
	}
	return info.Status != FreshnessFresh
}
