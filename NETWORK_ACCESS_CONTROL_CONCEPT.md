# Network Access Control (NAC) Policies - Architecture Concept

**Version:** 1.0.0
**Date:** 2025-11-09
**Status:** DRAFT - Design Phase
**Target Release:** v0.8.0.x

---

## Executive Summary

This document defines the architecture and implementation strategy for Network Access Control Policies in Privycs VPN Management Platform. The NAC system replaces the removed Kill Switch functionality with proper VPN server-side access control mechanisms based on user groups, peer permissions, and FORWARD chain firewall rules.

### Key Objectives

1. **User Group-Based Access Control**: Define network access based on user group membership
2. **Peer Permission Management**: Granular control over which peers can access which networks
3. **FORWARD Chain Firewall Rules**: Proper iptables/ip6tables rules for routing control
4. **Authentication Integration**: Seamless integration with existing user authentication
5. **Zero-Trust Architecture**: Default deny, explicit allow policy model

---

## 1. System Architecture

### 1.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Gateway (Central Control)                │
├─────────────────────────────────────────────────────────────┤
│  ┌──────────────────┐  ┌──────────────────┐  ┌────────────┐│
│  │ User Management  │  │  Group Manager   │  │ NAC Engine ││
│  │   - Users        │  │  - User Groups   │  │ - Policies ││
│  │   - Auth         │  │  - Permissions   │  │ - Rules    ││
│  └──────────────────┘  └──────────────────┘  └────────────┘│
│                                                              │
│  ┌──────────────────────────────────────────────────────┐  │
│  │         NAC Policy Engine & Rule Generator           │  │
│  │  - Evaluate user → group → network mappings          │  │
│  │  - Generate iptables FORWARD rules                   │  │
│  │  - Push rules to agents via WebSocket                │  │
│  └──────────────────────────────────────────────────────┘  │
└──────────────────────┬──────────────────────────────────────┘
                       │ WebSocket Commands
                       │
        ┌──────────────┼──────────────┐
        ▼              ▼              ▼
   ┌────────┐     ┌────────┐     ┌────────┐
   │ Agent1 │     │ Agent2 │     │ Agent3 │
   │        │     │        │     │        │
   │ Applies│     │ Applies│     │ Applies│
   │ Rules  │     │ Rules  │     │ Rules  │
   └────────┘     └────────┘     └────────┘
```

### 1.2 Core Components

#### 1.2.1 User Groups Service
- Manage user group definitions
- Assign users to groups
- Define group hierarchies (optional: parent/child relationships)
- Group-based access templates

#### 1.2.2 Network Resources Manager
- Define network segments (CIDR blocks)
- Label networks (e.g., "Production", "Development", "DMZ")
- Network grouping for policy assignment
- Port/protocol definitions per network

#### 1.2.3 Access Policy Engine
- Policy evaluation logic
- Rule generation from policies
- Conflict resolution (most restrictive wins)
- Policy versioning and audit trail

#### 1.2.4 Firewall Rule Generator
- Translate policies to iptables rules
- IPv4 and IPv6 support
- FORWARD chain rule management
- Rule ordering and optimization

#### 1.2.5 Agent Command Interface
- WebSocket command protocol for NAC
- Real-time rule updates
- Rule application verification
- Rollback mechanism on failure

---

## 2. Data Model

### 2.1 Database Schema

#### 2.1.1 User Groups Table

```sql
CREATE TABLE user_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    priority INTEGER DEFAULT 0,  -- Higher priority = more restrictive
    parent_group_id UUID REFERENCES user_groups(id) ON DELETE SET NULL,
    is_system_group BOOLEAN DEFAULT FALSE,  -- Built-in groups
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID REFERENCES users(id),

    CONSTRAINT group_name_valid CHECK (name ~ '^[a-zA-Z0-9_-]+$')
);

CREATE INDEX idx_user_groups_name ON user_groups(name);
CREATE INDEX idx_user_groups_parent ON user_groups(parent_group_id);
```

#### 2.1.2 User Group Memberships

```sql
CREATE TABLE user_group_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    assigned_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    assigned_by UUID REFERENCES users(id),
    expires_at TIMESTAMP WITH TIME ZONE,  -- Optional expiration

    UNIQUE(user_id, group_id)
);

CREATE INDEX idx_ugm_user ON user_group_memberships(user_id);
CREATE INDEX idx_ugm_group ON user_group_memberships(group_id);
CREATE INDEX idx_ugm_expires ON user_group_memberships(expires_at)
    WHERE expires_at IS NOT NULL;
