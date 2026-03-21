# Shield-Provider Verlinkung - Implementierungskonzept

**Version:** 1.1.0
**Datum:** 27. Dezember 2025
**Status:** KONZEPT - Zur Review

---

## 1. Übersicht

### 1.1 Problemstellung

Wenn ein Overlay Shield Netzwerk (WireGuard ODER OpenVPN) erstellt wird und ein existierendes VPN Overlay Provider Interface (WireGuard ODER OpenVPN) ausgewählt wird, muss der Traffic der Shield-Clients durch den Provider-Tunnel geroutet werden. Aktuell fehlt diese Verlinkung.

### 1.2 Ziel

Shield-Clients (WireGuard oder OpenVPN) sollen ihren Traffic durch einen existierenden VPN-Provider-Tunnel (WireGuard oder OpenVPN) routen können - **alle 4 Kombinationen werden unterstützt**.

### 1.3 Unterstützte Kombinationen

| # | Shield (Client) | Provider (Exit) | Use Case |
|---|-----------------|-----------------|----------|
| 1 | WireGuard | WireGuard | WG Clients → WG VPN Exit |
| 2 | WireGuard | OpenVPN | WG Clients → OVPN VPN Exit |
| 3 | OpenVPN | WireGuard | OVPN Clients → WG VPN Exit |
| 4 | OpenVPN | OpenVPN | OVPN Clients → OVPN VPN Exit |

### 1.4 Architektur-Compliance

```
┌─────────────┐     HTTPS/WSS      ┌─────────────┐     WebSocket      ┌─────────────┐
│   Frontend  │ ◄──────────────────► │   Gateway   │ ◄─────────────────► │    Agent    │
│   (Vue 3)   │   Auth: JWT Bearer  │  (Go HTTP)  │   Auth: Agent-ID   │   (Go WS)   │
└─────────────┘                     └──────┬──────┘                     └─────────────┘
                                           │
                                           │ SQL
                                           ▼
                                    ┌─────────────┐
                                    │  PostgreSQL │
                                    └─────────────┘
```

**Regeln:**
- Frontend ↔ Gateway: HTTPS mit JWT Bearer Token
- Gateway ↔ Agent: WebSocket mit Agent-ID Authentifizierung
- Nur Gateway kommuniziert mit Datenbank
- Agent führt System-Commands aus (ip, iptables, etc.)

---

## 2. Protokoll-spezifische Details

### 2.1 Naming Conventions

| Komponente | WireGuard | OpenVPN |
|------------|-----------|---------|
| **Namespace** | `ns-{peer_name}` | `ns-ovpn-{exit_name}` |
| **Veth Host** | `v0-{peer_id}` | `v0-ovpn-{exit_id}` |
| **Veth NS** | `v1-{peer_id}` | `v1-ovpn-{exit_id}` |
| **Tunnel Device** | `wg0` | `tun0` |
| **Subnet Range** | `10.200.x.x/30` | `10.201.x.x/30` |
| **Routing Table Base** | `1000 + peer_id` | `2000 + exit_id` |

### 2.2 Shield Interface Subnets

| Shield Type | Interface Role | Typical Subnet |
|-------------|----------------|----------------|
| WireGuard Shield | `overlay_clients` | `10.100.113.0/24` (from interface address) |
| OpenVPN Shield | OpenVPN Server | `10.8.0.0/24` (from server config) |

### 2.3 Provider Details Lookup

**WireGuard Provider** (from `wireguard_peers` + `wireguard_interfaces`):
```sql
SELECT
    p.id as peer_id,
    p.peer_name,
    p.network_namespace,
    i.interface_name,
    i.agent_id
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.interface_role = 'overlay_providers'
  AND p.network_namespace IS NOT NULL
```

**OpenVPN Provider** (from `openvpn_overlay_exits`):
```sql
SELECT
    e.id as exit_id,
    e.exit_name,
    CONCAT('ns-ovpn-', e.exit_name) as namespace,
    e.provider_id,
    p.agent_id
FROM openvpn_overlay_exits e
JOIN openvpn_overlay_providers p ON e.provider_id = p.id
WHERE e.is_active = true
```

### 2.4 Traffic Flow - Alle 4 Kombinationen

#### Kombination 1: WireGuard Shield → WireGuard Provider

```
WG Client (10.100.113.5)
    │
    ▼ ip rule: from 10.100.113.0/24 lookup 6000
    │
    ▼ table 6000: default via 10.200.X.1 (WG Provider veth)
    │
    ▼ WG Provider Namespace (ns-mullvad-nl)
    │
    ▼ NAT MASQUERADE → wg0
    │
    ▼ WireGuard Tunnel → Internet
```

#### Kombination 2: WireGuard Shield → OpenVPN Provider

```
WG Client (10.100.113.5)
    │
    ▼ ip rule: from 10.100.113.0/24 lookup 6000
    │
    ▼ table 6000: default via 10.201.X.1 (OVPN Provider veth)
    │
    ▼ OVPN Provider Namespace (ns-ovpn-mullvad-nl)
    │
    ▼ NAT MASQUERADE → tun0
    │
    ▼ OpenVPN Tunnel → Internet
```

#### Kombination 3: OpenVPN Shield → WireGuard Provider

```
OVPN Client (10.8.0.5)
    │
    ▼ ip rule: from 10.8.0.0/24 lookup 6000
    │
    ▼ table 6000: default via 10.200.X.1 (WG Provider veth)
    │
    ▼ WG Provider Namespace (ns-mullvad-nl)
    │
    ▼ NAT MASQUERADE → wg0
    │
    ▼ WireGuard Tunnel → Internet
```

#### Kombination 4: OpenVPN Shield → OpenVPN Provider

```
OVPN Client (10.8.0.5)
    │
    ▼ ip rule: from 10.8.0.0/24 lookup 6000
    │
    ▼ table 6000: default via 10.201.X.1 (OVPN Provider veth)
    │
    ▼ OVPN Provider Namespace (ns-ovpn-mullvad-nl)
    │
    ▼ NAT MASQUERADE → tun0
    │
    ▼ OpenVPN Tunnel → Internet
```

---

