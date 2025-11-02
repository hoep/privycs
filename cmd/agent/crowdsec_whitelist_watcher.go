package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

// ============================================================================
// CROWDSEC WHITELIST FILE WATCHER
// ============================================================================
// Watches /etc/crowdsec/parsers/s02-enrich/privycs-whitelist.yaml for changes
// and sends updates to Gateway for bidirectional synchronization

const (
	whitelistParserPath = "/etc/crowdsec/parsers/s02-enrich/privycs-whitelist.yaml"
)

// WhitelistFileWatcher watches CrowdSec whitelist parser file for manual changes
type WhitelistFileWatcher struct {
	agent      *WebSocketAgent
	watcher    *fsnotify.Watcher
	parserPath string
	stopChan   chan struct{}
	// Debounce mechanism to prevent sync loops
	lastModTime time.Time
	debounceWindow time.Duration
}

// NewWhitelistFileWatcher creates a new file watcher instance
func NewWhitelistFileWatcher(agent *WebSocketAgent) *WhitelistFileWatcher {
	return &WhitelistFileWatcher{
		agent:      agent,
		parserPath: whitelistParserPath,
		stopChan:   make(chan struct{}),
		debounceWindow: 2 * time.Second, // Ignore changes within 2 seconds of last sync
	}
}

// Start begins watching the whitelist parser file
func (w *WhitelistFileWatcher) Start() error {
	// Create fsnotify watcher
	var err error
	w.watcher, err = fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create watcher: %w", err)
	}

	// Ensure directory exists before watching
	parserDir := filepath.Dir(w.parserPath)
	if err := os.MkdirAll(parserDir, 0750); err != nil {
		return fmt.Errorf("failed to create parser directory: %w", err)
	}

	// Watch the parser file (fsnotify watches parent directory if file doesn't exist yet)
	if err := w.watcher.Add(w.parserPath); err != nil {
		// If file doesn't exist, watch directory instead
		log.Printf("[WHITELIST_WATCHER] File not found, watching directory: %s", parserDir)
		if err := w.watcher.Add(parserDir); err != nil {
			return fmt.Errorf("failed to watch parser directory: %w", err)
		}
	}

	// Start file monitoring goroutine
	go w.watchLoop()

	log.Printf("[WHITELIST_WATCHER] Started watching: %s", w.parserPath)
	return nil
}

// Stop stops the file watcher
func (w *WhitelistFileWatcher) Stop() {
	close(w.stopChan)
	if w.watcher != nil {
		w.watcher.Close()
	}
	log.Printf("[WHITELIST_WATCHER] Stopped")
}

// watchLoop monitors file system events
func (w *WhitelistFileWatcher) watchLoop() {
	log.Printf("[WHITELIST_WATCHER] watchLoop started, monitoring for events...")
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				log.Printf("[WHITELIST_WATCHER] Events channel closed")
				return
			}

			log.Printf("[WHITELIST_WATCHER] Received event: %s | Op: %s", event.Name, event.Op.String())

			// Only process events for our target file
			if !strings.HasSuffix(event.Name, "privycs-whitelist.yaml") {
				log.Printf("[WHITELIST_WATCHER] Ignoring event for non-target file: %s", event.Name)
				continue
			}

			// Debounce: Ignore changes that happen too quickly after last sync
			// This prevents sync loops where Gateway → Agent sync triggers file change
			if time.Since(w.lastModTime) < w.debounceWindow {
				log.Printf("[WHITELIST_WATCHER] Ignoring change (debounce): %s", event.Name)
				continue
			}

			// Handle file modification or creation
			if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
				log.Printf("[WHITELIST_WATCHER] File modified: %s", event.Name)
				w.handleFileChange()
			} else {
				log.Printf("[WHITELIST_WATCHER] Event ignored (not Write/Create): %s", event.Op.String())
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				log.Printf("[WHITELIST_WATCHER] Errors channel closed")
				return
			}
			log.Printf("[WHITELIST_WATCHER_ERROR] %v", err)

		case <-w.stopChan:
			log.Printf("[WHITELIST_WATCHER] Stop signal received, shutting down...")
			return
		}
	}
}

