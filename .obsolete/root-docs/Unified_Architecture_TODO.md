# Unified Architecture - Implementation TODO

**Version:** 1.0.0
**Datum:** 2026-01-10
**Status:** IMPLEMENTATION READY
**Basierend auf:** Unified_Architecture_Implementation.md

---

## PHASE 1: DATABASE FOUNDATION (Woche 1)

### 1.1 Migration: 080_unified_vpn_views.sql

**Datei:** `migrations/080_unified_vpn_views.sql`

```sql
-- ============================================================================
-- UNIFIED VPN VIEWS - Protocol-agnostic interface and connection views
-- ============================================================================

-- 1. Unified VPN Interfaces View
CREATE OR REPLACE VIEW unified_vpn_interfaces AS

-- WireGuard Interfaces
SELECT
    'wireguard'::text AS protocol,
    wi.id,
    wi.agent_id,
    wi.interface_name,
    wi.interface_type,
    wi.interface_role,
    wi.interface_mode,
    wi.listen_port,
    wi.address AS network_address,
    NULL::text AS server_network,
    wi.dns_servers AS dns,
    wi.mtu,
    wi.private_key IS NOT NULL AS has_private_key,
    wi.public_key,
    wi.status,
    wi.overlay_provider_interface_id,
    wi.overlay_routing_policy,
    wi.autostart,
    (SELECT COUNT(*) FROM wireguard_peers wp WHERE wp.interface_id = wi.id) AS connection_count,
    (SELECT COUNT(*) FROM wireguard_peers wp WHERE wp.interface_id = wi.id AND wp.is_connected = true) AS connected_count,
    wi.created_at,
    wi.updated_at
FROM wireguard_interfaces wi

UNION ALL

-- OpenVPN Interfaces
SELECT
    'openvpn'::text AS protocol,
    oi.id,
    oi.agent_id,
    oi.interface_name,
    oi.interface_type,
    oi.interface_role,
    oi.interface_mode,
    oi.listen_port,
    NULL::text AS network_address,
    oi.server_network,
    oi.push_dns AS dns,
    NULL::integer AS mtu,
    oi.ca_id IS NOT NULL AS has_private_key,
    NULL::text AS public_key,
    oi.status,
    oi.overlay_provider_interface_id,
    oi.overlay_routing_policy,
    oi.autostart,
    (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id) AS connection_count,
    (SELECT COUNT(*) FROM openvpn_clients oc WHERE oc.interface_id = oi.id AND oc.is_connected = true) AS connected_count,
    oi.created_at,
    oi.updated_at
FROM openvpn_interfaces oi;

-- 2. Unified VPN Connections View (Peers + Clients)
CREATE OR REPLACE VIEW unified_vpn_connections AS

-- WireGuard Peers
SELECT
    'wireguard'::text AS protocol,
    wp.id,
    wp.interface_id,
    wi.interface_name,
    wi.agent_id,
    wp.peer_name AS connection_name,
    wp.public_key AS identifier,
    NULL::text AS certificate_cn,
    wp.endpoint,
    wp.allowed_ips AS assigned_networks,
    wp.persistent_keepalive,
    wp.is_connected,
    wp.last_handshake_time,
    wp.transfer_rx,
    wp.transfer_tx,
    wp.routing_provider_peer_id,
    wp.routing_policy,
    wp.created_at,
    wp.updated_at
FROM wireguard_peers wp
JOIN wireguard_interfaces wi ON wp.interface_id = wi.id

UNION ALL

-- OpenVPN Clients
SELECT
    'openvpn'::text AS protocol,
    oc.id,
    oc.interface_id,
    oi.interface_name,
    oi.agent_id,
    oc.client_name AS connection_name,
    NULL::text AS identifier,
    oc.cert_cn AS certificate_cn,
    oc.real_address AS endpoint,
    oc.assigned_ip AS assigned_networks,
    NULL::integer AS persistent_keepalive,
    oc.is_connected,
    oc.connected_since AS last_handshake_time,
    oc.bytes_received AS transfer_rx,
    oc.bytes_sent AS transfer_tx,
    oc.routing_provider_peer_id,
    oc.routing_policy,
    oc.created_at,
    oc.updated_at
FROM openvpn_clients oc
JOIN openvpn_interfaces oi ON oc.interface_id = oi.id;

-- 3. Indexes for unified queries
CREATE INDEX IF NOT EXISTS idx_wi_agent_id ON wireguard_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_wi_status ON wireguard_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_wi_role ON wireguard_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_oi_agent_id ON openvpn_interfaces(agent_id);
CREATE INDEX IF NOT EXISTS idx_oi_status ON openvpn_interfaces(status);
CREATE INDEX IF NOT EXISTS idx_oi_role ON openvpn_interfaces(interface_role);
CREATE INDEX IF NOT EXISTS idx_wp_connected ON wireguard_peers(is_connected);
CREATE INDEX IF NOT EXISTS idx_oc_connected ON openvpn_clients(is_connected);
```

**TODO Checklist:**
- [x] Migration-Datei erstellen (080_unified_vpn_views.sql)
- [x] Migration testen (up) - Applied successfully, views working
- [ ] Performance-Test mit 1000+ Interfaces

---

## PHASE 1: GATEWAY TYPES (Woche 1)

### 1.2 Unified Types: cmd/gateway/unified_vpn_types.go

**Datei:** `cmd/gateway/unified_vpn_types.go`

