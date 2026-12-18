package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// AGENT-SIDE WHITELIST SYNC HANDLER
// ============================================================================

// WhitelistEntry represents a whitelisted IP or CIDR subnet (agent-side)
type WhitelistEntry struct {
	ID            int64      `json:"id"`
	AgentID       string     `json:"agent_id"`
	IPAddress     string     `json:"ip_address"` // CIDR notation string
	CIDRNotation  string     `json:"cidr_notation"`
	WhitelistType string     `json:"whitelist_type"`
	Reason        *string    `json:"reason,omitempty"`
	CreatedBy     *string    `json:"created_by,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
	IsActive      bool       `json:"is_active"`
}

// WhitelistSyncCommand represents sync command from Gateway
type WhitelistSyncCommand struct {
	Command  string                 `json:"command"`
	SyncID   string                 `json:"sync_id"`
	Entries  []WhitelistEntry       `json:"entries"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// WhitelistSyncResponse represents sync response to Gateway
type WhitelistSyncResponse struct {
	AgentID        string  `json:"agent_id"`
	SyncID         string  `json:"sync_id"`
	Success        bool    `json:"success"`
	Error          *string `json:"error,omitempty"`
	EntriesWritten int     `json:"entries_written"`
	ParserLoaded   bool    `json:"parser_loaded"`
	ParserName     string  `json:"parser_name"`
	// SuricataHomeNet is the effective HOME_NET the agent applied (comma-joined
	// whitelist CIDRs), so the gateway can keep suricata_config.home_net accurate.
	SuricataHomeNet string `json:"suricata_home_net,omitempty"`
	// CrowdSecInstalled is false when the site has no CrowdSec: nothing was
	// written for it. Not an error for the automatic sync on every reconnect,
	// but a manual sync must not report the whitelist as applied.
	CrowdSecInstalled bool `json:"crowdsec_installed"`
}

// errWhitelistNoCrowdSec: the site has no CrowdSec, nothing was applied for
// it. The command result carries it as crowdsec_installed=false.
var errWhitelistNoCrowdSec = errors.New("CrowdSec is not installed on this agent")

// whitelistHostApplyEnabled gates the part of a whitelist sync that writes
// the live CrowdSec parser (fixed path) and reloads CrowdSec. Off in tests.
var whitelistHostApplyEnabled = !testing.Testing()

// ============================================================================
// SYNC COMMAND HANDLER
// ============================================================================

// handleWhitelistSync processes whitelist sync command from Gateway
func (w *WebSocketAgent) handleWhitelistSync(data map[string]interface{}) error {
	// Parse sync command
	syncCmd, err := w.parseWhitelistSyncCommand(data)
	if err != nil {
		return fmt.Errorf("failed to parse sync command: %w", err)
	}

	logger.Debug("Received sync command: syncID=%s, entries=%d",
		syncCmd.SyncID, len(syncCmd.Entries))

	// No CrowdSec on this site: write nothing under /etc/crowdsec and reload
	// nothing (both failed and were reported as success until v0.9.6.3);
	// still keep Suricata's HOME_NET in sync, which this command also does.
	if !isCrowdSecInstalled() {
		homeNet, _ := w.syncWhitelistHomeNet(syncCmd.Entries)
		logger.Info("Whitelist sync %s: CrowdSec is not installed on this agent, nothing applied for it", syncCmd.SyncID)
		w.sendWhitelistSyncResponse(&syncResponseParams{
			syncID:          syncCmd.SyncID,
			success:         true,
			suricataHomeNet: homeNet,
			crowdsecMissing: true,
		})
		return errWhitelistNoCrowdSec
	}

	// The rest writes the live CrowdSec parser and reloads CrowdSec: never
	// from a unit test (the parser path is fixed and real).
	if !whitelistHostApplyEnabled {
		return fmt.Errorf("whitelist apply disabled in tests")
	}

	// A sync that changes nothing must not reload CrowdSec. The gateway pushes a
	// whitelist sync on every agent reconnect, and a reload closes CrowdSec's
	// database for its duration, which makes any ban issued in that window fail
	// with "database is closed". Most syncs carry the identical entry set, so
	// skipping them removes the majority of those windows.
	if NewCrowdSecParserWriter().WhitelistParserUnchanged(syncCmd.Entries) {
		logger.Info("Whitelist sync %s: %d entries already applied, skipping rewrite and CrowdSec reload",
			syncCmd.SyncID, len(syncCmd.Entries))
		w.sendWhitelistSyncResponse(&syncResponseParams{
			syncID:         syncCmd.SyncID,
			success:        true,
			entriesWritten: len(syncCmd.Entries),
			parserLoaded:   true,
			parserName:     parserFileName,
		})
		return nil
	}

	// Write parser file
	parserName, entriesWritten, err := w.writeWhitelistParser(syncCmd.Entries)
	if err != nil {
		w.sendWhitelistSyncResponse(&syncResponseParams{
			syncID:         syncCmd.SyncID,
			success:        false,
			errorMsg:       err.Error(),
			entriesWritten: 0,
			parserLoaded:   false,
			parserName:     "",
		})
		return fmt.Errorf("failed to write parser: %w", err)
	}

	// Verify parser file
	parserLoaded, err := w.verifyWhitelistParser(parserName)
	if err != nil {
		logger.Error("Parser verification failed: %v", err)
		// Continue anyway - parser file was written
	}

	// Reload CrowdSec service. Without the reload the new whitelist is NOT in
	// effect, so this is reported as a failure (it was reported as success).
	crowdsecReloaded := true
	reloadErr := ""
	if err := w.reloadCrowdSecService(); err != nil {
		logger.Warning("CrowdSec reload failed: %v", err)
		crowdsecReloaded = false
		reloadErr = fmt.Sprintf("whitelist written but CrowdSec did not reload, it is not in effect: %v", err)
	}

	// Sync to bouncer exclude_cidrs (prevents bouncer from blocking whitelisted IPs)
	bouncerUpdated := false
	if err := w.syncWhitelistToBouncerExcludeCIDRs(syncCmd.Entries); err != nil {
		logger.Warning("Bouncer exclude_cidrs sync failed: %v", err)
	} else {
		bouncerUpdated = true
		logger.Debug("Bouncer exclude_cidrs updated successfully")
	}

	// Also sync to Suricata HOME_NET if Suricata is installed
	suricataHomeNet, suricataUpdated := w.syncWhitelistHomeNet(syncCmd.Entries)

	// Send success response (includes the effective HOME_NET so the gateway can
	// record it -- keeps the DB's suricata_config.home_net accurate).
	w.sendWhitelistSyncResponse(&syncResponseParams{
		syncID:          syncCmd.SyncID,
		success:         crowdsecReloaded,
		errorMsg:        reloadErr,
		entriesWritten:  entriesWritten,
		parserLoaded:    parserLoaded,
		parserName:      parserName,
		suricataHomeNet: suricataHomeNet,
	})

	logger.Debug("Sync completed: syncID=%s, entries=%d, parser=%s, crowdsec=%t, bouncer=%t, suricata=%t",
		syncCmd.SyncID, entriesWritten, parserName, crowdsecReloaded, bouncerUpdated, suricataUpdated)

	if reloadErr != "" {
		return fmt.Errorf("%s", reloadErr)
	}

	// Update file watcher debounce window to prevent sync loop
	// This prevents file watcher from detecting the file change we just made
	if w.whitelistFileWatcher != nil {
		w.whitelistFileWatcher.UpdateDebounceWindow()
	}

	return nil
}

// ============================================================================
// COMMAND PARSING
// ============================================================================

// parseWhitelistSyncCommand parses sync command from raw map
func (w *WebSocketAgent) parseWhitelistSyncCommand(data map[string]interface{}) (*WhitelistSyncCommand, error) {
	// Re-marshal and unmarshal for type safety
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var cmd WhitelistSyncCommand
	if err := json.Unmarshal(jsonData, &cmd); err != nil {
		return nil, fmt.Errorf("failed to unmarshal command: %w", err)
	}

	// SyncID is optional for fire-and-forget pattern
	// If not provided, generate one for logging purposes
	if cmd.SyncID == "" {
		cmd.SyncID = fmt.Sprintf("sync-%d", time.Now().UnixNano())
	}

	return &cmd, nil
}

// ============================================================================
// RESPONSE HANDLING
// ============================================================================

// sendWhitelistSyncResponse sends sync response back to Gateway
func (w *WebSocketAgent) sendWhitelistSyncResponse(params *syncResponseParams) {
	response := WhitelistSyncResponse{
		AgentID:         w.config.AgentID,
		SyncID:          params.syncID,
		Success:         params.success,
		EntriesWritten:  params.entriesWritten,
		ParserLoaded:    params.parserLoaded,
		ParserName:      params.parserName,
		SuricataHomeNet: params.suricataHomeNet,

		CrowdSecInstalled: !params.crowdsecMissing,
	}

	if !params.success && params.errorMsg != "" {
		response.Error = &params.errorMsg
	}

	// Send via WebSocket
	if err := w.sendWhitelistSyncResponseToGateway(response); err != nil {
		logger.Error("Failed to send response: %v", err)
	}
}

// syncResponseParams holds parameters for sync response
type syncResponseParams struct {
	syncID          string
	success         bool
	errorMsg        string
	entriesWritten  int
	parserLoaded    bool
	parserName      string
	suricataHomeNet string
	// crowdsecMissing: the site has no CrowdSec (reported as
	// crowdsec_installed=false). Zero value = installed, as before.
	crowdsecMissing bool
}

// sendWhitelistSyncResponseToGateway sends response via WebSocket
func (w *WebSocketAgent) sendWhitelistSyncResponseToGateway(response WhitelistSyncResponse) error {
	// Build response data
	responseData := map[string]interface{}{
		"agent_id":        response.AgentID,
		"sync_id":         response.SyncID,
		"success":         response.Success,
		"entries_written": response.EntriesWritten,
		"parser_loaded":   response.ParserLoaded,
		"parser_name":     response.ParserName,

		"crowdsec_installed": response.CrowdSecInstalled,
	}

	if response.SuricataHomeNet != "" {
		responseData["suricata_home_net"] = response.SuricataHomeNet
	}

	if response.Error != nil {
		responseData["error"] = *response.Error
	}

	// Send through the serialized queue (sendMessage -> prioritySendCh -> the
	// single writerLoop goroutine, which holds writeMutex). Writing to w.conn
	// directly here raced the writerLoop and crashed the agent with
	// "panic: concurrent write to websocket connection" — gorilla/websocket
	// forbids concurrent writers, so every send MUST go through sendMessage.
	return w.sendMessage(GatewayMessage{
		Type:      "whitelist_sync_response",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      responseData,
	})
}

// ============================================================================
// PARSER FILE OPERATIONS
// ============================================================================

// writeWhitelistParser writes whitelist entries to CrowdSec parser file
func (w *WebSocketAgent) writeWhitelistParser(entries []WhitelistEntry) (string, int, error) {
	parserWriter := NewCrowdSecParserWriter()
	return parserWriter.WriteWhitelistParser(entries)
}

// verifyWhitelistParser verifies parser file is valid
func (w *WebSocketAgent) verifyWhitelistParser(parserName string) (bool, error) {
	parserWriter := NewCrowdSecParserWriter()
	return parserWriter.VerifyParser(parserName)
}

// ============================================================================
// SERVICE MANAGEMENT
// ============================================================================
// Note: reloadCrowdSecService is already defined in crowdsec_settings_handler.go

// ============================================================================
// SURICATA WHITELIST SYNCHRONIZATION
// ============================================================================

// isSuricataInstalled checks if Suricata is installed on the system
func (w *WebSocketAgent) isSuricataInstalled() bool {
	// Check if suricata binary exists
	cmd := execCommand("which", "suricata") // #nosec G204
	if err := cmd.Run(); err != nil {
		return false
	}

	// Check if suricata service exists
	cmd = execCommand("systemctl", "list-unit-files", "suricata.service") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}

	return strings.Contains(string(output), "suricata.service")
}

