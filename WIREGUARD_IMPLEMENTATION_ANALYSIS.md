# Privycs WireGuard Implementation - Comprehensive Analysis

## Executive Summary

The Privycs codebase has a **robust foundation for WireGuard interface management** with clean architecture patterns. The implementation includes:

- Complete domain models with business logic for VPN interfaces and peers
- Multi-layer architecture (domain, application, infrastructure)
- Database schema supporting interface types, peer management, and metrics
- API endpoints for interface CRUD and control operations
- Frontend interface management UI
- Firewall and routing infrastructure

However, several critical capabilities for **Interface Type Classification** (Classic Full-Tunnel vs Routing interfaces) are **not yet fully implemented**.

---

## Part 1: What EXISTS - Current Implementation Status

### 1.1 Domain Layer Entities

**Location:** `/home/privycs/projects/privycs/internal/vpn-service/domain/entities/`

#### VPN Interface Entity (`vpn_interface.go`)
- Supports multiple VPN types: WireGuard, OpenVPN, IPSec
- Status tracking: Down, Up, Configuring, Error
- Configuration fields: Address[], ListenPort, DNS[], MTU, PreUp/PostUp/PreDown/PostDown
- Statistics: BytesReceived, BytesTransmitted, PacketsReceived, PacketsTransmitted, PeersConnected
- Health monitoring with health score (0-100)

**Current limitations:**
- No explicit interface classification (server, client, routing)
- No NAT mode specification
- No IPv4/IPv6 tunneling mode designation
- PostUp/PostDown arrays support routing rules but lack type-specific templates

#### Peer Entity (`peer.go`)
- Full peer lifecycle management: creation, status tracking, expiration
- AllowedIPs as net.IPNet slice (proper CIDR notation)
- Endpoint management
- Persistent keepalive configuration
- Handshake time tracking
- Transfer statistics (RX/TX bytes)
- Metadata support for extensibility

---

### 1.2 Infrastructure Layer - WireGuard Management

**Location:** `/home/privycs/projects/privycs/internal/vpn-service/infrastructure/wireguard/`

#### Interface Manager (`interface_manager.go` - 654 lines)

**Capabilities Implemented:**
- CreateInterface: Generates config, writes to /etc/wireguard/, enables systemd
- UpdateInterface: Validates, stops, updates config, restarts
- StartInterface: Calls `wg-quick up <interface>`
- StopInterface: Calls `wg-quick down <interface>`
- DeleteInterface: Stops, disables systemd, removes config file
- GetInterfaceStatus: Parses `wg show` output
- Config file validation and formatting
- systemd service integration (wg-quick@interface)

**Configuration Generation:**
```go
- Generates [Interface] section with PrivateKey, Address[], ListenPort, DNS, MTU
- Generates [Peer] sections for each peer
- Supports PreUp/PostUp/PreDown/PostDown hooks
- Formats as proper WireGuard .conf syntax
```

**Security:**
- File permissions: 0600 for config files
- Command validation through security package
- Input sanitization for interface names
- Argument validation before exec

#### Key Manager (`key_manager.go` - 143 lines)

**Capabilities:**
- GenerateKeyPair: Uses crypto/rand for proper Curve25519 key generation
- GeneratePrivateKey: 32-byte random with proper clamping
- DerivePublicKey: Curve25519 derivation (NOTE: Uses simplified XOR in current code)
- GeneratePresharedKey: Additional security layer
- Key validation (base64, length checks)

**Critical Note:**
Lines 72-80 show simplified key derivation for testing. Production should use `golang.org/x/crypto/curve25519`.

#### Config Parser (`infrastructure/config/config_parser.go` - 200+ lines)

**Capabilities:**
- ParseWireGuardConfig: Parses .conf files into structured format
- Handles [Interface] and [Peer] sections
- Extracts Address, DNS, MTU, Table, PreUp/PostUp/PreDown/PostDown
- Supports multiple address and DNS entries

