.PHONY: help build build-all build-linux build-darwin run test clean lint fmt vet install-darwin install-linux uninstall validate-loc

BINARY_NAME=claude-spooky-proxy
VERSION?=0.3.0
BUILD_DIR=builds
LDFLAGS=-ldflags="-X main.version=$(VERSION)"

# Detect native OS/arch
UNAME_S:=$(shell uname -s)
UNAME_M:=$(shell uname -m)
ifeq ($(UNAME_S),Linux)
  NATIVE_OS=linux
  NATIVE_ARCH=$(if $(filter x86_64,$(UNAME_M)),amd64,arm64)
else ifeq ($(UNAME_S),Darwin)
  NATIVE_OS=darwin
  NATIVE_ARCH=$(if $(filter arm64,$(UNAME_M)),arm64,amd64)
else
  NATIVE_OS=unknown
  NATIVE_ARCH=unknown
endif

NATIVE_BINARY=$(BUILD_DIR)/$(BINARY_NAME)-$(NATIVE_OS)-$(NATIVE_ARCH)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-25s\033[0m %s\n", $$1, $$2}'

# ── Build ─────────────────────────────────────────────────────────────────────

build: $(NATIVE_BINARY) ## Build native binary for current OS/arch

build-all: build-linux build-darwin ## Build all platforms

build-linux: $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ## Build Linux amd64

build-darwin: $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ## Build macOS arm64 + amd64

$(BUILD_DIR)/$(BINARY_NAME)-%-amd64:
	@mkdir -p $(BUILD_DIR)
	GOOS=$* GOARCH=amd64 go build $(LDFLAGS) -o $@ ./cmd/main.go

$(BUILD_DIR)/$(BINARY_NAME)-%-arm64:
	@mkdir -p $(BUILD_DIR)
	GOOS=$* GOARCH=arm64 go build $(LDFLAGS) -o $@ ./cmd/main.go

# ── Development ───────────────────────────────────────────────────────────────

run: ## Run locally — always recompiles (set MACHINE_NAME env to label this machine)
	@PROXY_PORT=$${PROXY_PORT:-8990} \
	 MACHINE_NAME=$${MACHINE_NAME:-$(shell hostname)} \
	 UPSTREAM_URL=$${UPSTREAM_URL:-https://api.anthropic.com} \
	 go run ./cmd/main.go

# ── Quality ───────────────────────────────────────────────────────────────────

test: ## Run tests
	@go test -v -race -timeout 30s ./...

fmt: ## Format code
	@go fmt ./...

vet: ## Run go vet
	@go vet ./...

lint: ## Run golangci-lint (must be installed)
	@golangci-lint run ./... || echo "Install: https://golangci-lint.run"

validate-loc: ## Verify all Go files are ≤100 LOC
	@violations=0; \
	for f in $$(find ./cmd ./internal -name "*.go"); do \
		lines=$$(wc -l < $$f); \
		if [ $$lines -gt 100 ]; then \
			echo "  FAIL $$f — $$lines LOC"; \
			violations=$$((violations + 1)); \
		fi; \
	done; \
	[ $$violations -eq 0 ] && echo "All files ≤100 LOC" || exit 1

ci: fmt vet test validate-loc ## Run CI checks

# ── Install ───────────────────────────────────────────────────────────────────

install-darwin: $(BUILD_DIR)/$(BINARY_NAME)-darwin-$(NATIVE_ARCH) ## Install on macOS as LaunchAgent
	@mkdir -p ~/Library/Logs/claude-spooky-proxy \
	           ~/Library/Application\ Support/claude-spooky-proxy
	@cp $< /usr/local/bin/$(BINARY_NAME)
	@chmod 755 /usr/local/bin/$(BINARY_NAME)
	@sed "s|USERNAME|$$USER|g" deploy/launchd/com.claudeproxy.spooky.plist \
		> ~/Library/LaunchAgents/com.claudeproxy.spooky.plist
	@echo "Installed. Edit ~/Library/LaunchAgents/com.claudeproxy.spooky.plist with your MACHINE_NAME."
	@echo "Load with: launchctl load ~/Library/LaunchAgents/com.claudeproxy.spooky.plist"

install-linux: $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ## Install on Linux as systemd service
	@sudo mkdir -p /etc/claude-spooky-proxy /var/log/claude-spooky-proxy /var/lib/claude-spooky-proxy
	@sudo cp $< /usr/local/bin/$(BINARY_NAME)
	@sudo chmod 755 /usr/local/bin/$(BINARY_NAME)
	@[ -f /etc/claude-spooky-proxy/config.env ] || \
		sudo cp deploy/config.env.example /etc/claude-spooky-proxy/config.env
	@sudo cp deploy/systemd/claude-spooky-proxy.service /etc/systemd/system/
	@sudo systemctl daemon-reload && sudo systemctl enable claude-spooky-proxy
	@echo "Installed. Next steps:"
	@echo "  1. sudo nano /etc/systemd/system/claude-spooky-proxy.service  → set User=yourusername"
	@echo "  2. sudo nano /etc/claude-spooky-proxy/config.env              → set MACHINE_NAME and CLAUDE_CONFIG_DIR"
	@echo "  3. sudo systemctl start claude-spooky-proxy"

uninstall: ## Remove service (detects OS)
	@if [ "$(UNAME_S)" = "Darwin" ]; then \
		launchctl unload ~/Library/LaunchAgents/com.claudeproxy.spooky.plist 2>/dev/null || true; \
		rm -f ~/Library/LaunchAgents/com.claudeproxy.spooky.plist /usr/local/bin/$(BINARY_NAME); \
	else \
		sudo systemctl stop $(BINARY_NAME) 2>/dev/null || true; \
		sudo systemctl disable $(BINARY_NAME) 2>/dev/null || true; \
		sudo rm -f /etc/systemd/system/claude-spooky-proxy.service /usr/local/bin/$(BINARY_NAME); \
		sudo systemctl daemon-reload; \
	fi
	@echo "Uninstalled."

# ── Cleanup ───────────────────────────────────────────────────────────────────

clean: ## Remove build artifacts
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	@go clean ./...

.DEFAULT_GOAL := help
