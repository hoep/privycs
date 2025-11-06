# Phase 5.5 Integration Guide

## Overview

Phase 5.5 implements comprehensive access control and routing integration for the Privycs VPN platform. This guide documents the integration architecture, component interactions, and usage patterns.

**Version:** 0.7.1.38
**Status:** Production Ready
**Last Updated:** 2025-01-06

### Purpose of Phase 5.5

Phase 5.5 addresses critical security and operational requirements:

1. **Access Control Integration**: Enforce user/group-based network access restrictions at the WireGuard configuration level
2. **Routing Integration**: Automatically synchronize route assignments with WireGuard AllowedIPs
3. **Defense-in-Depth Security**: Layer iptables firewall rules on top of WireGuard AllowedIPs for enhanced security
4. **IPv6 NAT Preservation**: Prevent loss of IPv6 NAT configuration during interface updates

### Integration Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     API Layer (HTTP Handlers)                    │
│  - Peer Creation/Update                                          │
│  - Route Assignment Creation/Update                              │
│  - Interface Update                                              │
└────────────────┬────────────────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────────────────┐
│              Integration Services (Phase 5.5)                    │
│                                                                   │
│  ┌──────────────────────┐  ┌────────────────────────────────┐  │
│  │ AllowedIPsCalculator │  │ RoutingIntegrationManager      │  │
│  │                      │  │                                │  │
│  │ • User/Group perms   │  │ • Route → AllowedIPs sync     │  │
│  │ • DENY beats ALLOW   │  │ • Peer selection              │  │
│  │ • Time-based access  │  │ • Multi-network handling      │  │
│  └──────────────────────┘  └────────────────────────────────┘  │
│                                                                   │
│  ┌──────────────────────┐  ┌────────────────────────────────┐  │
│  │ FirewallRuleGenerator│  │ NATPreservationService         │  │
│  │                      │  │                                │  │
│  │ • DENY rules         │  │ • NAT detection from PostUp   │  │
│  │ • Protocol restrict. │  │ • IPv6 NAT preservation       │  │
│  │ • PostUp integration │  │ • User override support       │  │
│  └──────────────────────┘  └────────────────────────────────┘  │
└────────────────┬────────────────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────────────────┐
│            Domain Layer (Business Logic)                         │
│  - VPNInterface Entity                                           │
│  - Peer Entity                                                   │
│  - AccessControlMatrix                                           │
│  - RouteTemplate/RouteAssignment                                 │
└────────────────┬────────────────────────────────────────────────┘
                 │
                 ▼
┌─────────────────────────────────────────────────────────────────┐
│              Database Layer (PostgreSQL)                         │
│  - interfaces, peers, users, user_groups                         │
│  - access_control_matrix, networks                               │
│  - route_templates, route_assignments                            │
└─────────────────────────────────────────────────────────────────┘
```

### Component Dependencies

**AllowedIPsCalculator** depends on:
- AccessControlRepository (database queries for user/group permissions)
- NetworkRepository (CIDR resolution)

**RoutingIntegrationManager** depends on:
- AllowedIPsCalculator (for permission-aware AllowedIPs updates)
- RoutingRepository (route assignment queries)
- PeerRepository (peer lookup and updates)

**FirewallRuleGenerator** depends on:
- AccessControlRepository (denied networks and restrictions)
- InterfaceConfigGenerator (PostUp command integration)

**NATPreservationService** depends on:
- Regex parsing of PostUp commands (no external dependencies)

---

## Access Control Integration

### How AllowedIPs are Calculated

The `AllowedIPsCalculator` enforces network-level access control by calculating permitted IP ranges for each peer based on the peer owner's permissions.

#### Algorithm

```
Input: UserID, RequestedAllowedIPs
Output: EnforcedAllowedIPs

1. Fetch user direct grants from access_control_matrix
2. Fetch user group memberships
3. Fetch group grants for all user groups
4. Aggregate ALLOW and DENY grants

5. Apply "DENY beats ALLOW" rule:
   - Start with all ALLOW networks
   - Subtract all DENY networks
   - Result = Permitted Networks

6. Filter time-based grants:
   - Check starts_at <= NOW()
   - Check expires_at > NOW() OR NULL
   - Exclude expired grants

7. Intersect with RequestedAllowedIPs:
   - Calculate intersection of Permitted Networks ∩ Requested CIDRs
   - If no intersection: Enforce Permitted Networks only
   - If intersection exists: Use intersection

8. Return EnforcedAllowedIPs
```

#### Example 1: Basic Access Control

**User Configuration:**
```sql
-- User: john
-- Group: Engineering (member)

