# OpenVPN Implementation Concept

**Project:** Privycs 2.0 - Enterprise VPN Management Platform
**Version:** 1.0.0
**Date:** 28. November 2025
**Status:** IMPLEMENTATION CONCEPT

---

## 1. Executive Summary

This document defines the implementation concept for adding OpenVPN support to Privycs 2.0, providing feature parity with the existing WireGuard implementation. The goal is to enable users to deploy, manage, and monitor OpenVPN interfaces and clients alongside WireGuard.

---

## 2. WireGuard Feature Inventory

### 2.1 Gateway Features (Complete List)

| Feature Category | Feature | Files | API Endpoints |
|-----------------|---------|-------|---------------|
| **Key Management** | Generate keypair | wireguard_keygen_api.go | POST /api/v1/wireguard/generate-keypair |
| | Generate preshared key | wireguard_keygen_api.go | POST /api/v1/wireguard/generate-psk |
| **Interface CRUD** | List interfaces | interfaces_api.go | GET /api/v1/interfaces |
| | Get interface | interfaces_api.go | GET /api/v1/interfaces/{id} |
| | Create interface | interfaces_api.go | POST /api/v1/interfaces |
| | Update interface | interfaces_handlers_crud.go | PUT /api/v1/interfaces/{id} |
| | Delete interface | interfaces_handlers_crud.go | DELETE /api/v1/interfaces/{id} |
| **Interface Control** | Start interface | interfaces_control.go | POST /api/v1/interfaces/{id}/start |
| | Stop interface | interfaces_control.go | POST /api/v1/interfaces/{id}/stop |
| | Restart interface | interfaces_control.go | POST /api/v1/interfaces/{id}/restart |
| | Reload config | interfaces_control.go | POST /api/v1/interfaces/{id}/reload |
| **Peer Management** | List peers (interface) | interfaces_peers_api.go | GET /api/interfaces/{id}/peers |
| | List peers (global) | peers_api.go | GET /api/v1/peers |
| | Add peer | interfaces_peers_api.go | POST /api/interfaces/{id}/peers |
| | Update peer | interfaces_peers_api.go | PATCH /api/interfaces/{id}/peers/{peer_id} |
| | Remove peer | interfaces_peers_api.go | DELETE /api/interfaces/{id}/peers/{peer_id} |
| **Client Config** | Generate user config | wireguard_api_routes.go | GET /api/v1/wireguard/users/{user_id}/config |
| | Download config | wireguard_api_routes.go | GET /api/v1/wireguard/users/{user_id}/config/download |
| **Hooks** | Peer connect hook | wireguard_api_routes.go | POST /api/v1/wireguard/hooks/connect |
| | Peer disconnect hook | wireguard_api_routes.go | POST /api/v1/wireguard/hooks/disconnect |
| **Analytics** | VPN metrics | vpn_analytics_repository.go | GET /api/v1/analytics/vpn/metrics |
| | Peer analytics | peer_analytics_api.go | GET /api/v1/analytics/peer-metrics |
| | Traffic history | vpn_analytics_repository.go | GET /api/v1/analytics/vpn/traffic |
| | Peer stats | vpn_analytics_repository.go | GET /api/v1/analytics/vpn/peers |
| **Autostart** | Enable/disable | interfaces_autostart_api.go | POST /api/v1/interfaces/{id}/autostart |
| **Overlay** | Namespace management | overlay_namespace_api.go | POST /api/v1/overlay/namespaces |
| | Provider switching | overlay_providers_simplified_api.go | POST /api/v1/overlay/switch |

### 2.2 Agent Features (Complete List)

| Feature Category | Feature | Files | System Commands |
|-----------------|---------|-------|-----------------|
| **Interface Mgmt** | Create/Update config | websocket_agent_wireguard.go | wg-quick up/down |
| | Start interface | websocket_agent_wireguard.go | wg-quick up |
| | Stop interface | websocket_agent_wireguard.go | wg-quick down |
| | Restart interface | websocket_agent_wireguard.go | wg-quick down && up |
| | Delete interface | websocket_agent_wireguard.go | wg-quick down, rm conf |
| **Peer Mgmt** | Add peer (hot reload) | websocket_agent_peer_add.go | wg syncconf |
| | Remove peer (hot reload) | websocket_agent_peer_delete.go | wg syncconf |
| **Metrics** | Collect interface stats | monitor_metrics.go | wg show dump |
| | Collect peer stats | monitor_metrics.go | wg show dump |
| | Measure latency | monitor_metrics.go | ping |
| **Kernel Monitor** | Handshake events | wireguard_kernel_monitor.go | dmesg |
| | Connection events | wireguard_kernel_monitor.go | dmesg |
| | Security events | wireguard_kernel_monitor.go | dmesg |
| **Namespace** | Create namespace | websocket_agent_overlay_namespace.go | ip netns add |
| | Delete namespace | websocket_agent_overlay_namespace.go | ip netns delete |
| | Start WG in namespace | websocket_agent_overlay_namespace.go | ip netns exec wg-quick |
| **Routing** | IP forwarding | websocket_agent_overlay_routing.go | sysctl |
| | NAT masquerade | websocket_agent_overlay_routing.go | iptables -t nat |
| | Forward rules | websocket_agent_overlay_routing.go | iptables -A FORWARD |
| | Policy routing | websocket_agent_overlay_routing.go | ip rule/route |

