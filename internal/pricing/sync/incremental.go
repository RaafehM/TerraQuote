// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"context"
	"fmt"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
	"github.com/raafeh/terraquote/internal/pricing/cache"
)

// IncrementalSync performs an incremental sync by only fetching pricing data.
// that has changed since the last sync. This is more efficient than full syncs
// when pricing data hasn't changed significantly.
//
// The incremental sync uses a 24-hour threshold: if the last sync was more than
// 24 hours ago, a full sync is recommended instead. This heuristic balances
// efficiency with data freshness.
type IncrementalSync struct {
	// db is the database connection for retrieving sync history and version information.
	db *cache.DB
}

// NewIncrementalSync creates a new incremental sync instance.
// The database connection is used to retrieve last sync times and version information.
// to determine what data needs to be synced.
func NewIncrementalSync(db *cache.DB) *IncrementalSync {
	return &IncrementalSync{
		db: db,
	}
}

// IncrementalSyncConfig holds configuration for incremental sync operations.
type IncrementalSyncConfig struct {
	// Provider is the cloud provider to sync.
	Provider pricing.Provider

	// Since is the timestamp to compare against.
	// Only entries updated after this time will be fetched.
	// If zero, uses the last sync time from version tracking automatically.
	Since time.Time

	// ForceFullSync forces a full sync even if incremental data is available.
	// This is useful for ensuring complete data freshness or recovering from errors.
	ForceFullSync bool
}

// GetLastSyncTime retrieves the timestamp of the last successful sync for a provider.
// This is used to determine the starting point for incremental syncs.
//
// Returns the sync time from the most recent version record, or a zero time.
// if no previous sync exists for the provider.
func (is *IncrementalSync) GetLastSyncTime(ctx context.Context, provider pricing.Provider) (time.Time, error) {
	version, err := is.db.GetLatestVersion(string(provider))
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get latest version: %w", err)
	}
	if version == nil {
		// No previous version found - return zero time.
		return time.Time{}, nil
	}

	// Convert synced_at (stored as milliseconds) to time.Time.
	// The database stores timestamps in milliseconds for precision.
	syncTime := time.Unix(0, int64(version.SyncedAt)*int64(time.Millisecond))
	return syncTime, nil
}

// ShouldPerformIncrementalSync determines if incremental sync should be performed.
// This implements the logic for deciding between incremental and full syncs.
//
// Returns:
//   - bool: true if incremental sync should be performed, false if full sync is needed
//   - time.Time: the "since" timestamp to use for the incremental sync (zero if full sync)
//   - error: any error encountered during the check
//
// The decision is based on:
//  1. ForceFullSync flag (if true, always returns false)
//  2. Existence of previous sync (if none, full sync needed)
//  3. Time since last sync (if > 24 hours, full sync recommended)
func (is *IncrementalSync) ShouldPerformIncrementalSync(ctx context.Context, config IncrementalSyncConfig) (bool, time.Time, error) {
	if config.ForceFullSync {
		return false, time.Time{}, nil
	}

	lastSyncTime, err := is.GetLastSyncTime(ctx, config.Provider)
	if err != nil {
		return false, time.Time{}, fmt.Errorf("failed to get last sync time: %w", err)
	}

	// If no previous sync, must do full sync.
	if lastSyncTime.IsZero() {
		return false, time.Time{}, nil
	}

	// Use provided Since time if available, otherwise use last sync time.
	sinceTime := config.Since
	if sinceTime.IsZero() {
		sinceTime = lastSyncTime
	}

	// Check if enough time has passed since last sync.
	// We use a 24-hour threshold: if the last sync was more than 24 hours ago,
	// we recommend a full sync to ensure data freshness. This heuristic balances
	// efficiency (incremental syncs are faster) with data accuracy (full syncs
	// ensure we don't miss changes that occurred during a long gap).
	//
	// This threshold can be made configurable in the future if needed.
	timeSinceLastSync := time.Since(lastSyncTime)
	if timeSinceLastSync > 24*time.Hour {
		// Too much time has passed, recommend full sync for data freshness.
		return false, time.Time{}, nil
	}

	return true, sinceTime, nil
}