**No Limitations Found:**
- Properly handles multi-line configurations
- Supports all standard WireGuard directives

---

### 1.3 Firewall & Routing Infrastructure

**Location:** `/home/privycs/projects/privycs/internal/vpn-service/infrastructure/system/`

#### Firewall Manager (`firewall_manager.go` - 488 lines)

**NAT/Routing Capabilities:**

1. **IP Forwarding:**
   - Enables IPv4: `sysctl net.ipv4.ip_forward=1`
   - Enables IPv6: `sysctl net.ipv6.conf.all.forwarding=1`
   - Persists to /etc/sysctl.conf

2. **NAT Rules (POSTROUTING):**
   - MASQUERADE on default interface
   - Source-based NAT configuration
   - Comment-tagged for tracking

3. **INPUT Rules:**
   - Opens VPN listen port (protocol-aware: UDP for WireGuard, TCP for OpenVPN)
   - Accepts traffic on VPN interface

4. **FORWARD Rules:**
   - Allow forwarding OUT from VPN interface
   - Allow forwarding IN to VPN address space

5. **IPv6 Support:**
   - Separate ip6tables command execution
   - IPv6 forwarding enabled alongside IPv4
   - Handles IPv6 gracefully (continues if unavailable)

6. **Peer-Specific Rules:**
   - SetupPeerFirewall: Creates INPUT rules for each peer's AllowedIPs
   - RemovePeerFirewall: Cleans up peer-specific rules

**Architecture:**
- CommandExecutor abstraction (interface-based)
- Rule building with flexible arguments
- Protocol, network, interface, port, target, comment support

#### IP Pool Manager (`infrastructure/networking/ip_pool_manager_core.go`)

**Capabilities:**
- ActivatePool: Configures interface, routing, firewall for IP pool
- DeactivatePool: Removes all configuration
- AllocateIP: Assigns IP from pool with routing config
- ReleaseIP: Deallocates and removes routing
- Supports routing table configuration

---

### 1.4 Database Schema

**Location:** `/home/privycs/projects/privycs/database/migrations/005_create_wireguard_interfaces_peers.sql`

#### wireguard_interfaces Table
```sql
- id, agent_id, interface_name, interface_type
- listen_port, private_key (encrypted), public_key
- address (comma-separated), dns, mtu
- pre_up, post_up, pre_down, post_down
- config_file_path, config_file_mtime
- status ('active', 'inactive', 'error')
- created_at, updated_at
- UNIQUE(agent_id, interface_name)
```

**interface_type Field Comment:** 'server', 'client', 'routing'

This indicates the intention to support interface classification, but it's **not currently enforced or utilized in the application logic**.

#### wireguard_peers Table
```sql
- id, interface_id, public_key, peer_name
- preshared_key (encrypted), endpoint, allowed_ips
- persistent_keepalive, peer_type ('routing', 'client', 'server')
- last_handshake, rx_bytes, tx_bytes
- is_connected, latency_ms
```

#### peer_traffic_metrics Table
```sql
Timestamp-based metrics storage with:
- agent_id, interface_name, peer_public_key, timestamp
- rx_bytes, tx_bytes, connected_ip, last_handshake
- Composite indexes for time-series queries
```

---

### 1.5 API Endpoints

**Location:** `/home/privycs/projects/privycs/cmd/gateway/interfaces_api.go` and related files

**Implemented Endpoints:**
1. `HandleGetInterfaces` - List all interfaces with filtering (agent_id, type, status)
2. `HandleGetInterface` - Single interface details with peer list
3. `HandleStartInterface` - Send start command to agent
4. `HandleStopInterface` - Send stop command to agent
5. Interface create/update endpoints (through request types)

**Request/Response Structures:**

```go
type InterfaceCreateRequest struct {
    AgentID string
    InterfaceName string
    InterfaceType string  // "server", "client", "routing"
    ListenPort int
    Address []string
    DNS []string
    MTU int
    PreUp, PostUp, PreDown, PostDown string
    Peers []PeerCreateRequest
}
```