-- Direct grants
INSERT INTO access_control_matrix (user_id, network_id, access_type)
VALUES ('user-john', 'network-dev', 'allow');

-- Group grants
INSERT INTO access_control_matrix (user_group_id, network_id, access_type)
VALUES ('group-engineering', 'network-staging', 'allow');
```

**Network Configuration:**
```sql
INSERT INTO networks (id, network_cidr, network_name)
VALUES
  ('network-dev', '10.1.0.0/24', 'Development Network'),
  ('network-staging', '10.2.0.0/24', 'Staging Network');
```

**Peer Creation Request:**
```json
POST /api/v1/peers
{
  "user_id": "user-john",
  "allowed_ips": ["0.0.0.0/0"]
}
```

**Calculated AllowedIPs:**
```
Permitted Networks:
  - 10.1.0.0/24 (direct ALLOW)
  - 10.2.0.0/24 (group ALLOW)

Requested: 0.0.0.0/0 (full internet)
Intersection: Not applicable (request too broad)

Enforced AllowedIPs: ["10.1.0.0/24", "10.2.0.0/24"]
```

#### Example 2: DENY beats ALLOW Logic

**User Configuration:**
```sql
-- User: contractor
-- Group: External (member)

-- User ALLOW grant
INSERT INTO access_control_matrix (user_id, network_id, access_type)
VALUES ('user-contractor', 'network-customer', 'allow');

-- Group DENY grant (management subnet)
INSERT INTO access_control_matrix (user_group_id, network_id, access_type)
VALUES ('group-external', 'network-mgmt', 'deny');
```

**Network Configuration:**
```sql
INSERT INTO networks (id, network_cidr, network_name)
VALUES
  ('network-customer', '10.200.0.0/16', 'Customer Network'),
  ('network-mgmt', '10.200.10.0/24', 'Internal Management');
```

**Calculated AllowedIPs:**
```
ALLOW: [10.200.0.0/16]
DENY:  [10.200.10.0/24]

DENY beats ALLOW → Subtract DENY from ALLOW

Result: 10.200.0.0/16 minus 10.200.10.0/24

Enforced AllowedIPs:
  ["10.200.0.0/21", "10.200.8.0/23", "10.200.11.0/24", ... (CIDR math result)]

Note: AllowedIPsCalculator performs CIDR subtraction to exclude denied subnet
```

### Time-Based Access Handling

The Access Control Matrix supports time-based grants with `starts_at` and `expires_at` timestamps.

**Example: Temporary Access**
```sql
-- Grant temporary access to staging for contractor during project
INSERT INTO access_control_matrix (
  user_id, network_id, access_type,
  starts_at, expires_at
)
VALUES (
  'user-contractor',
  'network-staging',
  'allow',
  '2025-01-01 00:00:00',
  '2025-03-31 23:59:59'
);
```

**Behavior:**
- Before 2025-01-01: Access denied (grant not active)
- 2025-01-01 to 2025-03-31: Access allowed
- After 2025-03-31: Access denied (grant expired)

**Implementation:**
```go
// In AllowedIPsCalculator
func (c *AllowedIPsCalculator) isGrantActive(grant AccessGrant) bool {
    now := time.Now().UTC()

    if grant.StartsAt != nil && now.Before(*grant.StartsAt) {
        return false // Not yet active
    }

    if grant.ExpiresAt != nil && now.After(*grant.ExpiresAt) {
        return false // Expired
    }

    return true
}
```

---

## Routing Integration

### Route Assignment → WireGuard Sync

The `RoutingIntegrationManager` automatically synchronizes route assignments with WireGuard peer AllowedIPs, enabling dynamic routing without manual configuration.

#### Use Case: Site-to-Site VPN

**Scenario:**
- Berlin Gateway connects to Munich Office via WireGuard
- Munich Office network: 192.168.50.0/24
- Berlin users need access to Munich network

**Configuration Steps:**

**1. Create Network:**
```sql
INSERT INTO networks (id, network_cidr, network_name, network_type)
VALUES ('network-munich', '192.168.50.0/24', 'Munich Office', 'site');
```

**2. Create Route Template:**
```sql
INSERT INTO route_templates (
  id, template_name, destination_network_id,
  gateway, interface_name, metric
)
VALUES (
  'route-munich',
  'Munich Office Route',
  'network-munich',
  '10.100.10.20',  -- Munich gateway VPN IP
  'wgRouter1',
  100
);
```

**3. Create Route Assignment:**
```sql
INSERT INTO route_assignments (
  id, route_template_id, target_type, agent_id, enabled
)
VALUES (
  'assignment-berlin-munich',
  'route-munich',
  'agent',
  'agent-berlin-gw',
  true
);
```

**4. RoutingIntegrationManager Triggers:**

```go
// Automatically called when route assignment created
routingMgr := NewRoutingIntegrationManager(db)
err := routingMgr.AddRouteToWireGuardAllowedIPs(
    assignment,
    "agent-berlin-gw",
)
```

**5. Peer Selection Algorithm:**

```go
func (m *RoutingIntegrationManager) FindPeerForRoute(
    iface *VPNInterface,
    route *RouteAssignment,
) (*Peer, error) {

    // Option 1: Match by gateway IP (VPN IP)
    for _, peer := range iface.Peers {
        if peer.VPNIPv4 == route.Gateway || peer.VPNIPv6 == route.Gateway {
            return peer, nil
        }
    }

    // Option 2: Match by endpoint IP
    gatewayIP := net.ParseIP(route.Gateway)
    for _, peer := range iface.Peers {
        if peer.Endpoint != "" {
            endpointIP := extractIPFromEndpoint(peer.Endpoint) // "10.100.10.20:51820" → "10.100.10.20"
            if endpointIP.Equal(gatewayIP) {
                return peer, nil
            }
        }
    }

    // Option 3: First peer if client mode interface
    if iface.Mode == "client" && len(iface.Peers) > 0 {
        return iface.Peers[0], nil
    }

    return nil, ErrNoPeerFound
}
```

**6. AllowedIPs Update:**

```go
// Found peer: peer-munich (VPN IP 10.100.10.20)
currentAllowedIPs := peer.AllowedIPs // ["10.100.10.0/24"]