```go
package main

import "time"

// ============================================================================
// UNIFIED VPN TYPES - Protocol-agnostic request/response structures
// ============================================================================

// --- Response Types ---

// UnifiedVPNInterface represents any VPN interface (WireGuard, OpenVPN, IPSec)
type UnifiedVPNInterface struct {
    ID                        int        `json:"id"`
    Protocol                  string     `json:"protocol"` // wireguard, openvpn, ipsec
    AgentID                   string     `json:"agent_id"`
    InterfaceName             string     `json:"interface_name"`
    InterfaceType             string     `json:"interface_type"`
    InterfaceRole             string     `json:"interface_role"`
    InterfaceMode             string     `json:"interface_mode"`
    ListenPort                int        `json:"listen_port"`
    NetworkAddress            *string    `json:"network_address,omitempty"`
    ServerNetwork             *string    `json:"server_network,omitempty"`
    DNS                       *string    `json:"dns,omitempty"`
    MTU                       *int       `json:"mtu,omitempty"`
    Status                    string     `json:"status"`
    Autostart                 bool       `json:"autostart"`
    ConnectionCount           int        `json:"connection_count"`
    ConnectedCount            int        `json:"connected_count"`

    // Overlay fields
    OverlayProviderInterfaceID *int      `json:"overlay_provider_interface_id,omitempty"`
    OverlayRoutingPolicy       *string   `json:"overlay_routing_policy,omitempty"`

    // Protocol-specific config (polymorphic)
    ProtocolConfig            interface{} `json:"protocol_config,omitempty"`

    CreatedAt                 time.Time  `json:"created_at"`
    UpdatedAt                 time.Time  `json:"updated_at"`
}

// UnifiedVPNConnection represents any VPN connection (Peer or Client)
type UnifiedVPNConnection struct {
    ID                        int        `json:"id"`
    Protocol                  string     `json:"protocol"`
    InterfaceID               int        `json:"interface_id"`
    InterfaceName             string     `json:"interface_name"`
    AgentID                   string     `json:"agent_id"`
    ConnectionName            string     `json:"connection_name"`
    Identifier                *string    `json:"identifier,omitempty"`      // WG: public_key
    CertificateCN             *string    `json:"certificate_cn,omitempty"`  // OVPN: cert CN
    Endpoint                  *string    `json:"endpoint,omitempty"`
    AssignedNetworks          *string    `json:"assigned_networks,omitempty"`
    PersistentKeepalive       *int       `json:"persistent_keepalive,omitempty"`
    IsConnected               bool       `json:"is_connected"`
    LastHandshake             *time.Time `json:"last_handshake,omitempty"`
    TransferRX                int64      `json:"transfer_rx"`
    TransferTX                int64      `json:"transfer_tx"`

    // Routing fields
    RoutingProviderPeerID     *int       `json:"routing_provider_peer_id,omitempty"`
    RoutingPolicy             *string    `json:"routing_policy,omitempty"`

    // Protocol-specific config
    ProtocolConfig            interface{} `json:"protocol_config,omitempty"`

    CreatedAt                 time.Time  `json:"created_at"`
    UpdatedAt                 time.Time  `json:"updated_at"`
}

// --- Request Types ---

// CreateUnifiedInterfaceRequest - Create new VPN interface
type CreateUnifiedInterfaceRequest struct {
    Protocol                  string                 `json:"protocol" validate:"required,oneof=wireguard openvpn ipsec"`
    AgentID                   string                 `json:"agent_id" validate:"required"`
    InterfaceName             string                 `json:"interface_name" validate:"required,max=15"`
    InterfaceRole             string                 `json:"interface_role" validate:"required,oneof=server client relay"`
    InterfaceMode             string                 `json:"interface_mode" validate:"required"`
    ListenPort                int                    `json:"listen_port" validate:"min=1,max=65535"`
    Autostart                 bool                   `json:"autostart"`

    // Protocol-specific configuration
    ProtocolConfig            map[string]interface{} `json:"protocol_config"`
}

// UpdateUnifiedInterfaceRequest - Update existing interface
type UpdateUnifiedInterfaceRequest struct {
    InterfaceName             *string                `json:"interface_name,omitempty"`
    InterfaceRole             *string                `json:"interface_role,omitempty"`
    InterfaceMode             *string                `json:"interface_mode,omitempty"`
    ListenPort                *int                   `json:"listen_port,omitempty"`
    Autostart                 *bool                  `json:"autostart,omitempty"`
    ProtocolConfig            map[string]interface{} `json:"protocol_config,omitempty"`
}

// CreateUnifiedConnectionRequest - Create new connection (peer/client)
type CreateUnifiedConnectionRequest struct {
    ConnectionName            string                 `json:"connection_name" validate:"required"`

    // WireGuard-specific
    PublicKey                 *string                `json:"public_key,omitempty"`
    AllowedIPs                *string                `json:"allowed_ips,omitempty"`
    Endpoint                  *string                `json:"endpoint,omitempty"`
    PersistentKeepalive       *int                   `json:"persistent_keepalive,omitempty"`

    // OpenVPN-specific
    GenerateCertificate       *bool                  `json:"generate_certificate,omitempty"`

    // Routing
    RoutingProviderPeerID     *int                   `json:"routing_provider_peer_id,omitempty"`
    RoutingPolicy             *string                `json:"routing_policy,omitempty"`

    // Protocol-specific extras
    ProtocolConfig            map[string]interface{} `json:"protocol_config,omitempty"`
}

// UpdateUnifiedConnectionRequest - Update existing connection
type UpdateUnifiedConnectionRequest struct {
    ConnectionName            *string                `json:"connection_name,omitempty"`
    AllowedIPs                *string                `json:"allowed_ips,omitempty"`
    Endpoint                  *string                `json:"endpoint,omitempty"`
    PersistentKeepalive       *int                   `json:"persistent_keepalive,omitempty"`
    RoutingProviderPeerID     *int                   `json:"routing_provider_peer_id,omitempty"`
    RoutingPolicy             *string                `json:"routing_policy,omitempty"`
    ProtocolConfig            map[string]interface{} `json:"protocol_config,omitempty"`
}

// --- List Response Types ---

// UnifiedInterfaceListResponse - Paginated interface list
type UnifiedInterfaceListResponse struct {
    Interfaces  []UnifiedVPNInterface `json:"interfaces"`
    Total       int                   `json:"total"`
    Page        int                   `json:"page"`
    PageSize    int                   `json:"page_size"`
    TotalPages  int                   `json:"total_pages"`
}

// UnifiedConnectionListResponse - Paginated connection list
type UnifiedConnectionListResponse struct {
    Connections []UnifiedVPNConnection `json:"connections"`
    Total       int                    `json:"total"`
    Page        int                    `json:"page"`
    PageSize    int                    `json:"page_size"`
    TotalPages  int                    `json:"total_pages"`
}

// --- Filter Types ---

// UnifiedInterfaceFilter - Query filters for interfaces
type UnifiedInterfaceFilter struct {
    Protocol      *string `json:"protocol,omitempty"`
    AgentID       *string `json:"agent_id,omitempty"`
    Role          *string `json:"role,omitempty"`
    Status        *string `json:"status,omitempty"`
    Search        *string `json:"search,omitempty"`
    Page          int     `json:"page"`
    PageSize      int     `json:"page_size"`
}

// UnifiedConnectionFilter - Query filters for connections
type UnifiedConnectionFilter struct {
    Protocol      *string `json:"protocol,omitempty"`
    InterfaceID   *int    `json:"interface_id,omitempty"`
    AgentID       *string `json:"agent_id,omitempty"`
    IsConnected   *bool   `json:"is_connected,omitempty"`
    Search        *string `json:"search,omitempty"`
    Page          int     `json:"page"`
    PageSize      int     `json:"page_size"`
}

// --- Protocol-Specific Config Types ---

// WireGuardInterfaceConfig - WireGuard-specific interface config
type WireGuardInterfaceConfig struct {
    PrivateKey    string  `json:"private_key,omitempty"`
    PublicKey     string  `json:"public_key,omitempty"`
    Address       string  `json:"address"`
    DNSServers    *string `json:"dns_servers,omitempty"`
    MTU           *int    `json:"mtu,omitempty"`
    PostUp        *string `json:"post_up,omitempty"`
    PostDown      *string `json:"post_down,omitempty"`
}

// OpenVPNInterfaceConfig - OpenVPN-specific interface config
type OpenVPNInterfaceConfig struct {
    CAID              int     `json:"ca_id"`
    ServerCertID      *int    `json:"server_cert_id,omitempty"`
    Protocol          string  `json:"protocol"` // udp, tcp
    Cipher            string  `json:"cipher"`
    Auth              string  `json:"auth"`
    TLSAuth           bool    `json:"tls_auth"`
    Compression       *string `json:"compression,omitempty"`
    MaxClients        int     `json:"max_clients"`
    DuplicateCN       bool    `json:"duplicate_cn"`
    ClientToClient    bool    `json:"client_to_client"`
    PushRoutes        *string `json:"push_routes,omitempty"`
    PushDNS           *string `json:"push_dns,omitempty"`
}

// WireGuardConnectionConfig - WireGuard peer-specific config
type WireGuardConnectionConfig struct {
    PublicKey           string  `json:"public_key"`
    PresharedKey        *string `json:"preshared_key,omitempty"`
    AllowedIPs          string  `json:"allowed_ips"`
    Endpoint            *string `json:"endpoint,omitempty"`
    PersistentKeepalive *int    `json:"persistent_keepalive,omitempty"`
}

// OpenVPNConnectionConfig - OpenVPN client-specific config
type OpenVPNConnectionConfig struct {
    CertificateCN     string  `json:"certificate_cn"`
    CertificateSerial *string `json:"certificate_serial,omitempty"`
    CCDConfig         *string `json:"ccd_config,omitempty"`
    StaticIP          *string `json:"static_ip,omitempty"`
}
```

**TODO Checklist:**
- [x] Types-Datei erstellen (unified_vpn_types.go)
- [x] Validation-Tags hinzufuegen
- [ ] JSON-Serialisierung testen

---

## PHASE 1: GATEWAY REPOSITORY (Woche 1-2)

### 1.3 Repository: cmd/gateway/unified_vpn_repository.go

**Datei:** `cmd/gateway/unified_vpn_repository.go`

