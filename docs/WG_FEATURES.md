# WireGuard Features Roadmap - Privycs VPN Platform

**Dokument-Version:** 1.0.0
**Datum:** 22. Oktober 2025
**Status:** Feature Planning & Roadmap
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## Executive Summary

Dieses Dokument definiert die Feature-Roadmap für Privycs WireGuard VPN Platform, um vom aktuellen Stand zur "Best-in-Class VPN Solution" zu werden.

**Aktuelle Stärken (Unique Competitive Advantages):**
- ✅ Unified Threat Intelligence (Suricata IDS + CrowdSec)
- ✅ Enterprise Management Dashboard
- ✅ Real-time Threat Taxonomy & Geo-blocking
- ✅ Multi-agent Architecture
- ✅ Clean Architecture mit 80%+ Test Coverage

**Feature-Roadmap Übersicht:**
1. **Interface Types** (Phase 1-5) - Foundation für alle weiteren Features
2. **Peer Management** (Phase 6) - QR Code Sharing, Bulk Operations
3. **Essential Security** (Phase 7-9) - Kill Switch, DNS Protection, Auto-Selection
4. **Overlay Networks** (Phase 10+) - Multi-Hop, Mesh, Linked Interfaces
5. **Power User Features** (Phase 11+) - Split Tunneling, Connection Profiles
6. **Advanced Security** (Phase 12+) - Obfuscation, WebRTC Protection

---

## Part 1: Implemented Features (Current State)

### 1.1 Core VPN Functionality ✅

**Status: PRODUKTIV**

```yaml
IMPLEMENTED_CORE:
  wireguard_interface_management:
    - Interface CRUD operations
    - Configuration file generation
    - systemd service integration
    - Key generation (Curve25519)
    - Real-time status monitoring

  peer_management:
    - Peer CRUD operations
    - AllowedIPs configuration
    - Endpoint management
    - Persistent keepalive
    - Handshake tracking
    - Traffic statistics

  firewall_integration:
    - iptables NAT rules
    - FORWARD rules
    - IPv4/IPv6 support
    - IP forwarding configuration
    - sysctl persistence

  monitoring:
    - Real-time metrics
    - Traffic statistics
    - Connection status
    - Health scores
    - WebSocket live updates
```

### 1.2 Enterprise Management ✅

**Status: PRODUKTIV**

```yaml
IMPLEMENTED_ENTERPRISE:
  dashboard:
    - Centralized interface management
    - Multi-agent support
    - Real-time status display
    - Traffic analytics
    - Threat intelligence integration

  security_integration:
    - Suricata IDS integration
    - CrowdSec ban management
    - Geo-blocking
    - Threat taxonomy (6 domains)
    - Auto-ban capabilities

  api:
    - RESTful API endpoints
    - WebSocket support
    - Authentication (JWT)
    - Role-based access control
```

---

## Part 2: Planned Feature Roadmap

### Phase 1-5: Interface Types (13 Tage) - IN PROGRESS

**Status:** Konzept fertig, bereit für Implementierung

**Beschreibung:** Drei Interface-Typen mit spezifischen Routing/NAT Verhaltensweisen

**Features:**
1. **Full-Tunnel Server Interface**
   - Mobile clients mit 0.0.0.0/0, ::/0 AllowedIPs
   - IPv4 NAT (MASQUERADE) automatisch
   - Full tunnel traffic routing

2. **Site-to-Site Routing Interface**
   - Spezifische Netzwerk-Routen ohne IPv4 NAT
   - IPv6 NAT für private → public IPv6
   - Ingress/Egress routing

3. **Overlay Network Interface** (Zukunft)
   - Multi-Hop routing capability
   - Linked interface pairs
   - Mesh network foundation

**Deliverables:**
- Domain model mit InterfaceType constants
- Automatic NAT configuration based on type
- Type-specific PostUp/PostDown generation
- Frontend type selector mit visual guidance
- API validation für interface types

**Details:** Siehe `WIREGUARD_INTERFACE_TYPES_CONCEPT.md`

---

### Phase 6: Peer Management Enhancements (7-10 Tage)

**Priority:** HIGH
**Dependencies:** Phase 1-5 (Interface Types)

#### 6.1 QR Code Configuration Sharing ⭐⭐⭐⭐⭐

**Problem:**
- Mobile client onboarding ist manuell und fehleranfällig
- Copy-paste von configuration text ist umständlich
- Keys und endpoints müssen manuell eingegeben werden

