# VPN Features Roadmap - Privycs Platform

**Version:** 1.0.0
**Date:** October 23, 2025
**Status:** Strategic Planning
**Compliance:** Enterprise Development Standards

---

## Executive Summary

This document defines the comprehensive VPN feature roadmap for Privycs, transforming the platform from a solid WireGuard management system into a best-in-class VPN solution with advanced security, routing, and user experience capabilities.

**Current Competitive Position:**
```
Privycs = WireGuard VPN + Suricata IDS + CrowdSec + Enterprise Management + Advanced Routing
```

**Unique Competitive Advantages (Already Implemented):**
- Only VPN platform with integrated threat intelligence
- Only VPN with Suricata IDS + CrowdSec integration
- Only VPN with enterprise multi-agent architecture
- 4-layer routing architecture for complex network topologies
- Clean architecture with enterprise-grade test coverage

**Strategic Vision:**
- Phase 1-5: Essential features for competitive parity (24-30 days)
- Phase 6-10: Advanced features for market differentiation (40-50 days)
- Phase 11-13: Power user features for enterprise adoption (20-30 days)

**Related Documentation:**
- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - Current VPN capabilities
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Interface specifications
- [Routing Architecture](ROUTING_CONCEPTS.md) - Advanced routing

---

## Part 1: Currently Implemented Features

### 1.1 Core VPN Infrastructure (Production Ready)

**WireGuard Interface Management:**
```yaml
Implemented Operations:
  - Interface CRUD (Create, Read, Update, Delete)
  - Configuration file generation (.conf files)
  - systemd service integration (wg-quick)
  - Key generation (Curve25519 cryptography)
  - Real-time status monitoring
  - Traffic statistics tracking
  - Health score calculation
  - iptables firewall integration
  - IP forwarding configuration

Technical Capabilities:
  - Multi-interface support per agent
  - Automatic NAT configuration
  - IPv4 and IPv6 support
  - Custom DNS server configuration
  - MTU customization
  - Persistent keepalive settings
```

**File Locations:**
- Backend: `/home/privycs/projects/privycs/cmd/gateway/wireguard_*.go`
- Agent: `/home/privycs/projects/privycs/cmd/agent/wireguard_*.go`
- Frontend: `/home/privycs/projects/privycs/frontend/src/views/servers/`
- Database: Tables `wg_interfaces`, `wg_peers`

**Peer Management:**
```yaml
Implemented Operations:
  - Peer CRUD operations
  - Automatic key generation
  - AllowedIPs configuration
  - Endpoint management
  - Persistent keepalive
  - Handshake monitoring
  - Traffic statistics (RX/TX bytes)
  - Connection health tracking
  - Last handshake timestamp
  - Active/inactive status

Statistics Tracking:
  - Bytes received and transmitted
  - Connection duration
  - Handshake timestamps
  - Health scoring (0-100)
  - Alert thresholds
```

### 1.2 Enterprise Management (Production Ready)

**Centralized Dashboard:**
```yaml
Features:
  - Multi-agent management
  - Real-time status display
  - Traffic analytics visualization
  - Geographic distribution maps
  - Connection health monitoring
  - Alert notifications
  - Threat intelligence integration
  - Performance metrics

WebSocket Updates:
  - Sub-second data refresh
  - Live connection status
  - Real-time traffic graphs
  - Alert streaming
  - Automatic reconnection
```

**Security Integration:**
```yaml
Suricata IDS:
  - Passive network monitoring
  - Signature-based detection
  - Anomaly detection
  - Protocol analysis
  - Alert generation
  - Real-time event streaming

CrowdSec Integration:
  - IP ban management
  - Community threat intelligence
  - Automatic iptables rules
  - Ban expiry management
  - Whitelist support
  - Geographic blocking

Threat Taxonomy:
  - 6 primary threat domains
  - 48+ threat categories
  - Automated classification
  - Alert aggregation
  - Trend analysis
```

**API and Authentication:**
```yaml
RESTful API:
  - Complete CRUD endpoints
  - WebSocket support
  - JWT authentication
  - Token refresh
  - Rate limiting
  - CORS configuration

Authentication Methods:
  - Password (bcrypt)
  - OAuth (Google, GitHub)
  - TOTP (MFA)
  - Passkey (WebAuthn)
  - Role-based access control
```

---

## Part 2: Planned Feature Roadmap

### Phase 1-5: Interface Types (13 Days) - Foundation

**Status:** Concept Complete, Ready for Implementation

**Three Interface Types:**

**1. Full-Tunnel Server Interface:**
```yaml
Purpose: Road-warrior VPN for mobile clients
Configuration:
  - Server AllowedIPs: x.x.x.x/32 per peer (single IP)
  - Client AllowedIPs: 0.0.0.0/0, ::/0 (full tunnel)
  - NAT: IPv4 MASQUERADE enabled automatically
  - Use case: Remote workers, mobile devices

Automatic Features:
  - iptables MASQUERADE rule generation
  - FORWARD rules for all traffic
  - sysctl IP forwarding setup
  - DNS server configuration
```

