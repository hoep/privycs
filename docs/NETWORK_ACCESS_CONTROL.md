# Network Access Control - Data Plane Security

**Version:** 1.0.0
**Date:** 2025-01-24
**Status:** DESIGN PHASE
**CLAUDE.md Compliance:** MANDATORY

---

## Executive Summary

This document extends the Routing Access Control architecture to include **Data Plane Access Control** - controlling which users can actually send/receive traffic to/from specific networks, not just manage routing configurations.

**Key Difference:**
- **Control Plane**: Who can configure routes (ROUTING_ACCESS_CONTROL.md)
- **Data Plane**: Who can use routes to access networks (THIS DOCUMENT)

---

## 1. Requirements Analysis

### 1.1 Core Requirements

**User-to-Network Access Control:**
- Control which VPN users can access which destination networks
- Per-user firewall rules based on authenticated identity
- Integration with WireGuard/OpenVPN user authentication
- Dynamic firewall rule generation based on database permissions

**Network Segmentation:**
- Customer A users cannot access Customer B networks
- Department-based network access (HR, Engineering, Finance)
- Role-based access (Admins can access all, users restricted)
- Time-based access (consultant access expires after contract)

**Traffic Filtering:**
- Source IP-based filtering (VPN client IPs)
- Destination network-based filtering (which CIDRs are allowed)
- Protocol-based filtering (allow SSH, block RDP, etc.)
- Port-based filtering (allow 443, block 22, etc.)

### 1.2 Use Cases

**UC-1: Department Network Isolation**
- Engineering users (10.8.0.10-10.8.0.50) can access Engineering network (192.168.100.0/24)
- HR users (10.8.0.51-10.8.0.80) can access HR network (192.168.200.0/24)
- Engineering users CANNOT access HR network
- HR users CANNOT access Engineering network

**UC-2: Customer Multi-Tenancy**
- Customer A users can only access Customer A networks
- Customer B users can only access Customer B networks
- Admin users can access all customer networks for support
- Firewall enforces isolation at kernel level

**UC-3: Contractor Time-Limited Access**
- Contractor user gets access to Production network (10.0.50.0/24)
- Access expires after 30 days (expires_at in database)
- Firewall rules automatically removed after expiration
- Audit log tracks all access attempts

**UC-4: Service-Based Access**
- Developer users can SSH (port 22) to Dev servers (10.10.0.0/24)
- Developer users CANNOT SSH to Production servers (10.20.0.0/24)
- Admin users can SSH to both Dev and Production
- Web access (ports 80/443) allowed for all authenticated users

---

## 2. Architecture Overview

### 2.1 System Components

```
┌─────────────────────────────────────────────────────────────────┐
│                      VPN User Authentication                    │
│  WireGuard/OpenVPN → User Login → JWT Token → Database Lookup  │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                 User-Network Access Database                    │
│   user_network_access: user_id → network_id → permissions      │
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│              Dynamic Firewall Rule Generator                    │
│   Query DB → Generate iptables/nftables rules → Apply to kernel│
└────────────────────────┬────────────────────────────────────────┘
                         │
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Linux Kernel Firewall                        │
│  iptables/nftables: ACCEPT/DROP based on source IP + dest CIDR │
└─────────────────────────────────────────────────────────────────┘
```

### 2.2 VPN User IP Allocation

**User-to-IP Mapping:**
- Each VPN user gets a unique IP from VPN subnet (e.g., 10.8.0.0/24)
- User ID → VPN IP mapping stored in database
- IP allocation tracked in `vpn_user_allocations` table
- Static IP assignment for consistent firewall rules

**Example IP Pool:**
```
10.8.0.0/24         → VPN subnet
10.8.0.1            → VPN gateway
10.8.0.2-10.8.0.100 → Regular users (auto-assigned)
10.8.0.101-10.8.0.200 → Premium users (static assignment)
10.8.0.201-10.8.0.254 → Admin users (static assignment)
```

---

## 3. Database Schema Extensions

### 3.1 New Tables

#### Table: `user_network_access`

Defines which users can access which networks at the data plane level.

