package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// SystemAgentManager handles system agent detection and management
type SystemAgentManager struct {
	gateway *Gateway
}

// NewSystemAgentManager creates a new system agent manager
func NewSystemAgentManager(g *Gateway) *SystemAgentManager {
	return &SystemAgentManager{
		gateway: g,
	}
}

// InitializeSystemAgent detects and initializes the system agent
// This is called during gateway startup to determine if the gateway
// server itself should be treated as an agent (hybrid/standalone mode)
func (sam *SystemAgentManager) InitializeSystemAgent() error {
	hostname, err := os.Hostname()
	if err != nil {
		logger.Warning("Failed to get hostname for system agent detection: %v", err)
		hostname = "unknown"
	}

	logger.Info("Initializing system agent detection for hostname: %s", hostname)

	// Check if a local agent is already connected with this hostname
	localAgent := sam.findLocalAgent(hostname)

	if localAgent != nil {
		// Hybrid mode: Local agent exists and is connected
		logger.Info("System agent detected: Hybrid mode - Local agent '%s' found", localAgent.ID)
		sam.markAsSystemAgent(localAgent)
		return nil
	}

	// Standalone mode: No local agent connected
	// Check if CrowdSec is installed locally (indicator that we need security management)
	if sam.isCrowdSecInstalled() {
		logger.Info("System agent detected: Standalone mode - CrowdSec found locally, creating virtual system agent")
		return sam.createVirtualSystemAgent(hostname)
	}

	logger.Info("No system agent required - Gateway is management-only (no local security tools detected)")
	return nil
}

// findLocalAgent searches for an agent with the given hostname
func (sam *SystemAgentManager) findLocalAgent(hostname string) *AgentConnection {
	sam.gateway.agentsMutex.RLock()
	defer sam.gateway.agentsMutex.RUnlock()

	for _, agent := range sam.gateway.agents {
		// Match by hostname or location field
		if agent.Location == hostname || agent.Hostname == hostname {
			logger.Debug("Found local agent: %s with hostname: %s", agent.ID, agent.Location)
			return agent
		}
	}

	return nil
}

// markAsSystemAgent marks an existing agent as the system agent
func (sam *SystemAgentManager) markAsSystemAgent(agent *AgentConnection) {
	agent.IsSystemAgent = true
	agent.DeploymentMode = "hybrid" // Gateway + Agent on same server
	// Only adopt Location as the display hostname when it is actually set; the
	// co-located agent connects with an empty Location, and blindly copying it
	// wiped a valid hostname and broke re-detection on the next connect.
	if agent.Location != "" {
		agent.Hostname = agent.Location
	}

	logger.Info("Marked agent '%s' as system agent (hybrid deployment mode)", agent.ID)

	// Broadcast update to frontend
	sam.gateway.broadcastServerCount()
}

// createVirtualSystemAgent creates a virtual system agent for standalone gateway
func (sam *SystemAgentManager) createVirtualSystemAgent(hostname string) error {
	// Create virtual agent connection (no WebSocket, local operations only)
	systemAgent := &AgentConnection{
		ID:             "privycs-system",
		Location:       hostname,
		Hostname:       hostname,
		Authenticated:  true,
		IsSystemAgent:  true,
		DeploymentMode: "local", // Standalone gateway with local security tools
		Conn:           nil,     // No WebSocket for local operations
		LatestMetrics:  make(map[string]interface{}),
		SystemMetrics:  make(map[string]interface{}),
		VPNMetrics:     make(map[string]interface{}),
	}

	// Register virtual system agent
	sam.gateway.agentsMutex.Lock()
	sam.gateway.agents[systemAgent.ID] = systemAgent
	sam.gateway.agentsMutex.Unlock()

	logger.Info("Created virtual system agent 'privycs-system' for hostname: %s (standalone mode)", hostname)

	// Broadcast update to frontend
	sam.gateway.broadcastServerCount()

	return nil
}

// isCrowdSecInstalled checks if CrowdSec is installed on the local system
func (sam *SystemAgentManager) isCrowdSecInstalled() bool {
	// Check for cscli binary (CrowdSec CLI tool)
	cmd := execCommand("which", "cscli")
	if err := cmd.Run(); err == nil {
		logger.Debug("CrowdSec detected: cscli binary found")
		return true
	}

	// Check for crowdsec service
	cmd = execCommand("systemctl", "is-active", "crowdsec")
	output, err := cmd.CombinedOutput()
	if err == nil && strings.TrimSpace(string(output)) == "active" {
		logger.Debug("CrowdSec detected: systemd service active")
		return true
	}

	// Check for CrowdSec config directory
	if _, err := os.Stat("/etc/crowdsec"); err == nil {
		logger.Debug("CrowdSec detected: config directory exists")
		return true
	}

	return false
}

