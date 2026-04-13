package reader

import "time"

// rollingWindow24h returns the start of a rolling 24h window ending at now.
// Mirrors Claude Code's "Current session" which resets daily (~1am local).
func rollingWindow24h(now time.Time) time.Time {
	return now.Add(-24 * time.Hour)
}

// rollingWindow7d returns the start of a rolling 7-day window ending at now.
// Mirrors Claude Code's "Current week" which is a rolling window, not an ISO calendar week.
func rollingWindow7d(now time.Time) time.Time {
	return now.Add(-7 * 24 * time.Hour)
}

// truncateToDay returns midnight UTC of t's calendar day (used for "today" stats only).
func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// addTo accumulates raw token counts into a TokenCounts bucket.
func addTo(c *TokenCounts, input, output, cacheCreate, cacheRead int64) {
	c.InputTokens += input
	c.OutputTokens += output
	c.CacheCreation += cacheCreate
	c.CacheRead += cacheRead
}

// finalize computes TotalTokens as the sum of all bucket fields.
func finalize(c *TokenCounts) {
	c.TotalTokens = c.InputTokens + c.OutputTokens + c.CacheCreation + c.CacheRead
}