// syncWhitelistToBouncerExcludeCIDRs syncs whitelist entries to the CrowdSec
// firewall bouncer's exclude_cidrs config. This prevents the bouncer from
// adding whitelisted IPs to the ipset blacklist, even if a decision exists
// (e.g. from CAPI community blocklists).
//
// The bouncer config is at /etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml.
// We read the file, update or insert the exclude_cidrs block, write it back,
// and restart the bouncer service.
func (w *WebSocketAgent) syncWhitelistToBouncerExcludeCIDRs(entries []WhitelistEntry) error {
	const bouncerConfig = "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"

	// Extract CIDRs from entries. Normalize a bare host to /32 or /128: the
	// firewall bouncer silently ignores a bare host IP in exclude_cidrs, which
	// would leave a whitelisted IP enforced (dropped) despite being whitelisted.
	var cidrs []string
	for _, entry := range entries {
		cidr := entry.CIDRNotation
		if cidr == "" {
			cidr = entry.IPAddress
		}
		if cidr != "" {
			cidrs = append(cidrs, security.NormalizeToCIDR(cidr))
		}
	}

	if len(cidrs) == 0 {
		return nil
	}

	// Read current config. Use readFileWithSudo (stdout only) rather than
	// CombinedOutput: this content is written straight back to the file, and on
	// a host whose hostname does not resolve, sudo prints "unable to resolve
	// host <name>" to stderr. CombinedOutput would fold that warning into the
	// config and persist it, prepending an invalid line that breaks the YAML
	// (and accumulating one more line on every sync).
	output, err := readFileWithSudo(bouncerConfig)
	if err != nil {
		return fmt.Errorf("failed to read bouncer config: %w", err)
	}

	configLines := strings.Split(string(output), "\n")
	var newLines []string
	skipExcludeCidrs := false

	// Remove existing exclude_cidrs block
	for _, line := range configLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "exclude_cidrs:" || trimmed == "# Privycs managed bouncer whitelist" {
			skipExcludeCidrs = true
			continue
		}
		if skipExcludeCidrs {
			if strings.HasPrefix(trimmed, "- ") || trimmed == "" {
				continue
			}
			skipExcludeCidrs = false
		}
		newLines = append(newLines, line)
	}

	// Find insertion point (after deny_log line)
	insertIdx := -1
	for i, line := range newLines {
		if strings.HasPrefix(strings.TrimSpace(line), "deny_log:") {
			insertIdx = i + 1
			break
		}
	}
	if insertIdx == -1 {
		// Fallback: insert after deny_action
		for i, line := range newLines {
			if strings.HasPrefix(strings.TrimSpace(line), "deny_action:") {
				insertIdx = i + 1
				break
			}
		}
	}
	if insertIdx == -1 {
		return fmt.Errorf("cannot find insertion point in bouncer config")
	}

	// Build exclude_cidrs block
	var block []string
	block = append(block, "# Privycs managed bouncer whitelist")
	block = append(block, "exclude_cidrs:")
	for _, cidr := range cidrs {
		block = append(block, fmt.Sprintf("  - \"%s\"", cidr))
	}

	// Insert block
	result := make([]string, 0, len(newLines)+len(block))
	result = append(result, newLines[:insertIdx]...)
	result = append(result, block...)
	result = append(result, newLines[insertIdx:]...)

	// Write back via temp file + sudo mv (unpredictable name prevents TOCTOU)
	newContent := strings.Join(result, "\n")
	tmpFile, err := os.CreateTemp("", "crowdsec-bouncer-*.yaml")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tempPath := tmpFile.Name()
	_ = tmpFile.Close()
	if err := writeFileWithSudo(tempPath, []byte(newContent), 0600); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	mvCmd := execCommand("mv", tempPath, bouncerConfig)
	if err := mvCmd.Run(); err != nil {
		return fmt.Errorf("failed to move config: %w", err)
	}

	// Restart bouncer to apply
	restartCmd := execCommand("systemctl", "restart", "crowdsec-firewall-bouncer")
	if err := restartCmd.Run(); err != nil {
		logger.Warning("Failed to restart bouncer (config written but not applied): %v", err)
	}

	logger.Debug("Bouncer exclude_cidrs updated with %d entries", len(cidrs))
	return nil
}

