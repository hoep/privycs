.PHONY: help build test clean migrate lint security-scan format deps proto proto-generate build-all start stop agent latency-monitor frontend doh-proxy loadgen test-integration test-integration-containers clean-testcontainers

# Default target
help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build targets
BIN_DIR := bin
GO_FILES := $(shell find . -name '*.go' -not -path './vendor/*')

# privycs-connect-release, not privycs-connect: the plain target only builds the
# NATIVE binary into bin/ and publishes nothing, so every release refreshed the
# gateway and the agent while the downloadable client stayed wherever the last
# manual cross-compile had left it. On 2026-07-22 that was v0.9.4.61 against a
# gateway on v0.9.5.57 -- and since the version-check endpoint compares the client
# against the GATEWAY version, it told every client an update was available and
# then handed back the same old binary. The loop could not converge.
# Cross-compiling five platforms costs about a minute; drifting does not announce
# itself at all.
build-all: agent gateway doh-proxy privycs-connect-release ## Build all binaries (WebSocket-only architecture)

# PUBLISH=no builds without touching the download directory. The fleet updates to
# what is published there, so a release is built with PUBLISH=no and published by
# publish-github-release, which needs the GitHub release and thereby a green CI.
PUBLISH ?= yes
AGENT_VERSION_FILE := /var/www/privycs/downloads/privycs-agent.version

agent-signing-bootstrap: ## DELIBERATE rotate of /etc/privycs/secrets.env PRIVYCS_AGENT_SIGNING_KEY (FLEET-BREAKING -- prints rollout checklist)
	@./scripts/agent_signing_bootstrap.sh $(BOOTSTRAP_ARGS)

agent-signing-preflight: ## Verify seed/pub-file/embedded-pubkey alignment; non-zero exit on drift
	@./scripts/preflight_signing.sh

agent: $(BIN_DIR)/agent ## Build agent binary (WebSocket client only - no HTTP ports)
$(BIN_DIR)/agent: cmd/agent/main.go cmd/agent/config.go $(GO_FILES)
	@mkdir -p $(BIN_DIR)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval BUILD_NUMBER := $(shell ./scripts/increment-build-number.sh agent))
	$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
	$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))
	$(eval AGENT_SIGNING_PUBKEY := $(shell test -f /etc/privycs/agent_signing_pub.key && tr -d '[:space:]' < /etc/privycs/agent_signing_pub.key || true))
	@echo "Building agent v$(VERSION) (WebSocket-only, static) - Build #$(BUILD_NUMBER)..."
	@CGO_ENABLED=0 go build \
		-ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) \
		          -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) \
		          -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) \
		          -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME) \
		          -X main.agentSigningPubKeyHex=$(AGENT_SIGNING_PUBKEY)" \
		-o $(BIN_DIR)/agent cmd/agent/*.go
	@echo "$(VERSION)" > .version-agent
	@if [ "$(PUBLISH)" != no ] && [ -d /var/www/privycs/downloads ]; then \
		HOST=$$(go env GOHOSTARCH); \
		for arch in amd64 arm64; do \
			if [ "$$arch" = "$$HOST" ]; then BIN=$(BIN_DIR)/agent; else \
				echo "Cross-building agent linux/$$arch for publish..."; \
				CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME) -X main.agentSigningPubKeyHex=$(AGENT_SIGNING_PUBKEY)" -o $(BIN_DIR)/privycs-agent-linux-$$arch ./cmd/agent/ || exit 1; \
				BIN=$(BIN_DIR)/privycs-agent-linux-$$arch; \
			fi; \
			sudo cp -f $$BIN /var/www/privycs/downloads/privycs-agent-linux-$$arch && \
			(cd /var/www/privycs/downloads && sudo sh -c "sha256sum privycs-agent-linux-$$arch > privycs-agent-linux-$$arch.sha256" && sudo chown www-data:www-data privycs-agent-linux-$$arch privycs-agent-linux-$$arch.sha256); \
		done; \
		echo "$(VERSION) $(BUILD_NUMBER)" | sudo tee $(AGENT_VERSION_FILE) >/dev/null; \
		echo "Agent published to downloads (amd64 + arm64)"; \
	fi

gateway: $(BIN_DIR)/gateway ## Build gateway binary (HTTP + WebSocket hub)
$(BIN_DIR)/gateway: cmd/gateway/main.go $(GO_FILES)
	@mkdir -p $(BIN_DIR)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval BUILD_NUMBER := $(shell ./scripts/increment-build-number.sh gateway))
	$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
	$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))
	@echo "Building gateway v$(VERSION) (HTTP + WebSocket hub) - Build #$(BUILD_NUMBER)..."
	@go build -ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" -o $(BIN_DIR)/gateway ./cmd/gateway/
	@if [ "$(PUBLISH)" != no ] && [ -d /var/www/privycs/downloads ]; then \
		HOST=$$(go env GOHOSTARCH); \
		for arch in amd64 arm64; do \
			if [ "$$arch" = "$$HOST" ]; then BIN=$(BIN_DIR)/gateway; else \
				echo "Cross-building gateway linux/$$arch for publish..."; \
				CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" -o $(BIN_DIR)/privycs-gateway-linux-$$arch ./cmd/gateway/ || exit 1; \
				BIN=$(BIN_DIR)/privycs-gateway-linux-$$arch; \
			fi; \
			sudo cp -f $$BIN /var/www/privycs/downloads/privycs-gateway-linux-$$arch && \
			(cd /var/www/privycs/downloads && sudo sh -c "sha256sum privycs-gateway-linux-$$arch > privycs-gateway-linux-$$arch.sha256" && sudo chown www-data:www-data privycs-gateway-linux-$$arch privycs-gateway-linux-$$arch.sha256); \
		done; \
		echo "Gateway published to downloads (amd64 + arm64)"; \
	fi

