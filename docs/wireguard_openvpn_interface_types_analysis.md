# WIREGUARD & OPENVPN INTERFACE TYPES - COMPLETE ANALYSIS

## EXECUTIVE SUMMARY

Privycs verwendet ein **2-Dimensional Interface Classification System** für WireGuard:
- **Dimension 1: ROLE** (Was ist die Funktion?)
- **Dimension 2: MODE** (Wie kommuniziert es?)

Dieses System ermöglicht **9 verschiedene Interface-Typen** durch Kombination von 3 Rollen × 3 Modi.

**WICHTIG:** Dieses System ist **1:1 auf OpenVPN übertragbar** - alle Konzepte funktionieren identisch!

---

## WIREGUARD INTERFACE CLASSIFICATION SYSTEM

### DIMENSION 1: INTERFACE_ROLE

Definiert **WAS** das Interface macht (Business Logic):

| Role | Beschreibung | Use Case |
|------|--------------|----------|
| **server** | VPN Server für Enduser | Clients verbinden sich, bekommen Internet-Zugang |
| **routing** | Site-to-Site Routing | Verbindet Netzwerke, kein NAT, reines Routing |
| **overlay** | Overlay Network Node | Multi-Hop Chaining, Privacy Layers |

**Zusätzliche Rollen (Sub-Types):**
- `overlay_providers` - Spezifischer Overlay Provider
- `overlay_clients` - Spezifischer Overlay Client

### DIMENSION 2: INTERFACE_MODE

Definiert **WIE** das Interface kommuniziert (Technical Mode):

| Mode | Listen Port? | Endpoints? | Beschreibung |
|------|--------------|------------|--------------|
| **server** | ✅ Yes | ❌ No | Wartet auf eingehende Verbindungen |
| **client** | ❌ No | ✅ Yes | Initiiert ausgehende Verbindungen |
| **hybrid** | ✅ Yes | ✅ Yes | Beides - Cascaded/Mesh Topology |

---

## DIE 9 ROLE × MODE KOMBINATIONEN

### ROLE: SERVER (VPN Server für Enduser)

#### 1. server + server (VPN Server with NAT)
```yaml
interface_role: server
interface_mode: server
requires_nat: true
requires_listen_port: true
requires_endpoints: false

Use Case: "Klassischer VPN Server"
Example: wgMobile1 (Port 51820, wartet auf Clients)
Clients: Mobile Apps, Desktop Clients
Internet: Via NAT masquerading
```

#### 2. server + client (VPN Client with NAT)
```yaml
interface_role: server
interface_mode: client
requires_nat: true
requires_listen_port: false
requires_endpoints: true

Use Case: "Cascaded VPN - Provider als Client"
Example: Verbindet zu Commercial VPN Provider, teilt Internet
Clients: Lokale Clients nutzen den Provider-Exit
Internet: Via Provider's Exit Node
```

#### 3. server + hybrid (Cascaded VPN with NAT)
```yaml
interface_role: server
interface_mode: hybrid
requires_nat: true
requires_listen_port: true
requires_endpoints: true

Use Case: "Multi-Tier VPN Server"
Example: Accepts clients UND connects zu Uplink
Clients: Direct clients + cascaded traffic
Internet: Via eigener Exit oder Uplink
```

### ROLE: ROUTING (Site-to-Site)

#### 4. routing + server (Site Hub without NAT)
```yaml
interface_role: routing
interface_mode: server
requires_nat: false
requires_listen_port: true
requires_endpoints: false

Use Case: "Site Hub - Central Router"
Example: wgRouter1 (Hub für Router2, Router3)
Function: Reines Routing zwischen Sites
Traffic: Routed, NOT NATed
```

#### 5. routing + client (Site Spoke without NAT)
```yaml
interface_role: routing
interface_mode: client
requires_nat: false
requires_listen_port: false
requires_endpoints: true

Use Case: "Site Spoke - Branch Office"
Example: Router2, Router3 → connect to Router1
Function: Route to central hub
Traffic: Routed, NOT NATed
```

