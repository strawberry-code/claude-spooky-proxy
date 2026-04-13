package handler

import (
	_ "embed"
	"net/http"
)

//go:embed ui.html
var uiHTML []byte

// UI serves the dashboard HTML page. Returns 404 for any path other than "/".
func UI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(uiHTML) //nolint:errcheck
}
