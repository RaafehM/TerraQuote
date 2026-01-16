package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/raafeh/terraquote/internal/validation"
	"gopkg.in/yaml.v3"
)

// Config holds the terraquote configuration.
type Config struct {
	// Thresholds holds threshold configuration.
	Thresholds ThresholdConfig

	// Pricing holds pricing-related configuration such as cache paths and providers.
	Pricing *PricingConfig

	// Output holds default output configuration.
	Output *OutputConfig

	// CI holds tokens for supported CI providers.
	CI *CIConfig

	// Usage holds usage profile configuration.
	Usage *UsageConfig

	// hasThresholds tracks whether thresholds were explicitly provided in a config file.
	hasThresholds bool
}

// PricingConfig holds pricing-related configuration.
type PricingConfig struct {
	CachePath         string   `json:"cache_path" yaml:"cache_path"`
	DefaultProviders  []string `json:"default_providers" yaml:"default_providers"`
	AutoSync          bool     `json:"auto_sync" yaml:"auto_sync"`
	SyncInterval      string   `json:"sync_interval" yaml:"sync_interval"`
	CustomPricingFile string   `json:"custom_pricing_file" yaml:"custom_pricing_file"`
}

// OutputConfig holds output-related configuration.
type OutputConfig struct {
	DefaultFormat   string `json:"default_format" yaml:"default_format"`
	DefaultCurrency string `json:"default_currency" yaml:"default_currency"`
	ShowDetails     bool   `json:"show_details" yaml:"show_details"`
	OutputFile      string `json:"output_file" yaml:"output_file"`
}

// CIConfig holds CI provider tokens.
type CIConfig struct {
	GitHub      CIToken `json:"github" yaml:"github"`
	GitLab      CIToken `json:"gitlab" yaml:"gitlab"`
	AzureDevOps CIToken `json:"azure_devops" yaml:"azure_devops"`
	Bitbucket   CIToken `json:"bitbucket" yaml:"bitbucket"`
}

// CIToken represents a token for a CI provider.
type CIToken struct {
	Token string `json:"token" yaml:"token"`
}

// UsageConfig holds usage profile configuration.
type UsageConfig struct {
	DefaultProfile string `json:"default_profile" yaml:"default_profile"`
	ProfilesFile   string `json:"profiles_file" yaml:"profiles_file"`
}

var (
	allowedProviders = map[string]struct{}{
		"aws":   {},
		"azure": {},
		"gcp":   {},
	}

	allowedFormats = map[string]struct{}{
		"table":    {},
		"json":     {},
		"detailed": {},
		"github":   {},
	}
)

// ThresholdConfig holds threshold rules.
type ThresholdConfig struct {
	// Default holds the default threshold rule.
	Default ThresholdRule
	// Environments holds environment-specific threshold rules.
	Environments map[string]ThresholdRule
	// Paths holds path-specific threshold rules.
	Paths map[string]ThresholdRule
}

// ThresholdRule defines a threshold rule.
type ThresholdRule struct {
	// MonthlyIncrease is the absolute monthly cost increase threshold in dollars.
	MonthlyIncrease float64
	// PercentageIncrease is the percentage cost increase threshold (0-100).
	PercentageIncrease float64
	// Action is the action to take when threshold is exceeded: "fail" or "warn".
	Action string
	// BaselineFile is the path to the baseline cost file for percentage calculations.
	BaselineFile string
}

// Parser parses configuration files.
type Parser struct{}

// NewParser creates a new configuration parser.
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile parses a configuration file.
// The file format is automatically detected based on the file extension (.yaml/.yml for YAML, .json for JSON).
func (p *Parser) ParseFile(filePath string) (*Config, error) {
	// Validate and sanitize the file path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid config file path: %w", err)
	}

	// Validate file exists and is a regular file.
	if err := validation.ValidateFileExists(validatedPath); err != nil {
		return nil, fmt.Errorf("config file validation failed: %w", err)
	}

	// Validate file size before reading.
	if err := validation.ValidateFileSize(validatedPath, validation.DefaultMaxConfigFileSize); err != nil {
		return nil, fmt.Errorf("config file size validation failed: %w", err)
	}

	// Validate file extension.
	if err := validation.ValidateConfigFile(validatedPath); err != nil {
		return nil, fmt.Errorf("config file extension validation failed: %w", err)
	}

	data, err := os.ReadFile(validatedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Detect format based on file extension.
	if isYAMLFile(filePath) {
		return p.ParseYAML(data)
	}
	return p.ParseJSON(data)
}