// Add route destination
newAllowedIPs := append(currentAllowedIPs, "192.168.50.0/24")

// Update peer in database
UpdatePeerAllowedIPs(peer.ID, newAllowedIPs)

// Trigger config regeneration
MarkInterfaceNeedsConfigUpdate(iface.ID)
```

**Result:**
```
Before: AllowedIPs = ["10.100.10.0/24"]
After:  AllowedIPs = ["10.100.10.0/24", "192.168.50.0/24"]

WireGuard now routes Munich Office traffic through this peer
```

### Multi-Network Routing

**Scenario:** Multiple office locations through same peer

```sql
-- Munich Office
INSERT INTO route_assignments (route_template_id, agent_id)
VALUES ('route-munich', 'agent-berlin-gw');

-- Frankfurt Office
INSERT INTO route_assignments (route_template_id, agent_id)
VALUES ('route-frankfurt', 'agent-berlin-gw');

-- Hamburg Office
INSERT INTO route_assignments (route_template_id, agent_id)
VALUES ('route-hamburg', 'agent-berlin-gw');
```

**All routes point to same gateway (10.100.10.20):**

**RoutingIntegrationManager aggregates:**
```
Peer AllowedIPs = [
  "10.100.10.0/24",      // Peer's VPN network
  "192.168.50.0/24",     // Munich Office
  "192.168.60.0/24",     // Frankfurt Office
  "192.168.70.0/24"      // Hamburg Office
]
```

**Single WireGuard tunnel handles all traffic to three office locations.**

### Conflict Resolution

**Problem:** Multiple routes to overlapping CIDRs

```sql
-- Route 1: Broad network via Peer A
INSERT INTO route_templates (destination_network_id, gateway)
VALUES ('network-customer', '10.1.1.1'); -- 192.168.0.0/16