**Feature:** Request tracking with command context and response handling via WebSocket.

---

### 1.6 Frontend UI

**Location:** `/home/privycs/projects/privycs/frontend/src/views/InterfacesView.vue`

**Capabilities:**
- Dashboard with stats: Total interfaces, Active interfaces, Total peers, Connected peers
- View toggle: Table and Card views
- Filtering by: Search, Agent, Type, Status
- Interface type display (with icons for visual distinction)
- Real-time updates via WebSocket

**Interface Types Recognized:**
- Server (globe icon)
- Client
- Routing

---

### 1.7 WebSocket Synchronization

**Location:** `/home/privycs/projects/privycs/cmd/gateway/websocket_wireguard_sync.go`

**Capabilities:**
- Syncs interface configuration from agents
- Upserts interfaces and peers using ON CONFLICT clauses
- Handles agent disconnection
- Updates interface status, addresses, keys, DNS
- Peer metrics integration

---

## Part 2: What DOESN'T EXIST - Missing Implementation

### 2.1 Interface Type Classification System

**Status:** Foundation exists, logic NOT implemented

#### Problem:
The database schema has `interface_type` field with comment: 'server', 'client', 'routing'
But the application does NOT enforce or utilize this classification.

#### Missing Logic:

1. **No Type Validation:**
   - No constants for interface types
   - No validation during interface creation
   - No type enforcement in domain entity

2. **No Configuration Templates:**
   - No server-mode template (0.0.0.0/0 with NAT)
   - No routing-mode template (site-to-site, no NAT)
   - No client-mode templates

3. **No Automatic NAT Configuration:**
   - PostUp/PostDown arrays in domain entity but no automatic population
   - Firewall manager setup is manual (not driven by interface type)
   - No determination of when to apply MASQUERADE vs plain forwarding

4. **No IPv4/IPv6 Tunneling Modes:**
   - No dual-stack vs single-stack specification
   - No IPv6-only NAT (for routing interfaces)
   - No automatic IPv6 MASQUERADE configuration

---

### 2.2 Missing NAT/Routing Mode Distinction

**Current State:**
- Firewall manager has NAT capabilities (setupNATRules)
- BUT always called without interface type context
- No distinction between:
  - Classic Full-Tunnel (0.0.0.0/0 route, MASQUERADE to default interface)
  - Routing Interface (site-to-site, no MASQUERADE, only IPv6 NAT)

#### Missing Implementation Points:

1. **No Interface Type Constants:**
```go
// Missing in domain/entities:
const (
    InterfaceTypeServer    = "server"     // Full-tunnel with NAT
    InterfaceTypeRouting   = "routing"    // Site-to-site, no NAT to outside
    InterfaceTypeClient    = "client"     // Client-only, no server
)
```

2. **No Type-Driven Configuration:**
```go
// Missing function in interface_manager.go:
func (im *InterfaceManager) buildPostUpRulesByType(iface *VPNInterface) ([]string, error) {
    // For server: MASQUERADE to default interface
    // For routing: Only enable forwarding, no MASQUERADE
    // For client: No PostUp rules needed
}
```

3. **No NAT Mode in Domain:**
```go
// Missing in VPNInterface config:
type InterfaceConfig struct {
    NATMode string // "full-tunnel", "no-nat", "ipv6-only"
    FullTunnelRoute string // "0.0.0.0/0" for classic mode
}
```

---

### 2.3 Missing IPv4/IPv6 NAT Differentiation

**Current State:**
- Firewall manager handles both IPv4 and IPv6
- But no mode specification for:
  - IPv4 MASQUERADE: For classic full-tunnel
  - IPv4 static NAT: Not implemented
  - IPv6 NAT: Only in routing mode (not full-tunnel)
  - Dual-stack tunneling: Not explicitly supported

#### Missing Implementation:

1. **No Tunnel Mode Configuration:**
```go
type TunnelMode string
const (
    DualStackTunnel TunnelMode = "both"       // IPv4 + IPv6
    IPv4OnlyTunnel  TunnelMode = "ipv4"       // IPv4 only
    IPv6OnlyTunnel  TunnelMode = "ipv6"       // IPv6 only  (rare)
)
```

2. **No IPv6 NAT Rules for Routing:**
```go
// Missing in firewall_manager.go:
func (m *FirewallManager) setupIPv6NATRules(ctx context.Context, iface *VPNInterface) error {
    // For routing interfaces: IPv6-NAT (not IPv4 MASQUERADE)
    // This would use ip6tables MASQUERADE only for IPv6 space
}
```

---

### 2.4 Missing Interface Mode Enforcement

**Problem:** Even though InterfaceCreateRequest accepts interface_type, there's no enforcement of:

1. **Server Interface Requirements:**
   - Must have listen_port
   - Must have address (will become server address)
   - Should generate 0.0.0.0/0 NAT rules

2. **Routing Interface Requirements:**
   - Must have listen_port
   - Should NOT have MASQUERADE (only forwarding)
   - Can have IPv6 NAT for the interface address space

3. **Client Interface Requirements:**
   - Must have endpoint (server address)
   - Must NOT have listen_port (or ignored)
   - No routing rules needed

---

### 2.5 Missing Configuration Generation for Interface Types

**Current State:**
- Interface manager generates basic WireGuard config
- PostUp/PostDown are passed directly without validation

#### Missing Logic:

1. **No Server-Mode PostUp Generation:**
```go
// Missing automatic generation like:
// For server interface (type="server"):
// PostUp = iptables -t nat -A POSTROUTING -s <address> -o <default_iface> -j MASQUERADE
// PostUp = iptables -A FORWARD -i <interface> -j ACCEPT
// PostUp = iptables -A FORWARD -o <interface> -j ACCEPT
```

2. **No Routing-Mode PostUp Generation:**
```go
// Missing automatic generation like:
// For routing interface (type="routing"):
// PostUp = iptables -A FORWARD -i <interface> -j ACCEPT
// PostUp = iptables -A FORWARD -o <interface> -j ACCEPT
// (NO MASQUERADE)
```

3. **No IPv6 NAT Generation:**
```go
// Missing for IPv6 support in routing mode:
// PostUp = ip6tables -t nat -A POSTROUTING -s <ipv6_address> -o <default_iface> -j MASQUERADE
```

---

## Part 3: Detailed Current Architecture

### 3.1 Clean Architecture Compliance

The implementation follows Clean Architecture with proper dependency inversion:

```
Domain Layer (entities/)
    ↑
Application Layer (use cases/) - Not heavily shown but implied
    ↑
Infrastructure Layer (infrastructure/, cmd/gateway/)
    ↑
External (database, OS commands, network)
```

**Dependency Graph:**
```
VPNInterface entity
    ├→ InterfaceManager (wireguard/)
    │   ├→ KeyManager
    │   ├→ ConfigParser
    │   └→ FileManager
    ├→ FirewallManager (system/)
    ├→ SystemdServiceManager
    └→ Database (wireguard_interfaces table)

Peer entity
    ├→ Peer domain logic
    ├→ FirewallManager (peer-specific rules)
    └→ Database (wireguard_peers table)
```

---

### 3.2 Configuration File Generation

**Flow:**
1. VPNInterface entity with config
2. InterfaceManager.buildInterfaceConfig() creates InterfaceConfig struct
3. formatConfig() builds text representation
4. formatInterfaceSection() + formatPeerSections() format sections
5. writeConfigFile() writes to /etc/wireguard/wg0.conf (mode 0600)

**Example Generated Config:**
```ini
[Interface]
PrivateKey = <key>
Address = 10.8.0.1/24
ListenPort = 51820
DNS = 8.8.8.8
MTU = 1420
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT

[Peer]
PublicKey = <key>
AllowedIPs = 10.8.0.2/32
PersistentKeepalive = 25
```

