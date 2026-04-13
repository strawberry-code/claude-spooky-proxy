package proxy

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
)

// BudgetProxy wraps httputil.ReverseProxy with a 3-window token budget check.
// Budget limits are loaded from a calibration file on every request (cheap file read).
// Agent note: fail-open on any error — budget failure never blocks the user permanently.
type BudgetProxy struct {
	rp          *httputil.ReverseProxy
	scanner     *reader.Scanner
	machineName string
	limitsStore *calibration.Store
}

// New creates a BudgetProxy forwarding to upstreamURL.
// If apiKey is non-empty it replaces the client's Authorization header; otherwise the
// original header is passed through unchanged (correct for Claude Max OAuth users).
func New(upstreamURL, apiKey, machineName string, scanner *reader.Scanner, limitsStore *calibration.Store) (*BudgetProxy, error) {
	target, err := url.Parse(upstreamURL)
	if err != nil {
		return nil, fmt.Errorf("invalid upstream URL %q: %w", upstreamURL, err)
	}

	p := &BudgetProxy{
		scanner:     scanner,
		machineName: machineName,
		limitsStore: limitsStore,
	}

	rp := httputil.NewSingleHostReverseProxy(target)
	rp.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		req.Host = target.Host
		if apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+apiKey)
		}
	}
	p.rp = rp

	return p, nil
}

// ServeHTTP checks the 3-window budget then proxies the request.
func (p *BudgetProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := checkBudget(p.scanner, p.machineName, p.limitsStore); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]any{ //nolint:errcheck
			"type": "error",
			"error": map[string]any{
				"type":    "rate_limit_error",
				"message": err.Error(),
			},
		})
		return
	}
	p.rp.ServeHTTP(w, r)
}
