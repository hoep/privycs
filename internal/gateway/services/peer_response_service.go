package services

import "database/sql"

// Peer response assembly shared by cmd/gateway's HandleGetPeers (list) and
// HandleGetPeer (single). Both scan a wide peer+interface+metrics row and build
// an identical 28-key base response map; this centralizes that base so the two
// handlers cannot drift. The handler-specific keys stay in the handlers:
// HandleGetPeers adds "mtu_warning" (needs the Gateway's mtuFragHandler, system
// -coupled); HandleGetPeer adds "obfuscation_overrides" (per-peer AWG JSONB).

// PeerRow is the typed target for the row scan -- replaces ~30 loose locals.
// Each handler scans its own query's columns into the matching fields (the two
// queries differ: the list query has InterfaceMTU, the single query has the
// obfuscation overrides which the handler scans separately). Fields the builder
// does not use (PresharedKeyEncrypted) are included so the scan has a target.
type PeerRow struct {
	ID                    int
	PeerName              string
	PublicKey             string
	AllowedIPsRaw         string
	Endpoint              sql.NullString
	PersistentKeepalive   int
	PresharedKeyEncrypted sql.NullString
	CreatedAt             interface{}
	UpdatedAt             interface{}
	PeerType              string
	UserID                *string
	WgInterfaceIP         sql.NullString
	PeerNetworks          sql.NullString
	ServerNetworks        sql.NullString
	InConfigFile          bool
	InterfaceID           int
	InterfaceName         string
	AgentID               string
	InterfaceStatus       string
	IsConnected           bool
	LastHandshakeTime     interface{}
	TransferRx            int64
	TransferTx            int64
	LatencyMs             float64
	HealthStatus          string
	ExpiresAt             sql.NullTime
	InterfaceRole         string
	DNSOnly               bool
	InterfaceAddress      string
	InterfaceMTU          int // list query only; 0 for the single-peer query
}

// BuildPeerBaseResponse builds the 28-key base response map common to both peer
// handlers, byte-identical to the original inline assembly. allowed_ips uses the
// JSON-or-CSV ParseAllowedIPsField; client_allowed_ips uses the peer-type/tunnel
// AllowedIPs computation; expires_at is nil unless the NullTime is valid. It does
// NOT include "mtu_warning" or "obfuscation_overrides" -- those are added by the
// respective handler.
func BuildPeerBaseResponse(row PeerRow) map[string]interface{} {
	peer := map[string]interface{}{
		"id":                   row.ID,
		"peer_name":            row.PeerName,
		"peer_type":            row.PeerType,
		"public_key":           row.PublicKey,
		"allowed_ips":          ParseAllowedIPsField(row.AllowedIPsRaw),
		"client_allowed_ips":   ComputeWGClientAllowedIPsBase(row.PeerType, row.InterfaceRole == "overlay_clients", row.ServerNetworks.String, row.InterfaceAddress),
		"wg_interface_ip":      row.WgInterfaceIP.String,
		"peer_networks":        row.PeerNetworks.String,
		"server_networks":      row.ServerNetworks.String,
		"endpoint":             row.Endpoint.String,
		"persistent_keepalive": row.PersistentKeepalive,
		"user_id":              row.UserID,
		"created_at":           row.CreatedAt,
		"updated_at":           row.UpdatedAt,
		"interface_id":         row.InterfaceID,
		"interface_name":       row.InterfaceName,
		"agent_id":             row.AgentID,
		"interface_status":     row.InterfaceStatus,
		"is_connected":         row.IsConnected,
		"in_config_file":       row.InConfigFile,
		"last_handshake_time":  row.LastHandshakeTime,
		"transfer_rx":          row.TransferRx,
		"transfer_tx":          row.TransferTx,
		"latency_ms":           row.LatencyMs,
		"health_status":        row.HealthStatus,
		"interface_role":       row.InterfaceRole,
		"expires_at":           nil,
		"dns_only":             row.DNSOnly,
	}
	if row.ExpiresAt.Valid {
		peer["expires_at"] = row.ExpiresAt.Time
	}
	return peer
}
