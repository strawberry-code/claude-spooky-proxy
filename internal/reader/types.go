package reader

import "time"

// TokenCounts holds aggregated token usage across a time window.
// TotalTokens = InputTokens + OutputTokens + CacheCreation + CacheRead.
type TokenCounts struct {
	InputTokens   int64 `json:"input_tokens"`
	OutputTokens  int64 `json:"output_tokens"`
	CacheCreation int64 `json:"cache_creation_tokens"`
	CacheRead     int64 `json:"cache_read_tokens"`
	TotalTokens   int64 `json:"total_tokens"`
}

// StatsSnapshot mirrors the 3 rolling windows shown by Claude Code /usage.
// All windows are time-based and aggregate ALL conversations on this machine:
//
//   - CurrentSession  → rolling 24h  (mirrors Claude Code "Current session")
//   - ThisWeek        → rolling 7d, all models  (mirrors "Current week all models")
//   - ThisWeekSonnet  → rolling 7d, Sonnet only (mirrors "Current week Sonnet only")
//
// Agent note: Claude Code's windows are rolling, not calendar-aligned. Using rolling
// windows here avoids ISO week / daily midnight mismatches.
type StatsSnapshot struct {
	MachineName    string      `json:"machine_name"`
	Today          TokenCounts `json:"today"`
	ThisWeek       TokenCounts `json:"this_week"`
	ThisWeekSonnet TokenCounts `json:"this_week_sonnet"`
	CurrentSession TokenCounts `json:"current_session"`
	AllTime        TokenCounts `json:"all_time"`
	ComputedAt     time.Time   `json:"computed_at"`
}

// jsonlRecord maps to an assistant entry in ~/.claude/projects/**/*.jsonl.
// Only "assistant" type records carry usage; all others are silently skipped.
type jsonlRecord struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	SessionID string    `json:"sessionId"`
	Message   struct {
		Model string `json:"model"`
		Usage struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}
