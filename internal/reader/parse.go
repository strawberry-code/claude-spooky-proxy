package reader

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"
)

// scanFile reads one JSONL file and accumulates usage into the appropriate rolling windows.
// All assistant records within each window are counted regardless of sessionId —
// this aggregates every conversation on this machine within the time window.
//
// Agent note: uses json.NewDecoder instead of bufio.Scanner to handle lines of arbitrary
// length. JSONL from Claude Code can exceed 1MB when contexts include large file contents
// or book-length documents (subagent sessions, long system prompts, etc.).
func scanFile(path string, todayStart, weekStart, sessionStart time.Time, snap *StatsSnapshot) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	for {
		var r jsonlRecord
		if err := dec.Decode(&r); err == io.EOF {
			break
		} else if err != nil {
			continue // malformed record — skip and keep reading
		}
		if r.Type != "assistant" {
			continue
		}

		u := r.Message.Usage
		isSonnet := strings.Contains(strings.ToLower(r.Message.Model), "sonnet")

		addTo(&snap.AllTime, u.InputTokens, u.OutputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens)

		if !r.Timestamp.Before(sessionStart) {
			addTo(&snap.CurrentSession, u.InputTokens, u.OutputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens)
		}
		if !r.Timestamp.Before(weekStart) {
			addTo(&snap.ThisWeek, u.InputTokens, u.OutputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens)
			if isSonnet {
				addTo(&snap.ThisWeekSonnet, u.InputTokens, u.OutputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens)
			}
		}
		if !r.Timestamp.Before(todayStart) {
			addTo(&snap.Today, u.InputTokens, u.OutputTokens, u.CacheCreationInputTokens, u.CacheReadInputTokens)
		}
	}
	return nil
}
