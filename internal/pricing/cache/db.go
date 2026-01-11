// Package cache provides SQLite-based caching for cloud provider pricing data.
package cache

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

// DB represents a connection to the pricing cache database.
// It provides thread-safe access to SQLite operations and manages.
// the database connection lifecycle. All database operations should
// go through this struct rather than accessing the underlying sql.DB directly.
type DB struct {
	// db is the underlying SQLite database connection.
	// Access is protected by mu to ensure thread safety.
	db *sql.DB

	// mu provides read-write locking for thread-safe database access.
	// Read operations use RLock, write operations use Lock.
	mu sync.RWMutex

	// dbPath is the file path to the SQLite database file.
	// Set to ":memory:" for in-memory databases (used in tests).
	dbPath string
}

// Config holds configuration for database initialization.
type Config struct {
	// DBPath is the path to the SQLite database file.
	// If empty, defaults to a location in the user's cache directory.
	DBPath string
}

// NewDB creates a new database connection and initializes the schema.
// If the database file doesn't exist, it will be created automatically.
// The function also creates any necessary parent directories for the database file.
//
// The config parameter specifies the database path. If DBPath is empty,
// an in-memory database is created (useful for testing).
//
// SQLite connection pooling is configured with MaxOpenConns=1 and MaxIdleConns=1.
// because SQLite doesn't handle concurrent writes well. This ensures thread safety
// at the application level.
//
// Returns a DB instance ready for use, or an error if initialization fails.
func NewDB(config Config) (*DB, error) {
	dbPath := config.DBPath
	if dbPath == "" {
		// Default to in-memory database for testing.
		dbPath = ":memory:"
	} else {
		// Ensure the directory exists.
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings.
	// SQLite doesn't support concurrent writes well, so we limit to a single connection.
	// This ensures thread safety by serializing all database operations.
	// The mutex (mu) in the DB struct provides additional protection at the application level.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// Test the connection.
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	cacheDB := &DB{
		db:     db,
		dbPath: dbPath,
	}

	// Initialize schema.
	if err := cacheDB.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return cacheDB, nil
}

// initSchema creates the database schema if it doesn't exist.
// This is called automatically during DB initialization. The schema is idempotent,
// so calling it multiple times is safe. It creates three main tables:
//   - pricing_entries: Core pricing data storage
//   - pricing_versions: Version tracking for sync operations
//   - pricing_changes: Audit log of price changes
//
// All necessary indexes are also created for optimal query performance.
func (d *DB) initSchema() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(GetSchema())
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// Close closes the database connection and releases all resources.
// This should be called when the DB instance is no longer needed.
// It is safe to call Close multiple times.
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// GetDB returns the underlying sql.DB connection.
// This should be used carefully and only when necessary, as it bypasses.
// the thread-safety guarantees provided by the DB wrapper. Most operations
// should use the methods provided by DB rather than accessing the raw connection.
//
// Use cases for this method include:
//   - Running custom SQL queries not covered by DB methods
//   - Integration with third-party libraries that require *sql.DB
//
// The returned connection is protected by the DB's mutex, so operations.
// should still coordinate with other DB operations.
func (d *DB) GetDB() *sql.DB {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.db
}

// DBPath returns the path to the database file.
// Returns ":memory:" for in-memory databases.
// This is useful for cache upload operations that need to know the database location.
func (d *DB) DBPath() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.dbPath
}
