# PHASE 5.5: ACCESS CONTROL & ROUTING INTEGRATION

**Version:** 1.0.0
**Datum:** 2025-11-06
**Status:** CRITICAL - Pre-Phase 6 Foundation
**Dauer:** 7-10 Tage
**Priority:** CRITICAL (Production Blocker für Phase 6)

---

## EXECUTIVE SUMMARY

Phase 5.5 ist eine **kritische Pre-Phase** vor Phase 6 (Enterprise Command & Control), die essentielle Integrationen zwischen WireGuard, Access Control und Routing System implementiert. Ohne diese Foundation würde Phase 6 auf unvollständiger Business Logic aufbauen.

**Warum Critical:**
- Ohne Access Control Integration: Security Bypass möglich
- Ohne Routing Integration: Config Snapshots unvollständig
- Ohne DENY Rules: Access Control nicht durchsetzbar
- Ohne IPv6 NAT Preservation: Rollback verliert Konfiguration

---

## PHASE OVERVIEW

### Ziele

1. **Access Control Enforcement:** User/Group Network Permissions werden in WireGuard AllowedIPs durchgesetzt
2. **Routing Integration:** Route Assignments synchronisieren automatisch mit WireGuard AllowedIPs
3. **Defense in Depth:** DENY Rules als iptables-basierte zweite Security-Schicht
4. **Config Preservation:** IPv6 NAT und Custom Rules bleiben bei Updates erhalten
5. **Complete Snapshots:** Rollback erfasst WireGuard + Routes + Access Rules

### Success Criteria

**Funktional:**
- Peer mit AllowedIPs 0.0.0.0/0 wird eingeschränkt auf User-permitted Networks
- Route Assignment aktualisiert automatisch WireGuard Peer AllowedIPs
- DENY Access Rule erzeugt iptables REJECT Rule im PostUp
- Interface Update mit IPv6 NAT behält IPv6 NAT bei
- Alle Integration Tests bestehen (90%+ Coverage)

**Qualität:**
- Zero Security Bypasses (Penetration Testing)
- Complete Config Snapshots (Rollback funktioniert vollständig)
- API Response Time <300ms P95
- Documentation vollständig (API + User Guide)

**Compliance:**
- GDPR: Access Control audit trail
- SOC2: Defense in Depth implementation
- ISO27001: Least Privilege Enforcement

---

## TASK BREAKDOWN

### **Task 5.5.1: AllowedIPsCalculator Implementation (2 Tage)**

#### Objective
Implementiere Access Control Enforcement für WireGuard Peer AllowedIPs basierend auf User/Group Network Permissions.

#### Scope

**A) Core Calculator Class**

**File:** `/internal/vpn-service/application/usecases/allowed_ips_calculator.go` (NEW)

**Responsibilities:**
1. Resolve User Network Access Rights
   - Direct user grants (user_network_access)
   - Group grants (group_network_access)
   - Unified access control matrix
   - Apply DENY beats ALLOW logic
   - Time-based access validation (starts_at, expires_at)

2. Calculate Permitted Networks
   - Query all networks user has access to
   - Extract network CIDRs
   - Return as []string (e.g., ["10.1.0.0/24", "192.168.50.0/24"])

3. Validate Requested AllowedIPs
   - Parse requested AllowedIPs CIDR list
   - Check if each CIDR is contained in permitted networks
   - Options: REJECT (error) or AUTO-CORRECT (intersect)

4. Return Enforced AllowedIPs
   - Intersection of (Requested ∩ Permitted)
   - If user requests 0.0.0.0/0 but only 10.1.0.0/24 permitted → Return ["10.1.0.0/24"]

**Key Functions:**
```
CalculateAllowedIPsForPeer(userID string, requestedIPs []string) ([]string, error)
GetUserPermittedNetworks(userID string) ([]string, error)
ValidateCIDRContainment(requested, permitted []string) bool
IntersectCIDRLists(list1, list2 []string) []string
```

**B) Database Integration**

**Repository Methods Needed:**
```
Location: /cmd/gateway/access_control_repository.go (MODIFY)

ADD:
GetUserDirectNetworkAccess(userID string) ([]NetworkAccess, error)
GetUserGroupNetworkAccess(userID string) ([]NetworkAccess, error)
GetUserUnifiedAccessControl(userID string) ([]AccessGrant, error)
ResolveUserNetworkPermissions(userID string) ([]Network, error)
```

**SQL Queries:**
```
-- Direct user grants
SELECT n.network_cidr FROM networks n
INNER JOIN user_network_access una ON una.network_id = n.id
WHERE una.user_id = $1 AND una.access_type != 'deny'
  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
  AND (una.expires_at IS NULL OR una.expires_at > NOW())

-- Group grants via membership
SELECT n.network_cidr FROM networks n
INNER JOIN group_network_access gna ON gna.network_id = n.id
INNER JOIN user_group_members ugm ON ugm.user_group_id = gna.user_group_id
WHERE ugm.user_id = $1 AND gna.access_type != 'deny'
  AND ugm.is_active = true

-- Unified access control matrix
SELECT n.network_cidr FROM networks n
INNER JOIN access_control_matrix acm ON (acm.network_id = n.id OR acm.network_group_id IN ...)
WHERE (acm.user_id = $1 OR acm.user_group_id IN (...) OR acm.applies_to_all_users = true)
  AND acm.access_type != 'deny'
ORDER BY acm.priority DESC
```

**DENY Resolution:**
```
-- Get denied networks (highest priority)
SELECT n.network_cidr FROM networks n
INNER JOIN access_control_matrix acm ON acm.network_id = n.id
WHERE (acm.user_id = $1 OR acm.user_group_id IN (...))
  AND acm.access_type = 'deny'

-- Subtract denied from allowed
Final AllowedIPs = (Direct Grants ∪ Group Grants) - DENY Grants
```

**C) API Integration**

**File:** `/cmd/gateway/interfaces_handlers_crud.go` (MODIFY)

**Integration Points:**

**1. Create Interface:**
```
Function: handleCreateInterface() (Line ~150)

ADD Before Peer Loop:
calculator := usecases.NewAllowedIPsCalculator(g.dbManager)

FOR EACH peer in req.Peers:
  peerOwnerID := peer.UserID
  if peerOwnerID == "" {
      peerOwnerID = getCurrentUserID(r)
  }

  enforcedIPs, err := calculator.CalculateAllowedIPsForPeer(
      peerOwnerID,
      peer.AllowedIPs,
  )

  if err != nil {
      return JSONError(w, http.StatusForbidden,
          fmt.Sprintf("Peer %s: %s", peer.Name, err.Error()))
  }

  // Override with enforced IPs
  peer.AllowedIPs = enforcedIPs
```

