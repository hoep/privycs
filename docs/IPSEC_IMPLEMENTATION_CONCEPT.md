# IPSec/strongSwan Implementation Concept for Privycs 2.0

**Document Version:** 1.0
**Date:** 2026-01-30
**Status:** Implementation Concept

---

## Executive Summary

This document outlines the implementation strategy for adding IPSec (via strongSwan/charon) as a third VPN protocol to the Privycs unified VPN architecture, alongside WireGuard and OpenVPN. Additionally, it covers agent-based component installation capabilities and an analysis of other VPN protocols worth considering.

---

## 1. Current Architecture Analysis

### 1.1 Unified VPN Repository Pattern

The existing architecture uses a **protocol-agnostic abstraction layer** through:

1. **Database Views** (`unified_vpn_interfaces`, `unified_vpn_connections`, `unified_provider_exits`)
   - UNION ALL queries combining WireGuard and OpenVPN tables
   - Protocol field discriminator for routing logic

2. **Unified Types** (`UnifiedVPNInterface`, `UnifiedVPNConnection`, `UnifiedVPNExitPoint`)
   - Nullable fields for protocol-specific attributes
   - Common interface for all VPN operations

3. **Cross-Protocol Routing Engine**
   - Supports any client protocol → any exit protocol
   - Policy-based exit selection (manual, geo, latency, round-robin)

### 1.2 Key Abstraction Points for IPSec Integration

| Component | WireGuard | OpenVPN | IPSec (New) |
|-----------|-----------|---------|-------------|
| **Interface Table** | `wireguard_interfaces` | `openvpn_interfaces` | `ipsec_interfaces` |
| **Peer/Connection Table** | `wireguard_peers` | `openvpn_clients` | `ipsec_connections` |
| **Provider Table** | `wireguard_peers` (overlay_providers) | `openvpn_overlay_providers` | `ipsec_overlay_providers` |
| **Exit Table** | `wireguard_peers` (filtered) | `openvpn_overlay_exits` | `ipsec_overlay_exits` |
| **Config File** | `/etc/wireguard/*.conf` | `/etc/openvpn/*.conf` | `/etc/swanctl/conf.d/*.conf` |
| **Namespace Pattern** | `ns-{peer_name}` | `ns-ovpn-{exit_name}` | `ns-ipsec-{connection_name}` |
| **Veth Subnet** | `10.200.x.x/30` | `10.201.x.x/30` | `10.202.x.x/30` |

---

## 2. IPSec/strongSwan Implementation Plan

### 2.1 Database Schema

#### 2.1.1 Core Tables

```sql
-- Migration: XXX_ipsec_tables.sql

-- IPSec Interfaces (IKE endpoints)
CREATE TABLE ipsec_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(100) NOT NULL,

    -- Interface Configuration
    interface_type VARCHAR(50) DEFAULT 'server',  -- server, client, site-to-site
    interface_role VARCHAR(50) DEFAULT 'server',  -- server, client, routing, overlay_providers, overlay_clients
    interface_mode VARCHAR(20) DEFAULT 'ikev2',   -- ikev1, ikev2

    -- IKE Settings
    listen_address VARCHAR(45) DEFAULT '0.0.0.0',
    listen_port INTEGER DEFAULT 500,              -- IKE port (500 for NAT-T: 4500)
    nat_traversal BOOLEAN DEFAULT true,

    -- Authentication
    auth_method VARCHAR(50) DEFAULT 'pubkey',     -- pubkey, psk, eap-mschapv2, eap-tls
    local_id VARCHAR(255),                        -- Local IKE identity

    -- Cryptographic Settings
    ike_proposals VARCHAR(500) DEFAULT 'aes256-sha256-modp2048,aes256gcm16-sha384-ecp384',
    esp_proposals VARCHAR(500) DEFAULT 'aes256-sha256,aes256gcm16',

    -- Key Lifetimes
    ike_lifetime INTEGER DEFAULT 28800,           -- 8 hours
    child_sa_lifetime INTEGER DEFAULT 3600,       -- 1 hour
    rekey_margin INTEGER DEFAULT 540,             -- 9 minutes

    -- PKI References (for certificate auth)
    ca_id INTEGER REFERENCES ipsec_certificate_authorities(id),
    local_cert_id INTEGER REFERENCES ipsec_certificates(id),
    local_key_encrypted TEXT,                     -- AES-256-GCM encrypted

    -- PSK (for pre-shared key auth)
    psk_encrypted TEXT,                           -- AES-256-GCM encrypted

    -- Virtual IP Pool (for roadwarrior)
    virtual_ip_pool CIDR,                         -- e.g., '10.150.0.0/24'
    virtual_ip_pool_ipv6 CIDR,

    -- DNS to push
    push_dns TEXT[],

    -- Overlay Configuration
    overlay_provider_interface_id INTEGER,
    overlay_provider_vpn_type VARCHAR(20),
    overlay_routing_policy VARCHAR(50),

    -- Status
    status VARCHAR(50) DEFAULT 'inactive',
    is_running BOOLEAN DEFAULT false,
    autostart BOOLEAN DEFAULT false,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(agent_id, interface_name)
);

-- IPSec Connections (Child SAs / Remote Peers)
CREATE TABLE ipsec_connections (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES ipsec_interfaces(id) ON DELETE CASCADE,

    -- Connection Identity
    connection_name VARCHAR(255) NOT NULL,
    remote_id VARCHAR(255),                       -- Remote IKE identity

    -- Remote Configuration
    remote_address VARCHAR(255),                  -- IP or FQDN (for initiator)
    remote_port INTEGER DEFAULT 500,

    -- Traffic Selectors
    local_ts TEXT[] DEFAULT ARRAY['0.0.0.0/0'],   -- Local traffic selectors
    remote_ts TEXT[] DEFAULT ARRAY['0.0.0.0/0'], -- Remote traffic selectors

    -- Mode
    connection_type VARCHAR(50) DEFAULT 'tunnel', -- tunnel, transport
    mode VARCHAR(50) DEFAULT 'start',             -- start, add, route, trap

    -- Authentication (per-connection override)
    auth_method VARCHAR(50),                      -- NULL = inherit from interface
    remote_cert_id INTEGER REFERENCES ipsec_certificates(id),
    psk_encrypted TEXT,

    -- EAP Settings
    eap_identity VARCHAR(255),
    eap_password_encrypted TEXT,

    -- Virtual IP (assigned or requested)
    virtual_ip VARCHAR(45),
    virtual_ip_ipv6 VARCHAR(45),
    request_virtual_ip BOOLEAN DEFAULT true,

    -- Connection State
    is_connected BOOLEAN DEFAULT false,
    ike_sa_established BOOLEAN DEFAULT false,
    child_sa_established BOOLEAN DEFAULT false,
    connected_since TIMESTAMP WITH TIME ZONE,

    -- Statistics
    bytes_in BIGINT DEFAULT 0,
    bytes_out BIGINT DEFAULT 0,
    packets_in BIGINT DEFAULT 0,
    packets_out BIGINT DEFAULT 0,

    -- Health
    health_status VARCHAR(20) DEFAULT 'unknown',
    latency_ms INTEGER,
    last_health_check TIMESTAMP WITH TIME ZONE,

    -- User Association
    user_id VARCHAR(255),

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(interface_id, connection_name)
);

-- IPSec Overlay Providers (Commercial VPN providers with IPSec)
CREATE TABLE ipsec_overlay_providers (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    -- Provider Identity
    name VARCHAR(255) NOT NULL,
    description TEXT,
    provider_type VARCHAR(50) DEFAULT 'custom',   -- mullvad, nordvpn, custom

    -- Authentication
    auth_type VARCHAR(50) NOT NULL,               -- certificate, psk, eap
    ca_certificate TEXT,
    client_certificate TEXT,
    client_key_encrypted TEXT,
    psk_encrypted TEXT,
    eap_username VARCHAR(255),
    eap_password_encrypted TEXT,

    -- Default Connection Settings
    default_ike_proposals VARCHAR(500),
    default_esp_proposals VARCHAR(500),
    default_port INTEGER DEFAULT 500,

    enabled BOOLEAN DEFAULT true,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(agent_id, name)
);

-- IPSec Overlay Exits (Provider endpoints)
CREATE TABLE ipsec_overlay_exits (
    id SERIAL PRIMARY KEY,
    provider_id INTEGER NOT NULL REFERENCES ipsec_overlay_providers(id) ON DELETE CASCADE,

    -- Exit Identity
    exit_name VARCHAR(255) NOT NULL,
    description TEXT,

    -- Server Configuration
    server_hostname VARCHAR(255) NOT NULL,
    server_ip VARCHAR(45),
    server_port INTEGER DEFAULT 500,

    -- Server Identity
    server_id VARCHAR(255),                       -- IKE ID of server

    -- Geographic Location
    country_code VARCHAR(2),
    country_name VARCHAR(255),
    city VARCHAR(255),
    region VARCHAR(255),
    latitude DECIMAL(10, 7),
    longitude DECIMAL(11, 7),

    -- Network Namespace (for isolation)
    network_namespace VARCHAR(255),
    veth_host VARCHAR(20),
    veth_namespace VARCHAR(20),
    veth_subnet CIDR,
    tunnel_ip VARCHAR(45),

    -- Status & Health
    is_active BOOLEAN DEFAULT false,
    health_status VARCHAR(20) DEFAULT 'unknown',
    latency_ms INTEGER,
    last_health_check TIMESTAMP WITH TIME ZONE,
    consecutive_failures INTEGER DEFAULT 0,
    last_connected_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,

    -- Traffic Statistics
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,

    -- Load Balancing
    weight INTEGER DEFAULT 100,
    max_connections INTEGER DEFAULT 1000,
    current_connections INTEGER DEFAULT 0,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(provider_id, exit_name)
);

-- IPSec Certificate Authorities
CREATE TABLE ipsec_certificate_authorities (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,

    name VARCHAR(255) NOT NULL,
    ca_cert TEXT NOT NULL,
    ca_key_encrypted TEXT,
    ca_serial INTEGER DEFAULT 1,

    -- X.509 Subject
    country VARCHAR(2),
    state VARCHAR(255),
    locality VARCHAR(255),
    organization VARCHAR(255),
    common_name VARCHAR(255) NOT NULL,

    -- Validity
    key_size INTEGER DEFAULT 4096,
    digest VARCHAR(50) DEFAULT 'sha256',
    days_valid INTEGER DEFAULT 3650,

    -- CRL
    crl TEXT,
    crl_updated_at TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(agent_id, name)
);

-- IPSec Certificates
CREATE TABLE ipsec_certificates (
    id SERIAL PRIMARY KEY,
    ca_id INTEGER NOT NULL REFERENCES ipsec_certificate_authorities(id) ON DELETE CASCADE,

    certificate_type VARCHAR(50) NOT NULL,        -- server, client
    common_name VARCHAR(255) NOT NULL,

    certificate_pem TEXT NOT NULL,
    private_key_encrypted TEXT,

    serial_number VARCHAR(255),
    fingerprint VARCHAR(255),

    issued_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    revoked BOOLEAN DEFAULT false,
    revoked_at TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(ca_id, serial_number)
);
```

