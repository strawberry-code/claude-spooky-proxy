package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
)

// CalibrateHandler handles POST /calibrate.
// Reads local JSONL counts, adds optional remote_* token params for joint two-machine
// calibration, then infers absolute subscription limits from /usage percentages.
// See README for full calibration flow and parameter reference.
type CalibrateHandler struct {
	scanner     *reader.Scanner
	machineName string
	store       *calibration.Store
}

// NewCalibrateHandler creates the calibration handler.
func NewCalibrateHandler(scanner *reader.Scanner, machineName string, store *calibration.Store) *CalibrateHandler {
	return &CalibrateHandler{scanner: scanner, machineName: machineName, store: store}
}

func (h *CalibrateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, `{"error":"use POST"}`, http.StatusMethodNotAllowed)
		return
	}

	weeklyPct, err := pctParam(r, "weekly_pct")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}
	sonnetPct, err := pctParam(r, "weekly_sonnet_pct")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}
	sessionPct, err := pctParam(r, "session_pct")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}

	remoteWeekly, err := int64Param(r, "remote_weekly")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}
	remoteSonnet, err := int64Param(r, "remote_sonnet")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}
	remoteSession, err := int64Param(r, "remote_session")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}

	snap, err := h.scanner.Scan(h.machineName)
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusInternalServerError)
		return
	}

	// Preserve the existing BudgetPct so that /calibrate doesn't silently
	// reset a threshold previously set via /budget.
	existing, _ := h.store.Load()
	budgetPct := calibration.DefaultBudgetPct
	if existing != nil && existing.BudgetPct > 0 {
		budgetPct = existing.BudgetPct
	}

	limits := &calibration.Limits{
		BudgetPct:    budgetPct,
		CalibratedAt: time.Now().UTC(),
	}
	if weeklyPct > 0 {
		limits.WeeklyAll = infer(snap.ThisWeek.TotalTokens+remoteWeekly, weeklyPct)
	}
	if sonnetPct > 0 {
		limits.WeeklySonnet = infer(snap.ThisWeekSonnet.TotalTokens+remoteSonnet, sonnetPct)
	}
	if sessionPct > 0 {
		limits.Session = infer(snap.CurrentSession.TotalTokens+remoteSession, sessionPct)
	}

	if err := h.store.Save(limits); err != nil {
		writeErr(w, jsonErr(err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(limits) //nolint:errcheck
}