**2. Update Peer:**
```
Function: handleUpdatePeer() (NEW or in interfaces_api.go)

ADD:
calculator := usecases.NewAllowedIPsCalculator(g.dbManager)

// Get peer owner from DB
existingPeer := fetchPeerByID(peerID)
peerOwnerID := existingPeer.UserID

// Re-calculate AllowedIPs
enforcedIPs, err := calculator.CalculateAllowedIPsForPeer(
    peerOwnerID,
    req.AllowedIPs,
)

if err != nil {
    return JSONError(w, http.StatusForbidden, err.Error())
}

req.AllowedIPs = enforcedIPs
```

**3. Access Rights Change Trigger:**
```
File: /cmd/gateway/access_control_api_routes.go (MODIFY)

Function: handleRevokeAccess(), handleUpdateAccess()

ADD After DB Update:
// Trigger peer AllowedIPs recalculation for affected users
affectedUsers := getAffectedUsers(networkID, userID, groupID)

for _, userID := range affectedUsers {
    peers := getPeersByOwner(userID)
    for _, peer := range peers {
        recalculateAndUpdatePeerAllowedIPs(peer.ID, userID)
    }
}

// Send config updates to agents
for _, peer := range affectedPeers {
    sendWireGuardConfigUpdate(peer.InterfaceID, peer.AgentID)
}
```

**D) Testing**

**File:** `/cmd/gateway/allowed_ips_calculator_test.go` (NEW)

**Test Cases:**
```
1. TestCalculateAllowedIPsForPeer_DirectGrant
   - User has direct grant for 10.1.0.0/24
   - Requests 0.0.0.0/0
   - Expects: ["10.1.0.0/24"]

2. TestCalculateAllowedIPsForPeer_GroupGrant
   - User in "Developers" group
   - Group has access to 10.1.0.0/24 + 192.168.50.0/24
   - Requests 0.0.0.0/0
   - Expects: ["10.1.0.0/24", "192.168.50.0/24"]

3. TestCalculateAllowedIPsForPeer_DenyBeatsAllow
   - User has group grant for 10.0.0.0/8
   - User has direct DENY for 10.1.0.0/24
   - Requests 10.0.0.0/8
   - Expects: 10.0.0.0/8 MINUS 10.1.0.0/24 (complex CIDR math)

4. TestCalculateAllowedIPsForPeer_ExpiredAccess
   - User had access to 10.1.0.0/24 (expired yesterday)
   - Requests 10.1.0.0/24
   - Expects: Error "no access to requested networks"

5. TestCalculateAllowedIPsForPeer_PartialAccess
   - User has access to 10.1.0.0/24
   - Requests ["10.1.0.0/24", "192.168.1.0/24"]
   - Expects: ["10.1.0.0/24"] (only permitted network)

6. TestCalculateAllowedIPsForPeer_NoAccess
   - User has no network grants
   - Requests 0.0.0.0/0
   - Expects: Error "user has no network access"

7. TestAccessRightsChange_TriggersRecalculation
   - User has peer with AllowedIPs = ["10.1.0.0/24"]
   - Revoke access to 10.1.0.0/24
   - Expect: Peer AllowedIPs updated to []
   - Expect: WebSocket config update sent to agent

8. TestIntersectCIDRLists
   - requested = ["0.0.0.0/0"]
   - permitted = ["10.1.0.0/24", "192.168.1.0/24"]
   - Expects: ["10.1.0.0/24", "192.168.1.0/24"]

9. TestValidateCIDRContainment
   - requested = ["10.1.5.0/24"]
   - permitted = ["10.1.0.0/16"]
   - Expects: true (10.1.5.0/24 is within 10.1.0.0/16)

10. TestNetworkGroupAccess
    - User has access to Network Group "Cloud Networks"
    - Group contains ["10.20.0.0/16", "10.30.0.0/16"]
    - Requests 0.0.0.0/0
    - Expects: ["10.20.0.0/16", "10.30.0.0/16"]
```

**Test Coverage Target:** 90%+

**Integration Tests:**
```
File: /cmd/gateway/allowed_ips_integration_test.go (NEW)

Test End-to-End:
1. Create user with network access grant
2. Create interface with peer owned by user
3. Request AllowedIPs = 0.0.0.0/0
4. Verify peer created with restricted AllowedIPs
5. Revoke user access
6. Verify peer AllowedIPs recalculated and config sent to agent
```

#### Deliverables

**Code:**
- `/internal/vpn-service/application/usecases/allowed_ips_calculator.go` (400+ lines)
- `/cmd/gateway/access_control_repository.go` (ADD 200+ lines)
- `/cmd/gateway/interfaces_handlers_crud.go` (MODIFY 50+ lines)
- `/cmd/gateway/access_control_api_routes.go` (MODIFY 100+ lines)

**Tests:**
- `/cmd/gateway/allowed_ips_calculator_test.go` (600+ lines)
- `/cmd/gateway/allowed_ips_integration_test.go` (400+ lines)

**Documentation:**
- `/docs/ACCESS_CONTROL_INTEGRATION.md` (NEW - 300+ lines)

#### Timeline

- **Day 1:** Core Calculator + Database Integration
- **Day 2:** API Integration + Testing

---

### **Task 5.5.2: RoutingIntegrationManager Implementation (3 Tage)**

#### Objective
Automatische Synchronisation zwischen Route Assignments und WireGuard Peer AllowedIPs.

#### Problem Statement

**Aktuell:**
```
1. Administrator creates Route Template: Munich Office (192.168.50.0/24)
2. Route gets assigned to Agent → ip route installed on agent
3. BUT: WireGuard Peer AllowedIPs NOT updated!
4. Result: Route exists, but WireGuard blocks traffic
```

**Gewünscht:**
```
1. Route Assignment created
2. System detects WireGuard interface for route (e.g., wgRouter1)
3. System finds peer that should handle traffic
4. System updates peer AllowedIPs to include 192.168.50.0/24
5. Config sent to agent → Traffic flows!
```

#### Scope

**A) RoutingIntegrationManager Class**

**File:** `/internal/vpn-service/application/usecases/routing_integration_manager.go` (NEW)

**Key Functions:**
```
SyncRoutesWithWireGuardAllowedIPs(agentID string) error
AddRouteToWireGuardAllowedIPs(assignment RouteAssignment) error
RemoveRouteFromWireGuardAllowedIPs(assignment RouteAssignment) error
FindPeerForRoute(interfaceName, gateway string, agentID string) (*Peer, error)
UpdatePeerAllowedIPsWithRoute(peerID string, routeCIDR string) error
GetActiveRoutesForAgent(agentID string) ([]Route, error)
```

**Logic Flow:**

**1. SyncRoutesWithWireGuardAllowedIPs:**
```
Input: agentID

Steps:
1. Get all active Route Assignments for agent
2. Group routes by interface_name
3. For each interface:
   - Find WireGuard interface by name
   - Find peer with matching endpoint/gateway
   - Calculate required AllowedIPs from all routes
   - Update peer AllowedIPs if different
4. Generate and send WireGuard config update
5. Log sync operation
```