#### 6. routing + hybrid (Site Mesh without NAT)
```yaml
interface_role: routing
interface_mode: hybrid
requires_nat: false
requires_listen_port: true
requires_endpoints: true

Use Case: "Router1 - Full Mesh Node"
Example: wgRouter1 (accepts Router2/3 AND connects to Shield1)
Function: Central routing hub with upstream
Traffic: Routed, NOT NATed
Current: wgRouter1 ist routing+hybrid
```

### ROLE: OVERLAY (Privacy Chaining)

#### 7. overlay + server (Chain Entry without NAT)
```yaml
interface_role: overlay
interface_mode: server
requires_nat: false
requires_listen_port: true
requires_endpoints: false

Use Case: "Overlay Provider Entry Point"
Example: ovl_nl_01 Provider (accepts overlay client connections)
Function: First hop in multi-hop chain
Traffic: Forwarded to next hop, NO NAT
```

#### 8. overlay + client (Chain Exit with NAT)
```yaml
interface_role: overlay
interface_mode: client
requires_nat: true
requires_listen_port: false
requires_endpoints: true

Use Case: "Overlay Client Exit Point"
Example: ovl_nl_01 Client (connects to provider, exits to internet)
Function: Final hop mit Internet NAT
Traffic: NATed to Internet
```

#### 9. overlay + hybrid (Chain Bridge without NAT)
```yaml
interface_role: overlay
interface_mode: hybrid
requires_nat: false
requires_listen_port: true
requires_endpoints: true

Use Case: "Overlay Bridge Node"
Example: Middle hop in 3+ hop chain
Function: Accepts from previous hop, forwards to next hop
Traffic: Forwarded, NO NAT
```

---

## DATABASE SCHEMA (WIREGUARD)

### wireguard_interfaces Table

```sql
CREATE TABLE wireguard_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(100) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,

    -- LEGACY: interface_type (noch vorhanden für Backwards Compatibility)
    interface_type VARCHAR(20) NOT NULL,
    -- Allowed: 'server', 'client', 'routing'

    -- NEW: Role + Mode System
    interface_role VARCHAR(20),
    -- Allowed: 'server', 'client', 'routing', 'overlay',
    --          'overlay_providers', 'overlay_clients'

    interface_mode VARCHAR(20),
    -- Allowed: 'server', 'client', 'hybrid'

    -- Technical Configuration
    listen_port INTEGER,
    public_key VARCHAR(100) NOT NULL,
    address TEXT,
    dns TEXT,
    mtu INTEGER DEFAULT 1420,

    -- Hooks
    pre_up TEXT,
    post_up TEXT,
    pre_down TEXT,
    post_down TEXT,

    -- Overlay Specific
    country_code VARCHAR(2),
    overlay_provider_interface_id INTEGER,
    overlay_routing_policy VARCHAR(50) DEFAULT 'lowest_latency',

    -- Status
    status VARCHAR(20) DEFAULT 'inactive',
    autostart BOOLEAN DEFAULT false,
    systemd_enabled BOOLEAN DEFAULT false,
    enable_rotation BOOLEAN DEFAULT false,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(agent_id, interface_name)
);

-- Constraint: interface_role allowed values
ALTER TABLE wireguard_interfaces ADD CONSTRAINT
    wireguard_interfaces_interface_role_check
    CHECK (interface_role IN (
        'server', 'client', 'routing', 'overlay',
        'overlay_providers', 'overlay_clients'
    ));
```

### AKTUELLE INTERFACES

```sql
SELECT interface_name, interface_type, interface_role, interface_mode, status
FROM wireguard_interfaces
ORDER BY interface_name;

 interface_name  | interface_type | interface_role | interface_mode | status
-----------------+----------------+----------------+----------------+--------
 wgMobile1       | routing        | NULL           | NULL           | active
 wgRouter1       | routing        | NULL           | NULL           | active
 wgShield1       | routing        | NULL           | NULL           | active
 wgVPNProviders1 | routing        | NULL           | NULL           | active
```

**Problem:** Alle Interfaces haben noch `interface_type='routing'` aber **KEINE** Role+Mode!

**Lösung:** Backfill Script vorhanden in Code (`HandleBackfillRoleMode`)

---

## OPENVPN INTERFACE TYPES - 1:1 ÜBERTRAGUNG

### GLEICHE PRINZIPIEN WIE WIREGUARD

