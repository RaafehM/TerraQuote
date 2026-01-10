// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"
)

// Version represents a pricing data sync version.
type Version struct {
	ID         int64
	Version    string
	Provider   string
	SyncedAt   int64
	EntryCount int
}

// CreateVersion creates a new version record for a pricing data sync.
func (d *DB) CreateVersion(version, provider string, entryCount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().UnixNano() / int64(time.Millisecond) // Use millisecond precision
	_, err := d.db.Exec(`
		INSERT INTO pricing_versions (version, provider, synced_at, entry_count)
		VALUES (?, ?, ?, ?)
	`, version, provider, now, entryCount)

	if err != nil {
		return fmt.Errorf("failed to create version: %w", err)
	}

	return nil
}

// GetLatestVersion retrieves the most recent version for a provider.
// Returns nil if no version exists for the provider.
func (d *DB) GetLatestVersion(provider string) (*Version, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var v Version
	err := d.db.QueryRow(`
		SELECT id, version, provider, synced_at, entry_count
		FROM pricing_versions
		WHERE provider = ?
		ORDER BY synced_at DESC
		LIMIT 1
	`, provider).Scan(&v.ID, &v.Version, &v.Provider, &v.SyncedAt, &v.EntryCount)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest version: %w", err)
	}

	return &v, nil
}

// ListVersions retrieves all versions for a provider, ordered by sync time (newest first).
func (d *DB) ListVersions(provider string) ([]Version, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, version, provider, synced_at, entry_count
		FROM pricing_versions
		WHERE provider = ?
		ORDER BY synced_at DESC
	`, provider)

	if err != nil {
		return nil, fmt.Errorf("failed to query versions: %w", err)
	}
	defer rows.Close()

	var versions []Version
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.ID, &v.Version, &v.Provider, &v.SyncedAt, &v.EntryCount); err != nil {
			return nil, fmt.Errorf("failed to scan version: %w", err)
		}
		versions = append(versions, v)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return versions, nil
}

// GetVersion retrieves a specific version by provider and version string.
// Returns nil if the version does not exist.
func (d *DB) GetVersion(provider, version string) (*Version, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var v Version
	err := d.db.QueryRow(`
		SELECT id, version, provider, synced_at, entry_count
		FROM pricing_versions
		WHERE provider = ? AND version = ?
	`, provider, version).Scan(&v.ID, &v.Version, &v.Provider, &v.SyncedAt, &v.EntryCount)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get version: %w", err)
	}

	return &v, nil
}

// CountVersions returns the count of versions for a provider.
func (d *DB) CountVersions(provider string) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var count int
	err := d.db.QueryRow(`
		SELECT COUNT(*) FROM pricing_versions WHERE provider = ?
	`, provider).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to count versions: %w", err)
	}

	return count, nil
}