**2. FindPeerForRoute:**
```
Input: interfaceName (e.g., "wgRouter1"), gateway (e.g., 10.100.111.20), agentID

Logic:
1. Get WireGuard interface by name + agentID
2. Get all peers for interface
3. Match peer:
   Option A: Peer Endpoint IP matches gateway
   Option B: Peer VPN IP matches gateway
   Option C: Interface is client mode → use single peer
4. Return matching peer

Challenge: Multiple peers possible!
Solution: Preference order:
  1. Exact endpoint match
  2. VPN IP match (most common)
  3. First peer if client mode interface
```

**3. UpdatePeerAllowedIPsWithRoute:**
```
Input: peerID, routeCIDR (e.g., "192.168.50.0/24")

Logic:
1. Get current peer AllowedIPs from DB
2. Parse AllowedIPs as CIDR list
3. Check if routeCIDR already in list
4. If not: Append routeCIDR to AllowedIPs
5. Update peer in database
6. Mark interface as needs config update
```

**B) Database Queries**

**File:** `/cmd/gateway/routing_repository.go` (MODIFY)

**New Query Functions:**
```
GetActiveRouteAssignmentsForAgent(agentID string) ([]RouteAssignment, error)
GetRouteTemplateByID(templateID string) (*RouteTemplate, error)
GetNetworkByCIDR(cidr string) (*Network, error)
GetInterfaceByNameAndAgent(name, agentID string) (*Interface, error)
GetPeersForInterface(interfaceID string) ([]Peer, error)
```

**Complex Query - Routes with Network Resolution:**
```
SELECT
    ra.id as assignment_id,
    rt.template_name,
    COALESCE(n.network_cidr, rt.destination_cidr) as destination,
    COALESCE(ra.override_gateway, rt.gateway) as gateway,
    COALESCE(ra.override_interface, rt.interface_name) as interface_name,
    rt.metric
FROM route_assignments ra
INNER JOIN route_templates rt ON rt.id = ra.route_template_id
LEFT JOIN networks n ON n.id = rt.destination_network_id
WHERE ra.enabled = true
  AND (
    (ra.target_type = 'agent' AND ra.agent_id = $1)
    OR (ra.target_type = 'agent_group' AND ra.agent_group_id IN (
        SELECT agent_group_id FROM agent_group_members WHERE agent_id = $1
    ))
  )
```

**C) Integration Points**

**1. Route Assignment Creation:**
```
File: /cmd/gateway/routing_api_routes.go (MODIFY)

Function: handleCreateAssignment() (Line ~150)

ADD After DB Insert:
routingIntegration := usecases.NewRoutingIntegrationManager(g.dbManager)

// Determine target agents
targetAgents := []string{}
if assignment.TargetType == "agent" {
    targetAgents = []string{assignment.AgentID}
} else {
    targetAgents = getAgentGroupMembers(assignment.AgentGroupID)
}

// Sync for each agent
for _, agentID := range targetAgents {
    err := routingIntegration.AddRouteToWireGuardAllowedIPs(assignment, agentID)
    if err != nil {
        log.Warn("Failed to sync route with WireGuard", err)
    }
}
```

**2. Route Assignment Deletion:**
```
Function: handleDeleteAssignment() (Line ~200)

ADD Before DB Delete:
routingIntegration := usecases.NewRoutingIntegrationManager(g.dbManager)

// Remove from WireGuard AllowedIPs
for _, agentID := range targetAgents {
    err := routingIntegration.RemoveRouteFromWireGuardAllowedIPs(assignment, agentID)
    if err != nil {
        log.Warn("Failed to remove route from WireGuard", err)
    }
}
```

**3. Route Assignment Enable/Disable:**
```
Function: handleToggleAssignment() (NEW)

POST /api/v1/routing/assignments/{id}/enable
POST /api/v1/routing/assignments/{id}/disable

Logic:
- Enable: Call AddRouteToWireGuardAllowedIPs
- Disable: Call RemoveRouteFromWireGuardAllowedIPs
```

**4. Agent Connection Trigger:**
```
File: /cmd/gateway/websocket_manager.go (MODIFY)

Function: handleAgentConnected()

ADD:
// When agent connects, sync all routes
routingIntegration := usecases.NewRoutingIntegrationManager(g.dbManager)
routingIntegration.SyncRoutesWithWireGuardAllowedIPs(agentID)
```

**D) Complex Scenarios**

**Scenario 1: Multiple Routes to Same Interface**
```
Route 1: Munich Office (192.168.50.0/24) via wgRouter1
Route 2: Berlin Office (192.168.60.0/24) via wgRouter1
Route 3: Hamburg Office (192.168.70.0/24) via wgRouter1

Expected Peer AllowedIPs:
["192.168.50.0/24", "192.168.60.0/24", "192.168.70.0/24"]

Logic: Aggregate all destination CIDRs for same peer
```

**Scenario 2: Route via Multi-Hop**
```
Route: Customer Network (10.200.0.0/16) via 10.100.10.1
Interface: wgOverlay1 → connects to Intermediate Server
Intermediate Server: has route to 10.200.0.0/16

Required:
1. Local wgOverlay1 peer needs AllowedIPs += ["10.200.0.0/16"]
2. Intermediate Server also needs route (separate sync)
3. Return traffic routing must work

Challenge: Multi-hop routing requires coordination
Solution: Phase 1 - only direct routes, Phase 2 - multi-hop
```

**Scenario 3: Route Conflicts**
```
Route Template A: 192.168.0.0/16 via wgRouter1 (gateway 10.1.1.1)
Route Template B: 192.168.50.0/24 via wgRouter2 (gateway 10.2.2.2)

Conflict: More specific route (50.0/24) conflicts with broader route (0.0/16)

Detection:
- Check for overlapping CIDRs across different interfaces
- Warn admin about conflict
- Allow override with explicit priority

Resolution:
- More specific routes win (longest prefix match)
- Update peer AllowedIPs with ONLY most specific route
```

**E) Testing**

**File:** `/cmd/gateway/routing_integration_manager_test.go` (NEW)

**Test Cases:**
```
1. TestAddRouteToWireGuardAllowedIPs_Success
   - Create route assignment for agent
   - Verify peer AllowedIPs updated
   - Verify config update sent to agent

2. TestAddRouteToWireGuardAllowedIPs_NoPeerFound
   - Route template references interface with no peers
   - Expect: Error "no peer found for route"

3. TestAddRouteToWireGuardAllowedIPs_MultiplePeers
   - Interface has 3 peers
   - Route gateway matches peer 2 VPN IP
   - Verify only peer 2 AllowedIPs updated

4. TestRemoveRouteFromWireGuardAllowedIPs
   - Peer has AllowedIPs = ["10.1.0.0/24", "192.168.50.0/24"]
   - Remove route for 192.168.50.0/24
   - Verify AllowedIPs = ["10.1.0.0/24"]

5. TestSyncRoutesWithWireGuardAllowedIPs_MultipleRoutes
   - Agent has 3 route assignments to same interface
   - Verify peer AllowedIPs aggregates all destination CIDRs

6. TestFindPeerForRoute_EndpointMatch
   - Route gateway = 10.100.111.20
   - Peer 1 endpoint = 10.100.111.20:51820
   - Peer 2 endpoint = 10.100.111.30:51820
   - Verify peer 1 selected

7. TestFindPeerForRoute_VPNIPMatch
   - Route gateway = 10.8.0.5
   - Peer 1 VPN IP = 10.8.0.5
   - Verify peer 1 selected

8. TestRouteConflictDetection
   - Route 1: 192.168.0.0/16 via wgRouter1
   - Route 2: 192.168.50.0/24 via wgRouter2
   - Verify conflict detected and logged

9. TestAgentConnection_TriggersSync
   - Agent connects with 5 active route assignments
   - Verify SyncRoutesWithWireGuardAllowedIPs called
   - Verify all peers updated

10. TestRouteAssignmentToggle
    - Create route assignment (enabled)
    - Verify peer AllowedIPs updated
    - Disable assignment
    - Verify peer AllowedIPs removed
    - Re-enable assignment
    - Verify peer AllowedIPs restored
```

