package handler

import (
	"fmt"
	"net/http"
	"strconv"
)

// floatParam reads a float64 query parameter; returns 0 if missing.
func floatParam(r *http.Request, key string) (float64, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number", key)
	}
	return n, nil
}

// int64Param reads an int64 query parameter; returns 0 if missing.
func int64Param(r *http.Request, key string) (int64, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return n, nil
}

// jsonErr wraps an error message as a JSON error string.
func jsonErr(err error) string {
	return fmt.Sprintf(`{"error":%q}`, err.Error())
}

// writeErr writes a JSON error response with the correct Content-Type.
// Use instead of http.Error, which incorrectly sets Content-Type: text/plain.
func writeErr(w http.ResponseWriter, body string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(body)) //nolint:errcheck
}

// pctParam reads a percentage query parameter and validates it is in [1, 100].
// A missing or empty parameter returns 0 (meaning "not provided") without error.
func pctParam(r *http.Request, key string) (float64, error) {
	v, err := floatParam(r, key)
	if err != nil {
		return 0, err
	}
	if v != 0 && (v < 1 || v > 100) {
		return 0, fmt.Errorf("%s must be between 1 and 100", key)
	}
	return v, nil
}

// infer computes the absolute subscription limit from observed tokens and usage percentage.
// Formula: limit = total_tokens / (pct / 100)
func infer(totalTokens int64, pct float64) int64 {
	if pct <= 0 {
		return 0
	}
	return int64(float64(totalTokens) / pct * 100)
}