### 2.3 Database Tables

| Table | Purpose | OpenVPN Equivalent |
|-------|---------|-------------------|
| wireguard_interfaces | Interface config & status | openvpn_interfaces |
| wireguard_peers | Peer definitions | openvpn_clients |
| vpn_peers | User-assigned peers | vpn_peers (shared) |
| peer_traffic_metrics | Traffic counters | peer_traffic_metrics (shared) |
| peer_traffic_metrics_1min | Aggregated metrics | peer_traffic_metrics_1min (shared) |
| peer_traffic_metrics_hourly | Hourly aggregation | peer_traffic_metrics_hourly (shared) |
| peer_traffic_metrics_daily | Daily aggregation | peer_traffic_metrics_daily (shared) |
| interface_control_events | Control audit log | interface_control_events (shared) |
| peer_activity_events | Connection events | peer_activity_events (shared) |

---

## 3. OpenVPN Implementation Architecture

### 3.1 Key Differences from WireGuard

| Aspect | WireGuard | OpenVPN |
|--------|-----------|---------|
| **Protocol** | UDP-based, kernel module | TCP/UDP, userspace daemon |
| **Authentication** | Public key pairs | Certificates (PKI) or username/password |
| **Configuration** | Single .conf file | server.conf + client.ovpn + PKI files |
| **Hot Reload** | wg syncconf (instant) | SIGUSR1 or restart required |
| **Peer Discovery** | Static config | Dynamic via management interface |
| **Metrics** | wg show dump | Management interface or logs |
| **Process** | Kernel module | openvpn daemon process |
| **Ports** | Single UDP port | TCP/UDP, can use multiple ports |

### 3.2 OpenVPN Components

```
/etc/openvpn/
├── server/
│   ├── {interface_name}.conf      # Server configuration
│   ├── ccd/                        # Client-specific configs
│   │   ├── client1                 # Per-client overrides
│   │   └── client2
│   └── ipp.txt                     # IP pool persistence
├── client/
│   └── {interface_name}.conf      # Client configuration (for overlay)
└── pki/
    ├── ca.crt                      # Certificate Authority
    ├── ca.key                      # CA private key
    ├── server.crt                  # Server certificate
    ├── server.key                  # Server private key
    ├── dh.pem                      # Diffie-Hellman parameters
    ├── ta.key                      # TLS-Auth key
    └── issued/
        ├── client1.crt             # Client certificates
        └── client1.key
```

### 3.3 System Requirements

- OpenVPN 2.5+ (for modern features)
- Easy-RSA 3.x (for PKI management)
- OpenSSL 1.1+ (for certificate operations)

---

## 4. Database Schema

### 4.1 New Tables