---

### 3.3 Firewall Rule Architecture

**Rule Building Pattern:**
```
FirewallRule struct (protocol, source, destination, port, interface, comment)
    ↓
buildRuleArguments() translates to iptables arguments
    ↓
Execute: iptables -A INPUT -p udp --dport 51820 -j ACCEPT -m comment --comment "..."
```

**Chains Supported:**
- INPUT: VPN port access
- FORWARD: Traffic between interfaces
- POSTROUTING: NAT/MASQUERADE

---

### 3.4 System Integration Points

1. **Key Generation:**
   - Direct crypto/rand usage
   - Curve25519 clamping applied

2. **Interface Creation:**
   - Config file: /etc/wireguard/wg0.conf
   - Service: systemctl enable/start wg-quick@wg0

3. **Firewall:**
   - Direct iptables/ip6tables execution
   - sysctl for IP forwarding
   - /etc/sysctl.conf persistence

4. **Metrics:**
   - wg show <interface> parsing
   - Timestamp-based storage in database

---

## Part 4: What Needs to Be Built

### 4.1 Interface Type Classification System

**Required Components:**

1. **Domain Constants:**
```go
// internal/vpn-service/domain/entities/interface_type.go
type InterfaceType string
const (
    InterfaceTypeServer   InterfaceType = "server"
    InterfaceTypeRouting  InterfaceType = "routing"  
    InterfaceTypeClient   InterfaceType = "client"
)
```

2. **Enhanced VPNInterface:**
```go
type InterfaceConfig struct {
    // ... existing fields ...
    InterfaceMode  InterfaceType  // NEW
    NATConfiguration *NATConfig   // NEW
    TunnelMode     TunnelMode     // NEW (dual-stack, ipv4-only, ipv6-only)
}
```

3. **NAT Configuration Domain:**
```go
type NATConfig struct {
    Enabled         bool
    Mode            string          // "masquerade", "static", "ipv6-only"
    OutboundInterface string         // e.g., "eth0"
    SourceNetwork   *net.IPNet
    SourceNetworkV6 *net.IPNet      // For IPv6 NAT
}
```

---

### 4.2 Configuration Templates by Interface Type

**Required:**

1. **Server Interface Template:**
   - Input: interface_name, address_space, listen_port, default_interface
   - Output: PostUp with MASQUERADE to default_interface
   - Output: PostUp with FORWARD rules

2. **Routing Interface Template:**
   - Input: interface_name, address_space, listen_port
   - Output: PostUp with FORWARD only (no MASQUERADE)
   - Output: Conditional IPv6 NAT rules

3. **Client Interface Template:**
   - Input: server_endpoint, allowed_ips
   - Output: No PostUp/PostDown (peer-side only)

---

### 4.3 Automatic NAT Rule Generation

**Required Function:**
```go
func (im *InterfaceManager) generateNATRulesByType(
    iface *entities.VPNInterface,
    defaultInterface string,
) ([]string, error)
```

**Logic:**
- IF type == server: Generate MASQUERADE rules
- IF type == routing: Generate IPv6 NAT rules (if dual-stack)
- IF type == client: Return empty array

---

### 4.4 IPv4/IPv6 Dual-Stack Support

**Required:**

1. **Tunnel Mode Detection:**
   - Parse Address[] array for IPv4 vs IPv6
   - Determine mode (dual-stack, ipv4-only, ipv6-only)

2. **Dual IPv6 NAT Rules:**
   - For routing interfaces with IPv6: Apply ip6tables MASQUERADE
   - For server interfaces: May optionally enable IPv6 NAT

3. **Configuration Validation:**
   - Warn if IPv6 specified but no IPv6 forwarding
   - Validate IPv6 address format and prefix length

---

## Part 5: Integration Points - What Works Together

### 5.1 End-to-End Server Interface Workflow

