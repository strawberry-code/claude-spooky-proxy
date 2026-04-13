package main

import (
	"fmt"
	"os"
	"time"

	"github.com/ccavo001/claude-spooky-proxy/internal/calibration"
	"github.com/ccavo001/claude-spooky-proxy/internal/config"
	"github.com/ccavo001/claude-spooky-proxy/internal/proxy"
	"github.com/ccavo001/claude-spooky-proxy/internal/reader"
	"github.com/ccavo001/claude-spooky-proxy/internal/server"
)

const version = "0.3.0"

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("claude-spooky-proxy v%s  machine=%s  port=%s\n", version, cfg.MachineName, cfg.ProxyPort)

	scanner := reader.NewScanner(cfg.ClaudeConfigDir)
	limitsStore := calibration.NewStore(cfg.ClaudeConfigDir)

	// Warn if calibration is stale — limits drift as Anthropic adjusts quotas.
	if l, err := limitsStore.Load(); err == nil && l.IsCalibrated() {
		if age := time.Since(l.CalibratedAt); age > 7*24*time.Hour {
			fmt.Fprintf(os.Stderr, "warning: limits calibrated %d days ago — consider recalibrating\n",
				int(age.Hours()/24))
		}
	}

	bp, err := proxy.New(cfg.UpstreamURL, cfg.AnthropicAPIKey, cfg.MachineName, scanner, limitsStore)
	if err != nil {
		fmt.Fprintf(os.Stderr, "proxy: %v\n", err)
		os.Exit(1)
	}

	srv := server.New(cfg.ProxyPort, cfg.MachineName, scanner, limitsStore, bp)
	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "server: %v\n", err)
		os.Exit(1)
	}
}