```go
package main

import (
    "context"
    "database/sql"
    "fmt"
)

// UnifiedVPNRepository provides unified access to VPN data
type UnifiedVPNRepository struct {
    db *sql.DB
}

// NewUnifiedVPNRepository creates a new repository instance
func NewUnifiedVPNRepository(db *sql.DB) *UnifiedVPNRepository {
    return &UnifiedVPNRepository{db: db}
}

// --- Interface Queries ---

// ListInterfaces returns paginated list of all VPN interfaces
func (r *UnifiedVPNRepository) ListInterfaces(ctx context.Context, filter UnifiedInterfaceFilter) (*UnifiedInterfaceListResponse, error) {
    // Query unified_vpn_interfaces view with filters
    query := `
        SELECT protocol, id, agent_id, interface_name, interface_type,
               interface_role, interface_mode, listen_port, network_address,
               server_network, dns, mtu, status, overlay_provider_interface_id,
               overlay_routing_policy, autostart, connection_count, connected_count,
               created_at, updated_at
        FROM unified_vpn_interfaces
        WHERE 1=1
    `
    args := []interface{}{}
    argIndex := 1

    if filter.Protocol != nil {
        query += fmt.Sprintf(" AND protocol = $%d", argIndex)
        args = append(args, *filter.Protocol)
        argIndex++
    }
    if filter.AgentID != nil {
        query += fmt.Sprintf(" AND agent_id = $%d", argIndex)
        args = append(args, *filter.AgentID)
        argIndex++
    }
    if filter.Role != nil {
        query += fmt.Sprintf(" AND interface_role = $%d", argIndex)
        args = append(args, *filter.Role)
        argIndex++
    }
    if filter.Status != nil {
        query += fmt.Sprintf(" AND status = $%d", argIndex)
        args = append(args, *filter.Status)
        argIndex++
    }
    if filter.Search != nil && *filter.Search != "" {
        query += fmt.Sprintf(" AND interface_name ILIKE $%d", argIndex)
        args = append(args, "%"+*filter.Search+"%")
        argIndex++
    }

    // Count total
    countQuery := "SELECT COUNT(*) FROM (" + query + ") AS filtered"
    var total int
    if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
        return nil, fmt.Errorf("count query failed: %w", err)
    }

    // Add pagination
    query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
    args = append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, fmt.Errorf("list query failed: %w", err)
    }
    defer rows.Close()

    interfaces := []UnifiedVPNInterface{}
    for rows.Next() {
        var iface UnifiedVPNInterface
        if err := rows.Scan(
            &iface.Protocol, &iface.ID, &iface.AgentID, &iface.InterfaceName,
            &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
            &iface.ListenPort, &iface.NetworkAddress, &iface.ServerNetwork,
            &iface.DNS, &iface.MTU, &iface.Status, &iface.OverlayProviderInterfaceID,
            &iface.OverlayRoutingPolicy, &iface.Autostart, &iface.ConnectionCount,
            &iface.ConnectedCount, &iface.CreatedAt, &iface.UpdatedAt,
        ); err != nil {
            return nil, fmt.Errorf("scan failed: %w", err)
        }
        interfaces = append(interfaces, iface)
    }

    totalPages := (total + filter.PageSize - 1) / filter.PageSize

    return &UnifiedInterfaceListResponse{
        Interfaces: interfaces,
        Total:      total,
        Page:       filter.Page,
        PageSize:   filter.PageSize,
        TotalPages: totalPages,
    }, nil
}

// GetInterface returns a single interface by protocol and ID
func (r *UnifiedVPNRepository) GetInterface(ctx context.Context, protocol string, id int) (*UnifiedVPNInterface, error) {
    query := `
        SELECT protocol, id, agent_id, interface_name, interface_type,
               interface_role, interface_mode, listen_port, network_address,
               server_network, dns, mtu, status, overlay_provider_interface_id,
               overlay_routing_policy, autostart, connection_count, connected_count,
               created_at, updated_at
        FROM unified_vpn_interfaces
        WHERE protocol = $1 AND id = $2
    `
    var iface UnifiedVPNInterface
    err := r.db.QueryRowContext(ctx, query, protocol, id).Scan(
        &iface.Protocol, &iface.ID, &iface.AgentID, &iface.InterfaceName,
        &iface.InterfaceType, &iface.InterfaceRole, &iface.InterfaceMode,
        &iface.ListenPort, &iface.NetworkAddress, &iface.ServerNetwork,
        &iface.DNS, &iface.MTU, &iface.Status, &iface.OverlayProviderInterfaceID,
        &iface.OverlayRoutingPolicy, &iface.Autostart, &iface.ConnectionCount,
        &iface.ConnectedCount, &iface.CreatedAt, &iface.UpdatedAt,
    )
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, fmt.Errorf("get interface failed: %w", err)
    }
    return &iface, nil
}

// --- Connection Queries ---

// ListConnections returns paginated list of all VPN connections
func (r *UnifiedVPNRepository) ListConnections(ctx context.Context, filter UnifiedConnectionFilter) (*UnifiedConnectionListResponse, error) {
    query := `
        SELECT protocol, id, interface_id, interface_name, agent_id,
               connection_name, identifier, certificate_cn, endpoint,
               assigned_networks, persistent_keepalive, is_connected,
               last_handshake_time, transfer_rx, transfer_tx,
               routing_provider_peer_id, routing_policy, created_at, updated_at
        FROM unified_vpn_connections
        WHERE 1=1
    `
    args := []interface{}{}
    argIndex := 1

    if filter.Protocol != nil {
        query += fmt.Sprintf(" AND protocol = $%d", argIndex)
        args = append(args, *filter.Protocol)
        argIndex++
    }
    if filter.InterfaceID != nil {
        query += fmt.Sprintf(" AND interface_id = $%d", argIndex)
        args = append(args, *filter.InterfaceID)
        argIndex++
    }
    if filter.AgentID != nil {
        query += fmt.Sprintf(" AND agent_id = $%d", argIndex)
        args = append(args, *filter.AgentID)
        argIndex++
    }
    if filter.IsConnected != nil {
        query += fmt.Sprintf(" AND is_connected = $%d", argIndex)
        args = append(args, *filter.IsConnected)
        argIndex++
    }
    if filter.Search != nil && *filter.Search != "" {
        query += fmt.Sprintf(" AND connection_name ILIKE $%d", argIndex)
        args = append(args, "%"+*filter.Search+"%")
        argIndex++
    }

    // Count and paginate (same pattern as ListInterfaces)
    // ... implementation similar to above ...

    return nil, nil // TODO: implement
}

// GetConnection returns a single connection by protocol and ID
func (r *UnifiedVPNRepository) GetConnection(ctx context.Context, protocol string, id int) (*UnifiedVPNConnection, error) {
    // Similar to GetInterface
    return nil, nil // TODO: implement
}

// GetInterfaceConnections returns all connections for a specific interface
func (r *UnifiedVPNRepository) GetInterfaceConnections(ctx context.Context, protocol string, interfaceID int) ([]UnifiedVPNConnection, error) {
    // Query connections filtered by interface
    return nil, nil // TODO: implement
}
```

**TODO Checklist:**
- [x] Repository-Datei erstellen (unified_vpn_repository.go)
- [x] ListInterfaces implementieren
- [x] GetInterface implementieren
- [x] ListConnections implementieren
- [x] GetConnection implementieren
- [x] GetInterfaceConnections implementieren
- [ ] Unit Tests schreiben

---

## PHASE 1: GATEWAY API ROUTES (Woche 2)

### 1.4 API Routes: cmd/gateway/unified_vpn_api_routes.go

**Datei:** `cmd/gateway/unified_vpn_api_routes.go`