-- Route 2: Specific subnet via Peer B
INSERT INTO route_templates (destination_network_id, gateway)
VALUES ('network-mgmt', '10.2.2.2'); -- 192.168.50.0/24
```

**Conflict:** 192.168.50.0/24 is within 192.168.0.0/16

**Resolution Strategy:**
1. **Most Specific Route Wins** (longest prefix match)
2. Update Peer B AllowedIPs with 192.168.50.0/24
3. Update Peer A AllowedIPs with 192.168.0.0/16 **minus** 192.168.50.0/24
4. Result: Traffic to 192.168.50.0/24 goes through Peer B, rest through Peer A

**Implementation:**
```go
func (m *RoutingIntegrationManager) ResolveConflicts(
    routes []RouteAssignment,
) []PeerAllowedIPsUpdate {

    // Sort routes by prefix length (most specific first)
    sort.Slice(routes, func(i, j int) bool {
        return routes[i].PrefixLength > routes[j].PrefixLength
    })

    // Assign each route to appropriate peer
    // Subtract more specific routes from broader routes

    updates := []PeerAllowedIPsUpdate{}
    // ... conflict resolution logic

    return updates
}
```

---

## Firewall Rule Generation

### Defense-in-Depth Architecture

Phase 5.5 implements **two layers of access control**:

**Layer 1: WireGuard AllowedIPs** (Cryptographic Layer)
- Configured by AllowedIPsCalculator
- WireGuard drops packets outside AllowedIPs
- Cannot be bypassed without private key

**Layer 2: iptables REJECT Rules** (Kernel Layer)
- Generated by FirewallRuleGenerator
- Enforces DENY grants at kernel level
- Defense against misconfigurations or AllowedIPs manipulation

### DENY Rule Syntax and Placement

**Example: User with DENY grant**

**Access Configuration:**
```sql
-- User has access to Customer Network (10.200.0.0/16)
INSERT INTO access_control_matrix (user_id, network_id, access_type)
VALUES ('user-contractor', 'network-customer', 'allow');

-- But DENY Management subnet (10.200.10.0/24)
INSERT INTO access_control_matrix (user_id, network_id, access_type)
VALUES ('user-contractor', 'network-mgmt', 'deny');
```

**Peer Configuration:**
```
Peer VPN IP: 10.8.0.5
AllowedIPs: [10.200.0.0/16 minus 10.200.10.0/24] (calculated by AllowedIPsCalculator)
```

**Generated DENY Rule:**
```bash
iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT --reject-with icmp-net-prohibited
```

**Explanation:**
- `-I FORWARD 1`: Insert at position 1 (highest priority)
- `-s 10.8.0.5`: Source is peer VPN IP
- `-d 10.200.10.0/24`: Destination is denied network
- `-j REJECT`: Drop packet and send ICMP response
- `--reject-with icmp-net-prohibited`: Inform source of rejection

### Protocol Restriction Rules

**Example: SSH-only access**

**Access Configuration:**
```sql
INSERT INTO access_control_matrix (
  user_id, network_id, access_type,
  allowed_protocols, allowed_ports
)
VALUES (
  'user-support',
  'network-production',
  'allow',
  ARRAY['tcp'],
  ARRAY[22]
);
```

**Generated Rules:**
```bash
# ACCEPT SSH traffic
iptables -A FORWARD -s 10.8.0.6 -d 192.168.100.0/24 -p tcp --dport 22 -j ACCEPT

# REJECT all other traffic to same network
iptables -A FORWARD -s 10.8.0.6 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited
```

**Supported Restrictions:**
- `ssh_only`: TCP port 22
- `web_only`: TCP ports 80, 443
- `rdp_only`: TCP port 3389
- `custom`: User-defined protocols and ports

### PostUp Command Ordering

**Critical for security: DENY rules must execute before ACCEPT rules**

```bash
PostUp = sysctl -w net.ipv4.ip_forward=1
PostUp = iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT  # DENY first
PostUp = iptables -A FORWARD -s 10.8.0.5 -d 192.168.100.0/24 -p tcp --dport 22 -j ACCEPT  # Protocol restriction
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT  # General FORWARD allow
PostUp = iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE  # NAT
```

**Ordering Logic:**
1. **sysctl**: Enable IP forwarding
2. **DENY rules**: Insert at position 1 (highest priority)
3. **Protocol restriction rules**: ACCEPT specific protocols, then REJECT rest
4. **General FORWARD rules**: Broader ACCEPT rules
5. **NAT rules**: POSTROUTING, MASQUERADE

**Why Order Matters:**
```bash
# WRONG ORDER (insecure):
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT  # Accepts ALL traffic first
PostUp = iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT  # DENY never reached

