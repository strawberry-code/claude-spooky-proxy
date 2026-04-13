package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
)

// windowPct holds the usage percentage for each rolling window on this machine.
// Values are null (omitted) when limits have not been calibrated yet.
type windowPct struct {
	WeeklyAll    *float64 `json:"weekly_all,omitempty"`
	WeeklySonnet *float64 `json:"weekly_sonnet,omitempty"`
	Session      *float64 `json:"session,omitempty"`
}

// statsResponse combines live token usage, calibrated limits, and per-window percentages.
type statsResponse struct {
	Stats    *reader.StatsSnapshot `json:"stats"`
	Limits   *calibration.Limits   `json:"limits,omitempty"`
	UsagePct *windowPct            `json:"usage_pct,omitempty"`
}

// StatsHandler handles GET /stats — returns token usage + calibrated limits.
// Agent note: re-scans JSONL on every call — always fresh, no cache layer needed.
type StatsHandler struct {
	scanner     *reader.Scanner
	machineName string
	limitsStore *calibration.Store
}

// NewStatsHandler creates the stats handler.
func NewStatsHandler(scanner *reader.Scanner, machineName string, limitsStore *calibration.Store) *StatsHandler {
	return &StatsHandler{scanner: scanner, machineName: machineName, limitsStore: limitsStore}
}

func (h *StatsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	snap, err := h.scanner.Scan(h.machineName)
	if err != nil {
		writeErr(w, `{"error":"failed to read stats"}`, http.StatusInternalServerError)
		return
	}

	limits, _ := h.limitsStore.Load() // fail-open: if Load errors, limits is nil and IsCalibrated() won't fire

	resp := statsResponse{Stats: snap, Limits: limits}
	if limits != nil && limits.IsCalibrated() {
		resp.UsagePct = &windowPct{
			WeeklyAll:    pct(snap.ThisWeek.TotalTokens, limits.WeeklyAll),
			WeeklySonnet: pct(snap.ThisWeekSonnet.TotalTokens, limits.WeeklySonnet),
			Session:      pct(snap.CurrentSession.TotalTokens, limits.Session),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

// pct returns a pointer to the usage percentage, or nil if the limit is uncalibrated.
func pct(used, limit int64) *float64 {
	if limit == 0 {
		return nil
	}
	v := float64(used) / float64(limit) * 100
	return &v
}