```sql
CREATE TABLE user_network_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL DEFAULT 'full', -- 'full', 'ssh_only', 'web_only', 'custom'
    allowed_protocols TEXT[], -- ['tcp', 'udp', 'icmp'] or NULL for all
    allowed_ports INTEGER[], -- [22, 80, 443] or NULL for all
    denied_ports INTEGER[], -- [3389, 23] - blocked ports
    is_active BOOLEAN DEFAULT TRUE,
    priority INTEGER DEFAULT 100, -- Lower = higher priority for conflict resolution
    starts_at TIMESTAMPTZ, -- Optional: access becomes active at this time
    expires_at TIMESTAMPTZ, -- Optional: access expires at this time
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(user_id, network_id)
);

CREATE INDEX idx_user_network_access_user ON user_network_access(user_id);
CREATE INDEX idx_user_network_access_network ON user_network_access(network_id);
CREATE INDEX idx_user_network_access_active ON user_network_access(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_user_network_access_expires ON user_network_access(expires_at) WHERE expires_at IS NOT NULL;
```

**Access Types:**
- `full`: All protocols and ports allowed
- `ssh_only`: Only SSH (port 22) allowed
- `web_only`: Only HTTP/HTTPS (ports 80, 443) allowed
- `rdp_only`: Only RDP (port 3389) allowed
- `custom`: Custom protocol/port configuration

#### Table: `vpn_user_allocations`

Tracks VPN IP address allocations for users.

```sql
CREATE TABLE vpn_user_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interface_id UUID REFERENCES interfaces(id) ON DELETE CASCADE, -- Which VPN server
    vpn_ip INET NOT NULL, -- Allocated VPN IP (e.g., 10.8.0.42)
    allocation_type VARCHAR(50) NOT NULL DEFAULT 'dynamic', -- 'static', 'dynamic'
    is_active BOOLEAN DEFAULT TRUE,
    public_key TEXT, -- WireGuard public key
    last_handshake TIMESTAMPTZ, -- Last successful connection
    allocated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(interface_id, vpn_ip),
    UNIQUE(user_id, interface_id)
);

CREATE INDEX idx_vpn_alloc_user ON vpn_user_allocations(user_id);
CREATE INDEX idx_vpn_alloc_interface ON vpn_user_allocations(interface_id);
CREATE INDEX idx_vpn_alloc_ip ON vpn_user_allocations(vpn_ip);
CREATE INDEX idx_vpn_alloc_active ON vpn_user_allocations(is_active) WHERE is_active = TRUE;
```

#### Table: `firewall_rules_cache`

Caches generated firewall rules for performance.

```sql
CREATE TABLE firewall_rules_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rule_chain VARCHAR(100) NOT NULL, -- 'FORWARD', 'INPUT', 'OUTPUT'
    rule_type VARCHAR(50) NOT NULL, -- 'iptables', 'nftables'
    rule_content TEXT NOT NULL, -- Actual iptables/nftables command
    source_ip INET, -- User VPN IP
    destination_cidr CIDR, -- Destination network
    protocol VARCHAR(20), -- 'tcp', 'udp', 'icmp', etc.
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL, -- 'ACCEPT', 'DROP', 'REJECT'
    is_applied BOOLEAN DEFAULT FALSE,
    applied_at TIMESTAMPTZ,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}'::jsonb
);

CREATE INDEX idx_firewall_cache_user ON firewall_rules_cache(user_id);
CREATE INDEX idx_firewall_cache_applied ON firewall_rules_cache(is_applied);
CREATE INDEX idx_firewall_cache_expires ON firewall_rules_cache(expires_at) WHERE expires_at IS NOT NULL;
```

#### Table: `network_access_audit_log`

Audit trail for network access attempts.

```sql
CREATE TABLE network_access_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    source_ip INET NOT NULL, -- User VPN IP
    destination_ip INET NOT NULL,
    destination_network_id UUID REFERENCES networks(id) ON DELETE SET NULL,
    protocol VARCHAR(20),
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL, -- 'ACCEPT', 'DROP', 'REJECT'
    bytes_sent BIGINT DEFAULT 0,
    bytes_received BIGINT DEFAULT 0,
    packets_sent BIGINT DEFAULT 0,
    packets_received BIGINT DEFAULT 0,
    connection_duration INTEGER, -- seconds
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}'::jsonb
);

CREATE INDEX idx_network_access_audit_user ON network_access_audit_log(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_network_access_audit_time ON network_access_audit_log(created_at DESC);
CREATE INDEX idx_network_access_audit_dest ON network_access_audit_log(destination_network_id) WHERE destination_network_id IS NOT NULL;
CREATE INDEX idx_network_access_audit_action ON network_access_audit_log(action);
```

---

## 4. Firewall Rule Generation

### 4.1 iptables Rule Template

