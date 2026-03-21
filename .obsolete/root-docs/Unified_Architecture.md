# Unified VPN Architecture - Comprehensive Implementation Plan

**Version:** 1.0.0
**Datum:** 2026-01-05
**Status:** PLANUNGSPHASE - Awaiting Approval

---

## EXECUTIVE SUMMARY

Dieser Plan beschreibt die vollständige Migration zu einer Unified VPN Architecture, die WireGuard, OpenVPN und zukünftig IPSec unter einem einheitlichen Interface-System zusammenfasst. Die Architektur folgt strikt dem bestehenden Pattern:

- **Agent ↔ Gateway**: WebSocket-only Kommunikation
- **Agent**: Einziger Zugriff auf VPN-Tools und Shell (alle Befehle mit `sudo`)
- **Gateway**: Einziger Zugriff auf Datenbank (read/write)
- **API Endpoints**: Korrekte Auth-Middleware (CORS → SecurityHeaders → RateLimit → RequireAuthentication)

---

## PART 1: ARCHITECTURE OVERVIEW

### 1.1 Current State Analysis

**Duplicated Code:**
| Component | WireGuard | OpenVPN | Duplication |
|-----------|-----------|---------|-------------|
| Interface List View | 2,230 lines | 2,230 lines | 100% |
| Interface Detail View | 577 lines | 902 lines | 95% |
| API Service | 102 lines | 22,941 lines | Different patterns |
| Gateway Handlers | ~8 routes | 41 routes | Different patterns |
| Agent Commands | 5 commands | 12 commands | Different patterns |

**Total Duplicated Lines:** ~4,500+ lines frontend, ~2,000+ lines backend

### 1.2 Target Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                        FRONTEND LAYER                                │
├─────────────────────────────────────────────────────────────────────┤
│  UnifiedInterfacesView.vue    UnifiedConnectionsView.vue            │
│  UnifiedInterfaceDetail.vue   UnifiedInterfaceConfigModal.vue       │
│           ↓                              ↓                          │
│  ┌─────────────────────────────────────────────────────────┐        │
│  │            vpnServiceAdapter.js (Unified API)           │        │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐      │        │
│  │  │ WireGuard   │  │  OpenVPN    │  │   IPSec     │      │        │
│  │  │ Adapter     │  │  Adapter    │  │   Adapter   │      │        │
│  │  └─────────────┘  └─────────────┘  └─────────────┘      │        │
│  └─────────────────────────────────────────────────────────┘        │
└─────────────────────────────────────────────────────────────────────┘
                                ↓ HTTP/REST (Bearer Token)
┌─────────────────────────────────────────────────────────────────────┐
│                        GATEWAY LAYER                                 │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐        │
│  │              Unified VPN API Routes                      │        │
│  │  /api/v1/vpn/interfaces     (unified CRUD)              │        │
│  │  /api/v1/vpn/connections    (unified peers/clients)     │        │
│  │  /api/v1/vpn/protocols      (protocol-specific)         │        │
│  └─────────────────────────────────────────────────────────┘        │
│                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────┐        │
│  │           Auth Middleware Chain                          │        │
│  │  CORS → SecurityHeaders → RateLimit → RequireAuth       │        │
│  └─────────────────────────────────────────────────────────┘        │
│                          ↓                                          │
│  ┌─────────────────────────────────────────────────────────┐        │
│  │           Unified VPN Repository Layer                   │        │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐      │        │
│  │  │ WireGuard   │  │  OpenVPN    │  │   IPSec     │      │        │
│  │  │ Repository  │  │  Repository │  │  Repository │      │        │
│  │  └─────────────┘  └─────────────┘  └─────────────┘      │        │
│  └─────────────────────────────────────────────────────────┘        │
│                          ↓ SQL                                      │
│  ┌─────────────────────────────────────────────────────────┐        │
│  │                    PostgreSQL                            │        │
│  │  vpn_interfaces (unified) + protocol-specific tables    │        │
│  └─────────────────────────────────────────────────────────┘        │
└─────────────────────────────────────────────────────────────────────┘
                                ↓ WebSocket ONLY
