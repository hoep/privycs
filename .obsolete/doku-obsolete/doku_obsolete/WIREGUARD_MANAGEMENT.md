# WireGuard VPN Management

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Feature
**Compliance:** Enterprise-Grade VPN Management

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Interface Management](#interface-management)
4. [Peer Management](#peer-management)
5. [Configuration Generation](#configuration-generation)
6. [System Integration](#system-integration)
7. [Traffic Statistics](#traffic-statistics)
8. [File Locations](#file-locations)
9. [API Reference](#api-reference)
10. [Database Schema](#database-schema)
11. [WebSocket Communication](#websocket-communication)
12. [Security Considerations](#security-considerations)
13. [Monitoring and Metrics](#monitoring-and-metrics)
14. [Troubleshooting](#troubleshooting)

---

## Overview

The Privycs 2.0 WireGuard Management system provides centralized control and monitoring of WireGuard VPN interfaces across distributed agents. The system combines a central Gateway service with distributed Agent services to enable enterprise-grade VPN management with real-time monitoring, encrypted key management, and comprehensive traffic analytics.

### Key Features

- Centralized interface and peer management
- Real-time connection monitoring via WebSocket
- Encrypted private key storage and transmission
- Automatic configuration file generation
- systemd service integration
- Traffic statistics and health monitoring
- Multi-agent orchestration
- Audit logging and compliance tracking

### Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [API Reference](API_REFERENCE.md) - Complete API endpoints
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Full-tunnel, Site-to-Site, Overlay
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Real-time communication

---

## Architecture

### System Components

```
┌─────────────────────────────────────────────────────────────┐
│                    Frontend (Vue 3)                          │
│  - Interface Management UI                                   │
│  - Peer Configuration Forms                                  │
│  - Real-time Status Dashboard                                │
│  - Traffic Analytics Visualization                           │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ HTTP REST API + WebSocket
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                Gateway Service (Go)                          │
│  - Interface CRUD API                                        │
│  - Peer Management API                                       │
│  - WebSocket Hub for Real-time Updates                       │
│  - PostgreSQL Database for State                             │
│  - Encrypted Key Storage                                     │
└─────────────────────────────────────────────────────────────┘
                            │
                            │ WebSocket Communication
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
        ▼                   ▼                   ▼
┌──────────────┐    ┌──────────────┐    ┌──────────────┐
│  Agent 1     │    │  Agent 2     │    │  Agent N     │
│              │    │              │    │              │
│ WireGuard    │    │ WireGuard    │    │ WireGuard    │
│ Monitor      │    │ Monitor      │    │ Monitor      │
│              │    │              │    │              │
│ wg-quick     │    │ wg-quick     │    │ wg-quick     │
│ systemd      │    │ systemd      │    │ systemd      │
│              │    │              │    │              │
│ iptables     │    │ iptables     │    │ iptables     │
└──────────────┘    └──────────────┘    └──────────────┘
```

### Data Flow

**Interface Creation:**
```
1. User submits interface configuration via Frontend
2. Gateway validates and stores in PostgreSQL
3. Gateway sends interface_create command via WebSocket to Agent
4. Agent generates keys, creates .conf file
5. Agent starts interface via wg-quick
6. Agent reports interface status back to Gateway
7. Gateway updates database and notifies Frontend
```

**Metrics Collection:**
```
1. Agent monitors WireGuard interfaces every 10 seconds
2. Agent parses wg show output for peer statistics
3. Agent sends metrics via WebSocket to Gateway
4. Gateway stores metrics in PostgreSQL (TimescaleDB)
5. Gateway forwards to Frontend via WebSocket
6. Frontend updates dashboard in real-time
```

---

## Interface Management

### Interface Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| interface_name | String | Yes | Unique interface name (e.g., wg0, wgRouter1) |
| interface_type | Enum | Yes | full_tunnel, site_to_site, overlay |
| agent_id | String | Yes | Agent UUID hosting this interface |
| listen_port | Integer | No | UDP port (default: auto-assign) |
| private_key_encrypted | String | Auto | AES-256-GCM encrypted private key |
| public_key | String | Auto | Curve25519 public key |
| address | Array | Yes | Interface IP addresses (CIDR notation) |
| dns | Array | No | DNS servers for clients |
| mtu | Integer | No | Interface MTU (default: 1420) |
| table | Integer | No | Routing table ID (default: auto) |
| pre_up | String | No | Command executed before interface up |
| post_up | String | No | Command executed after interface up |
| pre_down | String | No | Command executed before interface down |
| post_down | String | No | Command executed after interface down |
| status | Enum | Auto | inactive, starting, active, stopping, error |

### Interface Types

#### 1. Full-Tunnel VPN
```yaml
Type: full_tunnel
Purpose: Route all client traffic through VPN
Configuration:
  AllowedIPs: 0.0.0.0/0, ::/0
  DNS: Custom DNS servers
  PostUp: iptables MASQUERADE rules
  PostDown: iptables cleanup
Use Cases:
  - Remote worker VPN access
  - Privacy and anonymity
  - Bypass geo-restrictions
```

#### 2. Site-to-Site VPN
```yaml
Type: site_to_site
Purpose: Connect office networks
Configuration:
  AllowedIPs: Specific network CIDRs
  PersistentKeepalive: 25 seconds
  PostUp: Routing configuration
Use Cases:
  - Branch office connectivity
  - Datacenter interconnection
  - Hybrid cloud networking
```

#### 3. Overlay Network
```yaml
Type: overlay
Purpose: Mesh networking between agents
Configuration:
  AllowedIPs: Overlay network CIDR
  Multiple peers (mesh topology)
  Dynamic routing integration
Use Cases:
  - Service mesh
  - Container networking
  - Distributed application connectivity
```

### Interface Operations

#### Create Interface

**Frontend:** `/servers/add` (InterfaceDetail.vue)
**Backend:** `POST /api/v1/wireguard/interfaces`

```json
{
  "interface_name": "wg0",
  "interface_type": "full_tunnel",
  "agent_id": "agent-uuid-123",
  "address": ["10.8.0.1/24"],
  "listen_port": 51820,
  "dns": ["1.1.1.1", "1.0.0.1"],
  "post_up": "iptables -A FORWARD -i wg0 -j ACCEPT; iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
  "post_down": "iptables -D FORWARD -i wg0 -j ACCEPT; iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE"
}
```

**Response:**
```json
{
  "id": "ifc-uuid-456",
  "interface_name": "wg0",
  "public_key": "generated-base64-public-key",
  "status": "active",
  "created_at": "2025-10-23T10:30:00Z"
}
```

#### Read Interface

**Frontend:** `/servers/{agentId}/interfaces/{interfaceId}` (InterfaceDetail.vue)
**Backend:** `GET /api/v1/wireguard/interfaces/{id}`

**Response:**
```json
{
  "id": "ifc-uuid-456",
  "agent_id": "agent-uuid-123",
  "interface_name": "wg0",
  "interface_type": "full_tunnel",
  "public_key": "generated-base64-public-key",
  "address": ["10.8.0.1/24"],
  "listen_port": 51820,
  "dns": ["1.1.1.1", "1.0.0.1"],
  "status": "active",
  "peer_count": 5,
  "rx_bytes": 1048576000,
  "tx_bytes": 524288000,
  "last_handshake": "2025-10-23T10:28:45Z",
  "created_at": "2025-10-23T10:00:00Z",
  "updated_at": "2025-10-23T10:30:00Z"
}
```

#### Update Interface

**Frontend:** Edit interface form (InterfaceDetail.vue)
**Backend:** `PUT /api/v1/wireguard/interfaces/{id}`

```json
{
  "dns": ["8.8.8.8", "8.8.4.4"],
  "mtu": 1380
}
```

**Response:**
```json
{
  "success": true,
  "message": "Interface updated successfully",
  "restart_required": true
}
```

#### Delete Interface

**Frontend:** Delete button with confirmation (InterfaceDetail.vue)
**Backend:** `DELETE /api/v1/wireguard/interfaces/{id}`

**Response:**
```json
{
  "success": true,
  "message": "Interface deleted successfully"
}
```

### Interface Control Operations

#### Start Interface

**Frontend:** Start button (InterfaceDetail.vue)
**Backend:** `POST /api/v1/wireguard/interfaces/{id}/start`

**Process:**
1. Gateway sends start command to Agent via WebSocket
2. Agent executes: `sudo wg-quick up {interface_name}`
3. Agent verifies interface is active: `ip link show {interface_name}`
4. Agent reports status back to Gateway
5. Database status updated to "active"

**Response:**
```json
{
  "success": true,
  "message": "Interface start command sent successfully",
  "request_id": "cmd-1729680000000000000"
}
```

#### Stop Interface

**Frontend:** Stop button (InterfaceDetail.vue)
**Backend:** `POST /api/v1/wireguard/interfaces/{id}/stop`

**Process:**
1. Gateway sends stop command to Agent via WebSocket
2. Agent executes: `sudo wg-quick down {interface_name}`
3. Agent verifies interface is removed
4. Agent reports status back to Gateway
5. Database status updated to "inactive"

**Response:**
```json
{
  "success": true,
  "message": "Interface stop command sent successfully",
  "request_id": "cmd-1729680000000000001"
}
```

#### Restart Interface

**Frontend:** Restart button (InterfaceDetail.vue)
**Backend:** `POST /api/v1/wireguard/interfaces/{id}/restart`

**Process:**
1. Stop interface (wg-quick down)
2. Wait 2 seconds
3. Start interface (wg-quick up)
4. Verify active status
5. Report completion

**Response:**
```json
{
  "success": true,
  "message": "Interface restart command sent successfully",
  "request_id": "cmd-1729680000000000002"
}
```

---

## Peer Management

### Peer Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| peer_name | String | Yes | Human-readable peer identifier |
| interface_id | UUID | Yes | Parent interface UUID |
| public_key | String | Yes | Curve25519 public key (Base64) |
| preshared_key_encrypted | String | No | AES-256-GCM encrypted PSK |
| endpoint | String | No | peer_ip:port (for incoming peers) |
| allowed_ips | Array | Yes | IP ranges this peer can send/receive |
| persistent_keepalive | Integer | No | Keepalive interval in seconds (0-65535) |
| peer_type | Enum | Yes | client, site, mesh |
| rx_bytes | Integer | Auto | Bytes received from peer |
| tx_bytes | Integer | Auto | Bytes transmitted to peer |
| last_handshake | Timestamp | Auto | Last successful WireGuard handshake |
| is_connected | Boolean | Auto | Connection status (handshake < 3 min) |
| latency_ms | Float | Auto | Round-trip latency in milliseconds |

### Peer Types

#### 1. Client Peer
```yaml
Type: client
Purpose: Individual user connection
Configuration:
  AllowedIPs: Single IP (/32 for IPv4, /128 for IPv6)
  PersistentKeepalive: Not needed (client initiates)
  Endpoint: Not set on server (server is endpoint)
Example:
  Peer: "John's Laptop"
  AllowedIPs: ["10.8.0.2/32"]
  PublicKey: "client-generated-key"
```

#### 2. Site Peer
```yaml
Type: site
Purpose: Site-to-site VPN connection
Configuration:
  AllowedIPs: Remote network CIDR blocks
  PersistentKeepalive: 25 (keep NAT mappings alive)
  Endpoint: remote_gateway_ip:port
Example:
  Peer: "Berlin Office"
  AllowedIPs: ["192.168.60.0/24"]
  Endpoint: "203.0.113.10:51820"
  PersistentKeepalive: 25
```

#### 3. Mesh Peer
```yaml
Type: mesh
Purpose: Mesh network member
Configuration:
  AllowedIPs: Overlay network + peer's local networks
  PersistentKeepalive: 15-30 seconds
  Endpoint: peer_public_ip:port
Example:
  Peer: "Agent-Frankfurt"
  AllowedIPs: ["10.200.0.0/16", "192.168.70.0/24"]
  Endpoint: "198.51.100.20:51820"
  PersistentKeepalive: 20
```

### Peer Operations

#### Add Peer

**Frontend:** Add Peer modal (InterfaceDetail.vue)
**Backend:** `POST /api/v1/wireguard/peers`

```json
{
  "interface_id": "ifc-uuid-456",
  "peer_name": "John's Laptop",
  "public_key": "peer-public-key-base64",
  "allowed_ips": ["10.8.0.2/32"],
  "peer_type": "client"
}
```

**Response:**
```json
{
  "id": "peer-uuid-789",
  "peer_name": "John's Laptop",
  "public_key": "peer-public-key-base64",
  "allowed_ips": ["10.8.0.2/32"],
  "is_connected": false,
  "created_at": "2025-10-23T11:00:00Z"
}
```

#### Edit Peer

**Frontend:** Edit Peer modal (InterfaceDetail.vue)
**Backend:** `PUT /api/v1/wireguard/peers/{id}`

```json
{
  "peer_name": "John's Laptop (Updated)",
  "allowed_ips": ["10.8.0.2/32", "10.8.0.10/32"],
  "persistent_keepalive": 25
}
```

**Response:**
```json
{
  "success": true,
  "message": "Peer updated successfully",
  "restart_required": true
}
```

#### Delete Peer

**Frontend:** Delete button (InterfaceDetail.vue)
**Backend:** `DELETE /api/v1/wireguard/peers/{id}`

**Response:**
```json
{
  "success": true,
  "message": "Peer deleted successfully"
}
```

#### Get Peer Statistics

**Frontend:** Peer list with stats (InterfaceDetail.vue)
**Backend:** `GET /api/v1/wireguard/peers/{id}/stats`

**Response:**
```json
{
  "peer_id": "peer-uuid-789",
  "peer_name": "John's Laptop",
  "is_connected": true,
  "last_handshake": "2025-10-23T11:28:30Z",
  "rx_bytes": 104857600,
  "tx_bytes": 52428800,
  "latency_ms": 45.2,
  "connection_health": "excellent",
  "stats_history": [
    {
      "timestamp": "2025-10-23T11:25:00Z",
      "rx_bytes": 100000000,
      "tx_bytes": 50000000
    },
    {
      "timestamp": "2025-10-23T11:30:00Z",
      "rx_bytes": 104857600,
      "tx_bytes": 52428800
    }
  ]
}
```

---

## Configuration Generation

### WireGuard Configuration File Format

The system automatically generates standard WireGuard `.conf` files compatible with `wg-quick`.

#### Server Configuration Example

**File:** `/etc/wireguard/wg0.conf`

```ini
[Interface]
# Server interface: wg0
# Created: 2025-10-23 10:00:00
# Managed by Privycs Agent

Address = 10.8.0.1/24
ListenPort = 51820
PrivateKey = server-private-key-base64
MTU = 1420
DNS = 1.1.1.1, 1.0.0.1

# PostUp: Configure firewall and routing
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE
PostUp = sysctl -w net.ipv4.ip_forward=1

# PostDown: Cleanup firewall rules
PostDown = iptables -D FORWARD -i wg0 -j ACCEPT
PostDown = iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE

[Peer]
# Peer: John's Laptop
# Type: client
PublicKey = peer-1-public-key-base64
AllowedIPs = 10.8.0.2/32

[Peer]
# Peer: Berlin Office
# Type: site
PublicKey = peer-2-public-key-base64
PresharedKey = peer-2-psk-base64
Endpoint = 203.0.113.10:51820
AllowedIPs = 192.168.60.0/24
PersistentKeepalive = 25

[Peer]
# Peer: Jane's Phone
# Type: client
PublicKey = peer-3-public-key-base64
AllowedIPs = 10.8.0.3/32
```

#### Client Configuration Example

**Generated for download:** `john-laptop-wg0.conf`

```ini
[Interface]
# Client configuration for: John's Laptop
# Server: wg0 (10.8.0.1)
# Generated: 2025-10-23 11:00:00

Address = 10.8.0.2/32
PrivateKey = client-private-key-base64
DNS = 1.1.1.1, 1.0.0.1

[Peer]
# Server: wg0
PublicKey = server-public-key-base64
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

### Configuration Import/Export

#### Import Configuration

**Frontend:** Import button (InterfaceDetail.vue)
**Process:**
1. User uploads `.conf` file or pastes configuration
2. Frontend parses configuration:
   - Extracts [Interface] section attributes
   - Parses [Peer] sections
   - Validates CIDR notation, keys, ports
3. Pre-fills interface creation form
4. User reviews and submits
5. Gateway creates interface and peers

**Supported Import Formats:**
- Standard WireGuard .conf files
- wg-quick compatible configurations
- MultiWireGuard JSON format (future)

#### Export Configuration

**Frontend:** Export button (InterfaceDetail.vue)
**Options:**
- Export full server configuration
- Export individual client configuration
- Export as QR code (for mobile clients)

**Export Formats:**
- .conf file (standard WireGuard)
- QR code PNG (mobile app scan)
- JSON (programmatic access)

---

## System Integration

### systemd Service Integration

Each WireGuard interface is managed as a systemd service using `wg-quick@{interface}.service`.

#### Enable and Start Service

**Command executed by Agent:**
```bash
# Enable service to start on boot
sudo systemctl enable wg-quick@wg0

# Start service immediately
sudo systemctl start wg-quick@wg0

# Check status
sudo systemctl status wg-quick@wg0
```

**Status Response:**
```
● wg-quick@wg0.service - WireGuard via wg-quick(8) for wg0
     Loaded: loaded (/lib/systemd/system/wg-quick@.service; enabled)
     Active: active (exited) since Wed 2025-10-23 10:00:15 UTC; 2h 30min ago
       Docs: man:wg-quick(8)
             man:wg(8)
   Main PID: 12345 (code=exited, status=0/SUCCESS)
      Tasks: 0 (limit: 4915)
     Memory: 1.2M
        CPU: 45ms
     CGroup: /system.slice/system-wg\x2dquick.slice/wg-quick@wg0.service
```

#### Stop and Disable Service

**Command executed by Agent:**
```bash
# Stop service
sudo systemctl stop wg-quick@wg0

# Disable service (prevent auto-start on boot)
sudo systemctl disable wg-quick@wg0
```

### iptables Integration

WireGuard interfaces require firewall configuration for routing and NAT.

#### Firewall Rules for Full-Tunnel VPN

**PostUp Script:**
```bash
#!/bin/bash
# Enable IP forwarding
sysctl -w net.ipv4.ip_forward=1
sysctl -w net.ipv6.conf.all.forwarding=1

# Allow forwarding from WireGuard interface
iptables -A FORWARD -i wg0 -j ACCEPT
iptables -A FORWARD -o wg0 -j ACCEPT

# Masquerade outgoing traffic (NAT)
iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE

# Allow WireGuard UDP port
iptables -A INPUT -p udp --dport 51820 -j ACCEPT
```

**PostDown Script:**
```bash
#!/bin/bash
# Remove forwarding rules
iptables -D FORWARD -i wg0 -j ACCEPT
iptables -D FORWARD -o wg0 -j ACCEPT

# Remove NAT rule
iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE

# Remove port allow rule
iptables -D INPUT -p udp --dport 51820 -j ACCEPT
```

#### Firewall Rules for Site-to-Site VPN

**PostUp Script:**
```bash
#!/bin/bash
# Enable IP forwarding
sysctl -w net.ipv4.ip_forward=1

# Allow traffic between local network and VPN
iptables -A FORWARD -i eth0 -o wg0 -j ACCEPT
iptables -A FORWARD -i wg0 -o eth0 -j ACCEPT

# Allow specific networks through WireGuard
iptables -A FORWARD -i wg0 -d 192.168.60.0/24 -j ACCEPT
iptables -A FORWARD -s 192.168.60.0/24 -o wg0 -j ACCEPT

# Allow WireGuard UDP port
iptables -A INPUT -p udp --dport 51820 -j ACCEPT
```

### sysctl Kernel Parameters

**Required kernel parameters:**
```bash
# Enable IPv4 forwarding
net.ipv4.ip_forward = 1

# Enable IPv6 forwarding (if using IPv6)
net.ipv6.conf.all.forwarding = 1

# Increase UDP buffer sizes for WireGuard performance
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.ipv4.udp_rmem_min = 16384
net.ipv4.udp_wmem_min = 16384

# Disable source route verification (for complex routing)
net.ipv4.conf.all.rp_filter = 0
```

**Persistent configuration:**
File: `/etc/sysctl.d/99-wireguard.conf`

---

## Traffic Statistics

### Metrics Collection

**Agent-side monitoring:**
```go
// cmd/agent/infrastructure/wireguard/monitor.go
// Monitors WireGuard interfaces every 10 seconds

func (m *Monitor) CollectMetrics() {
    // Execute: wg show all dump
    // Parse output for each interface/peer
    // Calculate deltas and rates
    // Send to Gateway via WebSocket
}
```

**Metrics collected per peer:**
- Bytes received (cumulative)
- Bytes transmitted (cumulative)
- Last handshake timestamp
- Transfer rate (bytes/second)
- Packet count
- Connection health score

### Connection Health Scoring

**Health calculation:**
```
Connection Health = f(handshake_age, transfer_rate, latency)

Excellent:  handshake < 60s,  latency < 50ms,  active transfer
Good:       handshake < 180s, latency < 100ms, occasional transfer
Fair:       handshake < 300s, latency < 200ms, minimal transfer
Poor:       handshake > 300s or latency > 200ms
Disconnected: handshake > 180s and no transfer
```

### Traffic Analytics

**Available analytics:**
1. Total throughput (RX/TX bytes)
2. Transfer rates (MB/s, GB/hour)
3. Per-peer bandwidth usage
4. Peak usage times
5. Historical trends (7 days, 30 days, 90 days)
6. Top talkers (most active peers)
7. Geographic distribution (by peer endpoint)

**Frontend visualization:**
- Real-time line charts (transfer rate)
- Cumulative area charts (total data)
- Peer comparison bar charts
- Connection status pie charts
- Health score gauges

---

## File Locations

### Backend Files

**Gateway Service:**
```
cmd/gateway/
├── wireguard_sync_handler.go        # Legacy sync endpoint
├── interfaces_control.go            # Interface start/stop/restart
├── websocket_wireguard_sync.go      # Real-time sync via WebSocket
├── gateway_core.go                  # Main gateway logic
└── database_operations.go           # Database CRUD operations
```

**Agent Service:**
```
cmd/agent/
├── infrastructure/
│   └── wireguard/
│       ├── monitor.go               # WireGuard monitoring
│       ├── monitor_metrics.go       # Metrics collection
│       ├── monitor_parser.go        # wg show output parsing
│       ├── monitor_types.go         # Type definitions
│       ├── monitor_utils.go         # Utility functions
│       ├── gateway_sync.go          # Gateway sync logic
│       └── encryption.go            # Key encryption/decryption
├── websocket_agent.go               # WebSocket client
├── websocket_agent_wireguard.go     # WireGuard command handlers
└── config.go                        # Agent configuration
```

### Frontend Files

```
frontend/src/
├── views/
│   └── servers/
│       ├── InterfaceDetail.vue      # Interface detail view
│       ├── ServerDetail.vue         # Server/agent overview
│       └── AddServer.vue            # Add server wizard
├── services/
│   └── wireguardApi.ts              # WireGuard API client
├── components/
│   └── interfaces/
│       ├── PeerList.vue             # Peer listing component
│       ├── PeerModal.vue            # Add/edit peer modal
│       └── InterfaceStats.vue       # Statistics display
└── store/
    └── wireguard.ts                 # Pinia state management
```

### Configuration Files

**Agent Configuration:**
```
/etc/privycs/agent.yaml:
  wireguard:
    config_path: /etc/wireguard
    interface_prefix: wg
    monitor_interval: 10s
    encryption_enabled: true
```

**WireGuard Configurations:**
```
/etc/wireguard/
├── wg0.conf                         # Interface configurations
├── wg1.conf
└── keys/                            # Key storage (encrypted)
    ├── wg0_private.key
    └── wg0_public.key
```

**systemd Service Files:**
```
/lib/systemd/system/
└── wg-quick@.service                # WireGuard service template
```

---

## API Reference

### REST API Endpoints

#### Interfaces

```
GET    /api/v1/wireguard/interfaces
       List all interfaces for authenticated user

POST   /api/v1/wireguard/interfaces
       Create new WireGuard interface

GET    /api/v1/wireguard/interfaces/{id}
       Get interface details

PUT    /api/v1/wireguard/interfaces/{id}
       Update interface configuration

DELETE /api/v1/wireguard/interfaces/{id}
       Delete interface

POST   /api/v1/wireguard/interfaces/{id}/start
       Start interface (execute wg-quick up)

POST   /api/v1/wireguard/interfaces/{id}/stop
       Stop interface (execute wg-quick down)

POST   /api/v1/wireguard/interfaces/{id}/restart
       Restart interface
```

#### Peers

```
GET    /api/v1/wireguard/peers
       List all peers for an interface

POST   /api/v1/wireguard/peers
       Add new peer to interface

GET    /api/v1/wireguard/peers/{id}
       Get peer details and statistics

PUT    /api/v1/wireguard/peers/{id}
       Update peer configuration

DELETE /api/v1/wireguard/peers/{id}
       Remove peer from interface

GET    /api/v1/wireguard/peers/{id}/stats
       Get detailed peer statistics

GET    /api/v1/wireguard/peers/{id}/config
       Generate client configuration file

GET    /api/v1/wireguard/peers/{id}/qrcode
       Generate QR code for mobile clients
```

### WebSocket Messages

#### Gateway → Agent

**Interface Create:**
```json
{
  "type": "wireguard_interface_create",
  "request_id": "req-123456789",
  "data": {
    "interface_name": "wg0",
    "address": ["10.8.0.1/24"],
    "listen_port": 51820,
    "private_key_encrypted": "encrypted-key-base64",
    "post_up": "iptables commands",
    "post_down": "iptables commands"
  }
}
```

**Interface Control:**
```json
{
  "type": "command",
  "request_id": "cmd-123456789",
  "data": {
    "command": "start_wireguard_interface",
    "arguments": {
      "interface": "wg0"
    }
  }
}
```

#### Agent → Gateway

**Interface Status Update:**
```json
{
  "type": "wireguard_status_update",
  "agent_id": "agent-uuid-123",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "interface_name": "wg0",
    "status": "active",
    "peer_count": 5,
    "rx_bytes": 1048576000,
    "tx_bytes": 524288000
  }
}
```

**Peer Metrics Update:**
```json
{
  "type": "wireguard_peer_metrics",
  "agent_id": "agent-uuid-123",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "interface_name": "wg0",
    "peers": [
      {
        "public_key": "peer-1-key",
        "rx_bytes": 104857600,
        "tx_bytes": 52428800,
        "last_handshake": "2025-10-23T11:58:30Z",
        "is_connected": true
      }
    ]
  }
}
```

---

## Database Schema

### Tables

#### wireguard_interfaces

```sql
CREATE TABLE wireguard_interfaces (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,
    interface_name VARCHAR(255) NOT NULL,
    interface_type VARCHAR(50) NOT NULL,  -- full_tunnel, site_to_site, overlay
    listen_port INTEGER,
    private_key_encrypted TEXT NOT NULL,  -- AES-256-GCM encrypted
    public_key VARCHAR(255) NOT NULL,
    address TEXT[] NOT NULL,              -- Array of CIDR addresses
    dns TEXT[],                            -- Array of DNS servers
    mtu INTEGER DEFAULT 1420,
    table_id INTEGER,
    pre_up TEXT,
    post_up TEXT,
    pre_down TEXT,
    post_down TEXT,
    config_file_path VARCHAR(500),
    config_file_mtime BIGINT,
    status VARCHAR(50) DEFAULT 'inactive', -- inactive, starting, active, stopping, error
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID REFERENCES users(id),

    UNIQUE(agent_id, interface_name)
);

CREATE INDEX idx_wg_interfaces_agent ON wireguard_interfaces(agent_id);
CREATE INDEX idx_wg_interfaces_status ON wireguard_interfaces(status);
```

#### wireguard_peers

```sql
CREATE TABLE wireguard_peers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id UUID NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    peer_name VARCHAR(255) NOT NULL,
    public_key VARCHAR(255) NOT NULL,
    preshared_key_encrypted TEXT,         -- AES-256-GCM encrypted (optional)
    endpoint VARCHAR(255),                 -- ip:port
    allowed_ips TEXT[] NOT NULL,          -- Array of CIDR ranges
    persistent_keepalive INTEGER,          -- 0-65535 seconds
    peer_type VARCHAR(50) NOT NULL,       -- client, site, mesh
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,
    last_handshake TIMESTAMP WITH TIME ZONE,
    is_connected BOOLEAN DEFAULT false,
    latency_ms DOUBLE PRECISION,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    UNIQUE(interface_id, public_key)
);

CREATE INDEX idx_wg_peers_interface ON wireguard_peers(interface_id);
CREATE INDEX idx_wg_peers_connected ON wireguard_peers(is_connected);
CREATE INDEX idx_wg_peers_type ON wireguard_peers(peer_type);
```

#### interface_control_events

```sql
CREATE TABLE interface_control_events (
    event_id VARCHAR(255) PRIMARY KEY,
    interface_id INTEGER NOT NULL,
    interface_name VARCHAR(255) NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,      -- start, stop, restart
    user_email VARCHAR(255) NOT NULL,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    command_sent JSONB,
    event_timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_ifc_events_interface (interface_id),
    INDEX idx_ifc_events_timestamp (event_timestamp DESC)
);
```

### TimescaleDB Hypertables

#### wireguard_metrics (time-series)

```sql
CREATE TABLE wireguard_metrics (
    time TIMESTAMP WITH TIME ZONE NOT NULL,
    agent_id UUID NOT NULL,
    interface_id UUID NOT NULL,
    peer_id UUID,
    metric_type VARCHAR(50) NOT NULL,     -- throughput, latency, connection_health
    value DOUBLE PRECISION NOT NULL,
    metadata JSONB
);

SELECT create_hypertable('wireguard_metrics', 'time');

CREATE INDEX idx_wg_metrics_interface ON wireguard_metrics(interface_id, time DESC);
CREATE INDEX idx_wg_metrics_peer ON wireguard_metrics(peer_id, time DESC);
```

---

## WebSocket Communication

### Connection Establishment

**Agent connects to Gateway:**
```
1. Agent reads gateway_url from config: wss://gateway.example.com/ws/agent
2. Agent includes authentication token in header
3. Gateway validates token and creates AgentConnection
4. Gateway registers agent in agents map
5. Bidirectional communication established
```

**Authentication:**
```go
// Header: Authorization: Bearer {agent_token}
// Token validated against agents table
```

### Message Format

**Base message structure:**
```json
{
  "type": "message_type",
  "agent_id": "agent-uuid",
  "timestamp": "2025-10-23T12:00:00Z",
  "request_id": "optional-request-tracking-id",
  "data": {
    // Message-specific payload
  }
}
```

### Message Types

**WireGuard-related messages:**
- `wireguard_status_update` - Interface status changes
- `wireguard_peer_metrics` - Peer statistics
- `wireguard_interface_create` - Create new interface
- `wireguard_interface_update` - Update interface
- `wireguard_interface_delete` - Delete interface
- `command` - Interface control (start/stop/restart)
- `command_response` - Command execution result

### Heartbeat and Reconnection

**Heartbeat mechanism:**
```
- Agent sends ping every 30 seconds
- Gateway responds with pong
- Connection marked as disconnected if no ping for 90 seconds
- Agent attempts reconnection with exponential backoff
```

**Reconnection logic:**
```
Attempt 1: Immediate
Attempt 2: 5 seconds
Attempt 3: 10 seconds
Attempt 4: 30 seconds
Attempt 5+: 60 seconds (continuous)
```

---

## Security Considerations

### Private Key Encryption

**Encryption method:**
- Algorithm: AES-256-GCM
- Key derivation: PBKDF2 with 100,000 iterations
- Unique IV/nonce per encryption
- Authentication tag for integrity

**Key storage:**
```
Database: Encrypted private keys only
Agent memory: Decrypted keys during interface operation
Disk: Never written in plain text
```

**Encryption implementation:**
```go
// cmd/agent/infrastructure/wireguard/encryption.go
func EncryptPrivateKey(privateKey, masterKey string) (string, error)
func DecryptPrivateKey(encryptedKey, masterKey string) (string, error)
```

### Preshared Key (PSK) Support

**Purpose:** Additional layer of security (quantum resistance)

**PSK generation:**
```bash
# Generate preshared key
wg genpsk > psk.key

# Add to peer configuration
[Peer]
PublicKey = peer-public-key
PresharedKey = generated-psk-key
AllowedIPs = 10.8.0.2/32
```

**PSK encryption:**
- Encrypted same as private keys
- Stored in `preshared_key_encrypted` column
- Decrypted only on Agent side
- Never transmitted in plain text

### Network Security

**TLS for Gateway WebSocket:**
```
- Minimum TLS 1.3
- Strong cipher suites only
- Certificate validation required
- HSTS headers enabled
```

**WireGuard UDP Security:**
```
- Built-in cryptography (ChaCha20-Poly1305, Curve25519)
- Perfect forward secrecy
- Resistance to key compromise
- DoS protection via cookies
```

### Access Control

**Role-based access:**
```
Admin:
  - Create/delete/modify all interfaces
  - Manage all peers
  - Access all statistics
  - Control interface status

User:
  - View assigned interfaces
  - View peer statistics
  - Generate client configs (own peers only)
  - Limited management capabilities

Operator:
  - View all interfaces
  - Monitor statistics
  - No modification permissions
```

### Audit Logging

**Logged events:**
- Interface creation/modification/deletion
- Peer addition/removal
- Interface start/stop/restart commands
- Configuration exports
- Authentication events
- API access (with source IP)

**Audit log retention:**
```
Critical events: 7 years
Management events: 1 year
Metrics: 90 days (compressed after 30 days)
```

---

## Monitoring and Metrics

### Health Checks

**Interface health:**
```yaml
Healthy:
  - Interface status: active
  - At least one peer connected
  - No systemd errors
  - Traffic flowing in last 5 minutes

Degraded:
  - Interface active but no peers connected
  - Or some peers disconnected
  - Or systemd warnings present

Unhealthy:
  - Interface status: error
  - Or all peers disconnected > 10 minutes
  - Or systemd service failed
```

**Peer health:**
```yaml
Connected:
  - Last handshake < 3 minutes
  - Traffic flowing

Idle:
  - Last handshake < 10 minutes
  - No recent traffic

Disconnected:
  - Last handshake > 10 minutes
  - Or never connected
```

### Performance Metrics

**Gateway metrics:**
```
- Active interface count
- Total peer count
- Interface creation/deletion rate
- WebSocket message rate
- Database query latency
- API response times
```

**Agent metrics:**
```
- WireGuard interface count
- Peer connection status
- Transfer rates (MB/s)
- CPU usage (per interface)
- Memory usage
- wg show execution time
```

### Alerting

**Alert conditions:**
```
Critical:
  - All interfaces down on agent
  - Agent disconnected > 5 minutes
  - Interface in error state

Warning:
  - No peers connected on interface
  - Peer disconnected > 30 minutes
  - High transfer rate (> 80% capacity)
  - Low disk space for logs

Info:
  - Interface created/deleted
  - Peer added/removed
  - Configuration changed
```

---

## Troubleshooting

### Interface Not Starting

**Symptoms:** Interface status remains "starting" or changes to "error"

**Diagnostic steps:**
```bash
# 1. Check systemd service status
sudo systemctl status wg-quick@wg0

# 2. Check journalctl logs
sudo journalctl -u wg-quick@wg0 -n 50

# 3. Verify configuration syntax
sudo wg-quick up /etc/wireguard/wg0.conf

# 4. Check port availability
sudo netstat -tulpn | grep 51820

# 5. Verify kernel module
lsmod | grep wireguard
```

**Common causes:**
- Port already in use
- Invalid configuration syntax
- Missing kernel module
- Insufficient permissions
- Firewall blocking UDP port
- Invalid private key

### Peer Not Connecting

**Symptoms:** Peer shows as disconnected, no handshake

**Diagnostic steps:**
```bash
# 1. Check peer in wg show output
sudo wg show wg0

# 2. Test connectivity to endpoint
ping -c 3 203.0.113.10

# 3. Test UDP port connectivity
nc -u -v 203.0.113.10 51820

# 4. Verify allowed IPs
# Client must have server's network in AllowedIPs
# Server must have client's IP in AllowedIPs

# 5. Check firewall rules
sudo iptables -L -v -n | grep 51820
```

**Common causes:**
- Incorrect endpoint IP or port
- Firewall blocking UDP traffic
- NAT not configured properly
- AllowedIPs mismatch
- Public key mismatch
- No persistent keepalive (behind NAT)

### High Latency

**Symptoms:** latency_ms > 200ms, poor connection health

**Diagnostic steps:**
```bash
# 1. Test baseline latency without VPN
ping -c 10 peer-endpoint-ip

# 2. Test latency through VPN
ping -c 10 10.8.0.2

# 3. Check MTU settings
ip link show wg0

# 4. Test MTU path discovery
ping -M do -s 1400 10.8.0.2

# 5. Check CPU usage
top -p $(pgrep wg-quick)
```

**Common causes:**
- MTU too large (fragmentation)
- Network congestion
- Geographically distant peers
- CPU overload on agent
- ISP throttling UDP traffic

### Configuration Sync Issues

**Symptoms:** Interface configuration in database doesn't match agent

**Diagnostic steps:**
```bash
# 1. Check WebSocket connection
# Gateway logs: grep "WebSocket" /var/log/privycs-gateway.log

# 2. Force configuration sync
# Trigger interface update via API

# 3. Compare database vs. file
# Database: SELECT * FROM wireguard_interfaces WHERE id = 'uuid';
# File: cat /etc/wireguard/wg0.conf

# 4. Check agent logs for sync errors
tail -f /var/log/privycs-agent.log | grep wireguard
```

**Resolution:**
- Restart agent to force sync
- Manually update configuration file
- Trigger interface restart via API
- Check network connectivity to gateway

### Metrics Not Updating

**Symptoms:** Dashboard shows stale data, last_handshake not updating

**Diagnostic steps:**
```bash
# 1. Verify WireGuard is reporting metrics
sudo wg show wg0 dump

# 2. Check agent monitor is running
# Agent logs: grep "WireGuard monitor" /var/log/privycs-agent.log

# 3. Verify WebSocket connectivity
# Should see periodic wireguard_peer_metrics messages

# 4. Check database writes
# Database: SELECT * FROM wireguard_peers ORDER BY updated_at DESC LIMIT 10;
```

**Common causes:**
- Agent monitor crashed
- WebSocket disconnected
- Database connection pool exhausted
- TimescaleDB hypertable issues

---

## Best Practices

### Interface Naming

**Recommended naming conventions:**
```
wg0, wg1, wg2      - Simple sequential naming
wgRouter1          - Routing-focused interface
wgClient           - Client access interface
wgSite2Site        - Site-to-site VPN
wgMesh             - Mesh network interface
```

**Avoid:**
- Special characters (except dash and underscore)
- Names longer than 15 characters (Linux limit)
- Starting with numbers

### IP Address Allocation

**Private IPv4 ranges for VPN:**
```
10.0.0.0/8         - Large deployments
172.16.0.0/12      - Medium deployments
192.168.0.0/16     - Small deployments

Recommended VPN subnets:
10.8.0.0/24        - Single interface, up to 254 clients
10.9.0.0/16        - Multiple interfaces, organized /24 per interface
```

**IPv6 for VPN:**
```
fd00::/8           - Unique Local Addresses (ULA)

Example:
fd12:3456:789a::/48
```

### Port Selection

**WireGuard default:** 51820 UDP

**Best practices:**
- Use different ports for multiple interfaces
- Avoid common ports (53, 80, 443 already used)
- Consider high ports (> 10000) to avoid conflicts
- Document port assignments

### MTU Configuration

**Recommended MTU values:**
```
Ethernet (no VLAN): 1420
Ethernet (with VLAN): 1400
PPPoE: 1400
Mobile/LTE: 1280
Safe default: 1280
```

**MTU calculation:**
```
Interface MTU = Link MTU - WireGuard overhead (60 bytes IPv4, 80 bytes IPv6)

Example:
1500 (Ethernet) - 60 = 1440 (WireGuard MTU)
```

### Keepalive Settings

**Recommendations:**
```
Client behind NAT: 25 seconds
Site-to-site: 20-30 seconds
Mesh network: 15-30 seconds
Direct connection (no NAT): Not needed (0)
```

**Rationale:**
- Keepalive maintains NAT mappings
- Prevents connection timeout
- Balance between responsiveness and overhead

### Configuration Backup

**Backup strategy:**
```
1. Database backups include all interface/peer configurations
2. Export .conf files periodically
3. Store encrypted private keys securely
4. Version control for configuration templates
```

**Recovery procedure:**
```
1. Restore database from backup
2. Trigger configuration sync to agents
3. Restart interfaces if needed
4. Verify connectivity
```

---

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Feature

For API integration details, see [API_REFERENCE.md](API_REFERENCE.md).

For routing integration, see [ROUTING_CONCEPTS.md](ROUTING_CONCEPTS.md).

For platform overview, see [PLATFORM_OVERVIEW.md](PLATFORM_OVERVIEW.md).