**Solution:**
```yaml
QR_CODE_SHARING:
  use_case: "Instant mobile client setup in 5 seconds"

  workflow:
    1. Dashboard: "Add Mobile Device" button
    2. Backend: Generate peer configuration
    3. Frontend: Display as QR code
    4. Mobile: Scan QR code in WireGuard app
    5. Connected: Instant VPN connection

  technical_implementation:
    backend:
      - Generate complete WireGuard config
      - Include PrivateKey, Address, DNS, Peer section
      - Encode as base64 or plain text
      - Store peer in database

    frontend:
      - Display QR code with qrcode.js library
      - Show config as text (optional copy)
      - Provide "Download .conf" button
      - Revoke/regenerate capability

  security:
    - QR codes expire after X minutes
    - One-time scan enforcement (optional)
    - Audit log for configuration downloads
    - Rate limiting for QR generation
```

**Example Generated Config:**
```ini
[Interface]
PrivateKey = cGtKJVc9aE5vRXBNcm1zOWJHVnlNUT09
Address = 10.8.0.5/32
DNS = 1.1.1.1, 1.0.0.1

[Peer]
PublicKey = <server_public_key>
Endpoint = vpn.privycs.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

**Implementation Effort:** 2-3 Tage

**Files:**
- `cmd/gateway/peer_config_api.go` (NEW - config generation)
- `frontend/src/components/peers/PeerQRCode.vue` (NEW - QR display)
- `frontend/src/views/peers/AddPeerModal.vue` (UPDATE - QR integration)

---

#### 6.2 Bulk Peer Operations ⭐⭐⭐⭐

**Problem:**
- Adding 100 peers individually ist zeitaufwendig
- CSV import für bulk provisioning fehlt
- Batch enable/disable/delete nicht möglich

**Solution:**
```yaml
BULK_PEER_OPERATIONS:
  csv_import:
    format: "name, allowed_ips, endpoint (optional), keepalive"
    example: "user1, 10.8.0.10/32, , 25"
    validation: "Pre-import validation mit error report"

  batch_operations:
    - "Enable/Disable multiple peers"
    - "Delete multiple peers"
    - "Update AllowedIPs for peer group"
    - "Regenerate keys for compromised peers"

  templates:
    - "Peer group templates (e.g., Office Network, Remote Workers)"
    - "Pre-configured AllowedIPs patterns"
    - "Automatic IP allocation from pool"
```

**Implementation Effort:** 3-4 Tage

---

#### 6.3 Peer Configuration Preview & Validation ⭐⭐⭐

**Problem:**
- Fehlerhafte Peer-Configs werden erst bei Connection-Failure erkannt
- Kein Preview der finalen .conf vor Download
- AllowedIPs conflicts nicht erkannt

**Solution:**
```yaml
PEER_CONFIG_PREVIEW:
  pre_deployment_validation:
    - "AllowedIPs overlap detection"
    - "IP pool exhaustion warning"
    - "Endpoint reachability check"
    - "Port conflict detection"

  configuration_preview:
    - "Show generated .conf file before save"
    - "Syntax highlighting"
    - "Edit capability before finalize"
    - "Diff view for updates"
```

**Implementation Effort:** 2-3 Tage

---

### Phase 7: Kill Switch (Network Lock) (3-4 Tage)

**Priority:** CRITICAL
**Status:** Missing (Essential Security Feature)

#### 7.1 Kill Switch Core ⭐⭐⭐⭐⭐

**Problem:**
- VPN disconnect → Real IP exposed
- Privacy leak bei Connection-Drop
- No protection mechanism implemented

**Solution:**
```yaml
KILL_SWITCH:
  modes:
    automatic:
      description: "Block all traffic wenn VPN down"
      implementation: "iptables lockdown on interface down"

    manual:
      description: "User aktiviert/deaktiviert manually"
      implementation: "UI toggle mit instant application"

    application_specific:
      description: "Kill switch nur für bestimmte Apps"
      implementation: "cgroup-based routing + blocking"

  technical_implementation:
    firewall_rules:
      default_policy: "DROP all OUTPUT traffic"

      exceptions:
        - "Allow loopback (127.0.0.0/8)"
        - "Allow local network (10.0.0.0/8, 192.168.0.0/16)"
        - "Allow VPN server IP (for reconnection)"
        - "Allow DHCP (67,68)"
        - "Allow DNS to configured servers"

      active_vpn:
        - "Allow OUTPUT through wg0"
        - "Allow related/established connections"

      vpn_down:
        - "Block all other OUTPUT"
        - "Allow reconnection attempts"

    monitoring:
      - "VPN interface state monitoring"
      - "Automatic rule application on state change"
      - "Notification on kill switch activation"
      - "Bypass capability for emergency"

    persistence:
      - "Rules survive reboot (systemd service)"
      - "Auto-enable on system start"
      - "Configuration in /etc/privycs/killswitch.conf"