**Current State:**
```
Frontend: Create interface form
    ↓
API: InterfaceCreateRequest
    ↓
Gateway: InterfaceManager.CreateInterface()
    ↓
Wireguard: InterfaceManager.buildInterfaceConfig()
    (Uses entity.Config.PostUp array - MANUAL)
    ↓
Write /etc/wireguard/wg0.conf
    ↓
systemctl enable/start wg-quick@wg0
    ↓
Firewall: SetupInterfaceFirewall()
    (SEPARATE call, manual NAT rule setup)
    ↓
Database: wireguard_interfaces upsert
    ↓
Frontend: Shows interface status
```

**Missing Link:**
No automatic determination of interface_type-specific NAT rules. Both PostUp generation and firewall setup are manual/external.

---

### 5.2 Data Flow for Peer Traffic

```
Agent: wg show <interface> → JSON
    ↓
WebSocket: Sync handler
    ↓
Gateway: UpsertWireGuardPeer()
    ↓
Database: 
    - wireguard_peers (upsert)
    - peer_traffic_metrics (insert)
    ↓
Frontend: Real-time updates
```

**Status:** Complete end-to-end

---

### 5.3 Firewall Rule Lifecycle

```
Interface created
    ↓
SetupInterfaceFirewall() called
    ├→ enableIPForwarding()
    ├→ setupNATRules()      (ALWAYS called, no type check)
    ├→ setupInputRules()
    └→ setupForwardRules()
    ↓
Interface modified
    └→ UpdateInterface() → StopInterface() → UpdateConfig() → StartInterface()
       (Firewall rules NOT automatically updated)
    ↓
Interface deleted
    ↓
CleanupInterfaceFirewall() called
    ├→ removeNATRules()
    ├→ removeInputRules()
    └→ removeForwardRules()
```

**Issue:** No type-specific rule selection. MASQUERADE always added regardless of interface type.

---

## Part 6: Database Schema - Complete Picture

### 6.1 wireguard_interfaces Table

**Purpose:** Stores interface configuration and status

**Key Fields:**
- `interface_type` VARCHAR(20) - Currently unused by app logic
- `pre_up, post_up, pre_down, post_down` - Hook commands (comma-separated or JSON?)
- `config_file_path` - Path to .conf file
- `config_file_mtime` - For tracking file changes
- `status` - Current state

**Gap:** No storage of NATConfiguration or TunnelMode

### 6.2 wireguard_peers Table

**Purpose:** Peer configuration and current state

**Key Fields:**
- `peer_type` VARCHAR(20) - 'routing', 'client', 'server'
- `is_connected` BOOLEAN - Peer connection status
- `last_handshake` - For activity detection

**Good:** Supports peer-type distinction (though not enforced)

### 6.3 peer_traffic_metrics Table

**Purpose:** Time-series metrics for peers

**Indexes:** Efficient time-series queries

**Good:** Properly structured for time-series data

---

## Part 7: Frontend UI - What's Needed

### 7.1 Current Implementation

**InterfacesView.vue:**
- Lists all interfaces with stats
- Filters by agent, type, status
- Toggle between table/card view

**Interface Type Field:**
Present in response, displayed in UI, but no:
- Mode-specific configuration form
- Mode-specific validation
- Mode-specific icons/indicators

### 7.2 Missing Features

1. **Interface Type-Specific Forms:**
   - Server: Show NAT configuration options
   - Routing: Hide NAT, show IPv6 NAT option
   - Client: Show server endpoint field

2. **Configuration Previews:**
   - Show generated PostUp/PostDown before saving
   - Show firewall rules to be applied

3. **Validation Messages:**
   - "Server interfaces require a listen port"
   - "Routing interfaces cannot have MASQUERADE enabled"

---

## Part 8: Command Execution and Validation

### 8.1 Security Measures in Place

1. **Input Validation:**
   - Interface name: 15 chars max, alphanumeric + underscore, must start with letter
   - IP addresses: CIDR format validation
   - Ports: 0-65535 range

2. **Command Validation:**
   - ValidateCommand() checks command exists
   - ValidateArguments() validates args
   - Interface names validated before building commands

