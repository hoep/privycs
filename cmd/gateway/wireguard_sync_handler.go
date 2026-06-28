package main

import (
	"time"
)

// InterfaceSyncPayload matches the agent payload structure
type InterfaceSyncPayload struct {
	AgentID             string            `json:"agent_id"`
	InterfaceName       string            `json:"interface_name"`
	InterfaceType       string            `json:"interface_type"`           // Legacy: kept for backward compatibility
	InterfaceRole       string            `json:"interface_role,omitempty"` // NEW: server, routing, overlay
	InterfaceMode       string            `json:"interface_mode,omitempty"` // NEW: server, client, hybrid
	ListenPort          *int              `json:"listen_port"`
	PrivateKeyEncrypted string            `json:"private_key_encrypted"`
	PublicKey           string            `json:"public_key"`
	Address             []string          `json:"address"`
	DNS                 []string          `json:"dns"`
	MTU                 int               `json:"mtu"`
	PreUp               []string          `json:"pre_up"`
	PostUp              []string          `json:"post_up"`
	PreDown             []string          `json:"pre_down"`
	PostDown            []string          `json:"post_down"`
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
