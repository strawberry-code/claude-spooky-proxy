package reader

import (
	"testing"
	"time"
)

var epoch = time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

func TestRollingWindow24h(t *testing.T) {
	got := rollingWindow24h(epoch)
	want := epoch.Add(-24 * time.Hour)
	if !got.Equal(want) {
		t.Errorf("rollingWindow24h: got %v, want %v", got, want)
	}
}

func TestRollingWindow7d(t *testing.T) {
	got := rollingWindow7d(epoch)
	want := epoch.Add(-7 * 24 * time.Hour)
	if !got.Equal(want) {
		t.Errorf("rollingWindow7d: got %v, want %v", got, want)
	}
}

func TestTruncateToDay(t *testing.T) {
	ts := time.Date(2026, 1, 15, 23, 59, 59, 999, time.UTC)
	got := truncateToDay(ts)
	want := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Errorf("truncateToDay: got %v, want %v", got, want)
	}
}

func TestAddTo(t *testing.T) {
	var c TokenCounts
	addTo(&c, 10, 20, 30, 40)
	if c.InputTokens != 10 || c.OutputTokens != 20 || c.CacheCreation != 30 || c.CacheRead != 40 {
		t.Errorf("addTo mismatch: %+v", c)
	}
	// accumulates
	addTo(&c, 1, 1, 1, 1)
	if c.InputTokens != 11 {
		t.Errorf("addTo did not accumulate: InputTokens = %d", c.InputTokens)
	}
}

func TestFinalize(t *testing.T) {
	c := TokenCounts{InputTokens: 10, OutputTokens: 20, CacheCreation: 30, CacheRead: 40}
	finalize(&c)
	if c.TotalTokens != 100 {
		t.Errorf("finalize: TotalTokens = %d, want 100", c.TotalTokens)
	}
}

func TestFinalizeZero(t *testing.T) {
	var c TokenCounts
	finalize(&c)
	if c.TotalTokens != 0 {
		t.Errorf("finalize on zero: TotalTokens = %d, want 0", c.TotalTokens)
	}
}
