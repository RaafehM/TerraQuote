//go:build unit
// +build unit

package pricing_test

import (
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// TestInsertPricingEntry tests inserting a single pricing entry.
func TestInsertPricingEntry(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entry := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	err = db.InsertPricingEntry(entry)
	if err != nil {
		t.Fatalf("Failed to insert pricing entry: %v", err)
	}

	// Verify entry was inserted.
	retrieved, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected entry to be found, got nil")
	}

	if retrieved.Provider != "aws" {
		t.Errorf("Expected provider 'aws', got '%s'", retrieved.Provider)
	}
	if retrieved.Service != "ec2" {
		t.Errorf("Expected service 'ec2', got '%s'", retrieved.Service)
	}
	if retrieved.Price != 0.0416 {
		t.Errorf("Expected price 0.0416, got %f", retrieved.Price)
	}
}

// TestInsertPricingEntryUpdate tests that inserting a duplicate entry updates it.
func TestInsertPricingEntryUpdate(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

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

	// Insert same entry with different price.
	entry2 := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0500,
		Unit:     "per hour",
	}

	time.Sleep(10 * time.Millisecond) // Ensure updated_at is different
	err = db.InsertPricingEntry(entry2)
	if err != nil {
		t.Fatalf("Failed to update pricing entry: %v", err)
	}

	// Verify entry was updated.
	retrieved, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	if retrieved.Price != 0.0500 {
		t.Errorf("Expected updated price 0.0500, got %f", retrieved.Price)
	}
}

// TestGetPricingEntryNotFound tests getting a non-existent entry.
func TestGetPricingEntryNotFound(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entry, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	if entry != nil {
		t.Errorf("Expected nil for non-existent entry, got %+v", entry)
	}
}

// TestUpdatePricingEntry tests updating an existing entry.
func TestUpdatePricingEntry(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entry := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	err = db.InsertPricingEntry(entry)
	if err != nil {
		t.Fatalf("Failed to insert pricing entry: %v", err)
	}

	// Update the entry.
	entry.Amount = 0.0500
	err = db.UpdatePricingEntry(entry)
	if err != nil {
		t.Fatalf("Failed to update pricing entry: %v", err)
	}

	// Verify update.
	retrieved, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	if retrieved.Price != 0.0500 {
		t.Errorf("Expected updated price 0.0500, got %f", retrieved.Price)
	}
}

// TestUpdatePricingEntryNotFound tests updating a non-existent entry.
func TestUpdatePricingEntryNotFound(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entry := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	err = db.UpdatePricingEntry(entry)
	if err == nil {
		t.Error("Expected error when updating non-existent entry, got nil")
	}
}

// TestDeletePricingEntry tests deleting an entry.
func TestDeletePricingEntry(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entry := pricing.Price{
		Provider: "aws",
		Service:  "ec2",
		SKU:      "t3.medium",
		Region:   "us-east-1",
		Amount:   0.0416,
		Unit:     "per hour",
	}

	err = db.InsertPricingEntry(entry)
	if err != nil {
		t.Fatalf("Failed to insert pricing entry: %v", err)
	}

	// Delete the entry.
	err = db.DeletePricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to delete pricing entry: %v", err)
	}

	// Verify deletion.
	retrieved, err := db.GetPricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to get pricing entry: %v", err)
	}

	if retrieved != nil {
		t.Errorf("Expected entry to be deleted, got %+v", retrieved)
	}
}

// TestDeletePricingEntryNotFound tests deleting a non-existent entry.
func TestDeletePricingEntryNotFound(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	err = db.DeletePricingEntry("aws", "ec2", "t3.medium", "us-east-1")
	if err == nil {
		t.Error("Expected error when deleting non-existent entry, got nil")
	}
}

// TestInsertPricingEntriesBatch tests batch insertion.
func TestInsertPricingEntriesBatch(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entries := []pricing.Price{
		{Provider: "aws", Service: "ec2", SKU: "t3.small", Region: "us-east-1", Amount: 0.0208, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.medium", Region: "us-east-1", Amount: 0.0416, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.large", Region: "us-east-1", Amount: 0.0832, Unit: "per hour"},
		{Provider: "aws", Service: "s3", SKU: "standard", Region: "us-east-1", Amount: 0.023, Unit: "per GB"},
	}

	err = db.InsertPricingEntriesBatch(entries)
	if err != nil {
		t.Fatalf("Failed to insert pricing entries batch: %v", err)
	}

	// Verify all entries were inserted.
	count, err := db.CountPricingEntries("", "", "", "")
	if err != nil {
		t.Fatalf("Failed to count pricing entries: %v", err)
	}

	if count != 4 {
		t.Errorf("Expected 4 entries, got %d", count)
	}
}