// IsSystemAgent checks if a given agent ID is the system agent
func (sam *SystemAgentManager) IsSystemAgent(agentID string) bool {
	sam.gateway.agentsMutex.RLock()
	defer sam.gateway.agentsMutex.RUnlock()

	agent, exists := sam.gateway.agents[agentID]
	if !exists {
		return false
	}

	return agent.IsSystemAgent
}

// IsLocalAgent checks if agent operations should be performed locally
func (sam *SystemAgentManager) IsLocalAgent(agentID string) bool {
	sam.gateway.agentsMutex.RLock()
	defer sam.gateway.agentsMutex.RUnlock()

	agent, exists := sam.gateway.agents[agentID]
	if !exists {
		return false
	}

	// Local if it's a system agent or deployment mode is local/hybrid
	return agent.IsSystemAgent || agent.DeploymentMode == "local" || agent.DeploymentMode == "hybrid"
}

// GetSystemAgentID returns the ID of the system agent if it exists
func (sam *SystemAgentManager) GetSystemAgentID() string {
	sam.gateway.agentsMutex.RLock()
	defer sam.gateway.agentsMutex.RUnlock()

	for agentID, agent := range sam.gateway.agents {
		if agent.IsSystemAgent {
			return agentID
		}
	}

	return ""
}

// HandleLocalConfig handles configuration changes for local/system agents
// This performs direct file operations instead of WebSocket commands
func (sam *SystemAgentManager) HandleLocalConfig(agentID string, configType string, config map[string]interface{}) error {
	if !sam.IsLocalAgent(agentID) {
		return fmt.Errorf("agent %s is not a local agent", agentID)
	}

	logger.Info("Handling local config for system agent %s: type=%s", agentID, configType)

	switch configType {
	case "crowdsec_whitelist":
		return sam.handleLocalWhitelistConfig(agentID, config)
	case "suricata_config":
		return sam.handleLocalSuricataConfig(agentID, config)
	default:
		return fmt.Errorf("unsupported config type for local agent: %s", configType)
	}
}