**Basic User Access Rule:**
```bash
# User john (10.8.0.42) can access Engineering network (192.168.100.0/24)
iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment "user:john network:engineering"

# User john CANNOT access HR network (192.168.200.0/24)
iptables -A FORWARD -s 10.8.0.42 -d 192.168.200.0/24 -j DROP -m comment --comment "user:john network:hr DENIED"
```

**Protocol-Specific Rules:**
```bash
# User jane (10.8.0.43) can SSH to Dev network (10.10.0.0/24)
iptables -A FORWARD -s 10.8.0.43 -d 10.10.0.0/24 -p tcp --dport 22 -j ACCEPT -m comment --comment "user:jane network:dev ssh_only"

# User jane CANNOT access other ports on Dev network
iptables -A FORWARD -s 10.8.0.43 -d 10.10.0.0/24 -j DROP -m comment --comment "user:jane network:dev other_ports_denied"
```

**Default Deny:**
```bash
# Default: DROP all FORWARD traffic not explicitly allowed
iptables -A FORWARD -j DROP -m comment --comment "default_deny"
```

### 4.2 Rule Generation Algorithm

```go
func GenerateFirewallRules(ctx context.Context, userID string) ([]FirewallRule, error) {
    // 1. Get user's VPN IP allocation
    vpnIP := GetUserVPNIP(ctx, userID)

    // 2. Get all networks user has access to
    accessGrants := GetUserNetworkAccess(ctx, userID)

    rules := []FirewallRule{}

    for _, grant := range accessGrants {
        network := GetNetwork(ctx, grant.NetworkID)

        // Generate ACCEPT rule based on access_type
        switch grant.AccessType {
        case "full":
            rule := fmt.Sprintf(
                "iptables -A FORWARD -s %s -d %s -j ACCEPT -m comment --comment 'user:%s network:%s full'",
                vpnIP, network.NetworkCIDR, userID, network.NetworkName,
            )
            rules = append(rules, rule)

        case "ssh_only":
            rule := fmt.Sprintf(
                "iptables -A FORWARD -s %s -d %s -p tcp --dport 22 -j ACCEPT -m comment --comment 'user:%s network:%s ssh'",
                vpnIP, network.NetworkCIDR, userID, network.NetworkName,
            )
            rules = append(rules, rule)

            // Add DROP rule for other ports
            dropRule := fmt.Sprintf(
                "iptables -A FORWARD -s %s -d %s -j DROP -m comment --comment 'user:%s network:%s ssh_only_deny_rest'",
                vpnIP, network.NetworkCIDR, userID, network.NetworkName,
            )
            rules = append(rules, dropRule)

        case "custom":
            // Generate rules based on allowed_protocols and allowed_ports
            for _, protocol := range grant.AllowedProtocols {
                for _, port := range grant.AllowedPorts {
                    rule := fmt.Sprintf(
                        "iptables -A FORWARD -s %s -d %s -p %s --dport %d -j ACCEPT -m comment --comment 'user:%s network:%s custom'",
                        vpnIP, network.NetworkCIDR, protocol, port, userID, network.NetworkName,
                    )
                    rules = append(rules, rule)
                }
            }
        }
    }

    // 3. Generate default DENY rule for this user
    denyRule := fmt.Sprintf(
        "iptables -A FORWARD -s %s -j DROP -m comment --comment 'user:%s default_deny'",
        vpnIP, userID,
    )
    rules = append(rules, denyRule)

    return rules, nil
}
```

### 4.3 Rule Application Strategy

**Atomic Rule Updates:**
1. Generate all rules for user
2. Create temporary chain: `PRIVYCS_USER_<userid>_TMP`
3. Add all rules to temporary chain
4. Atomic swap: Rename tmp chain to active chain
5. Delete old chain
6. Cache rules in `firewall_rules_cache` table

**Rule Order:**
```
1. User-specific ACCEPT rules (most specific first)
2. User-specific DROP rules
3. Default DROP rule for user
4. Global default DROP (catch-all)
```

---

## 5. VPN Integration

### 5.1 WireGuard Integration

**User Authentication Flow:**
```
1. User generates WireGuard keypair
2. User registers public key via web UI
3. Backend:
   - Allocates VPN IP from pool
   - Stores user_id → vpn_ip mapping in vpn_user_allocations
   - Queries user_network_access for user's allowed networks
   - Generates firewall rules
   - Applies iptables rules to kernel
   - Adds peer to WireGuard interface
4. User connects with WireGuard client
5. Kernel enforces firewall rules based on source IP (10.8.0.X)
```