**2. Site-to-Site Routing Interface:**
```yaml
Purpose: Network-to-network routing without IPv4 NAT
Configuration:
  - AllowedIPs: Specific networks (e.g., 10.10.10.0/24)
  - NAT: IPv6 MASQUERADE only (private to public IPv6)
  - IPv4: Pure routing, NO source NAT
  - Use case: Branch office connections, datacenter links

Automatic Features:
  - FORWARD rules only (no MASQUERADE)
  - IPv6 NAT for dual-stack
  - Static route configuration
  - Network isolation support
```

**3. Overlay Network Interface (Future):**
```yaml
Purpose: Complex topologies with multi-hop capability
Configuration:
  - Linked interface pairs
  - Multi-hop routing support
  - Mesh network foundation
  - Conditional NAT based on topology

Future Capabilities:
  - NAT hole punching
  - DERP relay server support
  - Custom Go client for single-NIC devices
  - wg-amnezia obfuscation (optional)
```

**Implementation Tasks:**
- Phase 1: Domain model with InterfaceType constants (3 days)
- Phase 2: Configuration generation for types (3 days)
- Phase 3: API validation layer (2 days)
- Phase 4: Frontend UI with type selector (3 days)
- Phase 5: Testing and documentation (2 days)

**Deliverables:**
- Automatic NAT configuration based on type
- Type-specific PostUp/PostDown script generation
- Frontend interface type selection wizard
- Comprehensive test coverage
- User and developer documentation

**Related Documentation:**
- [Interface Types Concept](WIREGUARD_INTERFACE_TYPES.md)

---

### Phase 6: Peer Management Enhancements (7-10 Days)

**Priority:** HIGH
**Dependencies:** Phase 1-5 (Interface Types)

#### 6.1 QR Code Configuration Sharing (2-3 Days)

**Problem Statement:**
- Mobile client onboarding is manual and error-prone
- Copy-paste of configuration text is cumbersome
- Keys and endpoints must be manually entered
- High barrier to entry for non-technical users

**Solution:**
```yaml
Workflow:
  1. Admin clicks "Add Mobile Device" in dashboard
  2. Backend generates complete peer configuration
  3. Frontend displays configuration as QR code
  4. User scans QR code in WireGuard mobile app
  5. Connection established instantly (5 seconds total)

Technical Implementation:
  Backend:
    - Generate complete WireGuard .conf
    - Include PrivateKey, Address, DNS, Peer section
    - Base64 encode for QR compatibility
    - Store peer in database
    - Return configuration ID

  Frontend:
    - Display QR code using qrcode.js library
    - Show configuration as text (optional copy)
    - Provide "Download .conf" button
    - Revoke/regenerate capability
    - Configuration expiry timer

Security:
  - QR codes expire after configurable time (default 10 minutes)
  - One-time scan enforcement (optional)
  - Audit log for configuration generation
  - Rate limiting for QR generation
  - IP-based access control
```

**Generated Configuration Example:**
```ini
[Interface]
PrivateKey = cGtKJVc9aE5vRXBNcm1zOWJHVnlNUT09
Address = 10.8.0.5/32
DNS = 1.1.1.1, 1.0.0.1

[Peer]
PublicKey = server_public_key_here
Endpoint = vpn.company.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

**File Locations:**
- `cmd/gateway/peer_config_api.go` (NEW - config generation)
- `frontend/src/components/peers/PeerQRCode.vue` (NEW - QR display)
- `frontend/src/views/peers/AddPeerModal.vue` (UPDATE - QR integration)

#### 6.2 Bulk Peer Operations (3-4 Days)

**Problem Statement:**
- Adding 100 peers individually is time-consuming
- No CSV import for bulk provisioning
- Batch operations (enable/disable/delete) not possible
- No automated peer lifecycle management

**Solution:**
```yaml
CSV Import:
  Format: "name,allowed_ips,endpoint,keepalive"
  Example: "user1,10.8.0.10/32,,25"
  Validation: Pre-import validation with error report
  Features:
    - Automatic key generation
    - IP pool allocation
    - Configuration generation
    - Bulk QR code generation

Batch Operations:
  - Enable/disable multiple peers
  - Delete multiple peers
  - Update AllowedIPs for peer groups
  - Regenerate keys for compromised peers
  - Bulk configuration export

Peer Templates:
  - Pre-configured AllowedIPs patterns
  - Peer group templates (Office, Remote, Mobile)
  - Automatic IP allocation from pool
  - Default keepalive and DNS settings
```

**Implementation Effort:** 3-4 days

#### 6.3 Peer Configuration Preview & Validation (2-3 Days)

**Problem Statement:**
- Faulty peer configs only detected at connection failure
- No preview of final .conf before deployment
- AllowedIPs conflicts not detected
- IP pool exhaustion warnings missing

**Solution:**
```yaml
Pre-Deployment Validation:
  - AllowedIPs overlap detection
  - IP pool exhaustion warning
  - Endpoint reachability check
  - Port conflict detection
  - DNS server validation

Configuration Preview:
  - Show generated .conf file before save
  - Syntax highlighting for readability
  - Edit capability before finalize
  - Diff view for configuration updates
  - Side-by-side comparison for changes
