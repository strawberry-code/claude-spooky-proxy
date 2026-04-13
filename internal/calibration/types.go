package calibration

import "time"

const DefaultBudgetPct = 50

// Limits holds the inferred absolute token limits for each Claude Max rolling window.
// Derived by calibrating against /usage percentage output from Claude Code.
//
// Budget enforcement: requests are blocked when usage reaches BudgetPct% of each limit.
// Agent note: limits drift over time as Anthropic adjusts quotas — recalibrate periodically.
type Limits struct {
	WeeklyAll    int64     `json:"weekly_all"`    // all-models combined weekly limit
	WeeklySonnet int64     `json:"weekly_sonnet"` // Sonnet-only weekly limit
	Session      int64     `json:"session"`       // per-session limit
	BudgetPct    int       `json:"budget_pct"`    // enforce at this % (default 50)
	CalibratedAt time.Time `json:"calibrated_at"`
}

// Threshold returns the absolute token count at which budget enforcement triggers.
// Returns 0 if the limit is uncalibrated (zero), meaning no enforcement.
func (l *Limits) Threshold(limit int64) int64 {
	if limit == 0 {
		return 0
	}
	return limit * int64(l.BudgetPct) / 100
}

// IsCalibrated returns true if at least one limit has been set.
func (l *Limits) IsCalibrated() bool {
	return l.WeeklyAll > 0 || l.WeeklySonnet > 0 || l.Session > 0
}
