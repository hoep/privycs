# Agent User Access Synchronization Protocol

**Version:** 1.0.0
**Date:** 2025-01-24
**Architecture Decision:** Option B - Agent-Based Firewall Enforcement

---

## Architecture Overview

### Responsibility Distribution:

**Gateway Responsibilities:**
- Store user network access grants in database
- Generate firewall rules based on grants
- Sync user access data to agents via WebSocket
- Manage VPN IP allocations
- Collect and store audit logs from agents

**Agent Responsibilities:**
- Apply firewall rules locally (iptables/nftables)
- Track VPN user connections (WireGuard/OpenVPN)
- Map VPN IPs to user_ids
- Enforce network access policies at kernel level
- Send audit logs back to gateway

---

## WebSocket Message Protocol Extensions

### Message Type: user_access_sync

**Direction**: Gateway → Agent

**Purpose**: Sync complete user access mapping to agent

**Frequency**:
- On agent connect/reconnect
- On user access grant/revoke
- Every 5 minutes (full sync)

**Payload Structure**:
```json
{
  "type": "user_access_sync",
  "timestamp": "2025-01-24T12:00:00Z",
  "agent_id": "agent-123",
  "data": {
    "sync_type": "full",
    "users": [
      {
        "user_id": "user-456",
        "user_email": "john@example.com",
        "vpn_ip": "10.8.0.42",
        "is_active": true,
        "network_access": [
          {
            "network_id": "uuid-network-1",
            "network_name": "Engineering Network",
            "network_cidr": "192.168.100.0/24",
            "access_type": "full",
            "allowed_protocols": null,
            "allowed_ports": null,
            "denied_ports": null,
            "expires_at": null
          },
          {
            "network_id": "uuid-network-2",
            "network_name": "Dev Network",
            "network_cidr": "10.10.0.0/24",
            "access_type": "ssh_only",
            "allowed_protocols": ["tcp"],
            "allowed_ports": [22],
            "denied_ports": [],
            "expires_at": "2025-02-24T00:00:00Z"
          }
        ],
        "firewall_rules": [
          {
            "rule_id": "uuid-rule-1",
            "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment 'user:john network:engineering full'",
            "action": "ACCEPT",
            "priority": 100
          },
          {
            "rule_id": "uuid-rule-2",
            "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 10.10.0.0/24 -p tcp --dport 22 -j ACCEPT -m comment --comment 'user:john network:dev ssh_only'",
            "action": "ACCEPT",
            "priority": 100
          },
          {
            "rule_id": "uuid-rule-3",
            "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 10.10.0.0/24 -j DROP -m comment --comment 'user:john network:dev ssh_only_deny_rest'",
            "action": "DROP",
            "priority": 200
          },
          {
            "rule_id": "uuid-rule-4",
            "rule_content": "iptables -A FORWARD -s 10.8.0.42 -j DROP -m comment --comment 'user:john default_deny'",
            "action": "DROP",
            "priority": 999
          }
        ]
      }
    ],
    "sync_id": "uuid-sync-123",
    "total_users": 1
  }
}
```

**Agent Response**:
```json
{
  "type": "user_access_sync_response",
  "timestamp": "2025-01-24T12:00:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "sync_id": "uuid-sync-123",
    "users_synced": 1,
    "rules_applied": 4,
    "rules_failed": 0,
    "errors": [],
    "applied_at": "2025-01-24T12:00:01Z"
  }
}
```

### Message Type: user_access_update

**Direction**: Gateway → Agent

**Purpose**: Incremental update when single user access changes

**Payload Structure**:
```json
{
  "type": "user_access_update",
  "timestamp": "2025-01-24T12:30:00Z",
  "agent_id": "agent-123",
  "data": {
    "operation": "grant",
    "user_id": "user-456",
    "user_email": "john@example.com",
    "vpn_ip": "10.8.0.42",
    "network_access": {
      "network_id": "uuid-network-3",
      "network_name": "Production Network",
      "network_cidr": "10.20.0.0/24",
      "access_type": "web_only",
      "allowed_protocols": ["tcp"],
      "allowed_ports": [80, 443],
      "denied_ports": [],
      "expires_at": null
    },
    "firewall_rules": [
      {
        "rule_id": "uuid-rule-5",
        "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 10.20.0.0/24 -p tcp -m multiport --dports 80,443 -j ACCEPT -m comment --comment 'user:john network:production web_only'",
        "action": "ACCEPT",
        "priority": 100
      },
      {
        "rule_id": "uuid-rule-6",
        "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 10.20.0.0/24 -j DROP -m comment --comment 'user:john network:production web_only_deny_rest'",
        "action": "DROP",
        "priority": 200
      }
    ]
  }
}
```