// handleLocalWhitelistConfig updates CrowdSec whitelist file locally
func (sam *SystemAgentManager) handleLocalWhitelistConfig(agentID string, config map[string]interface{}) error {
	// This will call the same logic that agents use for whitelist file updates
	// but executed locally on the gateway server
	logger.Info("Updating local CrowdSec whitelist for system agent %s", agentID)

	// Snapshot time taken BEFORE the entries are read: only entries that existed
	// now can be confirmed as applied (see recordLocalWhitelistSync).
	snapshotAt := time.Now()

	// Get whitelist entries from database
	rows, err := repository.NewSuricataAutoBanSQL(sam.gateway.connectionPool.GetDB()).
		ListWhitelistByAgentRows(context.Background(), agentID)
	if err != nil {
		return fmt.Errorf("failed to query whitelist entries: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	// Parse entries into repository.WhitelistEntry structs (matching agent-side struct)
	var entries []LocalWhitelistEntry
	for rows.Next() {
		var entry LocalWhitelistEntry
		var reason, createdBy *string

		if err := rows.Scan(&entry.ID, &entry.IPAddress, &entry.CIDRNotation,
			&entry.WhitelistType, &reason, &createdBy, &entry.CreatedAt); err != nil {
			logger.Warning("Failed to scan whitelist entry: %v", err)
			continue
		}

		entry.Reason = reason
		entry.CreatedBy = createdBy
		entry.IsActive = true

		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to query whitelist entries: %w", err)
	}

	logger.Info("Found %d whitelist entries for local system agent", len(entries))

	// Reloading CrowdSec closes its database for the duration of the reload --
	// 13 to 43 seconds on a host carrying the CPUQuota=15% drop-in -- and any
	// auto-ban issued in that window fails with "database is closed". This path
	// runs for the gateway's own host (the privycs-system pseudo agent) and used
	// to rewrite the parser and reload on every sync, including the many that
	// carry an unchanged entry set. Skip those.
	crowdsecReloaded := true

	if sam.localWhitelistParserUnchanged(entries) {
		logger.Info("Local whitelist already matches the parser file (%d entries): skipping rewrite and CrowdSec reload", len(entries))
	} else {
		parserName, entriesWritten, err := sam.writeLocalWhitelistParser(entries)
		if err != nil {
			sam.gateway.recordLocalWhitelistSync(agentID, snapshotAt, 0, err, false)
			return fmt.Errorf("failed to write parser file: %w", err)
		}

		logger.Info("Successfully wrote %d whitelist entries to parser %s", entriesWritten, parserName)

		// Reload CrowdSec service to apply changes
		if err := sam.reloadLocalCrowdSecService(); err != nil {
			logger.Warning("Failed to reload CrowdSec service: %v", err)
			crowdsecReloaded = false
			// Don't fail - parser file is written, reload may work on next CrowdSec restart
		}
	}

	// Also sync to Suricata HOME_NET if Suricata is installed
	suricataUpdated := false
	if sam.isSuricataInstalled() {
		logger.Info("Suricata detected - syncing whitelist to HOME_NET")
		effectiveHomeNet, err := sam.syncWhitelistToLocalSuricata(entries)
		if err != nil {
			logger.Warning("Failed to sync whitelist to Suricata HOME_NET: %v", err)
			// Don't fail - not critical
		} else {
			suricataUpdated = true
			logger.Info("Successfully synchronized whitelist to Suricata HOME_NET")
			// Record the effective HOME_NET back to the DB. The local agent applies
			// the whitelist via file ops (no WS response carries it back like a
			// remote agent), so without this suricata_config.home_net drifts stale.
			// Only records what was actually applied -- never invents config.
			if effectiveHomeNet != "" && sam.gateway != nil {
				sam.gateway.persistEffectiveSuricataHomeNet(agentID, effectiveHomeNet)
			}
		}
	} else {
		logger.Info("Suricata not installed - skipping HOME_NET sync")
	}

	// Sync to bouncer exclude_cidrs (prevents bouncer from blocking whitelisted IPs)
	bouncerUpdated := false
	if err := sam.syncWhitelistToLocalBouncerExcludeCIDRs(entries); err != nil {
		logger.Warning("Failed to sync whitelist to bouncer exclude_cidrs: %v", err)
	} else {
		bouncerUpdated = true
		logger.Info("Successfully synchronized whitelist to bouncer exclude_cidrs")
	}

	logger.Info("Whitelist sync completed: crowdsec=%t, suricata=%t, bouncer=%t", crowdsecReloaded, suricataUpdated, bouncerUpdated)
	sam.gateway.recordLocalWhitelistSync(agentID, snapshotAt, len(entries), nil, crowdsecReloaded)
	return nil
}

// LocalWhitelistEntry represents a whitelist entry for local file writing
type LocalWhitelistEntry struct {
	ID            int64
	IPAddress     string
	CIDRNotation  string
	WhitelistType string
	Reason        *string
	CreatedBy     *string
	CreatedAt     string
	IsActive      bool
}

// writeLocalWhitelistParser writes whitelist entries to local CrowdSec parser file
func (sam *SystemAgentManager) writeLocalWhitelistParser(entries []LocalWhitelistEntry) (string, int, error) {
	parserDir := localWhitelistParserDir
	parserFileName := localWhitelistParserFileName
	parserPath := fmt.Sprintf("%s/%s", parserDir, parserFileName)

	// Rendered through the same helper the change check uses, so the two can
	// never disagree about whether the file needs rewriting.
	yamlContent := buildLocalWhitelistYAML(entries)

	// Ensure parser directory exists
	if err := os.MkdirAll(parserDir, 0750); err != nil {
		return "", 0, fmt.Errorf("failed to create parser directory: %w", err)
	}

	// Write to temp file first
	tempPath := fmt.Sprintf("/tmp/privycs-whitelist-%d.yaml", os.Getpid())

	if err := os.WriteFile(tempPath, []byte(yamlContent), 0600); err != nil {
		return "", 0, fmt.Errorf("failed to write temp file: %w", err)
	}
	defer func() {
		if err := os.Remove(tempPath); err != nil && !os.IsNotExist(err) {
			logger.Warning("Failed to remove temp file: %v", err)
		}
	}()

	// Move to final location with sudo
	// #nosec G204 -- tempPath is constructed from os.Getpid(), parserPath is predefined constant path
	cmd := execCommand("sudo", "mv", tempPath, parserPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", 0, fmt.Errorf("sudo mv failed: %w - output: %s", err, string(output))
	}

	// Set correct permissions
	// #nosec G204 -- parserPath is predefined constant path
	cmd = execCommand("sudo", "chmod", "644", parserPath)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to chmod parser file: %v", err)
	}

	logger.Info("Wrote %d entries to %s", len(entries), parserPath)
	return parserFileName, len(entries), nil
}

// generateWhitelistParserYAML + escapeYAMLString moved to internal/gateway/services
// (services.BuildWhitelistParserYAML / services.EscapeYAMLString);
// writeLocalWhitelistParser maps LocalWhitelistEntry rows onto the flat
// services.WhitelistParserEntry projection and passes os.Getenv("TZ") in.

const (
	localWhitelistParserDir      = "/etc/crowdsec/parsers/s02-enrich"
	localWhitelistParserFileName = "privycs-whitelist.yaml"
)

// buildLocalWhitelistYAML renders the parser file content for these entries.
// Shared by the writer and the change check so the two can never disagree about
// what "unchanged" means.
func buildLocalWhitelistYAML(entries []LocalWhitelistEntry) string {
	parserEntries := make([]services.WhitelistParserEntry, 0, len(entries))
	for _, e := range entries {
		reason := ""
		if e.Reason != nil {
			reason = *e.Reason
		}
		parserEntries = append(parserEntries, services.WhitelistParserEntry{CIDR: e.CIDRNotation, Reason: reason})
	}
	return services.BuildWhitelistParserYAML(os.Getenv("TZ"), parserEntries)
}

// localWhitelistParserUnchanged reports whether the parser file already holds
// exactly what these entries would render to.
//
// A read failure answers false: writing and reloading is the safe direction,
// because a stale whitelist leaves a legitimate peer banned, which is worse
// than one superfluous reload.
func (sam *SystemAgentManager) localWhitelistParserUnchanged(entries []LocalWhitelistEntry) bool {
	path := fmt.Sprintf("%s/%s", localWhitelistParserDir, localWhitelistParserFileName)
	existing, err := os.ReadFile(path) // #nosec G304 -- fixed internal parser path
	if err != nil {
		return false
	}
	return string(existing) == buildLocalWhitelistYAML(entries)
}

// reloadLocalCrowdSecService reloads CrowdSec service to apply parser changes
func (sam *SystemAgentManager) reloadLocalCrowdSecService() error {
	cmd := execCommand("sudo", "systemctl", "reload", "crowdsec")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl reload failed: %w - output: %s", err, string(output))
	}

	logger.Info("CrowdSec service reloaded successfully")
	return nil
}

