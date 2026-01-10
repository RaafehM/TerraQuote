// Package sync provides pricing data synchronization orchestration for terraquote.
package sync

import (
	"sync"
	"time"

	"github.com/raafeh/terraquote/internal/pricing"
)

// ProgressTracker tracks the progress of sync operations across multiple providers.
type ProgressTracker struct {
	mu        sync.RWMutex
	providers map[pricing.Provider]*ProviderProgress
}

// ProviderProgress tracks progress for a single provider.
type ProviderProgress struct {
	Provider    pricing.Provider
	Started     bool
	Completed   bool
	StartTime   time.Time
	EndTime     time.Time
	EntryCount  int
	ServiceCount int
	Error       error
}

// NewProgressTracker creates a new progress tracker.
func NewProgressTracker() *ProgressTracker {
	return &ProgressTracker{
		providers: make(map[pricing.Provider]*ProviderProgress),
	}
}

// StartProvider marks a provider sync as started.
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

// UpdateProviderProgress updates progress for a provider.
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
func (pt *ProgressTracker) GetProviderProgress(provider pricing.Provider) *ProviderProgress {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	return pt.providers[provider]
}

// GetAllProgress returns progress for all providers.
func (pt *ProgressTracker) GetAllProgress() map[pricing.Provider]*ProviderProgress {
	pt.mu.RLock()
	defer pt.mu.RUnlock()

	result := make(map[pricing.Provider]*ProviderProgress)
	for provider, progress := range pt.providers {
		// Create a copy to avoid race conditions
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
// For now, this is a simple binary: 0% if not completed, 100% if completed.
// Can be enhanced with more granular progress tracking in the future.
func (pp *ProviderProgress) GetPercentage() float64 {
	if pp.Completed {
		return 100.0
	}
	if pp.Started {
		return 50.0 // In progress
	}
	return 0.0
}