**WireGuard Configuration Generation:**
```ini
[Interface]
PrivateKey = <user_private_key>
Address = 10.8.0.42/32  # Allocated from vpn_user_allocations
DNS = 10.8.0.1

[Peer]
PublicKey = <server_public_key>
Endpoint = vpn.example.com:51820
AllowedIPs = 192.168.100.0/24, 10.10.0.0/24  # Only networks user has access to
PersistentKeepalive = 25
```

**Server-Side Peer Configuration:**
```ini
[Peer]
# User: john (john@example.com)
PublicKey = <user_public_key>
AllowedIPs = 10.8.0.42/32  # User's VPN IP
```

### 5.2 OpenVPN Integration

**User Authentication Flow:**
```
1. User connects with username/password
2. OpenVPN calls auth script: /etc/openvpn/auth-user.sh
3. Auth script:
   - Validates credentials against database
   - Allocates VPN IP for user
   - Generates firewall rules based on user_network_access
   - Applies iptables rules
   - Returns success/failure to OpenVPN
4. OpenVPN assigns IP to user
5. Kernel enforces firewall rules
```

**OpenVPN Server Config:**
```
# User-specific IP allocation
client-config-dir /etc/openvpn/ccd

# Authentication script
auth-user-pass-verify /etc/openvpn/auth-user.sh via-env
script-security 2

# Client connect/disconnect hooks
client-connect /etc/openvpn/client-connect.sh
client-disconnect /etc/openvpn/client-disconnect.sh
```

**Client-Specific Config (`/etc/openvpn/ccd/john`):**
```
# Static IP assignment for user john
ifconfig-push 10.8.0.42 255.255.255.0

# Push routes only for networks user has access to
push "route 192.168.100.0 255.255.255.0"  # Engineering network
push "route 10.10.0.0 255.255.255.0"      # Dev network
```

---

## 6. Backend Implementation

### 6.1 Repository Layer

**File:** `/cmd/gateway/network_access_repository.go`

```go
type NetworkAccessRepository struct {
    db *sql.DB
}

// User Network Access
func (r *NetworkAccessRepository) GrantNetworkAccess(ctx context.Context, userID string, networkID uuid.UUID, accessType string) error
func (r *NetworkAccessRepository) RevokeNetworkAccess(ctx context.Context, userID string, networkID uuid.UUID) error
func (r *NetworkAccessRepository) ListUserNetworkAccess(ctx context.Context, userID string) ([]UserNetworkAccess, error)
func (r *NetworkAccessRepository) CheckUserCanAccessNetwork(ctx context.Context, userID string, networkID uuid.UUID) (bool, *UserNetworkAccess, error)

// VPN IP Allocation
func (r *NetworkAccessRepository) AllocateVPNIP(ctx context.Context, userID string, interfaceID uuid.UUID) (net.IP, error)
func (r *NetworkAccessRepository) GetUserVPNIP(ctx context.Context, userID string) (net.IP, error)
func (r *NetworkAccessRepository) ReleaseVPNIP(ctx context.Context, userID string, interfaceID uuid.UUID) error

// Firewall Rule Generation
func (r *NetworkAccessRepository) GenerateUserFirewallRules(ctx context.Context, userID string) ([]FirewallRule, error)
func (r *NetworkAccessRepository) ApplyFirewallRules(ctx context.Context, rules []FirewallRule) error
func (r *NetworkAccessRepository) ClearUserFirewallRules(ctx context.Context, userID string) error

// Audit Logging
func (r *NetworkAccessRepository) LogNetworkAccess(ctx context.Context, userID string, sourceIP, destIP net.IP, protocol string, port int, action string) error
```

### 6.2 Firewall Service

**File:** `/cmd/gateway/firewall_service.go`