## 3. Datenbank-Schema

### 3.1 Existierende Tabellen (relevant)

```sql
-- WireGuard Shield Interfaces
wireguard_interfaces (
    id, agent_id, interface_name, interface_role, address,
    overlay_provider_interface_id,  -- Link zu Provider
    overlay_provider_vpn_type,      -- 'wireguard' oder 'openvpn'
    overlay_routing_policy
)

-- OpenVPN Shield Interfaces
openvpn_interfaces (
    id, agent_id, interface_name, interface_role, server_network,
    overlay_provider_interface_id,  -- Link zu Provider
    overlay_provider_vpn_type,      -- 'wireguard' oder 'openvpn'
    overlay_routing_policy
)

-- WireGuard Provider Peers (mit Namespace)
wireguard_peers (
    id, interface_id, peer_name, network_namespace,
    -- interface_id -> wireguard_interfaces WHERE interface_role = 'overlay_providers'
)

-- OpenVPN Provider Exits (mit Namespace)
openvpn_overlay_exits (
    id, provider_id, exit_name, is_active
    -- Namespace: ns-ovpn-{exit_name}
)
```

### 3.2 Neue Tabelle: overlay_shield_provider_links

```sql
CREATE TABLE overlay_shield_provider_links (
    id SERIAL PRIMARY KEY,

    -- Shield Interface (das Client-Interface)
    shield_interface_id INTEGER NOT NULL,
    shield_interface_type VARCHAR(20) NOT NULL CHECK (shield_interface_type IN ('wireguard', 'openvpn')),
    shield_interface_name VARCHAR(255) NOT NULL,
    shield_agent_id VARCHAR(255) NOT NULL,
    shield_client_subnet VARCHAR(50) NOT NULL,  -- z.B. "10.100.113.0/24" oder "10.8.0.0/24"

    -- Provider (der VPN-Tunnel)
    provider_type VARCHAR(20) NOT NULL CHECK (provider_type IN ('wireguard', 'openvpn')),
    provider_agent_id VARCHAR(255) NOT NULL,

    -- WireGuard Provider (wenn provider_type = 'wireguard')
    provider_wg_peer_id INTEGER REFERENCES wireguard_peers(id),
    provider_wg_interface_id INTEGER REFERENCES wireguard_interfaces(id),

    -- OpenVPN Provider (wenn provider_type = 'openvpn')
    provider_ovpn_exit_id INTEGER REFERENCES openvpn_overlay_exits(id),
    provider_ovpn_provider_id INTEGER,

    -- Namespace & Veth (berechnet aus Provider-Daten)
    provider_namespace VARCHAR(255) NOT NULL,
    provider_veth_host VARCHAR(50) NOT NULL,
    provider_veth_ns VARCHAR(50) NOT NULL,
    provider_veth_host_ip VARCHAR(50) NOT NULL,
    provider_veth_ns_ip VARCHAR(50) NOT NULL,
    provider_tunnel_device VARCHAR(20) NOT NULL,  -- 'wg0' oder 'tun0'

    -- Routing Configuration
    routing_table_base INTEGER DEFAULT 6000,
    routing_priority INTEGER DEFAULT 100,

    -- Status
    link_status VARCHAR(20) DEFAULT 'pending' CHECK (link_status IN ('pending', 'activating', 'active', 'error', 'deactivating', 'inactive')),
    last_error TEXT,
    routing_rules_count INTEGER DEFAULT 0,
    nat_rules_count INTEGER DEFAULT 0,

    -- Timestamps
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    activated_at TIMESTAMP,
    deactivated_at TIMESTAMP,

    -- Constraints
    CONSTRAINT unique_shield_provider UNIQUE (shield_interface_id, shield_interface_type, provider_namespace),
    CONSTRAINT valid_wg_provider CHECK (
        provider_type != 'wireguard' OR (provider_wg_peer_id IS NOT NULL AND provider_wg_interface_id IS NOT NULL)
    ),
    CONSTRAINT valid_ovpn_provider CHECK (
        provider_type != 'openvpn' OR provider_ovpn_exit_id IS NOT NULL
    )
);

-- Indexes
CREATE INDEX idx_ospl_shield ON overlay_shield_provider_links(shield_interface_id, shield_interface_type);
CREATE INDEX idx_ospl_provider_wg ON overlay_shield_provider_links(provider_wg_peer_id) WHERE provider_type = 'wireguard';
CREATE INDEX idx_ospl_provider_ovpn ON overlay_shield_provider_links(provider_ovpn_exit_id) WHERE provider_type = 'openvpn';
CREATE INDEX idx_ospl_status ON overlay_shield_provider_links(link_status);
CREATE INDEX idx_ospl_agent ON overlay_shield_provider_links(shield_agent_id);
```

### 3.3 Hilfsfunktionen für Provider-Lookup

```sql
-- View für einheitlichen Provider-Zugriff
CREATE OR REPLACE VIEW v_overlay_providers AS
-- WireGuard Providers
SELECT
    'wireguard' as provider_type,
    p.id as provider_id,
    p.peer_name as provider_name,
    p.network_namespace as namespace,
    CONCAT('v0-', p.id) as veth_host,
    CONCAT('v1-', p.id) as veth_ns,
    CONCAT('10.200.', (p.id % 255), '.1/30') as veth_host_ip,
    CONCAT('10.200.', (p.id % 255), '.2/30') as veth_ns_ip,
    'wg0' as tunnel_device,
    i.agent_id,
    i.interface_name as interface_name,
    p.is_connected as is_active
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.interface_role = 'overlay_providers'
  AND p.network_namespace IS NOT NULL

UNION ALL

-- OpenVPN Providers
SELECT
    'openvpn' as provider_type,
    e.id as provider_id,
    e.exit_name as provider_name,
    CONCAT('ns-ovpn-', e.exit_name) as namespace,
    CONCAT('v0-ovpn-', e.id) as veth_host,
    CONCAT('v1-ovpn-', e.id) as veth_ns,
    CONCAT('10.201.', (e.id % 255), '.1/30') as veth_host_ip,
    CONCAT('10.201.', (e.id % 255), '.2/30') as veth_ns_ip,
    'tun0' as tunnel_device,
    pr.agent_id,
    CONCAT('ovpn-', pr.provider_name) as interface_name,
    e.is_active
FROM openvpn_overlay_exits e
JOIN openvpn_overlay_providers pr ON e.provider_id = pr.id
WHERE e.is_active = true;
```

