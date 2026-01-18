//go:build unit
// +build unit

package pricing_test

import (
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestRecordPriceChange tests recording a price change.
func TestRecordPriceChange(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	oldPrice := 0.0416
	newPrice := 0.0500

	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice, newPrice)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// Verify change was recorded.
	changes, err := db.GetPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get price changes: %v", err)
	}

	if len(changes) != 1 {
		t.Fatalf("Expected 1 change, got %d", len(changes))
	}

	change := changes[0]
	if change.OldPrice == nil || *change.OldPrice != 0.0416 {
		t.Errorf("Expected old price 0.0416, got %v", change.OldPrice)
	}
	if change.NewPrice != 0.0500 {
		t.Errorf("Expected new price 0.0500, got %f", change.NewPrice)
	}
	if change.ChangePercent == nil {
		t.Error("Expected change percent to be calculated, got nil")
	} else {
		expectedPercent := ((0.0500 - 0.0416) / 0.0416) * 100
		if *change.ChangePercent < expectedPercent-0.01 || *change.ChangePercent > expectedPercent+0.01 {
			t.Errorf("Expected change percent ~%.2f, got %.2f", expectedPercent, *change.ChangePercent)
		}
	}
}

// TestRecordPriceChangeNewEntry tests recording a price change for a new entry (no old price).
func TestRecordPriceChangeNewEntry(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	newPrice := 0.0500

	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", nil, newPrice)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// Verify change was recorded.
	changes, err := db.GetPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get price changes: %v", err)
	}

	if len(changes) != 1 {
		t.Fatalf("Expected 1 change, got %d", len(changes))
	}

	change := changes[0]
	if change.OldPrice != nil {
		t.Errorf("Expected old price to be nil for new entry, got %v", change.OldPrice)
	}
	if change.NewPrice != 0.0500 {
		t.Errorf("Expected new price 0.0500, got %f", change.NewPrice)
	}
	if change.ChangePercent != nil {
		t.Errorf("Expected change percent to be nil for new entry, got %v", change.ChangePercent)
	}
}

// TestGetPriceChanges tests retrieving price changes for a specific entry.
func TestGetPriceChanges(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Record multiple changes with delay to ensure different timestamps.
	oldPrice1 := 0.0416
	newPrice1 := 0.0500
	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice1, newPrice1)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// Add delay to ensure different timestamp.
	time.Sleep(50 * time.Millisecond)

	oldPrice2 := 0.0500
	newPrice2 := 0.0600
	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice2, newPrice2)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// Get changes.
	changes, err := db.GetPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get price changes: %v", err)
	}

	if len(changes) != 2 {
		t.Fatalf("Expected 2 changes, got %d", len(changes))
	}

	// Verify order (newest first).
	if changes[0].NewPrice != 0.0600 {
		t.Errorf("Expected first change to have new price 0.0600, got %f", changes[0].NewPrice)
	}
	if changes[1].NewPrice != 0.0500 {
		t.Errorf("Expected second change to have new price 0.0500, got %f", changes[1].NewPrice)
	}
}

// TestGetPriceChangesEmpty tests getting changes when none exist.
func TestGetPriceChangesEmpty(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	changes, err := db.GetPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get price changes: %v", err)
	}

	if len(changes) != 0 {
		t.Errorf("Expected empty list, got %d changes", len(changes))
	}
}

// TestListPriceChanges tests listing price changes with filters.
func TestListPriceChanges(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Record changes for different services.
	oldPrice1 := 0.0416
	newPrice1 := 0.0500
	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice1, newPrice1)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	oldPrice2 := 0.023
	newPrice2 := 0.025
	err = db.RecordPriceChange("aws", "s3", "standard", "us-east-1", &oldPrice2, newPrice2)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// List all changes.
	all, err := db.ListPriceChanges("", "", "", "", 0)
	if err != nil {
		t.Fatalf("Failed to list price changes: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("Expected 2 changes, got %d", len(all))
	}

	// List changes for EC2 only.
	ec2Changes, err := db.ListPriceChanges("aws", "ec2", "", "", 0)
	if err != nil {
		t.Fatalf("Failed to list price changes: %v", err)
	}
	if len(ec2Changes) != 1 {
		t.Errorf("Expected 1 EC2 change, got %d", len(ec2Changes))
	}

	// List changes with limit.
	limited, err := db.ListPriceChanges("", "", "", "", 1)
	if err != nil {
		t.Fatalf("Failed to list price changes: %v", err)
	}
	if len(limited) != 1 {
		t.Errorf("Expected 1 change with limit, got %d", len(limited))
	}
}