// ParseYAML parses a configuration from YAML data.
func (p *Parser) ParseYAML(data []byte) (*Config, error) {
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return p.parseRaw(raw)
}

// ParseJSON parses a configuration from JSON data.
func (p *Parser) ParseJSON(data []byte) (*Config, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return p.parseRaw(raw)
}

// parseRaw parses the raw map structure into a Config.
func (p *Parser) parseRaw(raw map[string]interface{}) (*Config, error) {
	config := defaultConfig()

	// Parse thresholds if present.
	thresholdsRaw, ok := raw["thresholds"]
	if !ok {
		// No thresholds section is valid (empty config).
	} else {
		config.hasThresholds = true

		thresholdsMap, ok := thresholdsRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("'thresholds' must be a map")
		}

		// Parse default threshold.
		if defaultRaw, ok := thresholdsMap["default"]; ok {
			defaultMap, ok := defaultRaw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("'thresholds.default' must be a map")
			}

			rule, err := p.parseThresholdRule(defaultMap)
			if err != nil {
				return nil, fmt.Errorf("failed to parse default threshold: %w", err)
			}
			config.Thresholds.Default = rule
		}

		// Parse environment-specific thresholds.
		if envRaw, ok := thresholdsMap["environments"]; ok {
			envMap, ok := envRaw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("'thresholds.environments' must be a map")
			}

			for envName, envRaw := range envMap {
				envRuleMap, ok := envRaw.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("environment '%s' threshold must be a map", envName)
				}

				rule, err := p.parseThresholdRule(envRuleMap)
				if err != nil {
					return nil, fmt.Errorf("failed to parse environment '%s' threshold: %w", envName, err)
				}
				config.Thresholds.Environments[envName] = rule
			}
		}

		// Parse path-specific thresholds.
		if pathsRaw, ok := thresholdsMap["paths"]; ok {
			pathsMap, ok := pathsRaw.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("'thresholds.paths' must be a map")
			}

			for pathPattern, pathRaw := range pathsMap {
				pathRuleMap, ok := pathRaw.(map[string]interface{})
				if !ok {
					return nil, fmt.Errorf("path '%s' threshold must be a map", pathPattern)
				}

				rule, err := p.parseThresholdRule(pathRuleMap)
				if err != nil {
					return nil, fmt.Errorf("failed to parse path '%s' threshold: %w", pathPattern, err)
				}
				config.Thresholds.Paths[pathPattern] = rule
			}
		}
	}

	// Parse pricing section.
	if pricingRaw, ok := raw["pricing"]; ok {
		pricing := &PricingConfig{}
		if err := decodeSection(pricingRaw, pricing); err != nil {
			return nil, fmt.Errorf("failed to parse pricing: %w", err)
		}

		if err := validatePricingConfig(pricing); err != nil {
			return nil, fmt.Errorf("invalid pricing config: %w", err)
		}
		config.Pricing = pricing
	}

	// Parse output section.
	if outputRaw, ok := raw["output"]; ok {
		output := &OutputConfig{}
		if err := decodeSection(outputRaw, output); err != nil {
			return nil, fmt.Errorf("failed to parse output: %w", err)
		}

		if err := validateOutputConfig(output); err != nil {
			return nil, fmt.Errorf("invalid output config: %w", err)
		}
		config.Output = output
	}

	// Parse CI section.
	if ciRaw, ok := raw["ci"]; ok {
		ci := &CIConfig{}
		if err := decodeSection(ciRaw, ci); err != nil {
			return nil, fmt.Errorf("failed to parse ci: %w", err)
		}
		config.CI = ci
	}

	// Parse usage section.
	if usageRaw, ok := raw["usage"]; ok {
		usage := &UsageConfig{}
		if err := decodeSection(usageRaw, usage); err != nil {
			return nil, fmt.Errorf("failed to parse usage: %w", err)
		}
		config.Usage = usage
	}

	return config, nil
}