**Integration Tests:**
```
File: /cmd/gateway/routing_integration_e2e_test.go (NEW)

Test End-to-End:
1. Create WireGuard interface wgRouter1 with one peer
2. Create Route Template: Munich Office (192.168.50.0/24) via wgRouter1
3. Create Route Assignment for agent
4. Verify peer AllowedIPs automatically includes 192.168.50.0/24
5. Create second Route Template: Berlin Office (192.168.60.0/24) via wgRouter1
6. Verify peer AllowedIPs now includes both networks
7. Delete Munich Office assignment
8. Verify peer AllowedIPs only has Berlin network
```

#### Deliverables

**Code:**
- `/internal/vpn-service/application/usecases/routing_integration_manager.go` (600+ lines)
- `/cmd/gateway/routing_repository.go` (ADD 300+ lines)
- `/cmd/gateway/routing_api_routes.go` (MODIFY 150+ lines)
- `/cmd/gateway/websocket_manager.go` (MODIFY 50+ lines)

**Tests:**
- `/cmd/gateway/routing_integration_manager_test.go` (800+ lines)
- `/cmd/gateway/routing_integration_e2e_test.go` (500+ lines)

**Documentation:**
- `/docs/ROUTING_INTEGRATION.md` (NEW - 400+ lines)

#### Timeline

- **Day 1:** Core RoutingIntegrationManager + FindPeerForRoute Logic
- **Day 2:** API Integration + Database Queries
- **Day 3:** Testing + Complex Scenario Handling

---

### **Task 5.5.3: DENY Rules iptables Integration (2 Tage)**

#### Objective
Implementiere iptables REJECT Rules für explizite DENY Access Control Grants als zweite Security-Schicht.

#### Problem Statement

**Aktuell:**
```
User john has:
- DENY Grant: Production Network (192.168.100.0/24)
- Group Grant: Full Corporate Network (10.0.0.0/8)

AllowedIPsCalculator returns: ["10.0.0.0/8"] (excludes denied)

Problem: Wenn admin manuell AllowedIPs = 0.0.0.0/0 setzt
        → DENY Rule wird umgangen!
```

**Gewünscht: Defense in Depth**
```
Layer 1: WireGuard AllowedIPs (calculiert, exkludiert DENY)
Layer 2: iptables REJECT Rules (erzwingt DENY unabhängig von AllowedIPs)
Layer 3: Audit Logging (logged alle REJECT Events)
```

#### Scope

**A) FirewallRuleGenerator Class**

**File:** `/internal/vpn-service/infrastructure/config/firewall_rule_generator.go` (NEW)

**Responsibilities:**
```
GenerateDenyRules(peer, deniedNetworks) []string
GenerateProtocolRestrictionRules(peer, allowedProtocols, allowedPorts) []string
GenerateTimeBasedRules(peer, accessGrants) []string
IntegrateWithPostUp(basePostUp, denyRules, protocolRules) []string
```

**Key Function - GenerateDenyRules:**
```
Input:
- peer: Peer entity with VPN IP
- deniedNetworks: []Network that user has DENY access to

Logic:
1. For each denied network:
   - Generate IPv4 REJECT rule if network is IPv4
   - Generate IPv6 REJECT rule if network is IPv6
   - Use REJECT instead of DROP for explicit notification
   - Place rules at HIGH priority (before ACCEPT rules)

Output: []string of iptables commands

Example:
iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited
ip6tables -I FORWARD 1 -s fd00::5 -d 2001:db8:100::/48 -j REJECT --reject-with icmp6-adm-prohibited
```

**GenerateProtocolRestrictionRules:**
```
Input:
- peer: Peer with VPN IP
- allowedProtocols: ["tcp", "udp"] (from access grant)
- allowedPorts: [22, 80, 443] (from access grant)
- deniedPorts: [23, 3389] (from access grant)

Logic:
1. If access_type = "ssh_only":
   - iptables -A FORWARD -s <peer_ip> -p tcp --dport 22 -j ACCEPT
   - iptables -A FORWARD -s <peer_ip> -j REJECT

2. If access_type = "custom":
   - For each allowed protocol+port:
     iptables -A FORWARD -s <peer_ip> -p <proto> --dport <port> -j ACCEPT
   - For each denied port:
     iptables -I FORWARD -s <peer_ip> -p tcp --dport <port> -j REJECT
   - Default policy for peer:
     iptables -A FORWARD -s <peer_ip> -j REJECT

Output: []string of iptables commands
```

**B) Integration mit InterfaceConfigGenerator**

**File:** `/internal/vpn-service/infrastructure/config/interface_config_generator.go` (MODIFY)

**Modify GeneratePostUp:**
```
Function: GeneratePostUp(iface *entities.VPNInterface) ([]string, error)

Current: Generates base PostUp (IP forwarding, NAT, etc.)

ADD:
// Generate access control rules for each peer
firewallGen := NewFirewallRuleGenerator()

for _, peer := range iface.Peers {
    if peer.UserID == "" {
        continue // Skip peers without owner
    }

    // Get user's denied networks
    deniedNetworks := getDeniedNetworksForUser(peer.UserID)
    denyRules := firewallGen.GenerateDenyRules(&peer, deniedNetworks)
    commands = append(commands, denyRules...)

    // Get user's access restrictions (protocols, ports)
    accessGrants := getUserAccessGrants(peer.UserID)
    protocolRules := firewallGen.GenerateProtocolRestrictionRules(&peer, accessGrants)
    commands = append(commands, protocolRules...)
}

return commands, nil
```

**C) Database Queries**

**File:** `/cmd/gateway/access_control_repository.go` (ADD)

**New Functions:**
```
GetUserDeniedNetworks(userID string) ([]Network, error)
GetUserAccessRestrictions(userID string) ([]AccessRestriction, error)

AccessRestriction struct:
- NetworkID string
- AllowedProtocols []string
- AllowedPorts []int
- DeniedPorts []int
- AccessType string
```

