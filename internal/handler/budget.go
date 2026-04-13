package handler

import (
	"net/http"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
)

// BudgetHandler handles POST /budget?pct=N — updates the budget threshold percentage.
type BudgetHandler struct {
	store *calibration.Store
}

// NewBudgetHandler creates a BudgetHandler.
func NewBudgetHandler(store *calibration.Store) *BudgetHandler {
	return &BudgetHandler{store: store}
}

func (h *BudgetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, `{"error":"use POST"}`, http.StatusMethodNotAllowed)
		return
	}

	pct, err := floatParam(r, "pct")
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusBadRequest)
		return
	}
	if pct < 1 || pct > 100 {
		writeErr(w, `{"error":"pct must be between 1 and 100"}`, http.StatusBadRequest)
		return
	}

	limits, err := h.store.Load()
	if err != nil {
		writeErr(w, jsonErr(err), http.StatusInternalServerError)
		return
	}
	limits.BudgetPct = int(pct)
	if err := h.store.Save(limits); err != nil {
		writeErr(w, jsonErr(err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"ok":true}`)) //nolint:errcheck
}
