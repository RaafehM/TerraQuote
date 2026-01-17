// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// Entry represents a pricing entry in the database.
// This is the internal representation used when reading from the database,.
// as opposed to pricing.Price which is the external API format.
type Entry struct {
	// ID is the unique database identifier for this entry.
	ID int64

	// Provider is the cloud provider identifier.
	Provider string

	// Service is the normalized service name.
	Service string

	// SKU is the stock keeping unit identifier.
	SKU string

	// Region is the cloud region identifier.
	Region string

	// Price is the price amount in USD.
	Price float64

	// Unit is the billing unit.
	Unit string

	// UpdatedAt is the Unix timestamp (in seconds) when this entry was last updated.
	UpdatedAt int64
}

// InsertPricingEntry inserts a single pricing entry into the database.
// If an entry with the same (provider, service, sku, region) combination already exists,.
// it will be updated with the new price, unit, and updated_at timestamp (upsert behavior).
//
// This operation is thread-safe and uses the database's unique constraint.
// on (provider, service, sku, region) to handle conflicts automatically.
//
// The updated_at timestamp is set to the current time automatically.
func (d *DB) InsertPricingEntry(entry pricing.Price) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().Unix()
	_, err := d.db.Exec(`
		INSERT INTO pricing_entries (provider, service, sku, region, price, unit, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(provider, service, sku, region) 
		DO UPDATE SET price = excluded.price, unit = excluded.unit, updated_at = excluded.updated_at
	`, entry.Provider, entry.Service, entry.SKU, entry.Region, entry.Amount, entry.Unit, now)

	if err != nil {
		return fmt.Errorf("failed to insert pricing entry: %w", err)
	}

	return nil
}

// InsertPricingEntriesBatch inserts multiple pricing entries in a single transaction.
// This is significantly more efficient than inserting entries one by one, especially.
// for large sync operations that may involve thousands of entries.
//
// The operation uses a prepared statement within a transaction for optimal performance.
// If any entry fails to insert, the entire transaction is rolled back and an error is returned.
//
// Like InsertPricingEntry, this performs upsert behavior: existing entries with the same
// (provider, service, sku, region) are updated rather than causing an error.
//
// If entries is empty, the function returns immediately without performing any database operations.
func (d *DB) InsertPricingEntriesBatch(entries []pricing.Price) error {
	if len(entries) == 0 {
		return nil
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil {
			// Log error but don't fail - transaction may have been committed.
			_ = err // Error is intentionally ignored as transaction may have been committed
		}
	}()

	stmt, err := tx.Prepare(`
		INSERT INTO pricing_entries (provider, service, sku, region, price, unit, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(provider, service, sku, region) 
		DO UPDATE SET price = excluded.price, unit = excluded.unit, updated_at = excluded.updated_at
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	now := time.Now().Unix()
	for _, entry := range entries {
		_, err := stmt.Exec(entry.Provider, entry.Service, entry.SKU, entry.Region, entry.Amount, entry.Unit, now)
		if err != nil {
			return fmt.Errorf("failed to insert entry: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetPricingEntry retrieves a pricing entry by provider, service, sku, and region.
// This is the primary lookup method for finding a specific pricing entry.
//
// Returns nil (with no error) if the entry is not found.
// Returns an error only if the database query fails.
func (d *DB) GetPricingEntry(provider, service, sku, region string) (*Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var entry Entry
	err := d.db.QueryRow(`
		SELECT id, provider, service, sku, region, price, unit, updated_at
		FROM pricing_entries
		WHERE provider = ? AND service = ? AND sku = ? AND region = ?
	`, provider, service, sku, region).Scan(
		&entry.ID, &entry.Provider, &entry.Service, &entry.SKU, &entry.Region,
		&entry.Price, &entry.Unit, &entry.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get pricing entry: %w", err)
	}

	return &entry, nil
}

// UpdatePricingEntry updates an existing pricing entry.
// Only the price, unit, and updated_at fields are updated.
// The provider, service, sku, and region are used to identify the entry to update.
//
// Returns an error if the entry does not exist (no rows affected).
// Use InsertPricingEntry if you want upsert behavior (insert or update).
func (d *DB) UpdatePricingEntry(entry pricing.Price) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().Unix()
	result, err := d.db.Exec(`
		UPDATE pricing_entries
		SET price = ?, unit = ?, updated_at = ?
		WHERE provider = ? AND service = ? AND sku = ? AND region = ?
	`, entry.Amount, entry.Unit, now, entry.Provider, entry.Service, entry.SKU, entry.Region)

	if err != nil {
		return fmt.Errorf("failed to update pricing entry: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("pricing entry not found: %s/%s/%s/%s", entry.Provider, entry.Service, entry.SKU, entry.Region)
	}

	return nil
}

// DeletePricingEntry deletes a pricing entry by provider, service, sku, and region.
// This permanently removes the entry from the database.
//
// Returns an error if the entry does not exist (no rows affected).
// This is useful for cleaning up stale or incorrect pricing data.
func (d *DB) DeletePricingEntry(provider, service, sku, region string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	result, err := d.db.Exec(`
		DELETE FROM pricing_entries
		WHERE provider = ? AND service = ? AND sku = ? AND region = ?
	`, provider, service, sku, region)

	if err != nil {
		return fmt.Errorf("failed to delete pricing entry: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("pricing entry not found: %s/%s/%s/%s", provider, service, sku, region)
	}

	return nil
}

// ListPricingEntries retrieves all pricing entries matching the given filters.
// If a filter parameter is empty, it matches all values for that field.
// For example, ListPricingEntries("aws", "", "", "") returns all AWS entries.
//
// Results are ordered by provider, service, sku, and region for consistent output.
// This method is useful for bulk operations and reporting.
func (d *DB) ListPricingEntries(provider, service, sku, region string) ([]Entry, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	query := `
		SELECT id, provider, service, sku, region, price, unit, updated_at
		FROM pricing_entries
		WHERE 1=1
	`
	args := []interface{}{}

	if provider != "" {
		query += " AND provider = ?"
		args = append(args, provider)
	}
	if service != "" {
		query += " AND service = ?"
		args = append(args, service)
	}
	if sku != "" {
		query += " AND sku = ?"
		args = append(args, sku)
	}
	if region != "" {
		query += " AND region = ?"
		args = append(args, region)
	}

	query += " ORDER BY provider, service, sku, region"

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query pricing entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(
			&entry.ID, &entry.Provider, &entry.Service, &entry.SKU, &entry.Region,
			&entry.Price, &entry.Unit, &entry.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return entries, nil
}

// CountPricingEntries returns the count of pricing entries matching the given filters.
// This is more efficient than calling ListPricingEntries and counting the results,.
// as it only returns the count without fetching all the data.
//
// Empty filter parameters match all values for that field, same as ListPricingEntries.
func (d *DB) CountPricingEntries(provider, service, sku, region string) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	query := "SELECT COUNT(*) FROM pricing_entries WHERE 1=1"
	args := []interface{}{}

	if provider != "" {
		query += " AND provider = ?"
		args = append(args, provider)
	}
	if service != "" {
		query += " AND service = ?"
		args = append(args, service)
	}
	if sku != "" {
		query += " AND sku = ?"
		args = append(args, sku)
	}
	if region != "" {
		query += " AND region = ?"
		args = append(args, region)
	}

	var count int
	err := d.db.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count pricing entries: %w", err)
	}

	return count, nil
}