**OpenVPN kann EXAKT dieselben Role+Mode Kombinationen nutzen!**

### Warum funktioniert das 1:1?

**Technische Parallelen:**

| Konzept | WireGuard | OpenVPN | Identisch? |
|---------|-----------|---------|------------|
| **Listen Port** | `ListenPort` | `port` directive | ✅ YES |
| **Client Initiates** | Endpoint in Peer | `remote` directive | ✅ YES |
| **Server Accepts** | ListenPort without Endpoints | No `remote` | ✅ YES |
| **Hybrid** | Port + Endpoints | Port + `remote` | ✅ YES |
| **NAT** | PostUp iptables | `push route`, NAT | ✅ YES |
| **Routing** | AllowedIPs routing | Route tables | ✅ YES |
| **Chaining** | Namespace tunnels | Namespace tunnels | ✅ YES |

### OPENVPN INTERFACE CLASSIFICATION

**1. server + server (VPN Server for Users)**
```conf
# /etc/openvpn/server/ovnMobile1.conf
mode server
port 1194
proto udp
dev tun

# Server accepts connections
# Clients: Mobile apps connect
# NAT: iptables masquerade for Internet
```
**Current:** ovnMobile1 ist vermutlich server+server

**2. server + client (Connect to Provider)**
```conf
# /etc/openvpn/client/mullvad.conf
client
remote nl-ams-ovpn-001.mullvad.net 1194
proto udp
dev tun

# Client connects to Provider
# NAT: Share Provider's exit IP
```

**3. routing + server (Site Hub)**
```conf
# /etc/openvpn/server/site-hub.conf
mode server
port 1194
proto udp
dev tun
topology subnet

# Routing only, NO NAT
# Routes between branch offices
```

**4. routing + hybrid (Router1 Equivalent)**
```conf
# /etc/openvpn/server/router1.conf
mode server
port 1194
proto udp
dev tun

# Accepts branch office connections
# ALSO connects to upstream shield
# Pure routing, NO NAT
```

**5. overlay + client (Privacy Chain Exit)**
```conf
# /etc/openvpn/client/overlay-nl-01.conf
client
remote ovpn-nl-provider.com 1194
proto udp
dev tun

# Connect to overlay provider
# NAT to Internet via provider
# Final hop in chain
```

**6. overlay + server (Privacy Chain Entry)**
```conf
# /etc/openvpn/server/overlay-provider.conf
mode server
port 1194
proto udp
dev tun

# Accept overlay client connections
# Forward to next hop
# NO NAT (routing only)
```

---

## OPENVPN DATABASE SCHEMA (PROPOSAL)

### openvpn_interfaces Table

