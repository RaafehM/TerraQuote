package offline

import (
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// FreshnessStatus represents the freshness status of pricing data.
type FreshnessStatus string

const (
	// FreshnessFresh indicates pricing data is within the tolerance threshold.
	FreshnessFresh FreshnessStatus = "fresh"

	// FreshnessStale indicates pricing data exceeds the tolerance threshold but is less than 2× threshold.
	FreshnessStale FreshnessStatus = "stale"

	// FreshnessVeryStale indicates pricing data exceeds 2× the tolerance threshold.
	FreshnessVeryStale FreshnessStatus = "very_stale"
)

// FreshnessInfo contains information about pricing data freshness.
type FreshnessInfo struct {
	// Provider is the cloud provider.
	Provider pricing.Provider

	// Age is the age of the pricing data in days.
	Age int

	// LastSyncTime is the timestamp of the last sync.
	LastSyncTime time.Time

	// Status is the freshness status.
	Status FreshnessStatus

	// ToleranceDays is the tolerance threshold in days.
	ToleranceDays int
}

// FreshnessCalculator calculates freshness information for pricing data.
type FreshnessCalculator struct {
	// db is the pricing cache database.
	db *cache.DB

	// defaultToleranceDays is the default tolerance threshold in days.
	defaultToleranceDays int
}

// NewFreshnessCalculator creates a new freshness calculator.
func NewFreshnessCalculator(db *cache.DB, defaultToleranceDays int) *FreshnessCalculator {
	if defaultToleranceDays <= 0 {
		defaultToleranceDays = 30 // Default to 30 days
	}

	return &FreshnessCalculator{
		db:                   db,
		defaultToleranceDays: defaultToleranceDays,
	}
}

// CalculateFreshness calculates freshness information for a provider.
func (c *FreshnessCalculator) CalculateFreshness(provider pricing.Provider, toleranceDays int) (*FreshnessInfo, error) {
	if toleranceDays <= 0 {
		toleranceDays = c.defaultToleranceDays
	}

	// Get latest version for the provider.
	version, err := c.db.GetLatestVersion(string(provider))
	if err != nil {
		return nil, err
	}

	if version == nil {
		// No version found - consider it very stale.
		return &FreshnessInfo{
			Provider:      provider,
			Age:           -1, // Unknown age
			Status:        FreshnessVeryStale,
			ToleranceDays: toleranceDays,
		}, nil
	}

	// Convert synced_at from milliseconds to time.Time.
	lastSyncTime := time.Unix(0, version.SyncedAt*int64(time.Millisecond))

	// Calculate age in days.
	age := int(time.Since(lastSyncTime).Hours() / 24)

	// Determine status.
	var status FreshnessStatus
	if age < toleranceDays {
		status = FreshnessFresh
	} else if age < toleranceDays*2 {
		status = FreshnessStale
	} else {
		status = FreshnessVeryStale
	}

	return &FreshnessInfo{
		Provider:      provider,
		Age:           age,
		LastSyncTime:  lastSyncTime,
		Status:        status,
		ToleranceDays: toleranceDays,
	}, nil
}

// CalculateFreshnessAll calculates freshness information for all providers.
func (c *FreshnessCalculator) CalculateFreshnessAll(toleranceDays int) (map[pricing.Provider]*FreshnessInfo, error) {
	providers := []pricing.Provider{
		pricing.ProviderAWS,
		pricing.ProviderAzure,
		pricing.ProviderGCP,
	}

	results := make(map[pricing.Provider]*FreshnessInfo)
	for _, provider := range providers {
		info, err := c.CalculateFreshness(provider, toleranceDays)
		if err != nil {
			// Log error but continue with other providers.
			continue
		}
		results[provider] = info
	}

	return results, nil
}