---

## 4. API Endpoints (Gateway)

Alle Endpoints erfordern JWT Authentication: `Authorization: Bearer <token>`

### 4.1 Shield-Provider Link erstellen

```
POST /api/v1/overlay/shield-links
Authorization: Bearer <JWT>
Content-Type: application/json

Request:
{
    "shield_interface_id": 123,
    "shield_interface_type": "wireguard",    // oder "openvpn"
    "provider_type": "openvpn",              // oder "wireguard"
    "provider_id": 456,                      // peer_id (WG) oder exit_id (OVPN)
    "auto_activate": true                    // Optional: sofort aktivieren
}

Response (201 Created):
{
    "status": "success",
    "link": {
        "id": 1,
        "shield_interface_id": 123,
        "shield_interface_type": "wireguard",
        "shield_interface_name": "wgShield1",
        "shield_client_subnet": "10.100.113.0/24",
        "provider_type": "openvpn",
        "provider_namespace": "ns-ovpn-mullvad-nl",
        "provider_tunnel_device": "tun0",
        "link_status": "pending"
    }
}
```

### 4.2 Shield-Provider Link aktivieren

```
POST /api/v1/overlay/shield-links/{link_id}/activate
Authorization: Bearer <JWT>

Response (200 OK):
{
    "status": "success",
    "message": "Link activation initiated",
    "link_id": 1,
    "link_status": "activating"
}
```

### 4.3 Shield-Provider Link deaktivieren

```
POST /api/v1/overlay/shield-links/{link_id}/deactivate
Authorization: Bearer <JWT>

Response (200 OK):
{
    "status": "success",
    "message": "Link deactivation initiated",
    "link_status": "deactivating"
}
```

### 4.4 Shield-Provider Links auflisten

```
GET /api/v1/overlay/shield-links
    ?shield_interface_id={id}
    &shield_type={wireguard|openvpn}
    &provider_type={wireguard|openvpn}
    &status={active|inactive|error}
Authorization: Bearer <JWT>

Response (200 OK):
{
    "status": "success",
    "links": [
        {
            "id": 1,
            "shield_interface_id": 123,
            "shield_interface_type": "wireguard",
            "shield_interface_name": "wgShield1",
            "shield_client_subnet": "10.100.113.0/24",
            "provider_type": "openvpn",
            "provider_name": "mullvad-nl",
            "provider_namespace": "ns-ovpn-mullvad-nl",
            "provider_tunnel_device": "tun0",
            "link_status": "active",
            "routing_rules_count": 3,
            "nat_rules_count": 2,
            "activated_at": "2025-12-27T15:30:00Z"
        }
    ],
    "count": 1
}
```

### 4.5 Verfügbare Provider auflisten

```
GET /api/v1/overlay/available-providers
    ?type={wireguard|openvpn|all}
    &agent_id={agent_id}
Authorization: Bearer <JWT>

Response (200 OK):
{
    "status": "success",
    "providers": [
        {
            "provider_type": "wireguard",
            "provider_id": 456,
            "provider_name": "mullvad-se",
            "namespace": "ns-mullvad-se",
            "tunnel_device": "wg0",
            "agent_id": "agent-001",
            "is_active": true,
            "country_code": "SE",
            "city": "Stockholm"
        },
        {
            "provider_type": "openvpn",
            "provider_id": 789,
            "provider_name": "mullvad-nl",
            "namespace": "ns-ovpn-mullvad-nl",
            "tunnel_device": "tun0",
            "agent_id": "agent-001",
            "is_active": true,
            "country_code": "NL",
            "city": "Amsterdam"
        }
    ],
    "count": 2
}
```

### 4.6 Shield-Provider Link löschen

```
DELETE /api/v1/overlay/shield-links/{link_id}
Authorization: Bearer <JWT>

Response (200 OK):
{
    "status": "success",
    "message": "Link deleted and routing cleaned up"
}
```

---

## 5. WebSocket Messages (Gateway ↔ Agent)

### 5.1 Gateway → Agent: Link aktivieren (Universal)

```json
{
    "type": "shield_provider_link_activate",
    "request_id": "uuid-v4",
    "data": {
        "link_id": 1,

        // Shield Information
        "shield_interface_id": 123,
        "shield_interface_type": "wireguard",       // oder "openvpn"
        "shield_interface_name": "wgShield1",
        "shield_client_subnet": "10.100.113.0/24",  // WG: aus interface.address, OVPN: aus server_network

        // Provider Information (protokoll-agnostisch)
        "provider_type": "openvpn",                 // oder "wireguard"
        "provider_id": 456,                         // peer_id (WG) oder exit_id (OVPN)
        "provider_namespace": "ns-ovpn-mullvad-nl", // ns-{peer_name} (WG) oder ns-ovpn-{exit_name} (OVPN)
        "provider_veth_host": "v0-ovpn-456",        // v0-{peer_id} (WG) oder v0-ovpn-{exit_id} (OVPN)
        "provider_veth_ns": "v1-ovpn-456",
        "provider_veth_host_ip": "10.201.200.1",    // 10.200.x.x (WG) oder 10.201.x.x (OVPN)
        "provider_veth_ns_ip": "10.201.200.2",
        "provider_tunnel_device": "tun0",           // wg0 (WG) oder tun0 (OVPN)

        // Routing Configuration
        "routing_table_base": 6000,
        "routing_priority": 100
    }
}
```

### 5.2 Agent → Gateway: Link Status Update

```json
{
    "type": "shield_provider_link_status",
    "data": {
        "link_id": 1,
        "request_id": "uuid-v4",
        "status": "active",                         // pending, activating, active, error, deactivating, inactive
        "shield_interface_type": "wireguard",
        "provider_type": "openvpn",
        "routing_rules_created": 3,
        "nat_rules_created": 2,
        "return_routes_created": 1,
        "execution_time_ms": 156,
        "error": null
    }
}
```