```sql
CREATE TABLE IF NOT EXISTS openvpn_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(100) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,

    -- CLASSIFICATION (same as WireGuard)
    interface_role VARCHAR(20),
    -- Allowed: 'server', 'client', 'routing', 'overlay'

    interface_mode VARCHAR(20),
    -- Allowed: 'server', 'client', 'hybrid'

    -- TECHNICAL CONFIGURATION
    port INTEGER DEFAULT 1194,
    protocol VARCHAR(10) DEFAULT 'udp', -- 'udp', 'tcp'
    device_type VARCHAR(10) DEFAULT 'tun', -- 'tun', 'tap'
    topology VARCHAR(20) DEFAULT 'subnet', -- 'subnet', 'net30', 'p2p'

    -- NETWORK CONFIGURATION
    server_network TEXT, -- "10.100.150.0/24"
    server_ip TEXT, -- "10.100.150.254"
    push_routes TEXT[], -- Array of routes to push
    push_dns TEXT[], -- Array of DNS servers

    -- PKI PATHS
    ca_path VARCHAR(255),
    cert_path VARCHAR(255),
    key_path VARCHAR(255),
    dh_path VARCHAR(255),
    tls_auth_path VARCHAR(255),
    crl_path VARCHAR(255),

    -- SECURITY
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth VARCHAR(50) DEFAULT 'SHA256',
    tls_version_min VARCHAR(10) DEFAULT '1.2',

    -- CONNECTION
    keepalive_ping INTEGER DEFAULT 10,
    keepalive_timeout INTEGER DEFAULT 120,
    max_clients INTEGER DEFAULT 100,

    -- OVERLAY SPECIFIC (same as WireGuard)
    country_code VARCHAR(2),
    overlay_provider_interface_id INTEGER,
    overlay_routing_policy VARCHAR(50) DEFAULT 'lowest_latency',

    -- STATUS
    status VARCHAR(20) DEFAULT 'inactive',
    autostart BOOLEAN DEFAULT false,
    systemd_enabled BOOLEAN DEFAULT false,
    enable_rotation BOOLEAN DEFAULT false,

    -- LOGS
    log_file VARCHAR(255),
    status_file VARCHAR(255),

    -- CLIENT CONFIG DIR (for server mode)
    ccd_dir VARCHAR(255),

    -- TIMESTAMPS
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(agent_id, interface_name)
);

-- Constraint: interface_role allowed values
ALTER TABLE openvpn_interfaces ADD CONSTRAINT
    openvpn_interfaces_interface_role_check
    CHECK (interface_role IN (
        'server', 'client', 'routing', 'overlay'
    ));

-- Constraint: interface_mode allowed values
ALTER TABLE openvpn_interfaces ADD CONSTRAINT
    openvpn_interfaces_interface_mode_check
    CHECK (interface_mode IN (
        'server', 'client', 'hybrid'
    ));

-- Indexes
CREATE INDEX idx_openvpn_interfaces_agent_id ON openvpn_interfaces(agent_id);
CREATE INDEX idx_openvpn_interfaces_status ON openvpn_interfaces(status);
CREATE INDEX idx_openvpn_interfaces_role_mode ON openvpn_interfaces(interface_role, interface_mode);
CREATE INDEX idx_openvpn_interfaces_autostart ON openvpn_interfaces(agent_id, autostart)
    WHERE autostart = true;
```

### openvpn_clients Table (für Client Management)

```sql
CREATE TABLE IF NOT EXISTS openvpn_clients (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES openvpn_interfaces(id) ON DELETE CASCADE,

    -- CLIENT IDENTIFICATION
    common_name VARCHAR(100) NOT NULL, -- CN from certificate
    client_name VARCHAR(100), -- Friendly name

    -- CLIENT CONFIGURATION
    client_ip VARCHAR(50), -- Assigned IP
    client_config_file VARCHAR(255), -- CCD file path

    -- CUSTOM ROUTES (per client)
    push_routes TEXT[], -- Client-specific routes

    -- CONNECTION STATUS
    is_connected BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,
    virtual_address VARCHAR(50),
    real_address VARCHAR(100), -- Client's real IP:port

    -- TRAFFIC STATS
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,

    -- TIMESTAMPS
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(interface_id, common_name)
);

CREATE INDEX idx_openvpn_clients_interface_id ON openvpn_clients(interface_id);
CREATE INDEX idx_openvpn_clients_is_connected ON openvpn_clients(is_connected);
```

### openvpn_metrics_timeseries Table

```sql
CREATE TABLE IF NOT EXISTS openvpn_metrics_timeseries (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id VARCHAR(100) NOT NULL,
    interface_name VARCHAR(50) NOT NULL,
    client_common_name VARCHAR(100),

    -- TRAFFIC METRICS
    rx_bytes BIGINT,
    tx_bytes BIGINT,
    rx_rate_bytes_per_sec BIGINT,
    tx_rate_bytes_per_sec BIGINT,

    -- CONNECTION METRICS
    connected_clients INTEGER,
    total_clients INTEGER,

    PRIMARY KEY (time, agent_id, interface_name, client_common_name)
);

-- Convert to TimescaleDB hypertable if available
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('openvpn_metrics_timeseries', 'time', if_not_exists => TRUE);
    END IF;
END
$$;

CREATE INDEX idx_openvpn_metrics_time_agent
    ON openvpn_metrics_timeseries(time DESC, agent_id);
```

---

## IMPLEMENTATION ROADMAP

### PHASE 1: DATABASE MIGRATION

**Create Migration:**
```sql
-- File: 015_create_openvpn_interfaces.sql

CREATE TABLE IF NOT EXISTS openvpn_interfaces (
    -- [Full schema from above]
);

CREATE TABLE IF NOT EXISTS openvpn_clients (
    -- [Full schema from above]
);

CREATE TABLE IF NOT EXISTS openvpn_metrics_timeseries (
    -- [Full schema from above]
);
```