```sql
-- OpenVPN Interfaces
CREATE TABLE openvpn_interfaces (
    id SERIAL PRIMARY KEY,
    agent_id VARCHAR(255) NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    interface_type VARCHAR(50) NOT NULL DEFAULT 'server',  -- server, client, p2p
    interface_role VARCHAR(50) NOT NULL DEFAULT 'server',  -- server, routing, overlay
    interface_mode VARCHAR(50) NOT NULL DEFAULT 'server',  -- server, client

    -- Network Configuration
    listen_address VARCHAR(45) DEFAULT '0.0.0.0',
    listen_port INTEGER NOT NULL DEFAULT 1194,
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp',  -- udp, tcp, udp6, tcp6
    device_type VARCHAR(10) NOT NULL DEFAULT 'tun',  -- tun, tap
    topology VARCHAR(20) DEFAULT 'subnet',  -- net30, p2p, subnet

    -- Network Ranges
    server_network CIDR,  -- e.g., 10.8.0.0/24
    server_network_ipv6 CIDR,
    push_routes TEXT[],  -- Routes pushed to clients
    push_dns TEXT[],  -- DNS servers pushed to clients

    -- PKI Configuration
    ca_cert_path VARCHAR(512),
    server_cert_path VARCHAR(512),
    server_key_path VARCHAR(512),
    server_key_encrypted TEXT,  -- Encrypted private key for storage
    dh_params_path VARCHAR(512),
    tls_auth_key_path VARCHAR(512),
    tls_crypt_key_path VARCHAR(512),
    crl_path VARCHAR(512),  -- Certificate Revocation List

    -- Authentication
    auth_type VARCHAR(50) NOT NULL DEFAULT 'certificate',  -- certificate, password, both
    auth_user_pass_verify VARCHAR(512),  -- External auth script

    -- Security Options
    cipher VARCHAR(50) DEFAULT 'AES-256-GCM',
    auth_digest VARCHAR(50) DEFAULT 'SHA256',
    tls_version_min VARCHAR(10) DEFAULT '1.2',

    -- Connection Options
    keepalive_interval INTEGER DEFAULT 10,
    keepalive_timeout INTEGER DEFAULT 120,
    max_clients INTEGER DEFAULT 100,
    duplicate_cn BOOLEAN DEFAULT false,

    -- Logging
    log_file VARCHAR(512),
    log_verbosity INTEGER DEFAULT 3,
    status_file VARCHAR(512),
    status_interval INTEGER DEFAULT 30,

    -- Management Interface
    management_address VARCHAR(255) DEFAULT '127.0.0.1',
    management_port INTEGER,
    management_password_encrypted TEXT,

    -- Scripts
    client_connect_script VARCHAR(512),
    client_disconnect_script VARCHAR(512),
    up_script VARCHAR(512),
    down_script VARCHAR(512),

    -- Status
    config_file_path VARCHAR(512),
    status VARCHAR(50) DEFAULT 'inactive',
    process_id INTEGER,
    autostart BOOLEAN DEFAULT false,
    systemd_enabled BOOLEAN DEFAULT false,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(agent_id, interface_name)
);

-- OpenVPN Clients (equivalent to wireguard_peers)
CREATE TABLE openvpn_clients (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES openvpn_interfaces(id) ON DELETE CASCADE,

    -- Client Identity
    client_name VARCHAR(255) NOT NULL,  -- Common Name from certificate
    client_type VARCHAR(50) DEFAULT 'client',  -- client, server, p2p
    user_id VARCHAR(255),  -- Assigned user

    -- Certificate Info
    certificate_cn VARCHAR(255),  -- Certificate Common Name
    certificate_serial VARCHAR(255),
    certificate_fingerprint VARCHAR(255),
    certificate_expires_at TIMESTAMP WITH TIME ZONE,
    certificate_revoked BOOLEAN DEFAULT false,
    certificate_path VARCHAR(512),
    private_key_encrypted TEXT,

    -- Network Assignment
    assigned_ip INET,
    assigned_ip_ipv6 INET,
    push_routes TEXT[],  -- Client-specific routes
    iroute TEXT[],  -- Routes the client provides

    -- Client Config Directory (ccd) options
    ccd_config TEXT,  -- Full ccd file content

    -- Connection State
    connected_since TIMESTAMP WITH TIME ZONE,
    real_address VARCHAR(255),  -- Client's real IP:port
    virtual_address INET,  -- Assigned VPN IP
    bytes_received BIGINT DEFAULT 0,
    bytes_sent BIGINT DEFAULT 0,
    is_connected BOOLEAN DEFAULT false,
    last_ref TIMESTAMP WITH TIME ZONE,

    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(interface_id, client_name)
);

-- Certificate Authority Management
CREATE TABLE openvpn_certificate_authorities (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,

    -- CA Certificate
    ca_cert TEXT NOT NULL,
    ca_key_encrypted TEXT NOT NULL,
    ca_serial INTEGER DEFAULT 1,

    -- CA Configuration
    key_size INTEGER DEFAULT 4096,
    digest VARCHAR(50) DEFAULT 'sha256',
    days_valid INTEGER DEFAULT 3650,  -- 10 years

    -- CRL
    crl TEXT,
    crl_updated_at TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(agent_id, name)
);

-- Indexes
CREATE INDEX idx_openvpn_interfaces_agent ON openvpn_interfaces(agent_id);
CREATE INDEX idx_openvpn_interfaces_status ON openvpn_interfaces(status);
CREATE INDEX idx_openvpn_clients_interface ON openvpn_clients(interface_id);
CREATE INDEX idx_openvpn_clients_connected ON openvpn_clients(is_connected);
CREATE INDEX idx_openvpn_clients_user ON openvpn_clients(user_id);
```