```

**Example iptables Rules:**
```bash
# Kill Switch Active (VPN down)
iptables -P OUTPUT DROP  # Default deny

# Allow loopback
iptables -A OUTPUT -o lo -j ACCEPT

# Allow local network
iptables -A OUTPUT -d 10.0.0.0/8 -j ACCEPT
iptables -A OUTPUT -d 192.168.0.0/16 -j ACCEPT
iptables -A OUTPUT -d 172.16.0.0/12 -j ACCEPT

# Allow VPN server (reconnection)
iptables -A OUTPUT -d <vpn_server_ip> -p udp --dport 51820 -j ACCEPT

# Allow DNS to configured servers
iptables -A OUTPUT -d 1.1.1.1 -p udp --dport 53 -j ACCEPT

# Allow DHCP
iptables -A OUTPUT -p udp --dport 67:68 -j ACCEPT

# Block everything else (default DROP policy)

# VPN Connected State
iptables -A OUTPUT -o wg0 -j ACCEPT
iptables -A OUTPUT -m state --state RELATED,ESTABLISHED -j ACCEPT
```

**CLAUDE.md Compliance:**
```go
// No hardcoded IPs - from configuration
type KillSwitchConfig struct {
    Enabled            bool     `yaml:"enabled"`
    VPNServerIPs       []string `yaml:"vpn_server_ips"`      // From config
    AllowedDNSServers  []string `yaml:"allowed_dns_servers"` // From config
    AllowLocalNetwork  bool     `yaml:"allow_local_network"`
    EmergencyBypass    string   `yaml:"emergency_bypass_key"` // Secret for bypass
}
```

**Implementation Effort:** 3-4 Tage

**Files:**
- `internal/vpn-service/domain/entities/kill_switch.go` (NEW)
- `internal/vpn-service/infrastructure/system/kill_switch_manager.go` (NEW)
- `cmd/agent/kill_switch_service.go` (NEW - systemd service)

---

### Phase 8: DNS Leak Protection (2 Tage)

**Priority:** CRITICAL
**Status:** Missing (Essential Privacy Feature)

#### 8.1 DNS Leak Prevention ⭐⭐⭐⭐⭐

**Problem:**
- DNS queries gehen direkt zum ISP (bypassing VPN)
- ISP kann browsing history tracken via DNS
- Privacy completely compromised trotz VPN

**Solution:**
```yaml
DNS_LEAK_PROTECTION:
  methods:
    dns_hijacking:
      description: "Force all DNS through VPN tunnel"
      implementation: "iptables DNAT to VPN DNS"

    dns_blocking:
      description: "Block direct DNS to non-VPN servers"
      implementation: "iptables DROP non-VPN DNS"

    dns_validation:
      description: "Verify DNS queries go through VPN"
      implementation: "Periodic DNS leak testing"

  technical_implementation:
    iptables_rules:
      # Redirect all DNS to VPN DNS
      - "iptables -t nat -A OUTPUT -p udp --dport 53 ! -o wg0 -j DNAT --to-destination <vpn_dns>:53"
      - "iptables -t nat -A OUTPUT -p tcp --dport 53 ! -o wg0 -j DNAT --to-destination <vpn_dns>:53"

      # Block direct DNS queries (fallback)
      - "iptables -A OUTPUT -p udp --dport 53 ! -o wg0 ! -d <vpn_dns> -j DROP"
      - "iptables -A OUTPUT -p tcp --dport 53 ! -o wg0 ! -d <vpn_dns> -j DROP"

    dns_configuration:
      - "Set DNS in WireGuard config (DNS = <vpn_dns>)"
      - "Update /etc/resolv.conf protection"
      - "systemd-resolved configuration"

    validation:
      - "Periodic DNS leak test (dnsleaktest.com API)"
      - "Alert on DNS leak detection"
      - "Dashboard indicator: DNS protected"