3. **File Permissions:**
   - 0600 (rw------) for private key files
   - 0750 (rwxr-x---) for config directories

### 8.2 Potential Gaps

1. **No Validation of Generated iptables Rules:**
   - Rules are built but not validated before execution
   - No dry-run capability

2. **No Rollback on Firewall Setup Failure:**
   - If SetupInterfaceFirewall fails, config already written
   - System left in inconsistent state

3. **No Post-Setup Verification:**
   - After wg-quick up, no verification that interface is actually up
   - After iptables rules, no verification rules were applied

---

## Part 9: Missing Tests and Coverage

### 9.1 Existing Test Files

```
- interface_manager_test.go
- key_manager_test.go
- peer_repository_test.go
- vpn_interface_repository_test.go
- firewall_manager_test.go
- websocket_peer_monitoring_test.go
```

### 9.2 Missing Test Coverage

1. **Interface Type Validation Tests:**
   - No tests for interface type enforcement
   - No tests for type-specific configuration

2. **NAT Rule Generation Tests:**
   - No tests for MASQUERADE rule generation
   - No tests for IPv6 NAT rules

3. **Integration Tests:**
   - No end-to-end tests for full-tunnel setup
   - No end-to-end tests for routing interface setup
   - No firewall rule verification tests

---

## Part 10: Implementation Roadmap

### Phase 1: Domain Model Enhancement
1. Add InterfaceType constants
2. Add NATConfiguration domain object
3. Add TunnelMode enum
4. Enhance VPNInterface.Config with new fields
5. Add validation logic in domain entities

### Phase 2: Configuration Generation
1. Create template-based configuration builder
2. Implement server-mode PostUp generation
3. Implement routing-mode PostUp generation
4. Add IPv6 NAT rule generation
5. Implement configuration validation

### Phase 3: Firewall Integration
1. Update FirewallManager to receive interface type
2. Implement conditional NAT rule setup
3. Add IPv6 NAT rules for routing interfaces
4. Implement rule verification

### Phase 4: API & Storage
1. Enforce interface_type validation in API
2. Store NATConfiguration in database
3. Update request/response types
4. Add API validation for type requirements

### Phase 5: Frontend
1. Add type-specific form fields
2. Add configuration preview
3. Add validation messages
4. Add mode-specific UI elements

### Phase 6: Testing
1. Unit tests for type validation
2. Unit tests for configuration generation
3. Integration tests for full workflows
4. Firewall rule verification tests

---

## Summary Table: Implementation Status

| Component | Current Status | Needed For Full Support |
|-----------|----------------|------------------------|
| Domain Entities | Complete basic | Type constants, NATConfig, TunnelMode |
| Interface Manager | Complete basic | Type-driven config generation |
| Key Manager | Complete | Curve25519 (production) |
| Config Parser | Complete | Template support |
| Firewall Manager | Complete basic | Type-conditional rules, IPv6 NAT |
| IP Pool Manager | Implemented | Integration with interface types |
| Database Schema | Partial | NATConfiguration, TunnelMode columns |
| API Endpoints | Complete basic | Type validation, NATConfig parameters |
| Frontend | Complete basic | Type-specific forms, previews |
| WebSocket Sync | Complete | Type preservation |

---

## Critical Files for Enhancement

1. `/home/privycs/projects/privycs/internal/vpn-service/domain/entities/vpn_interface.go` - Add type constants and NATConfig
2. `/home/privycs/projects/privycs/internal/vpn-service/infrastructure/wireguard/interface_manager.go` - Add type-driven config generation
3. `/home/privycs/projects/privycs/internal/vpn-service/infrastructure/system/firewall_manager.go` - Add type-conditional rule setup
4. `/home/privycs/projects/privycs/cmd/gateway/interfaces_api.go` - Add validation
5. `/home/privycs/projects/privycs/frontend/src/views/InterfacesView.vue` - Add type-specific UI