#### 2.1.2 Unified Views Extension

```sql
-- Extend unified_vpn_interfaces view
CREATE OR REPLACE VIEW unified_vpn_interfaces AS
-- WireGuard section (existing)
SELECT ... FROM wireguard_interfaces
UNION ALL
-- OpenVPN section (existing)
SELECT ... FROM openvpn_interfaces
UNION ALL
-- IPSec section (new)
SELECT
    'ipsec'::VARCHAR(20) AS protocol,
    ii.id,
    ii.agent_id,
    ii.interface_name,
    ii.interface_type,
    ii.interface_role,
    ii.interface_mode,
    ii.listen_port,
    ii.virtual_ip_pool::TEXT AS network_address,
    NULL AS server_network,
    array_to_string(ii.push_dns, ',') AS dns_servers,
    NULL AS mtu,
    ii.local_key_encrypted IS NOT NULL AS has_private_key,
    NULL AS public_key,
    ii.status,
    ii.overlay_provider_interface_id,
    ii.overlay_routing_policy,
    ii.autostart,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id) AS connection_count,
    (SELECT COUNT(*) FROM ipsec_connections c WHERE c.interface_id = ii.id AND c.is_connected = true) AS connected_count,
    ii.created_at,
    ii.updated_at
FROM ipsec_interfaces ii;

-- Extend unified_overlay_exits view
CREATE OR REPLACE VIEW unified_overlay_exits AS
-- WireGuard exits (existing)
SELECT ... FROM wireguard_peers WHERE interface_role = 'overlay_providers'
UNION ALL
-- OpenVPN exits (existing)
SELECT ... FROM openvpn_overlay_exits
UNION ALL
-- IPSec exits (new)
SELECT
    'ipsec'::VARCHAR(20) AS exit_type,
    ie.id AS exit_id,
    ip.agent_id,
    ie.exit_name,
    ie.server_hostname,
    ip.name AS provider_name,
    ie.country_code,
    ie.city,
    ie.latency_ms,
    ie.health_status,
    ie.is_active,
    ie.network_namespace,
    ie.last_connected_at,
    ie.weight
FROM ipsec_overlay_exits ie
JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
WHERE ip.enabled = true;
```

### 2.2 Backend Implementation

#### 2.2.0 CRITICAL: Gateway vs Agent Responsibility Separation

**ARCHITECTURAL CONSTRAINT:** The system supports multiple VPN servers (Agents) managed by a central Gateway.

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           CENTRAL GATEWAY                                    │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │  Responsibilities:                                                    │   │
│  │  - HTTP API endpoints (Frontend communication)                       │   │
│  │  - Database operations (PostgreSQL - EXCLUSIVE access)               │   │
│  │  - WebSocket server (Agent communication)                            │   │
│  │  - Authentication & Authorization                                    │   │
│  │  - Business logic orchestration                                      │   │
│  │                                                                       │   │
│  │  FORBIDDEN:                                                           │   │
│  │  - Shell command execution                                           │   │
│  │  - Local file operations                                             │   │
│  │  - System service management                                         │   │
│  │  - Network namespace operations                                      │   │
│  │  - VPN daemon communication (VICI, management interfaces)            │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
          │                    │                    │
          │ WebSocket          │ WebSocket          │ WebSocket
          ▼                    ▼                    ▼
┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐
│   AGENT (VPN-1)  │  │   AGENT (VPN-2)  │  │   AGENT (VPN-N)  │
│                  │  │                  │  │                  │
│ Responsibilities:│  │ Responsibilities:│  │ Responsibilities:│
│ - Shell commands │  │ - Shell commands │  │ - Shell commands │
│ - Config files   │  │ - Config files   │  │ - Config files   │
│ - VICI/charon    │  │ - VICI/charon    │  │ - VICI/charon    │
│ - systemd        │  │ - systemd        │  │ - systemd        │
│ - ip netns       │  │ - ip netns       │  │ - ip netns       │
│ - iptables       │  │ - iptables       │  │ - iptables       │
│ - wg/openvpn     │  │ - wg/openvpn     │  │ - wg/openvpn     │
│                  │  │                  │  │                  │
│ FORBIDDEN:       │  │ FORBIDDEN:       │  │ FORBIDDEN:       │
│ - DB access      │  │ - DB access      │  │ - DB access      │
│ - HTTP endpoints │  │ - HTTP endpoints │  │ - HTTP endpoints │
└──────────────────┘  └──────────────────┘  └──────────────────┘
```

#### 2.2.1 New Files Structure

```
cmd/gateway/
├── ipsec_interfaces_api.go       # HTTP handlers for interface CRUD
├── ipsec_connections_api.go      # HTTP handlers for connection CRUD
├── ipsec_overlay_api.go          # HTTP handlers for provider/exit management
├── ipsec_types.go                # Request/response DTOs
│
│   NOTE: Gateway ONLY handles:
│   - HTTP request/response
│   - Input validation
│   - JWT authentication
│   - Database operations
│   - WebSocket command dispatch to agents
│   - NO shell commands, NO config generation, NO local operations

cmd/agent/
├── ipsec_commands.go             # WebSocket command handlers
├── ipsec_config_generator.go     # swanctl.conf generation (LOCAL)
├── ipsec_overlay_config.go       # Namespace/veth configuration (LOCAL)
├── ipsec_overlay_startup.go      # Startup/shutdown management (LOCAL)
├── ipsec_vici_client.go          # VICI protocol client for charon (LOCAL)
├── ipsec_metrics_collector.go    # IPSec metrics via VICI (LOCAL)
├── ipsec_namespace_manager.go    # Network namespace operations (LOCAL)
├── ipsec_firewall_rules.go       # iptables rules for IPSec (LOCAL)
│
│   NOTE: Agent handles ALL local operations:
│   - Shell command execution (ip, iptables, systemctl, etc.)
│   - Config file generation and management
│   - VICI socket communication with charon
│   - Network namespace creation/deletion
│   - Firewall rule management
│   - Service lifecycle (start/stop/restart)
│   - NO database access, NO HTTP endpoints

internal/overlay-service/domain/entities/
├── ipsec_interface.go
├── ipsec_connection.go
├── ipsec_overlay_provider.go
├── ipsec_overlay_exit.go
```

#### 2.2.2 VICI Protocol Client

strongSwan's charon daemon communicates via the **VICI protocol** (Versatile IKE Configuration Interface). This is the modern replacement for the deprecated stroke protocol.

```go
// cmd/agent/ipsec_vici_client.go

package main

import (
    "encoding/binary"
    "net"
    "fmt"
)

// VICIClient communicates with charon via VICI socket
type VICIClient struct {
    socketPath string
    conn       net.Conn
}

const (
    VICISocketPath = "/var/run/charon.vici"

    // VICI packet types
    VICICmdRequest    = 0
    VICICmdResponse   = 1
    VICICmdUnknown    = 2
    VICIEventRegister = 3
    VICIEventUnknown  = 4
    VICIEvent         = 5
)

func NewVICIClient() (*VICIClient, error) {
    conn, err := net.Dial("unix", VICISocketPath)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to VICI socket: %w", err)
    }
    return &VICIClient{socketPath: VICISocketPath, conn: conn}, nil
}

// Commands available via VICI:
// - load-conn: Load a connection configuration
// - unload-conn: Unload a connection
// - initiate: Initiate a connection
// - terminate: Terminate a connection
// - list-sas: List active IKE/Child SAs
// - list-conns: List loaded connections
// - get-stats: Get daemon statistics
// - load-cert: Load a certificate
// - load-key: Load a private key

func (c *VICIClient) LoadConnection(config map[string]interface{}) error {
    return c.request("load-conn", config)
}

func (c *VICIClient) InitiateConnection(name string) error {
    return c.request("initiate", map[string]interface{}{
        "child": name,
    })
}

func (c *VICIClient) TerminateConnection(name string) error {
    return c.request("terminate", map[string]interface{}{
        "child": name,
    })
}

func (c *VICIClient) ListSAs() ([]map[string]interface{}, error) {
    // Returns active Security Associations with statistics
    return c.requestList("list-sas", nil)
}

func (c *VICIClient) GetStats() (map[string]interface{}, error) {
    // Returns daemon statistics (uptime, workers, IKE SAs, etc.)
    return c.requestMap("stats", nil)
}
```

#### 2.2.3 Configuration Generator

```go
// cmd/agent/ipsec_config_generator.go

package main

import (
    "fmt"
    "text/template"
)

// SwanctlConfig generates /etc/swanctl/conf.d/*.conf files
type SwanctlConfig struct {
    Connections map[string]SwanctlConnection
    Authorities map[string]SwanctlAuthority
    Secrets     []SwanctlSecret
}

type SwanctlConnection struct {
    // IKE (Parent SA) Settings
    Version       int      // 1 or 2
    LocalAddrs    []string // Local addresses to listen on
    RemoteAddrs   []string // Remote peer addresses
    Proposals     []string // IKE proposals

    // Local Authentication
    LocalAuth     string   // pubkey, psk, eap-*
    LocalID       string   // IKE identity
    LocalCerts    []string // Certificate paths

    // Remote Authentication
    RemoteAuth    string
    RemoteID      string
    RemoteCerts   []string

    // Children (Child SAs)
    Children      map[string]SwanctlChild

    // Pool for virtual IPs
    Pools         []string
}

type SwanctlChild struct {
    LocalTS       []string // Local traffic selectors
    RemoteTS      []string // Remote traffic selectors
    ESPProposals  []string // ESP proposals
    Mode          string   // tunnel, transport
    StartAction   string   // none, trap, start
    CloseAction   string   // none, trap, start, restart
    DPDAction     string   // none, clear, trap, restart
    Updown        string   // Script to run on up/down
}

const swanctlTemplate = `
# Generated by Privycs - DO NOT EDIT MANUALLY
# Connection: {{ .Name }}

connections {
    {{ .Name }} {
        version = {{ .Version }}
        local_addrs = {{ join .LocalAddrs "," }}
        remote_addrs = {{ join .RemoteAddrs "," }}
        proposals = {{ join .Proposals "," }}

        local {
            auth = {{ .LocalAuth }}
            id = {{ .LocalID }}
            {{- if .LocalCerts }}
            certs = {{ join .LocalCerts "," }}
            {{- end }}
        }

        remote {
            auth = {{ .RemoteAuth }}
            id = {{ .RemoteID }}
            {{- if .RemoteCerts }}
            certs = {{ join .RemoteCerts "," }}
            {{- end }}
        }

        {{- range $name, $child := .Children }}
        children {
            {{ $name }} {
                local_ts = {{ join $child.LocalTS "," }}
                remote_ts = {{ join $child.RemoteTS "," }}
                esp_proposals = {{ join $child.ESPProposals "," }}
                mode = {{ $child.Mode }}
                start_action = {{ $child.StartAction }}
                close_action = {{ $child.CloseAction }}
                dpd_action = {{ $child.DPDAction }}
                {{- if $child.Updown }}
                updown = {{ $child.Updown }}
                {{- end }}
            }
        }
        {{- end }}

        {{- if .Pools }}
        pools = {{ join .Pools "," }}
        {{- end }}
    }
}
`
```

### 2.3 Agent Implementation

#### 2.3.1 IPSec Overlay Namespace Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│ HOST SYSTEM                                                         │
│                                                                      │
│   v0-ipsec-1 (veth host) ←───→ Namespace ns-ipsec-exit-de          │
│   10.202.1.1/30                 │                                   │
│                                 │ v1-ipsec-1                        │
│                                 │ 10.202.1.2/30                     │
│                                 │                                   │
│                                 │ charon (strongSwan)               │
│                                 │ └─ IPSec tunnel to provider       │
│                                 │                                   │
│                                 │ Virtual IP: 10.70.x.x            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

#### 2.3.2 Agent Commands

```go
// cmd/agent/ipsec_commands.go

