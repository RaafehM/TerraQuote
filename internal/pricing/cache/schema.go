// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

// SchemaSQL contains the complete SQL schema for the pricing cache database.
// It defines three main tables:
//   - pricing_entries: Stores individual pricing entries
//   - pricing_versions: Tracks sync versions and metadata
//   - pricing_changes: Logs price changes over time
const SchemaSQL = `
-- pricing_entries table stores individual pricing entries for cloud resources
CREATE TABLE IF NOT EXISTS pricing_entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider TEXT NOT NULL,
    service TEXT NOT NULL,
    sku TEXT NOT NULL,
    region TEXT NOT NULL,
    price REAL NOT NULL,
    unit TEXT NOT NULL,
    updated_at INTEGER NOT NULL,
    UNIQUE(provider, service, sku, region)
);

-- pricing_versions table tracks sync versions and metadata per provider
CREATE TABLE IF NOT EXISTS pricing_versions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    version TEXT NOT NULL,
    provider TEXT NOT NULL,
    synced_at INTEGER NOT NULL,
    entry_count INTEGER NOT NULL DEFAULT 0,
    UNIQUE(provider, version)
);

-- pricing_changes table logs price changes for audit and analysis
CREATE TABLE IF NOT EXISTS pricing_changes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider TEXT NOT NULL,
    service TEXT NOT NULL,
    sku TEXT NOT NULL,
    region TEXT NOT NULL,
    old_price REAL,
    new_price REAL NOT NULL,
    change_percent REAL,
    changed_at INTEGER NOT NULL
);

-- Indexes for fast lookups
-- Composite index for the most common lookup pattern: provider + service + sku + region
CREATE INDEX IF NOT EXISTS idx_pricing_entries_lookup 
    ON pricing_entries(provider, service, sku, region);

-- Index for provider-only lookups
CREATE INDEX IF NOT EXISTS idx_pricing_entries_provider 
    ON pricing_entries(provider);

-- Index for service lookups within a provider
CREATE INDEX IF NOT EXISTS idx_pricing_entries_provider_service 
    ON pricing_entries(provider, service);

-- Index for pricing_versions lookups by provider
CREATE INDEX IF NOT EXISTS idx_pricing_versions_provider 
    ON pricing_versions(provider);

-- Index for pricing_changes lookups by provider and SKU
CREATE INDEX IF NOT EXISTS idx_pricing_changes_lookup 
    ON pricing_changes(provider, service, sku, region);

-- Index for pricing_changes time-based queries
CREATE INDEX IF NOT EXISTS idx_pricing_changes_time 
    ON pricing_changes(changed_at);
`

// GetSchema returns the SQL schema for the pricing cache database.
func GetSchema() string {
	return SchemaSQL
}
