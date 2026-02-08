package custom

import (
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// Matcher provides functionality to match pricing requests against custom pricing overrides.
type Matcher struct {
	file     *PricingFile
	schedule *ScheduleEvaluator
}

// NewMatcher creates a new pricing matcher with the given pricing file.
func NewMatcher(file *PricingFile) *Matcher {
	return &Matcher{
		file:     file,
		schedule: NewScheduleEvaluator(),
	}
}

// MatchRequest represents a request to match against custom pricing.
type MatchRequest struct {
	// Provider is the cloud provider (aws, azure, gcp).
	Provider pricing.Provider

	// Service is the service name (e.g., "ec2", "Virtual Machines").
	Service string

	// SKU is the SKU identifier.
	SKU string

	// Region is the region identifier.
	Region string

	// Date is the date to evaluate time-based pricing (optional, defaults to now).
	Date *time.Time
}

// MatchResult represents the result of a pricing match.
type MatchResult struct {
	// Price is the matched price (if found).
	Price float64

	// Unit is the billing unit.
	Unit string

	// Source indicates the source of the pricing.
	Source Source

	// Found indicates whether a match was found.
	Found bool
}

// Source indicates where custom pricing was retrieved from.
type Source string

const (
	// SourceCustomOverride indicates a custom SKU override was matched.
	SourceCustomOverride Source = "custom"

	// SourcePartnerOverride indicates a partner-specific override was matched.
	SourcePartnerOverride Source = "partner"

	// SourceEnterpriseDiscount indicates an enterprise discount was applied.
	SourceEnterpriseDiscount Source = "discount"

	// SourcePartnerDiscount indicates a partner discount was applied.
	SourcePartnerDiscount Source = "partner_discount"

	// SourceList indicates no custom pricing was found (use list price).
	SourceList Source = "list"
)

// Match attempts to match a pricing request against custom pricing rules.
// Returns a MatchResult with the matched price and source.
//
// Matching precedence (highest to lowest):
// 1. Custom SKU Override (exact match: provider + service + SKU + region)
// 2. Custom SKU Override (wildcard region: provider + service + SKU + "*")
// 3. Partner Pricing Override (if partner pricing is configured)
// 4. Enterprise Discount (percentage discount on list price)
// 5. Partner Discount (percentage discount through partner)
// 6. List Price (no match found)
func (m *Matcher) Match(req MatchRequest, listPrice float64) *MatchResult {
	if m.file == nil {
		return &MatchResult{
			Found:  false,
			Source: SourceList,
		}
	}

	evalDate := time.Now()
	if req.Date != nil {
		evalDate = *req.Date
	}

	// 1. Try custom SKU override (exact region match).
	if result := m.matchOverride(req, evalDate, false); result != nil {
		return result
	}

	// 2. Try custom SKU override (wildcard region).
	if result := m.matchOverride(req, evalDate, true); result != nil {
		return result
	}

	// 3. Try partner pricing override.
	if m.file.PartnerPricing != nil && string(req.Provider) == m.file.PartnerPricing.Provider {
		if result := m.matchPartnerOverride(req, evalDate); result != nil {
			return result
		}
	}

	// 4. Try enterprise discount.
	if discount := m.getEnterpriseDiscount(string(req.Provider), req.Service); discount > 0 {
		discountedPrice := listPrice * (1 - discount/100)
		return &MatchResult{
			Price:  discountedPrice,
			Unit:   "", // Unit comes from list price.
			Source: SourceEnterpriseDiscount,
			Found:  true,
		}
	}

	// 5. Try partner discount.
	if m.file.PartnerPricing != nil && string(req.Provider) == m.file.PartnerPricing.Provider {
		if discount := m.file.PartnerPricing.Discounts[req.Service]; discount > 0 {
			discountedPrice := listPrice * (1 - discount/100)
			return &MatchResult{
				Price:  discountedPrice,
				Unit:   "", // Unit comes from list price.
				Source: SourcePartnerDiscount,
				Found:  true,
			}
		}
	}

	// 6. No match - use list price
	return &MatchResult{
		Found:  false,
		Source: SourceList,
	}
}

// matchOverride attempts to match against custom overrides.
func (m *Matcher) matchOverride(req MatchRequest, evalDate time.Time, wildcardRegion bool) *MatchResult {
	if m.file.Overrides == nil {
		return nil
	}

	provider := string(req.Provider)
	services, ok := m.file.Overrides[provider]
	if !ok {
		return nil
	}

	overrides, ok := services[req.Service]
	if !ok {
		return nil
	}

	for _, override := range overrides {
		// Check SKU match
		if override.SKU != req.SKU {
			continue
		}

		// Check region match
		regionMatch := false
		if wildcardRegion {
			regionMatch = override.Region == "*"
		} else {
			regionMatch = override.Region == req.Region || override.Region == "*"
		}

		if !regionMatch {
			continue
		}

		// Check date validity (effective/expiry dates)
		if override.EffectiveDate != nil && evalDate.Before(*override.EffectiveDate) {
			continue
		}
		if override.ExpiryDate != nil && evalDate.After(*override.ExpiryDate) {
			continue
		}

		// Check time-based pricing schedule
		if len(override.PricingSchedule) > 0 {
			if price, ok := m.schedule.EvaluateSchedule(override.PricingSchedule, evalDate); ok {
				return &MatchResult{
					Price:  price,
					Unit:   override.Unit,
					Source: SourceCustomOverride,
					Found:  true,
				}
			}
			// Schedule didn't match, continue to next override
			continue
		}

		// Use fixed price
		return &MatchResult{
			Price:  override.Price,
			Unit:   override.Unit,
			Source: SourceCustomOverride,
			Found:  true,
		}
	}

	return nil
}

// matchPartnerOverride attempts to match against partner pricing overrides.
func (m *Matcher) matchPartnerOverride(req MatchRequest, evalDate time.Time) *MatchResult {
	if m.file.PartnerPricing == nil {
		return nil
	}

	for _, override := range m.file.PartnerPricing.Overrides {
		// Check SKU match
		if override.SKU != req.SKU {
			continue
		}

		// Check region match
		if override.Region != req.Region && override.Region != "*" {
			continue
		}

		// Check date validity
		if override.EffectiveDate != nil && evalDate.Before(*override.EffectiveDate) {
			continue
		}
		if override.ExpiryDate != nil && evalDate.After(*override.ExpiryDate) {
			continue
		}

		// Check time-based pricing schedule
		if len(override.PricingSchedule) > 0 {
			if price, ok := m.schedule.EvaluateSchedule(override.PricingSchedule, evalDate); ok {
				return &MatchResult{
					Price:  price,
					Unit:   override.Unit,
					Source: SourcePartnerOverride,
					Found:  true,
				}
			}
			continue
		}

		// Use fixed price
		return &MatchResult{
			Price:  override.Price,
			Unit:   override.Unit,
			Source: SourcePartnerOverride,
			Found:  true,
		}
	}

	return nil
}

// getEnterpriseDiscount retrieves the enterprise discount for a provider/service combination.
func (m *Matcher) getEnterpriseDiscount(provider, service string) float64 {
	if m.file.EnterpriseDiscounts == nil {
		return 0
	}

	services, ok := m.file.EnterpriseDiscounts[provider]
	if !ok {
		return 0
	}

	discount, ok := services[service]
	if !ok {
		return 0
	}

	return discount
}

// ApplyDiscount applies a percentage discount to a list price.
func ApplyDiscount(listPrice float64, discountPercent float64) (float64, error) {
	if discountPercent < 0 || discountPercent > 100 {
		return 0, fmt.Errorf("discount percentage must be between 0 and 100, got %f", discountPercent)
	}

	return listPrice * (1 - discountPercent/100), nil
}