// Supported commands for IPSec management
var ipsecCommands = map[string]CommandHandler{
    // Interface Management
    "ipsec_create_interface":   w.ipsecCreateInterface,
    "ipsec_delete_interface":   w.ipsecDeleteInterface,
    "ipsec_start_interface":    w.ipsecStartInterface,
    "ipsec_stop_interface":     w.ipsecStopInterface,

    // Connection Management
    "ipsec_add_connection":     w.ipsecAddConnection,
    "ipsec_remove_connection":  w.ipsecRemoveConnection,
    "ipsec_initiate":           w.ipsecInitiate,
    "ipsec_terminate":          w.ipsecTerminate,

    // Overlay Namespace Management
    "ipsec_create_overlay_namespace":  w.ipsecCreateOverlayNamespace,
    "ipsec_delete_overlay_namespace":  w.ipsecDeleteOverlayNamespace,
    "ipsec_start_overlay_tunnel":      w.ipsecStartOverlayTunnel,
    "ipsec_stop_overlay_tunnel":       w.ipsecStopOverlayTunnel,

    // PKI Management
    "ipsec_generate_ca":        w.ipsecGenerateCA,
    "ipsec_generate_cert":      w.ipsecGenerateCert,
    "ipsec_revoke_cert":        w.ipsecRevokeCert,

    // Status & Metrics
    "ipsec_get_status":         w.ipsecGetStatus,
    "ipsec_get_sa_list":        w.ipsecGetSAList,
    "ipsec_get_stats":          w.ipsecGetStats,
}
```

### 2.4 Routing Integration

The existing `UnifiedRoutingEngine` needs extension:

```go
// cmd/gateway/unified_routing_engine.go

const (
    ExitProtocolWireGuard ExitProtocol = "wireguard"
    ExitProtocolOpenVPN   ExitProtocol = "openvpn"
    ExitProtocolIPSec     ExitProtocol = "ipsec"  // NEW
)

// Extended cross-protocol support matrix:
// WireGuard client → WireGuard exit (native)
// WireGuard client → OpenVPN exit (cross)
// WireGuard client → IPSec exit (cross) - NEW
// OpenVPN client → WireGuard exit (cross)
// OpenVPN client → OpenVPN exit (native)
// OpenVPN client → IPSec exit (cross) - NEW
// IPSec client → WireGuard exit (cross) - NEW
// IPSec client → OpenVPN exit (cross) - NEW
// IPSec client → IPSec exit (native) - NEW
```

---

## 3. Agent Component Installation Capability

### 3.1 Current Pattern (Suricata Install)

The agent already supports component installation via `suricata_install.go`:

1. **Input Validation** - Verify parameters
2. **Distribution Detection** - Detect Linux distro
3. **Package Installation** - Multi-distro support (apt, dnf, pacman, etc.)
4. **Configuration** - Generate config files
5. **Service Management** - Enable/start systemd services
6. **Verification** - Confirm successful installation
7. **Progress Streaming** - Real-time WebSocket updates

### 3.2 Proposed VPN Component Installer

```go
// cmd/agent/vpn_component_installer.go

type VPNComponentInstaller struct {
    agent         *WebSocketAgent
    packageMgr    PackageManager
    distro        string
}

// Components that can be installed
const (
    ComponentWireGuard    = "wireguard"
    ComponentOpenVPN      = "openvpn"
    ComponentStrongSwan   = "strongswan"
    ComponentSoftEther    = "softether"
    ComponentTailscale    = "tailscale"    // Future
    ComponentZeroTier     = "zerotier"     // Future
)

// Package mappings per distribution
var componentPackages = map[string]map[PackageManager][]string{
    ComponentWireGuard: {
        PackageManagerAPT:    {"wireguard", "wireguard-tools"},
        PackageManagerDNF:    {"wireguard-tools"},
        PackageManagerPacman: {"wireguard-tools"},
    },
    ComponentOpenVPN: {
        PackageManagerAPT:    {"openvpn", "easy-rsa"},
        PackageManagerDNF:    {"openvpn", "easy-rsa"},
        PackageManagerPacman: {"openvpn", "easy-rsa"},
    },
    ComponentStrongSwan: {
        PackageManagerAPT:    {"strongswan", "strongswan-swanctl", "libcharon-extauth-plugins"},
        PackageManagerDNF:    {"strongswan", "strongswan-swanctl"},
        PackageManagerPacman: {"strongswan"},
    },
}

// Installation command handler
func (w *WebSocketAgent) vpnInstallComponent(args map[string]interface{}) *CommandResult {
    component, _ := args["component"].(string)

    installer := &VPNComponentInstaller{
        agent:      w,
        packageMgr: detectPackageManager(),
    }

    // Step 1: Check if already installed
    if installer.isInstalled(component) {
        return &CommandResult{
            Success: true,
            Data: map[string]interface{}{
                "status": "already_installed",
                "version": installer.getVersion(component),
            },
        }
    }

    // Step 2: Install packages
    w.sendComponentProgress(component, "packages", 20, "Installing packages...")
    if err := installer.installPackages(component); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // Step 3: Configure component
    w.sendComponentProgress(component, "config", 60, "Configuring...")
    if err := installer.configure(component); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // Step 4: Enable service
    w.sendComponentProgress(component, "service", 80, "Enabling service...")
    if err := installer.enableService(component); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // Step 5: Verify
    w.sendComponentProgress(component, "verify", 100, "Installation complete")

    return &CommandResult{
        Success: true,
        Data: map[string]interface{}{
            "component": component,
            "version": installer.getVersion(component),
        },
    }
}

// Check component availability
func (w *WebSocketAgent) vpnCheckComponents(args map[string]interface{}) *CommandResult {
    components := []string{
        ComponentWireGuard,
        ComponentOpenVPN,
        ComponentStrongSwan,
    }

    status := make(map[string]map[string]interface{})
    for _, comp := range components {
        status[comp] = map[string]interface{}{
            "installed": isComponentInstalled(comp),
            "version":   getComponentVersion(comp),
            "running":   isComponentRunning(comp),
        }
    }

    return &CommandResult{
        Success: true,
        Data:    status,
    }
}
```

### 3.3 Frontend Component Management

**Architecture Flow:**
```
Frontend (Vue)  ──HTTP──►  Gateway  ──WebSocket──►  Agent  ──Local──►  System
     │                        │                       │                  │
     │ POST /install          │                       │                  │
     ├───────────────────────►│                       │                  │
     │                        │ vpn_install_component │                  │
     │                        ├──────────────────────►│                  │
     │                        │                       │ apt install      │
     │                        │                       ├─────────────────►│
     │                        │                       │ systemctl enable │
     │                        │                       ├─────────────────►│
     │                        │         result        │                  │
     │                        │◄──────────────────────┤                  │
     │                        │ UPDATE agents SET ... │                  │
     │     200 OK             │                       │                  │
     │◄───────────────────────┤                       │                  │
```

**NOTE:** Frontend calls Gateway API. Gateway dispatches command to Agent via WebSocket.
Agent executes ALL local operations (package install, service enable). Gateway persists result to DB.

```javascript
// frontend/src/services/agentComponentsApi.js