**SQL - Get Denied Networks:**
```
-- Direct DENY grants
SELECT n.id, n.network_cidr FROM networks n
INNER JOIN access_control_matrix acm ON acm.network_id = n.id
WHERE acm.user_id = $1 AND acm.access_type = 'deny'

UNION

-- Group DENY grants
SELECT n.id, n.network_cidr FROM networks n
INNER JOIN access_control_matrix acm ON acm.network_id = n.id
INNER JOIN user_group_members ugm ON ugm.user_group_id = acm.user_group_id
WHERE ugm.user_id = $1 AND acm.access_type = 'deny'
  AND ugm.is_active = true
```

**SQL - Get Access Restrictions:**
```
-- User network access with protocol/port restrictions
SELECT
    una.network_id,
    una.access_type,
    una.allowed_protocols,
    una.allowed_ports,
    una.denied_ports
FROM user_network_access una
WHERE una.user_id = $1
  AND una.access_type IN ('ssh_only', 'web_only', 'rdp_only', 'custom')
  AND (una.starts_at IS NULL OR una.starts_at <= NOW())
  AND (una.expires_at IS NULL OR una.expires_at > NOW())
```

**D) PostUp Command Order**

**Critical: Rule Order Matters!**
```
PostUp Command Sequence:

1. Enable IP Forwarding
   sysctl -w net.ipv4.ip_forward=1

2. DENY Rules (Highest Priority)
   iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT

3. Protocol Restriction Rules
   iptables -A FORWARD -s 10.8.0.5 -p tcp --dport 22 -j ACCEPT

4. General FORWARD Rules
   iptables -A FORWARD -i wg0 -j ACCEPT

5. NAT Rules (Last)
   iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE

Rationale:
- DENY must come FIRST (use -I for insert at position 1)
- Protocol restrictions before general ACCEPT
- NAT happens AFTER filtering
```

**E) Testing**

**File:** `/cmd/gateway/firewall_rule_generator_test.go` (NEW)

**Test Cases:**
```
1. TestGenerateDenyRules_SingleNetwork
   - Peer VPN IP: 10.8.0.5
   - Denied Network: 192.168.100.0/24
   - Verify: iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT

2. TestGenerateDenyRules_MultipleNetworks
   - 3 denied networks
   - Verify: 3 iptables rules generated

3. TestGenerateDenyRules_IPv6
   - Denied IPv6 network: 2001:db8:100::/48
   - Verify: ip6tables -I FORWARD ... -j REJECT --reject-with icmp6-adm-prohibited

4. TestGenerateProtocolRestrictionRules_SSHOnly
   - Access type: ssh_only
   - Verify: ACCEPT tcp port 22, REJECT all others

5. TestGenerateProtocolRestrictionRules_CustomPorts
   - Allowed: tcp ports [80, 443, 8080]
   - Denied: tcp port [23, 3389]
   - Verify: ACCEPT rules for allowed, explicit REJECT for denied

6. TestIntegrationWithPostUp
   - Base PostUp: IP forwarding + NAT
   - Add DENY rules for peer
   - Verify: DENY rules inserted at correct position (before ACCEPT)

7. TestMultiplePeersWithDifferentRestrictions
   - Peer 1: DENY 192.168.100.0/24
   - Peer 2: SSH only
   - Peer 3: No restrictions
   - Verify: Correct rules per peer

8. TestPostUpCommandOrder
   - Verify DENY rules use -I FORWARD 1 (insert first)
   - Verify ACCEPT rules use -A FORWARD (append)
   - Verify NAT rules last
```

**Integration Tests:**
```
File: /cmd/gateway/firewall_integration_test.go (NEW)

Test End-to-End:
1. Create user with DENY grant for Production Network
2. Create interface with peer owned by user
3. Generate config with InterfaceConfigGenerator
4. Verify PostUp contains DENY rule for Production Network
5. Simulate config deployment to agent
6. Verify iptables REJECT rule enforced (mock iptables execution)
```

#### Deliverables

**Code:**
- `/internal/vpn-service/infrastructure/config/firewall_rule_generator.go` (500+ lines)
- `/internal/vpn-service/infrastructure/config/interface_config_generator.go` (MODIFY 200+ lines)
- `/cmd/gateway/access_control_repository.go` (ADD 150+ lines)

**Tests:**
- `/cmd/gateway/firewall_rule_generator_test.go` (700+ lines)
- `/cmd/gateway/firewall_integration_test.go` (400+ lines)

**Documentation:**
- `/docs/FIREWALL_RULE_GENERATION.md` (NEW - 300+ lines)

#### Timeline

- **Day 1:** FirewallRuleGenerator Implementation + Database Queries
- **Day 2:** Integration mit InterfaceConfigGenerator + Testing

---

### **Task 5.5.4: IPv6 NAT Preservation Logic (1 Tag)**

#### Objective
Preserve IPv6 NAT Konfiguration bei Interface Updates.

#### Problem Statement

**Aktuell:**
```
1. Agent hat Interface mit IPv6 NAT:
   PostUp = ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE

2. Agent sendet Sync → Gateway speichert PostUp in DB

3. User updated Interface (z.B. ändert Listen Port)

4. Gateway regeneriert Config mit InterfaceConfigGenerator
   if iface.NATConfig.EnableIPv6NAT { ... }  ← Flag ist false!

5. IPv6 NAT Rule fehlt im regenerierten PostUp!

6. Agent erhält Config ohne IPv6 NAT → Funktionalität verloren
```

#### Scope

**A) NAT Detection und Preservation**

**File:** `/cmd/gateway/interfaces_nat_preservation.go` (NEW)

**Key Functions:**
```
DetectNATFromPostUp(postUpCommands []string) *NATDetection
PreserveNATConfig(existingInterface, updateRequest) *UpdatedNATConfig
UpdateNATConfigFromDetection(natConfig, detection) error
```

**DetectNATFromPostUp Implementation:**
```
Input: postUpCommands []string (from DB or agent sync)

Logic:
1. Parse each PostUp command
2. Detect IPv4 NAT:
   - Look for: iptables -t nat ... MASQUERADE
   - Look for: iptables -t nat ... SNAT
   - Extract external interface from command

3. Detect IPv6 NAT:
   - Look for: ip6tables -t nat ... MASQUERADE
   - Look for: ip6tables -t nat ... SNAT
   - Extract external interface

4. Return NATDetection:
   - HasIPv4NAT bool
   - HasIPv6NAT bool
   - ExternalInterface string
   - IPv4NATRules []string
   - IPv6NATRules []string

Example:
PostUp = [
  "iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
  "ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE"
]

Returns:
NATDetection{
  HasIPv4NAT: true,
  HasIPv6NAT: true,
  ExternalInterface: "eth0",
  ...
}
```