### 4.2 Shared Tables Updates

```sql
-- Add protocol column to existing tables
ALTER TABLE peer_traffic_metrics ADD COLUMN IF NOT EXISTS vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
ALTER TABLE peer_traffic_metrics_1min ADD COLUMN IF NOT EXISTS vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
ALTER TABLE peer_traffic_metrics_hourly ADD COLUMN IF NOT EXISTS vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
ALTER TABLE peer_traffic_metrics_daily ADD COLUMN IF NOT EXISTS vpn_protocol VARCHAR(20) DEFAULT 'wireguard';

-- Update vpn_peers to support both protocols
ALTER TABLE vpn_peers ADD COLUMN IF NOT EXISTS vpn_protocol VARCHAR(20) DEFAULT 'wireguard';
ALTER TABLE vpn_peers ADD COLUMN IF NOT EXISTS openvpn_client_id INTEGER REFERENCES openvpn_clients(id);
```

---

## 5. Gateway Implementation

### 5.1 New Files Structure

```
cmd/gateway/
├── openvpn_types.go                    # Data models
├── openvpn_keygen_api.go               # Certificate generation
├── openvpn_interfaces_api.go           # Interface CRUD
├── openvpn_interfaces_control.go       # Start/stop/restart
├── openvpn_clients_api.go              # Client management
├── openvpn_integration.go              # Config generation
├── openvpn_api_routes.go               # Route registration
├── openvpn_analytics_repository.go     # Analytics queries
├── openvpn_pki_management.go           # PKI/CA operations
├── websocket_openvpn_handlers.go       # WebSocket handlers
└── openvpn_management_client.go        # Management interface client
```

### 5.2 API Endpoints

#### Certificate/Key Management

```
POST   /api/v1/openvpn/ca/create              # Create new CA
GET    /api/v1/openvpn/ca/{ca_id}             # Get CA details
POST   /api/v1/openvpn/ca/{ca_id}/generate-cert   # Generate client certificate
POST   /api/v1/openvpn/ca/{ca_id}/revoke-cert     # Revoke certificate
GET    /api/v1/openvpn/ca/{ca_id}/crl         # Get CRL
POST   /api/v1/openvpn/generate-dh            # Generate DH params
POST   /api/v1/openvpn/generate-tls-auth      # Generate TLS-Auth key
```

#### Interface Management

```
GET    /api/v1/openvpn/interfaces             # List all OpenVPN interfaces
GET    /api/v1/openvpn/interfaces/{id}        # Get single interface
POST   /api/v1/openvpn/interfaces             # Create interface
PUT    /api/v1/openvpn/interfaces/{id}        # Update interface
DELETE /api/v1/openvpn/interfaces/{id}        # Delete interface
POST   /api/v1/openvpn/interfaces/{id}/start      # Start interface
POST   /api/v1/openvpn/interfaces/{id}/stop       # Stop interface
POST   /api/v1/openvpn/interfaces/{id}/restart    # Restart interface
POST   /api/v1/openvpn/interfaces/{id}/reload     # Reload config
GET    /api/v1/openvpn/interfaces/{id}/status     # Get live status
```

#### Client Management

```
GET    /api/v1/openvpn/interfaces/{id}/clients           # List clients
POST   /api/v1/openvpn/interfaces/{id}/clients           # Add client
GET    /api/v1/openvpn/interfaces/{id}/clients/{client_id}   # Get client
PUT    /api/v1/openvpn/interfaces/{id}/clients/{client_id}   # Update client
DELETE /api/v1/openvpn/interfaces/{id}/clients/{client_id}   # Remove/revoke
POST   /api/v1/openvpn/interfaces/{id}/clients/{client_id}/regenerate  # Regenerate cert
```

#### Client Configuration

```
GET    /api/v1/openvpn/users/{user_id}/config           # Generate .ovpn
GET    /api/v1/openvpn/users/{user_id}/config/download  # Download .ovpn
GET    /api/v1/openvpn/clients/{client_id}/config       # Generate client config
```

#### Hooks (for scripts)

```
POST   /api/v1/openvpn/hooks/connect          # Client connect callback
POST   /api/v1/openvpn/hooks/disconnect       # Client disconnect callback
POST   /api/v1/openvpn/hooks/auth             # External auth callback
```

### 5.3 Type Definitions