```

**Example Implementation:**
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

**CLAUDE.md Compliance:**
```go
// No hardcoded DNS servers
type DNSLeakProtection struct {
    Enabled          bool     `yaml:"enabled"`
    VPNDNSServers    []string `yaml:"vpn_dns_servers"`    // From config
    VPNInterface     string   `yaml:"vpn_interface"`       // From config
    BlockDirectDNS   bool     `yaml:"block_direct_dns"`
    PeriodicTesting  bool     `yaml:"periodic_testing"`
}
```

**Implementation Effort:** 2 Tage

**Files:**
- `internal/vpn-service/infrastructure/system/dns_leak_protection.go` (NEW)
- `cmd/agent/dns_leak_test.go` (NEW - periodic testing)

---

### Phase 9: Automatic Server Selection (4-5 Tage)

**Priority:** HIGH
**Status:** Missing (Essential UX Feature)

#### 9.1 Smart Server Selection ⭐⭐⭐⭐⭐

**Problem:**
- User muss manuell "besten" Server raten
- Keine Latency-Information verfügbar
- Keine Load-Balancing zwischen Servern
- Performance sub-optimal

**Solution:**
```yaml
AUTO_SERVER_SELECTION:
  metrics:
    latency:
      method: "ICMP ping + WireGuard handshake time"
      weight: 40%

    bandwidth:
      method: "Short bandwidth test (1-2 MB)"
      weight: 30%

    server_load:
      method: "Current peer count / max capacity"
      weight: 20%

    geo_distance:
      method: "User location → Server location"
      weight: 10%

  algorithm:
    scoring: "Weighted score calculation"
    threshold: "Only servers with score > 70/100"
    fallback: "Manual selection if no good server"

  technical_implementation:
    health_check_service:
      - "Background service testing all servers"
      - "Every 5 minutes health check"
      - "Cache results for fast selection"
      - "Real-time updates on server changes"

    latency_measurement:
      - "ICMP ping to server endpoint"
      - "WireGuard handshake measurement"
      - "TCP connect time (fallback)"

    bandwidth_test:
      - "Download small file from server"
      - "Measure throughput"
      - "Abort after 2 seconds"

    server_metadata:
      - "Current peer count"
      - "Server capacity (max peers)"
      - "Server geographic location"
      - "Server features (port forwarding, multi-hop)"

    ui_integration:
      - "Auto-select button: 'Connect to Best Server'"
      - "Server list with score badges"
      - "Real-time latency display"
      - "Server load indicator"
```

**Example Score Calculation:**
```go
// CLAUDE.md Compliant: No hardcoded weights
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

**Implementation Effort:** 4-5 Tage

**Files:**
- `internal/vpn-service/domain/entities/server_score.go` (NEW)
- `cmd/gateway/server_health_service.go` (NEW - background health checks)
- `frontend/src/components/servers/AutoSelectButton.vue` (NEW)
- `frontend/src/components/servers/ServerScoreBadge.vue` (NEW)

---

### Phase 10: Overlay Networks - Multi-Hop Implementation (10-15 Tage)

**Priority:** HIGH
**Status:** Planned (Part of Interface Types)
**Dependencies:** Phase 1-5 (Interface Types)

#### 10.1 Multi-Hop VPN (Double/Triple VPN) ⭐⭐⭐⭐

**Problem:**
- Single VPN server knows source AND destination
- Privacy concern für high-security use cases
- No layered encryption available

**Solution:**
```yaml
MULTI_HOP_VPN:
  concept: "Traffic through 2-3 VPN servers sequentially"

  architecture:
    two_hop:
      flow: "Client → VPN Server 1 → VPN Server 2 → Internet"
      privacy: "Server 1 knows client IP, Server 2 knows destination"
      use_case: "Standard multi-hop for privacy"

    three_hop:
      flow: "Client → Server 1 → Server 2 → Server 3 → Internet"
      privacy: "Maximum privacy, no single server knows both"
      use_case: "Journalist, activist, high-security"

  technical_implementation:
    wireguard_chaining:
      server1_config:
        - "Normal server interface"
        - "Has peer: Server 2"
        - "AllowedIPs from Server 2: 0.0.0.0/0"
        - "Routes all traffic to Server 2"

      server2_config:
        - "Routing interface (no NAT)"
        - "Has peer: Server 1"
        - "Final NAT to Internet"

      client_config:
        - "Connect to Server 1 only"
        - "Server 1 forwards to Server 2"
        - "Transparent to client"

    automatic_configuration:
      - "UI: 'Add Hop' button on interface"
      - "Backend: Create linked interface on Server 1"
      - "Backend: Configure routing to Server 2"
      - "Automatic peer creation"

    routing_logic:
      server1:
        - "PostUp = ip route add 0.0.0.0/0 dev wg-server2"
        - "No NAT on server1 (pure forwarding)"

      server2:
        - "PostUp = iptables -t nat -A POSTROUTING -j MASQUERADE"
        - "Final exit point"
```