**PreserveNATConfig Implementation:**
```
Input:
- existingInterface: Interface from DB
- updateRequest: InterfaceUpdateRequest from API

Logic:
1. If updateRequest contains explicit NAT config:
   → Use explicit config (user override)

2. Else:
   → Detect NAT from existing PostUp
   → Apply detected NAT to NATConfig

3. If NATConfig is nil:
   → Create new NATConfig from detection

4. Return updated NATConfig

Pseudo-Code:
if updateRequest.NATConfig != nil {
    return updateRequest.NATConfig  // User explicit
}

detected := DetectNATFromPostUp(existingInterface.PostUp)

if existingInterface.NATConfig == nil {
    existingInterface.NATConfig = &NATConfig{}
}

existingInterface.NATConfig.EnableIPv4NAT = detected.HasIPv4NAT
existingInterface.NATConfig.EnableIPv6NAT = detected.HasIPv6NAT
existingInterface.NATConfig.ExternalInterface = detected.ExternalInterface

return existingInterface.NATConfig
```

**B) Integration in Update Handler**

**File:** `/cmd/gateway/interfaces_handlers_crud.go` (MODIFY)

**Modify handleUpdateInterface:**
```
Function: handleUpdateInterface(w http.ResponseWriter, r *http.Request)

Current Flow:
1. Parse update request
2. Validate request
3. Build updated VPNInterface entity
4. Generate new config with InterfaceConfigGenerator
5. Send to agent

NEW Flow (ADD):
1. Parse update request
2. Fetch existing interface from DB
3. **Preserve NAT Config:**
   preservedNAT := PreserveNATConfig(existingInterface, updateRequest)
   updateRequest.NATConfig = preservedNAT
4. Validate request
5. Build updated VPNInterface entity with preserved NAT
6. Generate new config (will include IPv6 NAT because flag is now true)
7. Send to agent

Code Addition (Insert after fetch existing interface):
existingInterface := g.fetchInterfaceFromDB(interfaceID)

// Preserve NAT configuration
natPreservation := NewNATPreservationService()
preservedNAT := natPreservation.PreserveNATConfig(existingInterface, req)

// Apply preserved NAT to request
if preservedNAT != nil {
    if req.NATConfig == nil {
        req.NATConfig = &NATConfigRequest{}
    }
    req.NATConfig.EnableIPv4NAT = preservedNAT.EnableIPv4NAT
    req.NATConfig.EnableIPv6NAT = preservedNAT.EnableIPv6NAT
    req.NATConfig.ExternalInterface = preservedNAT.ExternalInterface
}
```

**C) Explicit NAT Configuration in Frontend**

**File:** `/frontend/src/views/servers/InterfaceDetail.vue` (MODIFY)

**Add NAT Configuration Section:**
```
<div class="nat-configuration">
  <h3>NAT Configuration</h3>

  <!-- IPv4 NAT -->
  <div class="nat-option">
    <label>
      <input type="checkbox" v-model="interface.natConfig.enableIPv4NAT" />
      Enable IPv4 NAT (MASQUERADE)
    </label>
    <span class="detected-badge" v-if="interface.natDetected.hasIPv4NAT">
      Detected from PostUp
    </span>
  </div>

  <!-- IPv6 NAT -->
  <div class="nat-option">
    <label>
      <input type="checkbox" v-model="interface.natConfig.enableIPv6NAT" />
      Enable IPv6 NAT (MASQUERADE)
    </label>
    <span class="detected-badge" v-if="interface.natDetected.hasIPv6NAT">
      Detected from PostUp
    </span>
  </div>

  <!-- External Interface -->
  <div class="nat-option">
    <label>External Interface:</label>
    <select v-model="interface.natConfig.externalInterface">
      <option value="">Auto-detect</option>
      <option value="eth0">eth0</option>
      <option value="eth1">eth1</option>
      <option value="ens3">ens3</option>
      <option value="wg1">wg1 (Cascaded NAT)</option>
    </select>
  </div>

  <!-- Current NAT Rules Display -->
  <div class="nat-rules-display">
    <h4>Current NAT Rules (from PostUp):</h4>
    <pre>{{ interface.detectedNATRules.join('\n') }}</pre>
  </div>
</div>
```

**API Response includes NAT Detection:**
```
GET /api/v1/interfaces/{id}

Response:
{
  "interface": {
    "id": "...",
    "name": "wg0",
    "postUp": [
      "iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
      "ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE"
    ],
    "natConfig": {
      "enableIPv4NAT": true,
      "enableIPv6NAT": true,
      "externalInterface": "eth0"
    },
    "natDetected": {
      "hasIPv4NAT": true,
      "hasIPv6NAT": true,
      "externalInterface": "eth0"
    }
  }
}
```

**D) Testing**

**File:** `/cmd/gateway/nat_preservation_test.go` (NEW)

**Test Cases:**
```
1. TestDetectNATFromPostUp_IPv4Only
   - PostUp: iptables -t nat ... MASQUERADE
   - Verify: HasIPv4NAT = true, HasIPv6NAT = false

2. TestDetectNATFromPostUp_IPv6Only
   - PostUp: ip6tables -t nat ... MASQUERADE
   - Verify: HasIPv4NAT = false, HasIPv6NAT = true

3. TestDetectNATFromPostUp_Both
   - PostUp: Both iptables and ip6tables
   - Verify: Both flags true

4. TestDetectNATFromPostUp_NoNAT
   - PostUp: Only IP forwarding rules
   - Verify: Both flags false

5. TestDetectNATFromPostUp_CustomSNAT
   - PostUp: iptables -t nat ... SNAT --to-source 1.2.3.4
   - Verify: HasIPv4NAT = true, SNAT detected

6. TestPreserveNATConfig_UpdateWithoutNATConfig
   - Existing: IPv6 NAT enabled
   - Update: No NAT config in request
   - Verify: IPv6 NAT preserved in result

7. TestPreserveNATConfig_ExplicitOverride
   - Existing: IPv6 NAT enabled
   - Update: Explicit enableIPv6NAT = false
   - Verify: IPv6 NAT disabled (user override wins)

8. TestInterfaceUpdate_PreservesIPv6NAT
   - Create interface with IPv6 NAT
   - Update ListenPort
   - Verify: Generated config still has IPv6 NAT

9. TestInterfaceUpdate_AgentSyncPreserves
   - Agent syncs interface with IPv6 NAT
   - User updates via UI (no explicit NAT config)
   - Verify: IPv6 NAT detected and preserved

10. TestExternalInterfaceDetection
    - PostUp: iptables ... -o eth1 ...
    - Verify: ExternalInterface = "eth1"
```

**Integration Tests:**
```
File: /cmd/gateway/nat_preservation_integration_test.go (NEW)

Test End-to-End:
1. Create interface with IPv6 NAT via agent sync
2. Verify interface stored with IPv6 NAT in PostUp
3. User updates interface via API (change address)
4. Verify NAT preservation service detects IPv6 NAT
5. Verify generated config includes IPv6 NAT
6. Verify agent receives config with IPv6 NAT intact
```

#### Deliverables

**Code:**
- `/cmd/gateway/interfaces_nat_preservation.go` (350+ lines)
- `/cmd/gateway/interfaces_handlers_crud.go` (MODIFY 100+ lines)
- `/frontend/src/views/servers/InterfaceDetail.vue` (MODIFY 150+ lines)

