package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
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
}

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

	log.Printf("[WHITELIST_SYNC] Received sync command: syncID=%s, entries=%d",
		syncCmd.SyncID, len(syncCmd.Entries))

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
		log.Printf("[WHITELIST_SYNC_ERROR] Parser verification failed: %v", err)
		// Continue anyway - parser file was written
	}

	// Reload CrowdSec service
	if err := w.reloadCrowdSecService(); err != nil {
		log.Printf("[WHITELIST_SYNC_WARN] CrowdSec reload failed: %v", err)
		// Continue anyway - parser file is written
	}

	// Send success response
	w.sendWhitelistSyncResponse(&syncResponseParams{
		syncID:         syncCmd.SyncID,
		success:        true,
		errorMsg:       "",
		entriesWritten: entriesWritten,
		parserLoaded:   parserLoaded,
		parserName:     parserName,
	})

	log.Printf("[WHITELIST_SYNC] Sync completed: syncID=%s, entries=%d, parser=%s",
		syncCmd.SyncID, entriesWritten, parserName)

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
		AgentID:        w.config.AgentID,
		SyncID:         params.syncID,
		Success:        params.success,
		EntriesWritten: params.entriesWritten,
		ParserLoaded:   params.parserLoaded,
		ParserName:     params.parserName,
	}

	if !params.success && params.errorMsg != "" {
		response.Error = &params.errorMsg
	}

	// Send via WebSocket
	if err := w.sendWhitelistSyncResponseToGateway(response); err != nil {
		log.Printf("[WHITELIST_SYNC_ERROR] Failed to send response: %v", err)
	}
}

// syncResponseParams holds parameters for sync response
type syncResponseParams struct {
	syncID         string
	success        bool
	errorMsg       string
	entriesWritten int
	parserLoaded   bool
	parserName     string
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
	}

	if response.Error != nil {
		responseData["error"] = *response.Error
	}

	// Wrap in Gateway message format
	message := map[string]interface{}{
		"type": "whitelist_sync_response",
		"data": responseData,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal response: %w", err)
	}

	if w.conn != nil {
		if err := w.conn.WriteMessage(1, jsonData); err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}
	}

	return nil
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