┌─────────────────────────────────────────────────────────────────────┐
│                         AGENT LAYER                                  │
├─────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐        │
│  │           Command Handler Registry                       │        │
│  │  wireguard_* → WireGuard commands (sudo wg, wg-quick)   │        │
│  │  openvpn_*   → OpenVPN commands (sudo openvpn, systemd) │        │
│  │  ipsec_*     → IPSec commands (sudo ipsec, strongswan)  │        │
│  └─────────────────────────────────────────────────────────┘        │
│                          ↓ sudo                                     │
│  ┌─────────────────────────────────────────────────────────┐        │
│  │           System Layer (VPN Tools)                       │        │
│  │  wg, wg-quick, openvpn, ipsec, ip, iptables, systemctl  │        │
│  └─────────────────────────────────────────────────────────┘        │
└─────────────────────────────────────────────────────────────────────┘
```

---

## PART 2: DATABASE SCHEMA CHANGES

### 2.1 New Unified Tables

```sql
-- Migration: 080_unified_vpn_interfaces.sql

-- Unified VPN Interfaces View (for queries only, not storage)
CREATE VIEW unified_vpn_interfaces AS
SELECT
    'wireguard' AS protocol,
    id,
    agent_id,
    interface_name,
    interface_type,
    interface_role,
    interface_mode,
    listen_port,
    address AS network_address,
    NULL AS server_network,
    dns_servers AS dns,
    mtu,
    status,
    overlay_provider_interface_id,
    overlay_routing_policy,
    created_at,
    updated_at
FROM wireguard_interfaces

UNION ALL

SELECT
    'openvpn' AS protocol,
    id,
    agent_id,
    interface_name,
    interface_type,
    interface_role,
    interface_mode,
    listen_port,
    NULL AS network_address,
    server_network,
    push_dns AS dns,
    NULL AS mtu,
    status,
    overlay_provider_interface_id,
    overlay_routing_policy,
    created_at,
    updated_at
FROM openvpn_interfaces;

-- Unified Connections View (peers + clients)
CREATE VIEW unified_vpn_connections AS
SELECT
    'wireguard' AS protocol,
    p.id,
    p.interface_id,
    wi.interface_name,
    p.peer_name AS connection_name,
    p.public_key AS identifier,
    NULL AS certificate_cn,
    p.endpoint,
    p.allowed_ips AS assigned_networks,
    p.is_connected,
    p.last_handshake_time,
    p.transfer_rx,
    p.transfer_tx,
    p.created_at,
    p.updated_at
FROM wireguard_peers p
JOIN wireguard_interfaces wi ON p.interface_id = wi.id

UNION ALL

SELECT
    'openvpn' AS protocol,
    c.id,
    c.interface_id,
    oi.interface_name,
    c.client_name AS connection_name,
    NULL AS identifier,
    c.cert_cn AS certificate_cn,
    c.real_address AS endpoint,
    c.assigned_ip AS assigned_networks,
    c.is_connected,
    c.connected_since AS last_handshake_time,
    c.bytes_received AS transfer_rx,
    c.bytes_sent AS transfer_tx,
    c.created_at,
    c.updated_at
FROM openvpn_clients c
JOIN openvpn_interfaces oi ON c.interface_id = oi.id;

