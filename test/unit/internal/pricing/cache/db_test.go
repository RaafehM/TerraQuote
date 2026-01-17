//go:build unit
// +build unit

package pricing_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestDatabaseInitialization tests that a database can be created and initialized.
func TestDatabaseInitialization(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	if db == nil {
		t.Fatal("Database is nil")
	}

	if db.DBPath() != ":memory:" {
		t.Errorf("Expected DBPath to be :memory:, got %s", db.DBPath())
	}
}

// TestDatabaseInitializationWithFile tests database creation with a file path.
func TestDatabaseInitializationWithFile(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := cache.NewDB(cache.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	if db.DBPath() != dbPath {
		t.Errorf("Expected DBPath to be %s, got %s", dbPath, db.DBPath())
	}

	// Verify file was created.
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created at %s", dbPath)
	}
}

// TestDatabaseInitializationCreatesDirectory tests that parent directories are created.
func TestDatabaseInitializationCreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "nested", "dir", "test.db")

	db, err := cache.NewDB(cache.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Verify directory was created.
	dir := filepath.Dir(dbPath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Errorf("Parent directory was not created: %s", dir)
	}

	// Verify file was created.
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Errorf("Database file was not created at %s", dbPath)
	}
}

// TestSchemaCreation tests that schema is created on initialization.
func TestSchemaCreation(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Verify tables exist.
	sqlDB := db.GetDB()
	var count int
	err = sqlDB.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master 
		WHERE type='table' 
		AND name IN ('pricing_entries', 'pricing_versions', 'pricing_changes')
	`).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query tables: %v", err)
	}

	if count != 3 {
		t.Errorf("Expected 3 tables, got %d", count)
	}
}

// TestConnectionPooling tests that connection pooling is configured correctly.
func TestConnectionPooling(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	sqlDB := db.GetDB()
	if sqlDB == nil {
		t.Fatal("GetDB() returned nil")
	}

	// SQLite connection pool settings should be set.
	// MaxOpenConns should be 1 for SQLite.
	maxOpen := sqlDB.Stats().MaxOpenConnections
	if maxOpen != 1 {
		t.Errorf("Expected MaxOpenConnections to be 1, got %d", maxOpen)
	}
}

// TestDatabaseClose tests that the database can be closed properly.
func TestDatabaseClose(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Errorf("Failed to close database: %v", err)
	}

	// Attempting to use the database after close should fail.
	sqlDB := db.GetDB()
	if sqlDB == nil {
		return // This is expected after close
	}

	// Try to query - should fail or return error.
	err = sqlDB.Ping()
	if err == nil {
		t.Error("Expected error when pinging closed database, got nil")
	}
}

// TestDatabaseIdempotency tests that creating a database multiple times works.
func TestDatabaseIdempotency(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Create database first time.
	db1, err := cache.NewDB(cache.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("Failed to create database (first time): %v", err)
	}
	defer db1.Close()

	// Insert some test data.
	sqlDB1 := db1.GetDB()
	_, err = sqlDB1.Exec(`
		INSERT INTO pricing_entries (provider, service, sku, region, price, unit, updated_at)
		VALUES ('aws', 'ec2', 't3.medium', 'us-east-1', 0.0416, 'per hour', 1234567890)
	`)
	if err != nil {
		t.Fatalf("Failed to insert test data: %v", err)
	}
	db1.Close()

	// Create database second time - should work and preserve data.
	db2, err := cache.NewDB(cache.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("Failed to create database (second time): %v", err)
	}
	defer db2.Close()

	// Verify data still exists.
	sqlDB2 := db2.GetDB()
	var count int
	err = sqlDB2.QueryRow("SELECT COUNT(*) FROM pricing_entries").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query entries: %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 entry, got %d", count)
	}
}

// TestDatabasePathConfiguration tests that database path configuration works.
func TestDatabasePathConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		config cache.Config
		want   string
	}{
		{
			name:   "in-memory database",
			config: cache.Config{DBPath: ":memory:"},
			want:   ":memory:",
		},
		{
			name:   "file path",
			config: cache.Config{DBPath: filepath.Join(t.TempDir(), "test.db")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := cache.NewDB(tt.config)
			if err != nil {
				t.Fatalf("Failed to create database: %v", err)
			}
			defer db.Close()

			got := db.DBPath()
			if tt.want != "" && got != tt.want {
				t.Errorf("Expected DBPath %s, got %s", tt.want, got)
			}
		})
	}
}
