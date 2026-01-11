// Package output provides output formatting functionality for cost estimates.
package output

import (
	"fmt"
	"io"

	"github.com/raafeh/terraquote/internal/estimate"
	"github.com/raafeh/terraquote/internal/threshold"
)

// UnifiedFormatter provides a unified interface for formatting cost estimates
// across all CI/CD platforms. It automatically detects the platform and uses
// the appropriate formatter.
type UnifiedFormatter struct {
	formatter PlatformFormatter
	platform  Platform
}

// NewUnifiedFormatter creates a new unified formatter that auto-detects the platform.
func NewUnifiedFormatter() (*UnifiedFormatter, error) {
	formatter, platform, err := GetFormatterAuto()
	if err != nil {
		return nil, fmt.Errorf("failed to create formatter: %w", err)
	}

	return &UnifiedFormatter{
		formatter: formatter,
		platform:  platform,
	}, nil
}

// NewUnifiedFormatterForPlatform creates a new unified formatter for a specific platform.
func NewUnifiedFormatterForPlatform(platformStr string) (*UnifiedFormatter, error) {
	formatter, err := GetFormatterForPlatform(platformStr)
	if err != nil {
		return nil, fmt.Errorf("failed to create formatter for platform %s: %w", platformStr, err)
	}

	platform := Platform(platformStr)
	return &UnifiedFormatter{
		formatter: formatter,
		platform:  platform,
	}, nil
}

// GetPlatform returns the detected or specified platform.
func (f *UnifiedFormatter) GetPlatform() Platform {
	return f.platform
}

// Format writes the estimate result using the appropriate formatter for the platform.
func (f *UnifiedFormatter) Format(w io.Writer, result *estimate.Result) error {
	return f.formatter.Format(w, result)
}

// SetSignificantChanges sets the list of significant changes to highlight.
func (f *UnifiedFormatter) SetSignificantChanges(changes []SignificantChange) {
	f.formatter.SetSignificantChanges(changes)
}

// SetThresholdEvaluation sets the threshold evaluation result and override status.
func (f *UnifiedFormatter) SetThresholdEvaluation(eval *threshold.Evaluation, override *OverrideStatus) {
	f.formatter.SetThresholdEvaluation(eval, override)
}