// TestCountPriceChanges tests counting price changes.
func TestCountPriceChanges(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Record multiple changes.
	for i := 0; i < 5; i++ {
		oldPrice := 0.0416 + float64(i)*0.001
		newPrice := 0.0500 + float64(i)*0.001
		err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice, newPrice)
		if err != nil {
			t.Fatalf("Failed to record price change: %v", err)
		}
	}

	count, err := db.CountPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to count price changes: %v", err)
	}

	if count != 5 {
		t.Errorf("Expected 5 changes, got %d", count)
	}

	// Count with filters.
	allCount, err := db.CountPriceChanges("", "", "", "")
	if err != nil {
		t.Fatalf("Failed to count price changes: %v", err)
	}
	if allCount != 5 {
		t.Errorf("Expected 5 total changes, got %d", allCount)
	}
}

// TestPriceChangePercentageCalculation tests that change percentage is calculated correctly.
func TestPriceChangePercentageCalculation(t *testing.T) {
	tests := []struct {
		name        string
		sku         string
		oldPrice    float64
		newPrice    float64
		expectedMin float64
		expectedMax float64
	}{
		{
			name:        "price increase",
			sku:         "t3.small",
			oldPrice:    0.0416,
			newPrice:    0.0500,
			expectedMin: 20.0,
			expectedMax: 21.0,
		},
		{
			name:        "price decrease",
			sku:         "t3.medium",
			oldPrice:    0.0500,
			newPrice:    0.0400,
			expectedMin: -20.5,
			expectedMax: -19.5,
		},
		{
			name:        "no change",
			sku:         "t3.large",
			oldPrice:    0.0500,
			newPrice:    0.0500,
			expectedMin: -0.01,
			expectedMax: 0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
			if err != nil {
				t.Fatalf("Failed to create database: %v", err)
			}
			defer db.Close()

			err = db.RecordPriceChange("aws", "ec2", tt.sku, "us-east-1", &tt.oldPrice, tt.newPrice)
			if err != nil {
				t.Fatalf("Failed to record price change: %v", err)
			}

			changes, err := db.GetPriceChanges("aws", "ec2", tt.sku, "us-east-1")
			if err != nil {
				t.Fatalf("Failed to get price changes: %v", err)
			}

			if len(changes) != 1 {
				t.Fatalf("Expected 1 change, got %d", len(changes))
			}

			change := changes[0]
			if change.ChangePercent == nil {
				t.Fatal("Expected change percent to be calculated")
			}

			if *change.ChangePercent < tt.expectedMin || *change.ChangePercent > tt.expectedMax {
				t.Errorf("Expected change percent between %.2f and %.2f, got %.2f",
					tt.expectedMin, tt.expectedMax, *change.ChangePercent)
			}
		})
	}
}

// TestPriceChangeIntegrationWithEntries tests integration with entry updates.
func TestPriceChangeIntegrationWithEntries(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	// Insert initial entry.
	entry1 := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	err = db.InsertPricingEntry(entry1)
	if err != nil {
		t.Fatalf("Failed to insert pricing entry: %v", err)
	}

	// Get the entry to record old price.
	oldEntry, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	// Update entry.
	entry2 := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0500,
		Unit:     "per hour",
	}

	err = db.UpdatePricingEntry(entry2)
	if err != nil {
		t.Fatalf("Failed to update pricing entry: %v", err)
	}

	// Record the price change.
	oldPrice := oldEntry.Price
	err = db.RecordPriceChange("aws", "ec2", "t3.medium", "us-east-1", &oldPrice, entry2.Amount)
	if err != nil {
		t.Fatalf("Failed to record price change: %v", err)
	}

	// Verify change was recorded.
	changes, err := db.GetPriceChanges("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get price changes: %v", err)
	}

	if len(changes) != 1 {
		t.Fatalf("Expected 1 change, got %d", len(changes))
	}

	if changes[0].OldPrice == nil || *changes[0].OldPrice != 0.0416 {
		t.Errorf("Expected old price 0.0416, got %v", changes[0].OldPrice)
	}
	if changes[0].NewPrice != 0.0500 {
		t.Errorf("Expected new price 0.0500, got %f", changes[0].NewPrice)
	}
}