```go
type FirewallService struct {
    repo *NetworkAccessRepository
    mode string // "iptables" or "nftables"
}

func (s *FirewallService) SyncUserRules(ctx context.Context, userID string) error {
    // 1. Generate rules from database
    rules := s.repo.GenerateUserFirewallRules(ctx, userID)

    // 2. Clear existing user rules
    s.ClearUserChain(userID)

    // 3. Apply new rules atomically
    s.ApplyRulesAtomic(rules)

    // 4. Cache rules in database
    s.repo.CacheFirewallRules(ctx, userID, rules)
}

func (s *FirewallService) ApplyRulesAtomic(rules []FirewallRule) error {
    // Use iptables-restore for atomic application
    ruleContent := s.GenerateIPTablesRestoreContent(rules)
    cmd := exec.Command("iptables-restore", "--noflush")
    cmd.Stdin = strings.NewReader(ruleContent)
    return cmd.Run()
}

func (s *FirewallService) HandleUserConnect(ctx context.Context, userID string, vpnIP net.IP) error {
    // Called when user connects to VPN
    // 1. Verify user exists
    // 2. Generate and apply firewall rules
    // 3. Log connection event
}

func (s *FirewallService) HandleUserDisconnect(ctx context.Context, userID string) error {
    // Called when user disconnects from VPN
    // 1. Clear user firewall rules
    // 2. Mark VPN IP as released
    // 3. Log disconnection event
}
```

---

## 7. API Endpoints

### 7.1 User Network Access Management

```
# Grant user access to network
POST /api/v1/users/:user_id/network-access
{
  "network_id": "uuid",
  "access_type": "ssh_only",
  "allowed_protocols": ["tcp"],
  "allowed_ports": [22],
  "expires_at": "2025-02-24T00:00:00Z"
}

# Revoke user access to network
DELETE /api/v1/users/:user_id/network-access/:network_id

# List networks user can access
GET /api/v1/users/:user_id/network-access

# Check if user can access specific network
GET /api/v1/users/:user_id/network-access/:network_id
```

### 7.2 VPN IP Management

```
# Allocate VPN IP for user
POST /api/v1/vpn/allocate
{
  "user_id": "user-123",
  "interface_id": "uuid",
  "allocation_type": "static"
}

# Get user's VPN IP
GET /api/v1/vpn/users/:user_id/ip

# Release VPN IP
DELETE /api/v1/vpn/users/:user_id/ip
```

### 7.3 Firewall Management

```
# Sync firewall rules for user (trigger rule regeneration)
POST /api/v1/firewall/sync/:user_id

# Get current firewall rules for user
GET /api/v1/firewall/rules/:user_id

# Test network access (dry-run)
POST /api/v1/firewall/test
{
  "user_id": "user-123",
  "destination_ip": "192.168.100.50",
  "protocol": "tcp",
  "port": 22
}
```

---

## 8. Frontend Implementation

### 8.1 User Network Access Matrix View

**File:** `/frontend/src/views/users/UserNetworkAccessView.vue`

Features:
- Matrix view: Users (rows) × Networks (columns)
- Color-coded access levels (green=full, yellow=restricted, red=denied)
- Bulk grant/revoke operations
- Filter by user, network, department
- Expiration date indicators

### 8.2 User Detail - Network Access Tab

**Features:**
- List of networks user can access
- Access type badges (full, ssh_only, web_only)
- Grant new network access button
- Revoke access button
- Expiration countdown
- VPN IP address display

---

## 9. Example Scenarios

### Scenario 1: Engineering Department Access

**Setup:**
```sql
-- Grant all Engineering users access to Engineering network
INSERT INTO user_network_access (user_id, network_id, access_type)
SELECT u.id, n.id, 'full'
FROM users u
CROSS JOIN networks n
WHERE u.metadata->>'department' = 'Engineering'
  AND n.network_name = 'Engineering Network';
```

**Generated iptables Rules:**
```bash
iptables -A FORWARD -s 10.8.0.10 -d 192.168.100.0/24 -j ACCEPT -m comment --comment "user:alice dept:eng"
iptables -A FORWARD -s 10.8.0.11 -d 192.168.100.0/24 -j ACCEPT -m comment --comment "user:bob dept:eng"
```

### Scenario 2: SSH-Only Access for Developers

**Setup:**
```sql
INSERT INTO user_network_access (user_id, network_id, access_type, allowed_protocols, allowed_ports)
VALUES ('dev-user-1', 'production-network-id', 'ssh_only', ARRAY['tcp'], ARRAY[22]);
```

**Generated Rules:**
```bash
iptables -A FORWARD -s 10.8.0.42 -d 10.20.0.0/24 -p tcp --dport 22 -j ACCEPT -m comment --comment "user:dev1 ssh_only"
iptables -A FORWARD -s 10.8.0.42 -d 10.20.0.0/24 -j DROP -m comment --comment "user:dev1 deny_rest"
```

### Scenario 3: Time-Limited Contractor Access

