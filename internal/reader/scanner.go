package reader

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Scanner reads ~/.claude/projects/**/*.jsonl and aggregates token usage.
// Agent note: files are walked recursively — Claude Code may nest projects at any depth.
type Scanner struct {
	claudeDir string
	cache     scanCache
}

// NewScanner creates a scanner rooted at claudeDir (typically ~/.claude).
func NewScanner(claudeDir string) *Scanner {
	return &Scanner{claudeDir: claudeDir}
}

// Scan walks all JSONL files and returns a StatsSnapshot with all 3 rolling windows.
// All conversations on this machine within each window are aggregated.
// Errors on individual files are logged to stderr and skipped (fail-open).
func (s *Scanner) Scan(machineName string) (*StatsSnapshot, error) {
	s.cache.mu.Lock()
	defer s.cache.mu.Unlock()

	now := time.Now().UTC()
	if cached := s.cache.get(now); cached != nil {
		return cached, nil
	}

	snap := &StatsSnapshot{
		MachineName: machineName,
		ComputedAt:  now,
	}

	todayStart := truncateToDay(now)
	weekStart := rollingWindow7d(now)
	sessionStart := rollingWindow24h(now)

	projectsDir := filepath.Join(s.claudeDir, "projects")
	err := filepath.WalkDir(projectsDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil // skip unreadable entries
		}
		if d.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		if err := scanFile(path, todayStart, weekStart, sessionStart, snap); err != nil {
			fmt.Fprintf(os.Stderr, "reader: skip %s: %v\n", path, err)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", projectsDir, err)
	}

	finalize(&snap.Today)
	finalize(&snap.ThisWeek)
	finalize(&snap.ThisWeekSonnet)
	finalize(&snap.CurrentSession)
	finalize(&snap.AllTime)

	s.cache.set(snap, now)
	return snap, nil
}