```go
package main

import (
    "github.com/gorilla/mux"
)

// RegisterUnifiedVPNRoutes registers all unified VPN API routes
func (g *Gateway) RegisterUnifiedVPNRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
    // Middleware wrapper - MATCHING EXISTING PATTERN from openvpn_api_routes.go
    wrap := func(handler http.HandlerFunc) http.Handler {
        return authMiddleware.CORSMiddleware(
            authMiddleware.SecurityHeadersMiddleware(
                authMiddleware.RateLimitMiddleware(
                    authMiddleware.RequireAuthentication(handler))))
    }

    // =========================================================================
    // UNIFIED INTERFACE ROUTES
    // =========================================================================

    // List all interfaces (all protocols)
    // GET /api/v1/vpn/interfaces?protocol=wireguard&agent_id=xxx&role=server&status=active&search=xxx&page=1&page_size=20
    router.Handle("/api/v1/vpn/interfaces",
        wrap(g.HandleListUnifiedInterfaces)).Methods("GET", "OPTIONS")

    // Create new interface (protocol dispatch)
    // POST /api/v1/vpn/interfaces
    router.Handle("/api/v1/vpn/interfaces",
        wrap(g.HandleCreateUnifiedInterface)).Methods("POST", "OPTIONS")

    // Get single interface
    // GET /api/v1/vpn/interfaces/{protocol}/{id}
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
        wrap(g.HandleGetUnifiedInterface)).Methods("GET", "OPTIONS")

    // Update interface
    // PUT /api/v1/vpn/interfaces/{protocol}/{id}
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
        wrap(g.HandleUpdateUnifiedInterface)).Methods("PUT", "OPTIONS")

    // Delete interface
    // DELETE /api/v1/vpn/interfaces/{protocol}/{id}
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
        wrap(g.HandleDeleteUnifiedInterface)).Methods("DELETE", "OPTIONS")

    // =========================================================================
    // INTERFACE CONTROL ROUTES
    // =========================================================================

    // Start interface
    // POST /api/v1/vpn/interfaces/{protocol}/{id}/start
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/start",
        wrap(g.HandleStartUnifiedInterface)).Methods("POST", "OPTIONS")

    // Stop interface
    // POST /api/v1/vpn/interfaces/{protocol}/{id}/stop
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/stop",
        wrap(g.HandleStopUnifiedInterface)).Methods("POST", "OPTIONS")

    // Restart interface
    // POST /api/v1/vpn/interfaces/{protocol}/{id}/restart
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/restart",
        wrap(g.HandleRestartUnifiedInterface)).Methods("POST", "OPTIONS")

    // Get interface status
    // GET /api/v1/vpn/interfaces/{protocol}/{id}/status
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/status",
        wrap(g.HandleGetUnifiedInterfaceStatus)).Methods("GET", "OPTIONS")

    // Set autostart
    // PUT /api/v1/vpn/interfaces/{protocol}/{id}/autostart
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/autostart",
        wrap(g.HandleSetUnifiedInterfaceAutostart)).Methods("PUT", "OPTIONS")

    // =========================================================================
    // UNIFIED CONNECTION ROUTES
    // =========================================================================

    // List all connections (all protocols)
    // GET /api/v1/vpn/connections?protocol=wireguard&interface_id=xxx&is_connected=true&search=xxx
    router.Handle("/api/v1/vpn/connections",
        wrap(g.HandleListUnifiedConnections)).Methods("GET", "OPTIONS")

    // Get connections for specific interface
    // GET /api/v1/vpn/interfaces/{protocol}/{id}/connections
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/connections",
        wrap(g.HandleGetInterfaceConnections)).Methods("GET", "OPTIONS")

    // Create connection for interface
    // POST /api/v1/vpn/interfaces/{protocol}/{id}/connections
    router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/connections",
        wrap(g.HandleCreateUnifiedConnection)).Methods("POST", "OPTIONS")

    // Get single connection
    // GET /api/v1/vpn/connections/{protocol}/{id}
    router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
        wrap(g.HandleGetUnifiedConnection)).Methods("GET", "OPTIONS")

    // Update connection
    // PUT /api/v1/vpn/connections/{protocol}/{id}
    router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
        wrap(g.HandleUpdateUnifiedConnection)).Methods("PUT", "OPTIONS")

    // Delete connection
    // DELETE /api/v1/vpn/connections/{protocol}/{id}
    router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
        wrap(g.HandleDeleteUnifiedConnection)).Methods("DELETE", "OPTIONS")

    // Disconnect connection
    // POST /api/v1/vpn/connections/{protocol}/{id}/disconnect
    router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}/disconnect",
        wrap(g.HandleDisconnectUnifiedConnection)).Methods("POST", "OPTIONS")

    // =========================================================================
    // PROTOCOL-SPECIFIC ROUTES (delegate to existing handlers)
    // =========================================================================

    // WireGuard key generation (delegates to wireguard_keygen_api.go)
    router.Handle("/api/v1/vpn/protocols/wireguard/keypair",
        wrap(g.HandleGenerateWireGuardKeyPair)).Methods("POST", "OPTIONS")

    // OpenVPN PKI routes (delegates to openvpn_pki_api.go)
    router.Handle("/api/v1/vpn/protocols/openvpn/cas",
        wrap(g.HandleGetOpenVPNCAs)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/protocols/openvpn/cas",
        wrap(g.HandleCreateOpenVPNCA)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/protocols/openvpn/cas/{id:[0-9]+}",
        wrap(g.HandleGetOpenVPNCA)).Methods("GET", "OPTIONS")

    // Connection config download
    // GET /api/v1/vpn/connections/{protocol}/{id}/config
    router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}/config",
        wrap(g.HandleDownloadConnectionConfig)).Methods("GET", "OPTIONS")
}
```

**API Endpoints Summary:**

| Method | Endpoint | Handler | Description |
|--------|----------|---------|-------------|
| GET | `/api/v1/vpn/interfaces` | HandleListUnifiedInterfaces | List all interfaces |
| POST | `/api/v1/vpn/interfaces` | HandleCreateUnifiedInterface | Create interface |
| GET | `/api/v1/vpn/interfaces/{protocol}/{id}` | HandleGetUnifiedInterface | Get interface |
| PUT | `/api/v1/vpn/interfaces/{protocol}/{id}` | HandleUpdateUnifiedInterface | Update interface |
| DELETE | `/api/v1/vpn/interfaces/{protocol}/{id}` | HandleDeleteUnifiedInterface | Delete interface |
| POST | `/api/v1/vpn/interfaces/{protocol}/{id}/start` | HandleStartUnifiedInterface | Start interface |
| POST | `/api/v1/vpn/interfaces/{protocol}/{id}/stop` | HandleStopUnifiedInterface | Stop interface |
| POST | `/api/v1/vpn/interfaces/{protocol}/{id}/restart` | HandleRestartUnifiedInterface | Restart interface |
| GET | `/api/v1/vpn/interfaces/{protocol}/{id}/status` | HandleGetUnifiedInterfaceStatus | Get status |
| PUT | `/api/v1/vpn/interfaces/{protocol}/{id}/autostart` | HandleSetUnifiedInterfaceAutostart | Set autostart |
| GET | `/api/v1/vpn/connections` | HandleListUnifiedConnections | List all connections |
| GET | `/api/v1/vpn/interfaces/{protocol}/{id}/connections` | HandleGetInterfaceConnections | Get interface connections |
| POST | `/api/v1/vpn/interfaces/{protocol}/{id}/connections` | HandleCreateUnifiedConnection | Create connection |
| GET | `/api/v1/vpn/connections/{protocol}/{id}` | HandleGetUnifiedConnection | Get connection |
| PUT | `/api/v1/vpn/connections/{protocol}/{id}` | HandleUpdateUnifiedConnection | Update connection |
| DELETE | `/api/v1/vpn/connections/{protocol}/{id}` | HandleDeleteUnifiedConnection | Delete connection |
| POST | `/api/v1/vpn/connections/{protocol}/{id}/disconnect` | HandleDisconnectUnifiedConnection | Disconnect |
| GET | `/api/v1/vpn/connections/{protocol}/{id}/config` | HandleDownloadConnectionConfig | Download config |
| POST | `/api/v1/vpn/protocols/wireguard/keypair` | HandleGenerateWireGuardKeyPair | Generate WG keys |
| GET | `/api/v1/vpn/protocols/openvpn/cas` | HandleGetOpenVPNCAs | List CAs |
| POST | `/api/v1/vpn/protocols/openvpn/cas` | HandleCreateOpenVPNCA | Create CA |