```

#### 2.1.3 Network Resources

```sql
CREATE TABLE network_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    network_cidr CIDR NOT NULL,  -- PostgreSQL CIDR type
    network_type VARCHAR(50),  -- 'production', 'development', 'dmz', etc.
    environment VARCHAR(50),   -- 'prod', 'staging', 'dev'
    agent_id VARCHAR(255),     -- Which agent manages this network
    vlan_id INTEGER,           -- Optional VLAN tagging
    is_internal BOOLEAN DEFAULT TRUE,
    is_sensitive BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT valid_network_type CHECK (
        network_type IN ('production', 'development', 'dmz', 'management', 'guest')
    )
);

CREATE INDEX idx_network_resources_cidr ON network_resources USING GIST(network_cidr inet_ops);
CREATE INDEX idx_network_resources_agent ON network_resources(agent_id);
CREATE INDEX idx_network_resources_type ON network_resources(network_type);
```

#### 2.1.4 Network Access Policies

```sql
CREATE TABLE network_access_policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    description TEXT,
    group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES network_resources(id) ON DELETE CASCADE,

    -- Access control
    action VARCHAR(20) NOT NULL DEFAULT 'ALLOW',  -- ALLOW, DENY
    priority INTEGER DEFAULT 100,  -- Lower number = higher priority

    -- Protocol/Port restrictions
    allowed_protocols TEXT[],  -- ['tcp', 'udp', 'icmp']
    allowed_ports INTEGER[],   -- [80, 443, 22]
    port_ranges INT4RANGE[],   -- [(1024,65535)]

    -- Time-based access
    time_restrictions JSONB,   -- {"days": ["mon","tue"], "hours": "09:00-17:00"}

    -- Conditions
    require_mfa BOOLEAN DEFAULT FALSE,
    require_compliant_device BOOLEAN DEFAULT FALSE,
    max_sessions INTEGER,      -- Concurrent session limit

    -- Lifecycle
    enabled BOOLEAN DEFAULT TRUE,
    valid_from TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    valid_until TIMESTAMP WITH TIME ZONE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID REFERENCES users(id),

    CONSTRAINT valid_action CHECK (action IN ('ALLOW', 'DENY')),
    UNIQUE(group_id, network_id, priority)
);

CREATE INDEX idx_nap_group ON network_access_policies(group_id);
CREATE INDEX idx_nap_network ON network_access_policies(network_id);
CREATE INDEX idx_nap_enabled ON network_access_policies(enabled) WHERE enabled = TRUE;
CREATE INDEX idx_nap_priority ON network_access_policies(priority);
```

#### 2.1.5 Peer Network Permissions

```sql
CREATE TABLE peer_network_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    peer_id UUID NOT NULL REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES network_resources(id) ON DELETE CASCADE,

    -- Computed from user groups or direct assignment
    permission_source VARCHAR(50) NOT NULL,  -- 'user_group', 'direct', 'inherited'
    source_policy_id UUID REFERENCES network_access_policies(id) ON DELETE CASCADE,

    -- Access details
    action VARCHAR(20) NOT NULL DEFAULT 'ALLOW',
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],

    -- Tracking
    granted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_verified TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,

    -- Metadata
    metadata JSONB,  -- Additional context

    CONSTRAINT valid_permission_source CHECK (
        permission_source IN ('user_group', 'direct', 'inherited')
    ),
    UNIQUE(peer_id, network_id)
);

CREATE INDEX idx_pnp_peer ON peer_network_permissions(peer_id);
CREATE INDEX idx_pnp_network ON peer_network_permissions(network_id);
CREATE INDEX idx_pnp_source_policy ON peer_network_permissions(source_policy_id);
CREATE INDEX idx_pnp_expires ON peer_network_permissions(expires_at)
    WHERE expires_at IS NOT NULL;
```

#### 2.1.6 Applied Firewall Rules (Audit)

```sql
CREATE TABLE applied_firewall_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id VARCHAR(255) NOT NULL,
    rule_hash VARCHAR(64) NOT NULL,  -- SHA256 of rule content
    rule_type VARCHAR(50) NOT NULL,  -- 'FORWARD', 'INPUT', 'OUTPUT'
    chain_name VARCHAR(50) NOT NULL,
    rule_number INTEGER,

    -- Rule content
    iptables_command TEXT NOT NULL,
    ip_version INTEGER NOT NULL,  -- 4 or 6

    -- Source tracking
    policy_id UUID REFERENCES network_access_policies(id) ON DELETE SET NULL,
    peer_id UUID REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    network_id UUID REFERENCES network_resources(id) ON DELETE CASCADE,

    -- Lifecycle
    applied_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    removed_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE,

    -- Verification
    last_verified TIMESTAMP WITH TIME ZONE,
    verification_status VARCHAR(50),  -- 'active', 'missing', 'modified'

    CONSTRAINT valid_ip_version CHECK (ip_version IN (4, 6)),
    CONSTRAINT valid_rule_type CHECK (rule_type IN ('FORWARD', 'INPUT', 'OUTPUT'))
);

