package sync

import (
	"context"
	"testing"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

func TestNewCoordinator_RequiresDB(t *testing.T) {
	_, err := NewCoordinator(Config{})
	if err == nil {
		t.Error("NewCoordinator() error = nil, want error for missing database")
	}
}

func TestNewCoordinator_WithDB(t *testing.T) {
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("cache.NewDB() error = %v", err)
	}
	defer db.Close()

	coordinator, err := NewCoordinator(Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("NewCoordinator() error = %v", err)
	}

	if coordinator == nil {
		t.Fatal("NewCoordinator() returned nil coordinator")
	}

	if coordinator.GetDB() != db {
		t.Error("GetDB() returned different database")
	}
}

func TestCoordinator_SyncProvider_NoClient(t *testing.T) {
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("cache.NewDB() error = %v", err)
	}
	defer db.Close()

	coordinator, err := NewCoordinator(Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("NewCoordinator() error = %v", err)
	}

	ctx := context.Background()
	result, err := coordinator.SyncProvider(ctx, pricing.ProviderAWS, "")
	if err == nil {
		t.Error("SyncProvider() error = nil, want error for unconfigured client")
	}

	if result.Success {
		t.Error("SyncProvider() result.Success = true, want false")
	}
}

func TestCoordinator_SyncAllProviders_NoProviders(t *testing.T) {
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("cache.NewDB() error = %v", err)
	}
	defer db.Close()

	coordinator, err := NewCoordinator(Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("NewCoordinator() error = %v", err)
	}

	ctx := context.Background()
	_, err = coordinator.SyncAllProviders(ctx, "")
	if err == nil {
		t.Error("SyncAllProviders() error = nil, want error for no providers configured")
	}
}

func TestCoordinator_GetProgress(t *testing.T) {
	db, err := cache.NewDB(cache.Config{})
	if err != nil {
		t.Fatalf("cache.NewDB() error = %v", err)
	}
	defer db.Close()

	coordinator, err := NewCoordinator(Config{
		DB: db,
	})
	if err != nil {
		t.Fatalf("NewCoordinator() error = %v", err)
	}

	progress := coordinator.GetProgress()
	if progress == nil {
		t.Error("GetProgress() returned nil")
	}

	// Test progress tracking.
	progress.StartProvider(pricing.ProviderAWS)
	providerProgress := progress.GetProviderProgress(pricing.ProviderAWS)
	if providerProgress == nil {
		t.Error("GetProviderProgress() returned nil")
	}
	if !providerProgress.Started {
		t.Error("ProviderProgress.Started = false, want true")
	}

	progress.CompleteProvider(pricing.ProviderAWS)
	providerProgress = progress.GetProviderProgress(pricing.ProviderAWS)
	if !providerProgress.Completed {
		t.Error("ProviderProgress.Completed = false, want true")
	}
}

func TestProgressTracker_GetTotalProgress(t *testing.T) {
	pt := NewProgressTracker()

	pt.StartProvider(pricing.ProviderAWS)
	pt.StartProvider(pricing.ProviderAzure)

	total, completed, entries := pt.GetTotalProgress()
	if total != 2 {
		t.Errorf("GetTotalProgress() total = %d, want 2", total)
	}
	if completed != 0 {
		t.Errorf("GetTotalProgress() completed = %d, want 0", completed)
	}

	pt.CompleteProvider(pricing.ProviderAWS)
	pt.UpdateProviderProgress(pricing.ProviderAWS, 100, 5, nil)

	total, completed, entries = pt.GetTotalProgress()
	if total != 2 {
		t.Errorf("GetTotalProgress() total = %d, want 2", total)
	}
	if completed != 1 {
		t.Errorf("GetTotalProgress() completed = %d, want 1", completed)
	}
	if entries != 100 {
		t.Errorf("GetTotalProgress() entries = %d, want 100", entries)
	}
}

func TestProviderProgress_GetDuration(t *testing.T) {
	pp := &ProviderProgress{
		Provider:  pricing.ProviderAWS,
		Started:   true,
		StartTime: time.Now().Add(-5 * time.Second),
		EndTime:   time.Now(),
	}

	duration := pp.GetDuration()
	if duration < 4*time.Second || duration > 6*time.Second {
		t.Errorf("GetDuration() = %v, want approximately 5s", duration)
	}
}

func TestProviderProgress_GetPercentage(t *testing.T) {
	tests := []struct {
		name     string
		progress *ProviderProgress
		want     float64
	}{
		{"Not started", &ProviderProgress{Started: false}, 0.0},
		{"In progress", &ProviderProgress{Started: true, Completed: false}, 50.0},
		{"Completed", &ProviderProgress{Started: true, Completed: true}, 100.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.progress.GetPercentage()
			if result != tt.want {
				t.Errorf("GetPercentage() = %v, want %v", result, tt.want)
			}
		})
	}
}

func TestProgressTracker_GetAllProgress(t *testing.T) {
	pt := NewProgressTracker()

	pt.StartProvider(pricing.ProviderAWS)
	pt.StartProvider(pricing.ProviderAzure)
	pt.CompleteProvider(pricing.ProviderAWS)

	allProgress := pt.GetAllProgress()
	if len(allProgress) != 2 {
		t.Errorf("GetAllProgress() returned %d providers, want 2", len(allProgress))
	}

	if !allProgress[pricing.ProviderAWS].Completed {
		t.Error("AWS provider should be completed")
	}
	if allProgress[pricing.ProviderAzure].Completed {
		t.Error("Azure provider should not be completed")
	}
}

func TestProgressTracker_UpdateProviderProgress(t *testing.T) {
	pt := NewProgressTracker()

	pt.UpdateProviderProgress(pricing.ProviderAWS, 100, 5, nil)

	progress := pt.GetProviderProgress(pricing.ProviderAWS)
	if progress == nil {
		t.Fatal("GetProviderProgress() returned nil")
	}
	if progress.EntryCount != 100 {
		t.Errorf("EntryCount = %d, want 100", progress.EntryCount)
	}
	if progress.ServiceCount != 5 {
		t.Errorf("ServiceCount = %d, want 5", progress.ServiceCount)
	}
}