**TODO Checklist:**
- [x] Routes-Datei erstellen (unified_vpn_api_routes.go)
- [x] Route-Registration in gateway_core.go hinzufuegen
- [x] CORS/Auth Middleware verifizieren

---

## PHASE 1: GATEWAY HANDLERS (Woche 2)

### 1.5 Interface Handlers: cmd/gateway/unified_vpn_interface_handlers.go

**Datei:** `cmd/gateway/unified_vpn_interface_handlers.go`

```go
package main

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
)

// HandleListUnifiedInterfaces - GET /api/v1/vpn/interfaces
func (g *Gateway) HandleListUnifiedInterfaces(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // Parse query parameters
    filter := UnifiedInterfaceFilter{
        Page:     1,
        PageSize: 20,
    }

    if protocol := r.URL.Query().Get("protocol"); protocol != "" {
        filter.Protocol = &protocol
    }
    if agentID := r.URL.Query().Get("agent_id"); agentID != "" {
        filter.AgentID = &agentID
    }
    if role := r.URL.Query().Get("role"); role != "" {
        filter.Role = &role
    }
    if status := r.URL.Query().Get("status"); status != "" {
        filter.Status = &status
    }
    if search := r.URL.Query().Get("search"); search != "" {
        filter.Search = &search
    }
    if page := r.URL.Query().Get("page"); page != "" {
        if p, err := strconv.Atoi(page); err == nil && p > 0 {
            filter.Page = p
        }
    }
    if pageSize := r.URL.Query().Get("page_size"); pageSize != "" {
        if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
            filter.PageSize = ps
        }
    }

    // Query repository
    result, err := g.unifiedVPNRepo.ListInterfaces(ctx, filter)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}

// HandleCreateUnifiedInterface - POST /api/v1/vpn/interfaces
func (g *Gateway) HandleCreateUnifiedInterface(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    var req CreateUnifiedInterfaceRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    // Validate request
    if err := g.validator.Struct(req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Dispatch to protocol-specific handler
    switch req.Protocol {
    case "wireguard":
        g.createWireGuardInterface(ctx, w, req)
    case "openvpn":
        g.createOpenVPNInterface(ctx, w, req)
    case "ipsec":
        g.createIPSecInterface(ctx, w, req)
    default:
        http.Error(w, "unsupported protocol", http.StatusBadRequest)
    }
}

// createWireGuardInterface dispatches to existing WireGuard logic
func (g *Gateway) createWireGuardInterface(ctx context.Context, w http.ResponseWriter, req CreateUnifiedInterfaceRequest) {
    // Extract WireGuard-specific config
    var wgConfig WireGuardInterfaceConfig
    if req.ProtocolConfig != nil {
        configBytes, _ := json.Marshal(req.ProtocolConfig)
        json.Unmarshal(configBytes, &wgConfig)
    }

    // Create WireGuard interface using existing repository
    // ... delegates to existing wireguard logic ...

    // Send command to agent
    g.sendCommandToAgent(req.AgentID, "update_wireguard_config", map[string]interface{}{
        "interface_name": req.InterfaceName,
        "private_key":    wgConfig.PrivateKey,
        "listen_port":    req.ListenPort,
        "address":        wgConfig.Address,
    })
}

// createOpenVPNInterface dispatches to existing OpenVPN logic
func (g *Gateway) createOpenVPNInterface(ctx context.Context, w http.ResponseWriter, req CreateUnifiedInterfaceRequest) {
    // Extract OpenVPN-specific config
    var ovpnConfig OpenVPNInterfaceConfig
    if req.ProtocolConfig != nil {
        configBytes, _ := json.Marshal(req.ProtocolConfig)
        json.Unmarshal(configBytes, &ovpnConfig)
    }

    // Create OpenVPN interface using existing repository
    // ... delegates to existing openvpn logic ...

    // Send command to agent
    g.sendCommandToAgent(req.AgentID, "openvpn_create_interface", map[string]interface{}{
        "interface_name": req.InterfaceName,
        "listen_port":    req.ListenPort,
        "protocol":       ovpnConfig.Protocol,
        "ca_id":          ovpnConfig.CAID,
        // ... more fields ...
    })
}

// HandleStartUnifiedInterface - POST /api/v1/vpn/interfaces/{protocol}/{id}/start
func (g *Gateway) HandleStartUnifiedInterface(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    protocol := vars["protocol"]
    id, _ := strconv.Atoi(vars["id"])

    // Get interface from DB to find agent_id and interface_name
    iface, err := g.unifiedVPNRepo.GetInterface(r.Context(), protocol, id)
    if err != nil || iface == nil {
        http.Error(w, "interface not found", http.StatusNotFound)
        return
    }

    // Dispatch to protocol-specific agent command
    switch protocol {
    case "wireguard":
        g.sendCommandToAgent(iface.AgentID, "start_wireguard_interface", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "openvpn":
        g.sendCommandToAgent(iface.AgentID, "openvpn_start", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "ipsec":
        g.sendCommandToAgent(iface.AgentID, "ipsec_start_tunnel", map[string]interface{}{
            "tunnel_name": iface.InterfaceName,
        })
    }

    w.WriteHeader(http.StatusAccepted)
    json.NewEncoder(w).Encode(map[string]string{"status": "starting"})
}

// HandleStopUnifiedInterface - POST /api/v1/vpn/interfaces/{protocol}/{id}/stop
func (g *Gateway) HandleStopUnifiedInterface(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    protocol := vars["protocol"]
    id, _ := strconv.Atoi(vars["id"])

    iface, err := g.unifiedVPNRepo.GetInterface(r.Context(), protocol, id)
    if err != nil || iface == nil {
        http.Error(w, "interface not found", http.StatusNotFound)
        return
    }

    switch protocol {
    case "wireguard":
        g.sendCommandToAgent(iface.AgentID, "stop_wireguard_interface", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "openvpn":
        g.sendCommandToAgent(iface.AgentID, "openvpn_stop", map[string]interface{}{
            "interface_name": iface.InterfaceName,
        })
    case "ipsec":
        g.sendCommandToAgent(iface.AgentID, "ipsec_stop_tunnel", map[string]interface{}{
            "tunnel_name": iface.InterfaceName,
        })
    }

    w.WriteHeader(http.StatusAccepted)
    json.NewEncoder(w).Encode(map[string]string{"status": "stopping"})
}

// ... weitere Handler implementieren ...
```

**TODO Checklist:**
- [x] HandleListUnifiedInterfaces implementieren
- [x] HandleCreateUnifiedInterface implementieren
- [x] HandleGetUnifiedInterface implementieren
- [x] HandleUpdateUnifiedInterface implementieren
- [x] HandleDeleteUnifiedInterface implementieren
- [x] HandleStartUnifiedInterface implementieren
- [x] HandleStopUnifiedInterface implementieren
- [x] HandleRestartUnifiedInterface implementieren
- [x] HandleGetUnifiedInterfaceStatus implementieren
- [x] HandleSetUnifiedInterfaceAutostart implementieren

---

### 1.6 Connection Handlers: cmd/gateway/unified_vpn_connection_handlers.go

**Datei:** `cmd/gateway/unified_vpn_connection_handlers.go`