**Operations**: `grant`, `revoke`, `update`

**Agent Response**:
```json
{
  "type": "user_access_update_response",
  "timestamp": "2025-01-24T12:30:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "operation": "grant",
    "user_id": "user-456",
    "rules_applied": 2,
    "applied_at": "2025-01-24T12:30:01Z"
  }
}
```

### Message Type: user_access_revoke

**Direction**: Gateway → Agent

**Purpose**: Revoke user access and remove firewall rules

**Payload Structure**:
```json
{
  "type": "user_access_revoke",
  "timestamp": "2025-01-24T13:00:00Z",
  "agent_id": "agent-123",
  "data": {
    "user_id": "user-456",
    "network_id": "uuid-network-3",
    "vpn_ip": "10.8.0.42",
    "rules_to_remove": [
      "uuid-rule-5",
      "uuid-rule-6"
    ]
  }
}
```

**Agent Response**:
```json
{
  "type": "user_access_revoke_response",
  "timestamp": "2025-01-24T13:00:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "user_id": "user-456",
    "network_id": "uuid-network-3",
    "rules_removed": 2,
    "removed_at": "2025-01-24T13:00:01Z"
  }
}
```

---

## Agent-Side Data Storage

### In-Memory Cache Structure

**Agent maintains local cache of user access data**:

```go
// Agent-side cache (in-memory)
type UserAccessCache struct {
    sync.RWMutex
    users map[string]*UserAccessData // key: user_id
}

type UserAccessData struct {
    UserID         string
    UserEmail      string
    VPNIP          net.IP
    IsActive       bool
    NetworkAccess  map[string]*NetworkAccessGrant // key: network_id
    FirewallRules  []*FirewallRule
    LastSyncedAt   time.Time
}

type NetworkAccessGrant struct {
    NetworkID        string
    NetworkName      string
    NetworkCIDR      string
    AccessType       string
    AllowedProtocols []string
    AllowedPorts     []int
    DeniedPorts      []int
    ExpiresAt        *time.Time
}

type FirewallRule struct {
    RuleID      string
    RuleContent string
    Action      string
    Priority    int
    IsApplied   bool
}
```

### Cache Operations

**On user_access_sync**:
```go
func (c *UserAccessCache) SyncUsers(users []*UserAccessData) error {
    c.Lock()
    defer c.Unlock()

    // Clear existing cache
    c.users = make(map[string]*UserAccessData)

    // Populate from sync data
    for _, user := range users {
        c.users[user.UserID] = user
    }

    return nil
}
```

**On user_access_update**:
```go
func (c *UserAccessCache) UpdateUserAccess(userID string, grant *NetworkAccessGrant, rules []*FirewallRule) error {
    c.Lock()
    defer c.Unlock()

    user, exists := c.users[userID]
    if !exists {
        user = &UserAccessData{
            UserID:        userID,
            NetworkAccess: make(map[string]*NetworkAccessGrant),
        }
        c.users[userID] = user
    }

    user.NetworkAccess[grant.NetworkID] = grant
    user.FirewallRules = append(user.FirewallRules, rules...)

    return nil
}
```

**On user_access_revoke**:
```go
func (c *UserAccessCache) RevokeUserAccess(userID, networkID string, ruleIDs []string) error {
    c.Lock()
    defer c.Unlock()

    user, exists := c.users[userID]
    if !exists {
        return fmt.Errorf("user not found in cache: %s", userID)
    }

    // Remove network access
    delete(user.NetworkAccess, networkID)

    // Remove firewall rules
    user.FirewallRules = filterRules(user.FirewallRules, ruleIDs)

    return nil
}
```

**Lookup by VPN IP** (for incoming connections):
```go
func (c *UserAccessCache) GetUserByVPNIP(vpnIP net.IP) (*UserAccessData, error) {
    c.RLock()
    defer c.RUnlock()

    for _, user := range c.users {
        if user.VPNIP.Equal(vpnIP) {
            return user, nil
        }
    }

    return nil, fmt.Errorf("user not found for VPN IP: %s", vpnIP)
}
```

---

## VPN User Connection Flow

### WireGuard User Connect (Agent-Side)

**1. Agent detects new WireGuard peer connection**:
```bash
# WireGuard PostUp hook on agent
/usr/local/bin/agent-vpn-user-connect.sh "$WG_PEER_PUBLIC_KEY" "$WG_PEER_ENDPOINT"
```