// handleLocalSuricataConfig updates Suricata configuration locally
func (sam *SystemAgentManager) handleLocalSuricataConfig(agentID string, config map[string]interface{}) error {
	logger.Info("Updating local Suricata config for system agent %s", agentID)
	// TODO: Implement Suricata config update logic
	return nil
}

// OnAgentConnected is called when an agent successfully connects
// Implements smart merge: if a real local agent connects, remove virtual system agent
func (sam *SystemAgentManager) OnAgentConnected(agent *AgentConnection) {
	if agent == nil {
		return
	}

	// Get gateway hostname
	gatewayHostname, err := os.Hostname()
	if err != nil {
		logger.Warning("Failed to get gateway hostname for agent connection check: %v", err)
		return
	}

	// Check if this agent is running on the gateway server (local agent).
	//
	// Location and Hostname are unreliable here: the co-located agent connects with
	// an empty Location and a Hostname that is the agent ID ("agent-privycs-dev"),
	// not the machine hostname ("privycs-dev"), so both direct comparisons miss and
	// the local agent was mislabelled "Remote" in the UI. The enrollment convention --
	// agent id = "agent-" + hostname -- is the deterministic anchor, so match on that
	// too.
	//
	// This function must be called on EVERY (re)connect, and RegisterAgent does so
	// unconditionally. It used to be gated on isNewAgent, which made this whole
	// condition unreachable after the first connect: RegisterAgent replaces the map
	// entry with a fresh AgentConnection whose flags are zero, so every reconnect
	// silently downgraded the local agent back to "Remote". Fixing the condition
	// while it was never re-evaluated is why this bug appeared to keep returning.
	// Pinned by TestRegisterAgentReconnectKeepsLocalAgentClassified.
	isLocalAgent := agent.Location == gatewayHostname ||
		agent.Hostname == gatewayHostname ||
		agent.ID == "agent-"+gatewayHostname

	if !isLocalAgent {
		// This is a remote agent, no action needed
		return
	}

	logger.Info("Local agent detected: %s (hostname: %s matches gateway: %s)", agent.ID, agent.Location, gatewayHostname)

	// Check if a virtual system agent exists
	sam.gateway.agentsMutex.Lock()
	virtualAgent, hasVirtualAgent := sam.gateway.agents["privycs-system"]
	sam.gateway.agentsMutex.Unlock()

	if hasVirtualAgent && virtualAgent != nil && virtualAgent.Conn == nil {
		// Virtual system agent exists (no WebSocket connection = virtual)
		logger.Info("Virtual system agent detected - switching to hybrid mode with real agent %s", agent.ID)

		// Remove virtual system agent
		sam.gateway.agentsMutex.Lock()
		delete(sam.gateway.agents, "privycs-system")
		newCount := len(sam.gateway.agents)
		sam.gateway.agentsMutex.Unlock()

		logger.Info("Removed virtual system agent 'privycs-system'")

		// CRITICAL FIX: Update connected agents count after removing virtual agent
		if sam.gateway.systemMetricsChecker != nil {
			sam.gateway.systemMetricsChecker.UpdateConnectedAgents(newCount)
		}
	}

	// Mark real agent as system agent (hybrid mode)
	agent.IsSystemAgent = true
	agent.DeploymentMode = "hybrid" // Gateway + Agent on same server
	// Only adopt Location as the display hostname when it is actually set; the
	// co-located agent connects with an empty Location, and blindly copying it
	// wiped a valid hostname and broke re-detection on the next connect.
	if agent.Location != "" {
		agent.Hostname = agent.Location
	}

	logger.Info("Marked agent '%s' as system agent (hybrid deployment mode)", agent.ID)

	// Broadcast update to frontend
	sam.gateway.broadcastServerCount()
}