```go
package main

// HandleListUnifiedConnections - GET /api/v1/vpn/connections
func (g *Gateway) HandleListUnifiedConnections(w http.ResponseWriter, r *http.Request) {
    // Parse filters and query repository
    // Similar pattern to HandleListUnifiedInterfaces
}

// HandleCreateUnifiedConnection - POST /api/v1/vpn/interfaces/{protocol}/{id}/connections
func (g *Gateway) HandleCreateUnifiedConnection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    protocol := vars["protocol"]
    interfaceID, _ := strconv.Atoi(vars["id"])

    var req CreateUnifiedConnectionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    // Get interface to determine agent
    iface, _ := g.unifiedVPNRepo.GetInterface(r.Context(), protocol, interfaceID)
    if iface == nil {
        http.Error(w, "interface not found", http.StatusNotFound)
        return
    }

    switch protocol {
    case "wireguard":
        // Create WireGuard peer
        g.sendCommandToAgent(iface.AgentID, "add_wireguard_peer", map[string]interface{}{
            "interface_name":       iface.InterfaceName,
            "peer_name":            req.ConnectionName,
            "public_key":           req.PublicKey,
            "allowed_ips":          req.AllowedIPs,
            "endpoint":             req.Endpoint,
            "persistent_keepalive": req.PersistentKeepalive,
        })

    case "openvpn":
        // Generate OpenVPN client certificate
        g.sendCommandToAgent(iface.AgentID, "openvpn_generate_client_cert", map[string]interface{}{
            "interface_name": iface.InterfaceName,
            "client_name":    req.ConnectionName,
        })
    }

    w.WriteHeader(http.StatusAccepted)
}

// HandleDisconnectUnifiedConnection - POST /api/v1/vpn/connections/{protocol}/{id}/disconnect
func (g *Gateway) HandleDisconnectUnifiedConnection(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    protocol := vars["protocol"]
    id, _ := strconv.Atoi(vars["id"])

    conn, _ := g.unifiedVPNRepo.GetConnection(r.Context(), protocol, id)
    if conn == nil {
        http.Error(w, "connection not found", http.StatusNotFound)
        return
    }

    switch protocol {
    case "wireguard":
        // WireGuard doesn't have explicit disconnect - skip or update allowed_ips
        http.Error(w, "wireguard peers cannot be disconnected", http.StatusBadRequest)
        return

    case "openvpn":
        // Disconnect via management interface
        g.sendCommandToAgent(conn.AgentID, "openvpn_disconnect_client", map[string]interface{}{
            "interface_name": conn.InterfaceName,
            "common_name":    conn.CertificateCN,
        })
    }

    w.WriteHeader(http.StatusAccepted)
}

// HandleDownloadConnectionConfig - GET /api/v1/vpn/connections/{protocol}/{id}/config
func (g *Gateway) HandleDownloadConnectionConfig(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    protocol := vars["protocol"]
    id, _ := strconv.Atoi(vars["id"])

    conn, _ := g.unifiedVPNRepo.GetConnection(r.Context(), protocol, id)
    if conn == nil {
        http.Error(w, "connection not found", http.StatusNotFound)
        return
    }

    switch protocol {
    case "wireguard":
        // Generate WireGuard client config
        config := g.generateWireGuardClientConfig(conn)
        w.Header().Set("Content-Type", "text/plain")
        w.Header().Set("Content-Disposition",
            fmt.Sprintf("attachment; filename=%s.conf", conn.ConnectionName))
        w.Write([]byte(config))

    case "openvpn":
        // Generate OpenVPN client config (.ovpn)
        config := g.generateOpenVPNClientConfig(conn)
        w.Header().Set("Content-Type", "application/x-openvpn-profile")
        w.Header().Set("Content-Disposition",
            fmt.Sprintf("attachment; filename=%s.ovpn", conn.ConnectionName))
        w.Write([]byte(config))
    }
}
```

**TODO Checklist:**
- [x] HandleListUnifiedConnections implementieren
- [x] HandleGetInterfaceConnections implementieren
- [x] HandleCreateUnifiedConnection implementieren
- [x] HandleGetUnifiedConnection implementieren
- [x] HandleUpdateUnifiedConnection implementieren
- [x] HandleDeleteUnifiedConnection implementieren
- [x] HandleDisconnectUnifiedConnection implementieren
- [x] HandleDownloadConnectionConfig implementieren

---

## PHASE 2: AGENT COMMAND MAPPING (Woche 3)

### 2.1 Keine neuen Agent-Commands erforderlich

**Die unified API dispatched zu bestehenden Commands:**

| Unified Operation | WireGuard Command | OpenVPN Command | IPSec Command (neu) |
|-------------------|-------------------|-----------------|---------------------|
| Create Interface | `update_wireguard_config` | `openvpn_create_interface` | `ipsec_create_tunnel` |
| Delete Interface | `delete_wireguard_interface` | `openvpn_delete_interface` | `ipsec_delete_tunnel` |
| Start Interface | `start_wireguard_interface` | `openvpn_start` | `ipsec_start_tunnel` |
| Stop Interface | `stop_wireguard_interface` | `openvpn_stop` | `ipsec_stop_tunnel` |
| Restart Interface | `restart_wireguard_interface` | `openvpn_restart` | `ipsec_rekey_tunnel` |
| Set Autostart | `set_interface_autostart` | `openvpn_set_autostart` | `ipsec_set_autostart` |
| Create Connection | `add_wireguard_peer` | `openvpn_generate_client_cert` | - |
| Delete Connection | `delete_peer` | `openvpn_delete_client` | - |
| Disconnect | - | `openvpn_disconnect_client` | - |

**TODO Checklist:**
- [x] Verify alle WireGuard Commands funktionieren
- [x] Verify alle OpenVPN Commands funktionieren
- [ ] Integration Tests fuer Command-Dispatch

**Command Mapping Corrections Applied:**
- `update_wireguard_peer` -> `peer.update`
- `openvpn_update_client` -> `openvpn_update_client_ccd`
- `openvpn_kill_client` -> `openvpn_disconnect_client`

---

## PHASE 3: FRONTEND SERVICE LAYER (Woche 4)

### 3.1 VPN Service Adapter: frontend/src/services/vpnServiceAdapter.js

**Datei:** `frontend/src/services/vpnServiceAdapter.js`

