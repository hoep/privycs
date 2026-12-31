package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// WEBSOCKET BROADCAST FOR WHITELIST UPDATES
// ============================================================================
// Simple broadcast to frontend - NO response handling from agent (fire-and-forget)

// broadcastWhitelistUpdate broadcasts whitelist changes to frontend clients
func (g *Gateway) broadcastWhitelistUpdate(agentID string, updateType string, entry *repository.WhitelistEntry) {
	message := map[string]interface{}{
		"type":        "whitelist_update",
		"agent_id":    agentID,
		"update_type": updateType, // "created", "updated", "deleted", "synced"
	}

	if entry != nil {
		message["entry"] = entry
	}

	// Broadcast to all connected frontends
	g.BroadcastToFrontendClients(message)

	logger.Info("[WHITELIST_WS] Broadcast update: agent=%s, type=%s", agentID, updateType)
}

// ============================================================================
// BIDIRECTIONAL SYNC - AGENT FILE WATCHER → GATEWAY
// ============================================================================

// WhitelistFileUpdateMessage represents file update from agent
type WhitelistFileUpdateMessage struct {
	AgentID        string                 `json:"agent_id"`
	FileModTime    time.Time              `json:"file_mod_time"`
	EntryCount     int                    `json:"entry_count"`
	Entries        []WhitelistFileEntry   `json:"entries"`
	ParserFilePath string                 `json:"parser_file_path"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// WhitelistFileEntry represents a parsed entry from whitelist YAML file
type WhitelistFileEntry struct {
	CIDRNotation string `json:"cidr_notation"`
	Reason       string `json:"reason"`
}

// handleWhitelistFileUpdate processes whitelist file changes from agent
// This is called when agent detects manual edits to /etc/crowdsec/parsers/.../privycs-whitelist.yaml
func (g *Gateway) handleWhitelistFileUpdate(agent *AgentConnection, msg GatewayMessage) {
	logger.Info("Processing whitelist file update from agent %s", agent.ID)

	// Parse message data
	fileUpdate, err := g.parseWhitelistFileUpdateMessage(msg.Data)
	if err != nil {
		logger.Error("Failed to parse whitelist file update message: %v", err)
		return
	}

	// The site is known from its login; the message may carry another id, for
	// example from a copied configuration.
	fileUpdate.AgentID = agent.ID

	logger.Info("Agent %s reported %d whitelist entries from file (modified: %s)",
		fileUpdate.AgentID, fileUpdate.EntryCount, fileUpdate.FileModTime.Format(time.RFC3339))

	// Merge file entries with database
	if err := g.mergeWhitelistFileEntries(fileUpdate); err != nil {
		logger.Error("Failed to merge whitelist file entries: %v", err)
		return
	}

	logger.Info("Successfully merged %d whitelist entries from agent %s file update",
		fileUpdate.EntryCount, fileUpdate.AgentID)

	// Broadcast update to frontend
	g.broadcastWhitelistUpdate(fileUpdate.AgentID, "file_sync", nil)
}

// parseWhitelistFileUpdateMessage parses raw message data into struct
func (g *Gateway) parseWhitelistFileUpdateMessage(data map[string]interface{}) (*WhitelistFileUpdateMessage, error) {
	// Re-marshal and unmarshal for type safety
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal data: %w", err)
	}

	var fileUpdate WhitelistFileUpdateMessage
	if err := json.Unmarshal(jsonData, &fileUpdate); err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	return &fileUpdate, nil
}

// mergeWhitelistFileEntries merges file entries with database
// Strategy: Mark DB entries as source='gateway', new file entries as source='manual'
func (g *Gateway) mergeWhitelistFileEntries(fileUpdate *WhitelistFileUpdateMessage) error {
	repo := repository.NewWhitelistRepository(g.dbManager.GetDB)

	// Get existing DB entries for this agent
	dbEntries, err := repo.GetAllEntries(context.Background(), fileUpdate.AgentID)
	if err != nil {
		return fmt.Errorf("failed to get DB entries: %w", err)
	}

	// Build map of existing DB entries by CIDR
	dbEntriesMap := make(map[string]*repository.WhitelistEntry)
	for i := range dbEntries {
		entry := &dbEntries[i]
		dbEntriesMap[security.NormalizeToCIDR(entry.CIDRNotation)] = entry
	}

	// Track entries to add (new from file)
	var entriesToAdd []WhitelistFileEntry

	// Process each file entry
	for _, fileEntry := range fileUpdate.Entries {
		// The file always has a prefix, the database a bare address as entered.
		fileEntry.CIDRNotation = security.NormalizeToCIDR(fileEntry.CIDRNotation)
		if dbEntry, exists := dbEntriesMap[fileEntry.CIDRNotation]; exists {
			// Entry exists in DB - update source to 'manual' if needed
			if dbEntry.Source == nil || *dbEntry.Source != "manual" {
				source := "manual"
				if err := repo.UpdateEntrySource(context.Background(), dbEntry.ID, source); err != nil {
					logger.Warning("Failed to update entry source: %v", err)
				}
			}
			// Remove from map (mark as processed)
			delete(dbEntriesMap, fileEntry.CIDRNotation)
		} else {
			// New entry from file - add to DB as source='manual'
			entriesToAdd = append(entriesToAdd, fileEntry)
		}
	}

	// Remaining entries in dbEntriesMap were removed from file
	// Mark them as source='gateway' or delete them based on policy
	for _, dbEntry := range dbEntriesMap {
		// Policy: Keep DB entries but mark as source='gateway' (they were added via UI)
		// They won't be written to file unless explicitly synced again
		source := "gateway"
		if err := repo.UpdateEntrySource(context.Background(), dbEntry.ID, source); err != nil {
			logger.Warning("Failed to update entry source for removed file entry: %v", err)
		}
	}

	// Add new entries from file
	username := "file_sync"
	for _, fileEntry := range entriesToAdd {
		entry := &repository.WhitelistEntry{
			AgentID:       fileUpdate.AgentID,
			IPAddress:     fileEntry.CIDRNotation,
			CIDRNotation:  fileEntry.CIDRNotation,
			WhitelistType: determineWhitelistType(fileEntry.CIDRNotation),
			Reason:        &fileEntry.Reason,
			CreatedBy:     &username,
			CreatedAt:     fileUpdate.FileModTime,
			IsActive:      true,
			Source:        stringPtr("manual"),
			SyncStatus:    stringPtr("synced"),
		}

		if err := repo.CreateEntry(context.Background(), entry); err != nil {
			logger.Warning("Failed to create entry from file: %v", err)
			continue
		}

		logger.Info("Added new whitelist entry from file: %s (reason: %s)",
			fileEntry.CIDRNotation, fileEntry.Reason)
	}

	logger.Info("Merge completed: %d entries added from file, %d entries marked as gateway-only",
		len(entriesToAdd), len(dbEntriesMap))

	return nil
}

// determineWhitelistType determines if CIDR is single IP or subnet
func determineWhitelistType(cidr string) string {
	if cidr == "" {
		return "cidr"
	}

	// Check if it's a single IP (ends with /32 for IPv4 or /128 for IPv6)
	if cidr[len(cidr)-3:] == "/32" || cidr[len(cidr)-4:] == "/128" {
		return "ip"
	}

	// Check if no CIDR suffix (single IP without mask)
	hasSlash := false
	for _, c := range cidr {
		if c == '/' {
			hasSlash = true
			break
		}
	}

	if !hasSlash {
		return "ip"
	}

	return "cidr"
}

// stringPtr returns pointer to string
func stringPtr(s string) *string {
	return &s
}