**Tests:**
- `/cmd/gateway/nat_preservation_test.go` (600+ lines)
- `/cmd/gateway/nat_preservation_integration_test.go` (300+ lines)

**Documentation:**
- `/docs/NAT_PRESERVATION.md` (NEW - 200+ lines)

#### Timeline

- **Day 1:** Full implementation + testing

---

### **Task 5.5.5: Integration Testing & Documentation (2 Tage)**

#### Objective
Comprehensive End-to-End Testing aller Phase 5.5 Komponenten und vollständige Dokumentation.

#### Scope

**A) Integration Test Suite**

**File:** `/cmd/gateway/phase_5_5_integration_test.go` (NEW)

**Test Scenarios:**

**1. Complete Access Control Flow:**
```
Scenario: User with restricted access creates peer

Steps:
1. Create user "john" with access to Development Network (10.1.0.0/24)
2. Create interface wg0
3. John creates peer with AllowedIPs = ["0.0.0.0/0"]
4. Verify AllowedIPsCalculator restricts to ["10.1.0.0/24"]
5. Verify peer stored with restricted AllowedIPs
6. Verify PostUp contains NO DENY rules (no denied networks)
7. Send config to agent
8. Verify agent receives config with restricted AllowedIPs

Expected:
- Peer.AllowedIPs = ["10.1.0.0/24"]
- No iptables DENY rules
- Audit log entry created
```

**2. Complete Routing Integration Flow:**
```
Scenario: Route assignment updates WireGuard AllowedIPs

Steps:
1. Create agent "berlin-gw"
2. Create WireGuard interface wgRouter1 on agent
3. Create peer for wgRouter1 (VPN IP 10.100.10.20)
4. Create Network "Munich Office" (192.168.50.0/24)
5. Create Route Template:
   - Destination: Munich Office
   - Gateway: 10.100.10.20
   - Interface: wgRouter1
6. Create Route Assignment for berlin-gw
7. Verify RoutingIntegrationManager triggered
8. Verify peer AllowedIPs updated to include 192.168.50.0/24
9. Verify config update sent to agent

Expected:
- Peer.AllowedIPs = ["192.168.50.0/24"]
- Route installed on agent
- Traffic can flow to Munich Office
```

**3. DENY Rule Enforcement:**
```
Scenario: User with DENY grant gets iptables REJECT rule

Steps:
1. Create user "contractor" with:
   - ALLOW: Customer Network (10.200.0.0/16)
   - DENY: Internal Management (10.200.10.0/24)
2. Create interface with peer owned by contractor
3. Request AllowedIPs = ["10.200.0.0/16"]
4. Verify AllowedIPsCalculator returns ["10.200.0.0/16"] minus ["10.200.10.0/24"]
5. Verify FirewallRuleGenerator adds DENY rule:
   iptables -I FORWARD 1 -s <peer_ip> -d 10.200.10.0/24 -j REJECT
6. Verify PostUp contains DENY rule

Expected:
- Peer has access to 10.200.0.0/16
- BUT iptables blocks 10.200.10.0/24
- Defense in Depth: WireGuard + iptables
```

**4. IPv6 NAT Preservation:**
```
Scenario: Interface update preserves IPv6 NAT

Steps:
1. Agent syncs interface with IPv6 NAT in PostUp
2. User updates interface (change ListenPort 51820 → 51821)
3. Verify NAT Preservation detects IPv6 NAT
4. Verify InterfaceConfigGenerator includes IPv6 NAT in regenerated config
5. Agent receives updated config
6. Verify IPv6 NAT still present

Expected:
- PostUp contains: ip6tables -t nat -A POSTROUTING ... -j MASQUERADE
- IPv6 connectivity maintained
```

**5. Combined Scenario - All Systems:**
```
Scenario: New office branch with full integration

Steps:
1. Create user "john" (member of "Engineering" group)
2. Engineering group has access to:
   - Development (10.1.0.0/24)
   - New Munich Office (192.168.50.0/24)
3. Create interface wgRouter1 with peer for Munich connection
4. Create Route Template: Munich Office via wgRouter1
5. Create Route Assignment for agent
6. John creates VPN peer for his laptop
7. Request AllowedIPs = ["0.0.0.0/0"]

Expected Behavior:
1. AllowedIPsCalculator:
   - Calculates permitted: ["10.1.0.0/24", "192.168.50.0/24"]
   - Restricts laptop peer to permitted networks

2. RoutingIntegrationManager:
   - Detects route for Munich Office
   - Updates wgRouter1 peer AllowedIPs to include 192.168.50.0/24

3. FirewallRuleGenerator:
   - No DENY rules (john has no denied networks)
   - No protocol restrictions (full access)

4. Config Generation:
   - Laptop peer: AllowedIPs = ["10.1.0.0/24", "192.168.50.0/24"]
   - Router peer: AllowedIPs = ["192.168.50.0/24"]
   - PostUp: NAT rules, IP forwarding, no DENY rules

5. Agent Deployment:
   - Both configs sent to respective agents
   - Routes installed
   - WireGuard tunnels established

6. Verification:
   - John can reach Development Network (10.1.0.0/24)
   - John can reach Munich Office (192.168.50.0/24)
   - John CANNOT reach Production (not in permissions)
```

**B) Performance Testing**

**File:** `/cmd/gateway/phase_5_5_performance_test.go` (NEW)

**Test Cases:**
```
1. TestAllowedIPsCalculator_Performance
   - 1000 users with 10 group memberships each
   - 500 networks in access control
   - Measure: CalculateAllowedIPsForPeer execution time
   - Target: <50ms P95

2. TestRoutingIntegration_BulkAssignments
   - 100 route assignments created simultaneously
   - 50 agents affected
   - Measure: SyncRoutesWithWireGuardAllowedIPs time
   - Target: <5s total for all agents

3. TestConfigGeneration_WithAccessControl
   - Interface with 20 peers
   - Each peer has different access restrictions
   - Measure: GenerateInterfaceConfig time
   - Target: <200ms

4. TestDenyRules_Generation_LargeScale
   - Peer with 100 denied networks
   - Measure: GenerateDenyRules execution time
   - Target: <100ms
```

**C) Documentation**

**1. Integration Documentation**

**File:** `/docs/PHASE_5_5_INTEGRATION_GUIDE.md` (NEW - 800+ lines)

**Contents:**
```
1. Overview
   - Purpose of Phase 5.5
   - Integration Architecture Diagram
   - Component Dependencies

2. Access Control Integration
   - How AllowedIPs are calculated
   - User/Group Permission Resolution
   - DENY beats ALLOW logic
   - Time-based Access handling
   - Example Scenarios

3. Routing Integration
   - Route Assignment → WireGuard sync
   - Peer Selection Algorithm
   - Multi-hop considerations
   - Conflict Resolution

4. Firewall Rule Generation
   - DENY Rule syntax and placement
   - Protocol Restriction Rules
   - PostUp Command Ordering
   - iptables vs WireGuard security layers

5. NAT Preservation
   - Detection Algorithm
   - Preservation Logic
   - Manual Override Options
   - Troubleshooting

6. API Usage Examples
   - Creating Interface with Access Control
   - Route Assignment with WireGuard sync
   - Updating Interface preserving NAT
   - Revoking Access and updating peers

7. Troubleshooting
   - Access Denied Errors
   - Route not syncing to WireGuard
   - DENY rules not working
   - IPv6 NAT lost on update
```

