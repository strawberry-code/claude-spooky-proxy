package calibration

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Store persists calibrated limits to a JSON file alongside Claude Code's data.
type Store struct {
	path string
}

// NewStore creates a store writing to claudeDir/spooky-proxy-limits.json.
func NewStore(claudeDir string) *Store {
	return &Store{path: filepath.Join(claudeDir, "spooky-proxy-limits.json")}
}

// Load reads limits from disk.
// Returns zero-value Limits with default BudgetPct if the file does not exist yet.
func (s *Store) Load() (*Limits, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return &Limits{BudgetPct: DefaultBudgetPct}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read limits: %w", err)
	}

	var l Limits
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("parse limits: %w", err)
	}
	if l.BudgetPct == 0 {
		l.BudgetPct = DefaultBudgetPct
	}
	return &l, nil
}

// Save persists limits to disk, creating parent directories as needed.
func (s *Store) Save(l *Limits) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

// Path returns the filesystem path of the limits file (useful for logging).
func (s *Store) Path() string {
	return s.path
}