// parseThresholdRule parses a threshold rule from a map.
func (p *Parser) parseThresholdRule(ruleMap map[string]interface{}) (ThresholdRule, error) {
	rule := ThresholdRule{
		Action: "fail", // Default action is fail.
	}

	// Parse monthly_increase.
	if monthlyRaw, ok := ruleMap["monthly_increase"]; ok {
		monthly, err := p.parseFloat64(monthlyRaw)
		if err != nil {
			return rule, fmt.Errorf("invalid monthly_increase: %w", err)
		}
		if monthly < 0 {
			return rule, fmt.Errorf("monthly_increase must be non-negative, got %f", monthly)
		}
		rule.MonthlyIncrease = monthly
	}

	// Parse percentage_increase.
	if percentageRaw, ok := ruleMap["percentage_increase"]; ok {
		percentage, err := p.parseFloat64(percentageRaw)
		if err != nil {
			return rule, fmt.Errorf("invalid percentage_increase: %w", err)
		}
		if percentage < 0 || percentage > 100 {
			return rule, fmt.Errorf("percentage_increase must be between 0 and 100, got %f", percentage)
		}
		rule.PercentageIncrease = percentage
	}

	// Parse action.
	if actionRaw, ok := ruleMap["action"]; ok {
		action, ok := actionRaw.(string)
		if !ok {
			return rule, fmt.Errorf("action must be a string")
		}
		if action != "fail" && action != "warn" {
			return rule, fmt.Errorf("action must be 'fail' or 'warn', got '%s'", action)
		}
		rule.Action = action
	}

	// Parse baseline_file.
	if baselineRaw, ok := ruleMap["baseline_file"]; ok {
		baseline, ok := baselineRaw.(string)
		if !ok {
			return rule, fmt.Errorf("baseline_file must be a string")
		}
		rule.BaselineFile = baseline
	}

	return rule, nil
}

// parseFloat64 converts a value to float64.
func (p *Parser) parseFloat64(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case float32:
		return float64(v), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", value)
	}
}

// isYAMLFile returns true if the file path has a YAML extension.
func isYAMLFile(filePath string) bool {
	return hasExtension(filePath, ".yaml") || hasExtension(filePath, ".yml")
}

// hasExtension checks if a file path has the given extension.
func hasExtension(filePath, ext string) bool {
	if len(filePath) < len(ext) {
		return false
	}
	return filePath[len(filePath)-len(ext):] == ext
}

// FindConfigFile searches for a configuration file in common locations.
// Returns the path if found, or empty string if not found.
func FindConfigFile(startDir string) string {
	// Check for .terraquote.yml in the start directory and parent directories.
	dir := startDir
	for {
		configPath := filepath.Join(dir, ".terraquote.yml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}

		// Also check .terraquote.yaml.
		configPath = filepath.Join(dir, ".terraquote.yaml")
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}

		// Move to parent directory.
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root.
			break
		}
		dir = parent
	}

	return ""
}

// LoadConfig loads configuration from a file or environment variables.
// If configFile is empty, searches for .terraquote.yml in current directory and parents,
// then falls back to global config locations. Environment variables override file values.
func LoadConfig(configFile string) (*Config, error) {
	globalConfigPath := findGlobalConfigPath()
	projectConfigPath := configFile

	// If no config file specified, try to find one.
	if projectConfigPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get current directory: %w", err)
		}
		projectConfigPath = FindConfigFile(cwd)
	}

	config := defaultConfig()
	parser := NewParser()

	// Load global config first.
	if globalConfigPath != "" {
		globalConfig, err := parser.ParseFile(globalConfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to parse global config %s: %w", globalConfigPath, err)
		}
		config = mergeConfigs(config, globalConfig)
	}

	// Load project config on top.
	if projectConfigPath != "" {
		projectConfig, err := parser.ParseFile(projectConfigPath)
		if err != nil {
			return nil, fmt.Errorf("failed to parse project config %s: %w", projectConfigPath, err)
		}
		config = mergeConfigs(config, projectConfig)
	}

	// Apply environment variable overrides.
	applyEnvOverrides(config)

	return config, nil
}