### PHASE 2: AGENT CODE UPDATES

**Update: `/cmd/agent/openvpn_config_generator.go`**

Add Role+Mode awareness:
```go
type ServerConfigData struct {
    // EXISTING
    InterfaceName string
    Port          int
    Protocol      string
    // ...

    // NEW: Role + Mode
    InterfaceRole string // 'server', 'routing', 'overlay'
    InterfaceMode string // 'server', 'client', 'hybrid'
}

// Generate config based on Role+Mode
func GenerateServerConfig(config ServerConfigData) (string, error) {
    // Add mode-specific configuration
    if config.InterfaceMode == "client" {
        // Add 'client' directive
        // Add 'remote' for endpoints
    } else {
        // server/hybrid mode
        // Add 'mode server' directive
    }

    // Add role-specific configuration
    if config.InterfaceRole == "server" {
        // Add NAT configuration
        // script-security 2
        // up /etc/openvpn/scripts/nat-up.sh
    } else if config.InterfaceRole == "routing" {
        // NO NAT, just routing
        // topology subnet
        // client-to-client (for site-to-site)
    } else if config.InterfaceRole == "overlay" {
        // Namespace-specific routing
        // Custom routes for chaining
    }

    return config, nil
}
```

### PHASE 3: GATEWAY API UPDATES

**Extend Existing Handlers:**
```go
// /cmd/gateway/interfaces_handlers_crud.go

type OpenVPNInterfaceCreateRequest struct {
    AgentID       string `json:"agent_id"`
    InterfaceName string `json:"interface_name"`

    // NEW: Role + Mode (same as WireGuard)
    InterfaceRole string `json:"interface_role"` // 'server', 'routing', 'overlay'
    InterfaceMode string `json:"interface_mode"` // 'server', 'client', 'hybrid'

    // Technical config
    Port          int    `json:"port"`
    Protocol      string `json:"protocol"`
    ServerNetwork string `json:"server_network"`
    // ...
}

// Validate Role+Mode combination (reuse WireGuard validation logic)
func validateOpenVPNRoleMode(req OpenVPNInterfaceCreateRequest) error {
    // Same validation as WireGuard
    // Use existing validateRoleModeCombination()
    return validateRoleModeCombination(InterfaceCreateRequest{
        InterfaceRole: req.InterfaceRole,
        InterfaceMode: req.InterfaceMode,
        ListenPort:    req.Port,
        // ...
    })
}
```

### PHASE 4: FRONTEND UPDATES

**Reuse Existing WireGuard UI Components:**

```vue
<!-- /frontend/src/views/servers/AddServer.vue -->

<!-- ALREADY EXISTS for WireGuard -->
<InterfaceRoleSelector
  v-model:role="form.interface_role"
  v-model:mode="form.interface_mode"
  protocol="openvpn"
/>

<!-- Component shows same 9 combinations -->
<!-- Just change icon/label from WireGuard → OpenVPN -->
```

**API Call:**
```javascript
// frontend/src/services/openvpnApi.js

export async function createOpenVPNInterface(data) {
    return axios.post('/api/v1/openvpn/interfaces', {
        agent_id: data.agentId,
        interface_name: data.interfaceName,
        interface_role: data.interfaceRole, // NEW
        interface_mode: data.interfaceMode, // NEW
        port: data.port,
        protocol: data.protocol,
        server_network: data.serverNetwork,
        // ...
    });
}
```

---

## COMPARISON: WIREGUARD VS OPENVPN

### Configuration Differences

**server + server (VPN Server)**

WireGuard:
```ini
[Interface]
Address = 10.100.110.1/24
ListenPort = 51820
PostUp = iptables -A FORWARD -i %i -j ACCEPT
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
```

OpenVPN:
```conf
mode server
port 1194
server 10.100.110.0 255.255.255.0
push "redirect-gateway def1"
# NAT via system iptables (same as WireGuard)
```

**routing + hybrid (Router1 Equivalent)**