```

**Implementation Effort:** 2-3 days

---

### Phase 7: Kill Switch / Network Lock (3-4 Days)

**Priority:** CRITICAL
**Status:** Missing (Essential Security Feature)

**Problem Statement:**
- VPN disconnect exposes real IP address
- Privacy leak during connection drops
- No automatic protection mechanism
- Users remain exposed without knowing

**Solution:**
```yaml
Kill Switch Modes:
  Automatic:
    Description: Block all traffic when VPN down
    Implementation: iptables lockdown on interface down
    Activation: Automatic on VPN disconnection

  Manual:
    Description: User enables/disables manually
    Implementation: UI toggle with instant application
    Persistence: Survives reboot via systemd

  Application-Specific:
    Description: Kill switch for specific applications
    Implementation: cgroup-based routing + blocking
    Use case: Only protect sensitive applications

Technical Implementation:
  Firewall Rules:
    Default Policy: DROP all OUTPUT traffic

    Exceptions:
      - Allow loopback (127.0.0.0/8)
      - Allow local network (10.0.0.0/8, 192.168.0.0/16)
      - Allow VPN server IP (for reconnection)
      - Allow DHCP (ports 67,68)
      - Allow DNS to configured servers

    Active VPN:
      - Allow OUTPUT through wg0
      - Allow related/established connections

    VPN Down:
      - Block all other OUTPUT
      - Allow only reconnection attempts

  Monitoring:
    - VPN interface state monitoring
    - Automatic rule application on state change
    - Notification on kill switch activation
    - Emergency bypass capability

  Persistence:
    - Rules survive reboot (systemd service)
    - Auto-enable on system start
    - Configuration in /etc/privycs/killswitch.conf
```

**iptables Rules Example:**
```bash
# Kill Switch Active (VPN down)
iptables -P OUTPUT DROP  # Default deny

# Allow loopback
iptables -A OUTPUT -o lo -j ACCEPT

# Allow local networks
iptables -A OUTPUT -d 10.0.0.0/8 -j ACCEPT
iptables -A OUTPUT -d 192.168.0.0/16 -j ACCEPT
iptables -A OUTPUT -d 172.16.0.0/12 -j ACCEPT

# Allow VPN server (reconnection)
iptables -A OUTPUT -d $VPN_SERVER_IP -p udp --dport 51820 -j ACCEPT

# Allow DNS to configured servers
iptables -A OUTPUT -d $DNS_SERVER -p udp --dport 53 -j ACCEPT

# Allow DHCP
iptables -A OUTPUT -p udp --dport 67:68 -j ACCEPT

# VPN Connected State
iptables -A OUTPUT -o wg0 -j ACCEPT
iptables -A OUTPUT -m state --state RELATED,ESTABLISHED -j ACCEPT
```

**Configuration (NO Hardcoding):**
```go
type KillSwitchConfig struct {
    Enabled            bool     `yaml:"enabled"`
    VPNServerIPs       []string `yaml:"vpn_server_ips"`      // From config
    AllowedDNSServers  []string `yaml:"allowed_dns_servers"` // From config
    AllowLocalNetwork  bool     `yaml:"allow_local_network"`
    EmergencyBypassKey string   `yaml:"emergency_bypass_key"` // Secret for bypass
}
```

**Implementation Effort:** 3-4 days

**File Locations:**
- `internal/vpn-service/domain/entities/kill_switch.go` (NEW)
- `internal/vpn-service/infrastructure/system/kill_switch_manager.go` (NEW)
- `cmd/agent/kill_switch_service.go` (NEW - systemd service)

---

### Phase 8: DNS Leak Protection (2 Days)

**Priority:** CRITICAL
**Status:** Missing (Essential Privacy Feature)

**Problem Statement:**
- DNS queries bypass VPN tunnel and go directly to ISP
- ISP can track browsing history via DNS logs
- Privacy completely compromised despite VPN connection
- Most users unaware of the leak

**Solution:**
```yaml
DNS Leak Prevention Methods:
  DNS Hijacking:
    Description: Force all DNS through VPN tunnel
    Implementation: iptables DNAT to VPN DNS

  DNS Blocking:
    Description: Block direct DNS to non-VPN servers
    Implementation: iptables DROP non-VPN DNS

  DNS Validation:
    Description: Verify DNS queries go through VPN
    Implementation: Periodic DNS leak testing

Technical Implementation:
  iptables Rules:
    # Redirect all DNS to VPN DNS
    - "iptables -t nat -A OUTPUT -p udp --dport 53 ! -o wg0 -j DNAT --to-destination $VPN_DNS:53"
    - "iptables -t nat -A OUTPUT -p tcp --dport 53 ! -o wg0 -j DNAT --to-destination $VPN_DNS:53"

    # Block direct DNS queries (fallback)
    - "iptables -A OUTPUT -p udp --dport 53 ! -o wg0 ! -d $VPN_DNS -j DROP"
    - "iptables -A OUTPUT -p tcp --dport 53 ! -o wg0 ! -d $VPN_DNS -j DROP"

  DNS Configuration:
    - Set DNS in WireGuard config (DNS = $VPN_DNS)
    - Update /etc/resolv.conf protection
    - systemd-resolved configuration
    - NetworkManager integration

  Validation:
    - Periodic DNS leak test (dnsleaktest.com API)
    - Alert on DNS leak detection
    - Dashboard indicator: "DNS Protected"
    - Automatic remediation
