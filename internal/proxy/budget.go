package proxy

import (
	"fmt"
	"os"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
)

// checkBudget returns an error if any of the 3 rolling windows exceeds the budget threshold.
// Fail-open: if limits are uncalibrated or scan fails, requests are always allowed.
//
// Windows checked (mirrors Claude Code /usage output):
//  1. Weekly all models   → snap.ThisWeek vs limits.WeeklyAll
//  2. Weekly Sonnet only  → snap.ThisWeekSonnet vs limits.WeeklySonnet
//  3. Current session     → snap.CurrentSession vs limits.Session
func checkBudget(scanner *reader.Scanner, machineName string, limitsStore *calibration.Store) error {
	limits, err := limitsStore.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "proxy: load limits failed (fail-open): %v\n", err)
		return nil
	}
	if !limits.IsCalibrated() {
		return nil // no calibration yet — allow all requests
	}

	snap, err := scanner.Scan(machineName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "proxy: scan failed (fail-open): %v\n", err)
		return nil
	}

	if t := limits.Threshold(limits.WeeklyAll); t > 0 && snap.ThisWeek.TotalTokens >= t {
		return fmt.Errorf("weekly limit reached: %d/%d tokens (%d%% budget)",
			snap.ThisWeek.TotalTokens, limits.WeeklyAll, limits.BudgetPct)
	}

	if t := limits.Threshold(limits.WeeklySonnet); t > 0 && snap.ThisWeekSonnet.TotalTokens >= t {
		return fmt.Errorf("weekly Sonnet limit reached: %d/%d tokens (%d%% budget)",
			snap.ThisWeekSonnet.TotalTokens, limits.WeeklySonnet, limits.BudgetPct)
	}

	if t := limits.Threshold(limits.Session); t > 0 && snap.CurrentSession.TotalTokens >= t {
		return fmt.Errorf("session limit reached: %d/%d tokens (%d%% budget)",
			snap.CurrentSession.TotalTokens, limits.Session, limits.BudgetPct)
	}

	return nil
}
