package main

import (
	"database/sql"
	"time"
)

// ShieldConnection represents an active overlay client connection
type ShieldConnection struct {
	ID                    int       `json:"id"`
	PeerID                int       `json:"peer_id"`
	PeerName              string    `json:"peer_name"`
	PeerPublicKey         string    `json:"peer_public_key"`
	PeerType              string    `json:"peer_type"`
	ClientProtocol        string    `json:"client_protocol"` // "wireguard" or "openvpn"
	InterfaceID           int       `json:"interface_id"`
	AgentID               string    `json:"agent_id"`
	InterfaceName         string    `json:"interface_name"`
	InterfaceRole         string    `json:"interface_role"`
	ClientIP              string    `json:"client_ip"`
	ClientCountry         string    `json:"client_country_name"`
	ClientCountryCode     string    `json:"client_country_code"`
	ClientCity            string    `json:"client_city"`
	ClientLatitude        float64   `json:"client_latitude"`
	ClientLongitude       float64   `json:"client_longitude"`
	ExitPeerID            int       `json:"exit_peer_id"`
	ExitPeerName          string    `json:"exit_peer_name"`
	ExitCountry           string    `json:"exit_country_name"`
	ExitCountryCode       string    `json:"exit_country_code"`
	ExitCity              string    `json:"exit_city"`
	ExitLatitude          float64   `json:"exit_latitude"`
	ExitLongitude         float64   `json:"exit_longitude"`
	ConnectionStatus      string    `json:"connection_status"`
	LatencyMs             float64   `json:"latency_ms"`
	BandwidthUpMbps       float64   `json:"bandwidth_up_mbps"`
	BandwidthDownMbps     float64   `json:"bandwidth_down_mbps"`
	PacketLoss            float64   `json:"packet_loss_percent"`
	RoutingPolicy         string    `json:"routing_policy"`
	RoutingVia            string    `json:"routing_via"`
	ConnectedAt           time.Time `json:"connected_at"`
	LastHandshake         time.Time `json:"last_handshake"`
	UpdatedAt             time.Time `json:"updated_at"`
	LatencyQuality        string    `json:"latency_quality"`
	SecondsSinceHandshake int       `json:"seconds_since_handshake"`
	// ProviderInterfaceID is the interface whose exits the client can use.
	ProviderInterfaceID int `json:"overlay_provider_interface_id"`
	// ObfuscationEnabled mirrors the parent WireGuard interface's
	// obfuscation_enabled flag. True means the shielded client connects
	// via an awg-quick interface — UI swaps the WireGuard logo for the
	// AmneziaWG one. Always false for OpenVPN/IPSec shields.
	ObfuscationEnabled bool `json:"obfuscation_enabled"`
}

// shieldConnectionDB is for scanning nullable database columns
type shieldConnectionDB struct {
	ID                    int
	PeerID                int
	PeerName              string
	PeerPublicKey         string
	ClientProtocol        string
	ClientIP              string
	ClientCountryCode     string
	ClientCountry         string
	ClientCity            string
	ClientLatitude        sql.NullFloat64
	ClientLongitude       sql.NullFloat64
	ExitPeerID            sql.NullInt32
	ExitPeerName          string
	ExitCountryCode       string
	ExitCountry           string
	ExitCity              string
	ExitLatitude          sql.NullFloat64
	ExitLongitude         sql.NullFloat64
	ConnectionStatus      string
	LatencyMs             sql.NullFloat64
	BandwidthUpMbps       sql.NullFloat64
	BandwidthDownMbps     sql.NullFloat64
	PacketLoss            sql.NullFloat64
	RoutingPolicy         string
	RoutingVia            string
	InterfaceName         string
	InterfaceRole         string
	ConnectedAt           time.Time
	LastHandshake         time.Time
	UpdatedAt             time.Time
	LatencyQuality        string
	SecondsSinceHandshake int
	PeerType              string
	ObfuscationEnabled    bool
	InterfaceID           int
	AgentID               string
	ProviderInterfaceID   int
}

// toShieldConnection converts DB struct with NullFloat64 to API struct
func (db *shieldConnectionDB) toShieldConnection() ShieldConnection {
	return ShieldConnection{
		ID:                    db.ID,
		PeerID:                db.PeerID,
		PeerName:              db.PeerName,
		PeerPublicKey:         db.PeerPublicKey,
		PeerType:              db.PeerType,
		ClientProtocol:        db.ClientProtocol,
		InterfaceID:           db.InterfaceID,
		AgentID:               db.AgentID,
		ProviderInterfaceID:   db.ProviderInterfaceID,
		InterfaceName:         db.InterfaceName,
		InterfaceRole:         db.InterfaceRole,
		ClientIP:              db.ClientIP,
		ClientCountry:         db.ClientCountry,
		ClientCountryCode:     db.ClientCountryCode,
		ClientCity:            db.ClientCity,
		ClientLatitude:        db.ClientLatitude.Float64,
		ClientLongitude:       db.ClientLongitude.Float64,
		ExitPeerID:            int(db.ExitPeerID.Int32),
		ExitPeerName:          db.ExitPeerName,
		ExitCountry:           db.ExitCountry,
		ExitCountryCode:       db.ExitCountryCode,
		ExitCity:              db.ExitCity,
		ExitLatitude:          db.ExitLatitude.Float64,
		ExitLongitude:         db.ExitLongitude.Float64,
		ConnectionStatus:      db.ConnectionStatus,
		LatencyMs:             db.LatencyMs.Float64,
		BandwidthUpMbps:       db.BandwidthUpMbps.Float64,
		BandwidthDownMbps:     db.BandwidthDownMbps.Float64,
		PacketLoss:            db.PacketLoss.Float64,
		RoutingPolicy:         db.RoutingPolicy,
		RoutingVia:            db.RoutingVia,
		ConnectedAt:           db.ConnectedAt,
		LastHandshake:         db.LastHandshake,
		UpdatedAt:             db.UpdatedAt,
		LatencyQuality:        db.LatencyQuality,
		SecondsSinceHandshake: db.SecondsSinceHandshake,
		ObfuscationEnabled:    db.ObfuscationEnabled,
	}
}

// ExitPoint represents an available VPN exit point
type ExitPoint struct {
	ID            int     `json:"id"`
	PeerName      string  `json:"peer_name"`
	AgentID       string  `json:"agent_id"`
	CountryCode   string  `json:"country_code"`
	CountryName   string  `json:"country_name"`
	City          string  `json:"city"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	ActiveClients int     `json:"active_clients"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	Status        string  `json:"status"`
}