```

**Configuration Example:**
```bash
# VPN DNS servers (from config)
VPN_DNS="10.8.0.1"
VPN_INTERFACE="wg0"

# Redirect all DNS to VPN DNS
iptables -t nat -A OUTPUT -p udp --dport 53 ! -o $VPN_INTERFACE -j DNAT --to-destination $VPN_DNS:53
iptables -t nat -A OUTPUT -p tcp --dport 53 ! -o $VPN_INTERFACE -j DNAT --to-destination $VPN_DNS:53

# Block any DNS that didn't get redirected
iptables -A OUTPUT -p udp --dport 53 ! -o $VPN_INTERFACE ! -d $VPN_DNS -j DROP
iptables -A OUTPUT -p tcp --dport 53 ! -o $VPN_INTERFACE ! -d $VPN_DNS -j DROP
```

**Configuration (NO Hardcoding):**
```go
type DNSLeakProtection struct {
    Enabled          bool     `yaml:"enabled"`
    VPNDNSServers    []string `yaml:"vpn_dns_servers"`    // From config
    VPNInterface     string   `yaml:"vpn_interface"`       // From config
    BlockDirectDNS   bool     `yaml:"block_direct_dns"`
    PeriodicTesting  bool     `yaml:"periodic_testing"`
}
```

**Implementation Effort:** 2 days

**File Locations:**
- `internal/vpn-service/infrastructure/system/dns_leak_protection.go` (NEW)
- `cmd/agent/dns_leak_test.go` (NEW - periodic testing)

---

### Phase 9: Automatic Server Selection (4-5 Days)

**Priority:** HIGH
**Status:** Missing (Essential UX Feature)

**Problem Statement:**
- Users must manually guess the "best" server
- No latency information available
- No load balancing between servers
- Sub-optimal performance

**Solution:**
```yaml
Server Selection Metrics:
  Latency (40% weight):
    Method: ICMP ping + WireGuard handshake time
    Target: < 50ms excellent, < 100ms good, > 200ms poor

  Bandwidth (30% weight):
    Method: Short bandwidth test (1-2 MB download)
    Target: > 100 Mbps excellent, > 50 Mbps good

  Server Load (20% weight):
    Method: Current peer count / max capacity
    Target: < 50% excellent, < 75% good, > 90% poor

  Geographic Distance (10% weight):
    Method: User location to server location
    Target: Same country excellent, same continent good

Algorithm:
  Scoring: Weighted score calculation (0-100)
  Threshold: Only servers with score > 70/100
  Fallback: Manual selection if no good server
  Update Frequency: Every 5 minutes background check

Technical Implementation:
  Health Check Service:
    - Background service testing all servers
    - Every 5 minutes health check
    - Cache results for fast selection
    - Real-time updates on server changes

  Latency Measurement:
    - ICMP ping to server endpoint
    - WireGuard handshake measurement
    - TCP connect time (fallback)

  Bandwidth Test:
    - Download small file from server
    - Measure throughput
    - Abort after 2 seconds

  Server Metadata:
    - Current peer count
    - Server capacity (max peers)
    - Server geographic location
    - Server features (port forwarding, multi-hop)

  UI Integration:
    - "Connect to Best Server" button
    - Server list with score badges
    - Real-time latency display
    - Server load indicator
```

**Score Calculation (NO Hardcoding):**
```go
type ServerScore struct {
    LatencyScore    float64 // 0-100 (lower latency = higher score)
    BandwidthScore  float64 // 0-100 (higher bandwidth = higher score)
    LoadScore       float64 // 0-100 (lower load = higher score)
    GeoScore        float64 // 0-100 (closer = higher score)
    TotalScore      float64 // Weighted average
}

