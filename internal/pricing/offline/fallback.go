package offline

import (
	"fmt"
	"os"
	"strings"

	"github.com/raafeh/terraquote/internal/pricing/bundled"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// FallbackHandler handles graceful degradation when pricing data is missing.
type FallbackHandler struct {
	// db is the pricing cache database.
	db *cache.DB

	// cachePath is the path to the cache database.
	cachePath string
}

// NewFallbackHandler creates a new fallback handler.
func NewFallbackHandler(db *cache.DB, cachePath string) *FallbackHandler {
	return &FallbackHandler{
		db:        db,
		cachePath: cachePath,
	}
}

// EnsurePricingData ensures pricing data is available, using fallback strategies if needed.
// It checks for local cache first, then falls back to bundled data if available.
//
// Returns an error with actionable instructions if no pricing data is available.
func (f *FallbackHandler) EnsurePricingData() error {
	// Check if cache exists and has data.
	if f.hasCacheData() {
		return nil // Cache exists and has data
	}

	// Try to extract bundled data if available.
	if bundled.HasEmbeddedData() {
		databaseData, metadataData := bundled.GetEmbeddedData()
		if err := bundled.ExtractEmbedded(databaseData, metadataData, f.cachePath); err != nil {
			return fmt.Errorf("failed to extract bundled pricing data: %w", err)
		}
		return nil // Successfully extracted bundled data
	}

	// No pricing data available - return error with instructions.
	return f.generateNoDataError()
}

// hasCacheData checks if the cache exists and contains pricing data.
func (f *FallbackHandler) hasCacheData() bool {
	// Check if cache file exists.
	if _, err := os.Stat(f.cachePath); err != nil {
		return false
	}

	// Try to query the database to see if it has data.
	// We'll do a simple count query.
	count, err := f.db.CountPricingEntries("", "", "", "")
	if err != nil {
		return false
	}

	return count > 0
}

// generateNoDataError generates an error message with actionable instructions.
func (f *FallbackHandler) generateNoDataError() error {
	instructions := []string{
		"No pricing data available. To get started:",
		"",
		"1. Sync pricing data from cloud provider APIs:",
		"   terraquote pricing sync --providers aws,azure,gcp",
		"",
		"2. Or import pricing data from a file:",
		"   terraquote pricing import --file <pricing-data.db>",
		"",
		"3. For air-gapped environments, transfer a pricing data file",
		"   from an internet-connected machine and import it.",
		"",
		"Cache location: " + f.cachePath,
	}

	return fmt.Errorf("%s", fmt.Sprint(strings.Join(instructions, "\n")))
}