```javascript
// ============================================================================
// UNIFIED VPN SERVICE ADAPTER
// ============================================================================

import api from './api'

export const vpnServiceAdapter = {
    // =========================================================================
    // INTERFACE OPERATIONS
    // =========================================================================

    /**
     * List all VPN interfaces with optional filters
     * @param {Object} filters - { protocol, agent_id, role, status, search, page, page_size }
     * @returns {Promise<{interfaces: Array, total: number, page: number, page_size: number, total_pages: number}>}
     */
    async listInterfaces(filters = {}) {
        const params = new URLSearchParams()
        if (filters.protocol) params.append('protocol', filters.protocol)
        if (filters.agent_id) params.append('agent_id', filters.agent_id)
        if (filters.role) params.append('role', filters.role)
        if (filters.status) params.append('status', filters.status)
        if (filters.search) params.append('search', filters.search)
        if (filters.page) params.append('page', filters.page)
        if (filters.page_size) params.append('page_size', filters.page_size)

        const response = await api.get(`/api/v1/vpn/interfaces?${params}`)
        return response.data
    },

    /**
     * Get single interface by protocol and ID
     * @param {string} protocol - wireguard, openvpn, ipsec
     * @param {number} id - Interface ID
     * @returns {Promise<Object>}
     */
    async getInterface(protocol, id) {
        const response = await api.get(`/api/v1/vpn/interfaces/${protocol}/${id}`)
        return response.data
    },

    /**
     * Create new VPN interface
     * @param {Object} data - { protocol, agent_id, interface_name, interface_role, interface_mode, listen_port, autostart, protocol_config }
     * @returns {Promise<Object>}
     */
    async createInterface(data) {
        const response = await api.post('/api/v1/vpn/interfaces', data)
        return response.data
    },

    /**
     * Update existing interface
     * @param {string} protocol
     * @param {number} id
     * @param {Object} data
     * @returns {Promise<Object>}
     */
    async updateInterface(protocol, id, data) {
        const response = await api.put(`/api/v1/vpn/interfaces/${protocol}/${id}`, data)
        return response.data
    },

    /**
     * Delete interface
     * @param {string} protocol
     * @param {number} id
     * @returns {Promise<void>}
     */
    async deleteInterface(protocol, id) {
        await api.delete(`/api/v1/vpn/interfaces/${protocol}/${id}`)
    },

    // =========================================================================
    // INTERFACE CONTROL
    // =========================================================================

    async startInterface(protocol, id) {
        const response = await api.post(`/api/v1/vpn/interfaces/${protocol}/${id}/start`)
        return response.data
    },

    async stopInterface(protocol, id) {
        const response = await api.post(`/api/v1/vpn/interfaces/${protocol}/${id}/stop`)
        return response.data
    },

    async restartInterface(protocol, id) {
        const response = await api.post(`/api/v1/vpn/interfaces/${protocol}/${id}/restart`)
        return response.data
    },

    async getInterfaceStatus(protocol, id) {
        const response = await api.get(`/api/v1/vpn/interfaces/${protocol}/${id}/status`)
        return response.data
    },

    async setInterfaceAutostart(protocol, id, autostart) {
        const response = await api.put(`/api/v1/vpn/interfaces/${protocol}/${id}/autostart`, { autostart })
        return response.data
    },

    // =========================================================================
    // CONNECTION OPERATIONS
    // =========================================================================

    /**
     * List all connections with optional filters
     * @param {Object} filters - { protocol, interface_id, agent_id, is_connected, search, page, page_size }
     * @returns {Promise<Object>}
     */
    async listConnections(filters = {}) {
        const params = new URLSearchParams()
        if (filters.protocol) params.append('protocol', filters.protocol)
        if (filters.interface_id) params.append('interface_id', filters.interface_id)
        if (filters.agent_id) params.append('agent_id', filters.agent_id)
        if (filters.is_connected !== undefined) params.append('is_connected', filters.is_connected)
        if (filters.search) params.append('search', filters.search)
        if (filters.page) params.append('page', filters.page)
        if (filters.page_size) params.append('page_size', filters.page_size)

        const response = await api.get(`/api/v1/vpn/connections?${params}`)
        return response.data
    },

    /**
     * Get connections for specific interface
     */
    async getInterfaceConnections(protocol, interfaceId) {
        const response = await api.get(`/api/v1/vpn/interfaces/${protocol}/${interfaceId}/connections`)
        return response.data
    },

    /**
     * Get single connection
     */
    async getConnection(protocol, id) {
        const response = await api.get(`/api/v1/vpn/connections/${protocol}/${id}`)
        return response.data
    },

    /**
     * Create new connection for interface
     * @param {string} protocol
     * @param {number} interfaceId
     * @param {Object} data - { connection_name, public_key, allowed_ips, endpoint, ... }
     */
    async createConnection(protocol, interfaceId, data) {
        const response = await api.post(`/api/v1/vpn/interfaces/${protocol}/${interfaceId}/connections`, data)
        return response.data
    },

    /**
     * Update connection
     */
    async updateConnection(protocol, id, data) {
        const response = await api.put(`/api/v1/vpn/connections/${protocol}/${id}`, data)
        return response.data
    },

    /**
     * Delete connection
     */
    async deleteConnection(protocol, id) {
        await api.delete(`/api/v1/vpn/connections/${protocol}/${id}`)
    },

    /**
     * Disconnect active connection (OpenVPN only)
     */
    async disconnectConnection(protocol, id) {
        const response = await api.post(`/api/v1/vpn/connections/${protocol}/${id}/disconnect`)
        return response.data
    },

    /**
     * Download connection config file
     */
    async downloadConnectionConfig(protocol, id) {
        const response = await api.get(`/api/v1/vpn/connections/${protocol}/${id}/config`, {
            responseType: 'blob'
        })
        return response.data
    },

    // =========================================================================
    // PROTOCOL-SPECIFIC OPERATIONS
    // =========================================================================

    /**
     * Generate WireGuard keypair
     */
    async generateWireGuardKeypair() {
        const response = await api.post('/api/v1/vpn/protocols/wireguard/keypair')
        return response.data
    },

    /**
     * Get OpenVPN Certificate Authorities
     */
    async getOpenVPNCAs() {
        const response = await api.get('/api/v1/vpn/protocols/openvpn/cas')
        return response.data
    },

    /**
     * Create OpenVPN CA
     */
    async createOpenVPNCA(data) {
        const response = await api.post('/api/v1/vpn/protocols/openvpn/cas', data)
        return response.data
    },

    // =========================================================================
    // HELPER METHODS
    // =========================================================================

    /**
     * Get protocol display name
     */
    getProtocolDisplayName(protocol) {
        const names = {
            wireguard: 'WireGuard',
            openvpn: 'OpenVPN',
            ipsec: 'IPSec'
        }
        return names[protocol] || protocol
    },

    /**
     * Get protocol icon class
     */
    getProtocolIcon(protocol) {
        const icons = {
            wireguard: 'shield-check',
            openvpn: 'lock-closed',
            ipsec: 'key'
        }
        return icons[protocol] || 'globe-alt'
    },

    /**
     * Format bytes to human readable
     */
    formatBytes(bytes) {
        if (bytes === 0) return '0 B'
        const k = 1024
        const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
        const i = Math.floor(Math.log(bytes) / Math.log(k))
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
    }
}

export default vpnServiceAdapter
```

**TODO Checklist:**
- [x] vpnServiceAdapter.js erstellen (unifiedVpnApi.js)
- [ ] Unit Tests fuer alle Methoden
- [x] Error Handling hinzufuegen (via apiRequest utility)
- [ ] TypeScript Types (optional)

---

## PHASE 3: FRONTEND VIEWS (Woche 5-6)

### 3.2 Unified Interfaces View: frontend/src/views/vpn/VPNInterfacesView.vue

**Struktur:**
```vue
<template>
  <div class="vpn-interfaces-view">
    <!-- Header with Stats Cards -->
    <div class="stats-grid">
      <StatsCard title="Total Interfaces" :value="stats.total" />
      <StatsCard title="Active" :value="stats.active" color="green" />
      <StatsCard title="WireGuard" :value="stats.wireguard" />
      <StatsCard title="OpenVPN" :value="stats.openvpn" />
    </div>

    <!-- Protocol Toggle -->
    <div class="protocol-toggle">
      <button @click="filter.protocol = null" :class="{active: !filter.protocol}">All</button>
      <button @click="filter.protocol = 'wireguard'" :class="{active: filter.protocol === 'wireguard'}">WireGuard</button>
      <button @click="filter.protocol = 'openvpn'" :class="{active: filter.protocol === 'openvpn'}">OpenVPN</button>
    </div>

    <!-- Filters -->
    <div class="filters">
      <select v-model="filter.agent_id">...</select>
      <select v-model="filter.role">...</select>
      <select v-model="filter.status">...</select>
      <input v-model="filter.search" placeholder="Search..." />
    </div>

    <!-- Interfaces Table -->
    <table>
      <thead>
        <tr>
          <th>Protocol</th>
          <th>Name</th>
          <th>Agent</th>
          <th>Role</th>
          <th>Port</th>
          <th>Connections</th>
          <th>Status</th>
          <th>Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="iface in interfaces" :key="`${iface.protocol}-${iface.id}`">
          <td><VPNProtocolBadge :protocol="iface.protocol" /></td>
          <td>{{ iface.interface_name }}</td>
          <td>{{ iface.agent_id }}</td>
          <td>{{ iface.interface_role }}</td>
          <td>{{ iface.listen_port }}</td>
          <td>{{ iface.connected_count }}/{{ iface.connection_count }}</td>
          <td><StatusBadge :status="iface.status" /></td>
          <td>
            <button @click="startInterface(iface)">Start</button>
            <button @click="stopInterface(iface)">Stop</button>
            <button @click="viewDetails(iface)">Details</button>
            <button @click="deleteInterface(iface)">Delete</button>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- Pagination -->
    <Pagination :page="page" :total-pages="totalPages" @change="loadInterfaces" />
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { vpnServiceAdapter } from '@/services/vpnServiceAdapter'

const router = useRouter()
const interfaces = ref([])
const stats = ref({ total: 0, active: 0, wireguard: 0, openvpn: 0 })
const filter = ref({ protocol: null, agent_id: null, role: null, status: null, search: '' })
const page = ref(1)
const totalPages = ref(1)

async function loadInterfaces() {
  const result = await vpnServiceAdapter.listInterfaces({
    ...filter.value,
    page: page.value,
    page_size: 20
  })
  interfaces.value = result.interfaces
  totalPages.value = result.total_pages
}

async function startInterface(iface) {
  await vpnServiceAdapter.startInterface(iface.protocol, iface.id)
  loadInterfaces()
}

async function stopInterface(iface) {
  await vpnServiceAdapter.stopInterface(iface.protocol, iface.id)
  loadInterfaces()
}

function viewDetails(iface) {
  router.push(`/vpn/interfaces/${iface.protocol}/${iface.id}`)
}

watch(filter, loadInterfaces, { deep: true })
onMounted(loadInterfaces)
</script>
```