func calculateServerScore(server *Server, userLocation Location, config *Config) ServerScore {
    // Latency score (inverted - lower is better)
    latencyScore := 100 - (server.AvgLatencyMs / config.MaxLatencyMs * 100)

    // Bandwidth score (higher is better)
    bandwidthScore := (server.AvgBandwidthMbps / config.MaxBandwidthMbps) * 100

    // Load score (inverted - lower load is better)
    loadScore := 100 - ((float64(server.CurrentPeers) / float64(server.MaxPeers)) * 100)

    // Geo score (closer is better)
    distance := calculateDistance(userLocation, server.Location)
    geoScore := 100 - (distance / config.MaxDistanceKm * 100)

    // Weighted total (weights from config, NOT hardcoded)
    total := (latencyScore * config.LatencyWeight +
              bandwidthScore * config.BandwidthWeight +
              loadScore * config.LoadWeight +
              geoScore * config.GeoWeight) /
             (config.LatencyWeight + config.BandwidthWeight + config.LoadWeight + config.GeoWeight)

    return ServerScore{
        LatencyScore:   latencyScore,
        BandwidthScore: bandwidthScore,
        LoadScore:      loadScore,
        GeoScore:       geoScore,
        TotalScore:     total,
    }
}
```

**Implementation Effort:** 4-5 days

**File Locations:**
- `internal/vpn-service/domain/entities/server_score.go` (NEW)
- `cmd/gateway/server_health_service.go` (NEW - background health checks)
- `frontend/src/components/servers/AutoSelectButton.vue` (NEW)
- `frontend/src/components/servers/ServerScoreBadge.vue` (NEW)

---

### Phase 10: Multi-Hop VPN (10-15 Days)

**Priority:** HIGH
**Status:** Planned (Advanced Privacy Feature)
**Dependencies:** Phase 1-5 (Interface Types - Overlay Network)

**Problem Statement:**
- Single VPN server knows both source AND destination
- Privacy concern for high-security use cases
- No layered encryption available
- Cannot route through multiple jurisdictions

**Solution:**
```yaml
Multi-Hop Concept: Traffic through 2-3 VPN servers sequentially

Two-Hop Architecture:
  Flow: Client → VPN Server 1 → VPN Server 2 → Internet
  Privacy: Server 1 knows client IP, Server 2 knows destination
  Use Case: Standard multi-hop for enhanced privacy

Three-Hop Architecture:
  Flow: Client → Server 1 → Server 2 → Server 3 → Internet
  Privacy: Maximum privacy, no single server knows both
  Use Case: Journalist, activist, high-security scenarios

Technical Implementation:
  WireGuard Chaining:
    Server 1 Configuration:
      - Normal server interface
      - Has peer: Server 2
      - AllowedIPs from Server 2: 0.0.0.0/0
      - Routes all traffic to Server 2

    Server 2 Configuration:
      - Routing interface (no NAT on Server 1 → 2)
      - Has peer: Server 1
      - Final NAT to Internet
      - Exit point

    Client Configuration:
      - Connect to Server 1 only
      - Server 1 forwards to Server 2 transparently
      - Transparent to client

  Automatic Configuration:
    - UI: "Add Hop" button on interface
    - Backend: Create linked interface on Server 1
    - Backend: Configure routing to Server 2
    - Automatic peer creation between servers

  Routing Logic:
    Server 1:
      - PostUp = ip route add 0.0.0.0/0 dev wg-server2
      - No NAT on server1 (pure forwarding)

    Server 2:
      - PostUp = iptables -t nat -A POSTROUTING -j MASQUERADE
      - Final exit point
```

**Multi-Hop Configuration Example:**
```yaml
# Client Configuration (unchanged)
[Interface]
PrivateKey = client_key
Address = 10.8.0.2/32

[Peer]
PublicKey = server1_pubkey
Endpoint = server1.vpn.com:51820
AllowedIPs = 0.0.0.0/0

# Server 1 Configuration (Hop 1)
[Interface]
PrivateKey = server1_key
Address = 10.8.0.1/24
ListenPort = 51820

[Peer]  # Client
PublicKey = client_pubkey
AllowedIPs = 10.8.0.2/32

[Peer]  # Server 2 (next hop)
PublicKey = server2_pubkey
Endpoint = server2.vpn.com:51821
AllowedIPs = 0.0.0.0/0  # Route all to Server 2

# Server 2 Configuration (Hop 2 - Exit)
[Interface]
PrivateKey = server2_key
Address = 10.9.0.1/24
ListenPort = 51821
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE

[Peer]  # Server 1
PublicKey = server1_pubkey
AllowedIPs = 10.8.0.0/24  # Accept from Server 1 network
```

**Configuration (NO Hardcoding):**
```go
type MultiHopConfig struct {
    Enabled       bool              `json:"enabled"`
    HopSequence   []HopServer       `json:"hop_sequence"`   // From config
    MaxHops       int               `json:"max_hops"`       // From config (limit)
    AutoConfigure bool              `json:"auto_configure"` // Backend generates configs
}

type HopServer struct {
    ServerID      string `json:"server_id"`
    AgentID       string `json:"agent_id"`
    InterfaceName string `json:"interface_name"`
    HopNumber     int    `json:"hop_number"` // 1, 2, 3
    IsExit        bool   `json:"is_exit"`    // Last hop does NAT
}
```

**Implementation Effort:** 10-15 days

**File Locations:**
- `internal/vpn-service/domain/entities/multi_hop.go` (NEW)
- `internal/vpn-service/application/usecases/create_multi_hop.go` (NEW)
- `cmd/gateway/multi_hop_api.go` (NEW)
- `frontend/src/components/interfaces/MultiHopBuilder.vue` (NEW)

---

### Phase 11: Split Tunneling (7-10 Days)

**Priority:** MEDIUM-HIGH
**Status:** Missing (Power User Feature)

**Problem Statement:**
- All-or-nothing VPN routing
- Local services unreachable when VPN active
- Performance hit for local traffic
- No flexibility for application-specific routing

**Solution:**
```yaml
Split Tunneling Modes:
  Application-Based:
    Description: Route specific applications through VPN
    Example: Browser → VPN, Netflix → Direct
    Implementation: cgroup v2 based routing

  Domain-Based:
    Description: Route specific domains through VPN
    Example: *.work.com → VPN, *.netflix.com → Direct
    Implementation: DNS interceptor + routing

  IP-Based:
    Description: Route specific IP ranges
    Example: 10.0.0.0/8 → Direct, 0.0.0.0/0 → VPN
    Implementation: Standard routing table