```go
// openvpn_types.go

type OpenVPNInterfaceResponse struct {
    ID               int                      `json:"id"`
    AgentID          string                   `json:"agent_id"`
    InterfaceName    string                   `json:"interface_name"`
    InterfaceType    string                   `json:"interface_type"`
    InterfaceRole    string                   `json:"interface_role"`
    InterfaceMode    string                   `json:"interface_mode"`

    // Network
    ListenAddress    string                   `json:"listen_address"`
    ListenPort       int                      `json:"listen_port"`
    Protocol         string                   `json:"protocol"`
    DeviceType       string                   `json:"device_type"`
    Topology         string                   `json:"topology"`
    ServerNetwork    string                   `json:"server_network"`
    PushRoutes       []string                 `json:"push_routes"`
    PushDNS          []string                 `json:"push_dns"`

    // Security
    AuthType         string                   `json:"auth_type"`
    Cipher           string                   `json:"cipher"`
    TLSVersionMin    string                   `json:"tls_version_min"`

    // Connection
    KeepaliveInterval int                     `json:"keepalive_interval"`
    KeepaliveTimeout  int                     `json:"keepalive_timeout"`
    MaxClients        int                     `json:"max_clients"`

    // Status
    Status           string                   `json:"status"`
    ProcessID        *int                     `json:"process_id"`
    ClientCount      int                      `json:"client_count"`
    ConnectedClients int                      `json:"connected_clients"`
    Autostart        bool                     `json:"autostart"`
    SystemdEnabled   bool                     `json:"systemd_enabled"`

    // Statistics
    Statistics       *InterfaceStatistics    `json:"statistics,omitempty"`
    Clients          []OpenVPNClientResponse `json:"clients,omitempty"`

    CreatedAt        time.Time               `json:"created_at"`
    UpdatedAt        time.Time               `json:"updated_at"`
}

type OpenVPNClientResponse struct {
    ID                  int        `json:"id"`
    ClientName          string     `json:"client_name"`
    ClientType          string     `json:"client_type"`
    UserID              *string    `json:"user_id,omitempty"`

    // Certificate
    CertificateCN       string     `json:"certificate_cn"`
    CertificateSerial   string     `json:"certificate_serial"`
    CertificateExpires  *time.Time `json:"certificate_expires,omitempty"`
    CertificateRevoked  bool       `json:"certificate_revoked"`

    // Network
    AssignedIP          *string    `json:"assigned_ip,omitempty"`
    PushRoutes          []string   `json:"push_routes,omitempty"`

    // Connection State
    IsConnected         bool       `json:"is_connected"`
    ConnectedSince      *time.Time `json:"connected_since,omitempty"`
    RealAddress         *string    `json:"real_address,omitempty"`
    VirtualAddress      *string    `json:"virtual_address,omitempty"`
    BytesReceived       int64      `json:"bytes_received"`
    BytesSent           int64      `json:"bytes_sent"`

    CreatedAt           time.Time  `json:"created_at"`
    UpdatedAt           time.Time  `json:"updated_at"`
}

type OpenVPNInterfaceCreateRequest struct {
    AgentID          string   `json:"agent_id" validate:"required"`
    InterfaceName    string   `json:"interface_name" validate:"required"`
    InterfaceType    string   `json:"interface_type"`
    InterfaceRole    string   `json:"interface_role"`

    // Network
    ListenAddress    string   `json:"listen_address"`
    ListenPort       int      `json:"listen_port" validate:"required,min=1,max=65535"`
    Protocol         string   `json:"protocol"`
    DeviceType       string   `json:"device_type"`
    Topology         string   `json:"topology"`
    ServerNetwork    string   `json:"server_network" validate:"required,cidr"`
    PushRoutes       []string `json:"push_routes"`
    PushDNS          []string `json:"push_dns"`

    // PKI
    CAName           string   `json:"ca_name"`  // Reference existing CA or create new

    // Security
    AuthType         string   `json:"auth_type"`
    Cipher           string   `json:"cipher"`

    // Connection
    MaxClients       int      `json:"max_clients"`
    Autostart        bool     `json:"autostart"`
}

type OpenVPNClientCreateRequest struct {
    ClientName       string   `json:"client_name" validate:"required"`
    UserID           *string  `json:"user_id,omitempty"`
    AssignedIP       *string  `json:"assigned_ip,omitempty"`
    PushRoutes       []string `json:"push_routes,omitempty"`
    IRoutes          []string `json:"iroutes,omitempty"`
}
```

---

## 6. Agent Implementation

### 6.1 New Files Structure