-- Index for unified queries
CREATE INDEX idx_unified_interfaces_protocol ON wireguard_interfaces((1));
CREATE INDEX idx_unified_interfaces_role ON wireguard_interfaces(interface_role);
CREATE INDEX idx_unified_connections_connected ON wireguard_peers(is_connected);
```

### 2.2 Protocol-Specific Tables (Existing, Keep)

- `wireguard_interfaces` - WireGuard interface configuration
- `wireguard_peers` - WireGuard peer configuration
- `openvpn_interfaces` - OpenVPN interface configuration (with PKI refs)
- `openvpn_clients` - OpenVPN client configuration
- `openvpn_certificate_authorities` - OpenVPN CA management
- `ipsec_tunnels` - IPSec tunnel configuration (NEW)
- `ipsec_traffic_selectors` - IPSec traffic selectors (NEW)

---

## PART 3: BACKEND IMPLEMENTATION

### 3.1 Unified Types (cmd/gateway/unified_vpn_types.go)

```go
// Unified Interface Request/Response Types
type UnifiedVPNInterfaceResponse struct {
    ID                       int       `json:"id"`
    Protocol                 string    `json:"protocol"` // wireguard, openvpn, ipsec
    AgentID                  string    `json:"agent_id"`
    InterfaceName            string    `json:"interface_name"`
    InterfaceRole            string    `json:"interface_role"`
    InterfaceMode            string    `json:"interface_mode"`
    ListenPort               int       `json:"listen_port"`
    Status                   string    `json:"status"`
    ConnectionCount          int       `json:"connection_count"`

    // Overlay fields (all protocols)
    OverlayProviderInterfaceID *int    `json:"overlay_provider_interface_id,omitempty"`
    OverlayRoutingPolicy       string  `json:"overlay_routing_policy,omitempty"`

    // Protocol-specific data (polymorphic)
    ProtocolConfig           interface{} `json:"protocol_config"`

    // Timestamps
    CreatedAt                time.Time `json:"created_at"`
    UpdatedAt                time.Time `json:"updated_at"`
}

type UnifiedVPNConnectionResponse struct {
    ID                       int       `json:"id"`
    Protocol                 string    `json:"protocol"`
    InterfaceID              int       `json:"interface_id"`
    InterfaceName            string    `json:"interface_name"`
    ConnectionName           string    `json:"connection_name"`
    IsConnected              bool      `json:"is_connected"`
    Endpoint                 string    `json:"endpoint,omitempty"`
    AssignedNetworks         string    `json:"assigned_networks,omitempty"`
    TransferRX               int64     `json:"transfer_rx"`
    TransferTX               int64     `json:"transfer_tx"`
    LastHandshake            *time.Time `json:"last_handshake,omitempty"`

    // Protocol-specific
    ProtocolConfig           interface{} `json:"protocol_config"`

    CreatedAt                time.Time `json:"created_at"`
    UpdatedAt                time.Time `json:"updated_at"`
}

