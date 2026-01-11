package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds the terraquote configuration.
type Config struct {
	// Thresholds holds threshold configuration.
	Thresholds ThresholdConfig
}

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
	data, err := os.ReadFile(filePath)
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
	config := &Config{
		Thresholds: ThresholdConfig{
			Environments: make(map[string]ThresholdRule),
			Paths:        make(map[string]ThresholdRule),
		},
	}

	// Parse thresholds if present.
	thresholdsRaw, ok := raw["thresholds"]
	if !ok {
		// No thresholds section is valid (empty config).
		return config, nil
	}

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
// If configFile is empty, searches for .terraquote.yml in current directory and parents.
// Environment variables override file values.
func LoadConfig(configFile string) (*Config, error) {
	// If no config file specified, try to find one.
	if configFile == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get current directory: %w", err)
		}
		configFile = FindConfigFile(cwd)
	}

	config := &Config{
		Thresholds: ThresholdConfig{
			Environments: make(map[string]ThresholdRule),
			Paths:        make(map[string]ThresholdRule),
		},
	}

	// Load from file if it exists.
	if configFile != "" {
		parser := NewParser()
		fileConfig, err := parser.ParseFile(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
		config = fileConfig
	}

	// Apply environment variable overrides.
	applyEnvOverrides(config)

	return config, nil
}

// applyEnvOverrides applies environment variable overrides to the configuration.
func applyEnvOverrides(config *Config) {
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
}

// parseFloat64FromString parses a float64 from a string.
func parseFloat64FromString(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}
