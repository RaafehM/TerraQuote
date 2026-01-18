//go:build unit
// +build unit

package pricing_test

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestSchemaStructure validates that the schema creates all required tables.
func TestSchemaStructure(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory database: %v", err)
	}
	defer db.Close()

	// Execute schema.
	_, err = db.Exec(cache.GetSchema())
	if err != nil {
		t.Fatalf("Failed to execute schema: %v", err)
	}

	// Verify pricing_entries table exists and has correct columns.
	rows, err := db.Query("PRAGMA table_info(pricing_entries)")
	if err != nil {
		t.Fatalf("Failed to query table info: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, dfltValue, pk interface{}
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &pk); err != nil {
			t.Fatalf("Failed to scan column info: %v", err)
		}
		columns[name] = true
	}

	requiredColumns := []string{"id", "provider", "service", "sku", "region", "price", "unit", "updated_at"}
	for _, col := range requiredColumns {
		if !columns[col] {
			t.Errorf("Missing required column: %s", col)
		}
	}

	// Verify pricing_versions table exists.
	rows, err = db.Query("PRAGMA table_info(pricing_versions)")
	if err != nil {
		t.Fatalf("Failed to query pricing_versions table info: %v", err)
	}
	defer rows.Close()

	versionColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, dfltValue, pk interface{}
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &pk); err != nil {
			t.Fatalf("Failed to scan column info: %v", err)
		}
		versionColumns[name] = true
	}

	requiredVersionColumns := []string{"id", "version", "provider", "synced_at", "entry_count"}
	for _, col := range requiredVersionColumns {
		if !versionColumns[col] {
			t.Errorf("Missing required column in pricing_versions: %s", col)
		}
	}

	// Verify pricing_changes table exists.
	rows, err = db.Query("PRAGMA table_info(pricing_changes)")
	if err != nil {
		t.Fatalf("Failed to query pricing_changes table info: %v", err)
	}
	defer rows.Close()

	changeColumns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, dataType string
		var notNull, dfltValue, pk interface{}
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &dfltValue, &pk); err != nil {
			t.Fatalf("Failed to scan column info: %v", err)
		}
		changeColumns[name] = true
	}

	requiredChangeColumns := []string{"id", "provider", "service", "sku", "region", "old_price", "new_price", "change_percent", "changed_at"}
	for _, col := range requiredChangeColumns {
		if !changeColumns[col] {
			t.Errorf("Missing required column in pricing_changes: %s", col)
		}
	}
}

// TestIndexCreation validates that all indexes are created correctly.
func TestIndexCreation(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory database: %v", err)
	}
	defer db.Close()

	// Execute schema.
	_, err = db.Exec(cache.GetSchema())
	if err != nil {
		t.Fatalf("Failed to execute schema: %v", err)
	}

	// Query all indexes.
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='index' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		t.Fatalf("Failed to query indexes: %v", err)
	}
	defer rows.Close()

	indexes := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("Failed to scan index name: %v", err)
		}
		indexes[name] = true
	}

	// Verify required indexes exist.
	requiredIndexes := []string{
		"idx_pricing_entries_lookup",
		"idx_pricing_entries_provider",
		"idx_pricing_entries_provider_service",
		"idx_pricing_versions_provider",
		"idx_pricing_changes_lookup",
		"idx_pricing_changes_time",
	}

	for _, idx := range requiredIndexes {
		if !indexes[idx] {
			t.Errorf("Missing required index: %s", idx)
		}
	}
}

// TestUniqueConstraints validates that unique constraints are enforced.
func TestUniqueConstraints(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory database: %v", err)
	}
	defer db.Close()

	// Execute schema.
	_, err = db.Exec(cache.GetSchema())
	if err != nil {
		t.Fatalf("Failed to execute schema: %v", err)
	}

	// Test unique constraint on pricing_entries (provider, service, sku, region).
	_, err = db.Exec(`
		INSERT INTO pricing_entries (provider, service, sku, region, price, unit, updated_at)
		VALUES ('aws', 'ec2', 't3.medium', 'us-east-1', 0.0416, 'per hour', 1234567890)
	`)
	if err != nil {
		t.Fatalf("Failed to insert first entry: %v", err)
	}

	// Attempt to insert duplicate - should fail.
	_, err = db.Exec(`
		INSERT INTO pricing_entries (provider, service, sku, region, price, unit, updated_at)
		VALUES ('aws', 'ec2', 't3.medium', 'us-east-1', 0.0500, 'per hour', 1234567891)
	`)
	if err == nil {
		t.Error("Expected error when inserting duplicate entry, but got none")
	}

	// Test unique constraint on pricing_versions (provider, version).
	_, err = db.Exec(`
		INSERT INTO pricing_versions (version, provider, synced_at, entry_count)
		VALUES ('v1', 'aws', 1234567890, 100)
	`)
	if err != nil {
		t.Fatalf("Failed to insert first version: %v", err)
	}

	// Attempt to insert duplicate - should fail.
	_, err = db.Exec(`
		INSERT INTO pricing_versions (version, provider, synced_at, entry_count)
		VALUES ('v1', 'aws', 1234567891, 200)
	`)
	if err == nil {
		t.Error("Expected error when inserting duplicate version, but got none")
	}
}

// TestSchemaIdempotency validates that schema can be applied multiple times safely.
func TestSchemaIdempotency(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory database: %v", err)
	}
	defer db.Close()

	// Execute schema multiple times - should not error.
	for i := 0; i < 3; i++ {
		_, err = db.Exec(cache.GetSchema())
		if err != nil {
			t.Fatalf("Failed to execute schema (iteration %d): %v", i+1, err)
		}
	}

	// Verify tables still exist and are correct.
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('pricing_entries', 'pricing_versions', 'pricing_changes')").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query table count: %v", err)
	}
	if count != 3 {
		t.Errorf("Expected 3 tables, got %d", count)
	}
}
