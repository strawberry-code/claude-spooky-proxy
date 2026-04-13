package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config holds all runtime configuration loaded from environment variables.
// Agent note: no required env vars for Claude Max users — all fields have safe defaults.
// ANTHROPIC_API_KEY is optional: if empty, the client's auth header passes through unchanged
// (needed for Claude Max where Claude Code manages OAuth tokens internally).
type Config struct {
	ClaudeConfigDir string // Path to ~/.claude on this machine
	MachineName     string // Identifier for this machine (e.g. "laptop", "desktop")
	ProxyPort       string // Port to listen on
	AnthropicAPIKey string // Optional: override auth header sent upstream
	UpstreamURL     string // Anthropic API base URL
}

// Load reads configuration from environment variables with safe defaults.
func Load() (*Config, error) {
	claudeDir, err := resolveClaudeDir()
	if err != nil {
		return nil, err
	}

	machineName := os.Getenv("MACHINE_NAME")
	if machineName == "" {
		if h, e := os.Hostname(); e == nil {
			machineName = h
		} else {
			machineName = "unknown"
		}
	}

	port := os.Getenv("PROXY_PORT")
	if port == "" {
		port = "8990"
	}

	upstreamURL := os.Getenv("UPSTREAM_URL")
	if upstreamURL == "" {
		upstreamURL = "https://api.anthropic.com"
	}

	return &Config{
		ClaudeConfigDir: claudeDir,
		MachineName:     machineName,
		ProxyPort:       port,
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
		UpstreamURL:     upstreamURL,
	}, nil
}

func resolveClaudeDir() (string, error) {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home dir: %w", err)
	}
	return filepath.Join(home, ".claude"), nil
}