// syncWhitelistToSuricata syncs whitelist entries to Suricata HOME_NET
//
// Process:
// 1. Extract CIDR notations from whitelist entries
// 2. Format as comma-separated list
// 3. Call updateSuricataHomeNet() to update configuration
// 4. Return success/error
//
// Parameters:
//   - entries: Whitelist entries from Gateway
//
// Returns:
//   - error if sync fails, nil on success
//
// syncWhitelistToSuricata writes the whitelist CIDRs into Suricata HOME_NET and
// returns the effective HOME_NET string that was applied, so the gateway can
// record it in the DB (previously the DB's suricata_config.home_net drifted stale
// because the agent applied HOME_NET locally but never reported it back).
func (w *WebSocketAgent) syncWhitelistToSuricata(entries []WhitelistEntry) (string, error) {
	if len(entries) == 0 {
		logger.Debug("No whitelist entries to sync")
		return "", nil
	}

	// Extract CIDR notations from entries
	var cidrs []string
	for _, entry := range entries {
		if entry.CIDRNotation != "" {
			cidrs = append(cidrs, entry.CIDRNotation)
		}
	}

	if len(cidrs) == 0 {
		return "", fmt.Errorf("no valid CIDR notations found in whitelist entries")
	}

	// Format as comma-separated list for Suricata HOME_NET
	homeNet := strings.Join(cidrs, ",")

	logger.Debug("Updating HOME_NET with %d entries: %s", len(cidrs), homeNet)

	// Update Suricata HOME_NET configuration
	if err := updateSuricataHomeNet(homeNet); err != nil {
		return "", fmt.Errorf("failed to update Suricata HOME_NET: %w", err)
	}

	logger.Debug("Successfully synchronized %d entries to Suricata HOME_NET", len(cidrs))
	return homeNet, nil
}

