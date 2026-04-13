package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func makeReq(params map[string]string) *http.Request {
	v := url.Values{}
	for k, val := range params {
		v.Set(k, val)
	}
	return &http.Request{URL: &url.URL{RawQuery: v.Encode()}}
}

func TestFloatParam(t *testing.T) {
	if v, err := floatParam(makeReq(map[string]string{"p": "75.5"}), "p"); err != nil || v != 75.5 {
		t.Errorf("got %v %v", v, err)
	}
	if v, err := floatParam(makeReq(nil), "p"); err != nil || v != 0 {
		t.Errorf("missing param: got %v %v", v, err)
	}
	if _, err := floatParam(makeReq(map[string]string{"p": "bad"}), "p"); err == nil {
		t.Error("expected error for non-numeric input")
	}
}

func TestInt64Param(t *testing.T) {
	if v, err := int64Param(makeReq(map[string]string{"n": "1000000"}), "n"); err != nil || v != 1_000_000 {
		t.Errorf("got %v %v", v, err)
	}
	if v, err := int64Param(makeReq(nil), "n"); err != nil || v != 0 {
		t.Errorf("missing param: got %v %v", v, err)
	}
	if _, err := int64Param(makeReq(map[string]string{"n": "3.14"}), "n"); err == nil {
		t.Error("expected error for float input")
	}
}

func TestPctParam(t *testing.T) {
	tests := []struct {
		val     string
		want    float64
		wantErr bool
	}{
		{"50", 50, false},
		{"1", 1, false},
		{"100", 100, false},
		{"101", 0, true},
		{"-1", 0, true},
		{"bad", 0, true},
	}
	for _, tc := range tests {
		got, err := pctParam(makeReq(map[string]string{"p": tc.val}), "p")
		if (err != nil) != tc.wantErr {
			t.Errorf("pctParam(%q): wantErr=%v, got %v", tc.val, tc.wantErr, err)
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("pctParam(%q): got %v, want %v", tc.val, got, tc.want)
		}
	}
	// missing param → 0, no error
	if v, err := pctParam(makeReq(nil), "p"); err != nil || v != 0 {
		t.Errorf("missing pct param: got %v %v", v, err)
	}
}

func TestInfer(t *testing.T) {
	tests := []struct{ tokens, want int64; pct float64 }{
		{500_000, 1_000_000, 50},
		{750_000, 1_000_000, 75},
		{0, 0, 50},
		{100, 0, 0},
	}
	for _, tc := range tests {
		if got := infer(tc.tokens, tc.pct); got != tc.want {
			t.Errorf("infer(%d, %g) = %d, want %d", tc.tokens, tc.pct, got, tc.want)
		}
	}
}

func TestWriteErr(t *testing.T) {
	rr := httptest.NewRecorder()
	writeErr(rr, `{"error":"oops"}`, http.StatusBadRequest)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", rr.Code, http.StatusBadRequest)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type: got %q, want application/json", ct)
	}
	if body := rr.Body.String(); body != `{"error":"oops"}` {
		t.Errorf("body: got %q", body)
	}
}