**Example Multi-Hop Setup:**
```yaml
# Client Configuration (unchanged)
[Interface]
PrivateKey = <client_key>
Address = 10.8.0.2/32

[Peer]
PublicKey = <server1_pubkey>
Endpoint = server1.vpn.com:51820
AllowedIPs = 0.0.0.0/0

# Server 1 Configuration (Hop 1)
[Interface]
PrivateKey = <server1_key>
Address = 10.8.0.1/24
ListenPort = 51820

[Peer]  # Client
PublicKey = <client_pubkey>
AllowedIPs = 10.8.0.2/32

[Peer]  # Server 2 (next hop)
PublicKey = <server2_pubkey>
Endpoint = server2.vpn.com:51821
AllowedIPs = 0.0.0.0/0  # Route all to Server 2

# Server 2 Configuration (Hop 2 - Exit)
[Interface]
PrivateKey = <server2_key>
Address = 10.9.0.1/24
ListenPort = 51821
PostUp = iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE

[Peer]  # Server 1
PublicKey = <server1_pubkey>
AllowedIPs = 10.8.0.0/24  # Accept from Server 1 network
```

**CLAUDE.md Compliance:**
```go
// Multi-hop configuration domain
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

**Implementation Effort:** 10-15 Tage

**Files:**
- `internal/vpn-service/domain/entities/multi_hop.go` (NEW)
- `internal/vpn-service/application/usecases/create_multi_hop.go` (NEW)
- `cmd/gateway/multi_hop_api.go` (NEW)
- `frontend/src/components/interfaces/MultiHopBuilder.vue` (NEW)

---

#### 10.2 Linked Interfaces (Foundation for Mesh) ⭐⭐⭐

**Problem:**
- Complex topologies require manual configuration
- No automatic routing between linked interfaces
- No peer sharing between interfaces

**Solution:**
```yaml
LINKED_INTERFACES:
  concept: "Two interfaces working together as unit"

  use_cases:
    ingress_egress_split:
      - "Interface A: Accepts incoming connections"
      - "Interface B: Routes to specific network"
      - "Automatic routing between A and B"

    redundancy:
      - "Interface A: Primary path"
      - "Interface B: Failover path"
      - "Automatic switchover on failure"

    load_balancing:
      - "Interface A: 50% of traffic"
      - "Interface B: 50% of traffic"
      - "Round-robin or weighted"

  technical_implementation:
    interface_linking:
      - "Create logical link in database"
      - "Automatic routing rules between interfaces"
      - "Shared peer pool (optional)"
      - "Synchronized configuration"

    routing_logic:
      - "Traffic from Interface A → Interface B"
      - "Policy-based routing rules"
      - "iptables MARK + ip route based on mark"
```

**Implementation Effort:** 5-7 Tage (after Multi-Hop)

---

### Phase 11: Split Tunneling (7-10 Tage)

**Priority:** MEDIUM-HIGH
**Status:** Missing (Power User Feature)

#### 11.1 Application-Based Split Tunneling ⭐⭐⭐⭐⭐

**Problem:**
- All-or-nothing VPN routing
- Local services unreachable when VPN active
- Performance hit für local traffic
- No flexibility

**Solution:**
```yaml
SPLIT_TUNNELING:
  modes:
    application_based:
      description: "Route specific applications through VPN"
      example: "Browser → VPN, Netflix → Direct"
      implementation: "cgroup v2 based routing"

    domain_based:
      description: "Route specific domains through VPN"
      example: "*.work.com → VPN, *.netflix.com → Direct"
      implementation: "DNS interceptor + routing"

    ip_based:
      description: "Route specific IP ranges"
      example: "10.0.0.0/8 → Direct, 0.0.0.0/0 → VPN"
      implementation: "Standard routing table"

  technical_implementation:
    cgroup_routing:
      setup:
        - "Create cgroup for VPN traffic"
        - "Create cgroup for direct traffic"
        - "iptables MARK based on cgroup"
        - "ip rule + ip route for marked packets"

      application_assignment:
        - "Launch app in VPN cgroup: cgexec -g net_cls:vpn firefox"
        - "Launch app in direct cgroup: cgexec -g net_cls:direct netflix"

      automatic_assignment:
        - "Process monitoring service"
        - "Automatic cgroup assignment based on rules"
        - "UI configuration of app rules"

    dns_based_routing:
      - "DNS proxy intercepts queries"
      - "Domain → VPN or Direct mapping"
      - "Automatic IP route injection"
      - "Cache for performance"