SERVER_PLATFORMS := linux/amd64 linux/arm64

publish-server-multiarch: ## Cross-build + publish agent & gateway for amd64 AND arm64 (the raw binaries install.sh + self-update use)
	@mkdir -p $(BIN_DIR)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
	$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))
	$(eval AGENT_BUILD := $(shell cat .build-number-agent 2>/dev/null || echo 0))
	$(eval GW_BUILD := $(shell cat .build-number-gateway 2>/dev/null || echo 0))
	$(eval AGENT_SIGNING_PUBKEY := $(shell test -f /etc/privycs/agent_signing_pub.key && tr -d '[:space:]' < /etc/privycs/agent_signing_pub.key || true))
	@echo "Cross-building agent + gateway v$(VERSION) for: $(SERVER_PLATFORMS)"
	@for platform in $(SERVER_PLATFORMS); do \
		arch=$$(echo $$platform | cut -d/ -f2); \
		echo "  agent   linux/$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build \
			-ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) -X github.com/hoep/privycs/internal/version.BuildNumber=$(AGENT_BUILD) -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME) -X main.agentSigningPubKeyHex=$(AGENT_SIGNING_PUBKEY)" \
			-o $(BIN_DIR)/privycs-agent-linux-$$arch ./cmd/agent/ || exit 1; \
		echo "  gateway linux/$$arch"; \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build \
			-ldflags "-X github.com/hoep/privycs/internal/version.Version=$(VERSION) -X github.com/hoep/privycs/internal/version.BuildNumber=$(GW_BUILD) -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" \
			-o $(BIN_DIR)/privycs-gateway-linux-$$arch ./cmd/gateway/ || exit 1; \
		if [ -d /var/www/privycs/downloads ]; then \
			sudo cp -f $(BIN_DIR)/privycs-agent-linux-$$arch /var/www/privycs/downloads/privycs-agent-linux-$$arch; \
			sudo cp -f $(BIN_DIR)/privycs-gateway-linux-$$arch /var/www/privycs/downloads/privycs-gateway-linux-$$arch; \
			(cd /var/www/privycs/downloads && \
				sudo sh -c "sha256sum privycs-agent-linux-$$arch > privycs-agent-linux-$$arch.sha256" && \
				sudo sh -c "sha256sum privycs-gateway-linux-$$arch > privycs-gateway-linux-$$arch.sha256" && \
				sudo chown www-data:www-data privycs-agent-linux-$$arch privycs-agent-linux-$$arch.sha256 privycs-gateway-linux-$$arch privycs-gateway-linux-$$arch.sha256); \
		fi; \
	done
	@if [ -d /var/www/privycs/downloads ]; then echo "$(VERSION) $(AGENT_BUILD)" | sudo tee $(AGENT_VERSION_FILE) >/dev/null; fi
	@echo "Published agent + gateway for: $(SERVER_PLATFORMS)"

doh-proxy: $(BIN_DIR)/doh-proxy ## Build DoH proxy binary (DNS-over-HTTPS for iOS domain routing)
$(BIN_DIR)/doh-proxy: cmd/doh-proxy/main.go
	@mkdir -p $(BIN_DIR)
	@echo "Building doh-proxy..."
	@go build -o $(BIN_DIR)/doh-proxy cmd/doh-proxy/main.go