```
cmd/agent/
├── websocket_agent_openvpn.go              # Main OpenVPN handlers
├── websocket_agent_openvpn_client.go       # Client management
├── openvpn_config_generator.go             # Config file generation
├── openvpn_management_client.go            # Management interface
├── openvpn_process_monitor.go              # Process monitoring
├── openvpn_log_monitor.go                  # Log file monitoring
├── infrastructure/
│   └── openvpn/
│       ├── monitor_types.go                # Type definitions
│       ├── monitor_metrics.go              # Metrics collection
│       └── pki_utils.go                    # PKI helper functions
```

### 6.2 WebSocket Commands

| Command | Function | Description |
|---------|----------|-------------|
| `openvpn_create_interface` | createOpenVPNInterface | Create server config |
| `openvpn_update_interface` | updateOpenVPNInterface | Update config & restart |
| `openvpn_delete_interface` | deleteOpenVPNInterface | Stop & remove |
| `openvpn_start_interface` | startOpenVPNInterface | Start daemon |
| `openvpn_stop_interface` | stopOpenVPNInterface | Stop daemon |
| `openvpn_restart_interface` | restartOpenVPNInterface | Restart daemon |
| `openvpn_reload_interface` | reloadOpenVPNInterface | Send SIGHUP |
| `openvpn_add_client` | addOpenVPNClient | Generate cert & ccd |
| `openvpn_remove_client` | removeOpenVPNClient | Revoke cert |
| `openvpn_update_client` | updateOpenVPNClient | Update ccd config |
| `openvpn_disconnect_client` | disconnectOpenVPNClient | Kill client session |
| `openvpn_get_status` | getOpenVPNStatus | Query management interface |
| `openvpn_generate_ca` | generateOpenVPNCA | Create new CA |
| `openvpn_generate_cert` | generateOpenVPNCert | Create client cert |
| `openvpn_revoke_cert` | revokeOpenVPNCert | Revoke & update CRL |

### 6.3 System Commands

```go
// Server Management
exec.Command("systemctl", "start", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "stop", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "restart", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "reload", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "enable", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "disable", "openvpn-server@"+interfaceName)
exec.Command("systemctl", "status", "openvpn-server@"+interfaceName)

// Client Mode (for overlay)
exec.Command("systemctl", "start", "openvpn-client@"+interfaceName)
exec.Command("systemctl", "stop", "openvpn-client@"+interfaceName)

// PKI (Easy-RSA)
exec.Command("./easyrsa", "init-pki")
exec.Command("./easyrsa", "build-ca", "nopass")
exec.Command("./easyrsa", "build-server-full", serverName, "nopass")
exec.Command("./easyrsa", "build-client-full", clientName, "nopass")
exec.Command("./easyrsa", "gen-dh")
exec.Command("./easyrsa", "revoke", clientName)
exec.Command("./easyrsa", "gen-crl")

// Alternative: OpenSSL direct
exec.Command("openssl", "genrsa", "-out", "ca.key", "4096")
exec.Command("openssl", "req", "-x509", "-new", "-nodes", "-key", "ca.key",
    "-sha256", "-days", "3650", "-out", "ca.crt", "-subj", "/CN=Privycs CA")
exec.Command("openssl", "genrsa", "-out", "server.key", "4096")
exec.Command("openssl", "req", "-new", "-key", "server.key", "-out", "server.csr",
    "-subj", "/CN="+serverName)
exec.Command("openssl", "x509", "-req", "-in", "server.csr", "-CA", "ca.crt",
    "-CAkey", "ca.key", "-CAcreateserial", "-out", "server.crt", "-days", "365")
exec.Command("openssl", "dhparam", "-out", "dh.pem", "2048")
exec.Command("openvpn", "--genkey", "secret", "ta.key")

// Management Interface
// Connect via TCP socket to localhost:management_port
// Commands: status, kill, version, log, etc.
```

### 6.4 Management Interface Client

```go
type OpenVPNManagementClient struct {
    address  string
    port     int
    password string
    conn     net.Conn
}

func (c *OpenVPNManagementClient) Connect() error
func (c *OpenVPNManagementClient) Close() error
func (c *OpenVPNManagementClient) SendCommand(cmd string) (string, error)
func (c *OpenVPNManagementClient) GetStatus() (*OpenVPNStatus, error)
func (c *OpenVPNManagementClient) KillClient(cn string) error
func (c *OpenVPNManagementClient) GetLoadStats() (*LoadStats, error)
func (c *OpenVPNManagementClient) GetVersion() (string, error)

// Management commands:
// - status 2       # Get client list with stats
// - kill <cn>      # Disconnect client by Common Name
// - kill <ip:port> # Disconnect client by real address
// - load-stats     # Get bandwidth/connection stats
// - version        # Get OpenVPN version
// - log on         # Enable real-time log
// - state          # Get connection state
```

