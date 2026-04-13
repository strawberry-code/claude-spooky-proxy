package reader

import (
	"sync"
	"time"
)

const cacheTTL = time.Second

// scanCache provides a 1-second TTL cache for Scan results.
//
// Rationale: the budget check runs on every proxied /v1/* request. Claude Code
// often fires bursts of tool-use requests in rapid succession — without a cache,
// each one independently re-walks ~/.claude/projects/**/*.jsonl. A 1-second TTL
// collapses burst scans into a single filesystem walk at negligible staleness cost.
//
// The mutex serializes concurrent Scan calls: only one goroutine walks the
// filesystem at a time. Acceptable for a local single-user proxy.
type scanCache struct {
	mu     sync.Mutex
	result *StatsSnapshot
	expiry time.Time
}

// get returns the cached snapshot if still valid, nil otherwise.
// Must be called with mu held.
func (c *scanCache) get(now time.Time) *StatsSnapshot {
	if c.result != nil && now.Before(c.expiry) {
		return c.result
	}
	return nil
}

// set stores a snapshot in the cache.
// Must be called with mu held.
func (c *scanCache) set(s *StatsSnapshot, now time.Time) {
	c.result = s
	c.expiry = now.Add(cacheTTL)
}