# CORRECT ORDER (secure):
PostUp = iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT  # DENY first
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT  # Then general allow
```

### iptables vs WireGuard Security Layers

**WireGuard Layer:**
```
AllowedIPs = ["10.200.0.0/21", "10.200.8.0/23", "10.200.11.0/24", ...]
```
- Cryptographic enforcement
- Cannot receive packets for 10.200.10.0/24
- But: Can be manually modified on agent

**iptables Layer:**
```bash
iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT
```
- Kernel-level enforcement
- Cannot be bypassed without root access
- Defense against manual AllowedIPs modification

**Combined Effect:**
- Even if user modifies AllowedIPs to include 10.200.10.0/24
- iptables will still REJECT traffic
- **Defense-in-Depth achieved**

---

## IPv6 NAT Preservation

### Problem Statement

**Scenario:**
1. Agent has interface with IPv6 NAT configured via PostUp:
   ```bash
   PostUp = ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE
   ```

2. Agent syncs config to Gateway → Gateway stores PostUp in database

3. User updates interface (e.g., changes ListenPort 51820 → 51821)

4. Gateway regenerates config with InterfaceConfigGenerator:
   ```go
   if iface.NATConfig.EnableIPv6NAT { ... }  // Flag is false!
   ```

5. IPv6 NAT rule missing in regenerated PostUp

6. Agent receives config without IPv6 NAT → **IPv6 connectivity lost**

### Solution: NAT Preservation Service

The `NATPreservationService` detects NAT configuration from PostUp commands and preserves it during interface updates.

#### Detection Algorithm

```go
func (s *NATPreservationService) DetectNATFromPostUp(
    postUpCommands []string,
) *NATDetection {

    detection := &NATDetection{}

    for _, cmd := range postUpCommands {
        // Detect IPv4 NAT
        if regexp.Match(`iptables\s+-t\s+nat.*(?:MASQUERADE|SNAT)`, cmd) {
            detection.HasIPv4NAT = true
            detection.IPv4NATRules = append(detection.IPv4NATRules, cmd)

            // Extract external interface from "-o <interface>"
            if matches := regexp.FindStringSubmatch(`-o\s+(\S+)`, cmd); len(matches) > 1 {
                detection.ExternalInterface = matches[1]
            }
        }

        // Detect IPv6 NAT
        if regexp.Match(`ip6tables\s+-t\s+nat.*(?:MASQUERADE|SNAT)`, cmd) {
            detection.HasIPv6NAT = true
            detection.IPv6NATRules = append(detection.IPv6NATRules, cmd)

            // Extract external interface
            if matches := regexp.FindStringSubmatch(`-o\s+(\S+)`, cmd); len(matches) > 1 {
                detection.ExternalInterface = matches[1]
            }
        }
    }

    return detection
}
```

#### Preservation Logic

```go
func (s *NATPreservationService) PreserveNATConfig(
    existingPostUp []string,
    updateRequest *InterfaceUpdateRequest,
) *NATConfigRequest {

    // If user explicitly provides NAT config, use it (user override)
    if updateRequest != nil && updateRequest.NATConfig != nil {
        return updateRequest.NATConfig
    }

    // Detect NAT from existing PostUp commands
    detection := s.DetectNATFromPostUp(existingPostUp)

    // If no NAT detected, return nil
    if !detection.HasIPv4NAT && !detection.HasIPv6NAT {
        return nil
    }

    // Create preserved NAT config from detection
    preservedConfig := &NATConfigRequest{
        EnableIPv4NAT:     detection.HasIPv4NAT,
        EnableIPv6NAT:     detection.HasIPv6NAT,
        ExternalInterface: detection.ExternalInterface,
    }

    return preservedConfig
}
```

#### Integration in Update Handler

```go
func handleUpdateInterface(w http.ResponseWriter, r *http.Request) {
    // 1. Parse update request
    var req InterfaceUpdateRequest
    json.NewDecoder(r.Body).Decode(&req)

    // 2. Fetch existing interface from DB
    existingInterface := fetchInterfaceFromDB(interfaceID)

    // 3. Preserve NAT Configuration
    natService := NewNATPreservationService()
    preservedNAT := natService.PreserveNATConfig(
        existingInterface.Config.PostUp,
        &req,
    )

    // Apply preserved NAT to request
    if preservedNAT != nil {
        req.NATConfig = preservedNAT
    }

    // 4. Validate and build updated interface
    // 5. Generate new config (will include IPv6 NAT because flag is now true)
    // 6. Send to agent
}
```

### Supported NAT Types

**1. IPv4 MASQUERADE:**
```bash
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
```
Detection: `HasIPv4NAT = true, ExternalInterface = "eth0"`

**2. IPv6 MASQUERADE:**
```bash
ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE
```
Detection: `HasIPv6NAT = true, ExternalInterface = "eth0"`

**3. IPv4 SNAT:**
```bash
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j SNAT --to-source 203.0.113.5
```
Detection: `HasIPv4NAT = true, ExternalInterface = "eth0"`

**4. IPv6 SNAT:**
```bash
ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j SNAT --to-source 2001:db8::5
```
Detection: `HasIPv6NAT = true, ExternalInterface = "eth0"`

**5. Cascaded NAT (NAT over WireGuard):**
```bash
iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o wg1 -j MASQUERADE
```
Detection: `HasIPv4NAT = true, ExternalInterface = "wg1"`

### User Override Support

Users can explicitly override detected NAT configuration:

**API Request:**
```json
PUT /api/v1/interfaces/{id}
{
  "listen_port": 51821,
  "nat_config": {
    "enable_ipv4_nat": true,
    "enable_ipv6_nat": true,
    "external_interface": "eth1"
  }
}
```

**Behavior:**
- Explicit `nat_config` in request takes precedence over detection
- User can enable/disable NAT independently of detection
- User can change external interface

---

## Usage Examples

### Example 1: Restricting Contractor Access

**Requirements:**
- Contractor "alice" needs access to Customer Network (10.200.0.0/16)
- But must NOT access Internal Management subnet (10.200.10.0/24)
- Enforce with both WireGuard and iptables

**Implementation:**

```sql
-- 1. Create networks
INSERT INTO networks (id, network_cidr, network_name)
VALUES
  ('net-customer', '10.200.0.0/16', 'Customer Network'),
  ('net-mgmt', '10.200.10.0/24', 'Internal Management');