// GetDeploymentMode returns the current deployment mode
func (sam *SystemAgentManager) GetDeploymentMode() string {
	sam.gateway.agentsMutex.RLock()
	defer sam.gateway.agentsMutex.RUnlock()

	for _, agent := range sam.gateway.agents {
		if agent.IsSystemAgent {
			return agent.DeploymentMode
		}
	}

	return "unknown"
}

// ============================================================================
// SURICATA WHITELIST SYNC (LOCAL SYSTEM AGENT)
// ============================================================================

// isSuricataInstalled checks if Suricata is installed on the local system
func (sam *SystemAgentManager) isSuricataInstalled() bool {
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

// syncWhitelistToLocalSuricata syncs whitelist entries to local Suricata HOME_NET.
// On success it returns the effective HOME_NET it applied (comma-joined CIDRs), so
// the caller can record reality back to the DB -- the local-agent counterpart to
// the remote agent's WhitelistSyncResponse.SuricataHomeNet. Returns "" on no-op.
func (sam *SystemAgentManager) syncWhitelistToLocalSuricata(entries []LocalWhitelistEntry) (string, error) {
	if len(entries) == 0 {
		logger.Info("No whitelist entries to sync to Suricata")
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

	logger.Info("Updating Suricata HOME_NET with %d entries", len(cidrs))

	// Update Suricata HOME_NET configuration via local system command
	if err := sam.updateLocalSuricataHomeNet(homeNet); err != nil {
		return "", fmt.Errorf("failed to update Suricata HOME_NET: %w", err)
	}

	logger.Info("Successfully synchronized %d entries to Suricata HOME_NET", len(cidrs))
	return homeNet, nil
}

// updateLocalSuricataHomeNet updates the HOME_NET configuration in suricata.yaml
func (sam *SystemAgentManager) updateLocalSuricataHomeNet(homeNet string) error {
	suricataConfigPath := "/etc/suricata/suricata.yaml"

	// Read current configuration
	content, err := os.ReadFile(suricataConfigPath)
	if err != nil {
		return fmt.Errorf("failed to read suricata config: %w", err)
	}

	// Update HOME_NET in configuration
	updatedContent, err := sam.updateHomeNetInYAML(string(content), homeNet)
	if err != nil {
		return fmt.Errorf("failed to update HOME_NET in config: %w", err)
	}

	// Loading the rules again takes minutes on a small host, and Suricata is
	// restarted if it takes too long.
	if updatedContent == string(content) {
		logger.Info("Suricata HOME_NET is current, Suricata is not reloaded")
		return nil
	}

	// Write updated configuration using sudo
	tempPath := fmt.Sprintf("/tmp/suricata-config-%d.yaml", os.Getpid())
	if err := os.WriteFile(tempPath, []byte(updatedContent), 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	defer func() {
		if err := os.Remove(tempPath); err != nil && !os.IsNotExist(err) {
			logger.Warning("Failed to remove temp file: %v", err)
		}
	}()

	// Move to final location with sudo
	cmd := execCommand("sudo", "cp", tempPath, suricataConfigPath) // #nosec G204
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to copy config with sudo: %w\nOutput: %s", err, string(output))
	}

	// Reload Suricata service
	cmd = execCommand("sudo", "systemctl", "reload", "suricata") // #nosec G204
	if _, err := cmd.CombinedOutput(); err != nil {
		// Try restart as fallback
		cmd = execCommand("sudo", "systemctl", "restart", "suricata") // #nosec G204
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("failed to reload/restart Suricata: %w\nOutput: %s", err, string(output))
		}
	}

	logger.Info("Successfully updated and reloaded Suricata")
	return nil
}

// updateHomeNetInYAML updates the HOME_NET value in YAML content
func (sam *SystemAgentManager) updateHomeNetInYAML(yamlContent, homeNet string) (string, error) {
	lines := strings.Split(yamlContent, "\n")
	updated := false
	inVarsSection := false
	inAddressGroupsSection := false

	// Format home_net value as YAML array: "[network1,network2]"
	homeNetValue := fmt.Sprintf("\"[%s]\"", homeNet)

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Track YAML sections
		switch {
		case strings.HasPrefix(trimmedLine, "vars:"):
			inVarsSection = true
			inAddressGroupsSection = false
		case inVarsSection && strings.HasPrefix(trimmedLine, "address-groups:"):
			inAddressGroupsSection = true
		case inVarsSection && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t"):
			// Exited vars section
			inVarsSection = false
			inAddressGroupsSection = false
		}

		// Update HOME_NET line
		if inAddressGroupsSection && strings.Contains(trimmedLine, "HOME_NET:") {
			// Preserve indentation
			indentation := strings.Repeat(" ", len(line)-len(strings.TrimLeft(line, " \t")))
			lines[i] = fmt.Sprintf("%sHOME_NET: %s", indentation, homeNetValue)
			updated = true
			break
		}
	}

	if !updated {
		return "", fmt.Errorf("HOME_NET setting not found in configuration")
	}

	return strings.Join(lines, "\n"), nil
}