```

**Example cgroup Routing:**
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

**CLAUDE.md Compliance:**
```go
// No hardcoded application paths or IPs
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

**Implementation Effort:** 7-10 Tage

**Files:**
- `internal/vpn-service/domain/entities/split_tunnel.go` (NEW)
- `internal/vpn-service/infrastructure/system/split_tunnel_manager.go` (NEW)
- `cmd/agent/split_tunnel_service.go` (NEW)
- `frontend/src/components/settings/SplitTunnelConfig.vue` (NEW)

---

### Phase 12: Connection Profiles / Smart Connect (6-8 Tage)

**Priority:** MEDIUM
**Status:** Missing (Convenience Feature)

#### 12.1 Network-Based Auto-Connect ⭐⭐⭐⭐

**Problem:**
- Manual VPN connect/disconnect auf different networks
- Security risk (forget to connect on untrusted WiFi)
- Inconvenient für frequent location changes

**Solution:**
```yaml
CONNECTION_PROFILES:
  concept: "Automatic VPN based on network context"

  profiles:
    trusted_network:
      ssid: "HomeWiFi"
      action: "disconnect"  # No VPN needed at home

    untrusted_network:
      ssid: "Starbucks_WiFi"
      action: "auto_connect"  # Always connect on public WiFi
      server: "auto_select"   # Or specific server

    work_network:
      ssid: "CompanyWiFi"
      action: "connect"
      server: "work_vpn_server"

    mobile_data:
      carrier: "any"
      action: "connect"
      server: "nearest"

  technical_implementation:
    network_detection:
      - "WiFi SSID monitoring (NetworkManager integration)"
      - "Carrier detection for mobile data"
      - "IP range detection (alternative to SSID)"
      - "Gateway MAC address fingerprinting"

    action_engine:
      - "Profile matching on network change"
      - "Automatic VPN connect/disconnect"
      - "Notification to user"
      - "Override capability (manual control)"

    security:
      - "Encrypted profile storage"
      - "Per-user profiles"
      - "Audit log of automatic connections"
```

**Example Configuration:**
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

**CLAUDE.md Compliance:**
```go
// Configuration-driven, no hardcoding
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

**Implementation Effort:** 6-8 Tage

**Files:**
- `internal/vpn-service/domain/entities/connection_profile.go` (NEW)
- `cmd/agent/network_monitor_service.go` (NEW)
- `frontend/src/components/settings/ConnectionProfiles.vue` (NEW)

---

### Phase 13: Advanced Security Features (8-12 Tage)

#### 13.1 WebRTC Leak Protection ⭐⭐⭐⭐

**Problem:**
- WebRTC APIs leak real IP address trotz VPN
- Browser-based video calls expose IP
- No protection mechanism

**Solution:**
```yaml
WEBRTC_PROTECTION:
  browser_extension:
    - "Chrome/Firefox extension"
    - "Block WebRTC IP enumeration"
    - "Proxy WebRTC through VPN"
    - "Configurable policies"

  system_level:
    - "Block STUN servers (iptables)"
    - "Force WebRTC through SOCKS proxy"
    - "Network policy enforcement"
```

**Implementation Effort:** 4-5 Tage (Browser extension required)

---

#### 13.2 Traffic Obfuscation (wg-amnezia) ⭐⭐⭐

**Problem:**
- Deep Packet Inspection (DPI) detects WireGuard
- VPN blocking in restrictive countries
- Corporate firewall blocks VPN

**Solution:**
```yaml
OBFUSCATION:
  wg_amnezia:
    modes:
      - "jc: Junk traffic padding"
      - "jh: Header modification"
      - "jm: MTU manipulation"

    implementation:
      - "wg-amnezia binary integration"
      - "Per-interface obfuscation settings"
      - "Performance impact monitoring"

  https_masquerading:
    - "Tunnel looks like HTTPS traffic"
    - "TLS handshake simulation"
    - "HTTP/2 framing"
