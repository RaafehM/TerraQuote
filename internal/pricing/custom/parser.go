package custom

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/raafeh/terraquote/internal/validation"
	"gopkg.in/yaml.v3"
)

// Parser provides functionality to parse custom pricing files.
type Parser struct{}

// NewParser creates a new custom pricing parser.
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile parses a custom pricing file (YAML or JSON) from the given path.
// The file format is automatically detected based on the file extension.
//
// Returns the parsed PricingFile and any error encountered.
func (p *Parser) ParseFile(filePath string) (*PricingFile, error) {
	// Validate and sanitize the file path.
	validatedPath, err := validation.ValidateFilePathAllowAbsolute(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid pricing file path: %w", err)
	}

	// Validate file exists and is a regular file.
	if err := validation.ValidateFileExists(validatedPath); err != nil {
		return nil, fmt.Errorf("pricing file validation failed: %w", err)
	}

	// Validate file size before reading (use config file size limit).
	if err := validation.ValidateFileSize(validatedPath, validation.DefaultMaxConfigFileSize); err != nil {
		return nil, fmt.Errorf("pricing file size validation failed: %w", err)
	}

	// Validate file extension.
	if err := validation.ValidateConfigFile(validatedPath); err != nil {
		return nil, fmt.Errorf("pricing file extension validation failed: %w", err)
	}

	data, err := os.ReadFile(validatedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read pricing file: %w", err)
	}

	ext := filepath.Ext(filePath)
	switch ext {
	case ".yaml", ".yml":
		return p.ParseYAML(data)
	case ".json":
		return p.ParseJSON(data)
	default:
		// Try YAML first, then JSON
		if file, err := p.ParseYAML(data); err == nil {
			return file, nil
		}
		return p.ParseJSON(data)
	}
}

// ParseYAML parses YAML data into a PricingFile.
func (p *Parser) ParseYAML(data []byte) (*PricingFile, error) {
	var file PricingFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := p.validate(&file); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &file, nil
}

// ParseJSON parses JSON data into a PricingFile.
func (p *Parser) ParseJSON(data []byte) (*PricingFile, error) {
	var file PricingFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if err := p.validate(&file); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &file, nil
}

// validate performs basic validation on the parsed pricing file.
func (p *Parser) validate(file *PricingFile) error {
	// Validate overrides
	for provider, services := range file.Overrides {
		if provider == "" {
			return fmt.Errorf("provider name cannot be empty in overrides")
		}

		for service, overrides := range services {
			if service == "" {
				return fmt.Errorf("service name cannot be empty in overrides for provider %s", provider)
			}

			for i, override := range overrides {
				if err := p.validateOverride(&override); err != nil {
					return fmt.Errorf("invalid override at index %d for %s/%s: %w", i, provider, service, err)
				}
			}
		}
	}

	// Validate enterprise discounts
	for provider, services := range file.EnterpriseDiscounts {
		if provider == "" {
			return fmt.Errorf("provider name cannot be empty in enterprise_discounts")
		}

		for service, discount := range services {
			if service == "" {
				return fmt.Errorf("service name cannot be empty in enterprise_discounts for provider %s", provider)
			}

			if discount < 0 || discount > 100 {
				return fmt.Errorf("invalid discount percentage for %s/%s: %f (must be 0-100)", provider, service, discount)
			}
		}
	}

	// Validate partner pricing
	if file.PartnerPricing != nil {
		if file.PartnerPricing.Provider == "" {
			return fmt.Errorf("partner_pricing.provider cannot be empty")
		}

		if file.PartnerPricing.Partner == "" {
			return fmt.Errorf("partner_pricing.partner cannot be empty")
		}

		for service, discount := range file.PartnerPricing.Discounts {
			if service == "" {
				return fmt.Errorf("service name cannot be empty in partner_pricing.discounts")
			}

			if discount < 0 || discount > 100 {
				return fmt.Errorf("invalid discount percentage for partner %s/%s: %f (must be 0-100)", file.PartnerPricing.Partner, service, discount)
			}
		}

		for i, override := range file.PartnerPricing.Overrides {
			if err := p.validateOverride(&override); err != nil {
				return fmt.Errorf("invalid partner override at index %d: %w", i, err)
			}
		}
	}

	return nil
}

// validateOverride validates a single override entry.
func (p *Parser) validateOverride(override *Override) error {
	if override.SKU == "" {
		return fmt.Errorf("sku cannot be empty")
	}

	if override.Region == "" {
		return fmt.Errorf("region cannot be empty (use '*' for all regions)")
	}

	if override.Price < 0 {
		return fmt.Errorf("price must be non-negative, got %f", override.Price)
	}

	if override.Unit == "" {
		return fmt.Errorf("unit cannot be empty")
	}

	// Validate date ranges
	if override.EffectiveDate != nil && override.ExpiryDate != nil {
		if override.EffectiveDate.After(*override.ExpiryDate) {
			return fmt.Errorf("effective_date must be before expiry_date")
		}
	}

	// Validate pricing schedule
	for i, entry := range override.PricingSchedule {
		if entry.End != nil && entry.Start.After(*entry.End) {
			return fmt.Errorf("pricing_schedule[%d]: start date must be before end date", i)
		}

		if entry.Price < 0 {
			return fmt.Errorf("pricing_schedule[%d]: price must be non-negative, got %f", i, entry.Price)
		}
	}

	return nil
}
