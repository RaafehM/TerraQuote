package custom

import (
	"time"
)

// ScheduleEvaluator evaluates time-based pricing schedules.
type ScheduleEvaluator struct{}

// NewScheduleEvaluator creates a new schedule evaluator.
func NewScheduleEvaluator() *ScheduleEvaluator {
	return &ScheduleEvaluator{}
}

// EvaluateSchedule evaluates a pricing schedule and returns the applicable price
// for the given date. If no schedule entry matches, returns false.
//
// The schedule entries are evaluated in order, and the first matching entry is used.
// If multiple entries match, the first one takes precedence.
func (e *ScheduleEvaluator) EvaluateSchedule(schedule []PricingScheduleEntry, date time.Time) (float64, bool) {
	if len(schedule) == 0 {
		return 0, false
	}

	for _, entry := range schedule {
		if e.matches(entry, date) {
			return entry.Price, true
		}
	}

	return 0, false
}

// matches checks if a schedule entry matches the given date.
func (e *ScheduleEvaluator) matches(entry PricingScheduleEntry, date time.Time) bool {
	// Check if date is after or equal to start
	if date.Before(entry.Start) {
		return false
	}

	// If no end date, entry applies indefinitely from start
	if entry.End == nil {
		return true
	}

	// Check if date is before or equal to end
	return !date.After(*entry.End)
}

// GetCurrentPrice evaluates a pricing schedule for the current date.
func (e *ScheduleEvaluator) GetCurrentPrice(schedule []PricingScheduleEntry) (float64, bool) {
	return e.EvaluateSchedule(schedule, time.Now())
}
