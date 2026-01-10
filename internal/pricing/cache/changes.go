// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"time"
)

// PriceChange represents a price change record.
type PriceChange struct {
	ID            int64
	Provider      string
	Service       string
	SKU           string
	Region        string
	OldPrice      *float64 // nil if this is a new entry
	NewPrice      float64
	ChangePercent *float64 // nil if old price is nil
	ChangedAt     int64
}

// RecordPriceChange records a price change in the pricing_changes table.
// This should be called when a pricing entry is updated.
func (d *DB) RecordPriceChange(provider, service, sku, region string, oldPrice *float64, newPrice float64) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now().UnixNano() / int64(time.Millisecond) // Use millisecond precision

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
// Results are ordered by changed_at DESC (newest first).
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
