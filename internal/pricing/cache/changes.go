// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"
)

// PriceChange represents a price change record in the audit log.
// This tracks when prices change over time, enabling analysis of pricing trends.
// and notifications for significant changes.
type PriceChange struct {
	// ID is the unique database identifier for this change record.
	ID int64

	// Provider is the cloud provider identifier.
	Provider string

	// Service is the normalized service name.
	Service string

	// SKU is the stock keeping unit identifier.
	SKU string

	// Region is the cloud region identifier.
	Region string

	// OldPrice is the previous price before the change.
	// Nil if this is a new entry (no previous price existed).
	OldPrice *float64

	// NewPrice is the new price after the change.
	NewPrice float64

	// ChangePercent is the percentage change from old to new price.
	// Calculated as: ((newPrice - oldPrice) / oldPrice) * 100
	// Nil if oldPrice is nil (new entry) or if oldPrice is zero (division by zero).
	ChangePercent *float64

	// ChangedAt is the Unix timestamp in milliseconds when the change was recorded.
	ChangedAt int64
}

// RecordPriceChange records a price change in the pricing_changes table.
// This should be called when a pricing entry is updated to maintain an audit trail.
//
// The change percentage is automatically calculated if oldPrice is not nil and not zero.
// If oldPrice is nil, this represents a new entry (no previous price).
// The changed_at timestamp is automatically set to the current time with millisecond precision.
//
// This enables tracking pricing trends and identifying significant price changes.
// (e.g., changes greater than 5% for common resources).
func (d *DB) RecordPriceChange(provider, service, sku, region string, oldPrice *float64, newPrice float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Use millisecond precision for accurate change tracking and ordering.
	now := time.Now().UnixNano() / int64(time.Millisecond)

	// Calculate change percentage only if we have a valid old price and it's not zero.
	// Division by zero is avoided, and new entries (nil oldPrice) don't have a percentage.
	var changePercent *float64
	if oldPrice != nil && *oldPrice != 0 {
		percent := ((newPrice - *oldPrice) / *oldPrice) * 100
		changePercent = &percent
	}

	_, err := d.db.Exec(`
		INSERT INTO pricing_changes (provider, service, sku, region, old_price, new_price, change_percent, changed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, provider, service, sku, region, oldPrice, newPrice, changePercent, now)

	if err != nil {
		return fmt.Errorf("failed to record price change: %w", err)
	}

	return nil
}

// GetPriceChanges retrieves price changes for a specific entry (provider, service, sku, region).
// This provides a complete history of price changes for a particular resource.
//
// Results are ordered by changed_at DESC (newest first), so the most recent changes.
// appear first in the returned slice.
func (d *DB) GetPriceChanges(provider, service, sku, region string) ([]PriceChange, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	rows, err := d.db.Query(`
		SELECT id, provider, service, sku, region, old_price, new_price, change_percent, changed_at
		FROM pricing_changes
		WHERE provider = ? AND service = ? AND sku = ? AND region = ?
		ORDER BY changed_at DESC
	`, provider, service, sku, region)

	if err != nil {
		return nil, fmt.Errorf("failed to query price changes: %w", err)
	}
	defer rows.Close()

	var changes []PriceChange
	for rows.Next() {
		var change PriceChange
		var oldPrice, changePercent sql.NullFloat64
		if err := rows.Scan(
			&change.ID, &change.Provider, &change.Service, &change.SKU, &change.Region,
			&oldPrice, &change.NewPrice, &changePercent, &change.ChangedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan price change: %w", err)
		}

		if oldPrice.Valid {
			change.OldPrice = &oldPrice.Float64
		}
		if changePercent.Valid {
			change.ChangePercent = &changePercent.Float64
		}

		changes = append(changes, change)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return changes, nil
}

// ListPriceChanges retrieves price changes with optional filters.
// This allows querying price changes across multiple resources, useful for.
// finding all significant changes in a provider or service.
//
// Empty filter parameters match all values for that field.
// If limit > 0, only that many results are returned (useful for recent changes).
// Results are ordered by changed_at DESC (newest first).
func (d *DB) ListPriceChanges(provider, service, sku, region string, limit int) ([]PriceChange, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	query := `
		SELECT id, provider, service, sku, region, old_price, new_price, change_percent, changed_at
		FROM pricing_changes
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

	query += " ORDER BY changed_at DESC"

	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query price changes: %w", err)
	}
	defer rows.Close()

	var changes []PriceChange
	for rows.Next() {
		var change PriceChange
		var oldPrice, changePercent sql.NullFloat64
		if err := rows.Scan(
			&change.ID, &change.Provider, &change.Service, &change.SKU, &change.Region,
			&oldPrice, &change.NewPrice, &changePercent, &change.ChangedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan price change: %w", err)
		}

		if oldPrice.Valid {
			change.OldPrice = &oldPrice.Float64
		}
		if changePercent.Valid {
			change.ChangePercent = &changePercent.Float64
		}

		changes = append(changes, change)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return changes, nil
}

// CountPriceChanges returns the count of price changes matching the given filters.
// This is more efficient than calling ListPriceChanges and counting the results.
// Useful for statistics and reporting on price change frequency.
func (d *DB) CountPriceChanges(provider, service, sku, region string) (int, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	query := "SELECT COUNT(*) FROM pricing_changes WHERE 1=1"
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
		return 0, fmt.Errorf("failed to count price changes: %w", err)
	}

	return count, nil
}