// Create/Update Requests
type CreateUnifiedVPNInterfaceRequest struct {
    Protocol                 string                 `json:"protocol" validate:"required,oneof=wireguard openvpn ipsec"`
    AgentID                  string                 `json:"agent_id" validate:"required"`
    InterfaceName            string                 `json:"interface_name" validate:"required,max=15"`
    InterfaceRole            string                 `json:"interface_role" validate:"required"`
    InterfaceMode            string                 `json:"interface_mode" validate:"required"`
    ListenPort               int                    `json:"listen_port"`

    // Protocol-specific config (validated per protocol)
    ProtocolConfig           map[string]interface{} `json:"protocol_config"`
}
```

### 3.2 Unified API Routes (cmd/gateway/unified_vpn_api_routes.go)

```go
func (g *Gateway) registerUnifiedVPNRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
    // Middleware wrapper - MATCHING OPENVPN PATTERN
    wrap := func(handler http.HandlerFunc) http.Handler {
        return authMiddleware.CORSMiddleware(
            authMiddleware.SecurityHeadersMiddleware(
                authMiddleware.RateLimitMiddleware(
                    authMiddleware.RequireAuthentication(handler))))
    }

    // Unified Interface Routes
    router.Handle("/api/v1/vpn/interfaces", wrap(g.HandleGetUnifiedVPNInterfaces)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces", wrap(g.HandleCreateUnifiedVPNInterface)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}", wrap(g.HandleGetUnifiedVPNInterface)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}", wrap(g.HandleUpdateUnifiedVPNInterface)).Methods("PUT", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}", wrap(g.HandleDeleteUnifiedVPNInterface)).Methods("DELETE", "OPTIONS")

    // Interface Control Routes
    router.Handle("/api/v1/vpn/interfaces/{id}/start", wrap(g.HandleStartUnifiedVPNInterface)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}/stop", wrap(g.HandleStopUnifiedVPNInterface)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}/restart", wrap(g.HandleRestartUnifiedVPNInterface)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}/status", wrap(g.HandleGetUnifiedVPNInterfaceStatus)).Methods("GET", "OPTIONS")

    // Unified Connection Routes (Peers/Clients)
    router.Handle("/api/v1/vpn/connections", wrap(g.HandleGetUnifiedVPNConnections)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}/connections", wrap(g.HandleGetInterfaceConnections)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/interfaces/{id}/connections", wrap(g.HandleCreateConnection)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/connections/{id}", wrap(g.HandleGetConnection)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/connections/{id}", wrap(g.HandleUpdateConnection)).Methods("PUT", "OPTIONS")
    router.Handle("/api/v1/vpn/connections/{id}", wrap(g.HandleDeleteConnection)).Methods("DELETE", "OPTIONS")
    router.Handle("/api/v1/vpn/connections/{id}/disconnect", wrap(g.HandleDisconnectConnection)).Methods("POST", "OPTIONS")

    // Protocol-Specific Routes (delegated to existing handlers)
    router.Handle("/api/v1/vpn/protocols/wireguard/keypair", wrap(g.HandleGenerateWireGuardKeyPair)).Methods("POST", "OPTIONS")
    router.Handle("/api/v1/vpn/protocols/openvpn/cas", wrap(g.HandleGetOpenVPNCAs)).Methods("GET", "OPTIONS")
    router.Handle("/api/v1/vpn/protocols/openvpn/cas", wrap(g.HandleCreateOpenVPNCA)).Methods("POST", "OPTIONS")
    // ... existing OpenVPN PKI routes delegated
}
```

### 3.3 Agent WebSocket Commands (cmd/agent/unified_vpn_commands.go)

```go
// RegisterUnifiedVPNCommands registers all VPN command handlers
func (w *WebSocketAgent) RegisterUnifiedVPNCommands() {
    // WireGuard Commands (existing, wrapped)
    w.commandRegistry.Register("wireguard_create_interface", w.handleWireGuardCreateInterface)
    w.commandRegistry.Register("wireguard_delete_interface", w.handleWireGuardDeleteInterface)
    w.commandRegistry.Register("wireguard_start_interface", w.handleWireGuardStartInterface)
    w.commandRegistry.Register("wireguard_stop_interface", w.handleWireGuardStopInterface)
    w.commandRegistry.Register("wireguard_add_peer", w.handleWireGuardAddPeer)
    w.commandRegistry.Register("wireguard_remove_peer", w.handleWireGuardRemovePeer)
    w.commandRegistry.Register("wireguard_sync_peers", w.handleWireGuardSyncPeers)

    // OpenVPN Commands (existing, wrapped)
    w.commandRegistry.Register("openvpn_create_interface", w.handleOpenVPNCreateInterface)
    w.commandRegistry.Register("openvpn_delete_interface", w.handleOpenVPNDeleteInterface)
    w.commandRegistry.Register("openvpn_start_interface", w.handleOpenVPNStartInterface)
    w.commandRegistry.Register("openvpn_stop_interface", w.handleOpenVPNStopInterface)
    w.commandRegistry.Register("openvpn_restart_interface", w.handleOpenVPNRestartInterface)
    w.commandRegistry.Register("openvpn_generate_client_cert", w.handleOpenVPNGenerateClientCert)
    w.commandRegistry.Register("openvpn_revoke_client_cert", w.handleOpenVPNRevokeClientCert)

    // IPSec Commands (NEW)
    w.commandRegistry.Register("ipsec_create_tunnel", w.handleIPSecCreateTunnel)
    w.commandRegistry.Register("ipsec_delete_tunnel", w.handleIPSecDeleteTunnel)
    w.commandRegistry.Register("ipsec_start_tunnel", w.handleIPSecStartTunnel)
    w.commandRegistry.Register("ipsec_stop_tunnel", w.handleIPSecStopTunnel)
    w.commandRegistry.Register("ipsec_rekey_tunnel", w.handleIPSecRekeyTunnel)
}

