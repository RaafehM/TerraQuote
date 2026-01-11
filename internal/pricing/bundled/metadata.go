// Package bundled provides functionality for bundling pricing data with the binary
// and extracting it for offline operation.
package bundled

import (
	"encoding/json"
	"time"
)

// Metadata contains information about bundled pricing data.
// This metadata is stored alongside the compressed SQLite database and includes
// version information, entry counts, and integrity checksums.
type Metadata struct {
	// Version is the version identifier for this pricing data bundle.
	// Typically a date-based version like "2025-01-08".
	Version string `json:"version"`

	// CreatedAt is the timestamp when this bundle was created (Unix timestamp).
	CreatedAt int64 `json:"created_at"`

	// EntryCounts maps provider names to the number of pricing entries for that provider.
	EntryCounts map[string]int `json:"entry_counts"`

	// TotalEntries is the total number of pricing entries across all providers.
	TotalEntries int `json:"total_entries"`

	// Checksum is the SHA256 checksum of the compressed database file.
	Checksum string `json:"checksum"`

	// DatabaseSize is the size of the uncompressed SQLite database in bytes.
	DatabaseSize int64 `json:"database_size"`

	// CompressedSize is the size of the compressed database file in bytes.
	CompressedSize int64 `json:"compressed_size"`
}

// NewMetadata creates a new metadata structure with the current timestamp.
func NewMetadata(version string) *Metadata {
	return &Metadata{
		Version:     version,
		CreatedAt:   time.Now().Unix(),
		EntryCounts: make(map[string]int),
	}
}

// MarshalJSON implements custom JSON marshaling to ensure proper formatting.
func (m *Metadata) MarshalJSON() ([]byte, error) {
	type Alias Metadata
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(m),
	})
}

// UnmarshalJSON implements custom JSON unmarshaling.
func (m *Metadata) UnmarshalJSON(data []byte) error {
	type Alias Metadata
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(m),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if m.EntryCounts == nil {
		m.EntryCounts = make(map[string]int)
	}
	return nil
}

// CreatedAtTime returns the CreatedAt timestamp as a time.Time.
func (m *Metadata) CreatedAtTime() time.Time {
	return time.Unix(m.CreatedAt, 0)
}

// Age returns the age of the bundled data in days.
func (m *Metadata) Age() int {
	age := time.Since(m.CreatedAtTime())
	return int(age.Hours() / 24)
}