### 5.3 Gateway → Agent: Link deaktivieren

```json
{
    "type": "shield_provider_link_deactivate",
    "request_id": "uuid-v4",
    "data": {
        "link_id": 1,
        "shield_client_subnet": "10.100.113.0/24",
        "provider_type": "openvpn",
        "provider_namespace": "ns-ovpn-mullvad-nl",
        "provider_tunnel_device": "tun0",
        "routing_table_base": 6000
    }
}
```

### 5.4 Gateway → Agent: Client Routing hinzufügen

Wird gesendet wenn ein Client sich mit dem Shield-Interface verbindet.

```json
{
    "type": "shield_client_route_add",
    "request_id": "uuid-v4",
    "data": {
        "link_id": 1,
        "client_protocol": "wireguard",             // oder "openvpn"
        "client_ip": "10.100.113.5",
        "client_peer_id": 789,                      // WG peer_id oder OVPN client_id

        "provider_type": "openvpn",
        "provider_namespace": "ns-ovpn-mullvad-nl",
        "provider_veth_host_ip": "10.201.200.1",
        "provider_tunnel_device": "tun0",

        "routing_table": 6005,                      // Individueller Table für Client
        "routing_priority": 50
    }
}
```

### 5.5 Gateway → Agent: Client Routing entfernen

Wird gesendet wenn ein Client sich vom Shield-Interface trennt.

```json
{
    "type": "shield_client_route_remove",
    "request_id": "uuid-v4",
    "data": {
        "link_id": 1,
        "client_ip": "10.100.113.5",
        "client_peer_id": 789,
        "routing_table": 6005
    }
}
```

### 5.6 Agent → Gateway: Client Routing Status

```json
{
    "type": "shield_client_route_status",
    "data": {
        "link_id": 1,
        "request_id": "uuid-v4",
        "client_ip": "10.100.113.5",
        "action": "added",                          // oder "removed"
        "success": true,
        "error": null
    }
}
```

---

## 6. Agent Implementation

### 6.1 Neue Datei: `websocket_agent_shield_provider_link.go`

```go
package main

// ============================================================================
// WEBSOCKET AGENT SHIELD-PROVIDER LINK COMMANDS
// ============================================================================
//
// This file implements UNIVERSAL commands for linking Shield interfaces
// (WireGuard OR OpenVPN) to existing VPN Provider tunnels (WireGuard OR OpenVPN).
//
// Supported Combinations:
// - WireGuard Shield → WireGuard Provider
// - WireGuard Shield → OpenVPN Provider
// - OpenVPN Shield → WireGuard Provider
// - OpenVPN Shield → OpenVPN Provider
//
// Architecture:
//   Gateway (DB + Business Logic) → WebSocket → Agent (System Commands)
//
// Traffic Flow after linking:
//   Shield Client → ip rule → Provider Namespace → VPN Tunnel → Internet
//
// Commands:
// - shield_provider_link_activate: Create routing rules for link
// - shield_provider_link_deactivate: Remove routing rules
// - shield_client_route_add: Add routing for specific client
// - shield_client_route_remove: Remove routing for specific client
//
// Compliance: CLAUDE.md - Agent executes system commands, no DB access

import (
    "fmt"
    "strings"
    "time"

    "github.com/hoep/privycs/pkg/logger"
)

// ShieldProviderLinkParams contains all parameters for link activation
// Protocol-agnostic: works for WG→WG, WG→OVPN, OVPN→WG, OVPN→OVPN
type ShieldProviderLinkParams struct {
    LinkID              int
    RequestID           string

    // Shield (Client) Interface
    ShieldInterfaceID   int
    ShieldInterfaceType string  // "wireguard" or "openvpn"
    ShieldInterfaceName string
    ShieldClientSubnet  string  // e.g., "10.100.113.0/24" or "10.8.0.0/24"

    // Provider (Exit) Tunnel
    ProviderType        string  // "wireguard" or "openvpn"
    ProviderID          int     // peer_id (WG) or exit_id (OVPN)
    ProviderNamespace   string  // ns-{name} (WG) or ns-ovpn-{name} (OVPN)
    ProviderVethHost    string  // v0-{id} (WG) or v0-ovpn-{id} (OVPN)
    ProviderVethNs      string
    ProviderVethHostIP  string  // 10.200.x.x (WG) or 10.201.x.x (OVPN)
    ProviderVethNsIP    string
    ProviderTunnelDev   string  // "wg0" (WG) or "tun0" (OVPN)

    // Routing
    RoutingTableBase    int
    RoutingPriority     int
}

// shieldProviderLinkActivateCommand creates routing infrastructure for shield-provider link
// Works for all 4 protocol combinations
func (w *WebSocketAgent) shieldProviderLinkActivateCommand(args map[string]interface{}) *CommandResult {
    startTime := time.Now()

    // Parse parameters
    params, err := parseShieldProviderLinkParams(args)
    if err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    logger.Info("Activating shield-provider link: %s shield → %s provider (ns: %s)",
        params.ShieldInterfaceType, params.ProviderType, params.ProviderNamespace)

    // Step 1: Verify provider namespace exists
    if !w.namespaceExists(params.ProviderNamespace) {
        return &CommandResult{
            Success: false,
            Error:   fmt.Sprintf("provider namespace %s not found", params.ProviderNamespace),
        }
    }

    routingRules := 0
    natRules := 0
    returnRoutes := 0

    // Step 2: Create routing table for shield subnet traffic
    if err := w.addShieldRoutingTable(params); err != nil {
        return &CommandResult{Success: false, Error: fmt.Sprintf("routing table failed: %v", err)}
    }
    routingRules++

    // Step 3: Add ip rule for shield client subnet
    if err := w.addShieldIPRule(params); err != nil {
        return &CommandResult{Success: false, Error: fmt.Sprintf("ip rule failed: %v", err)}
    }
    routingRules++

    // Step 4: Add NAT MASQUERADE in provider namespace
    if err := w.addShieldNATMasquerade(params); err != nil {
        logger.Warning("NAT MASQUERADE warning: %v", err)
    } else {
        natRules++
    }

    // Step 5: Add return route in provider namespace
    if err := w.addShieldReturnRoute(params); err != nil {
        logger.Warning("Return route warning: %v", err)
    } else {
        returnRoutes++
    }

    executionTime := time.Since(startTime).Milliseconds()

    logger.Info("Shield-provider link activated: %s → %s in %dms (rules: %d, nat: %d, routes: %d)",
        params.ShieldClientSubnet, params.ProviderNamespace, executionTime,
        routingRules, natRules, returnRoutes)

    return &CommandResult{
        Success: true,
        Result: map[string]interface{}{
            "link_id":               params.LinkID,
            "request_id":            params.RequestID,
            "status":                "active",
            "shield_interface_type": params.ShieldInterfaceType,
            "provider_type":         params.ProviderType,
            "routing_rules_created": routingRules,
            "nat_rules_created":     natRules,
            "return_routes_created": returnRoutes,
            "execution_time_ms":     executionTime,
        },
    }
}
```