// syncWhitelistToLocalBouncerExcludeCIDRs updates the CrowdSec firewall bouncer
// config with exclude_cidrs from the whitelist entries.
func (sam *SystemAgentManager) syncWhitelistToLocalBouncerExcludeCIDRs(entries []LocalWhitelistEntry) error {
	const bouncerConfig = "/etc/crowdsec/bouncers/crowdsec-firewall-bouncer.yaml"

	// Extract CIDRs. Normalize a bare host to /32 or /128: the firewall bouncer
	// silently ignores a bare host IP in exclude_cidrs, which would leave a
	// whitelisted IP enforced (dropped) despite being whitelisted.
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

	// Read current config
	data, err := os.ReadFile(bouncerConfig)
	if err != nil {
		// Try with sudo
		cmd := execCommand("sudo", "cat", bouncerConfig)
		out, cmdErr := cmd.CombinedOutput()
		if cmdErr != nil {
			return fmt.Errorf("failed to read bouncer config: %w", err)
		}
		data = out
	}

	configLines := strings.Split(string(data), "\n")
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

	// Insert
	result := make([]string, 0, len(newLines)+len(block))
	result = append(result, newLines[:insertIdx]...)
	result = append(result, block...)
	result = append(result, newLines[insertIdx:]...)

	// Write via temp + sudo mv
	newContent := strings.Join(result, "\n")
	tempPath := fmt.Sprintf("/tmp/crowdsec-bouncer-%d.yaml", time.Now().Unix())
	if err := os.WriteFile(tempPath, []byte(newContent), 0600); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	mvCmd := execCommand("sudo", "mv", tempPath, bouncerConfig)
	if err := mvCmd.Run(); err != nil {
		return fmt.Errorf("failed to move bouncer config: %w", err)
	}

	// Restart bouncer
	restartCmd := execCommand("sudo", "systemctl", "restart", "crowdsec-firewall-bouncer")
	if err := restartCmd.Run(); err != nil {
		logger.Warning("Failed to restart bouncer: %v", err)
	}

	logger.Info("Bouncer exclude_cidrs updated with %d entries", len(cidrs))
	return nil
}