**2. API Documentation Updates**

**File:** `/docs/API_PHASE_5_5_ENDPOINTS.md` (NEW - 400+ lines)

**Document New Behaviors:**
```
POST /api/v1/interfaces
- Now enforces Access Control on AllowedIPs
- Auto-calculates AllowedIPs based on user permissions
- Generates DENY rules for denied networks
- Response includes calculated AllowedIPs

PUT /api/v1/interfaces/{id}
- Preserves NAT configuration automatically
- Returns detected NAT config in response
- Allows explicit NAT override

POST /api/v1/routing/assignments
- Triggers WireGuard AllowedIPs sync
- Updates affected peers automatically
- Returns list of updated interfaces

Example Requests/Responses with new fields
```

**3. User Guide Updates**

**File:** `/docs/USER_GUIDE_ACCESS_CONTROL.md` (NEW - 500+ lines)

**End-User Documentation:**
```
1. Understanding Access Control
   - User Permissions
   - Group Memberships
   - Network Access Grants
   - DENY Rules

2. Creating VPN Peers with Access Control
   - Step-by-step peer creation
   - How AllowedIPs are calculated
   - What happens with 0.0.0.0/0 requests
   - Viewing calculated permissions

3. Managing Network Access
   - Granting access to users/groups
   - Setting time-based access
   - Using DENY rules effectively
   - Protocol and port restrictions

4. Route Integration
   - How routes affect WireGuard
   - Viewing route assignments
   - Troubleshooting routing issues

5. Troubleshooting
   - "Access Denied" errors explained
   - Verifying user permissions
   - Checking iptables rules
   - Support contact information
```

**D) Migration Guide**

**File:** `/docs/PHASE_5_5_MIGRATION_GUIDE.md` (NEW - 300+ lines)

**For Existing Installations:**
```
1. Pre-Migration Checklist
   - Backup database
   - Document existing AllowedIPs
   - List all route assignments
   - Export interface configs

2. Migration Steps
   - Update gateway binary
   - Run database migrations (if any)
   - Restart gateway service
   - Verify access control resolution

3. Post-Migration Verification
   - Test peer creation with access control
   - Verify route assignments sync
   - Check iptables rules in PostUp
   - Validate NAT preservation

4. Rollback Procedure
   - Stop gateway
   - Restore database backup
   - Deploy previous gateway binary
   - Verify functionality

5. Common Issues
   - AllowedIPs changed unexpectedly
   - Routes not syncing
   - DENY rules not applied
```

#### Deliverables

**Tests:**
- `/cmd/gateway/phase_5_5_integration_test.go` (1200+ lines)
- `/cmd/gateway/phase_5_5_performance_test.go` (400+ lines)

**Documentation:**
- `/docs/PHASE_5_5_INTEGRATION_GUIDE.md` (800+ lines)
- `/docs/API_PHASE_5_5_ENDPOINTS.md` (400+ lines)
- `/docs/USER_GUIDE_ACCESS_CONTROL.md` (500+ lines)
- `/docs/PHASE_5_5_MIGRATION_GUIDE.md` (300+ lines)

#### Timeline

- **Day 1:** Integration Tests + Performance Tests
- **Day 2:** Complete Documentation Suite

---

## PHASE 5.5 SUMMARY

### Deliverables Overview

**Code Files Created:** 10+ new files
**Code Files Modified:** 8+ existing files
**Total New Code:** ~5,000 lines
**Test Code:** ~5,500 lines
**Documentation:** ~2,700 lines

**Total Effort:** ~8,200 lines new code + 2,700 lines documentation = **10,900 lines**

### Dependencies

**External:**
- PostgreSQL database access
- Access Control Matrix tables
- Route Management tables
- WireGuard interfaces and peers

**Internal:**
- Phase 1 Tasks (Role+Mode Model) - COMPLETE ✅
- InterfaceConfigGenerator - COMPLETE ✅
- Access Control Repository - EXISTS, needs extensions
- Routing Repository - EXISTS, needs extensions

### Success Criteria Summary

**Functional:**
- ✅ AllowedIPs calculated from User Access Rights
- ✅ Routes automatically sync to WireGuard AllowedIPs
- ✅ DENY rules enforced via iptables REJECT
- ✅ IPv6 NAT preserved on interface updates
- ✅ Complete Config Snapshots for Phase 6 Rollback

**Quality:**
- ✅ 90%+ Test Coverage
- ✅ <300ms API Response Time P95
- ✅ Zero Security Bypasses (Penetration Tested)
- ✅ Complete Documentation

**Compliance:**
- ✅ GDPR: Access Control Audit Trail
- ✅ SOC2: Defense in Depth
- ✅ ISO27001: Least Privilege Enforcement

### Risk Mitigation

**Technical Risks:**
- CIDR Intersection Math (complex, error-prone)
  → Mitigation: Extensive unit tests for CIDR operations
- Peer Selection for Routes (ambiguous scenarios)
  → Mitigation: Clear preference order + logging
- iptables Rule Order (critical for security)
  → Mitigation: Explicit ordering tests + documentation

**Operational Risks:**
- Breaking existing interfaces on update
  → Mitigation: NAT Preservation Logic + Migration Guide
- Performance degradation with many rules
  → Mitigation: Performance testing + optimization
- User confusion with new Access Control
  → Mitigation: Comprehensive User Guide

### Timeline Summary

```
Week 1:
Day 1-2: Task 5.5.1 - AllowedIPsCalculator
Day 3-5: Task 5.5.2 - RoutingIntegrationManager

Week 2:
Day 1-2: Task 5.5.3 - DENY Rules iptables
Day 3: Task 5.5.4 - IPv6 NAT Preservation
Day 4-5: Task 5.5.5 - Integration Testing & Documentation

Total: 7-10 days (10 days for complete polish)
```

---

## NEXT STEPS

**IMMEDIATE:**
1. Review and approve Phase 5.5 Plan
2. Allocate developer resources
3. Setup test environment

**START IMPLEMENTATION:**
1. Begin with Task 5.5.1 (AllowedIPsCalculator)
2. Parallel work possible on Task 5.5.4 (IPv6 NAT Preservation)
3. Sequential completion of remaining tasks

**POST PHASE 5.5:**
1. Deployment to staging environment
2. User Acceptance Testing
3. Production deployment
4. **THEN START PHASE 6** with complete foundation

---

**DOCUMENT END**

Phase 5.5 Plan ready for implementation. Waiting for approval to proceed.