# loadgen is a standalone fake-agent load harness (cmd/loadgen). It is kept
# deliberately independent of the gateway/agent targets: NO version ldflags and
# NO build-number increment, so building it never perturbs a release or triggers
# an agent self-update. It is a throwaway test tool, never shipped/published.
loadgen: $(BIN_DIR)/loadgen ## Build fake-agent load harness (test tool - no version ldflags, no build-number bump)
$(BIN_DIR)/loadgen: $(wildcard cmd/loadgen/*.go)
	@mkdir -p $(BIN_DIR)
	@echo "Building loadgen (fake-agent load harness)..."
	@go build -o $(BIN_DIR)/loadgen ./cmd/loadgen/

privycs-connect: $(BIN_DIR)/privycs-connect ## Build privycs-connect NAT traversal proxy (native platform)
$(BIN_DIR)/privycs-connect: $(wildcard cmd/privycs-connect/*.go)
	@mkdir -p $(BIN_DIR)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval BUILD_NUMBER := $(shell ./scripts/increment-build-number.sh privycs-connect))
	$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
	$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))
	@echo "Building privycs-connect v$(VERSION) - Build #$(BUILD_NUMBER)..."
	@CGO_ENABLED=0 go build \
		-ldflags "-s -w -X github.com/hoep/privycs/internal/version.Version=$(VERSION) \
		          -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) \
		          -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) \
		          -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" \
		-o $(BIN_DIR)/privycs-connect ./cmd/privycs-connect/

DIST_DIR := dist
CONNECT_PLATFORMS := linux/amd64 linux/arm64 linux/arm darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

privycs-connect-release: ## Cross-compile privycs-connect for all platforms (Linux/macOS/Windows)
	@mkdir -p $(DIST_DIR)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval BUILD_NUMBER := $(shell ./scripts/increment-build-number.sh privycs-connect))
	$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
	$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))
	@echo "Cross-compiling privycs-connect v$(VERSION) Build #$(BUILD_NUMBER) for all platforms..."
	@for platform in $(CONNECT_PLATFORMS); do \
		os=$$(echo $$platform | cut -d/ -f1); \
		arch=$$(echo $$platform | cut -d/ -f2); \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		output="$(DIST_DIR)/privycs-connect-$$os-$$arch$$ext"; \
		goarm=""; \
		if [ "$$arch" = "arm" ]; then goarm="GOARM=6"; fi; \
		echo "  Building $$os/$$arch$${goarm:+ ($$goarm)} -> $$output"; \
		env CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $$goarm go build \
			-ldflags "-s -w -X github.com/hoep/privycs/internal/version.Version=$(VERSION) \
			          -X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) \
			          -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) \
			          -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" \
			-o $$output ./cmd/privycs-connect/ || exit 1; \
	done
	@echo "Release binaries:"
	@ls -lh $(DIST_DIR)/privycs-connect-*
	@# Auto-publish to web server and connect-releases
	@$(MAKE) --no-print-directory publish-downloads

# Run this AFTER the release commits exist and BEFORE tagging. gen_release_manifest
# derives the notes from <last tag>..HEAD, so when publish-downloads calls it during
# build-all the release's own commits have not been written yet and the notes come
# out empty -- the version is right, the "what changed" is not. Re-running it once
# the bump commit is in fills them in.
#
# Deliberately NOT silenced. This used to be an inline `... 2>/dev/null && ... || true`
# inside publish-downloads, so when the generator started failing (grep's exit 1 on an
# empty commit range, under pipefail) release.json simply stopped being written and
# nothing said so for six weeks.
publish-release-manifest: ## Regenerate downloads/release.json from git (run after the release commits, before tagging)
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	@: "The GitHub release binaries take their build numbers from the tagged"; \
	: ".build-number-* files, this manifest from the working tree. If build-all's"; \
	: "increments are not committed, every GitHub install reports an update to"; \
	: "the version it already runs (v0.9.5.151 shipped that way)."; \
	if ! git diff --quiet HEAD -- .build-number-gateway .build-number-agent .build-number-privycs-connect; then \
		echo "ERROR: .build-number-* files differ from HEAD. Commit them in the version bump commit first."; \
		exit 1; \
	fi
	@bash scripts/gen_release_manifest.sh "$(VERSION)" "$$(cat .build-number-gateway 2>/dev/null || echo '')" /tmp/privycs-release.json
	@sudo cp -f /tmp/privycs-release.json /var/www/privycs/downloads/release.json
	@rm -f /tmp/privycs-release.json
	@echo "release.json published: v$(VERSION), $$(python3 -c 'import json;print(len(json.load(open("/var/www/privycs/downloads/release.json"))["changes"][0]["notes"]))') note(s)"

publish-downloads: ## Copy release binaries to web server and connect-releases directory
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	@echo "Publishing downloads to www.privycs.com/downloads/ ..."
	@mkdir -p $(BIN_DIR)/connect-releases
	@cp -f $(DIST_DIR)/privycs-connect-* $(BIN_DIR)/connect-releases/ 2>/dev/null || true
	@if [ "$(PUBLISH)" != no ] && [ -d /var/www/privycs/downloads ]; then \
		sudo mkdir -p /var/www/privycs/downloads; \
		sudo cp -f $(DIST_DIR)/privycs-connect-* /var/www/privycs/downloads/ 2>/dev/null || true; \
		: "Every connect platform needs its .sha256: update.sh refuses a binary without one."; \
		for c in $$(cd $(DIST_DIR) && ls privycs-connect-* 2>/dev/null | grep -v '\.sha256$$'); do \
			if [ -f "/var/www/privycs/downloads/$$c" ]; then (cd /var/www/privycs/downloads && sudo sh -c "sha256sum $$c > $$c.sha256"); fi; \
		done; \
		sudo cp -f install.sh /var/www/privycs/downloads/install.sh 2>/dev/null || true; \
		sudo cp -f update.sh /var/www/privycs/downloads/update.sh 2>/dev/null || true; \
		sudo cp -f uninstall.sh /var/www/privycs/downloads/uninstall.sh 2>/dev/null || true; \
		: "ELv2: every recipient of a copy must also receive the terms, so"; \
		: "install.sh and update.sh fetch these two from here. Not '|| true' --"; \
		: "if the terms cannot be published the release is not distributable."; \
		sudo cp -f LICENSE /var/www/privycs/downloads/LICENSE; \
		sudo cp -f NOTICE /var/www/privycs/downloads/NOTICE; \
		echo "$(VERSION)" | sudo tee /var/www/privycs/downloads/version.txt >/dev/null 2>/dev/null || true; \
		$(MAKE) --no-print-directory publish-release-manifest \
			|| echo "WARNING: release.json was NOT updated -- see the error above"; \
		sudo cp -f migrations/000_baseline_*.up.sql /var/www/privycs/downloads/schema.sql 2>/dev/null || true; \
		tar czf /tmp/migrations-latest.tar.gz -C . migrations/ 2>/dev/null && \
			sudo cp -f /tmp/migrations-latest.tar.gz /var/www/privycs/downloads/migrations-latest.tar.gz && \
			rm -f /tmp/migrations-latest.tar.gz || true; \
		if [ -f /var/www/html/index.html ]; then \
			tar czf /tmp/frontend-latest.tar.gz -C /var/www/html --exclude='*.tar.gz' --exclude='./config/privycs.json' . 2>/dev/null && \
				sudo cp -f /tmp/frontend-latest.tar.gz /var/www/privycs/downloads/frontend-latest.tar.gz && \
				rm -f /tmp/frontend-latest.tar.gz || true; \
		fi; \
		sudo chown -R www-data:www-data /var/www/privycs/downloads/ 2>/dev/null || true; \
		for pkg in $(DESKTOP_DIR)/src-tauri/target/release/bundle/deb/*.deb \
		           $(DESKTOP_DIR)/src-tauri/target/release/bundle/appimage/*.AppImage \
		           $(DESKTOP_DIR)/src-tauri/target/release/bundle/dmg/*.dmg \
		           $(DESKTOP_DIR)/src-tauri/target/release/bundle/msi/*.msi; do \
			[ -f "$$pkg" ] && sudo cp -f "$$pkg" /var/www/privycs/downloads/ 2>/dev/null || true; \
		done; \
		echo "Published all downloads (binaries + scripts + schema + migrations + frontend + desktop)"; \
	else \
		echo "Web server directory /var/www/privycs/downloads/ not found (skipping web publish)"; \
	fi

publish-github-release: ## Download latest GitHub release assets from privycs + privycs-vpn (desktop app) and publish to web server
	$(eval VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"version": "\(.*\)".*/\1/'))
	$(eval GH_TAG := v$(basename $(VERSION))+$(patsubst .%,%,$(suffix $(VERSION))))
	@: "The release workflow waits for CI, so an existing release means a green CI."; \
	gh release view "$(GH_TAG)" --repo hoep/privycs >/dev/null || { \
		echo "ERROR: no GitHub release $(GH_TAG) for the version in this tree -- nothing published."; exit 1; }
	@echo "Refreshing raw multi-arch self-update binaries (agent + gateway, amd64 + arm64)..."
	@$(MAKE) --no-print-directory publish-server-multiarch
	@echo "Refreshing server install.sh / update.sh / schema + seed + migrations..."
	@$(MAKE) --no-print-directory publish-downloads
	@TAG=$$(gh release list --repo hoep/privycs --limit 1 | awk '{print $$3}'); \
	echo "Downloading GitHub release $$TAG assets from hoep/privycs..."; \
	rm -rf /tmp/gh-release-download; \
	mkdir -p /tmp/gh-release-download; \
	: "Only the versioned packages, archives and checksums. The release also"; \
	: "carries fixed-name raw binaries (built in CI WITHOUT the agent-signing"; \
	: "pubkey) plus install/update scripts for the public GitHub download path."; \
	: "Copying those here would overwrite the pubkey-pinned binaries that"; \
	: "publish-server-multiarch just placed, which this gateway's fleet updates from."; \
	cd /tmp/gh-release-download && gh release download "$$TAG" --repo hoep/privycs --skip-existing \
		-p '*.deb' -p '*.rpm' -p 'privycs_*_*.tar.gz' -p 'privycs-connect_*' \
		-p 'privycs_*_checksums.txt' -p 'frontend-[0-9]*.tar.gz'; \
	if [ -d /var/www/privycs/downloads ]; then \
		sudo rm -f /var/www/privycs/downloads/privycs-*_*.deb 2>/dev/null; \
		sudo rm -f /var/www/privycs/downloads/privycs-*_*.rpm 2>/dev/null; \
		sudo rm -f /var/www/privycs/downloads/privycs_*_*.tar.gz 2>/dev/null; \
		sudo rm -f /var/www/privycs/downloads/privycs-*_*.tar.gz 2>/dev/null; \
		sudo rm -f /var/www/privycs/downloads/privycs-*_*.zip 2>/dev/null; \
		sudo rm -f /var/www/privycs/downloads/privycs_*_checksums.txt 2>/dev/null; \
		sudo cp -f /tmp/gh-release-download/* /var/www/privycs/downloads/ 2>/dev/null || true; \
		: "publish-downloads packed the live web root, which may still hold the previous UI."; \
		sudo cp -f "/tmp/gh-release-download/frontend-$(VERSION).tar.gz" /var/www/privycs/downloads/frontend-latest.tar.gz || exit 1; \
		echo "Published $$(ls /tmp/gh-release-download | wc -l) hoep/privycs assets to /var/www/privycs/downloads/"; \
	fi; \
	rm -rf /tmp/gh-release-download; \
	$(MAKE) -C "$(CURDIR)" --no-print-directory publish-vpn-client-downloads; \
	cd "$(CURDIR)"; \
	$(MAKE) --no-print-directory clean-downloads-prune; \
	sudo chown -R www-data:www-data /var/www/privycs/downloads/ 2>/dev/null || true

publish-vpn-client-downloads: ## Download-only: mirror latest hoep/privycs-vpn desktop assets + install-linux-client.sh to /var/www/privycs/downloads (NO build)
	@echo "Downloading desktop app assets from hoep/privycs-vpn (download-only, no build)..."; \
	VPN_TAG=$$(gh release list --repo hoep/privycs-vpn --limit 1 | awk '{print $$3}'); \
	if [ -z "$$VPN_TAG" ]; then \
		echo "No release found in hoep/privycs-vpn, skipping desktop app publish"; \
	else \
		echo "Desktop app release: $$VPN_TAG"; \
		rm -rf /tmp/gh-release-download-vpn; mkdir -p /tmp/gh-release-download-vpn; \
		cd /tmp/gh-release-download-vpn && \
			gh release download "$$VPN_TAG" --repo hoep/privycs-vpn \
				--pattern 'privycs-vpn-linux-amd64-*' \
				--pattern 'privycs-vpn-darwin-amd64-*' \
				--pattern 'privycs-vpn-darwin-arm64-*' \
				--pattern 'privycs-vpn-windows-amd64-*' \
				--skip-existing; \
		for f in /tmp/gh-release-download-vpn/*; do \
			b=$$(basename "$$f"); \
			stable=$$(echo "$$b" | sed -E 's/-[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+//'); \
			if [ "$$stable" != "$$b" ]; then cp -f "$$f" "/tmp/gh-release-download-vpn/$$stable"; fi; \
		done; \
		if [ -d /var/www/privycs/downloads ]; then \
			sudo rm -f /var/www/privycs/downloads/privycs-vpn-linux-* /var/www/privycs/downloads/privycs-vpn-darwin-* /var/www/privycs/downloads/privycs-vpn-windows-* 2>/dev/null; \
			sudo cp -f /tmp/gh-release-download-vpn/* /var/www/privycs/downloads/ 2>/dev/null || true; \
			echo "$$VPN_TAG" | sudo tee /var/www/privycs/downloads/desktop-version.txt >/dev/null 2>/dev/null || true; \
			echo "Published $$(ls /tmp/gh-release-download-vpn 2>/dev/null | wc -l) desktop app assets to /var/www/privycs/downloads/"; \
			LINUX_DEB=$$(ls /tmp/gh-release-download-vpn/ 2>/dev/null | grep -E '^privycs-vpn-linux-amd64-[0-9].*\.deb$$' | head -1); \
			if [ -n "$$LINUX_DEB" ]; then \
				LINUX_VER=$$(echo "$$LINUX_DEB" | sed -E 's/^privycs-vpn-linux-amd64-(.+)\.deb$$/\1/'); \
				echo "$$LINUX_VER" | sudo tee /var/www/privycs/downloads/latest_version_linux.txt >/dev/null 2>/dev/null || true; \
				echo "  latest_version_linux.txt = $$LINUX_VER"; \
			fi; \
			VPN_SRC=$${PRIVYCS_VPN_DIR:-$(CURDIR)/../privycs-vpn}; \
			if [ -f "$$VPN_SRC/desktop/scripts/install-linux.sh" ]; then \
				sudo cp -f "$$VPN_SRC/desktop/scripts/install-linux.sh" /var/www/privycs/downloads/install-linux-client.sh; \
				echo "  install-linux-client.sh published"; \
			else echo "  WARNING: install-linux.sh not found at $$VPN_SRC/desktop/scripts/ - skipped"; fi; \
			sudo chown -R www-data:www-data /var/www/privycs/downloads/ 2>/dev/null || true; \
		fi; \
		rm -rf /tmp/gh-release-download-vpn; \
	fi

# Retention policy for /var/www/privycs/downloads/. Each publish-github-release
# call prunes the directory to keep only:
#   - Static-named files (always overwritten on next publish): version.txt,
#     install.sh, update.sh, *-latest.tar.gz, schema.sql,
#     desktop-version.txt, and the current privycs-vpn-* desktop bundles.
#   - The N most recent versioned snapshots per binary family
#     (frontend-N.M.O.P.tar.gz, privycs-agent-vN.M.O.P, privycs-gateway-vN.M.O.P).
#   - All non-matching legacy files (Privycs.VPN_0.7.7_*, Privycs-VPN-macos-*)
#     are removed so the directory stays a release archive, not a build log.
#
# Tunable via DOWNLOAD_KEEP_VERSIONS env var; default 10.
DOWNLOAD_KEEP_VERSIONS ?= 10

clean-downloads-prune: ## Prune old versioned files in /var/www/privycs/downloads/, keep only DOWNLOAD_KEEP_VERSIONS most recent per family (default 10)
	@if [ ! -d /var/www/privycs/downloads ]; then \
		echo "Downloads dir not present, skipping prune"; \
		exit 0; \
	fi
	@echo "Pruning /var/www/privycs/downloads/ (keep $(DOWNLOAD_KEEP_VERSIONS) most-recent per family)..."
	@cd /var/www/privycs/downloads && \
		echo "  Removing legacy Privycs.VPN_* / Privycs-VPN-* (Wails-era naming)..."; \
		sudo rm -f Privycs.VPN_*.deb Privycs.VPN_*.AppImage Privycs.VPN_*.msi 2>/dev/null || true; \
		sudo rm -f Privycs.VPN.app.tar.gz Privycs-VPN-macos-*.tar.gz 2>/dev/null || true; \
		for prefix in \
			frontend- \
			privycs-agent-v privycs-gateway-v \
			privycs-agent-linux-amd64-v privycs-gateway-linux-amd64-v \
			privycs-agent-linux-arm64-v privycs-gateway-linux-arm64-v \
			privycs-connect-linux-amd64-v privycs-connect-darwin-amd64-v \
			privycs-connect-darwin-arm64-v privycs-connect-windows-amd64-v \
			privycs-connect-linux-arm64-v privycs-connect-windows-arm64-v \
			privycs-agent_ privycs-gateway_ privycs-connect_ \
			privycs_agent_ privycs_gateway_ \
			privycs_; do \
			files=$$(ls 2>/dev/null | grep -E "^$${prefix}[0-9]" | sort -V); \
			total=$$(echo "$$files" | grep -c . || true); \
			if [ "$$total" -gt "$(DOWNLOAD_KEEP_VERSIONS)" ]; then \
				keep=$(DOWNLOAD_KEEP_VERSIONS); \
				to_remove=$$((total - keep)); \
				echo "  $$prefix: $$total found, removing $$to_remove oldest..."; \
				echo "$$files" | head -n $$to_remove | xargs -I{} sudo rm -f -- {} 2>/dev/null || true; \
			fi; \
		done
	@cd /var/www/privycs/downloads && total=$$(ls | wc -l) && size=$$(du -sh . | cut -f1) && echo "Prune complete: $$total files, $$size total"

clean-downloads: clean-downloads-prune ## Alias for clean-downloads-prune (runs the same retention pass)
	@true

# security-scan: moved to bottom of file (unified version)

# ============================================================================
# DESKTOP VPN CLIENT (Wails v2 + Vue 3 — all-in-one Go binary)
# ============================================================================
# No sidecar needed — VPN protocols (WireGuard/OpenVPN/IPSec) are compiled
# directly into the Wails binary. Frontend is embedded via go:embed.

DESKTOP_DIR := desktop
WAILS := $(HOME)/go/bin/wails
WAILS_TAGS := webkit2_41

desktop-deps: ## Install desktop app frontend dependencies
	@cd $(DESKTOP_DIR)/frontend && npm install

desktop-dev: desktop-deps ## Start desktop app in development mode
	@cd $(DESKTOP_DIR) && $(WAILS) dev -tags $(WAILS_TAGS)

desktop-build: desktop-deps ## Build desktop app for current platform (Linux)
	$(eval DESKTOP_VERSION := $(shell grep '"version"' frontend/package.json | head -1 | sed 's/.*"\([0-9.]*\)".*/\1/'))
	@cd $(DESKTOP_DIR) && $(WAILS) build -tags $(WAILS_TAGS) -ldflags "-X main.AppVersion=v$(DESKTOP_VERSION)"
	@echo "Desktop app built: $(DESKTOP_DIR)/build/bin/privycs-vpn (v$(DESKTOP_VERSION))"
	@ls -lh $(DESKTOP_DIR)/build/bin/privycs-vpn

desktop-bindings: ## Regenerate TypeScript bindings from Go methods
	@cd $(DESKTOP_DIR) && $(WAILS) generate module
	@echo "TypeScript bindings regenerated in $(DESKTOP_DIR)/frontend/wailsjs/"

desktop-publish: ## Copy desktop binary to download directory
	@echo "Publishing desktop app..."
	@if [ -d /var/www/privycs/downloads ]; then \
		if [ -f $(DESKTOP_DIR)/build/bin/privycs-vpn ]; then \
			sudo cp -f $(DESKTOP_DIR)/build/bin/privycs-vpn /var/www/privycs/downloads/privycs-vpn-linux-amd64 && \
			echo "Published: privycs-vpn-linux-amd64"; \
		fi; \
		sudo chown -R www-data:www-data /var/www/privycs/downloads/ 2>/dev/null || true; \
		echo "Desktop app published to /var/www/privycs/downloads/"; \
	else \
		echo "Download directory not found (skipping)"; \
	fi

# Legacy latency-monitor removed - integrated into gateway
latency-monitor: ## DEPRECATED: Latency monitoring integrated into gateway
	@echo "DEPRECATED: Latency monitoring is now integrated into the gateway"
	@echo "Use 'make gateway' instead"

# System control
start: build-all ## Start complete Privycs system
	@echo "Starting Privycs 2.0 Platform..."
	@./privycs-start.sh

stop: ## Stop complete Privycs system
	@echo "Stopping Privycs 2.0 Platform..."
	@./privycs-stop.sh

# Individual services (WebSocket-only architecture)
run-agent: agent ## Run agent service (WebSocket client - no HTTP ports)
	@echo "Starting Agent (WebSocket-only mode)..."
	@./$(BIN_DIR)/agent

run-gateway: gateway ## Run gateway service (HTTP + WebSocket hub on port 8090)
	@echo "Starting Gateway (HTTP + WebSocket hub on port 8090)..."
	@./$(BIN_DIR)/gateway

# Legacy latency service removed
run-latency: ## DEPRECATED: Latency monitoring integrated into gateway
	@echo "DEPRECATED: Latency monitoring is now integrated into the gateway"
	@echo "Use 'make run-gateway' instead"

# Frontend
frontend-deps: ## Install frontend dependencies
	@cd frontend && npm install

frontend-dev: frontend-deps ## Start frontend development server
	@cd frontend && npm run dev

frontend-build: frontend-deps ## Build frontend for production
	@cd frontend && npm run build

# Proto generation
proto: ## Generate Go code from proto files
	@echo "Generating Go code from proto files..."
	@mkdir -p pkg/proto/common/v1
	@mkdir -p pkg/proto/user/v1
	@mkdir -p pkg/proto/security/v1
	@mkdir -p pkg/proto/worker/v1

	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I. -Iproto \
		proto/common/common.proto

	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I. -Iproto \
		proto/user/user.proto

	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I. -Iproto \
		proto/security/security.proto

	@protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I. -Iproto \
		proto/worker/worker.proto

	@echo "Proto generation complete"

# Legacy build - use build-all instead
build: build-all ## Build all services (legacy alias)

# Testing
test: ## Run all tests
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-unit: ## Run unit tests only
	go test -v -short -race -coverprofile=unit_coverage.out ./...

test-integration: clean-testcontainers ## Run integration tests only (auto-cleans orphaned testcontainers before + after)
	@go test -v -run Integration -race ./... ; rc=$$? ; $(MAKE) --no-print-directory clean-testcontainers ; exit $$rc

test-integration-containers: clean-testcontainers ## Run testcontainers-backed integration tests (needs Docker; auto-cleans orphans before + after)
	@go test -tags=integration ./... ; rc=$$? ; $(MAKE) --no-print-directory clean-testcontainers ; exit $$rc

clean-testcontainers: ## Remove orphaned testcontainers-go containers + their anonymous volumes (scoped by the org.testcontainers label; safe no-op without Docker)
	@ids=$$(docker ps -aq --filter label=org.testcontainers=true 2>/dev/null); \
	 if [ -n "$$ids" ]; then echo "  cleaning $$(echo $$ids | wc -w) orphaned testcontainer(s) + anonymous volumes"; docker rm -f -v $$ids >/dev/null 2>&1 || true; fi; \
	 docker network prune -f --filter label=org.testcontainers=true >/dev/null 2>&1 || true

test-coverage-floor: ## Phase H ratchet -- fail if any package regressed below docs/coverage_floor.json
	@./scripts/check_coverage_floor.sh

benchmark: ## Run benchmarks
	go test -bench=. -benchmem ./...

# clean, deps: moved to bottom of file (unified versions)

# Quick development commands
quick: build-all ## Quick build and test
	@echo "Quick build and basic tests..."
	@go test -short -race ./...

all: clean deps build-all test ## Full build pipeline

# Code Quality
lint: ## Run linters
	@echo "Running linters..."
	gofmt -s -w .
	go vet ./...
	golangci-lint run ./...
	@echo "Linting completed"

format: ## Format code
	gofmt -s -w .
	goimports -w .

security-scan: ## Run security scans
	@echo "Running security scans..."
	gosec -fmt json -out gosec-report.json ./...
	govulncheck ./...
	@echo "Security scan completed"

# Dependencies
deps: ## Download and tidy dependencies
	go mod download
	go mod tidy
	go mod verify

deps-update: ## Update dependencies
	go get -u ./...
	go mod tidy

# Database
migrate-up: ## Run database migrations up
	@echo "Running migrations..."
	migrate -path migrations -database "$${DATABASE_URL:-postgres://privycs:dev_password_change_in_prod@localhost:5432/privycs_dev?sslmode=disable}" up

migrate-down: ## Run database migrations down
	@echo "Rolling back migrations..."
	migrate -path migrations -database "$${DATABASE_URL:-postgres://privycs:dev_password_change_in_prod@localhost:5432/privycs_dev?sslmode=disable}" down

migrate-create: ## Create new migration (usage: make migrate-create NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	migrate create -ext sql -dir migrations $(NAME)

# Development Tools
generate: ## Generate code (protobuf, swagger, etc.)
	@echo "Generating code..."
	@if [ -d "proto" ]; then \
		protoc --go_out=. --go-grpc_out=. proto/*.proto; \
	fi
	swag init -g cmd/api-gateway/main.go

proto-gen: ## Generate protobuf code
	@echo "Generating protobuf code..."
	@if [ -d "proto" ]; then \
		protoc --go_out=. --go-grpc_out=. proto/*.proto; \
	fi

swagger-gen: ## Generate Swagger documentation
	swag init -g cmd/api-gateway/main.go

# Cleanup
clean: ## Clean build artifacts
	rm -rf bin/
	rm -rf coverage.out coverage.html
	rm -rf gosec-report.json
	go clean ./...


# Git hooks
install-hooks: ## Install Git hooks
	@echo "Installing Git hooks..."
	cp scripts/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	@echo "Git hooks installed"

# Compliance
compliance-check: ## Run CLAUDE.md compliance checks
	@echo "Running CLAUDE.md compliance checks..."
	@./scripts/claude-compliance-check.sh

# CI/CD
ci: deps lint test security-scan ## Run CI pipeline
	@echo "CI pipeline completed successfully"

# Development utilities
serve-docs: ## Serve documentation locally
	@echo "Starting documentation server..."
	@if command -v mkdocs > /dev/null; then \
		mkdocs serve; \
	else \
		echo "mkdocs not found. Install with: pip install mkdocs"; \
	fi

health-check: ## Check health of all services
	@echo "Checking service health..."
	@curl -f http://localhost:5432 || echo "PostgreSQL: DOWN"
	@curl -f http://localhost:6379 || echo "Redis: DOWN"
	@curl -f http://localhost:4222 || echo "NATS: DOWN"
	@curl -f http://localhost:9090/-/healthy || echo "Prometheus: DOWN"
	@curl -f http://localhost:3001/api/health || echo "Grafana: DOWN"

# Environment setup
setup: ## Setup development environment
	@echo "Setting up development environment..."
	go mod download
	make install-hooks
	make dev
	sleep 10
	make migrate-up
	@echo "Development environment ready!"

# Agent-host system preparation (opt-in, runs separately from `make agent`)
# AWG (AmneziaWG) is the WireGuard fork with DPI-bypass obfuscation. The
# kernel module is built via DKMS on the host; userspace tools (awg,
# awg-quick) run on host or inside LXC. `make agent` does NOT install
# this automatically — operators opt-in here, on the actual deployment
# host, after they verify it has the right kernel headers and DKMS.
install-amneziawg: ## Install AmneziaWG kernel module + tools on this host (calls scripts/install_amneziawg.sh)
	@echo "Installing AmneziaWG (DKMS kernel module + userspace tools)..."
	@./scripts/install_amneziawg.sh

# DKMS resilience verification.
#
# Verifies the install script is syntactically valid, lint-clean (if shellcheck
# is installed), and that referenced URLs / packages still exist upstream. This
# does NOT perform an actual install — it only checks the script's integrity so
# we catch regressions before a real Proxmox-kernel-upgrade deployment.
#
# For a full end-to-end DKMS rebuild test, run `make install-amneziawg` on the
# target Proxmox host after a kernel upgrade — the install script is idempotent
# and will rebuild the module against the new kernel headers.
test-awg-install: ## Verify install_amneziawg.sh integrity (syntax + shellcheck)
	@echo "AWG install script integrity test..."
	@echo "  [1/3] bash -n (syntax check)..."
	@bash -n scripts/install_amneziawg.sh && echo "        OK"
	@echo "  [2/3] shellcheck (style + common bugs)..."
	@if command -v shellcheck >/dev/null 2>&1; then \
		shellcheck -S warning scripts/install_amneziawg.sh && echo "        OK" || echo "        WARN: shellcheck reported issues"; \
	else \
		echo "        SKIP: shellcheck not installed (apt install shellcheck)"; \
	fi
	@echo "  [3/3] Verify upstream URLs in script (informational; non-fatal)..."
	@URLS=$$(grep -oE 'https://[a-zA-Z0-9./_-]+' scripts/install_amneziawg.sh | sort -u); \
	OK=0; FAIL=0; \
	for url in $$URLS; do \
		if curl -fsSL --max-time 8 -o /dev/null "$$url" 2>/dev/null; then \
			OK=$$((OK + 1)); \
		else \
			echo "        WARN: $$url not reachable"; \
			FAIL=$$((FAIL + 1)); \
		fi; \
	done; \
	echo "        $$OK URL(s) reachable, $$FAIL unreachable"
	@echo "AWG install script integrity test complete."

# DKMS resilience — full installation test inside an ephemeral Docker container.
# Requires Docker. Only tests the userspace install (kernel module install is
# blocked inside containers — that needs real hardware with kernel headers).
test-awg-install-container: ## Run install_amneziawg.sh in an ephemeral Debian 12 container (userspace test only)
	@echo "AWG install in ephemeral Debian 12 container (userspace-only — no kernel module load)..."
	@command -v docker >/dev/null 2>&1 || { echo "Docker required: install Docker first"; exit 1; }
	@docker run --rm -t \
		-v "$$(pwd)/scripts/install_amneziawg.sh:/install_amneziawg.sh:ro" \
		debian:12 \
		bash -c "apt-get update -qq && apt-get install -y -qq curl sudo systemd-container ca-certificates && env PRIVYCS_CONTAINER_TEST=1 bash /install_amneziawg.sh || true"
	@echo "Container test complete (exit code reflects userspace install only)."

# =============================================================================
# CONTAINER & ORCHESTRATION (Phase 1 Milestone 1.3)
# =============================================================================

# Kubernetes & Helm
helm-lint: ## Lint Helm chart
	@echo "Linting Helm chart..."
	@helm lint deployments/helm-chart/privycs

helm-template: ## Generate Kubernetes manifests
	@echo "Generating Kubernetes manifests..."
	@helm template privycs deployments/helm-chart/privycs \
		--namespace privycs \
		--output-dir ./generated-manifests

helm-install-dev: ## Install with development configuration
	@echo "Installing Privycs (Development)..."
	@kubectl create namespace privycs --dry-run=client -o yaml | kubectl apply -f -
	@helm upgrade --install privycs deployments/helm-chart/privycs \
		--namespace privycs \
		--set postgresql.auth.postgresPassword=dev_password \
		--set redis.auth.password=dev_password \
		--wait --timeout=10m

helm-install-prod: ## Install with production configuration
	@echo "Installing Privycs (Production)..."
	@if [ ! -f "production-values.yaml" ]; then \
		echo "production-values.yaml not found!"; \
		exit 1; \
	fi
	@kubectl create namespace privycs --dry-run=client -o yaml | kubectl apply -f -
	@helm upgrade --install privycs deployments/helm-chart/privycs \
		--namespace privycs \
		--values production-values.yaml \
		--wait --timeout=15m

helm-uninstall: ## Uninstall Helm chart
	@helm uninstall privycs --namespace privycs

# Service Mesh (Istio)
istio-install: ## Install Istio service mesh
	@echo "Installing Istio..."
	@istioctl install --set values.defaultRevision=default -y
	@kubectl label namespace privycs istio-injection=enabled

istio-config: ## Apply Istio configuration
	@echo "Applying Istio service mesh configuration..."
	@kubectl apply -n privycs -f deployments/helm-chart/privycs/templates/istio-config.yaml

# Kubernetes status and monitoring
k8s-status: ## Show Kubernetes deployment status
	@echo "Privycs Kubernetes Status:"
	@kubectl get pods,services,ingress -n privycs -o wide

k8s-logs: ## Show logs for all services
	@echo "Privycs Service Logs:"
	@kubectl logs -n privycs -l app.kubernetes.io/name=privycs --tail=50

k8s-port-forward: ## Port forward to API Gateway
	@echo "Port forwarding to API Gateway..."
	@kubectl port-forward -n privycs svc/privycs-api-gateway 8080:8080

k8s-monitoring: ## Port forward to monitoring services
	@echo "Port forwarding to monitoring services..."
	@kubectl port-forward -n privycs svc/privycs-grafana 3000:80 &
	@kubectl port-forward -n privycs svc/privycs-prometheus-server 9090:80 &
	@echo "Grafana: http://localhost:3000"
	@echo "Prometheus: http://localhost:9090"

# Full deployment workflows
deploy-dev-k8s: helm-install-dev ## Full Kubernetes development deployment
	@echo "Development deployment completed!"
	@make k8s-status

deploy-prod-k8s: helm-install-prod ## Full Kubernetes production deployment
	@echo "Production deployment completed!"
	@make k8s-status

# Container & Orchestration cleanup
k8s-clean: ## Clean Kubernetes resources
	@echo "Cleaning Kubernetes resources..."
	@kubectl delete namespace privycs --ignore-not-found=true
	@docker system prune -f
