package custom

import (
	"testing"
	"time"
)

func TestScheduleEvaluator_EvaluateSchedule(t *testing.T) {
	evaluator := NewScheduleEvaluator()

	tests := []struct {
		name      string
		schedule  []PricingScheduleEntry
		date      time.Time
		wantPrice float64
		wantFound bool
	}{
		{
			name: "matches first entry",
			schedule: []PricingScheduleEntry{
				{
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					End:   timePtr(time.Date(2025, 6, 30, 23, 59, 59, 0, time.UTC)),
					Price: 0.008,
				},
				{
					Start: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
					Price: 0.0104,
				},
			},
			date:      time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			wantPrice: 0.008,
			wantFound: true,
		},
		{
			name: "matches second entry",
			schedule: []PricingScheduleEntry{
				{
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					End:   timePtr(time.Date(2025, 6, 30, 23, 59, 59, 0, time.UTC)),
					Price: 0.008,
				},
				{
					Start: time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
					Price: 0.0104,
				},
			},
			date:      time.Date(2025, 8, 15, 0, 0, 0, 0, time.UTC),
			wantPrice: 0.0104,
			wantFound: true,
		},
		{
			name: "no end date - matches indefinitely",
			schedule: []PricingScheduleEntry{
				{
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					Price: 0.008,
				},
			},
			date:      time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			wantPrice: 0.008,
			wantFound: true,
		},
		{
			name: "date before start - no match",
			schedule: []PricingScheduleEntry{
				{
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					Price: 0.008,
				},
			},
			date:      time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			wantPrice: 0,
			wantFound: false,
		},
		{
			name: "date after end - no match",
			schedule: []PricingScheduleEntry{
				{
					Start: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
					End:   timePtr(time.Date(2025, 6, 30, 23, 59, 59, 0, time.UTC)),
					Price: 0.008,
				},
			},
			date:      time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC),
			wantPrice: 0,
			wantFound: false,
		},
		{
			name:      "empty schedule",
			schedule:  []PricingScheduleEntry{},
			date:      time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC),
			wantPrice: 0,
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			price, found := evaluator.EvaluateSchedule(tt.schedule, tt.date)
			if found != tt.wantFound {
				t.Errorf("EvaluateSchedule() found = %v, want %v", found, tt.wantFound)
			}
			if found && price != tt.wantPrice {
				t.Errorf("EvaluateSchedule() price = %f, want %f", price, tt.wantPrice)
			}
		})
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}