-- 2. Create user
INSERT INTO users (id, username, email)
VALUES ('user-alice', 'alice', 'alice@contractor.com');

-- 3. Grant access
INSERT INTO access_control_matrix (user_id, network_id, access_type)
VALUES
  ('user-alice', 'net-customer', 'allow'),
  ('user-alice', 'net-mgmt', 'deny');

-- 4. Create VPN interface
INSERT INTO interfaces (id, agent_id, name, role, mode)
VALUES ('iface-vpn', 'agent-gw', 'wg0', 'server', 'server');

-- 5. Create peer for alice
INSERT INTO peers (id, interface_id, user_id, public_key, allowed_ips)
VALUES (
  'peer-alice',
  'iface-vpn',
  'user-alice',
  '<alice-public-key>',
  '["0.0.0.0/0"]'  -- Request full access
);
```

**AllowedIPsCalculator Processing:**
```
Input: user-alice, requested=["0.0.0.0/0"]

Permissions:
  ALLOW: [10.200.0.0/16]
  DENY:  [10.200.10.0/24]

DENY beats ALLOW:
  Result = 10.200.0.0/16 minus 10.200.10.0/24
  Result = ["10.200.0.0/21", "10.200.8.0/23", "10.200.11.0/24", ...]

Enforced AllowedIPs: (calculated CIDR list)
```

**FirewallRuleGenerator Processing:**
```
Input: peer-alice (VPN IP 10.8.0.5), DENY networks=[10.200.10.0/24]

Generated Rule:
  iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT --reject-with icmp-net-prohibited
```

**Generated WireGuard Config:**
```ini
[Interface]
PrivateKey = <server-private-key>
Address = 10.8.0.1/24
ListenPort = 51820
PostUp = sysctl -w net.ipv4.ip_forward=1
PostUp = iptables -I FORWARD 1 -s 10.8.0.5 -d 10.200.10.0/24 -j REJECT --reject-with icmp-net-prohibited
PostUp = iptables -A FORWARD -i wg0 -j ACCEPT
PostUp = iptables -A FORWARD -o wg0 -j ACCEPT
PostUp = iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE

[Peer]
PublicKey = <alice-public-key>
AllowedIPs = 10.200.0.0/21, 10.200.8.0/23, 10.200.11.0/24, ...
```

**Result:**
- ✅ Alice can access 10.200.0.0/16 (except management subnet)
- ❌ Alice CANNOT access 10.200.10.0/24 (blocked by both layers)
- ✅ Defense-in-Depth: WireGuard + iptables

### Example 2: Multi-Site Routing

**Requirements:**
- Berlin Gateway connects to Munich, Frankfurt, Hamburg offices
- Automatic route synchronization with WireGuard
- Central users access all office networks

**Implementation:**

```sql
-- 1. Create office networks
INSERT INTO networks (id, network_cidr, network_name, network_type)
VALUES
  ('net-munich', '192.168.50.0/24', 'Munich Office', 'site'),
  ('net-frankfurt', '192.168.60.0/24', 'Frankfurt Office', 'site'),
  ('net-hamburg', '192.168.70.0/24', 'Hamburg Office', 'site');

-- 2. Create WireGuard interface on Berlin Gateway
INSERT INTO interfaces (id, agent_id, name, role, mode)
VALUES ('iface-router', 'agent-berlin', 'wgRouter1', 'routing', 'server');