// applyEnvOverrides applies environment variable overrides to the configuration.
func applyEnvOverrides(config *Config) {
	// Ensure nested config sections exist before overriding.
	if config.Pricing == nil {
		config.Pricing = &PricingConfig{}
	}
	if config.Output == nil {
		config.Output = &OutputConfig{}
	}
	if config.CI == nil {
		config.CI = &CIConfig{}
	}
	if config.Usage == nil {
		config.Usage = &UsageConfig{}
	}

	// Override default threshold if environment variables are set.
	if monthlyStr := os.Getenv("TERRAQUOTE_THRESHOLD_MONTHLY"); monthlyStr != "" {
		if monthly, err := parseFloat64FromString(monthlyStr); err == nil {
			config.Thresholds.Default.MonthlyIncrease = monthly
		}
	}

	if percentageStr := os.Getenv("TERRAQUOTE_THRESHOLD_PERCENTAGE"); percentageStr != "" {
		if percentage, err := parseFloat64FromString(percentageStr); err == nil {
			config.Thresholds.Default.PercentageIncrease = percentage
		}
	}

	if action := os.Getenv("TERRAQUOTE_THRESHOLD_ACTION"); action != "" {
		if action == "fail" || action == "warn" {
			config.Thresholds.Default.Action = action
		}
	}

	if baselineFile := os.Getenv("TERRAQUOTE_BASELINE_FILE"); baselineFile != "" {
		config.Thresholds.Default.BaselineFile = baselineFile
	}

	// Pricing overrides.
	if cachePath := os.Getenv("TERRAQUOTE_PRICING_CACHE_PATH"); cachePath != "" {
		config.Pricing.CachePath = cachePath
	}

	if providers := os.Getenv("TERRAQUOTE_DEFAULT_PROVIDERS"); providers != "" {
		config.Pricing.DefaultProviders = parseCommaSeparated(providers)
	}

	if customPricingFile := os.Getenv("TERRAQUOTE_CUSTOM_PRICING_FILE"); customPricingFile != "" {
		config.Pricing.CustomPricingFile = customPricingFile
	}

	if autoSync := os.Getenv("TERRAQUOTE_PRICING_AUTO_SYNC"); autoSync != "" {
		config.Pricing.AutoSync = strings.EqualFold(autoSync, "true")
	}

	if syncInterval := os.Getenv("TERRAQUOTE_PRICING_SYNC_INTERVAL"); syncInterval != "" {
		config.Pricing.SyncInterval = syncInterval
	}

	// Output overrides.
	if format := os.Getenv("TERRAQUOTE_OUTPUT_FORMAT"); format != "" {
		config.Output.DefaultFormat = format
	}

	if currency := os.Getenv("TERRAQUOTE_DEFAULT_CURRENCY"); currency != "" {
		config.Output.DefaultCurrency = currency
	}

	if outputFile := os.Getenv("TERRAQUOTE_OUTPUT_FILE"); outputFile != "" {
		config.Output.OutputFile = outputFile
	}

	if showDetails := os.Getenv("TERRAQUOTE_SHOW_DETAILS"); showDetails != "" {
		config.Output.ShowDetails = strings.EqualFold(showDetails, "true")
	}

	// CI overrides.
	if ghToken := os.Getenv("TERRAQUOTE_GITHUB_TOKEN"); ghToken != "" {
		config.CI.GitHub.Token = ghToken
	}

	if glToken := os.Getenv("TERRAQUOTE_GITLAB_TOKEN"); glToken != "" {
		config.CI.GitLab.Token = glToken
	}

	if azToken := os.Getenv("TERRAQUOTE_AZURE_DEVOPS_TOKEN"); azToken != "" {
		config.CI.AzureDevOps.Token = azToken
	}

	if bbToken := os.Getenv("TERRAQUOTE_BITBUCKET_TOKEN"); bbToken != "" {
		config.CI.Bitbucket.Token = bbToken
	}

	// Usage overrides.
	if defaultProfile := os.Getenv("TERRAQUOTE_USAGE_PROFILE"); defaultProfile != "" {
		config.Usage.DefaultProfile = defaultProfile
	}

	if profilesFile := os.Getenv("TERRAQUOTE_USAGE_PROFILES_FILE"); profilesFile != "" {
		config.Usage.ProfilesFile = profilesFile
	}
}