```

**Implementation Effort:** 7-10 Tage

---

#### 13.3 Port Forwarding ⭐⭐⭐

**Problem:**
- Incoming connections blocked hinter VPN
- BitTorrent seeding impossible
- Gaming server hosting nicht möglich

**Solution:**
```yaml
PORT_FORWARDING:
  modes:
    static:
      - "Fixed port assignment per peer"
      - "External port 12345 → Client 10.8.0.2:12345"

    dynamic:
      - "Automatic port assignment from pool"
      - "UPnP-like experience"
      - "Port lease with expiry"

  implementation:
    - "iptables DNAT rules"
    - "Port pool management"
    - "Conflict detection"
    - "UI for port request/release"
```

**Implementation Effort:** 5-6 Tage

---

## Part 3: Feature Priority Matrix

### Immediate Priorities (Essential for Competitive VPN)

```yaml
PHASE_PRIORITY:
  must_have_first:
    - Interface Types (Phase 1-5): 13 Tage
    - Peer QR Codes (Phase 6.1): 2-3 Tage
    - Kill Switch (Phase 7): 3-4 Tage
    - DNS Leak Protection (Phase 8): 2 Tage
    - Auto Server Selection (Phase 9): 4-5 Tage

  TOTAL: ~24-30 Tage für "Competitive VPN Platform"

  high_priority_next:
    - Multi-Hop (Phase 10): 10-15 Tage
    - Bulk Peer Operations (Phase 6.2): 3-4 Tage
    - Split Tunneling (Phase 11): 7-10 Tage

  nice_to_have:
    - Connection Profiles (Phase 12): 6-8 Tage
    - WebRTC Protection (Phase 13.1): 4-5 Tage
    - Port Forwarding (Phase 13.3): 5-6 Tage
    - Obfuscation (Phase 13.2): 7-10 Tage
```

### Feature Comparison: Privycs vs Competition

| Feature | Privycs (Current) | After Roadmap | NordVPN | ProtonVPN | ExpressVPN |
|---------|-------------------|---------------|---------|-----------|------------|
| **Interface Types** | ❌ | ✅ Phase 1-5 | N/A | N/A | N/A |
| **QR Code Setup** | ❌ | ✅ Phase 6 | ✅ | ✅ | ✅ |
| **Kill Switch** | ❌ | ✅ Phase 7 | ✅ | ✅ | ✅ |
| **DNS Protection** | ❌ | ✅ Phase 8 | ✅ | ✅ | ✅ |
| **Auto-Select** | ❌ | ✅ Phase 9 | ✅ | ✅ | ✅ |
| **Multi-Hop** | ❌ | ✅ Phase 10 | ✅ | ✅ | ❌ |
| **Split Tunneling** | ❌ | ✅ Phase 11 | ✅ | ✅ | ✅ |
| **Profiles** | ❌ | ✅ Phase 12 | ✅ | ❌ | ✅ |
| **Port Forward** | ❌ | ⏳ Phase 13 | ❌ | ✅ | ❌ |
| **Obfuscation** | ❌ | ⏳ Phase 13 | ✅ | ✅ | ❌ |
| **Threat Intel** | ✅ **UNIQUE** | ✅ | ❌ | ❌ | ❌ |
| **IDS Integration** | ✅ **UNIQUE** | ✅ | ❌ | ❌ | ❌ |
| **Enterprise Mgmt** | ✅ **UNIQUE** | ✅ | ❌ | ❌ | ❌ |

---

## Part 4: CLAUDE.md Compliance Requirements

**ALLE Features MÜSSEN folgende Standards erfüllen:**

### 4.1 Code Quality Standards

```yaml
MANDATORY:
  clean_architecture: "Domain → Application → Infrastructure"
  no_hardcoding: "ZERO hardcoded IPs, ports, paths, timeouts"
  error_handling: "Comprehensive error wrapping mit context"
  input_validation: "All inputs validated and sanitized"
  structured_logging: "JSON structured logs für audit trail"
```

### 4.2 Testing Requirements

```yaml
MANDATORY:
  test_coverage: "80%+ minimum statement coverage"
  unit_tests: "90%+ für domain logic"
  integration_tests: "All API endpoints"
  security_tests: "Penetration testing für security features"
  performance_tests: "Load testing for agent operations"
