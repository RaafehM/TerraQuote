package usage

import (
	"context"
	"fmt"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/lookup"
)

// Calculator calculates usage-based costs for resources.
type Calculator struct {
	// lookupEngine is used to look up unit prices for usage components.
	lookupEngine *lookup.Engine
}

// NewCalculator creates a new usage cost calculator.
func NewCalculator(lookupEngine *lookup.Engine) *Calculator {
	return &Calculator{
		lookupEngine: lookupEngine,
	}
}

// UsageCost represents the calculated cost for a usage component.
//
//nolint:revive // Stutter is acceptable for clarity in package name
type UsageCost struct {
	// Component is the usage component name (e.g., "storage_gb", "put_requests").
	Component string

	// Usage is the usage amount (e.g., 100 GB, 10000 requests).
	Usage float64

	// UnitPrice is the price per unit (e.g., $0.023 per GB, $0.005 per 1K requests).
	UnitPrice float64

	// Cost is the total cost for this usage component (Usage × UnitPrice).
	Cost float64

	// Found indicates whether the unit price was found in pricing data.
	Found bool
}

// ResourceUsageCost represents the total usage cost for a resource.
type ResourceUsageCost struct {
	// ResourceType is the resource type (e.g., "aws_s3_bucket").
	ResourceType string

	// ComponentCosts contains costs for each usage component.
	ComponentCosts []UsageCost

	// TotalCost is the sum of all component costs.
	TotalCost float64
}

// CalculateUsageCost calculates the usage cost for a resource based on usage values and pricing data.
// It looks up unit prices for each usage key and calculates costs.
func (c *Calculator) CalculateUsageCost(
	ctx context.Context,
	provider pricing.Provider,
	service string,
	region string,
	resourceType string,
	usageKeys []string,
	usageValues map[string]float64,
) (*ResourceUsageCost, error) {
	if c.lookupEngine == nil {
		return nil, fmt.Errorf("lookup engine is required")
	}

	componentCosts := make([]UsageCost, 0, len(usageKeys))
	totalCost := 0.0

	for _, usageKey := range usageKeys {
		usageValue, ok := usageValues[usageKey]
		if !ok || usageValue <= 0 {
			// Skip if usage value is not provided or is zero.
			continue
		}

		// Look up unit price for this usage component.
		// The SKU is the usage key (e.g., "storage_gb", "put_requests").
		req := lookup.Request{
			Provider: provider,
			Service:  service,
			SKU:      usageKey,
			Region:   region,
		}

		result, err := c.lookupEngine.Lookup(ctx, req)
		if err != nil {
			// If lookup fails, continue with other components.
			componentCosts = append(componentCosts, UsageCost{
				Component: usageKey,
				Usage:     usageValue,
				UnitPrice: 0,
				Cost:      0,
				Found:     false,
			})
			continue
		}

		if !result.Found {
			// Unit price not found - skip this component.
			componentCosts = append(componentCosts, UsageCost{
				Component: usageKey,
				Usage:     usageValue,
				UnitPrice: 0,
				Cost:      0,
				Found:     false,
			})
			continue
		}

		// Calculate cost: usage × unit price.
		// Note: Unit prices may need normalization based on the unit (e.g., per GB, per 1K requests).
		unitPrice := result.Price.Amount
		cost := usageValue * unitPrice

		componentCosts = append(componentCosts, UsageCost{
			Component: usageKey,
			Usage:     usageValue,
			UnitPrice: unitPrice,
			Cost:      cost,
			Found:     true,
		})

		totalCost += cost
	}

	return &ResourceUsageCost{
		ResourceType:   resourceType,
		ComponentCosts: componentCosts,
		TotalCost:      totalCost,
	}, nil
}

// CalculateUsageCostFromProfile calculates usage costs for a resource using a usage profile.
func (c *Calculator) CalculateUsageCostFromProfile(
	ctx context.Context,
	provider pricing.Provider,
	service string,
	region string,
	resourceType string,
	usageKeys []string,
	profile *Profile,
) (*ResourceUsageCost, error) {
	if profile == nil {
		return &ResourceUsageCost{
			ResourceType:   resourceType,
			ComponentCosts: []UsageCost{},
			TotalCost:      0,
		}, nil
	}

	// Get usage values from profile.
	usageValues := make(map[string]float64)
	for _, usageKey := range usageKeys {
		value := profile.GetUsageValue(resourceType, usageKey)
		if value > 0 {
			usageValues[usageKey] = value
		}
	}

	return c.CalculateUsageCost(ctx, provider, service, region, resourceType, usageKeys, usageValues)
}
