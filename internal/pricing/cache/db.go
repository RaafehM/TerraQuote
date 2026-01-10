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
type DB struct {
	db     *sql.DB
	mu     sync.RWMutex
	dbPath string
}

// Config holds configuration for database initialization.
type Config struct {
	// DBPath is the path to the SQLite database file.
	// If empty, defaults to a location in the user's cache directory.
	DBPath string
}

// NewDB creates a new database connection and initializes the schema.
// If the database file doesn't exist, it will be created.
func NewDB(config Config) (*DB, error) {
	dbPath := config.DBPath
	if dbPath == "" {
		// Default to in-memory database for testing
		dbPath = ":memory:"
	} else {
		// Ensure the directory exists
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(1) // SQLite doesn't support concurrent writes well
	db.SetMaxIdleConns(1)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	cacheDB := &DB{
		db:     db,
		dbPath: dbPath,
	}

	// Initialize schema
	if err := cacheDB.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return cacheDB, nil
}

// initSchema creates the database schema if it doesn't exist.
func (d *DB) initSchema() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(GetSchema())
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// Close closes the database connection.
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// GetDB returns the underlying sql.DB connection.
// This should be used carefully and only when necessary.
func (d *DB) GetDB() *sql.DB {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.db
}

// DBPath returns the path to the database file.
func (d *DB) DBPath() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.dbPath
}
