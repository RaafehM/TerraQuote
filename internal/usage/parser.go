package usage

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/raafeh/terraquote/internal/validation"
	"gopkg.in/yaml.v3"
)

// Parser parses usage profiles from YAML or JSON files.
type Parser struct{}

// NewParser creates a new usage profile parser.
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile parses a usage profile from a file.
// The file format is automatically detected based on the file extension (.yaml/.yml for YAML, .json for JSON).
func (p *Parser) ParseFile(filePath string) (*UsageProfile, error) {
	// Validate and sanitize the file path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid usage profile file path: %w", err)
	}

	// Validate file exists and is a regular file.
	if err := validation.ValidateFileExists(validatedPath); err != nil {
		return nil, fmt.Errorf("usage profile file validation failed: %w", err)
	}

	// Validate file size before reading.
	if err := validation.ValidateFileSize(validatedPath, validation.DefaultMaxUsageFileSize); err != nil {
		return nil, fmt.Errorf("usage profile file size validation failed: %w", err)
	}

	// Validate file extension.
	if err := validation.ValidateConfigFile(validatedPath); err != nil {
		return nil, fmt.Errorf("usage profile file extension validation failed: %w", err)
	}

	data, err := os.ReadFile(validatedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read usage profile file: %w", err)
	}

	// Detect format based on file extension.
	if isYAMLFile(filePath) {
		return p.ParseYAML(data)
	}
	return p.ParseJSON(data)
}

// ParseYAML parses a usage profile from YAML data.
func (p *Parser) ParseYAML(data []byte) (*UsageProfile, error) {
	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return p.parseRaw(raw)
}

// ParseJSON parses a usage profile from JSON data.
func (p *Parser) ParseJSON(data []byte) (*UsageProfile, error) {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return p.parseRaw(raw)
}

// parseRaw parses the raw map structure into a UsageProfile.
func (p *Parser) parseRaw(raw map[string]interface{}) (*UsageProfile, error) {
	profiles := make(map[string]*Profile)

	profilesRaw, ok := raw["profiles"]
	if !ok {
		return nil, fmt.Errorf("missing 'profiles' key in usage profile")
	}

	profilesMap, ok := profilesRaw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("'profiles' must be a map")
	}

	for profileName, profileRaw := range profilesMap {
		profileMap, ok := profileRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("profile '%s' must be a map", profileName)
		}

		profile, err := p.parseProfile(profileMap)
		if err != nil {
			return nil, fmt.Errorf("failed to parse profile '%s': %w", profileName, err)
		}

		profiles[profileName] = profile
	}

	return &UsageProfile{Profiles: profiles}, nil
}

// parseProfile parses a single profile from a map.
func (p *Parser) parseProfile(profileMap map[string]interface{}) (*Profile, error) {
	resourceTypes := make(map[string]map[string]float64)

	for resourceType, resourceRaw := range profileMap {
		resourceMap, ok := resourceRaw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("resource type '%s' must be a map", resourceType)
		}

		usageValues := make(map[string]float64)
		for usageKey, valueRaw := range resourceMap {
			value, err := p.parseFloat64(valueRaw)
			if err != nil {
				return nil, fmt.Errorf("invalid usage value for '%s.%s': %w", resourceType, usageKey, err)
			}

			if value < 0 {
				return nil, fmt.Errorf("usage value for '%s.%s' must be non-negative, got %f", resourceType, usageKey, value)
			}

			usageValues[usageKey] = value
		}

		resourceTypes[resourceType] = usageValues
	}

	return &Profile{ResourceTypes: resourceTypes}, nil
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