// All commands use sudo for system operations
func (w *WebSocketAgent) handleWireGuardCreateInterface(args map[string]interface{}) *CommandResult {
    interfaceName := args["interface_name"].(string)
    privateKey := args["private_key"].(string)
    listenPort := int(args["listen_port"].(float64))
    address := args["address"].(string)

    // Generate config file
    configPath := fmt.Sprintf("/etc/wireguard/%s.conf", interfaceName)
    configContent := w.generateWireGuardConfig(interfaceName, privateKey, listenPort, address)

    // Write config with sudo
    if err := w.writeFileWithSudo(configPath, configContent, 0600); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // Enable and start service with sudo
    cmd := exec.Command("sudo", "systemctl", "enable", fmt.Sprintf("wg-quick@%s", interfaceName))
    if output, err := cmd.CombinedOutput(); err != nil {
        return &CommandResult{Success: false, Error: string(output)}
    }

    cmd = exec.Command("sudo", "wg-quick", "up", interfaceName)
    if output, err := cmd.CombinedOutput(); err != nil {
        return &CommandResult{Success: false, Error: string(output)}
    }

    return &CommandResult{Success: true, Data: map[string]interface{}{
        "interface_name": interfaceName,
        "status":         "active",
    }}
}
```

---

## PART 4: IMPLEMENTATION PHASES & TODO LIST

### Phase 1: Foundation (Week 1-2)

#### 1.1 Database & Types
- [ ] Create migration `080_unified_vpn_views.sql` with unified views
- [ ] Create `cmd/gateway/unified_vpn_types.go` with request/response types
- [ ] Create `cmd/gateway/unified_vpn_repository.go` with unified query methods
- [ ] Add validation for CreateUnifiedVPNInterfaceRequest
- [ ] Add validation for CreateUnifiedVPNConnectionRequest

#### 1.2 Gateway API Routes
- [ ] Create `cmd/gateway/unified_vpn_api_routes.go` with route registration
- [ ] Implement middleware chain wrapper (CORS→SecHeaders→RateLimit→Auth)
- [ ] Create `cmd/gateway/unified_vpn_handlers.go` with handler stubs
- [ ] Implement `HandleGetUnifiedVPNInterfaces` (list all protocols)
- [ ] Implement `HandleGetUnifiedVPNInterface` (single interface)
- [ ] Implement `HandleCreateUnifiedVPNInterface` (protocol dispatch)
- [ ] Implement `HandleUpdateUnifiedVPNInterface`
- [ ] Implement `HandleDeleteUnifiedVPNInterface`
- [ ] Implement interface control handlers (start/stop/restart/status)

#### 1.3 Gateway Connection Handlers
- [ ] Implement `HandleGetUnifiedVPNConnections` (list all)
- [ ] Implement `HandleGetInterfaceConnections` (per interface)
- [ ] Implement `HandleCreateConnection` (protocol dispatch)
- [ ] Implement `HandleUpdateConnection`
- [ ] Implement `HandleDeleteConnection`
- [ ] Implement `HandleDisconnectConnection`

### Phase 2: Agent Commands (Week 3)

#### 2.1 Command Registry
- [ ] Create `cmd/agent/command_registry.go` with registry pattern
- [ ] Create `cmd/agent/unified_vpn_commands.go` with registration
- [ ] Ensure all commands use `sudo` for system operations
- [ ] Add command result standardization

#### 2.2 WireGuard Commands (Verify/Refactor)
- [ ] Verify `wireguard_create_interface` uses sudo
- [ ] Verify `wireguard_delete_interface` uses sudo
- [ ] Verify `wireguard_start_interface` uses sudo
- [ ] Verify `wireguard_stop_interface` uses sudo
- [ ] Verify `wireguard_add_peer` uses sudo
- [ ] Verify `wireguard_remove_peer` uses sudo

#### 2.3 OpenVPN Commands (Verify/Refactor)
- [ ] Verify `openvpn_create_interface` uses sudo
- [ ] Verify `openvpn_delete_interface` uses sudo
- [ ] Verify `openvpn_start_interface` uses sudo
- [ ] Verify `openvpn_stop_interface` uses sudo
- [ ] Verify `openvpn_generate_client_cert` uses sudo
- [ ] Verify `openvpn_revoke_client_cert` uses sudo

### Phase 3: Frontend Service Layer (Week 4)

#### 3.1 API Adapter
- [ ] Create `frontend/src/services/vpnServiceAdapter.js`
- [ ] Implement interface CRUD methods
- [ ] Implement connection CRUD methods
- [ ] Implement protocol-specific operations
- [ ] Implement utility methods (detectProtocol, normalizeInterface)
- [ ] Add error handling and response normalization

#### 3.2 Composables
- [ ] Create `frontend/src/composables/useUnifiedVPN.js`
- [ ] Implement shared state management
- [ ] Implement loading/error state handling
- [ ] Implement pagination support

### Phase 4: Frontend Views (Week 5-6)

#### 4.1 Unified Interfaces View
- [ ] Create `frontend/src/views/vpn/VPNInterfacesView.vue`
- [ ] Implement protocol toggle filter
- [ ] Implement search and role/agent filters
- [ ] Implement stats cards
- [ ] Implement interfaces table with actions
- [ ] Implement pagination
- [ ] Add empty state

#### 4.2 Unified Interface Detail View
- [ ] Create `frontend/src/views/vpn/VPNInterfaceDetail.vue`
- [ ] Implement protocol detection and conditional rendering
- [ ] Implement Overview tab (shared)
- [ ] Implement Connections tab (peers/clients)
- [ ] Implement Statistics tab
- [ ] Implement Configuration tab
- [ ] Implement Logs tab

#### 4.3 Unified Connections View
- [ ] Create `frontend/src/views/vpn/VPNConnectionsView.vue`
- [ ] Implement cross-interface connection list
- [ ] Implement protocol and interface filters
- [ ] Implement connection actions (disconnect, delete)
- [ ] Implement geo visualization mode

### Phase 5: Modals & Components (Week 7)

#### 5.1 Interface Config Modal
- [ ] Create `frontend/src/components/vpn/UnifiedInterfaceConfigModal.vue`
- [ ] Implement protocol selection step
- [ ] Implement agent/name/port configuration
- [ ] Implement role/mode selection
- [ ] Implement WireGuard-specific fields
- [ ] Implement OpenVPN-specific fields
- [ ] Implement IPSec-specific fields (stub)
- [ ] Add form validation

#### 5.2 Connection Config Modal
- [ ] Create `frontend/src/components/vpn/UnifiedConnectionModal.vue`
- [ ] Implement WireGuard peer form
- [ ] Implement OpenVPN client form
- [ ] Implement IPSec tunnel form (stub)
- [ ] Add form validation

#### 5.3 Shared Components
- [ ] Update `VPNProtocolBadge.vue` if needed
- [ ] Create `VPNRoleBadge.vue` for role display
- [ ] Create `VPNModeBadge.vue` for mode display
- [ ] Update `AllowedIpsGeneratorModal.vue` for unified use

### Phase 6: Router & Navigation (Week 8)

#### 6.1 Route Configuration
- [ ] Add unified VPN routes to router
- [ ] Add legacy route redirects (backwards compatibility)
- [ ] Update navigation menu
- [ ] Add breadcrumb support

### Phase 7: Testing & Validation (Week 9)

#### 7.1 Backend Tests
- [ ] Unit tests for unified types
- [ ] Unit tests for unified repository
- [ ] Integration tests for unified handlers
- [ ] Test auth middleware application
- [ ] Test protocol dispatch logic

#### 7.2 Frontend Tests
- [ ] Unit tests for vpnServiceAdapter
- [ ] Unit tests for useUnifiedVPN composable
- [ ] Component tests for VPNInterfacesView
- [ ] Component tests for UnifiedInterfaceConfigModal
- [ ] E2E tests for interface CRUD

### Phase 8: IPSec Integration (Week 10-12)

#### 8.1 Database
- [ ] Create migration `081_ipsec_tables.sql`
- [ ] Create `ipsec_tunnels` table
- [ ] Create `ipsec_traffic_selectors` table
- [ ] Create `ipsec_sa_events` table
- [ ] Add to unified views

#### 8.2 Backend
- [ ] Create `cmd/gateway/ipsec_types.go`
- [ ] Create `cmd/gateway/ipsec_repository.go`
- [ ] Add IPSec handlers to unified API
- [ ] Implement IPSec-specific validation

#### 8.3 Agent
- [ ] Create `cmd/agent/websocket_agent_ipsec.go`
- [ ] Implement `ipsec_create_tunnel` command
- [ ] Implement `ipsec_delete_tunnel` command
- [ ] Implement `ipsec_start_tunnel` command
- [ ] Implement `ipsec_stop_tunnel` command
- [ ] Implement `ipsec_rekey_tunnel` command
- [ ] Integration with strongSwan/libreswan

#### 8.4 Frontend
- [ ] Add IPSec fields to UnifiedInterfaceConfigModal
- [ ] Add IPSec-specific detail view sections
- [ ] Add IPSec connection (tunnel) modal
- [ ] Add IKE/SA status visualization

---

## PART 5: FRONTEND RESTRUCTURING

### 5.1 Current Directory Structure (To Reorganize)

```
frontend/src/
├── views/
│   ├── InterfacesView.vue          # WireGuard - TOP LEVEL (inconsistent)
│   ├── PeersView.vue               # WireGuard - TOP LEVEL (inconsistent)
│   └── vpn/
│       ├── VPNOverview.vue         # Dashboard
│       ├── ActiveShields.vue       # Overlay clients
│       ├── wireguard/
│       │   └── WireGuardInterfaceDetail.vue
│       └── openvpn/
│           ├── OpenVPNInterfaces.vue
│           ├── AddOpenVPNInterface.vue
│           ├── OpenVPNInterfaceDetail.vue
│           ├── OpenVPNClients.vue
│           ├── OpenVPNClientDetail.vue
│           ├── OpenVPNPKI.vue
│           └── OpenVPNCADetail.vue
│
├── components/
│   ├── interfaces/
│   │   └── InterfaceRoleModeModal.vue  # WireGuard only
│   ├── peers/
│   │   ├── AddSimplePeerModal.vue
│   │   ├── AllowedIpsGeneratorModal.vue
│   │   └── ClientConfigDownloadModal.vue
│   ├── openvpn/
│   │   ├── ClientTemplateModal.vue
│   │   └── OpenVPNClientsGeoGraph.vue
│   └── vpn/
│       ├── VPNProtocolBadge.vue
│       └── VPNStatusIndicator.vue
│
└── services/
    ├── interfacesApi.js            # WireGuard
    ├── openvpnApi.js               # OpenVPN (22,941 lines!)
    └── openvpnOverlayApi.js