### 6.2 Helper Functions

```go
// namespaceExists checks if a network namespace exists
func (w *WebSocketAgent) namespaceExists(namespace string) bool {
    cmd := execCommand("ip", "netns", "list")
    output, err := cmd.Output()
    if err != nil {
        return false
    }
    return strings.Contains(string(output), namespace)
}

// addShieldRoutingTable creates routing table with default via provider veth
func (w *WebSocketAgent) addShieldRoutingTable(p *ShieldProviderLinkParams) error {
    // ip route add default via {provider_veth_host_ip} table {routing_table_base}
    vethIP := strings.Split(p.ProviderVethHostIP, "/")[0]
    cmd := execCommand("sudo", "ip", "route", "add", "default",
        "via", vethIP, "table", fmt.Sprintf("%d", p.RoutingTableBase))
    if output, err := cmd.CombinedOutput(); err != nil {
        if !strings.Contains(string(output), "File exists") {
            return fmt.Errorf("%s", string(output))
        }
    }
    return nil
}

// addShieldIPRule adds ip rule for shield client subnet
func (w *WebSocketAgent) addShieldIPRule(p *ShieldProviderLinkParams) error {
    // ip rule add from {shield_client_subnet} lookup {routing_table_base} priority {priority}
    cmd := execCommand("sudo", "ip", "rule", "add",
        "from", p.ShieldClientSubnet,
        "lookup", fmt.Sprintf("%d", p.RoutingTableBase),
        "priority", fmt.Sprintf("%d", p.RoutingPriority))
    if output, err := cmd.CombinedOutput(); err != nil {
        if !strings.Contains(string(output), "File exists") {
            return fmt.Errorf("%s", string(output))
        }
    }
    return nil
}

// addShieldNATMasquerade adds NAT MASQUERADE in provider namespace
func (w *WebSocketAgent) addShieldNATMasquerade(p *ShieldProviderLinkParams) error {
    // Check if rule exists
    checkCmd := execCommand("sudo", "ip", "netns", "exec", p.ProviderNamespace,
        "iptables", "-t", "nat", "-C", "POSTROUTING",
        "-s", p.ShieldClientSubnet, "-o", p.ProviderTunnelDev, "-j", "MASQUERADE")
    if checkCmd.Run() == nil {
        return nil // Rule already exists
    }

    // Add rule
    cmd := execCommand("sudo", "ip", "netns", "exec", p.ProviderNamespace,
        "iptables", "-t", "nat", "-A", "POSTROUTING",
        "-s", p.ShieldClientSubnet, "-o", p.ProviderTunnelDev, "-j", "MASQUERADE")
    if output, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("%s", string(output))
    }
    return nil
}

// addShieldReturnRoute adds return route in provider namespace for shield subnet
func (w *WebSocketAgent) addShieldReturnRoute(p *ShieldProviderLinkParams) error {
    vethIP := strings.Split(p.ProviderVethHostIP, "/")[0]
    cmd := execCommand("sudo", "ip", "netns", "exec", p.ProviderNamespace,
        "ip", "route", "add", p.ShieldClientSubnet, "via", vethIP)
    if output, err := cmd.CombinedOutput(); err != nil {
        if !strings.Contains(string(output), "File exists") {
            return fmt.Errorf("%s", string(output))
        }
    }
    return nil
}
```

### 6.3 System Commands - Alle 4 Kombinationen

#### WireGuard Shield → WireGuard Provider

```bash
# Provider namespace: ns-mullvad-se, veth: v0-456/v1-456, tunnel: wg0
ip netns list | grep "ns-mullvad-se"
ip route add default via 10.200.200.1 table 6000
ip rule add from 10.100.113.0/24 lookup 6000 priority 100
sudo ip netns exec ns-mullvad-se iptables -t nat -A POSTROUTING \
    -s 10.100.113.0/24 -o wg0 -j MASQUERADE
sudo ip netns exec ns-mullvad-se ip route add 10.100.113.0/24 via 10.200.200.1
```

#### WireGuard Shield → OpenVPN Provider

```bash
# Provider namespace: ns-ovpn-mullvad-nl, veth: v0-ovpn-789/v1-ovpn-789, tunnel: tun0
ip netns list | grep "ns-ovpn-mullvad-nl"
ip route add default via 10.201.200.1 table 6000
ip rule add from 10.100.113.0/24 lookup 6000 priority 100
sudo ip netns exec ns-ovpn-mullvad-nl iptables -t nat -A POSTROUTING \
    -s 10.100.113.0/24 -o tun0 -j MASQUERADE
sudo ip netns exec ns-ovpn-mullvad-nl ip route add 10.100.113.0/24 via 10.201.200.1
```

#### OpenVPN Shield → WireGuard Provider

```bash
# Shield subnet: 10.8.0.0/24 (OpenVPN server network)
# Provider namespace: ns-mullvad-se, tunnel: wg0
ip route add default via 10.200.200.1 table 6000
ip rule add from 10.8.0.0/24 lookup 6000 priority 100
sudo ip netns exec ns-mullvad-se iptables -t nat -A POSTROUTING \
    -s 10.8.0.0/24 -o wg0 -j MASQUERADE
sudo ip netns exec ns-mullvad-se ip route add 10.8.0.0/24 via 10.200.200.1
```