**2. Agent script calls local agent API**:
```bash
curl -X POST http://localhost:8081/internal/vpn/user-connected \
  -H "Content-Type: application/json" \
  -d '{
    "public_key": "'"$WG_PEER_PUBLIC_KEY"'",
    "endpoint": "'"$WG_PEER_ENDPOINT"'",
    "interface": "wg0"
  }'
```

**3. Agent processes connection**:
```go
func (a *Agent) HandleVPNUserConnected(publicKey, endpoint, interfaceName string) error {
    // 1. Get VPN IP from WireGuard AllowedIPs
    vpnIP := a.getVPNIPFromPeer(publicKey)

    // 2. Lookup user in local cache by VPN IP
    user, err := a.userAccessCache.GetUserByVPNIP(vpnIP)
    if err != nil {
        // User not in cache, request from gateway
        return a.requestUserAccessSync(vpnIP)
    }

    // 3. Apply firewall rules for this user
    err = a.applyUserFirewallRules(user)
    if err != nil {
        log.Printf("[Agent] Failed to apply firewall rules for user %s: %v", user.UserID, err)
        return err
    }

    // 4. Send connection event to gateway via WebSocket
    a.sendVPNUserConnectedEvent(user.UserID, vpnIP, interfaceName, endpoint)

    return nil
}
```

**4. Agent sends WebSocket message to Gateway**:
```json
{
  "type": "vpn_user_connected",
  "timestamp": "2025-01-24T12:00:00Z",
  "agent_id": "agent-123",
  "data": {
    "user_id": "user-456",
    "vpn_ip": "10.8.0.42",
    "interface_name": "wg0",
    "public_key": "wireguard-public-key-base64",
    "endpoint": "1.2.3.4:51820"
  }
}
```

**5. Gateway updates last_handshake in DB and responds**:
```json
{
  "type": "vpn_user_connected_response",
  "timestamp": "2025-01-24T12:00:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "user_id": "user-456",
    "acknowledged": true
  }
}
```

---

## VPN IP to User Mapping

### Pre-Allocation Strategy

**Gateway allocates VPN IPs BEFORE user connects**:

1. Admin grants network access to user
2. Gateway checks if user has VPN IP allocation
3. If not, Gateway allocates IP from pool
4. Gateway sends `user_access_sync` to agent with vpn_ip
5. Agent updates local cache: user_id → vpn_ip mapping
6. When user connects with this IP, agent knows user_id

### WireGuard Configuration Generation

**Gateway generates WireGuard config for user**:
```ini
[Interface]
# User: john@example.com (user-456)
PrivateKey = <USER_PRIVATE_KEY>
Address = 10.8.0.42/32
DNS = 10.8.0.1

[Peer]
# Gateway Agent: agent-123
PublicKey = <AGENT_PUBLIC_KEY>
Endpoint = agent-123.example.com:51820
AllowedIPs = 192.168.100.0/24, 10.10.0.0/24
PersistentKeepalive = 25
```

**Agent WireGuard config includes peer**:
```ini
[Peer]
# User: john@example.com (user-456)
PublicKey = <USER_PUBLIC_KEY>
AllowedIPs = 10.8.0.42/32
```

---

## Firewall Rule Application (Agent-Side)

### Rule Application Function

```go
func (a *Agent) applyUserFirewallRules(user *UserAccessData) error {
    log.Printf("[Agent] Applying firewall rules for user %s (%s)", user.UserID, user.VPNIP)

    // 1. Create user-specific iptables chain
    chainName := fmt.Sprintf("PRIVYCS_USER_%s", sanitizeUserID(user.UserID))
    err := a.createIPTablesChain(chainName)
    if err != nil {
        return fmt.Errorf("failed to create chain: %w", err)
    }

    // 2. Add rules to chain (sorted by priority)
    sort.Slice(user.FirewallRules, func(i, j int) bool {
        return user.FirewallRules[i].Priority < user.FirewallRules[j].Priority
    })

    for _, rule := range user.FirewallRules {
        err := a.executeIPTablesRule(rule.RuleContent)
        if err != nil {
            log.Printf("[Agent] Failed to apply rule %s: %v", rule.RuleID, err)
            continue
        }
        rule.IsApplied = true
    }

    // 3. Link user chain to FORWARD chain
    err = a.linkUserChain(chainName)
    if err != nil {
        return fmt.Errorf("failed to link chain: %w", err)
    }

    log.Printf("[Agent] Successfully applied %d rules for user %s", len(user.FirewallRules), user.UserID)
    return nil
}
```

### Atomic Rule Update