WireGuard:
```ini
[Interface]
Address = 10.100.0.1/24
ListenPort = 51820

[Peer] # Spoke Router2
PublicKey = ...
AllowedIPs = 10.100.2.0/24

[Peer] # Upstream Shield1
PublicKey = ...
AllowedIPs = 0.0.0.0/0
Endpoint = shield1.example.com:51820
```

OpenVPN:
```conf
mode server
port 1194
server 10.100.0.0 255.255.255.0
topology subnet
client-to-client
route 10.100.2.0 255.255.255.0

# Also connects to upstream
# via namespace routing (same as WireGuard)
```

**overlay + client (Chain Exit)**

WireGuard:
```ini
[Interface]
Address = 10.200.1.2/30

[Peer]
PublicKey = ...
AllowedIPs = 0.0.0.0/0
Endpoint = nl-provider.com:51820

# PostUp NAT for Internet exit
```

OpenVPN:
```conf
client
remote nl-provider.com 1194
dev tun
# NAT via iptables (same as WireGuard)
```

### FAZIT

**100% identisches Konzept:**
- ✅ Gleiche Roles (server, routing, overlay)
- ✅ Gleiche Modes (server, client, hybrid)
- ✅ Gleiche 9 Kombinationen
- ✅ Gleiche Use Cases
- ✅ Gleiche NAT/Routing Logic
- ✅ Gleiche Namespace Integration

**Unterschied nur in:**
- ❌ Config-Syntax (WireGuard INI vs OpenVPN conf)
- ❌ Binary (wg vs openvpn)
- ❌ Kernel Module (wireguard vs ovpn-dco)

**Aber Business Logic: IDENTISCH!**

---

## MIGRATION STRATEGY

### Existing ovnMobile1

**Current State:**
```
Interface: ovnMobile1
Protocol: OpenVPN
Config: /etc/openvpn/server/ovnMobile1.conf
Status: Running with DCO
Database: NOT YET in openvpn_interfaces table
```

**Migration:**
```sql
INSERT INTO openvpn_interfaces (
    agent_id, interface_name, interface_role, interface_mode,
    port, protocol, device_type, topology,
    server_network, status, systemd_enabled
) VALUES (
    'privycs-dev', 'ovnMobile1', 'server', 'server',
    1194, 'udp', 'tun', 'subnet',
    '10.100.150.0/24', 'active', true
);
```

### Future Interfaces

**Wizard Flow (same as WireGuard):**
1. User selects Role (server/routing/overlay)
2. User selects Mode (server/client/hybrid)
3. System validates combination
4. System generates config based on Role+Mode
5. Agent creates interface
6. Database stores with Role+Mode

---

## SUMMARY

### CORE INSIGHT

**Das WireGuard Role+Mode System ist UNIVERSAL für alle VPN-Protokolle!**

**Grund:**
- Rollen beschreiben BUSINESS LOGIC (was macht das Interface?)
- Modes beschreiben TECHNICAL SETUP (wie kommuniziert es?)
- Diese Konzepte sind PROTOKOLL-AGNOSTISCH

### IMPLEMENTATION EFFORT

**Database:** 3 neue Tabellen (copy-paste von WireGuard schema)
**Agent Code:** Config generator erweitern (Role+Mode aware)
**Gateway API:** CRUD handlers erstellen (copy-paste von WireGuard)
**Frontend:** UI components WIEDERVERWENDEN (gleiche Role+Mode Selector)

**Estimated Effort:** 2-3 Tage für komplette Implementation

### BENEFITS

1. ✅ **Konsistente UX** - User versteht WireGuard → versteht OpenVPN
2. ✅ **Code Reuse** - Validation, UI, Business Logic identisch
3. ✅ **Skalierbar** - Einfach weitere Protokolle hinzufügen (IPsec)
4. ✅ **Flexibel** - Alle 9 Use Cases abgedeckt
5. ✅ **Enterprise Ready** - Site-to-Site, Overlay, VPN Server alles möglich

### NEXT STEPS

1. Create database migration `015_create_openvpn_interfaces.sql`
2. Update agent OpenVPN config generator mit Role+Mode
3. Create Gateway API handlers für OpenVPN interfaces
4. Extend Frontend UI (reuse WireGuard components)
5. Migrate ovnMobile1 to database
6. Document OpenVPN Role+Mode combinations

**Das System ist designed. Ready for implementation!** 🚀