**TODO Checklist:**
- [ ] VPNInterfacesView.vue erstellen
- [ ] Stats Cards implementieren
- [ ] Protocol Toggle implementieren
- [ ] Filter-Logik implementieren
- [ ] Interface Table implementieren
- [ ] Actions implementieren
- [ ] Pagination implementieren

### 3.3 Weitere Views

**TODO Checklist:**
- [ ] VPNInterfaceDetail.vue erstellen
- [ ] VPNConnectionsView.vue erstellen
- [ ] UnifiedInterfaceConfigModal.vue erstellen
- [ ] UnifiedConnectionModal.vue erstellen

---

## PHASE 4: IPSEC INTEGRATION (Woche 7-9)

### 4.1 Database Migration: 081_ipsec_tables.sql

```sql
CREATE TABLE ipsec_tunnels (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(64) NOT NULL,
    tunnel_name VARCHAR(64) NOT NULL UNIQUE,
    local_subnet CIDR NOT NULL,
    remote_subnet CIDR NOT NULL,
    remote_gateway INET NOT NULL,
    psk_secret TEXT,  -- encrypted
    ike_version INTEGER DEFAULT 2,
    ike_encryption VARCHAR(32) DEFAULT 'aes256',
    ike_hash VARCHAR(32) DEFAULT 'sha256',
    ike_dh_group INTEGER DEFAULT 14,
    esp_encryption VARCHAR(32) DEFAULT 'aes256',
    esp_hash VARCHAR(32) DEFAULT 'sha256',
    lifetime_seconds INTEGER DEFAULT 3600,
    dpddelay INTEGER DEFAULT 30,
    dpdtimeout INTEGER DEFAULT 120,
    dpdaction VARCHAR(16) DEFAULT 'restart',
    autostart BOOLEAN DEFAULT false,
    status VARCHAR(32) DEFAULT 'inactive',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT fk_agent FOREIGN KEY (agent_id) REFERENCES agents(agent_id)
);

CREATE INDEX idx_ipsec_agent ON ipsec_tunnels(agent_id);
CREATE INDEX idx_ipsec_status ON ipsec_tunnels(status);
```

### 4.2 Agent IPSec Commands: cmd/agent/websocket_agent_ipsec.go

**Neue Commands:**
```go
"ipsec_create_tunnel"     // Erstellt /etc/ipsec.d/<tunnel>.conf
"ipsec_delete_tunnel"     // Loescht Tunnel + Config
"ipsec_start_tunnel"      // sudo ipsec auto --up <tunnel>
"ipsec_stop_tunnel"       // sudo ipsec auto --down <tunnel>
"ipsec_rekey_tunnel"      // sudo ipsec auto --rekey <tunnel>
"ipsec_status"            // sudo ipsec statusall
"ipsec_set_autostart"     // auto=start in config
```

**TODO Checklist:**
- [ ] Database Migration erstellen
- [ ] ipsec_types.go erstellen
- [ ] ipsec_repository.go erstellen
- [ ] websocket_agent_ipsec.go erstellen
- [ ] Unified handlers fuer IPSec erweitern
- [ ] Frontend IPSec-Support hinzufuegen

---

## GESAMTE TODO-CHECKLISTE

### Phase 1: Database & Types (Woche 1-2) - COMPLETED
- [x] `migrations/080_unified_vpn_views.sql` - Created and applied
- [x] `cmd/gateway/unified_vpn_types.go` - Created
- [x] `cmd/gateway/unified_vpn_repository.go` - Created
- [x] `cmd/gateway/unified_vpn_api_routes.go` - Created
- [x] `cmd/gateway/unified_vpn_interface_handlers.go` - Created
- [x] `cmd/gateway/unified_vpn_connection_handlers.go` - Created
- [x] Route-Registration in `gateway_core.go` - Added
- [ ] Unit Tests

### Phase 2: Agent Integration (Woche 3) - COMPLETED
- [x] Command-Dispatch verifizieren - Verified and corrected
- [ ] Integration Tests
- [ ] E2E Tests WireGuard via unified API
- [ ] E2E Tests OpenVPN via unified API

### Phase 3: Frontend (Woche 4-6) - COMPLETED
- [x] `frontend/src/services/unifiedVpnApi.js` - Created (renamed from vpnServiceAdapter.js)
- [x] `frontend/src/views/vpn/unified/UnifiedInterfacesView.vue` - Created
- [x] `frontend/src/views/vpn/unified/UnifiedInterfaceDetail.vue` - Created
- [x] `frontend/src/views/vpn/unified/UnifiedConnectionsView.vue` - Created
- [x] `frontend/src/views/vpn/unified/UnifiedConnectionDetail.vue` - Created
- [x] Router-Updates in `frontend/src/router/index.ts` - Added unified VPN routes
- [ ] `frontend/src/components/vpn/UnifiedInterfaceConfigModal.vue` - Optional for create flow
- [ ] `frontend/src/components/vpn/UnifiedConnectionModal.vue` - Optional for create flow
- [ ] E2E Tests

### Phase 4: IPSec (Woche 7-9)
- [ ] `migrations/081_ipsec_tables.sql`
- [ ] `cmd/gateway/ipsec_types.go`
- [ ] `cmd/gateway/ipsec_repository.go`
- [ ] `cmd/agent/websocket_agent_ipsec.go`
- [ ] Frontend IPSec-Support
- [ ] Tests

### Phase 5: Frontend Migration (Woche 10) - IN PROGRESS
- [x] VPNOverview.vue auf unified API migriert (getInterfaceStats, listInterfaces, listConnections)
- [x] Sidebar.vue: Unified VPN Navigation hinzugefuegt (All Interfaces, All Connections)
- [x] Sidebar.vue: loadUnifiedVPNCounts() fuer Badge-Counts implementiert
- [x] Quick Actions in VPNOverview mit unified Views als primaere Links
- [ ] InterfacesView.vue (WireGuard) auf unified API migrieren
- [ ] PeersView.vue (WireGuard) auf unified API migrieren
- [ ] OpenVPNInterfaces.vue auf unified API migrieren
- [ ] OpenVPNClients.vue auf unified API migrieren

### Phase 6: Legacy Deprecation (Woche 11)
- [ ] Legacy-Endpoints mit Deprecation-Header versehen
- [ ] Frontend Warnings bei Legacy-API-Nutzung
- [ ] Migration Guide dokumentieren
- [ ] Monitoring fuer Legacy vs Unified API Nutzung

### Phase 7: Cleanup (Woche 12)
- [ ] Legacy-Code entfernen (~23 Dateien)
- [ ] Alte API-Routes entfernen
- [ ] Dokumentation finalisieren
- [ ] Release Notes

---

**Dokument erstellt:** 2026-01-10
**Phase 1 Completed:** 2026-01-10
**Phase 2 Completed:** 2026-01-10
**Phase 3 Completed:** 2026-01-10
**Phase 5 Started:** 2026-01-10
**Naechster Review:** Nach Phase 5 Completion
