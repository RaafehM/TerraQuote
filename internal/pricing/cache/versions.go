// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"
)

// Version represents a pricing data sync version.
// This tracks when pricing data was synced and how many entries were included,.
// enabling incremental syncs and version tracking.
type Version struct {
	// ID is the unique database identifier for this version record.
	ID int64

	// Version is the version identifier string (e.g., timestamp-based or semantic version).
	Version string

	// Provider is the cloud provider this version applies to.
	Provider string

	// SyncedAt is the Unix timestamp in milliseconds when the sync completed.
	// Millisecond precision is used to ensure unique ordering even for rapid successive syncs.
	SyncedAt int64

	// EntryCount is the number of pricing entries included in this sync version.
	EntryCount int
}

// CreateVersion creates a new version record for a pricing data sync.
// This should be called after successfully syncing pricing data to track.
// when the sync occurred and how many entries were processed.
//
// The version string should be unique per provider (e.g., timestamp-based or semantic version).
// The synced_at timestamp is automatically set to the current time with millisecond precision.
//
// Returns an error if a version with the same (provider, version) already exists.
func (d *DB) CreateVersion(version, provider string, entryCount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Use millisecond precision to ensure unique ordering even for rapid successive syncs.
	// This allows accurate determination of the most recent sync even if multiple syncs.
	// occur within the same second.
	now := time.Now().UnixNano() / int64(time.Millisecond)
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
// This is used to determine when the last sync occurred and whether an incremental.
// sync should be performed.
//
// Returns nil (with no error) if no version exists for the provider.
// Returns an error only if the database query fails.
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
// This provides a history of all sync operations for a given provider,.
// useful for auditing and understanding sync patterns.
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
// This allows looking up a particular sync version by its identifier.
//
// Returns nil (with no error) if the version does not exist.
// Returns an error only if the database query fails.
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
// This provides a quick way to see how many sync operations have been performed.
// for a given provider without fetching all version records.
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