-- 3. Create peer for site-to-site tunnel
INSERT INTO peers (id, interface_id, public_key, endpoint, vpn_ipv4)
VALUES (
  'peer-sites',
  'iface-router',
  '<site-gateway-public-key>',
  '10.100.10.20:51820',
  '10.100.10.20'
);

-- 4. Create route templates
INSERT INTO route_templates (id, template_name, destination_network_id, gateway, interface_name)
VALUES
  ('route-munich', 'Munich Office Route', 'net-munich', '10.100.10.20', 'wgRouter1'),
  ('route-frankfurt', 'Frankfurt Office Route', 'net-frankfurt', '10.100.10.20', 'wgRouter1'),
  ('route-hamburg', 'Hamburg Office Route', 'net-hamburg', '10.100.10.20', 'wgRouter1');

-- 5. Create route assignments
INSERT INTO route_assignments (id, route_template_id, target_type, agent_id, enabled)
VALUES
  ('assign-munich', 'route-munich', 'agent', 'agent-berlin', true),
  ('assign-frankfurt', 'route-frankfurt', 'agent', 'agent-berlin', true),
  ('assign-hamburg', 'route-hamburg', 'agent', 'agent-berlin', true);
```

**RoutingIntegrationManager Processing:**

```go
// Called for each route assignment creation
for _, assignment := range assignments {
    routingMgr.AddRouteToWireGuardAllowedIPs(assignment, "agent-berlin")
}

// Finds peer with VPN IP 10.100.10.20
peer := FindPeerForRoute(iface, route)

// Updates peer AllowedIPs
UpdatePeerAllowedIPs(peer.ID, [
    "192.168.50.0/24",  // Munich
    "192.168.60.0/24",  // Frankfurt
    "192.168.70.0/24",  // Hamburg
])
```

**Generated WireGuard Config:**
```ini
[Interface]
PrivateKey = <berlin-private-key>
Address = 10.100.10.1/24
ListenPort = 51820
PostUp = sysctl -w net.ipv4.ip_forward=1
PostUp = iptables -A FORWARD -i wgRouter1 -j ACCEPT
PostUp = iptables -A FORWARD -o wgRouter1 -j ACCEPT

[Peer]
PublicKey = <site-gateway-public-key>
Endpoint = 10.100.10.20:51820
AllowedIPs = 192.168.50.0/24, 192.168.60.0/24, 192.168.70.0/24
PersistentKeepalive = 25
```

**Result:**
- ✅ Single WireGuard tunnel handles traffic to all three office locations
- ✅ Automatic AllowedIPs synchronization when routes added/removed
- ✅ No manual configuration required

---

## API Reference

### AllowedIPsCalculator

```go
calculator := usecases.NewAllowedIPsCalculator(db)

// Calculate permitted AllowedIPs for peer
result, err := calculator.CalculateAllowedIPsForPeer(
    ctx,
    userID,
    requestedAllowedIPs,
)

// Result contains:
// - EnforcedAllowedIPs: Calculated CIDR list
// - DeniedNetworks: Networks to deny via iptables
// - AccessRestrictions: Protocol/port restrictions
```

### RoutingIntegrationManager

```go
routingMgr := usecases.NewRoutingIntegrationManager(db)

// Add route to WireGuard AllowedIPs
err := routingMgr.AddRouteToWireGuardAllowedIPs(
    assignment,
    agentID,
)

// Remove route from WireGuard AllowedIPs
err := routingMgr.RemoveRouteFromWireGuardAllowedIPs(
    assignment,
    agentID,
)

// Sync all routes for agent
err := routingMgr.SyncRoutesWithWireGuardAllowedIPs(agentID)
```

### FirewallRuleGenerator

```go
generator := config.NewFirewallRuleGenerator()

// Generate DENY rules
denyRules := generator.GenerateDenyRules(peer, deniedNetworks)

// Generate protocol restriction rules
protocolRules := generator.GenerateProtocolRestrictionRules(
    peer,
    restrictions,
    networks,
)

// Integrate with PostUp commands
integratedPostUp := generator.IntegrateWithPostUp(
    basePostUp,
    denyRules,
    protocolRules,
)
```

### NATPreservationService

```go
natService := NewNATPreservationService()

// Detect NAT from PostUp commands
detection := natService.DetectNATFromPostUp(postUpCommands)

// Preserve NAT during update
preservedNAT := natService.PreserveNATConfig(
    existingPostUp,
    updateRequest,
)

// Get NAT detection for API response
natDetection := natService.GetNATDetectionResponse(postUpCommands)
```

---

## Performance Considerations

### AllowedIPsCalculator Performance

**Optimization:** Database query batching
```go
// Fetch all user and group grants in single query
grants := repository.GetUserAndGroupGrants(ctx, userID)