CREATE INDEX idx_afr_agent ON applied_firewall_rules(agent_id);
CREATE INDEX idx_afr_active ON applied_firewall_rules(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_afr_policy ON applied_firewall_rules(policy_id);
CREATE INDEX idx_afr_hash ON applied_firewall_rules(rule_hash);
```

---

## 3. Policy Evaluation Engine

### 3.1 Evaluation Flow

```
User connects via VPN Peer
        │
        ▼
1. Identify User from Peer
        │
        ▼
2. Load User's Groups
        │
        ▼
3. Load All Policies for Groups
        │
        ▼
4. Evaluate Policies (priority order)
        │
        ├─→ DENY policies first (higher priority)
        └─→ ALLOW policies second
        │
        ▼
5. Resolve Conflicts
        │  (Most restrictive wins)
        ▼
6. Generate Firewall Rules
        │
        ▼
7. Apply to Agent via WebSocket
        │
        ▼
8. Verify Application
        │
        ▼
9. Store in applied_firewall_rules
```

### 3.2 Policy Resolution Algorithm

```go
type PolicyEvaluator struct {
    userGroups     []UserGroup
    policies       []NetworkAccessPolicy
    networks       []NetworkResource
}

func (pe *PolicyEvaluator) EvaluateAccess(
    userID uuid.UUID,
    peerID uuid.UUID,
) ([]EffectivePermission, error) {

    // 1. Get all user groups (including inherited)
    groups := pe.getUserGroupsWithInheritance(userID)

    // 2. Get all policies for these groups
    policies := pe.getPoliciesForGroups(groups)

    // 3. Sort by priority (DENY first, then by priority number)
    sort.Slice(policies, func(i, j int) bool {
        if policies[i].Action == "DENY" && policies[j].Action == "ALLOW" {
            return true
        }
        if policies[i].Action == "ALLOW" && policies[j].Action == "DENY" {
            return false
        }
        return policies[i].Priority < policies[j].Priority
    })

    // 4. Build effective permissions map
    effectivePerms := make(map[uuid.UUID]*EffectivePermission)

    for _, policy := range policies {
        networkID := policy.NetworkID

        // If we already have a DENY for this network, skip
        if perm, exists := effectivePerms[networkID]; exists {
            if perm.Action == "DENY" {
                continue
            }
        }

        // Check time restrictions
        if !pe.checkTimeRestrictions(policy) {
            continue
        }

        // Check conditions (MFA, device compliance)
        if !pe.checkConditions(policy, userID) {
            continue
        }

        // Apply policy
        effectivePerms[networkID] = &EffectivePermission{
            NetworkID:         networkID,
            Action:            policy.Action,
            AllowedProtocols:  policy.AllowedProtocols,
            AllowedPorts:      policy.AllowedPorts,
            SourcePolicyID:    policy.ID,
        }
    }

    // 5. Convert map to slice
    result := make([]EffectivePermission, 0, len(effectivePerms))
    for _, perm := range effectivePerms {
        result = append(result, *perm)
    }

    return result, nil
}
```

### 3.3 Conflict Resolution Rules

**Priority Order:**
1. **Explicit DENY** always wins
2. **Higher priority number** wins (lower number = higher priority)
3. **More specific network** (smaller CIDR) wins over less specific
4. **Group hierarchy**: Child group policies override parent group policies
5. **Default**: If no policy matches, DENY (Zero-Trust)

**Example Scenarios:**

```
Scenario 1: Conflicting ALLOW/DENY
- Group "Developers" has ALLOW policy for 10.0.0.0/8
- Group "Contractors" has DENY policy for 10.0.0.0/8
- User is in both groups
- Result: DENY (DENY always wins)

Scenario 2: Priority Resolution
- Policy A: Priority 10, ALLOW 10.0.0.0/8
- Policy B: Priority 50, DENY 10.0.0.0/8
- Result: ALLOW (Priority 10 is higher than 50)

Scenario 3: Network Specificity
- Policy A: ALLOW 10.0.0.0/8 (broad)
- Policy B: DENY 10.0.1.0/24 (specific)
- Request for 10.0.1.100
- Result: DENY (more specific wins)
```

---

## 4. Firewall Rule Generation

### 4.1 FORWARD Chain Architecture

```bash
# Main FORWARD chain structure
iptables -P FORWARD DROP  # Default policy: DROP

# Create custom chains
iptables -N PRIVYCS_FORWARD_IN   # Incoming to networks
iptables -N PRIVYCS_FORWARD_OUT  # Outgoing from networks
iptables -N PRIVYCS_NAC_RULES    # NAC-generated rules

# Jump to custom chains
iptables -A FORWARD -m comment --comment "Privycs NAC Processing" \
    -j PRIVYCS_NAC_RULES

# Within PRIVYCS_NAC_RULES chain, organize by peer
iptables -A PRIVYCS_NAC_RULES -i wg0 -s 10.8.0.5/32 \
    -m comment --comment "NAC: peer-alice" \
    -j PRIVYCS_PEER_alice

# Peer-specific chain with network access rules
iptables -N PRIVYCS_PEER_alice
iptables -A PRIVYCS_PEER_alice -d 10.100.0.0/24 -p tcp --dport 443 \
    -m comment --comment "NAC: Allow HTTPS to Production" \
    -j ACCEPT
iptables -A PRIVYCS_PEER_alice -d 10.200.0.0/24 -p tcp --dport 22 \
    -m comment --comment "NAC: Allow SSH to Development" \
    -j ACCEPT
iptables -A PRIVYCS_PEER_alice \
    -m comment --comment "NAC: Default deny for peer-alice" \
    -j DROP
```

### 4.2 Rule Generation Logic

```go
type FirewallRuleGenerator struct {
    ipVersion int  // 4 or 6
}

func (g *FirewallRuleGenerator) GenerateRulesForPeer(
    peer *WireGuardPeer,
    permissions []EffectivePermission,
) []FirewallRule {

    rules := make([]FirewallRule, 0)
    peerChainName := fmt.Sprintf("PRIVYCS_PEER_%s", sanitizeName(peer.Name))

    // 1. Create peer-specific chain
    rules = append(rules, FirewallRule{
        Action: "CREATE_CHAIN",
        Chain:  peerChainName,
        Command: fmt.Sprintf("iptables -N %s", peerChainName),
    })

    // 2. Jump from main NAC chain to peer chain
    rules = append(rules, FirewallRule{
        Chain: "PRIVYCS_NAC_RULES",
        Command: fmt.Sprintf(
            "iptables -A PRIVYCS_NAC_RULES -i %s -s %s -j %s",
            peer.Interface,
            peer.AllowedIPs[0],  // Peer's VPN IP
            peerChainName,
        ),
    })

    // 3. Add ALLOW rules for each permitted network
    for _, perm := range permissions {
        if perm.Action != "ALLOW" {
            continue
        }

        network := perm.GetNetwork()

        // Generate rule for each protocol
        for _, proto := range perm.AllowedProtocols {
            if len(perm.AllowedPorts) == 0 {
                // Allow all ports for this protocol
                rules = append(rules, FirewallRule{
                    Chain: peerChainName,
                    Command: fmt.Sprintf(
                        "iptables -A %s -d %s -p %s -j ACCEPT -m comment --comment 'NAC: %s'",
                        peerChainName,
                        network.NetworkCIDR,
                        proto,
                        perm.Description,
                    ),
                })
            } else {
                // Allow specific ports
                for _, port := range perm.AllowedPorts {
                    rules = append(rules, FirewallRule{
                        Chain: peerChainName,
                        Command: fmt.Sprintf(
                            "iptables -A %s -d %s -p %s --dport %d -j ACCEPT -m comment --comment 'NAC: %s'",
                            peerChainName,
                            network.NetworkCIDR,
                            proto,
                            port,
                            perm.Description,
                        ),
                    })
                }
            }
        }
    }

    // 4. Add default DROP at end of peer chain
    rules = append(rules, FirewallRule{
        Chain: peerChainName,
        Command: fmt.Sprintf(
            "iptables -A %s -j DROP -m comment --comment 'NAC: Default deny'",
            peerChainName,
        ),
    })

    return rules
}
```

### 4.3 Rule Application Process

```go
type RuleApplicator struct {
    agent *AgentConnection
}

func (ra *RuleApplicator) ApplyRulesToAgent(
    agentID string,
    rules []FirewallRule,
) error {

    // 1. Generate atomic update script
    script := ra.generateAtomicScript(rules)

    // 2. Send to agent via WebSocket
    cmd := WebSocketCommand{
        Type: "nac.apply_rules",
        Data: map[string]interface{}{
            "script":   script,
            "rollback": ra.generateRollbackScript(),
            "verify":   true,
        },
    }

    // 3. Wait for acknowledgment
    ack, err := ra.agent.SendCommandWithTimeout(cmd, 30*time.Second)
    if err != nil {
        return fmt.Errorf("failed to apply rules: %w", err)
    }

    // 4. Verify application
    if !ack.Success {
        return fmt.Errorf("rule application failed: %s", ack.Error)
    }

    // 5. Store in audit log
    for _, rule := range rules {
        ra.storeAppliedRule(agentID, rule)
    }

    return nil
}

func (ra *RuleApplicator) generateAtomicScript(rules []FirewallRule) string {
    script := "#!/bin/bash\nset -e\n\n"

    // Save current rules for rollback
    script += "iptables-save > /tmp/nac_rollback.rules\n\n"

    // Apply new rules
    for _, rule := range rules {
        script += rule.Command + "\n"
    }

    // Verify rules applied
    script += "\n# Verify rules\n"
    script += "if ! iptables -L PRIVYCS_NAC_RULES &>/dev/null; then\n"
    script += "  echo 'Rule verification failed' >&2\n"
    script += "  iptables-restore < /tmp/nac_rollback.rules\n"
    script += "  exit 1\n"
    script += "fi\n"

    return script
}
```

---

## 5. WebSocket Command Protocol

### 5.1 Command Structure

```json
{
  "type": "nac.apply_rules",
  "command_id": "uuid-here",
  "timestamp": "2025-11-09T15:00:00Z",
  "data": {
    "operation": "full_update",
    "ip_version": 4,
    "rules": [
      {
        "chain": "PRIVYCS_PEER_alice",
        "action": "ACCEPT",
        "source": "10.8.0.5/32",
        "destination": "10.100.0.0/24",
        "protocol": "tcp",
        "dport": 443,
        "comment": "NAC: Allow HTTPS to Production"
      }
    ],
    "verification_required": true,
    "rollback_on_error": true
  }
}
```

### 5.2 Command Types

```
nac.apply_rules       - Apply new NAC rules
nac.remove_rules      - Remove specific rules
nac.flush_peer_rules  - Remove all rules for a peer
nac.verify_rules      - Verify rules are active
nac.get_active_rules  - Retrieve currently active rules
nac.sync_state        - Full state synchronization
```

### 5.3 Agent Response

```json
{
  "command_id": "uuid-here",
  "success": true,
  "timestamp": "2025-11-09T15:00:01Z",
  "data": {
    "rules_applied": 15,
    "rules_failed": 0,
    "verification_status": "passed",
    "active_chains": [
      "PRIVYCS_NAC_RULES",
      "PRIVYCS_PEER_alice",
      "PRIVYCS_PEER_bob"
    ]
  },
  "error": null
}
```

---

## 6. User Interface Components

### 6.1 Management Views

**Network Access Control Dashboard:**
```
┌─────────────────────────────────────────────────────────┐
│ Network Access Control                                  │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ Quick Stats:                                             │
│  • Active Policies: 45                                   │
│  • User Groups: 12                                       │
│  • Protected Networks: 8                                 │
│  • Active Rules: 234 (IPv4: 180, IPv6: 54)              │
│                                                          │
│ [Create Policy] [Manage Groups] [Network Resources]     │
│                                                          │
│ Recent Policy Changes:                                   │
│  ✓ 10:30 - Policy "Dev Access" updated for group "Devs" │
│  ✓ 09:15 - New network "DMZ-Prod" added                 │
│  ⚠ 08:00 - Policy conflict resolved: Group "Admins"     │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

**Policy Editor:**
```
┌─────────────────────────────────────────────────────────┐
│ Create/Edit Access Policy                               │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ Policy Name: *                                           │
│ [Development Team SSH Access__________________]          │
│                                                          │
│ User Group: *                                            │
│ [▼ Developers                                  ]          │
│                                                          │
│ Network Resource: *                                      │
│ [▼ Development Environment (10.200.0.0/24)    ]          │
│                                                          │
│ Action: (*) Allow  ( ) Deny                             │
│                                                          │
│ Priority: [100__] (Lower = Higher Priority)             │
│                                                          │
│ Protocols & Ports:                                       │
│ ┌─────────────────────────────────────────────┐         │
│ │ [x] TCP    Ports: [22, 80, 443________]     │         │
│ │ [ ] UDP    Ports: [___________________]     │         │
│ │ [x] ICMP   (Ping)                           │         │
│ └─────────────────────────────────────────────┘         │
│                                                          │
│ Advanced Options: [▼ Show]                              │
│                                                          │
│ [ Save Policy ] [ Test Policy ] [ Cancel ]              │
└─────────────────────────────────────────────────────────┘
```

**Network Resources Manager:**
```
┌─────────────────────────────────────────────────────────┐
│ Network Resources                       [+ Add Network] │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ Filter: [All Types ▼] [All Environments ▼]  [Search...] │
│                                                          │
│ Network              CIDR            Type      Agent     │
│ ─────────────────────────────────────────────────────── │
│ Production Web     10.100.0.0/24   Production  agent-1  │
│ Production DB      10.101.0.0/24   Production  agent-1  │
│ Development        10.200.0.0/24   Development agent-2  │
│ Staging            10.201.0.0/24   Staging     agent-2  │
│ DMZ                192.168.1.0/24  DMZ         agent-1  │
│ Management         10.0.0.0/24     Management  agent-1  │
│                                                          │
│ Access Policies: 45 active policies across 6 networks   │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

### 6.2 User Group Management

```
┌─────────────────────────────────────────────────────────┐
│ User Groups                            [+ Create Group] │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ Groups (12):                                             │
│                                                          │
│ ┌─ Administrators (5 users)                             │
│ │   Priority: 1  │  System Group                        │
│ │   Full access to all networks                         │
│ │   [Edit] [View Members] [View Policies]               │
│ │                                                        │
│ ├─ Developers (23 users)                                │
│ │   Priority: 50                                         │
│ │   Access to development and staging environments      │
│ │   [Edit] [View Members] [View Policies]               │
│ │                                                        │
│ ├─ DevOps Engineers (8 users)                           │
│ │   Priority: 20                                         │
│ │   Access to production, staging, and management       │
│ │   [Edit] [View Members] [View Policies]               │
│ │                                                        │
│ └─ Contractors (12 users)                               │
│     Priority: 100                                        │
│     Limited access, expires after 90 days               │
│     [Edit] [View Members] [View Policies]               │
│                                                          │
└─────────────────────────────────────────────────────────┘
```

### 6.3 Peer Permissions View

```
┌─────────────────────────────────────────────────────────┐
│ Peer: alice@laptop (10.8.0.5)                          │
├─────────────────────────────────────────────────────────┤
│                                                          │
│ User: Alice Smith (alice@company.com)                   │
│ Groups: Developers, Contractors                         │
│                                                          │
│ Effective Network Access:                               │
│                                                          │
│ Network              Access   Protocols  Source         │
│ ─────────────────────────────────────────────────────── │
│ Development         ALLOW    TCP:22,80   Group: Devs    │
│                              ICMP                        │
│                                                          │
│ Staging             ALLOW    TCP:443     Group: Devs    │
│                              ICMP                        │
│                                                          │
│ Production Web      DENY     -           Group: Contract│
│                                                          │
│ Management          DENY     -           Default        │
│                                                          │
│ Applied Firewall Rules: 8 IPv4, 2 IPv6                  │
│ Last Sync: 2025-11-09 15:30:00                          │
│                                                          │
│ [Refresh Permissions] [View Rule Details] [Test Access] │
└─────────────────────────────────────────────────────────┘
```

---

## 7. API Endpoints

### 7.1 User Groups API

```
GET    /api/v1/nac/groups
POST   /api/v1/nac/groups
GET    /api/v1/nac/groups/{id}
PUT    /api/v1/nac/groups/{id}
DELETE /api/v1/nac/groups/{id}

POST   /api/v1/nac/groups/{id}/members
DELETE /api/v1/nac/groups/{id}/members/{user_id}
GET    /api/v1/nac/groups/{id}/members
```

### 7.2 Network Resources API

```
GET    /api/v1/nac/networks
POST   /api/v1/nac/networks
GET    /api/v1/nac/networks/{id}
PUT    /api/v1/nac/networks/{id}
DELETE /api/v1/nac/networks/{id}

GET    /api/v1/nac/networks/{id}/policies
```

### 7.3 Access Policies API

```
GET    /api/v1/nac/policies
POST   /api/v1/nac/policies
GET    /api/v1/nac/policies/{id}
PUT    /api/v1/nac/policies/{id}
DELETE /api/v1/nac/policies/{id}

POST   /api/v1/nac/policies/{id}/enable
POST   /api/v1/nac/policies/{id}/disable

GET    /api/v1/nac/policies/evaluate?user_id={id}&peer_id={id}
POST   /api/v1/nac/policies/test
```

### 7.4 Peer Permissions API

```
GET    /api/v1/nac/peers/{id}/permissions
POST   /api/v1/nac/peers/{id}/permissions/sync
GET    /api/v1/nac/peers/{id}/rules

GET    /api/v1/nac/users/{id}/effective-access
```

### 7.5 Firewall Rules API

```
GET    /api/v1/nac/agents/{id}/rules
POST   /api/v1/nac/agents/{id}/rules/apply
POST   /api/v1/nac/agents/{id}/rules/verify
DELETE /api/v1/nac/agents/{id}/rules/flush

GET    /api/v1/nac/rules/audit
GET    /api/v1/nac/rules/active
```

---

## 8. Implementation Phases

### Phase 1: Foundation (v0.8.0.1 - v0.8.0.10)

**Week 1-2: Database Schema**
- Create all NAC tables
- Write migrations (UP/DOWN)
- Create indexes and constraints
- Write seed data for system groups

**Week 3-4: Core Data Models**
- User Groups entity and repository
- Network Resources entity and repository
- Access Policies entity and repository
- Repository unit tests (90%+ coverage)

### Phase 2: Policy Engine (v0.8.0.11 - v0.8.0.20)

**Week 5-6: Policy Evaluation**
- Policy evaluator implementation
- Conflict resolution algorithm
- Time-based access validation
- Condition checking (MFA, compliance)

**Week 7-8: Rule Generation**
- Firewall rule generator
- IPv4 and IPv6 support
- Chain management
- Rule optimization

### Phase 3: Agent Integration (v0.8.0.21 - v0.8.0.30)

**Week 9-10: WebSocket Commands**
- Define NAC command protocol
- Agent-side command handlers
- Rule application logic
- Verification and rollback

**Week 11-12: State Synchronization**
- Initial rule sync on agent connect
- Incremental updates
- State verification
- Conflict resolution

### Phase 4: API Layer (v0.8.0.31 - v0.8.0.40)

**Week 13-14: REST API**
- User Groups CRUD endpoints
- Network Resources CRUD endpoints
- Access Policies CRUD endpoints
- OpenAPI documentation

**Week 15-16: Advanced APIs**
- Policy evaluation endpoint
- Peer permissions endpoint
- Rule audit endpoints
- Bulk operations

### Phase 5: Frontend (v0.8.0.41 - v0.8.0.50)

**Week 17-18: Core Components**
- NAC Dashboard view
- User Groups manager
- Network Resources manager
- Pinia stores for state management

**Week 19-20: Policy Management**
- Policy editor component
- Policy list view with filters
- Policy testing interface
- Conflict resolution UI

**Week 21-22: Integration Views**
- Peer permissions view
- User effective access view
- Rule audit log viewer
- Real-time rule sync status

### Phase 6: Testing & Refinement (v0.8.0.51 - v0.8.0.60)

**Week 23-24: Integration Testing**
- End-to-end policy workflows
- Multi-agent scenarios
- Failover and recovery
- Performance testing

**Week 25-26: Security Testing**
- Penetration testing
- Policy bypass attempts
- Privilege escalation tests
- Audit trail verification

**Week 27-28: Documentation & Release**
- User documentation
- API documentation
- Migration guide from v0.7.x
- Release v0.8.0 stable

---

## 9. Security Considerations

### 9.1 Principle of Least Privilege

- Default DENY policy for all traffic
- Explicit ALLOW rules only
- Time-limited permissions where applicable
- Regular permission review workflow

### 9.2 Audit Trail

- All policy changes logged with user, timestamp, and reason
- All rule applications tracked in database
- Failed access attempts logged
- Policy evaluation decisions recorded

### 9.3 Privilege Separation

- Separate permissions for:
  - Creating/editing policies
  - Assigning users to groups
  - Managing network resources
  - Applying firewall rules

### 9.4 Defense in Depth

- Multiple validation layers:
  - API input validation
  - Policy evaluation validation
  - Firewall rule syntax validation
  - Agent-side verification

### 9.5 Rollback Mechanisms

- Automatic rollback on rule application failure
- Manual rollback capability
- Rule snapshot before changes
- Emergency "safe mode" bypass

---

## 10. Performance Optimization

### 10.1 Caching Strategy

```go
type NACCache struct {
    userGroups          *ttlcache.Cache  // TTL: 5 minutes
    policies            *ttlcache.Cache  // TTL: 2 minutes
    effectivePermissions *ttlcache.Cache  // TTL: 1 minute
    generatedRules      *ttlcache.Cache  // TTL: 5 minutes
}

// Invalidation triggers:
// - User group membership change → invalidate user's groups cache
// - Policy change → invalidate related policies and permissions
// - Network change → invalidate related permissions and rules
```

### 10.2 Database Optimization

- Indexed columns for fast lookups
- Materialized views for complex queries
- Partitioning for audit tables (by month)
- Periodic cleanup of old audit data

### 10.3 Rule Generation Optimization

- Batch rule updates (not per-peer)
- Diff-based updates (only send changes)
- Rule deduplication
- Chain optimization (merge similar rules)

### 10.4 Agent Communication

- Compression for large rule sets
- Incremental updates only
- Batch multiple policy changes
- Rate limiting for rule updates

---

## 11. Monitoring & Observability

### 11.1 Metrics

```
# Policy metrics
nac_policies_total{action="allow|deny"}
nac_policy_evaluations_total
nac_policy_evaluation_duration_seconds
nac_policy_conflicts_total

# Rule metrics
nac_rules_applied_total{agent_id, ip_version}
nac_rules_active{agent_id}
nac_rule_application_duration_seconds
nac_rule_verification_failures_total

# Access metrics
nac_access_denied_total{peer_id, network_id}
nac_access_allowed_total{peer_id, network_id}

# Performance metrics
nac_cache_hits_total{cache_type}
nac_cache_misses_total{cache_type}
```

### 11.2 Alerts

```yaml
alerts:
  - name: HighPolicyConflictRate
    condition: nac_policy_conflicts_total > 10 in 1h
    severity: warning

  - name: RuleApplicationFailure
    condition: nac_rule_verification_failures_total > 0
    severity: critical

  - name: UnauthorizedAccessAttempt
    condition: nac_access_denied_total > 50 in 5m for same peer
    severity: warning

  - name: PolicyEvaluationSlow
    condition: nac_policy_evaluation_duration_seconds p95 > 500ms
    severity: warning
```

### 11.3 Logging

```json
{
  "timestamp": "2025-11-09T15:30:00Z",
  "level": "info",
  "event": "nac.policy_evaluated",
  "user_id": "uuid",
  "peer_id": "uuid",
  "groups": ["developers", "contractors"],
  "policies_evaluated": 15,
  "effective_permissions": 8,
  "evaluation_time_ms": 45,
  "result": "success"
}
```

---

## 12. Migration from v0.7.x

### 12.1 Compatibility

- NAC system is NEW functionality
- No breaking changes to existing features
- WireGuard peers continue to work
- Gradual rollout recommended

### 12.2 Migration Steps

1. **Upgrade to v0.8.0**
   - Run database migrations
   - Deploy new gateway binary
   - Deploy new agent binaries

2. **Create User Groups**
   - Map existing users to groups
   - Define group hierarchy
   - Assign permissions

3. **Define Network Resources**
   - Document existing networks
   - Label and categorize
   - Assign to agents

4. **Create Initial Policies**
   - Start with ALLOW all (compatible mode)
   - Gradually tighten restrictions
   - Monitor access patterns

5. **Enable NAC**
   - Test with subset of users
   - Monitor for issues
   - Rollout to all users

6. **Optimize**
   - Remove redundant policies
   - Consolidate rules
   - Fine-tune permissions

### 12.3 Rollback Plan

If issues arise:
1. Disable NAC policies globally
2. Revert to default ACCEPT policy
3. Restore from database backup if needed
4. Agent automatically removes NAC rules when disabled

---

## 13. Future Enhancements

### 13.1 Version 0.9.x

- Machine learning-based access anomaly detection
- Risk-based adaptive policies
- Geo-location based access control
- Device posture integration
- Certificate-based authentication

### 13.2 Version 1.0.x

- Multi-tenancy support
- Advanced reporting and analytics
- Compliance reporting (SOC2, ISO27001)
- Integration with SIEM systems
- API gateway integration

### 13.3 Version 1.1.x

- Service mesh integration
- Kubernetes network policies
- Container-aware access control
- Microsegmentation
- Zero-Trust Network Architecture (ZTNA)

---

## 14. Success Criteria

### 14.1 Functional Requirements

- [x] Define and assign users to groups
- [x] Define network resources with CIDR blocks
- [x] Create policies with ALLOW/DENY actions
- [x] Evaluate policies for connected peers
- [x] Generate iptables FORWARD rules
- [x] Apply rules to agents via WebSocket
- [x] Verify rule application
- [x] Audit all policy and rule changes

### 14.2 Non-Functional Requirements

- **Performance**: Policy evaluation < 100ms p95
- **Scalability**: Support 1000+ peers, 100+ policies
- **Availability**: 99.9% uptime for policy service
- **Security**: Zero privilege escalation vulnerabilities
- **Reliability**: Automatic rollback on failures
- **Maintainability**: 80%+ test coverage

### 14.3 User Acceptance

- Administrators can manage policies via UI
- Real-time rule updates (< 5 seconds)
- Clear audit trail for compliance
- Intuitive policy conflict resolution
- Easy troubleshooting tools

---

## 15. Conclusion

This Network Access Control system provides a robust, scalable, and secure foundation for managing VPN network access based on user groups and permissions. The implementation follows Zero-Trust principles with default deny policies, comprehensive audit trails, and defense-in-depth security.

The phased implementation approach allows for iterative development and testing, ensuring high quality and reliability. The system is designed to scale from small deployments to enterprise-scale installations with thousands of users and complex policy requirements.

**Next Steps:**
1. Review and approve this concept document
2. Create detailed technical specifications
3. Begin Phase 1 implementation (database schema)
4. Establish testing and quality assurance processes

---

**Document Control:**
- **Author**: Privycs Development Team
- **Reviewers**: Required
- **Approval**: Pending
- **Next Review**: 2025-11-16