// syncWhitelistHomeNet applies the whitelist to Suricata's HOME_NET when
// Suricata is installed and returns the effective HOME_NET (empty if none).
func (w *WebSocketAgent) syncWhitelistHomeNet(entries []WhitelistEntry) (string, bool) {
	if !w.isSuricataInstalled() {
		logger.Debug("Suricata not installed - skipping HOME_NET sync")
		return "", false
	}
	logger.Debug("Suricata detected - syncing to HOME_NET")
	hn, err := w.syncWhitelistToSuricata(entries)
	if err != nil {
		logger.Warning("Suricata HOME_NET sync failed: %v", err)
		return "", false
	}
	logger.Debug("Suricata HOME_NET updated successfully")
	return hn, true
}

// whitelistCommandResult maps the outcome of handleWhitelistSync to the
// command result the gateway's manual sync waits for. A site without CrowdSec
// is not a failed command (the automatic sync on reconnect must stay quiet),
// but it is reported as crowdsec_installed=false so a manual sync can say so.
func (w *WebSocketAgent) whitelistCommandResult(err error) *CommandResult {
	switch {
	case err == nil:
		return &CommandResult{Success: true, Result: "Whitelist sync initiated"}
	case errors.Is(err, errWhitelistNoCrowdSec):
		return &CommandResult{Success: true, Result: map[string]interface{}{"crowdsec_installed": false}}
	default:
		return &CommandResult{Success: false, Error: fmt.Sprintf("Whitelist sync failed: %v", err)}
	}
}