// In-memory aggregation
allowedNetworks, deniedNetworks := aggregateGrants(grants)
```

**Target:** <50ms P95 for 1000 users, 500 networks

### RoutingIntegrationManager Performance

**Optimization:** Bulk peer updates
```go
// Collect all peer updates
updates := []PeerUpdate{}
for _, assignment := range assignments {
    peer := findPeer(assignment)
    updates = append(updates, PeerUpdate{
        PeerID: peer.ID,
        AllowedIPs: calculateAllowedIPs(assignment),
    })
}

// Execute in single transaction
BulkUpdatePeers(ctx, updates)
```

**Target:** <5s for 100 route assignments affecting 50 agents

### FirewallRuleGenerator Performance

**Optimization:** Pre-compiled regex patterns
```go
type FirewallRuleGenerator struct {
    ipv4NATRegex   *regexp.Regexp  // Compiled once at initialization
    ipv6NATRegex   *regexp.Regexp
    interfaceRegex *regexp.Regexp
}
```

**Target:** <100ms for peer with 100 denied networks

---

## Troubleshooting

### Issue: AllowedIPs not restricted

**Symptoms:** Peer has AllowedIPs = ["0.0.0.0/0"] despite access restrictions

**Diagnosis:**
```sql
-- Check user permissions
SELECT * FROM access_control_matrix WHERE user_id = 'user-id';

-- Check group memberships
SELECT * FROM user_group_members WHERE user_id = 'user-id';

-- Check if grants are active (time-based)
SELECT * FROM access_control_matrix
WHERE user_id = 'user-id'
  AND (starts_at IS NULL OR starts_at <= NOW())
  AND (expires_at IS NULL OR expires_at > NOW());
```

**Solution:**
- Verify user has ALLOW grants in access_control_matrix
- Check that grants are active (not expired)
- Ensure AllowedIPsCalculator is called during peer creation

### Issue: Routes not synchronizing to AllowedIPs

**Symptoms:** Route assignment created but peer AllowedIPs unchanged

**Diagnosis:**
```sql
-- Check route assignment
SELECT * FROM route_assignments WHERE id = 'assignment-id';

-- Check if peer exists for interface
SELECT * FROM peers WHERE interface_id = 'interface-id';

-- Check peer endpoint/VPN IP match
SELECT endpoint, vpn_ipv4 FROM peers WHERE interface_id = 'interface-id';
```

**Solution:**
- Verify peer exists with matching VPN IP or endpoint
- Check RoutingIntegrationManager logs for peer selection
- Manually trigger sync: `routingMgr.SyncRoutesWithWireGuardAllowedIPs(agentID)`

### Issue: IPv6 NAT lost after update

**Symptoms:** IPv6 connectivity broken after interface update

**Diagnosis:**
```bash
# Check interface PostUp commands
SELECT post_up FROM interfaces WHERE id = 'interface-id';

# Check for ip6tables NAT rules
SELECT post_up FROM interfaces WHERE id = 'interface-id'
  AND post_up @> ARRAY['ip6tables -t nat'];
```

**Solution:**
- Ensure NATPreservationService is integrated in update handler
- Check if updateRequest.NATConfig contains explicit IPv6 NAT config
- Verify detection regex matches ip6tables commands

---

## Security Best Practices

1. **Always use Defense-in-Depth**: Enable both WireGuard AllowedIPs and iptables DENY rules
2. **Time-based access**: Set `expires_at` for temporary contractor access
3. **Principle of Least Privilege**: Grant minimal network access required
4. **Regular audits**: Review access_control_matrix for stale grants
5. **Monitor DENY rule triggers**: Log iptables REJECT events for security monitoring
6. **Test route conflicts**: Verify most specific routes take precedence
7. **Backup configurations**: Preserve original PostUp commands before updates

---

## Version History

**v0.7.1.38** (2025-01-06)
- Complete Phase 5.5 implementation
- AllowedIPsCalculator, RoutingIntegrationManager, FirewallRuleGenerator, NATPreservationService
- Comprehensive test coverage (60+ tests)
- Production-ready status

**v0.7.1.34-37** (2025-01-05)
- Iterative development and testing
- Integration testing and refactoring

---

## Support

For issues, questions, or feature requests related to Phase 5.5 integration:

- GitHub Issues: https://github.com/hoep/privycs/issues
- Documentation: https://docs.privycs.com
- Email: support@privycs.com
