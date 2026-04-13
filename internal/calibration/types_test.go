package calibration

import (
	"testing"
	"time"
)

func TestThreshold(t *testing.T) {
	tests := []struct {
		name      string
		budgetPct int
		limit     int64
		want      int64
	}{
		{"zero limit → no enforcement", 50, 0, 0},
		{"50% of 1M", 50, 1_000_000, 500_000},
		{"50% rounds down on odd", 50, 1_000_001, 500_000},
		{"100% budget → full limit", 100, 1_000_000, 1_000_000},
		{"75% of 2M", 75, 2_000_000, 1_500_000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := &Limits{BudgetPct: tc.budgetPct}
			if got := l.Threshold(tc.limit); got != tc.want {
				t.Errorf("Threshold(%d) = %d, want %d", tc.limit, got, tc.want)
			}
		})
	}
}

func TestIsCalibrated(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name   string
		limits Limits
		want   bool
	}{
		{"all zero → not calibrated", Limits{CalibratedAt: now}, false},
		{"weekly_all set", Limits{WeeklyAll: 1, CalibratedAt: now}, true},
		{"weekly_sonnet set", Limits{WeeklySonnet: 1, CalibratedAt: now}, true},
		{"session set", Limits{Session: 1, CalibratedAt: now}, true},
		{"all fields set", Limits{WeeklyAll: 1, WeeklySonnet: 1, Session: 1}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.limits.IsCalibrated(); got != tc.want {
				t.Errorf("IsCalibrated() = %v, want %v", got, tc.want)
			}
		})
	}
}