#### OpenVPN Shield → OpenVPN Provider

```bash
# Shield subnet: 10.8.0.0/24 (OpenVPN server network)
# Provider namespace: ns-ovpn-mullvad-nl, tunnel: tun0
ip route add default via 10.201.200.1 table 6000
ip rule add from 10.8.0.0/24 lookup 6000 priority 100
sudo ip netns exec ns-ovpn-mullvad-nl iptables -t nat -A POSTROUTING \
    -s 10.8.0.0/24 -o tun0 -j MASQUERADE
sudo ip netns exec ns-ovpn-mullvad-nl ip route add 10.8.0.0/24 via 10.201.200.1
```

---

## 7. Gateway Implementation

### 7.1 Neue Datei: `shield_provider_link_api.go`

```go
package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"

    "github.com/gorilla/mux"
)

// ============================================================================
// SHIELD-PROVIDER LINK API HANDLERS
// ============================================================================
//
// HTTP REST API for managing Shield-Provider links.
// All endpoints require JWT authentication.
// Supports all 4 protocol combinations:
// - WireGuard Shield → WireGuard/OpenVPN Provider
// - OpenVPN Shield → WireGuard/OpenVPN Provider
//
// Endpoints:
// POST   /api/v1/overlay/shield-links           - Create link
// GET    /api/v1/overlay/shield-links           - List links
// GET    /api/v1/overlay/available-providers    - List available providers
// POST   /api/v1/overlay/shield-links/{id}/activate    - Activate link
// POST   /api/v1/overlay/shield-links/{id}/deactivate  - Deactivate link
// DELETE /api/v1/overlay/shield-links/{id}      - Delete link

// CreateShieldLinkRequest represents the request to create a shield-provider link
type CreateShieldLinkRequest struct {
    ShieldInterfaceID   int    `json:"shield_interface_id"`
    ShieldInterfaceType string `json:"shield_interface_type"` // "wireguard" or "openvpn"
    ProviderType        string `json:"provider_type"`         // "wireguard" or "openvpn"
    ProviderID          int    `json:"provider_id"`           // peer_id (WG) or exit_id (OVPN)
    AutoActivate        bool   `json:"auto_activate"`
}

// HandleCreateShieldProviderLink creates a new shield-provider link
func (g *Gateway) HandleCreateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
    var req CreateShieldLinkRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate request
    if req.ShieldInterfaceID == 0 {
        http.Error(w, "shield_interface_id is required", http.StatusBadRequest)
        return
    }
    if req.ShieldInterfaceType != "wireguard" && req.ShieldInterfaceType != "openvpn" {
        http.Error(w, "shield_interface_type must be 'wireguard' or 'openvpn'", http.StatusBadRequest)
        return
    }
    if req.ProviderType != "wireguard" && req.ProviderType != "openvpn" {
        http.Error(w, "provider_type must be 'wireguard' or 'openvpn'", http.StatusBadRequest)
        return
    }
    if req.ProviderID == 0 {
        http.Error(w, "provider_id is required", http.StatusBadRequest)
        return
    }

    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
    defer cancel()

    // Get shield interface details
    shieldInfo, err := g.getShieldInterfaceInfo(ctx, req.ShieldInterfaceID, req.ShieldInterfaceType)
    if err != nil {
        http.Error(w, fmt.Sprintf("Shield interface not found: %v", err), http.StatusNotFound)
        return
    }

    // Get provider details (from v_overlay_providers view)
    providerInfo, err := g.getProviderInfo(ctx, req.ProviderType, req.ProviderID)
    if err != nil {
        http.Error(w, fmt.Sprintf("Provider not found: %v", err), http.StatusNotFound)
        return
    }

    // Insert link into database
    linkID, err := g.insertShieldProviderLink(ctx, shieldInfo, providerInfo)
    if err != nil {
        log.Printf("[ERROR] Failed to create shield-provider link: %v", err)
        http.Error(w, "Failed to create link", http.StatusInternalServerError)
        return
    }

    // Auto-activate if requested
    if req.AutoActivate {
        go g.activateShieldProviderLinkAsync(linkID)
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status": "success",
        "link": map[string]interface{}{
            "id":                    linkID,
            "shield_interface_id":   shieldInfo.InterfaceID,
            "shield_interface_type": shieldInfo.InterfaceType,
            "shield_interface_name": shieldInfo.InterfaceName,
            "shield_client_subnet":  shieldInfo.ClientSubnet,
            "provider_type":         providerInfo.ProviderType,
            "provider_namespace":    providerInfo.Namespace,
            "provider_tunnel_device": providerInfo.TunnelDevice,
            "link_status":           "pending",
        },
    })
}

// HandleListAvailableProviders lists all available VPN providers
func (g *Gateway) HandleListAvailableProviders(w http.ResponseWriter, r *http.Request) {
    providerType := r.URL.Query().Get("type")
    agentID := r.URL.Query().Get("agent_id")

    ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
    defer cancel()

    query := `SELECT provider_type, provider_id, provider_name, namespace,
                     veth_host, veth_ns, veth_host_ip, veth_ns_ip,
                     tunnel_device, agent_id, is_active
              FROM v_overlay_providers WHERE is_active = true`

    args := []interface{}{}
    argNum := 1

    if providerType != "" && providerType != "all" {
        query += fmt.Sprintf(" AND provider_type = $%d", argNum)
        args = append(args, providerType)
        argNum++
    }
    if agentID != "" {
        query += fmt.Sprintf(" AND agent_id = $%d", argNum)
        args = append(args, agentID)
    }

    rows, err := g.dbManager.GetDB().QueryContext(ctx, query, args...)
    if err != nil {
        http.Error(w, "Failed to query providers", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var providers []map[string]interface{}
    for rows.Next() {
        var p ProviderInfo
        if err := rows.Scan(&p.ProviderType, &p.ProviderID, &p.ProviderName, &p.Namespace,
            &p.VethHost, &p.VethNs, &p.VethHostIP, &p.VethNsIP,
            &p.TunnelDevice, &p.AgentID, &p.IsActive); err != nil {
            continue
        }
        providers = append(providers, map[string]interface{}{
            "provider_type":  p.ProviderType,
            "provider_id":    p.ProviderID,
            "provider_name":  p.ProviderName,
            "namespace":      p.Namespace,
            "tunnel_device":  p.TunnelDevice,
            "agent_id":       p.AgentID,
            "is_active":      p.IsActive,
        })
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status":    "success",
        "providers": providers,
        "count":     len(providers),
    })
}
```