// DetectChangedEntries identifies pricing entries that may have changed.
// This is a placeholder for future implementation where we can compare.
// cached entries with API responses to detect changes more intelligently.
//
// Currently, this returns all entries for the provider. A full implementation would:
//  1. Query the cache for entries updated after 'since'
//  2. Compare cached entries with fresh API responses
//  3. Return a list of SKU/entry identifiers that have actually changed
//
// This would enable true incremental syncs that only fetch changed data,.
// rather than re-fetching all data and relying on upsert behavior.
func (is *IncrementalSync) DetectChangedEntries(ctx context.Context, provider pricing.Provider, since time.Time) ([]string, error) {
	// For now, we return all entries for the provider.
	// In a full implementation, this would:
	// 1. Query the cache for entries updated after 'since'
	// 2. Compare with API responses
	// 3. Return list of SKUs/entries that have changed

	// Get entries for the provider.
	entries, err := is.db.ListPricingEntries(string(provider), "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to list entries: %w", err)
	}

	// Extract unique identifiers in the format "provider:service:sku:region".
	// This creates a canonical identifier for each pricing entry that can be.
	// used to track changes across syncs.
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
// This creates a new version record in the database, marking when the sync occurred.
// and how many entries were processed. This version record is used by future
// incremental syncs to determine what has changed.
//
// The version identifier is automatically generated as a timestamp in milliseconds.
func (is *IncrementalSync) RecordSyncCompletion(ctx context.Context, provider pricing.Provider, entryCount int) error {
	version := fmt.Sprintf("%d", time.Now().UnixNano()/int64(time.Millisecond))
	err := is.db.CreateVersion(version, string(provider), entryCount)
	return err
}

// SyncStatistics provides statistics about sync operations for a provider.
// This is useful for monitoring sync health and understanding sync patterns.
type SyncStatistics struct {
	// Provider is the cloud provider these statistics apply to.
	Provider pricing.Provider

	// LastSyncTime is when the most recent sync completed.
	LastSyncTime time.Time

	// LastSyncVersion is the version identifier of the most recent sync.
	LastSyncVersion string

	// TotalEntries is the total number of pricing entries in the cache for this provider.
	TotalEntries int

	// EntriesSinceSync is the number of entries added or updated since the last sync.
	// Currently not implemented (always 0) - would require timestamp comparison.
	EntriesSinceSync int
}

// GetSyncStatistics returns statistics for a provider's sync operations.
// This aggregates information from version tracking and entry counts to provide.
// a comprehensive view of sync status and history.
//
// Returns an empty statistics struct (with zero LastSyncTime) if no syncs have.
// been performed for the provider yet.
func (is *IncrementalSync) GetSyncStatistics(ctx context.Context, provider pricing.Provider) (*SyncStatistics, error) {
	version, err := is.db.GetLatestVersion(string(provider))
	if err != nil {
		return nil, fmt.Errorf("failed to get latest version: %w", err)
	}
	if version == nil {
		// No version found - return empty statistics.
		return &SyncStatistics{
			Provider: provider,
		}, nil
	}

	lastSyncTime := time.Unix(0, int64(version.SyncedAt)*int64(time.Millisecond))

	// Count total entries for this provider.
	totalEntries, err := is.db.CountPricingEntries(string(provider), "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to count entries: %w", err)
	}

	stats := &SyncStatistics{
		Provider:        provider,
		LastSyncTime:    lastSyncTime,
		LastSyncVersion: version.Version,
		TotalEntries:    totalEntries,
		// EntriesSinceSync would require comparing entry timestamps with last sync time.
		// This is a future enhancement that would provide more granular change tracking.
		EntriesSinceSync: 0,
	}

	return stats, nil
}
