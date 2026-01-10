// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// Entry represents a pricing entry in the database.
type Entry struct {
	ID        int64
	Provider  string
	Service   string
	SKU       string
	Region    string
	Price     float64
	Unit      string
	UpdatedAt int64
}

// InsertPricingEntry inserts a single pricing entry into the database.
// If an entry with the same (provider, service, sku, region) exists, it will be updated.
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
// This is more efficient than inserting entries one by one.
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
	defer tx.Rollback()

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
// Returns nil if the entry is not found.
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
// Returns an error if the entry does not exist.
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
// Returns an error if the entry does not exist.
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
// If a filter is empty, it matches all values for that field.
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