// parseFloat64FromString parses a float64 from a string.
func parseFloat64FromString(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

// defaultConfig returns a Config with initialized maps.
func defaultConfig() *Config {
	return &Config{
		Thresholds: ThresholdConfig{
			Environments: make(map[string]ThresholdRule),
			Paths:        make(map[string]ThresholdRule),
		},
	}
}

// mergeConfigs merges override into base, giving precedence to override.
func mergeConfigs(base, override *Config) *Config {
	if base == nil {
		return override
	}

	result := *base

	if override == nil {
		return &result
	}

	if override.hasThresholds {
		result.Thresholds = override.Thresholds
		result.hasThresholds = true
	}

	if override.Pricing != nil {
		result.Pricing = override.Pricing
	}

	if override.Output != nil {
		result.Output = override.Output
	}

	if override.CI != nil {
		result.CI = override.CI
	}

	if override.Usage != nil {
		result.Usage = override.Usage
	}

	return &result
}

// decodeSection unmarshals an interface{} into the provided target struct.
func decodeSection(raw interface{}, target interface{}) error {
	data, err := yaml.Marshal(raw)
	if err != nil {
		return fmt.Errorf("failed to marshal config section: %w", err)
	}

	if err := yaml.Unmarshal(data, target); err != nil {
		return fmt.Errorf("failed to unmarshal config section: %w", err)
	}

	return nil
}

func validatePricingConfig(cfg *PricingConfig) error {
	if cfg == nil {
		return nil
	}

	for _, provider := range cfg.DefaultProviders {
		if _, ok := allowedProviders[strings.ToLower(provider)]; !ok {
			return fmt.Errorf("unsupported provider '%s'", provider)
		}
	}

	if cfg.SyncInterval != "" {
		if _, err := time.ParseDuration(cfg.SyncInterval); err != nil {
			return fmt.Errorf("invalid sync_interval: %w", err)
		}
	}

	if cfg.CustomPricingFile != "" {
		if _, err := os.Stat(cfg.CustomPricingFile); err != nil {
			return fmt.Errorf("custom_pricing_file not found: %w", err)
		}
	}

	return nil
}

func validateOutputConfig(cfg *OutputConfig) error {
	if cfg == nil {
		return nil
	}

	if cfg.DefaultFormat != "" {
		if _, ok := allowedFormats[strings.ToLower(cfg.DefaultFormat)]; !ok {
			return fmt.Errorf("unsupported output format '%s'", cfg.DefaultFormat)
		}
	}

	if cfg.DefaultCurrency != "" && len(cfg.DefaultCurrency) != 3 {
		return fmt.Errorf("default_currency must be a 3-letter code")
	}

	if cfg.OutputFile != "" {
		if _, err := os.Stat(cfg.OutputFile); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to access output_file: %w", err)
		}
	}

	return nil
}

func parseCommaSeparated(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// findGlobalConfigPath searches for a global configuration file in XDG and legacy locations.
func findGlobalConfigPath() string {
	// XDG config home.
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		xdgPath := filepath.Join(xdgConfig, "terraquote", "config.yml")
		if _, err := os.Stat(xdgPath); err == nil {
			return xdgPath
		}
	}

	// Standard Unix/macOS path.
	if home, err := os.UserHomeDir(); err == nil {
		xdgPath := filepath.Join(home, ".config", "terraquote", "config.yml")
		if _, err := os.Stat(xdgPath); err == nil {
			return xdgPath
		}

		legacyPath := filepath.Join(home, ".terraquote", "config.yml")
		if _, err := os.Stat(legacyPath); err == nil {
			return legacyPath
		}
	}

	// Windows APPDATA path.
	if appData := os.Getenv("APPDATA"); appData != "" {
		appDataPath := filepath.Join(appData, "terraquote", "config.yml")
		if _, err := os.Stat(appDataPath); err == nil {
			return appDataPath
		}
	}

	return ""
}