**Setup:**
```sql
INSERT INTO user_network_access (user_id, network_id, access_type, expires_at)
VALUES ('contractor-123', 'customer-network-id', 'full', NOW() + INTERVAL '30 days');
```

**Automatic Expiration:**
```go
// Cron job runs every hour
func CleanupExpiredAccess() {
    ctx := context.Background()

    // Find expired access grants
    expired := repo.FindExpiredNetworkAccess(ctx)

    for _, access := range expired {
        // Clear firewall rules
        firewall.ClearUserChain(access.UserID)

        // Mark as inactive
        repo.DeactivateNetworkAccess(ctx, access.ID)

        // Audit log
        repo.LogNetworkAccess(ctx, access.UserID, "access_expired", access.NetworkID)
    }
}
```

---

## 10. Security Considerations

### 10.1 Defense in Depth

**Layer 1: VPN Authentication**
- Strong password/MFA required
- WireGuard public key validation
- Rate limiting on authentication attempts

**Layer 2: IP Allocation**
- Unique IP per user
- IP-to-user mapping tracked
- No IP reuse until user disconnects

**Layer 3: Firewall Rules**
- Kernel-level enforcement (iptables/nftables)
- Default-deny policy
- User-specific chains

**Layer 4: Application-Level ACLs**
- Database-driven permissions
- Real-time rule synchronization
- Audit logging

### 10.2 Attack Mitigation

**IP Spoofing:**
- Mitigated by VPN authentication
- Source IP validation in FORWARD chain
- RPF (Reverse Path Filtering) enabled

**Privilege Escalation:**
- Users cannot modify their own firewall rules
- Admin-only API endpoints for access grants
- Two-factor authentication required for sensitive operations

**DoS/Resource Exhaustion:**
- Connection rate limiting per user
- Bandwidth quotas per user
- Automatic disconnection after idle timeout

---

## 11. Performance Optimization

### 11.1 Firewall Rule Optimization

**Rule Consolidation:**
```bash
# Instead of 100 individual rules:
iptables -A FORWARD -s 10.8.0.10 -d 192.168.1.0/24 -j ACCEPT
iptables -A FORWARD -s 10.8.0.11 -d 192.168.1.0/24 -j ACCEPT
...

# Use ipset for scalability:
ipset create engineering_users hash:ip
ipset add engineering_users 10.8.0.10
ipset add engineering_users 10.8.0.11
...
iptables -A FORWARD -m set --match-set engineering_users src -d 192.168.1.0/24 -j ACCEPT
```

### 11.2 Caching Strategy

- Cache firewall rules in `firewall_rules_cache` table
- Invalidate cache on permission changes
- Redis cache for user VPN IP lookups
- Materialized view refresh after bulk operations

---

## 12. Monitoring & Alerting

### 12.1 Metrics to Track

- Active VPN connections per user
- Network access attempts (allowed vs denied)
- Firewall rule application latency
- VPN IP pool utilization
- Access grant expirations (upcoming)

### 12.2 Alerts

- **Critical**: Firewall rule application failure
- **Warning**: VPN IP pool >80% utilized
- **Info**: Access grant expiring in <7 days
- **Security**: Multiple denied access attempts from same user

---

## APPENDIX: SQL Queries

### Get User's Allowed Networks

```sql
SELECT
    n.network_name,
    n.network_cidr,
    una.access_type,
    una.expires_at,
    vua.vpn_ip AS user_vpn_ip
FROM user_network_access una
JOIN networks n ON una.network_id = n.id
LEFT JOIN vpn_user_allocations vua ON vua.user_id = una.user_id
WHERE una.user_id = :user_id
  AND una.is_active = TRUE
  AND (una.expires_at IS NULL OR una.expires_at > NOW())
ORDER BY n.network_name;
```

### Get All Active Firewall Rules

```sql
SELECT
    u.email,
    vua.vpn_ip AS source_ip,
    n.network_cidr AS destination,
    una.access_type,
    frc.rule_content
FROM user_network_access una
JOIN users u ON una.user_id = u.id
JOIN networks n ON una.network_id = n.id
JOIN vpn_user_allocations vua ON vua.user_id = una.user_id
LEFT JOIN firewall_rules_cache frc ON frc.user_id = una.user_id
WHERE una.is_active = TRUE
  AND vua.is_active = TRUE
  AND (una.expires_at IS NULL OR una.expires_at > NOW())
ORDER BY u.email, n.network_name;
```

---

**End of Document**