```

### 5.2 Target Directory Structure (Reorganized)

```
frontend/src/
├── views/vpn/
│   ├── VPNOverview.vue             # Dashboard
│   ├── VPNInterfacesView.vue       # NEW: Unified interfaces list
│   ├── VPNInterfaceDetail.vue      # NEW: Unified interface detail
│   ├── VPNConnectionsView.vue      # NEW: Unified connections
│   ├── ActiveShields.vue           # Overlay clients
│   ├── pki/                        # OpenVPN PKI
│   │   ├── PKIManagement.vue
│   │   └── CADetail.vue
│   └── _legacy/                    # Backwards compatibility redirects
│
├── components/vpn/
│   ├── shared/                     # Shared across protocols
│   │   ├── VPNProtocolBadge.vue
│   │   ├── VPNRoleBadge.vue        # NEW
│   │   └── AllowedIpsGeneratorModal.vue
│   ├── interfaces/                 # Interface management
│   │   └── UnifiedInterfaceConfigModal.vue
│   ├── connections/                # Connection management
│   │   ├── UnifiedConnectionModal.vue
│   │   └── ConnectionGeoGraph.vue  # Merged
│   └── overlay/                    # Overlay routing
│
├── services/
│   ├── vpnServiceAdapter.js        # NEW: Unified adapter
│   ├── api/                        # Protocol-specific APIs
│   │   ├── wireguardApi.js
│   │   ├── openvpnApi.js           # Refactored
│   │   └── ipsecApi.js             # NEW
│   └── legacy/                     # Backwards compatibility
│
└── composables/vpn/
    ├── useUnifiedVPN.js            # NEW
    ├── useVPNInterfaces.js         # NEW
    └── useVPNConnections.js        # NEW