Technical Implementation:
  cgroup Routing:
    Setup:
      - Create cgroup for VPN traffic
      - Create cgroup for direct traffic
      - iptables MARK based on cgroup
      - ip rule + ip route for marked packets

    Application Assignment:
      - Launch app in VPN cgroup: cgexec -g net_cls:vpn firefox
      - Launch app in direct cgroup: cgexec -g net_cls:direct netflix

    Automatic Assignment:
      - Process monitoring service
      - Automatic cgroup assignment based on rules
      - UI configuration of app rules

  DNS-Based Routing:
    - DNS proxy intercepts queries
    - Domain → VPN or Direct mapping
    - Automatic IP route injection
    - Cache for performance
```

**cgroup Routing Example:**
```bash
# Create cgroups
cgcreate -g net_cls:vpn
cgcreate -g net_cls:direct

# Set classid (mark)
echo 100 > /sys/fs/cgroup/net_cls/vpn/net_cls.classid
echo 200 > /sys/fs/cgroup/net_cls/direct/net_cls.classid

# iptables mark based on cgroup
iptables -t mangle -A OUTPUT -m cgroup --cgroup 100 -j MARK --set-mark 100
iptables -t mangle -A OUTPUT -m cgroup --cgroup 200 -j MARK --set-mark 200

# Routing tables
ip rule add fwmark 100 table 100  # VPN traffic
ip rule add fwmark 200 table 200  # Direct traffic

ip route add default dev wg0 table 100      # VPN route
ip route add default via <gateway> table 200 # Direct route

# Launch application in cgroup
cgexec -g net_cls:vpn /usr/bin/firefox
```

**Configuration (NO Hardcoding):**
```go
type SplitTunnelConfig struct {
    Enabled         bool                `yaml:"enabled"`
    Mode            SplitTunnelMode     `yaml:"mode"` // app, domain, ip
    Rules           []SplitTunnelRule   `yaml:"rules"` // From config
    DefaultRoute    string              `yaml:"default_route"` // "vpn" or "direct"
}

type SplitTunnelRule struct {
    Type        string   `yaml:"type"`        // "application", "domain", "ip"
    Match       string   `yaml:"match"`       // App path, domain pattern, IP range
    Route       string   `yaml:"route"`       // "vpn" or "direct"
    Description string   `yaml:"description"` // User-friendly name
}
```

**Implementation Effort:** 7-10 days

**File Locations:**
- `internal/vpn-service/domain/entities/split_tunnel.go` (NEW)
- `internal/vpn-service/infrastructure/system/split_tunnel_manager.go` (NEW)
- `cmd/agent/split_tunnel_service.go` (NEW)
- `frontend/src/components/settings/SplitTunnelConfig.vue` (NEW)

---

### Phase 12: Connection Profiles / Smart Connect (6-8 Days)

**Priority:** MEDIUM
**Status:** Missing (Convenience Feature)

**Problem Statement:**
- Manual VPN connect/disconnect on different networks
- Security risk (forget to connect on untrusted WiFi)
- Inconvenient for frequent location changes
- No network-aware automation

**Solution:**
```yaml
Connection Profiles Concept:
  Automatic VPN based on network context

Profile Types:
  Trusted Network:
    SSID: "HomeWiFi"
    Action: disconnect  # No VPN needed at home

  Untrusted Network:
    SSID: "Starbucks_WiFi"
    Action: auto_connect  # Always connect on public WiFi
    Server: auto_select   # Or specific server

  Work Network:
    SSID: "CompanyWiFi"
    Action: connect
    Server: work_vpn_server
    Split Tunnel: true  # Enable split tunneling at work

  Mobile Data:
    Carrier: any
    Action: connect
    Server: nearest

Technical Implementation:
  Network Detection:
    - WiFi SSID monitoring (NetworkManager integration)
    - Carrier detection for mobile data
    - IP range detection (alternative to SSID)
    - Gateway MAC address fingerprinting

  Action Engine:
    - Profile matching on network change
    - Automatic VPN connect/disconnect
    - Notification to user
    - Override capability (manual control)

  Security:
    - Encrypted profile storage
    - Per-user profiles
    - Audit log of automatic connections
