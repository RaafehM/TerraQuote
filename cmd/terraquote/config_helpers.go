package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/raafeh/terraquote/internal/config"
	"github.com/raafeh/terraquote/internal/pricing/cache"
	"github.com/spf13/cobra"
)

var (
	// configFilePath is the location of the configuration file supplied via CLI.
	configFilePath string

	// appConfig is the loaded configuration shared across commands.
	appConfig *config.Config
)

// loadAppConfig loads the configuration once for the current process.
func loadAppConfig() error {
	if appConfig != nil {
		return nil
	}

	cfg, err := config.LoadConfig(configFilePath)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	appConfig = cfg
	return nil
}

// applyOutputDefaults sets output defaults from config when flags are not set.
func applyOutputDefaults(cmd *cobra.Command, formatFlag *string, outputFlag *string) {
	if appConfig == nil || appConfig.Output == nil {
		return
	}

	if *formatFlag == "" && appConfig.Output.DefaultFormat != "" {
		*formatFlag = appConfig.Output.DefaultFormat
	}

	if *outputFlag == "" && appConfig.Output.OutputFile != "" {
		*outputFlag = appConfig.Output.OutputFile
	}
}

// applyUsageDefaults sets usage defaults from config when flags are not set.
func applyUsageDefaults(cmd *cobra.Command, usageProfile *string, usageFile *string) {
	if appConfig == nil || appConfig.Usage == nil {
		return
	}

	if *usageProfile == "" && appConfig.Usage.DefaultProfile != "" {
		*usageProfile = appConfig.Usage.DefaultProfile
	}

	if *usageFile == "" && appConfig.Usage.ProfilesFile != "" {
		*usageFile = appConfig.Usage.ProfilesFile
	}
}

// applyPricingDefaults sets pricing-related defaults from config.
func applyPricingDefaults(cmd *cobra.Command, customPricing *string) {
	if appConfig == nil || appConfig.Pricing == nil {
		return
	}

	if *customPricing == "" && appConfig.Pricing.CustomPricingFile != "" {
		*customPricing = appConfig.Pricing.CustomPricingFile
	}
}

// applyThresholdDefaults sets threshold defaults from config when flags are not set.
func applyThresholdDefaults(cmd *cobra.Command, environment string, targetPath string, monthly *float64, percentage *float64, action *string, baseline *string) {
	if appConfig == nil {
		return
	}

	// Try environment-specific threshold first.
	if environment != "" && appConfig.Thresholds.Environments != nil {
		if envThreshold, ok := appConfig.Thresholds.Environments[environment]; ok {
			if *monthly == 0 && envThreshold.MonthlyIncrease > 0 {
				*monthly = envThreshold.MonthlyIncrease
			}
			if *percentage == 0 && envThreshold.PercentageIncrease > 0 {
				*percentage = envThreshold.PercentageIncrease
			}
			if *action == "" && envThreshold.Action != "" {
				*action = envThreshold.Action
			}
			if *baseline == "" && envThreshold.BaselineFile != "" {
				*baseline = envThreshold.BaselineFile
			}
			return
		}
	}

	// Try path-specific threshold.
	if targetPath != "" && appConfig.Thresholds.Paths != nil {
		if pathThreshold, ok := appConfig.Thresholds.Paths[targetPath]; ok {
			if *monthly == 0 && pathThreshold.MonthlyIncrease > 0 {
				*monthly = pathThreshold.MonthlyIncrease
			}
			if *percentage == 0 && pathThreshold.PercentageIncrease > 0 {
				*percentage = pathThreshold.PercentageIncrease
			}
			if *action == "" && pathThreshold.Action != "" {
				*action = pathThreshold.Action
			}
			if *baseline == "" && pathThreshold.BaselineFile != "" {
				*baseline = pathThreshold.BaselineFile
			}
			return
		}
	}

	// Fall back to default threshold.
	if appConfig.Thresholds.Default.MonthlyIncrease > 0 && *monthly == 0 {
		*monthly = appConfig.Thresholds.Default.MonthlyIncrease
	}
	if appConfig.Thresholds.Default.PercentageIncrease > 0 && *percentage == 0 {
		*percentage = appConfig.Thresholds.Default.PercentageIncrease
	}
	if appConfig.Thresholds.Default.Action != "" && *action == "" {
		*action = appConfig.Thresholds.Default.Action
	}
	if appConfig.Thresholds.Default.BaselineFile != "" && *baseline == "" {
		*baseline = appConfig.Thresholds.Default.BaselineFile
	}
}

// dbConfigFromAppConfig returns cache configuration derived from app config.
func dbConfigFromAppConfig() cache.Config {
	if appConfig != nil && appConfig.Pricing != nil && appConfig.Pricing.CachePath != "" {
		return cache.Config{DBPath: appConfig.Pricing.CachePath}
	}

	// Use default cache path.
	defaultPath, err := cache.GetDefaultCachePath()
	if err != nil {
		// Fallback to in-memory if we can't get default path.
		return cache.Config{DBPath: ":memory:"}
	}

	return cache.Config{DBPath: defaultPath}
}

// resolveProviders returns the providers value, using config defaults if flag is empty.
func resolveProviders(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}

	if appConfig != nil && appConfig.Pricing != nil && len(appConfig.Pricing.DefaultProviders) > 0 {
		return strings.Join(appConfig.Pricing.DefaultProviders, ",")
	}

	return "aws,azure,gcp"
}

// ensureAppConfig ensures configuration is loaded before executing a command.
func ensureAppConfig(cmd *cobra.Command, args []string) error {
	return loadAppConfig()
}

// effectiveCachePath resolves the cache path from config or defaults.
func effectiveCachePath() (string, error) {
	if appConfig != nil && appConfig.Pricing != nil && appConfig.Pricing.CachePath != "" {
		return appConfig.Pricing.CachePath, nil
	}

	return cache.GetDefaultCachePath()
}