export const agentComponentsApi = {
    // Check installed components on agent
    // Flow: Frontend -> Gateway API -> Gateway queries DB (cached from Agent reports)
    async checkComponents(agentId) {
        return apiRequest(`/api/v1/agents/${agentId}/components`);
    },

    // Install a VPN component
    // Flow: Frontend -> Gateway API -> Gateway sends WebSocket command -> Agent installs locally
    async installComponent(agentId, component) {
        return apiRequest(`/api/v1/agents/${agentId}/components/${component}/install`, {
            method: 'POST'
        });
    },

    // Stream installation progress
    // Flow: Agent sends progress events via WebSocket -> Gateway forwards to Frontend
    subscribeToInstallProgress(agentId, component, onProgress) {
        // WebSocket subscription for real-time progress
    }
};
```

---

## 4. Other VPN Protocols Analysis

### 4.1 Protocols Worth Considering

| Protocol | Maturity | Use Case | Complexity | Priority |
|----------|----------|----------|------------|----------|
| **IPSec/IKEv2** | Mature | Enterprise, Mobile | High | HIGH |
| **SoftEther** | Mature | Multi-protocol, Censorship bypass | Medium | MEDIUM |
| **Tailscale/Headscale** | Growing | Mesh networks, Zero-config | Low | LOW |
| **ZeroTier** | Mature | Software-defined networking | Low | LOW |
| **Nebula** | Growing | Overlay mesh (Slack) | Medium | LOW |
| **NordWhisper** | New (2025) | Censorship bypass, Stealth | Unknown | WATCH |

### 4.2 Protocol Comparison

#### 4.2.1 SoftEther VPN

**Pros:**
- Multi-protocol hub (supports OpenVPN, L2TP, SSTP, proprietary)
- Excellent censorship bypass (HTTPS camouflage)
- Cross-platform with GUI management
- Free and open source

**Cons:**
- Single project maintenance (SoftEther Project)
- Complex architecture
- Less audited than WireGuard/OpenVPN

**Implementation Effort:** Medium (2-3 weeks)

#### 4.2.2 Tailscale/Headscale

**Pros:**
- Zero-config mesh networking
- Built on WireGuard
- Excellent NAT traversal
- Identity-based networking

**Cons:**
- Different paradigm (mesh vs. hub-spoke)
- Less control over routing
- Headscale (self-hosted) has limitations

**Implementation Effort:** Medium (requires architectural rethink)

#### 4.2.3 Nebula (by Slack)

**Pros:**
- Designed for scale (Slack's infrastructure)
- Certificate-based identity
- Lightweight overlay
- Good security model

**Cons:**
- Less mainstream adoption
- Different use case (internal networks)

**Implementation Effort:** Medium-High

### 4.3 Emerging Protocols (2025-2026)

#### 4.3.1 NordWhisper

- **Status:** New protocol by NordVPN (January 2025)
- **Focus:** Metadata encryption, TLS-based stealth
- **Technical Details:** Limited public documentation
- **Recommendation:** Monitor development, consider integration if specs become public

#### 4.3.2 Post-Quantum VPN Research

- NIST post-quantum algorithms (CRYSTALS-Kyber, etc.) being integrated into VPN protocols
- WireGuard community working on PQ extensions
- strongSwan has experimental PQ support
- **Recommendation:** Track developments for future-proofing

### 4.4 Recommendation Summary

**Immediate (Q1 2026):**
1. **IPSec/strongSwan** - Enterprise requirement, already installed

**Near-term (Q2-Q3 2026):**
2. **SoftEther** - Censorship bypass, multi-protocol flexibility

**Long-term (2027+):**
3. **Mesh networking** (Tailscale/Headscale or ZeroTier) - Different use case
4. **Post-Quantum readiness** - Security future-proofing

---

## 5. Implementation Timeline

### Phase 1: IPSec Foundation (2-3 weeks)

- [ ] Database schema migration
- [ ] Backend types and repository
- [ ] VICI client for charon communication
- [ ] Basic agent commands (create/delete/start/stop)

### Phase 2: IPSec Overlay Integration (2 weeks)

- [ ] Namespace isolation implementation
- [ ] Overlay provider/exit management
- [ ] Cross-protocol routing integration
- [ ] Health checking via VICI

### Phase 3: Frontend & Testing (1-2 weeks)

- [ ] Unified interface views extension
- [ ] IPSec-specific configuration UI
- [ ] Integration tests
- [ ] Documentation

### Phase 4: Component Installer (1 week)

- [ ] Generic VPN component installer
- [ ] Package detection/installation
- [ ] Frontend component management UI

### Total Estimated Effort: 6-8 weeks

---

## 6. Architecture Compliance Requirements

This implementation **MUST** adhere to the Privycs architecture constraints and CLAUDE.md compliance rules.

### 6.1 Agent-Gateway Communication (WebSocket Only)

**CRITICAL CONSTRAINT:** Agent <-> Gateway communication is **WebSocket ONLY**.

The Agent never exposes HTTP endpoints. All communication flows through the established WebSocket connection.

```
┌─────────────┐     HTTP/REST      ┌─────────────┐     WebSocket      ┌─────────────┐
│  Frontend   │ ◄───────────────► │   Gateway   │ ◄────────────────► │    Agent    │
│  (Vue 3)    │                   │   (Go)      │                    │    (Go)     │
└─────────────┘                   └─────────────┘                    └─────────────┘
      │                                 │                                  │
      │ Auth: JWT Bearer               │ DB Access: EXCLUSIVE            │ NO DB Access
      │                                 │                                  │
      │                                 ▼                                  │
      │                           ┌─────────────┐                         │
      │                           │  PostgreSQL │                         │
      │                           └─────────────┘                         │