```

**Configuration Example:**
```yaml
connection_profiles:
  - name: "Home WiFi"
    match:
      type: "ssid"
      value: "HomeWiFi_5G"
    action: "disconnect"
    priority: 10

  - name: "Coffee Shop"
    match:
      type: "ssid"
      pattern: ".*Starbucks.*"  # Regex matching
    action: "connect"
    server: "auto_select"
    kill_switch: true
    priority: 20

  - name: "Work Network"
    match:
      type: "ip_range"
      value: "192.168.1.0/24"
    action: "connect"
    server: "work_vpn"
    split_tunnel: true  # Enable split tunneling at work
    priority: 30

  - name: "Mobile Data"
    match:
      type: "connection_type"
      value: "mobile"
    action: "connect"
    server: "nearest"
    priority: 5
```

**Configuration (NO Hardcoding):**
```go
type ConnectionProfile struct {
    Name        string          `yaml:"name"`
    Match       ProfileMatch    `yaml:"match"`      // From config
    Action      ProfileAction   `yaml:"action"`     // connect/disconnect
    ServerID    string          `yaml:"server_id"`  // "auto_select" or specific
    KillSwitch  bool            `yaml:"kill_switch"`
    SplitTunnel bool            `yaml:"split_tunnel"`
    Priority    int             `yaml:"priority"`   // Higher = more specific
}

type ProfileMatch struct {
    Type    string `yaml:"type"`    // ssid, ip_range, connection_type
    Value   string `yaml:"value"`   // Exact match
    Pattern string `yaml:"pattern"` // Regex pattern (optional)
}
```

**Implementation Effort:** 6-8 days

**File Locations:**
- `internal/vpn-service/domain/entities/connection_profile.go` (NEW)
- `cmd/agent/network_monitor_service.go` (NEW)
- `frontend/src/components/settings/ConnectionProfiles.vue` (NEW)

---

### Phase 13: Advanced Security Features (8-12 Days)

#### 13.1 WebRTC Leak Protection (4-5 Days)

**Problem Statement:**
- WebRTC APIs leak real IP address despite VPN
- Browser-based video calls expose IP
- No system-level protection mechanism
- Most users unaware of the vulnerability

**Solution:**
```yaml
WebRTC Protection:
  Browser Extension:
    - Chrome/Firefox extension
    - Block WebRTC IP enumeration
    - Proxy WebRTC through VPN
    - Configurable policies

  System Level:
    - Block STUN servers (iptables)
    - Force WebRTC through SOCKS proxy
    - Network policy enforcement
```

**Implementation Effort:** 4-5 days (Browser extension required)

#### 13.2 Traffic Obfuscation (7-10 Days)

**Problem Statement:**
- Deep Packet Inspection (DPI) detects WireGuard
- VPN blocking in restrictive countries
- Corporate firewall blocks VPN protocols
- Protocol fingerprinting enables censorship

**Solution:**
```yaml
Obfuscation Methods:
  wg-amnezia:
    Modes:
      - "jc: Junk traffic padding"
      - "jh: Header modification"
      - "jm: MTU manipulation"

    Implementation:
      - wg-amnezia binary integration
      - Per-interface obfuscation settings
      - Performance impact monitoring

  HTTPS Masquerading:
    - Tunnel looks like HTTPS traffic
    - TLS handshake simulation
    - HTTP/2 framing
```

**Implementation Effort:** 7-10 days

#### 13.3 Port Forwarding (5-6 Days)

**Problem Statement:**
- Incoming connections blocked behind VPN
- BitTorrent seeding impossible
- Gaming server hosting not possible
- Self-hosted services inaccessible

**Solution:**
```yaml
Port Forwarding Modes:
  Static:
    - Fixed port assignment per peer
    - External port 12345 → Client 10.8.0.2:12345

  Dynamic:
    - Automatic port assignment from pool
    - UPnP-like experience
    - Port lease with expiry

Implementation:
  - iptables DNAT rules
  - Port pool management
  - Conflict detection
  - UI for port request/release
```

**Implementation Effort:** 5-6 days

---

## Part 3: Feature Priority Matrix

### Immediate Priorities (Essential for Competitive VPN)

```yaml
Must-Have First (24-30 Days):
  - Interface Types (Phase 1-5): 13 days
  - QR Code Setup (Phase 6.1): 2-3 days
  - Kill Switch (Phase 7): 3-4 days
  - DNS Leak Protection (Phase 8): 2 days
  - Auto Server Selection (Phase 9): 4-5 days

Total: 24-30 days for "Competitive VPN Platform"

High Priority Next (25-35 Days):
  - Multi-Hop VPN (Phase 10): 10-15 days
  - Bulk Peer Operations (Phase 6.2): 3-4 days
  - Split Tunneling (Phase 11): 7-10 days
  - Peer Config Preview (Phase 6.3): 2-3 days

Nice to Have (15-25 Days):
  - Connection Profiles (Phase 12): 6-8 days
  - WebRTC Protection (Phase 13.1): 4-5 days
  - Port Forwarding (Phase 13.3): 5-6 days
  - Obfuscation (Phase 13.2): 7-10 days
