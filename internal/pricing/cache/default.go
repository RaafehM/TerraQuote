package cache

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/raafeh/terraquote/internal/pricing/bundled"
)

// GetDefaultCachePath returns the default path for the pricing cache database.
// This uses the user's cache directory (e.g., ~/.cache/terraquote on Linux,
// ~/Library/Caches/terraquote on macOS, %LocalAppData%\terraquote on Windows).
func GetDefaultCachePath() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user cache directory: %w", err)
	}

	terraquoteDir := filepath.Join(cacheDir, "terraquote")
	if err := os.MkdirAll(terraquoteDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", err)
	}

	return filepath.Join(terraquoteDir, "pricing.db"), nil
}

// NewDBWithBundledFallback creates a new database connection with automatic bundled data extraction.
// If the database file doesn't exist and bundled data is available, it extracts the bundled
// pricing database to the cache location before opening it.
//
// This enables offline operation by ensuring pricing data is available even on first run
// without requiring an initial sync operation.
func NewDBWithBundledFallback(config Config) (*DB, error) {
	// Determine database path.
	dbPath := config.DBPath
	if dbPath == "" {
		var err error
		dbPath, err = GetDefaultCachePath()
		if err != nil {
			return nil, fmt.Errorf("failed to get default cache path: %w", err)
		}
	}

	// Check if database file exists.
	_, err := os.Stat(dbPath)
	dbExists := err == nil

	// If database doesn't exist and we have embedded bundled data, extract it.
	if !dbExists && bundled.HasEmbeddedData() {
		databaseData, metadataData := bundled.GetEmbeddedData()

		// Extract embedded data directly.
		if err := bundled.ExtractEmbedded(databaseData, metadataData, dbPath); err != nil {
			return nil, fmt.Errorf("failed to extract bundled pricing data: %w", err)
		}
	}

	// Create database connection (will use extracted data if it was just extracted).
	return NewDB(Config{DBPath: dbPath})
}
