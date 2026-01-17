//go:build unit
// +build unit

package pricing_test

import (
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing/bundled"
)

func TestNewMetadata(t *testing.T) {
	version := "2025-01-08"
	metadata := bundled.NewMetadata(version)

	if metadata.Version != version {
		t.Errorf("Expected version %s, got %s", version, metadata.Version)
	}

	if metadata.CreatedAt == 0 {
		t.Error("Expected CreatedAt to be set")
	}

	if metadata.EntryCounts == nil {
		t.Error("Expected EntryCounts to be initialized")
	}
}

func TestMetadata_Age(t *testing.T) {
	metadata := bundled.NewMetadata("2025-01-01")
	// Set CreatedAt to 7 days ago
	metadata.CreatedAt = time.Now().AddDate(0, 0, -7).Unix()

	age := metadata.Age()
	if age != 7 {
		t.Errorf("Expected age 7 days, got %d", age)
	}
}

func TestMetadata_CreatedAtTime(t *testing.T) {
	now := time.Now()
	metadata := bundled.NewMetadata("2025-01-01")
	metadata.CreatedAt = now.Unix()

	createdAt := metadata.CreatedAtTime()
	if !createdAt.Equal(now.Truncate(time.Second)) {
		t.Errorf("Expected CreatedAtTime to be %v, got %v", now.Truncate(time.Second), createdAt)
	}
}

func TestMetadata_MarshalUnmarshalJSON(t *testing.T) {
	metadata := bundled.NewMetadata("2025-01-08")
	metadata.EntryCounts["aws"] = 100
	metadata.EntryCounts["azure"] = 50
	metadata.TotalEntries = 150
	metadata.Checksum = "abc123"
	metadata.DatabaseSize = 1000
	metadata.CompressedSize = 500

	// Marshal
	jsonData, err := metadata.MarshalJSON()
	if err != nil {
		t.Fatalf("Failed to marshal metadata: %v", err)
	}

	// Unmarshal
	var unmarshaled bundled.Metadata
	if err := unmarshaled.UnmarshalJSON(jsonData); err != nil {
		t.Fatalf("Failed to unmarshal metadata: %v", err)
	}

	// Verify
	if unmarshaled.Version != metadata.Version {
		t.Errorf("Version mismatch: expected %s, got %s", metadata.Version, unmarshaled.Version)
	}
	if unmarshaled.TotalEntries != metadata.TotalEntries {
		t.Errorf("TotalEntries mismatch: expected %d, got %d", metadata.TotalEntries, unmarshaled.TotalEntries)
	}
	if len(unmarshaled.EntryCounts) != len(metadata.EntryCounts) {
		t.Errorf("EntryCounts length mismatch: expected %d, got %d", len(metadata.EntryCounts), len(unmarshaled.EntryCounts))
	}
}