```

### Feature Comparison: Privycs vs Competition

| Feature | Privycs (Current) | After Phase 1-9 | After Phase 10-13 | NordVPN | ProtonVPN | ExpressVPN |
|---------|-------------------|-----------------|-------------------|---------|-----------|------------|
| Interface Types | No | Yes | Yes | N/A | N/A | N/A |
| QR Code Setup | No | Yes | Yes | Yes | Yes | Yes |
| Kill Switch | No | Yes | Yes | Yes | Yes | Yes |
| DNS Protection | No | Yes | Yes | Yes | Yes | Yes |
| Auto Server Selection | No | Yes | Yes | Yes | Yes | Yes |
| Multi-Hop VPN | No | No | Yes | Yes | Yes | No |
| Split Tunneling | No | No | Yes | Yes | Yes | Yes |
| Connection Profiles | No | No | Yes | Yes | No | Yes |
| Port Forwarding | No | No | Yes | No | Yes | No |
| Traffic Obfuscation | No | No | Yes | Yes | Yes | No |
| **Threat Intelligence** | **Yes (UNIQUE)** | **Yes** | **Yes** | No | No | No |
| **IDS Integration** | **Yes (UNIQUE)** | **Yes** | **Yes** | No | No | No |
| **Enterprise Management** | **Yes (UNIQUE)** | **Yes** | **Yes** | No | No | No |
| **4-Layer Routing** | **Yes (UNIQUE)** | **Yes** | **Yes** | No | No | No |

---

## Part 4: Success Metrics

### Key Performance Indicators

```yaml
User Experience:
  - Mobile onboarding time < 30 seconds (QR codes)
  - Server selection time < 5 seconds (auto-select)
  - Zero manual firewall configuration
  - Connection establishment < 2 seconds

Security:
  - Zero DNS leaks detected in testing
  - Kill switch activation < 100ms
  - 100% audit trail coverage
  - No IP leaks during VPN failure

Performance:
  - Multi-hop latency overhead < 20ms per hop
  - Split tunneling overhead < 5% CPU
  - Auto-select accuracy > 90%
  - VPN throughput > 1 Gbps on gigabit connections

Adoption:
  - 80%+ users use QR codes for mobile setup
  - 60%+ users enable kill switch
  - 40%+ users configure split tunneling
  - 30%+ users use multi-hop VPN
```

---

## Part 5: Implementation Timeline

### Recommended Implementation Order

**Milestone 1: Foundation (13 Days)**
- Phase 1-5: Interface Types
- Deliverable: Three interface types functional

**Milestone 2: Essential Security (7-9 Days)**
- Phase 7: Kill Switch
- Phase 8: DNS Leak Protection
- Deliverable: Privacy-ready VPN

**Milestone 3: User Experience (7-8 Days)**
- Phase 6.1: QR Code Sharing
- Phase 9: Auto Server Selection
- Deliverable: Mobile-friendly, easy setup

**Milestone 4: Advanced Routing (10-15 Days)**
- Phase 10: Multi-Hop VPN
- Deliverable: High-privacy routing

**Milestone 5: Power User Features (13-18 Days)**
- Phase 6.2: Bulk Peer Operations
- Phase 11: Split Tunneling
- Phase 12: Connection Profiles
- Deliverable: Professional-grade features

**Total Timeline: 50-63 Days for "Best-in-Class VPN"**

---

## Part 6: Competitive Positioning

### What Makes Privycs the Best VPN Platform?

**After Full Roadmap Implementation:**

**Foundation (UNIQUE):**
- Unified Threat Intelligence Dashboard
- Suricata IDS + CrowdSec Integration
- Enterprise Management Platform
- 4-Layer Routing Architecture

**Essential VPN Features (Competitive Parity):**
- Interface Types (Server, Routing, Overlay)
- QR Code Mobile Setup
- Kill Switch / Network Lock
- DNS Leak Protection
- Automatic Server Selection

**Advanced Features (Market Differentiators):**
- Multi-Hop VPN (Privacy-focused routing)
- Split Tunneling (Application/Domain/IP flexibility)
- Connection Profiles (Network-aware automation)
- Threat Intelligence + VPN in ONE platform

**Enterprise-Grade Quality:**
- Clean Architecture compliance
- 80%+ test coverage goal
- Zero hardcoding (all configuration-driven)
- Comprehensive audit logging
- Security-first design

**Competitive Formula:**
```
Privycs = NordVPN + ProtonVPN + Suricata IDS + Enterprise Management + Advanced Routing
```

**Unique Selling Points:**
1. ONLY VPN with integrated threat intelligence
2. ONLY VPN with Suricata IDS integration
3. ONLY VPN with enterprise multi-agent architecture
4. ONLY VPN with 4-layer routing for complex topologies
5. Clean Architecture + 80%+ test coverage (better than commercial VPNs)

---

## Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - Complete system architecture
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - Current VPN capabilities
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Interface specifications
- [Routing Architecture](ROUTING_CONCEPTS.md) - 4-layer routing system
- [Threat Detection](THREAT_DETECTION.md) - Security integration
- [Installation Guide](INSTALLATION_GUIDE.md) - Deployment procedures

---

**Version:** 1.0.0
**Last Updated:** October 23, 2025
**Status:** Strategic Planning Document

This roadmap transforms Privycs from a solid VPN management platform into a best-in-class VPN solution with unique competitive advantages and enterprise-grade quality.