### 6.5 Metrics Collection

```go
// From management interface "status 2" command:
type OpenVPNClientStatus struct {
    CommonName      string
    RealAddress     string    // Client's real IP:port
    VirtualAddress  string    // Assigned VPN IP
    BytesReceived   int64
    BytesSent       int64
    ConnectedSince  time.Time
    Username        string    // If auth enabled
    ClientID        int
    PeerID          int
}

// From status file (alternative):
// /var/run/openvpn/{interface}.status
// Format: OpenVPN Status file with client list

// Collect metrics periodically (30s interval)
func (m *OpenVPNMonitor) collectMetrics() {
    status, _ := m.mgmtClient.GetStatus()
    for _, client := range status.Clients {
        m.sendPeerTrafficMetrics(client)
    }
}
```

### 6.6 Log Monitoring

```go
// Monitor /var/log/openvpn/{interface}.log
// Or journalctl -u openvpn-server@{interface}

type OpenVPNLogMonitor struct {
    logFile  string
    tailCmd  *exec.Cmd
    agent    *WebSocketAgent
}

// Log patterns to detect:
// - Client connected: "peer_id=N, real_address=IP:PORT, common_name=CN"
// - Client disconnected: "SIGTERM[soft,remote-exit]"
// - Auth failure: "AUTH-FAILURE"
// - Certificate error: "VERIFY ERROR"
// - TLS handshake: "TLS: Initial packet"
// - Session established: "Initialization Sequence Completed"
```

---

## 7. Configuration Templates

### 7.1 Server Configuration Template

```ini
# /etc/openvpn/server/{interface_name}.conf

# Network
port {{.ListenPort}}
proto {{.Protocol}}
dev {{.DeviceType}}
{{if eq .DeviceType "tun"}}
topology {{.Topology}}
{{end}}

# Server mode
server {{.ServerNetwork}} {{.ServerNetmask}}
{{if .ServerNetworkIPv6}}
server-ipv6 {{.ServerNetworkIPv6}}
{{end}}

# PKI
ca {{.CAPath}}
cert {{.CertPath}}
key {{.KeyPath}}
dh {{.DHPath}}
{{if .TLSAuthPath}}
tls-auth {{.TLSAuthPath}} 0
{{end}}
{{if .TLSCryptPath}}
tls-crypt {{.TLSCryptPath}}
{{end}}
{{if .CRLPath}}
crl-verify {{.CRLPath}}
{{end}}

# Security
cipher {{.Cipher}}
auth {{.AuthDigest}}
tls-version-min {{.TLSVersionMin}}
{{if not .DuplicateCN}}
# Disallow duplicate Common Names
{{end}}

# Connection
keepalive {{.KeepaliveInterval}} {{.KeepaliveTimeout}}
max-clients {{.MaxClients}}
persist-key
persist-tun

# Push settings to clients
{{range .PushRoutes}}
push "route {{.}}"
{{end}}
{{range .PushDNS}}
push "dhcp-option DNS {{.}}"
{{end}}

# Client config directory
client-config-dir {{.CCDPath}}

# Logging
status {{.StatusFile}} {{.StatusInterval}}
log-append {{.LogFile}}
verb {{.Verbosity}}

# Management interface
management {{.ManagementAddress}} {{.ManagementPort}} {{.ManagementPasswordFile}}

# Scripts
{{if .ClientConnectScript}}
client-connect {{.ClientConnectScript}}
{{end}}
{{if .ClientDisconnectScript}}
client-disconnect {{.ClientDisconnectScript}}
{{end}}

# User/group (drop privileges)
user nobody
group nogroup
```

### 7.2 Client Configuration Template

```ini
# client.ovpn

client
dev tun
proto {{.Protocol}}
remote {{.ServerAddress}} {{.ServerPort}}
resolv-retry infinite
nobind
persist-key
persist-tun

# PKI (embedded or paths)
{{if .EmbedCerts}}
<ca>
{{.CACert}}
</ca>
<cert>
{{.ClientCert}}
</cert>
<key>
{{.ClientKey}}
</key>
{{if .TLSAuthKey}}
key-direction 1
<tls-auth>
{{.TLSAuthKey}}
</tls-auth>
{{end}}
{{else}}
ca ca.crt
cert {{.ClientName}}.crt
key {{.ClientName}}.key
{{if .TLSAuthPath}}
tls-auth ta.key 1
{{end}}
{{end}}

# Security
cipher {{.Cipher}}
auth {{.AuthDigest}}
remote-cert-tls server

# Logging
verb 3
mute 20
```