```

### 5.3 Frontend Migration Tasks

#### Phase A: Service Layer Restructuring
- [ ] Create `frontend/src/services/vpnServiceAdapter.js`
- [ ] Create `frontend/src/services/api/` directory
- [ ] Split `openvpnApi.js` (22k lines) into smaller modules
- [ ] Create legacy re-exports for backwards compatibility

#### Phase B: Component Consolidation
- [ ] Create `frontend/src/components/vpn/` unified structure
- [ ] Merge `PeersGeoGraph.vue` + `OpenVPNClientsGeoGraph.vue`
- [ ] Move overlay components to `overlay/` subdirectory

#### Phase C: View Consolidation
- [ ] Create `VPNInterfacesView.vue` (unified)
- [ ] Create `VPNInterfaceDetail.vue` (unified)
- [ ] Create `VPNConnectionsView.vue` (unified)
- [ ] Move legacy views to `_legacy/` with redirects

#### Phase D: Composables Creation
- [ ] Create `frontend/src/composables/vpn/` directory
- [ ] Create `useUnifiedVPN.js`
- [ ] Create `useVPNInterfaces.js`
- [ ] Create `useVPNConnections.js`

#### Phase E: Router Updates
- [ ] Update router with new unified routes
- [ ] Add legacy route redirects
- [ ] Update navigation menu

---

## PART 6: COMPLIANCE CHECKLIST

### CLAUDE.md Compliance

- [ ] No hardcoded values (all dynamic)
- [ ] No emojis in commit messages
- [ ] Struct fields ≤15 (use composition)
- [ ] Function complexity ≤50 lines
- [ ] 80%+ test coverage
- [ ] All shell commands with sudo (agent only)
- [ ] Gateway-only database access
- [ ] WebSocket-only agent communication
- [ ] Auth middleware on all protected endpoints
- [ ] Input validation on all requests
- [ ] Security headers on all responses

### Architecture Compliance

- [ ] Agent ↔ Gateway: WebSocket ONLY
- [ ] Agent: VPN tools + shell access (sudo)
- [ ] Gateway: Database read/write
- [ ] API: CORS → SecurityHeaders → RateLimit → RequireAuth
- [ ] Frontend ↔ Gateway: HTTP REST with Bearer token
- [ ] Perfect API alignment (request/response match)

---

## SUMMARY

**Total Estimated Effort:** 10-12 weeks

### Code Changes Overview

| Category | New Lines | Removed Lines | Net Change |
|----------|-----------|---------------|------------|
| Backend Gateway | ~2,500 | ~500 | +2,000 |
| Backend Agent | ~700 | ~200 | +500 |
| Frontend Services | ~1,000 | ~20,000 (split) | -19,000 |
| Frontend Views | ~2,500 | ~4,500 (unified) | -2,000 |
| Frontend Components | ~2,000 | ~1,500 (merged) | +500 |
| Database Migrations | ~300 | 0 | +300 |
| **TOTAL** | ~9,000 | ~26,700 | **-17,700** |

### Key Benefits

1. **Single Interface** for all VPN protocols (WireGuard, OpenVPN, IPSec)
2. **Consistent UI/UX** across protocols with protocol toggle
3. **Easy Protocol Addition** - IPSec, L2TP, SSTP become simple extensions
4. **~70% Code Reduction** in frontend services (22k → 2.4k lines)
5. **Unified Overlay Routing** for all protocols
6. **Protocol-agnostic Connection Management** (peers/clients unified)
7. **Clean Directory Structure** for better maintainability
8. **Backwards Compatibility** via legacy redirects

### Implementation Priority

**Phase 1 (Critical - Week 1-4):**
- Database views and migrations
- Unified backend handlers
- vpnServiceAdapter.js
- VPNInterfacesView.vue

**Phase 2 (Important - Week 5-7):**
- Frontend restructuring
- Component consolidation
- openvpnApi.js split

**Phase 3 (Enhancement - Week 8-10):**
- IPSec integration
- Composables creation
- Testing and validation

**Phase 4 (Polish - Week 11-12):**
- Legacy deprecation
- Documentation
- Performance optimization