```go
func (a *Agent) updateUserFirewallRules(userID string, newRules []*FirewallRule) error {
    // 1. Create temporary chain
    tmpChainName := fmt.Sprintf("PRIVYCS_USER_%s_TMP", sanitizeUserID(userID))
    err := a.createIPTablesChain(tmpChainName)
    if err != nil {
        return err
    }

    // 2. Add all new rules to temp chain
    for _, rule := range newRules {
        err := a.executeIPTablesRule(rule.RuleContent)
        if err != nil {
            a.deleteIPTablesChain(tmpChainName)
            return err
        }
    }

    // 3. Atomic swap: rename chains
    chainName := fmt.Sprintf("PRIVYCS_USER_%s", sanitizeUserID(userID))
    err = a.swapIPTablesChains(chainName, tmpChainName)
    if err != nil {
        a.deleteIPTablesChain(tmpChainName)
        return err
    }

    // 4. Delete old chain
    a.deleteIPTablesChain(tmpChainName)

    return nil
}
```

---

## Audit Logging Flow

### Agent collects connection logs

**Using iptables LOG target**:
```bash
iptables -A FORWARD -s 10.8.0.42 -j LOG --log-prefix "PRIVYCS_ACCESS: " --log-level 4
```

**Agent parses syslog**:
```go
func (a *Agent) parseFirewallLog(logLine string) *NetworkAccessLog {
    // Parse log line: "PRIVYCS_ACCESS: SRC=10.8.0.42 DST=192.168.100.50 PROTO=TCP DPT=22"
    log := &NetworkAccessLog{
        AgentID:   a.id,
        CreatedAt: time.Now(),
    }

    // Extract fields
    log.SourceIP = extractIP(logLine, "SRC")
    log.DestinationIP = extractIP(logLine, "DST")
    log.Protocol = extractValue(logLine, "PROTO")
    log.DestinationPort = extractPort(logLine, "DPT")

    // Lookup user by VPN IP
    user, err := a.userAccessCache.GetUserByVPNIP(log.SourceIP)
    if err == nil {
        log.UserID = user.UserID
    }

    // Lookup network
    log.DestinationNetworkID = a.findNetworkForIP(log.DestinationIP)

    return log
}
```

**Agent batches and sends logs to Gateway**:
```go
func (a *Agent) sendAuditLogsBatch() {
    logs := a.collectAuditLogs()
    if len(logs) == 0 {
        return
    }

    msg := &WebSocketMessage{
        Type:      "network_access_log",
        Timestamp: time.Now(),
        AgentID:   a.id,
        Data: map[string]interface{}{
            "logs": logs,
        },
    }

    a.wsManager.SendMessage(msg)
}
```

---

## Implementation Priority

### Phase 1: Gateway Database & API (Week 1)
- ✅ Database migration
- ✅ Repository layer
- ✅ HTTP API endpoints
- ✅ User access grant/revoke logic

### Phase 2: Gateway Firewall Rule Generation (Week 1-2)
- ✅ Rule generator service
- ✅ Rule templates for access types
- ✅ VPN IP allocation logic

### Phase 3: Gateway WebSocket Protocol (Week 2)
- ✅ WebSocket message handlers
- ✅ user_access_sync implementation
- ✅ user_access_update implementation
- ✅ Sync scheduler (every 5 minutes)

### Phase 4: Agent User Access Cache (Week 2-3)
- ✅ In-memory cache implementation
- ✅ Cache sync handlers
- ✅ VPN IP to user_id mapping

### Phase 5: Agent Firewall Application (Week 3)
- ✅ iptables chain management
- ✅ Rule application logic
- ✅ Atomic rule updates

### Phase 6: Agent VPN Integration (Week 3-4)
- ✅ WireGuard PostUp/PostDown hooks
- ✅ User connect/disconnect handlers
- ✅ Audit log collection

### Phase 7: Frontend UI (Week 4)
- ✅ User network access management
- ✅ VPN IP allocation view
- ✅ Audit log viewer

---

## Summary

**Architecture**: Agent-Based Firewall Enforcement

**Gateway Role**:
- Database master (single source of truth)
- Rule generation
- User access sync to agents
- Audit log aggregation

**Agent Role**:
- Local user access cache
- Firewall rule application (iptables)
- VPN user connection tracking
- Audit log collection

**Communication**:
- Gateway → Agent: user_access_sync, user_access_update, user_access_revoke
- Agent → Gateway: vpn_user_connected, vpn_user_disconnected, network_access_log

**CRITICAL**: Agent must maintain accurate VPN IP → user_id mapping before users connect!