### 7.3 Client Config Directory (ccd) Template

```
# /etc/openvpn/server/{interface}/ccd/{client_name}

{{if .AssignedIP}}
ifconfig-push {{.AssignedIP}} {{.AssignedNetmask}}
{{end}}

{{range .IRoutes}}
iroute {{.}}
{{end}}

{{range .PushRoutes}}
push "route {{.}}"
{{end}}
```

---

## 8. Implementation Phases

### Phase 1: Core Infrastructure (Week 1-2)

1. **Database Schema**
   - Create openvpn_interfaces table
   - Create openvpn_clients table
   - Create openvpn_certificate_authorities table
   - Update shared tables with vpn_protocol column

2. **PKI Management**
   - CA creation and management
   - Server certificate generation
   - Client certificate generation
   - Certificate revocation and CRL

3. **Basic Types and Models**
   - OpenVPN interface types
   - OpenVPN client types
   - Request/Response structures

### Phase 2: Gateway API (Week 2-3)

1. **Interface API**
   - CRUD operations for interfaces
   - Start/stop/restart control
   - Status monitoring

2. **Client API**
   - CRUD operations for clients
   - Certificate management
   - Config generation

3. **PKI API**
   - CA management endpoints
   - Certificate generation endpoints
   - Revocation endpoints

### Phase 3: Agent Implementation (Week 3-4)

1. **Interface Management**
   - Config generation
   - Systemd service control
   - Status monitoring

2. **Client Management**
   - Certificate generation
   - CCD file management
   - Client disconnection

3. **Metrics Collection**
   - Management interface client
   - Status file parsing
   - Log monitoring

### Phase 4: Integration (Week 4-5)

1. **WebSocket Integration**
   - Command handlers
   - Event broadcasting
   - State synchronization

2. **Analytics Integration**
   - Metrics storage
   - Aggregation functions
   - Analytics API

3. **Frontend Integration**
   - Interface management UI
   - Client management UI
   - Certificate management UI

### Phase 5: Testing & Documentation (Week 5-6)

1. **Testing**
   - Unit tests
   - Integration tests
   - E2E tests

2. **Documentation**
   - API documentation
   - User guide
   - Operations guide

---

## 9. Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| PKI complexity | High | Use Easy-RSA templates, provide wizard UI |
| Certificate expiry | Medium | Implement expiry monitoring and alerts |
| Hot reload limitations | Medium | Document restart requirements |
| Namespace support | Low | Use same ip netns approach as WireGuard |
| Performance overhead | Medium | TUN vs TAP selection, cipher optimization |

---

## 10. Success Criteria

1. **Feature Parity**: All WireGuard features available for OpenVPN
2. **API Consistency**: Similar API structure for both protocols
3. **UI Integration**: Seamless switching between protocols
4. **Metrics Parity**: Same analytics/monitoring capabilities
5. **Performance**: Sub-second client addition (excluding cert generation)
6. **Security**: A+ grade on security audits
7. **Documentation**: Complete API and user documentation

---

## 11. Appendix: Command Reference

### Easy-RSA Commands

```bash
# Initialize PKI
cd /etc/openvpn/easy-rsa
./easyrsa init-pki

# Build CA (non-interactive)
./easyrsa --batch build-ca nopass

# Generate server cert
./easyrsa --batch build-server-full server nopass

# Generate client cert
./easyrsa --batch build-client-full client1 nopass

# Generate DH params
./easyrsa gen-dh

# Revoke certificate
./easyrsa --batch revoke client1
./easyrsa gen-crl

# Show cert info
./easyrsa show-cert client1
```

### OpenVPN Management Commands

```
>status 2
>kill client1
>kill 192.168.1.100:12345
>load-stats
>version
>signal SIGHUP
>log on
>state
>bytecount 5
>hold release
```

### Systemd Commands

```bash
# Server mode
systemctl start openvpn-server@myserver
systemctl stop openvpn-server@myserver
systemctl restart openvpn-server@myserver
systemctl reload openvpn-server@myserver
systemctl enable openvpn-server@myserver
systemctl status openvpn-server@myserver

# Client mode
systemctl start openvpn-client@myclient
systemctl stop openvpn-client@myclient
```