### 7.2 Neue Datei: `shield_provider_link_api_routes.go`

```go
package main

import "github.com/gorilla/mux"

// RegisterShieldProviderLinkRoutes registers all shield-provider link API routes
// All routes require JWT authentication
func (g *Gateway) RegisterShieldProviderLinkRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
    // Create and list links
    router.HandleFunc("/api/v1/overlay/shield-links",
        authMiddleware.RequireAuthentication(g.HandleCreateShieldProviderLink)).Methods("POST", "OPTIONS")
    router.HandleFunc("/api/v1/overlay/shield-links",
        authMiddleware.RequireAuthentication(g.HandleListShieldProviderLinks)).Methods("GET", "OPTIONS")

    // Available providers
    router.HandleFunc("/api/v1/overlay/available-providers",
        authMiddleware.RequireAuthentication(g.HandleListAvailableProviders)).Methods("GET", "OPTIONS")

    // Link operations
    router.HandleFunc("/api/v1/overlay/shield-links/{id}/activate",
        authMiddleware.RequireAuthentication(g.HandleActivateShieldProviderLink)).Methods("POST", "OPTIONS")
    router.HandleFunc("/api/v1/overlay/shield-links/{id}/deactivate",
        authMiddleware.RequireAuthentication(g.HandleDeactivateShieldProviderLink)).Methods("POST", "OPTIONS")
    router.HandleFunc("/api/v1/overlay/shield-links/{id}",
        authMiddleware.RequireAuthentication(g.HandleDeleteShieldProviderLink)).Methods("DELETE", "OPTIONS")

    log.Println("[INFO] Registered Shield-Provider Link API routes (6 endpoints with JWT authentication)")
}
```

### 7.3 WebSocket Message Handler: `websocket_shield_provider_link_handler.go`

```go
package main

import (
    "context"
    "encoding/json"
    "log"
    "time"
)

// handleShieldProviderLinkStatus processes link status updates from agent
func (g *Gateway) handleShieldProviderLinkStatus(agent *AgentConnection, msg GatewayMessage) {
    data, _ := json.Marshal(msg.Data)

    var status struct {
        LinkID              int    `json:"link_id"`
        RequestID           string `json:"request_id"`
        Status              string `json:"status"`
        ShieldInterfaceType string `json:"shield_interface_type"`
        ProviderType        string `json:"provider_type"`
        RoutingRulesCreated int    `json:"routing_rules_created"`
        NATRulesCreated     int    `json:"nat_rules_created"`
        ReturnRoutesCreated int    `json:"return_routes_created"`
        ExecutionTimeMs     int64  `json:"execution_time_ms"`
        Error               string `json:"error"`
    }

    if err := json.Unmarshal(data, &status); err != nil {
        log.Printf("[ERROR] Failed to parse shield_provider_link_status: %v", err)
        return
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Update link status in database
    query := `UPDATE overlay_shield_provider_links SET
                link_status = $1,
                routing_rules_count = $2,
                nat_rules_count = $3,
                last_error = NULLIF($4, ''),
                updated_at = NOW(),
                activated_at = CASE WHEN $1 = 'active' THEN NOW() ELSE activated_at END
              WHERE id = $5`

    _, err := g.dbManager.GetDB().ExecContext(ctx, query,
        status.Status, status.RoutingRulesCreated, status.NATRulesCreated,
        status.Error, status.LinkID)

    if err != nil {
        log.Printf("[ERROR] Failed to update shield-provider link status: %v", err)
        return
    }

    log.Printf("[INFO] Shield-provider link %d status: %s (rules: %d, nat: %d, time: %dms)",
        status.LinkID, status.Status, status.RoutingRulesCreated, status.NATRulesCreated, status.ExecutionTimeMs)

    // Broadcast to frontend clients
    g.BroadcastToFrontendClients(map[string]interface{}{
        "type": "shield_provider_link_update",
        "data": status,
    })
}
```

### 7.4 Integration in websocket_message_router.go

```go
// Add to processAgentMessage switch statement:

case "shield_provider_link_status":
    g.handleShieldProviderLinkStatus(agent, msg)

case "shield_client_route_status":
    g.handleShieldClientRouteStatus(agent, msg)
```

---

## 7. Frontend Integration

### 7.1 API Service: `shieldProviderLinkApi.js`

```javascript
import axios from '@/services/axios'

export const shieldProviderLinkApi = {
    // Create new link
    createLink(shieldInterfaceId, providerInterfaceId) {
        return axios.post('/api/v1/overlay/shield-links', {
            shield_interface_id: shieldInterfaceId,
            provider_interface_id: providerInterfaceId
        })
    },

    // Activate link
    activateLink(linkId) {
        return axios.post(`/api/v1/overlay/shield-links/${linkId}/activate`)
    },

    // Deactivate link
    deactivateLink(linkId) {
        return axios.post(`/api/v1/overlay/shield-links/${linkId}/deactivate`)
    },

    // List links for interface
    getLinks(interfaceId = null) {
        const params = interfaceId ? { interface_id: interfaceId } : {}
        return axios.get('/api/v1/overlay/shield-links', { params })
    },

    // Delete link
    deleteLink(linkId) {
        return axios.delete(`/api/v1/overlay/shield-links/${linkId}`)
    }
}
```

### 7.2 UI Integration Points

1. **Interface Creation Wizard**: Bei Auswahl von `overlay_provider_interface_id` automatisch Link erstellen
2. **Interface Detail View**: Link-Status anzeigen, Activate/Deactivate Buttons
3. **Provider Selection Modal**: Verfügbare Provider mit Status anzeigen

---

## 8. Automatische Link-Aktivierung

