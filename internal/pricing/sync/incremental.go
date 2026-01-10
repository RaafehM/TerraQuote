// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"context"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// IncrementalSync performs an incremental sync by only fetching pricing data
// that has changed since the last sync.
type IncrementalSync struct {
	db *cache.DB
}

// NewIncrementalSync creates a new incremental sync instance.
func NewIncrementalSync(db *cache.DB) *IncrementalSync {
	return &IncrementalSync{
		db: db,
	}
}

// SyncConfig holds configuration for incremental sync.
type IncrementalSyncConfig struct {
	// Provider is the cloud provider to sync.
	Provider pricing.Provider

	// Since is the timestamp to compare against.
	// Only entries updated after this time will be fetched.
	// If zero, uses the last sync time from version tracking.
	Since time.Time

	// ForceFullSync forces a full sync even if incremental data is available.
	ForceFullSync bool
}

// GetLastSyncTime retrieves the timestamp of the last successful sync for a provider.
func (is *IncrementalSync) GetLastSyncTime(ctx context.Context, provider pricing.Provider) (time.Time, error) {
	version, err := is.db.GetLatestVersion(string(provider))
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get latest version: %w", err)
	}
	if version == nil {
		// No previous version found - return zero time
		return time.Time{}, nil
	}

	// Convert synced_at (milliseconds) to time.Time
	syncTime := time.Unix(0, int64(version.SyncedAt)*int64(time.Millisecond))
	return syncTime, nil
}

// ShouldPerformIncrementalSync determines if incremental sync should be performed.
// Returns true if incremental sync is possible and should be used.
func (is *IncrementalSync) ShouldPerformIncrementalSync(ctx context.Context, config IncrementalSyncConfig) (bool, time.Time, error) {
	if config.ForceFullSync {
		return false, time.Time{}, nil
	}

	lastSyncTime, err := is.GetLastSyncTime(ctx, config.Provider)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("failed to get last sync time: %w", err)
	}

	// If no previous sync, must do full sync
	if lastSyncTime.IsZero() {
		return false, time.Time{}, nil
	}

	// Use provided Since time if available, otherwise use last sync time
	sinceTime := config.Since
	if sinceTime.IsZero() {
		sinceTime = lastSyncTime
	}

	// Check if enough time has passed since last sync
	// For now, we'll do incremental if last sync was less than 24 hours ago
	// This is a simple heuristic - can be made configurable
	timeSinceLastSync := time.Since(lastSyncTime)
	if timeSinceLastSync > 24*time.Hour {
		// Too much time has passed, do full sync
		return false, time.Time{}, nil
	}

	return true, sinceTime, nil
}

// DetectChangedEntries identifies pricing entries that may have changed.
// This is a placeholder for future implementation where we can compare
// cached entries with API responses to detect changes.
func (is *IncrementalSync) DetectChangedEntries(ctx context.Context, provider pricing.Provider, since time.Time) ([]string, error) {
	// For now, we return all entries for the provider
	// In a full implementation, this would:
	// 1. Query the cache for entries updated after 'since'
	// 2. Compare with API responses
	// 3. Return list of SKUs/entries that have changed

	// Get entries for the provider
	entries, err := is.db.ListPricingEntries(string(provider), "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to list entries: %w", err)
	}

	// Extract unique identifiers (provider:service:sku:region)
	changedIDs := make([]string, 0, len(entries))
	seen := make(map[string]bool)
	for _, entry := range entries {
		id := fmt.Sprintf("%s:%s:%s:%s", entry.Provider, entry.Service, entry.SKU, entry.Region)
		if !seen[id] {
			changedIDs = append(changedIDs, id)
			seen[id] = true
		}
	}

	return changedIDs, nil
}

// RecordSyncCompletion records the completion of a sync operation.
func (is *IncrementalSync) RecordSyncCompletion(ctx context.Context, provider pricing.Provider, entryCount int) error {
	version := fmt.Sprintf("%d", time.Now().UnixNano()/int64(time.Millisecond))
	err := is.db.CreateVersion(version, string(provider), entryCount)
	return err
}

// GetSyncStatistics returns statistics about sync operations.
type SyncStatistics struct {
	Provider         pricing.Provider
	LastSyncTime     time.Time
	LastSyncVersion  string
	TotalEntries     int
	EntriesSinceSync int
}

// GetSyncStatistics returns statistics for a provider's sync operations.
func (is *IncrementalSync) GetSyncStatistics(ctx context.Context, provider pricing.Provider) (*SyncStatistics, error) {
	version, err := is.db.GetLatestVersion(string(provider))
	if err != nil {
		return nil, fmt.Errorf("failed to get latest version: %w", err)
	}
	if version == nil {
		// No version found - return empty statistics
		return &SyncStatistics{
			Provider: provider,
		}, nil
	}

	lastSyncTime := time.Unix(0, int64(version.SyncedAt)*int64(time.Millisecond))

	// Count total entries for this provider
	totalEntries, err := is.db.CountPricingEntries(string(provider), "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to count entries: %w", err)
	}

	stats := &SyncStatistics{
		Provider:        provider,
		LastSyncTime:    lastSyncTime,
		LastSyncVersion: version.Version,
		TotalEntries:    totalEntries,
		// EntriesSinceSync would require comparing timestamps
		// For now, we'll leave it as 0
		EntriesSinceSync: 0,
	}

	return stats, nil
}