// TestInsertPricingEntriesBatchEmpty tests batch insertion with empty slice.
func TestInsertPricingEntriesBatchEmpty(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	err = db.InsertPricingEntriesBatch([]pricing.Price{})
	if err != nil {
		t.Fatalf("Failed to insert empty batch: %v", err)
	}
}

// TestListPricingEntries tests listing entries with filters.
func TestListPricingEntries(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entries := []pricing.Price{
		{Provider: "aws", Service: "ec2", SKU: "t3.small", Region: "us-east-1", Amount: 0.0208, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.medium", Region: "us-east-1", Amount: 0.0416, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.large", Region: "us-west-2", Amount: 0.0832, Unit: "per hour"},
		{Provider: "aws", Service: "s3", SKU: "standard", Region: "us-east-1", Amount: 0.023, Unit: "per GB"},
	}

	err = db.InsertPricingEntriesBatch(entries)
	if err != nil {
		t.Fatalf("Failed to insert pricing entries batch: %v", err)
	}

	// Test listing all entries.
	all, err := db.ListPricingEntries("", "", "", "")
	if err != nil {
		t.Fatalf("Failed to list pricing entries: %v", err)
	}
	if len(all) != 4 {
		t.Errorf("Expected 4 entries, got %d", len(all))
	}

	// Test filtering by provider.
	awsEntries, err := db.ListPricingEntries("aws", "", "", "")
	if err != nil {
		t.Fatalf("Failed to list pricing entries: %v", err)
	}
	if len(awsEntries) != 4 {
		t.Errorf("Expected 4 AWS entries, got %d", len(awsEntries))
	}

	// Test filtering by service.
	ec2Entries, err := db.ListPricingEntries("aws", "ec2", "", "")
	if err != nil {
		t.Fatalf("Failed to list pricing entries: %v", err)
	}
	if len(ec2Entries) != 3 {
		t.Errorf("Expected 3 EC2 entries, got %d", len(ec2Entries))
	}

	// Test filtering by region.
	usEast1Entries, err := db.ListPricingEntries("", "", "", "us-east-1")
	if err != nil {
		t.Fatalf("Failed to list pricing entries: %v", err)
	}
	if len(usEast1Entries) != 3 {
		t.Errorf("Expected 3 us-east-1 entries, got %d", len(usEast1Entries))
	}
}

// TestCountPricingEntries tests counting entries with filters.
func TestCountPricingEntries(t *testing.T) {
	db, err := cache.NewDB(cache.Config{DBPath: ":memory:"})
	if err != nil {
		t.Fatalf("Failed to create database: %v", err)
	}
	defer db.Close()

	entries := []pricing.Price{
		{Provider: "aws", Service: "ec2", SKU: "t3.small", Region: "us-east-1", Amount: 0.0208, Unit: "per hour"},
		{Provider: "aws", Service: "ec2", SKU: "t3.medium", Region: "us-east-1", Amount: 0.0416, Unit: "per hour"},
		{Provider: "aws", Service: "s3", SKU: "standard", Region: "us-east-1", Amount: 0.023, Unit: "per GB"},
	}

	err = db.InsertPricingEntriesBatch(entries)
	if err != nil {
		t.Fatalf("Failed to insert pricing entries batch: %v", err)
	}

	// Test counting all entries.
	count, err := db.CountPricingEntries("", "", "", "")
	if err != nil {
		t.Fatalf("Failed to count pricing entries: %v", err)
	}
	if count != 3 {
		t.Errorf("Expected 3 entries, got %d", count)
	}

	// Test counting by service.
	ec2Count, err := db.CountPricingEntries("aws", "ec2", "", "")
	if err != nil {
		t.Fatalf("Failed to count pricing entries: %v", err)
	}
	if ec2Count != 2 {
		t.Errorf("Expected 2 EC2 entries, got %d", ec2Count)
	}
}
