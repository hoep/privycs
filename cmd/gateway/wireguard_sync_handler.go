package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// LEGACY: WireGuard sync endpoint to receive encrypted keys from agents
// NOTE: This is now handled via WebSocket in websocket_agent.go
func wireGuardSyncHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate agent
	agentID := r.Header.Get("X-Agent-ID")
	if agentID == "" {
		http.Error(w, "Missing agent ID", http.StatusBadRequest)
		return
	}

	// Verify agent token
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !isValidAgentToken(agentID, token) {
		http.Error(w, "Invalid agent token", http.StatusUnauthorized)
		return
	}

	// Parse payload
	var payload InterfaceSyncPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Validate payload
	if payload.AgentID != agentID {
		http.Error(w, "Agent ID mismatch", http.StatusBadRequest)
		return
	}

	// Store encrypted interface data in database
	// NOTE: This now happens via WebSocket in handleWireGuardSync
	http.Error(w, "This endpoint is deprecated. Use WebSocket communication.", http.StatusNotImplemented)
	return

	// Log successful sync
	logInterfaceSync(agentID, payload.InterfaceName, len(payload.Peers))

	// Return success
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"message":   "Interface synced successfully",
		"timestamp": time.Now(),
	})
}

// InterfaceSyncPayload matches the agent payload structure
type InterfaceSyncPayload struct {
	AgentID             string            `json:"agent_id"`
	InterfaceName       string            `json:"interface_name"`
	InterfaceType       string            `json:"interface_type"`
	ListenPort          *int              `json:"listen_port"`
	PrivateKeyEncrypted string            `json:"private_key_encrypted"`
	PublicKey           string            `json:"public_key"`
	Address             []string          `json:"address"`
	DNS                 []string          `json:"dns"`
	MTU                 int               `json:"mtu"`
	PreUp               string            `json:"pre_up"`
	PostUp              string            `json:"post_up"`
	PreDown             string            `json:"pre_down"`
	PostDown            string            `json:"post_down"`
	ConfigFilePath      string            `json:"config_file_path"`
	ConfigFileMTime     int64             `json:"config_file_mtime"`
	Status              string            `json:"status"`
	Peers               []PeerSyncPayload `json:"peers"`
	Timestamp           time.Time         `json:"timestamp"`
}

type PeerSyncPayload struct {
	PublicKey             string     `json:"public_key"`
	PeerName              string     `json:"peer_name"`
	PresharedKeyEncrypted string     `json:"preshared_key_encrypted"`
	Endpoint              string     `json:"endpoint"`
	AllowedIPs            []string   `json:"allowed_ips"`
	PersistentKeepalive   *int       `json:"persistent_keepalive"`
	PeerType              string     `json:"peer_type"`
	LastHandshake         *time.Time `json:"last_handshake,omitempty"`
	RxBytes               int64      `json:"rx_bytes"`
	TxBytes               int64      `json:"tx_bytes"`
	IsConnected           bool       `json:"is_connected"`
	LatencyMs             *float64   `json:"latency_ms,omitempty"`
}

// Note: storeEncryptedInterface moved to websocket_agent.go as Gateway method
// to properly access g.dbManager database connection

// isValidAgentToken validates agent authentication token
func isValidAgentToken(agentID, token string) bool {
	// TODO: Implement proper token validation
	// For now, check if token matches expected format and agent exists
	expectedToken := fmt.Sprintf("agent_%s_token", agentID)
	return token == expectedToken
}

// logInterfaceSync logs successful interface synchronization
func logInterfaceSync(agentID, interfaceName string, peerCount int) {
	// TODO: Implement proper audit logging
	fmt.Printf("[SYNC] Agent %s synced interface %s with %d peers\n", 
		agentID, interfaceName, peerCount)
}

// addWireGuardSyncRoutes adds WireGuard sync endpoints to router
func addWireGuardSyncRoutes(router *mux.Router) {
	// Agent sync endpoint for encrypted keys
	router.HandleFunc("/api/v1/agent/wireguard/sync", wireGuardSyncHandler).Methods("POST")
	
	// Batch sync endpoint for multiple interfaces
	router.HandleFunc("/api/v1/agent/wireguard/sync/batch", wireGuardBatchSyncHandler).Methods("POST")
}

// LEGACY: wireGuardBatchSyncHandler handles batch sync of multiple interfaces
// NOTE: This is now handled via WebSocket in websocket_agent.go
func wireGuardBatchSyncHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate agent
	agentID := r.Header.Get("X-Agent-ID")
	if agentID == "" {
		http.Error(w, "Missing agent ID", http.StatusBadRequest)
		return
	}

	// Parse batch payload
	var payload struct {
		Interfaces []InterfaceSyncPayload `json:"interfaces"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Process each interface
	// NOTE: This now happens via WebSocket in handleWireGuardSync
	http.Error(w, "This endpoint is deprecated. Use WebSocket communication.", http.StatusNotImplemented)
}