// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"sync"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ProgressTracker tracks the progress of sync operations across multiple providers.
// It provides thread-safe access to progress information, allowing real-time monitoring.
// of sync operations running in parallel goroutines.
type ProgressTracker struct {
	// mu protects access to the providers map for thread-safe concurrent updates.
	mu sync.RWMutex

	// providers maps each provider to its progress information.
	providers map[pricing.Provider]*ProviderProgress
}

// ProviderProgress tracks progress for a single provider's sync operation.
// This provides detailed information about the sync status, timing, and results.
type ProviderProgress struct {
	// Provider is the cloud provider being synced.
	Provider pricing.Provider

	// Started indicates whether the sync has started.
	Started bool

	// Completed indicates whether the sync has finished (successfully or with error).
	Completed bool

	// StartTime is when the sync operation began.
	StartTime time.Time

	// EndTime is when the sync operation completed.
	// Zero if the sync is still in progress.
	EndTime time.Time

	// EntryCount is the number of pricing entries that were synced.
	EntryCount int

	// ServiceCount is the number of services that were synced.
	ServiceCount int

	// Error contains any error that occurred during the sync.
	// Nil if the sync completed successfully.
	Error error
}

// NewProgressTracker creates a new progress tracker.
// The tracker is initialized with an empty providers map, ready to track.
// progress for any number of providers.
func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{
		providers: make(map[pricing.Provider]*ProviderProgress),
	}
}

// StartProvider marks a provider sync as started.
// This should be called at the beginning of a sync operation to initialize.
// progress tracking for the provider. The start time is automatically recorded.
func (pt *ProgressTracker) StartProvider(provider pricing.Provider) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	pt.providers[provider] = &ProviderProgress{
		Provider:  provider,
		Started:   true,
		StartTime: time.Now(),
	}
}

// CompleteProvider marks a provider sync as completed.
// This should be called when a sync operation finishes (successfully or with error).
// The end time is automatically recorded. If the provider was never started,
// a progress entry is created with the current time as the start time.
func (pt *ProgressTracker) CompleteProvider(provider pricing.Provider) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	progress, ok := pt.providers[provider]
	if !ok {
		progress = &ProviderProgress{
			Provider:  provider,
			StartTime: time.Now(),
		}
		pt.providers[provider] = progress
	}

	progress.Completed = true
	progress.EndTime = time.Now()
}

// UpdateProviderProgress updates progress for a provider during an ongoing sync.
// This allows updating entry counts, service counts, and error status as the sync progresses.
// Useful for providing real-time feedback during long-running sync operations.
//
// If the provider doesn't have a progress entry yet, one is created automatically.
func (pt *ProgressTracker) UpdateProviderProgress(provider pricing.Provider, entryCount, serviceCount int, err error) {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	progress, ok := pt.providers[provider]
	if !ok {
		progress = &ProviderProgress{
			Provider:  provider,
			StartTime: time.Now(),
		}
		pt.providers[provider] = progress
	}

	progress.EntryCount = entryCount
	progress.ServiceCount = serviceCount
	progress.Error = err
}

// GetProviderProgress returns the progress for a specific provider.
// Returns nil if the provider has no progress information yet.
// The returned pointer is to the actual progress object, so modifications.
// should be done through the tracker's methods to maintain thread safety.
func (pt *ProgressTracker) GetProviderProgress(provider pricing.Provider) *ProviderProgress {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.providers[provider]
}

// GetAllProgress returns progress for all providers.
// This provides a snapshot of all provider sync operations at the current moment.
//
// The returned map contains copies of the progress objects to avoid race conditions.
// Modifications to the returned map will not affect the tracker's internal state.
func (pt *ProgressTracker) GetAllProgress() map[pricing.Provider]*ProviderProgress {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	// Create a copy of each progress object to avoid race conditions.
	// Callers can safely read from the returned map without worrying about.
	// concurrent modifications to the tracker's internal state.
	result := make(map[pricing.Provider]*ProviderProgress)
	for provider, progress := range pt.providers {
		result[provider] = &ProviderProgress{
			Provider:     progress.Provider,
			Started:      progress.Started,
			Completed:    progress.Completed,
			StartTime:    progress.StartTime,
			EndTime:      progress.EndTime,
			EntryCount:   progress.EntryCount,
			ServiceCount: progress.ServiceCount,
			Error:        progress.Error,
		}
	}

	return result
}

// GetTotalProgress returns the overall progress across all providers.
// This provides aggregate statistics useful for displaying overall sync status.
//
// Returns:
//   - totalProviders: Total number of providers being synced
//   - completedProviders: Number of providers that have completed (successfully or with error)
//   - totalEntries: Sum of all entries synced across all providers
func (pt *ProgressTracker) GetTotalProgress() (totalProviders, completedProviders, totalEntries int) {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	totalProviders = len(pt.providers)
	for _, progress := range pt.providers {
		if progress.Completed {
			completedProviders++
		}
		totalEntries += progress.EntryCount
	}

	return totalProviders, completedProviders, totalEntries
}

// GetDuration returns the duration for a provider sync.
// If the sync hasn't started, returns 0.
// If the sync is in progress (not completed), returns the duration from start to now.
// If the sync is completed, returns the duration from start to end time.
func (pp *ProviderProgress) GetDuration() time.Duration {
	if !pp.Started {
		return 0
	}

	endTime := pp.EndTime
	if endTime.IsZero() {
		endTime = time.Now()
	}

	return endTime.Sub(pp.StartTime)
}

// GetPercentage returns the completion percentage (0-100).
// Currently uses a simple heuristic:
//   - 0% if not started
//   - 50% if started but not completed (in progress)
//   - 100% if completed
//
// This can be enhanced in the future with more granular progress tracking.
// based on services processed, entries synced, etc.
func (pp *ProviderProgress) GetPercentage() float64 {
	if pp.Completed {
		return 100.0
	}
	if pp.Started {
		return 50.0 // In progress
	}
	return 0.0
}