```

### 4.3 Security Standards

```yaml
MANDATORY:
  authentication: "JWT + mTLS für all agents"
  authorization: "RBAC für all admin operations"
  encryption: "AES-256-GCM für sensitive data"
  audit_logging: "All security events logged"
  input_sanitization: "Prevent injection attacks"
```

### 4.4 Configuration Management

```yaml
MANDATORY:
  zero_hardcoding: "All values from config files or environment"
  configuration_files: "/etc/privycs/*.yaml with validation"
  environment_override: "ENV vars override config file values"
  secrets_management: "Encrypted secrets, never in plaintext"

EXAMPLE:
  # BAD (hardcoded):
  dnsServer := "8.8.8.8"

  # GOOD (from config):
  dnsServer := config.DNSServers[0]
```

### 4.5 Git Workflow Standards

```yaml
MANDATORY:
  commit_messages: "NO emojis, NO icons, NO marketing terms"
  pre_commit_hooks: "CANNOT be bypassed (except with approval)"
  code_review: "Mandatory for all changes"
  quality_gates: "All must pass before merge"
```

---

## Part 5: Implementation Timeline

### Recommended Implementation Order

**Milestone 1: Foundation (13 Tage)**
- Phase 1-5: Interface Types
- Deliverable: Three interface types functional

**Milestone 2: Essential Security (7-9 Tage)**
- Phase 7: Kill Switch
- Phase 8: DNS Leak Protection
- Deliverable: Privacy-ready VPN

**Milestone 3: User Experience (7-8 Tage)**
- Phase 6.1: QR Code Sharing
- Phase 9: Auto Server Selection
- Deliverable: Mobile-friendly, easy setup

**Milestone 4: Advanced Routing (10-15 Tage)**
- Phase 10: Multi-Hop VPN
- Deliverable: High-privacy routing

**Milestone 5: Power User (13-18 Tage)**
- Phase 6.2: Bulk Peer Operations
- Phase 11: Split Tunneling
- Phase 12: Connection Profiles
- Deliverable: Professional-grade features

**Total Timeline: ~50-63 Tage für "Best-in-Class VPN"**

---

## Part 6: Success Metrics

### KPIs für Feature Success

```yaml
SUCCESS_METRICS:
  user_experience:
    - "Mobile onboarding time < 30 seconds (QR codes)"
    - "Server selection time < 5 seconds (auto-select)"
    - "Zero manual firewall configuration"

  security:
    - "Zero DNS leaks detected in testing"
    - "Kill switch activation < 100ms"
    - "100% audit trail coverage"

  performance:
    - "Multi-hop latency overhead < 20ms per hop"
    - "Split tunneling overhead < 5% CPU"
    - "Auto-select accuracy > 90%"

  adoption:
    - "80%+ users use QR codes for mobile setup"
    - "60%+ users enable kill switch"
    - "40%+ users configure split tunneling"
```

---

## Part 7: Zusammenfassung

### Was macht Privycs zum besten VPN Tool?

**Nach Implementierung dieser Roadmap:**

✅ **Foundation (UNIQUE):**
- Unified Threat Intelligence Dashboard
- Suricata IDS + CrowdSec Integration
- Enterprise Management Platform

✅ **Essential VPN Features (Competitive):**
- Interface Types (Server, Routing, Overlay)
- QR Code Mobile Setup
- Kill Switch
- DNS Leak Protection
- Automatic Server Selection

✅ **Advanced Features (Differentiators):**
- Multi-Hop VPN (Privacy-focused)
- Split Tunneling (Flexibility)
- Connection Profiles (Automation)
- Threat Intelligence + VPN in ONE platform

✅ **Enterprise-Grade:**
- Clean Architecture
- 80%+ Test Coverage
- CLAUDE.md Compliance
- Security-first design

**Competitive Position:**
```
Privycs = NordVPN + ProtonVPN + Suricata IDS + Enterprise Management
```

**Unique Selling Points:**
1. **ONLY VPN mit integriertem Threat Intelligence**
2. **ONLY VPN mit Suricata IDS Integration**
3. **ONLY VPN mit Enterprise Multi-Agent Architecture**
4. **Clean Architecture + 80%+ Test Coverage** (besser als commercial VPNs)

---

**Bereit für Phase 1: Interface Types Implementation! 🎯**