```

### 6.1.0 Local Operations Matrix (Agent-Only)

**CRITICAL CONSTRAINT:** ALL shell commands, config files, and local system operations are executed **EXCLUSIVELY by the Agent**.

This is essential because:
1. Multiple VPN servers (Agents) can be managed by a single central Gateway
2. The Gateway has no local access to remote VPN server systems
3. Each Agent operates independently on its local system

#### Local Operations - AGENT ONLY (NEVER Gateway)

| Category | Operations | Agent Commands |
|----------|------------|----------------|
| **Shell Commands** | `ip`, `iptables`, `sysctl`, `systemctl` | ALL executed locally by Agent |
| **Config Files** | `/etc/swanctl/*.conf`, `/etc/wireguard/*.conf` | Agent generates and writes |
| **VICI Socket** | `/var/run/charon.vici` | Agent-only access |
| **Network Namespaces** | `ip netns add/del/exec` | Agent creates/manages |
| **Veth Pairs** | `ip link add type veth` | Agent creates/configures |
| **Firewall Rules** | `iptables -A/-D/-I` | Agent manages all rules |
| **Service Management** | `systemctl start/stop/enable` | Agent controls services |
| **Key Generation** | `wg genkey`, `openssl`, certificate ops | Agent generates locally |
| **Package Installation** | `apt/dnf/pacman install` | Agent installs packages |
| **File System** | Read/write `/etc/`, `/var/`, temp files | Agent-only access |

#### Gateway Operations (NEVER local system commands)

| Category | Operations | Implementation |
|----------|------------|----------------|
| **HTTP API** | REST endpoints for Frontend | `net/http` handlers |
| **Database** | PostgreSQL queries | `database/sql` |
| **WebSocket Server** | Agent connections | `gorilla/websocket` |
| **Authentication** | JWT validation | Middleware |
| **Command Dispatch** | Send commands to Agents | WebSocket messages |
| **Result Persistence** | Store Agent results in DB | SQL INSERT/UPDATE |

#### Example: IPSec Overlay Exit Creation Flow

```
Frontend                    Gateway                         Agent (VPN Server)
   │                           │                                   │
   │ POST /api/v1/ipsec/exits  │                                   │
   ├──────────────────────────►│                                   │
   │                           │                                   │
   │                           │ 1. Validate JWT                   │
   │                           │ 2. Parse request                  │
   │                           │ 3. Check agent online             │
   │                           │                                   │
   │                           │ WebSocket: ipsec_create_overlay   │
   │                           ├──────────────────────────────────►│
   │                           │                                   │
   │                           │                    4. ip netns add ns-ipsec-de
   │                           │                    5. ip link add veth pair
   │                           │                    6. Generate swanctl.conf
   │                           │                    7. Write /etc/swanctl/conf.d/
   │                           │                    8. swanctl --load-conns
   │                           │                    9. VICI: initiate connection
   │                           │                   10. iptables -t nat -A ...
   │                           │                   11. Verify tunnel up
   │                           │                                   │
   │                           │ WebSocket: result {success: true} │
   │                           │◄──────────────────────────────────┤
   │                           │                                   │
   │                           │ 12. INSERT INTO ipsec_overlay_exits
   │                           │ 13. INSERT INTO ipsec_connections
   │                           │                                   │
   │ 200 OK {exit_id: 42}      │                                   │
   │◄──────────────────────────┤                                   │
```

#### FORBIDDEN Patterns (Will Cause Architecture Violations)

```go
// WRONG: Gateway executing shell commands
func (g *Gateway) createIPSecInterface(...) {
    // FORBIDDEN - Gateway must NEVER execute local commands
    exec.Command("ip", "netns", "add", namespace).Run()  // WRONG!
    exec.Command("swanctl", "--load-conns").Run()        // WRONG!
    os.WriteFile("/etc/swanctl/conf.d/x.conf", ...)      // WRONG!
}

// CORRECT: Gateway delegates to Agent via WebSocket
func (g *Gateway) createIPSecInterface(...) {
    // Gateway sends command, Agent executes locally
    result, err := agentConn.SendCommand("ipsec_create_interface", config)

    // Gateway only persists result to database
    if result.Success {
        g.db.Exec("INSERT INTO ipsec_interfaces ...")
    }
}
```

```go
// WRONG: Agent accessing database
func (a *Agent) ipsecCreateInterface(args map[string]interface{}) *CommandResult {
    // FORBIDDEN - Agent must NEVER access database
    db.Exec("INSERT INTO ipsec_interfaces ...")  // WRONG!
}

// CORRECT: Agent executes locally, returns result to Gateway
func (a *Agent) ipsecCreateInterface(args map[string]interface{}) *CommandResult {
    // Agent executes all local operations
    exec.Command("ip", "netns", "add", namespace).Run()   // CORRECT
    os.WriteFile("/etc/swanctl/conf.d/x.conf", config, 0600) // CORRECT
    vici.LoadConnection(connConfig)                        // CORRECT

    // Return result (Gateway will persist to DB)
    return &CommandResult{Success: true, Data: localResult}
}
```

#### 6.1.1 IPSec Command Flow Pattern

```go
// Gateway sends IPSec command to Agent via WebSocket
func (g *Gateway) handleIPSecCreateInterface(w http.ResponseWriter, r *http.Request) {
    // 1. Authenticate request (JWT middleware)
    claims := r.Context().Value("claims").(*JWTClaims)

    // 2. Parse request and validate
    var req IPSecCreateInterfaceRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondWithError(w, http.StatusBadRequest, "invalid request")
        return
    }

    // 3. Get agent's WebSocket connection
    agentConn := g.agentRegistry.GetConnection(req.AgentID)
    if agentConn == nil {
        respondWithError(w, http.StatusServiceUnavailable, "agent offline")
        return
    }

    // 4. Send command via WebSocket (NOT HTTP)
    result, err := agentConn.SendCommand("ipsec_create_interface", map[string]interface{}{
        "interface_name": req.InterfaceName,
        "auth_method":    req.AuthMethod,
        "ike_proposals":  req.IKEProposals,
        "esp_proposals":  req.ESPProposals,
        // ... other config
    })

    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }

    // 5. Gateway persists result to database (Agent NEVER touches DB)
    if result.Success {
        _, err = g.db.Exec(`
            INSERT INTO ipsec_interfaces (agent_id, interface_name, ...)
            VALUES ($1, $2, ...)
        `, req.AgentID, req.InterfaceName, ...)
    }

    respondWithJSON(w, http.StatusOK, result)
}
```

#### 6.1.2 Agent IPSec Command Handler

```go
// Agent receives and executes IPSec commands (NO database access)
func (a *WebSocketAgent) ipsecCreateInterface(args map[string]interface{}) *CommandResult {
    interfaceName, _ := args["interface_name"].(string)
    authMethod, _ := args["auth_method"].(string)

    // 1. Validate input (MANDATORY per CLAUDE.md security rules)
    if interfaceName == "" {
        return &CommandResult{Success: false, Error: "interface_name required"}
    }

    // 2. Generate swanctl configuration
    configPath := fmt.Sprintf("/etc/swanctl/conf.d/%s.conf", interfaceName)
    config := generateSwanctlConfig(args)

    if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // 3. Reload strongSwan via VICI
    vici, err := NewVICIClient()
    if err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }
    defer vici.Close()

    if err := vici.LoadConnection(args); err != nil {
        return &CommandResult{Success: false, Error: err.Error()}
    }

    // 4. Return result to Gateway (Gateway handles DB persistence)
    return &CommandResult{
        Success: true,
        Data: map[string]interface{}{
            "interface_name": interfaceName,
            "config_path":    configPath,
            "status":         "created",
        },
    }
}
```

### 6.2 Gateway-Only Database Access

**CRITICAL CONSTRAINT:** Only the Gateway communicates with the database. Agents NEVER access the database directly.

#### 6.2.1 Data Flow for IPSec Operations

| Operation | Frontend | Gateway | Agent | Database |
|-----------|----------|---------|-------|----------|
| Create Interface | POST request | Validate, forward to Agent | Execute system commands | Gateway INSERTs |
| List Interfaces | GET request | Query DB directly | N/A | Gateway SELECTs |
| Update Status | N/A | Receive WebSocket event | Send status update | Gateway UPDATEs |
| Delete Interface | DELETE request | Forward to Agent | Remove config | Gateway DELETEs |
| Health Check | GET request | Query health stats | N/A | Gateway SELECTs |

#### 6.2.2 Agent Status Reporting Pattern

```go
// Agent sends periodic status updates via WebSocket
func (a *WebSocketAgent) reportIPSecStatus() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        // Get live SA information from VICI
        vici, err := NewVICIClient()
        if err != nil {
            continue
        }

        sas, err := vici.ListSAs()
        vici.Close()

        if err != nil {
            continue
        }

        // Send status to Gateway (Gateway persists to DB)
        a.SendEvent("ipsec_status_update", map[string]interface{}{
            "agent_id":    a.agentID,
            "active_sas":  len(sas),
            "sa_details":  sas,
            "timestamp":   time.Now().UTC(),
        })
    }
}

// Gateway receives status and persists
func (g *Gateway) handleIPSecStatusUpdate(event *AgentEvent) {
    agentID := event.Data["agent_id"].(string)
    saDetails := event.Data["sa_details"].([]map[string]interface{})

    // Update database with current status
    for _, sa := range saDetails {
        connectionName := sa["name"].(string)
        isEstablished := sa["state"] == "ESTABLISHED"

        g.db.Exec(`
            UPDATE ipsec_connections
            SET is_connected = $1,
                ike_sa_established = $2,
                bytes_in = $3,
                bytes_out = $4,
                updated_at = NOW()
            WHERE interface_id IN (
                SELECT id FROM ipsec_interfaces WHERE agent_id = $5
            ) AND connection_name = $6
        `, isEstablished, isEstablished, sa["bytes_in"], sa["bytes_out"], agentID, connectionName)
    }
}
```

### 6.3 Authentication Middleware Requirements

**CRITICAL CONSTRAINT:** All APIs (Frontend -> Gateway) require authentication via JWT Bearer tokens.

#### 6.3.1 Gateway API Authentication

```go
// cmd/gateway/middleware.go

// JWTAuthMiddleware validates JWT tokens for all API endpoints
func JWTAuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Skip auth for public endpoints
        if isPublicEndpoint(r.URL.Path) {
            next.ServeHTTP(w, r)
            return
        }

        // Extract Bearer token
        authHeader := r.Header.Get("Authorization")
        if !strings.HasPrefix(authHeader, "Bearer ") {
            respondWithError(w, http.StatusUnauthorized, "missing authorization header")
            return
        }

        token := strings.TrimPrefix(authHeader, "Bearer ")

        // Validate JWT
        claims, err := validateJWT(token)
        if err != nil {
            respondWithError(w, http.StatusUnauthorized, "invalid token")
            return
        }

        // Add claims to context
        ctx := context.WithValue(r.Context(), "claims", claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// IPSec API routes with authentication
func registerIPSecRoutes(r *mux.Router, g *Gateway) {
    // All IPSec routes require authentication
    ipsec := r.PathPrefix("/api/v1/ipsec").Subrouter()
    ipsec.Use(JWTAuthMiddleware)
    ipsec.Use(RateLimitMiddleware)  // MANDATORY per CLAUDE.md

    // Interfaces
    ipsec.HandleFunc("/interfaces", g.listIPSecInterfaces).Methods("GET")
    ipsec.HandleFunc("/interfaces", g.createIPSecInterface).Methods("POST")
    ipsec.HandleFunc("/interfaces/{id}", g.getIPSecInterface).Methods("GET")
    ipsec.HandleFunc("/interfaces/{id}", g.updateIPSecInterface).Methods("PUT")
    ipsec.HandleFunc("/interfaces/{id}", g.deleteIPSecInterface).Methods("DELETE")

    // Connections
    ipsec.HandleFunc("/connections", g.listIPSecConnections).Methods("GET")
    ipsec.HandleFunc("/connections", g.createIPSecConnection).Methods("POST")
    ipsec.HandleFunc("/connections/{id}/initiate", g.initiateIPSecConnection).Methods("POST")
    ipsec.HandleFunc("/connections/{id}/terminate", g.terminateIPSecConnection).Methods("POST")

    // Overlay Providers/Exits
    ipsec.HandleFunc("/overlay/providers", g.listIPSecOverlayProviders).Methods("GET")
    ipsec.HandleFunc("/overlay/exits", g.listIPSecOverlayExits).Methods("GET")
}
```

#### 6.3.2 Role-Based Access Control

```go
// Permission checks per CLAUDE.md RBAC requirements
func (g *Gateway) createIPSecInterface(w http.ResponseWriter, r *http.Request) {
    claims := r.Context().Value("claims").(*JWTClaims)

    // Check role permission
    if !hasPermission(claims.Role, "ipsec:create") {
        respondWithError(w, http.StatusForbidden, "insufficient permissions")
        return
    }

    // Audit logging (MANDATORY per CLAUDE.md)
    g.auditLog.Log(AuditEvent{
        UserID:    claims.UserID,
        Action:    "ipsec_interface_create",
        Resource:  "ipsec_interface",
        IPAddress: r.RemoteAddr,
        Timestamp: time.Now().UTC(),
    })

    // ... rest of handler
}
```

### 6.4 CLAUDE.md Code Compliance

This implementation adheres to all CLAUDE.md requirements:

#### 6.4.1 Security Standards (Section 2.1)

| Requirement | Implementation |
|-------------|----------------|
| A+ Security Grade | All cryptographic settings use NIST-approved algorithms |
| Zero Trust Architecture | Agent-Gateway authentication, no implicit trust |
| Input Validation | All API inputs validated before processing |
| Rate Limiting | All API endpoints protected by rate limiter |
| Audit Logging | All security-relevant actions logged |
| Field-Level Encryption | PSKs and private keys encrypted with AES-256-GCM |

```go
// Field-level encryption for sensitive IPSec data
func encryptPSK(psk string, masterKey []byte) (string, error) {
    // AES-256-GCM encryption per CLAUDE.md
    block, err := aes.NewCipher(masterKey)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(psk), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}
```

#### 6.4.2 Testing Requirements (Section 2.3)

```go
// Unit tests for IPSec service (80%+ coverage MANDATORY)
func TestIPSecInterfaceCreation(t *testing.T) {
    // Test cases for input validation
    // Test cases for VICI communication
    // Test cases for error handling
}

func TestIPSecConnectionInitiation(t *testing.T) {
    // Test cases for connection lifecycle
}

// Integration tests for Agent-Gateway communication
func TestIPSecWebSocketFlow(t *testing.T) {
    // Test complete flow: Frontend -> Gateway -> Agent -> System
}
```

#### 6.4.3 Performance Requirements (Section API Response Times)

| IPSec Operation | Target | Maximum |
|-----------------|--------|---------|
| List Interfaces | <100ms | <200ms |
| Create Interface | <300ms | <500ms |
| Initiate Connection | <500ms | <1000ms |
| Health Check | <100ms | <200ms |

#### 6.4.4 No Hardcoded Values (Section 2)

```go
// CORRECT: Dynamic configuration from environment/database
type IPSecConfig struct {
    VICISocketPath   string // From config: /var/run/charon.vici
    VethSubnetRange  string // From config: 10.202.0.0/16
    DefaultIKEPort   int    // From config: 500
    HealthCheckInterval time.Duration // From config
}

func LoadIPSecConfig() *IPSecConfig {
    return &IPSecConfig{
        VICISocketPath:   os.Getenv("IPSEC_VICI_SOCKET"),
        VethSubnetRange:  os.Getenv("IPSEC_VETH_SUBNET"),
        DefaultIKEPort:   getEnvInt("IPSEC_DEFAULT_PORT", 500),
        HealthCheckInterval: getEnvDuration("IPSEC_HEALTH_INTERVAL", 30*time.Second),
    }
}
```

---

## 7. Post-Quantum Cryptography for VPN Protocols

### 7.1 Quantum Threat Overview

Current VPN protocols use asymmetric cryptography vulnerable to quantum computers:

| Algorithm | Protocol Usage | Quantum Threat |
|-----------|----------------|----------------|
| Curve25519 (ECDH) | WireGuard key exchange | Shor's algorithm breaks it |
| RSA-2048/4096 | IPSec certificates | Shor's algorithm breaks it |
| DH-2048/modp2048 | IPSec IKEv2 | Shor's algorithm breaks it |
| ChaCha20 | WireGuard encryption | Grover's reduces to 128-bit (still secure) |
| AES-256 | IPSec ESP | Grover's reduces to 128-bit (still secure) |

**Key Insight:** Symmetric encryption (AES, ChaCha20) remains secure. The vulnerability is in key exchange.

### 7.2 WireGuard Post-Quantum via Preshared Key

WireGuard's design allows for **defense-in-depth** using the optional Preshared Key (PSK):

```
Final Session Key = HKDF(Curve25519_SharedSecret || PSK)
```

If PSK is generated using a post-quantum KEM (Key Encapsulation Mechanism), the session remains secure even if Curve25519 is compromised.

#### 7.2.1 Implementation Strategy for Privycs

```go
// pkg/crypto/pqc/wireguard_psk.go

import (
    "github.com/cloudflare/circl/kem/kyber/kyber768"
)

// PostQuantumPSKGenerator creates quantum-safe PSKs for WireGuard peers
type PostQuantumPSKGenerator struct {
    privateKey *kyber768.PrivateKey
    publicKey  *kyber768.PublicKey
}

// NewPQGenerator creates a new post-quantum key generator
func NewPQGenerator() (*PostQuantumPSKGenerator, error) {
    pub, priv, err := kyber768.GenerateKeyPair(rand.Reader)
    if err != nil {
        return nil, fmt.Errorf("kyber key generation failed: %w", err)
    }
    return &PostQuantumPSKGenerator{
        privateKey: priv,
        publicKey:  pub,
    }, nil
}

// GeneratePSK creates a quantum-safe PSK from peer's Kyber public key
func (g *PostQuantumPSKGenerator) GeneratePSK(peerKyberPubKey []byte) (psk []byte, ciphertext []byte, err error) {
    // Parse peer's public key
    peerPub := new(kyber768.PublicKey)
    if err := peerPub.UnmarshalBinary(peerKyberPubKey); err != nil {
        return nil, nil, fmt.Errorf("invalid peer public key: %w", err)
    }

    // Encapsulate: generate shared secret + ciphertext
    ciphertext, sharedSecret, err := kyber768.Encapsulate(rand.Reader, peerPub)
    if err != nil {
        return nil, nil, fmt.Errorf("encapsulation failed: %w", err)
    }

    // Derive 32-byte PSK from shared secret
    psk = hkdf.Extract(sha256.New, sharedSecret, []byte("privycs-wg-psk-v1"))[:32]

    return psk, ciphertext, nil
}

// DecapsulatePSK recovers PSK from ciphertext using private key
func (g *PostQuantumPSKGenerator) DecapsulatePSK(ciphertext []byte) ([]byte, error) {
    sharedSecret, err := kyber768.Decapsulate(g.privateKey, ciphertext)
    if err != nil {
        return nil, fmt.Errorf("decapsulation failed: %w", err)
    }

    psk := hkdf.Extract(sha256.New, sharedSecret, []byte("privycs-wg-psk-v1"))[:32]
    return psk, nil
}
```

#### 7.2.2 WireGuard Peer Configuration with PQ-PSK

```go
// Extended peer creation with post-quantum PSK
func (g *Gateway) createWireGuardPeerWithPQPSK(agentID string, peerConfig PeerConfig) error {
    // 1. Generate Kyber keypair for this peer
    pqGen, err := pqc.NewPQGenerator()
    if err != nil {
        return err
    }

    // 2. Store Kyber public key in database for peer
    kyberPubKey, _ := pqGen.publicKey.MarshalBinary()

    // 3. Generate PSK using peer's Kyber public key (if available)
    var psk []byte
    var ciphertext []byte
    if peerConfig.KyberPublicKey != nil {
        psk, ciphertext, err = pqGen.GeneratePSK(peerConfig.KyberPublicKey)
        if err != nil {
            return err
        }
    } else {
        // Fallback: use random PSK (still adds security layer)
        psk = make([]byte, 32)
        rand.Read(psk)
    }

    // 4. Send to agent with encrypted PSK
    encryptedPSK, _ := encryptPSK(base64.StdEncoding.EncodeToString(psk), g.masterKey)

    return g.sendAgentCommand(agentID, "wireguard_add_peer", map[string]interface{}{
        "public_key":      peerConfig.PublicKey,
        "allowed_ips":     peerConfig.AllowedIPs,
        "preshared_key":   encryptedPSK,
        "kyber_ciphertext": base64.StdEncoding.EncodeToString(ciphertext),
    })
}
```

### 7.3 IPSec Post-Quantum Support

strongSwan has experimental support for post-quantum algorithms:

#### 7.3.1 strongSwan PQ Configuration

```
# /etc/swanctl/conf.d/pq-connection.conf

connections {
    pq-tunnel {
        version = 2

        # Hybrid proposal: classical + post-quantum
        proposals = aes256gcm16-sha384-x25519-ke1_kyber_level3

        local {
            auth = pubkey
            certs = server.crt
        }

        remote {
            auth = pubkey
        }

        children {
            pq-child {
                esp_proposals = aes256gcm16-sha384
                mode = tunnel
            }
        }
    }
}
```

#### 7.3.2 NIST PQC Algorithm Support in strongSwan

| Algorithm | strongSwan Status | Security Level |
|-----------|-------------------|----------------|
| CRYSTALS-Kyber (ML-KEM) | Plugin available | NIST Level 3/5 |
| CRYSTALS-Dilithium (ML-DSA) | Plugin available | NIST Level 3/5 |
| SPHINCS+ (SLH-DSA) | Limited support | NIST Level 3/5 |
| Hybrid modes | Recommended | Classical + PQ |

### 7.4 Privycs PQ Roadmap

**Phase 1 (Immediate):**
- Enable PSK for all WireGuard peers (defense-in-depth)
- Store PSK encrypted in database

**Phase 2 (Q2 2026):**
- Implement Kyber-based PSK generation for WireGuard
- Add Kyber key exchange to peer provisioning

**Phase 3 (Q3 2026):**
- Enable strongSwan PQ plugins
- Support hybrid IKE proposals (x25519-ke1_kyber_level3)

**Phase 4 (2027+):**
- Full PQ transition when NIST standards finalize
- Migrate all connections to hybrid mode

---

## 8. References

### strongSwan Documentation
- [swanctl.conf Reference](https://docs.strongswan.org/docs/5.9/swanctl/swanctlConf.html)
- [VICI Protocol](https://docs.strongswan.org/docs/5.9/plugins/vici.html)
- [IKEv2 Configuration Examples](https://docs.strongswan.org/docs/5.9/config/IKEv2Examples.html)

### Protocol Research
- [WireGuard vs OpenVPN (2026)](https://www.expressvpn.com/blog/wireguard-vs-openvpn/)
- [VPN Protocols Compared](https://cyberinsider.com/vpn/wireguard-vs-openvpn/)
- [SoftEther VPN Project](https://www.softether.org/)

### Post-Quantum Cryptography
- [NIST PQC Standards](https://csrc.nist.gov/projects/post-quantum-cryptography)
- [WireGuard PQ Research](https://www.wireguard.com/papers/)

---

## Appendix A: strongSwan Installation Verification

Current installation on system:

```
strongswan-charon   6.0.1-6+deb13u2
strongswan-starter  6.0.1-6+deb13u2
libstrongswan       6.0.1-6+deb13u2

Config directories:
/etc/swanctl/         (swanctl configuration - modern)
/etc/ipsec.d/         (legacy ipsec.conf - deprecated)

VICI socket: /var/run/charon.vici
```

## Appendix B: Cross-Protocol Routing Matrix (with IPSec)

```
┌──────────────────────────────────────────────────────────────┐
│             Exit Protocol                                     │
│         ┌───────────┬───────────┬───────────┐                │
│         │ WireGuard │  OpenVPN  │   IPSec   │                │
├─────────┼───────────┼───────────┼───────────┤                │
│WireGuard│  Native   │  Cross    │  Cross    │                │
│  Client │  (fast)   │ (veth)    │ (veth)    │                │
├─────────┼───────────┼───────────┼───────────┤                │
│ OpenVPN │  Cross    │  Native   │  Cross    │                │
│  Client │ (veth)    │  (fast)   │ (veth)    │                │
├─────────┼───────────┼───────────┼───────────┤                │
│  IPSec  │  Cross    │  Cross    │  Native   │                │
│  Client │ (veth)    │ (veth)    │  (fast)   │                │
└─────────┴───────────┴───────────┴───────────┘                │
                                                                │
Legend:                                                         │
  Native = Same protocol, direct routing                        │
  Cross  = Different protocol, routed via veth namespace        │
└──────────────────────────────────────────────────────────────┘
```