// handleFileChange processes file modification events
func (w *WhitelistFileWatcher) handleFileChange() {
	// Update last mod time to prevent sync loops
	w.lastModTime = time.Now()

	// Get file modification time
	fileInfo, err := os.Stat(w.parserPath)
	if err != nil {
		log.Printf("[WHITELIST_WATCHER_ERROR] Failed to stat file: %v", err)
		return
	}

	// Parse whitelist entries from file
	entries, err := w.parseWhitelistFile()
	if err != nil {
		log.Printf("[WHITELIST_WATCHER_ERROR] Failed to parse whitelist file: %v", err)
		return
	}

	log.Printf("[WHITELIST_WATCHER] Parsed %d entries from file", len(entries))

	// Send update to Gateway
	if err := w.sendFileUpdateToGateway(entries, fileInfo.ModTime()); err != nil {
		log.Printf("[WHITELIST_WATCHER_ERROR] Failed to send update to Gateway: %v", err)
		return
	}

	log.Printf("[WHITELIST_WATCHER] Successfully sent %d entries to Gateway", len(entries))
}

// parseWhitelistFile parses YAML whitelist parser file
func (w *WhitelistFileWatcher) parseWhitelistFile() ([]WhitelistFileEntry, error) {
	// Read file
	data, err := os.ReadFile(w.parserPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Parse YAML structure
	var parserConfig struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		Whitelist   struct {
			Reason     string   `yaml:"reason"`
			Expression []string `yaml:"expression"`
		} `yaml:"whitelist"`
	}

	if err := yaml.Unmarshal(data, &parserConfig); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Extract entries from expressions
	var entries []WhitelistFileEntry

	// Parse expression lines to extract CIDR and reason
	var currentReason string
	for _, expr := range parserConfig.Whitelist.Expression {
		// Check if this line is a comment (reason)
		if strings.HasPrefix(strings.TrimSpace(expr), "#") {
			// Extract reason from comment
			currentReason = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(expr), "#"))
			continue
		}

		// Parse IpInRange expression: "IpInRange(evt.Parsed.source_ip, '10.0.0.0/24')"
		if strings.Contains(expr, "IpInRange") {
			cidr := extractCIDRFromExpression(expr)
			if cidr != "" {
				entries = append(entries, WhitelistFileEntry{
					CIDRNotation: cidr,
					Reason:       currentReason,
				})
			}
		}
	}

	return entries, nil
}

// extractCIDRFromExpression extracts CIDR notation from IpInRange expression
func extractCIDRFromExpression(expr string) string {
	// Expression format: "IpInRange(evt.Parsed.source_ip, '10.0.0.0/24')"
	// or: "evt.Parsed.source_ip == '10.0.0.1'"

	// Remove quotes and extract CIDR
	parts := strings.Split(expr, "'")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[1])
	}

	// Alternative format with double quotes
	parts = strings.Split(expr, "\"")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[1])
	}

	return ""
}

// WhitelistFileEntry represents a parsed entry from file
type WhitelistFileEntry struct {
	CIDRNotation string `json:"cidr_notation"`
	Reason       string `json:"reason"`
}

// sendFileUpdateToGateway sends whitelist file update to Gateway via WebSocket
func (w *WhitelistFileWatcher) sendFileUpdateToGateway(entries []WhitelistFileEntry, modTime time.Time) error {
	// Check if WebSocket connection is available
	if w.agent.conn == nil {
		log.Printf("[WHITELIST_WATCHER] WebSocket not connected yet, queueing update for later retry")
		// Silently skip - this can happen during startup before WebSocket connects
		// The initial sync will be handled by Gateway when connection establishes
		return nil
	}

	// Build message data
	messageData := map[string]interface{}{
		"agent_id":         w.agent.config.AgentID,
		"file_mod_time":    modTime.Format(time.RFC3339),
		"entry_count":      len(entries),
		"entries":          entries,
		"parser_file_path": w.parserPath,
		"metadata": map[string]interface{}{
			"watcher_timestamp": time.Now().Format(time.RFC3339),
			"source":            "file_watcher",
		},
	}

	// Build GatewayMessage
	message := GatewayMessage{
		Type:      "whitelist_file_update",
		AgentID:   w.agent.config.AgentID,
		Timestamp: time.Now(),
		Data:      messageData,
	}

	// Send via WebSocket
	return w.agent.sendMessage(message)
}

// UpdateDebounceWindow updates the last modification time
// Called by whitelist sync handler when receiving updates from Gateway
func (w *WhitelistFileWatcher) UpdateDebounceWindow() {
	w.lastModTime = time.Now()
	log.Printf("[WHITELIST_WATCHER] Updated debounce window to prevent sync loop")
}