### 8.1 Bei Interface-Erstellung

Wenn ein Shield-Interface mit `overlay_provider_interface_id` erstellt wird:

```go
// In interfaces_handlers_crud.go - nach Interface-Erstellung:

if req.InterfaceRole == "overlay_clients" && req.OverlayProviderInterfaceID != nil {
    // Auto-create shield-provider link
    linkID, err := g.createShieldProviderLink(interfaceID, *req.OverlayProviderInterfaceID)
    if err != nil {
        log.Printf("[WARNING] Failed to auto-create shield-provider link: %v", err)
    } else {
        // Auto-activate if interface is started
        if req.Autostart {
            go g.activateShieldProviderLink(linkID)
        }
    }
}
```

### 8.2 Bei Client-Verbindung

Wenn ein Shield-Client sich verbindet:

```go
// In websocket_peer_connected_handler.go:

// Check if interface has active shield-provider link
if link := g.getActiveShieldProviderLink(interfaceID); link != nil {
    // Send client-specific routing command to agent
    g.sendShieldClientRouteAdd(agent, link, clientIP, peerID)
}
```

---

## 9. Sequenzdiagramm

```
Frontend          Gateway                Agent              Provider-NS
    │                 │                     │                    │
    │ POST /shield-links                    │                    │
    │────────────────>│                     │                    │
    │                 │ INSERT DB           │                    │
    │                 │─────────────────>   │                    │
    │<────────────────│ link_id: 1          │                    │
    │                 │                     │                    │
    │ POST /activate  │                     │                    │
    │────────────────>│                     │                    │
    │                 │ WS: shield_provider_link_activate        │
    │                 │────────────────────>│                    │
    │                 │                     │ ip rule add        │
    │                 │                     │───────────────────>│
    │                 │                     │ iptables NAT       │
    │                 │                     │───────────────────>│
    │                 │                     │ ip route add       │
    │                 │                     │───────────────────>│
    │                 │ WS: link_status=active                   │
    │                 │<────────────────────│                    │
    │                 │ UPDATE DB           │                    │
    │<────────────────│ status: active      │                    │
    │                 │                     │                    │
    │ [Client connects]                     │                    │
    │                 │ WS: peer_connected  │                    │
    │                 │<────────────────────│                    │
    │                 │ WS: shield_client_route_add              │
    │                 │────────────────────>│                    │
    │                 │                     │ ip rule (client)   │
    │                 │                     │───────────────────>│
```

---

## 10. Fehlerbehandlung

### 10.1 Provider Namespace nicht verfügbar

```json
{
    "type": "shield_provider_link_status",
    "data": {
        "link_id": 1,
        "status": "error",
        "error": "provider namespace ns-ovpn-mullvad-nl not found"
    }
}
```

Gateway: Setzt `link_status = 'error'`, `last_error = message`

### 10.2 Routing Rule Konflikt

Agent prüft vor Erstellung:
```bash
ip rule show | grep "from 10.100.113.0/24"
```

Bei Konflikt: Bestehende Rule löschen oder Fehler melden

### 10.3 Agent Disconnect während Aktivierung

Gateway: Health-Check nach 30s, bei Timeout `link_status = 'error'`

---

## 11. Cleanup bei Deaktivierung

Agent führt bei `shield_provider_link_deactivate` aus:

```bash
# 1. Remove ip rules
ip rule del from 10.100.113.0/24 lookup 6000

# 2. Flush routing table
ip route flush table 6000

# 3. Remove NAT in provider namespace
sudo ip netns exec ns-ovpn-mullvad-nl iptables -t nat -D POSTROUTING \
    -s 10.100.113.0/24 -o tun0 -j MASQUERADE

# 4. Remove return route
sudo ip netns exec ns-ovpn-mullvad-nl ip route del 10.100.113.0/24
```

---

## 12. Testing Strategie

### 12.1 Unit Tests

- `shield_provider_link_api_test.go`: API Handler Tests
- `websocket_agent_shield_provider_link_test.go`: Agent Command Tests

### 12.2 Integration Tests

1. Link erstellen + aktivieren + Client verbinden
2. Link deaktivieren + verifizieren dass Traffic nicht mehr routet
3. Provider-Namespace restart + Link-Recovery

### 12.3 E2E Test

```bash
# 1. Create Shield interface with provider link
curl -X POST /api/v1/interfaces -d '{"interface_role":"overlay_clients","overlay_provider_interface_id":456}'

# 2. Connect WireGuard client to Shield

# 3. Verify traffic exits through provider
curl --interface wg0 https://api.ipify.org  # Should show provider exit IP
```

---

## 13. Implementierungs-Reihenfolge

| Phase | Task | Dateien | Aufwand |
|-------|------|---------|---------|
| 1 | DB Migration | `migrations/xxx_shield_provider_links.sql` | 0.5h |
| 2 | Gateway API | `shield_provider_link_api.go`, `_routes.go` | 2h |
| 3 | Gateway WS Handler | `websocket_shield_provider_link_handler.go` | 1h |
| 4 | Agent Commands | `websocket_agent_shield_provider_link.go` | 3h |
| 5 | Auto-Link bei Interface-Erstellung | `interfaces_handlers_crud.go` | 1h |
| 6 | Auto-Route bei Client-Connect | `websocket_peer_connected_handler.go` | 1h |
| 7 | Frontend API Service | `shieldProviderLinkApi.js` | 0.5h |
| 8 | Frontend UI Integration | Interface Views | 2h |
| 9 | Tests | Unit + Integration | 2h |

**Gesamt: ~13h**

---

## 14. Compliance Checklist

- [ ] Keine hardcoded Values (Subnets, Ports dynamisch)
- [ ] JWT Auth für alle API Endpoints
- [ ] WebSocket-only für Agent-Kommunikation
- [ ] Nur Gateway greift auf DB zu
- [ ] Agent führt nur System-Commands aus
- [ ] Proper Error Handling mit Logging
- [ ] Input Validation auf allen Ebenen
- [ ] Security: iptables Rules mit `-C` Check vor `-A`
- [ ] Cleanup bei Fehler/Deaktivierung
- [ ] 80%+ Test Coverage
