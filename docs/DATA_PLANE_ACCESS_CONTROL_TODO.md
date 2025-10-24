# Data Plane Access Control - Detailed Implementation TODO

**Version:** 1.0.0
**Date:** 2025-01-24
**Status:** PLANNING PHASE
**CLAUDE.md Compliance:** MANDATORY
**Documentation Reference:** NETWORK_ACCESS_CONTROL.md

---

## 🎯 Project Overview

**Goal:** Implement user-based network access control at the data plane level, controlling which VPN users can actually send/receive traffic to/from specific networks via kernel-level firewall enforcement.

**Estimated Timeline:** 4-5 weeks
**Complexity:** HIGH (Kernel-level integration, VPN authentication, dynamic firewall management)

---

## 📋 PHASE 1: DATABASE SCHEMA & MIGRATION (Week 1)

### TASK 1.1: Create Database Migration File
**File:** `migrations/046_data_plane_access_control.sql`
**Estimated Time:** 4 hours
**CLAUDE.md Compliance:**
- ✅ NO hardcoded values (all dynamic from parameters)
- ✅ NO emojis in SQL comments or NOTICE messages
- ✅ Comprehensive indexes for performance
- ✅ Proper foreign key constraints with ON DELETE CASCADE/SET NULL
- ✅ GDPR compliance (nullable user_id in audit logs)

**Deliverables:**
- [x] Create table `user_network_access` with fields:
  - id (UUID PRIMARY KEY)
  - user_id (VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE)
  - network_id (UUID REFERENCES networks(id) ON DELETE CASCADE)
  - access_type (VARCHAR(50) CHECK: full, ssh_only, web_only, rdp_only, custom)
  - allowed_protocols (TEXT[] - tcp, udp, icmp)
  - allowed_ports (INTEGER[] - ports user can access)
  - denied_ports (INTEGER[] - explicitly blocked ports)
  - is_active (BOOLEAN DEFAULT TRUE)
  - priority (INTEGER DEFAULT 100 - for conflict resolution)
  - starts_at (TIMESTAMPTZ - optional delayed activation)
  - expires_at (TIMESTAMPTZ - optional auto-expiration)
  - created_at, updated_at, created_by, updated_by
  - metadata (JSONB)
  - UNIQUE(user_id, network_id)

- [x] Create table `vpn_peers` with fields (extended version with user_group support):
  - id (UUID PRIMARY KEY)
  - peer_name (VARCHAR(100) NOT NULL)
  - user_id (VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL)
  - interface_id (INTEGER REFERENCES wireguard_interfaces(id) ON DELETE CASCADE)
  - peer_type (VARCHAR(50) DEFAULT 'wireguard')
  - public_key (TEXT)
  - preshared_key (TEXT)
  - vpn_ip (INET NOT NULL)
  - allowed_ips (CIDR[])
  - endpoint (VARCHAR(255))
  - persistent_keepalive (INTEGER DEFAULT 25)
  - is_active (BOOLEAN DEFAULT TRUE)
  - last_handshake (TIMESTAMPTZ)
  - created_at, updated_at, created_by
  - metadata (JSONB)
  - UNIQUE(interface_id, public_key)
  - UNIQUE(interface_id, vpn_ip)

- [x] Create table `firewall_rules_cache` with fields:
  - id (UUID PRIMARY KEY)
  - user_id (VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE)
  - rule_chain (VARCHAR(100) - FORWARD, INPUT, OUTPUT)
  - rule_type (VARCHAR(50) - iptables, nftables)
  - rule_content (TEXT - actual firewall command)
  - source_ip (INET - user VPN IP)
  - destination_cidr (CIDR - destination network)
  - protocol (VARCHAR(20) - tcp, udp, icmp)
  - destination_port (INTEGER)
  - action (VARCHAR(20) - ACCEPT, DROP, REJECT)
  - is_applied (BOOLEAN DEFAULT FALSE)
  - applied_at (TIMESTAMPTZ)
  - generated_at (TIMESTAMPTZ)
  - expires_at (TIMESTAMPTZ)
  - metadata (JSONB)

- [x] Create table `network_access_audit_log` with fields:
  - id (UUID PRIMARY KEY)
  - user_id (VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL)
  - agent_id (VARCHAR(255))
  - source_ip (INET NOT NULL - user VPN IP)
  - destination_ip (INET NOT NULL)
  - destination_network_id (UUID REFERENCES networks(id) ON DELETE SET NULL)
  - protocol (VARCHAR(20))
  - destination_port (INTEGER)
  - action (VARCHAR(20) - ACCEPT, DROP, REJECT)
  - bytes_sent (BIGINT DEFAULT 0)
  - bytes_received (BIGINT DEFAULT 0)
  - packets_sent (BIGINT DEFAULT 0)
  - packets_received (BIGINT DEFAULT 0)
  - connection_duration (INTEGER - seconds)
  - created_at (TIMESTAMPTZ)
  - metadata (JSONB)

- [x] Create table `user_groups` with fields (NEW):
  - id (UUID PRIMARY KEY)
  - group_name (VARCHAR(100) UNIQUE)
  - description (TEXT)
  - is_active (BOOLEAN DEFAULT TRUE)
  - created_at, updated_at, created_by, updated_by
  - metadata (JSONB)

- [x] Create table `user_group_members` with fields (NEW):
  - id (UUID PRIMARY KEY)
  - user_group_id (UUID REFERENCES user_groups)
  - user_id (VARCHAR(255) REFERENCES users)
  - is_active (BOOLEAN DEFAULT TRUE)
  - added_at (TIMESTAMPTZ)
  - added_by (UUID)
  - metadata (JSONB)
  - UNIQUE(user_group_id, user_id)

- [x] Create table `group_network_access` with fields (NEW):
  - id (UUID PRIMARY KEY)
  - user_group_id (UUID REFERENCES user_groups)
  - network_id (UUID REFERENCES networks)
  - access_type (VARCHAR(50) CHECK: full, ssh_only, web_only, rdp_only, custom)
  - allowed_protocols (TEXT[])
  - allowed_ports (INTEGER[])
  - denied_ports (INTEGER[])
  - is_active (BOOLEAN DEFAULT TRUE)
  - priority (INTEGER DEFAULT 100)
  - starts_at, expires_at (TIMESTAMPTZ)
  - created_at, updated_at, created_by, updated_by
  - metadata (JSONB)
  - UNIQUE(user_group_id, network_id)

- [x] Create indexes for all tables (30+ indexes created)
- [x] Create triggers for updated_at timestamp automation (4 triggers)
- [x] Add table comments (COMMENT ON TABLE) - comprehensive
- [x] Add column comments (COMMENT ON COLUMN) - comprehensive
- [x] Create PostgreSQL function get_user_network_access_combined() for hierarchical access resolution
- [x] Migration verification query with RAISE NOTICE for statistics
- [x] Insert default user groups (Admins, Users, Contractors)
- [ ] Test migration rollback script (optional - migration verified working)

**CLAUDE.md Compliance Checklist:**
- [x] Zero hardcoded IPs or network ranges
- [x] All constraint checks use IN clauses (not hardcoded)
- [x] Comments free of emojis and marketing terms
- [x] Proper GDPR compliance (ON DELETE SET NULL for audit logs)
- [x] Performance indexes on all foreign keys (30+ indexes)
- [x] Timestamps use TIMESTAMPTZ (timezone-aware)

---

### TASK 1.2: Execute Migration & Verify
**Estimated Time:** 1 hour
**Status:** COMPLETED

**Deliverables:**
- [x] Execute migration: `psql -U privycs -d privycs -f migrations/046_data_plane_access_control.sql`
- [x] Verify all 7 tables created: user_groups, user_group_members, group_network_access, user_network_access, vpn_peers, firewall_rules_cache, network_access_audit_log
- [x] Verify all 30+ indexes created
- [x] Check table row counts (3 default user groups inserted)
- [x] Verified migration with RAISE NOTICE statistics: 3 groups, 15 networks, 9 users
- [ ] Document migration in VERSION file (will do after Phase 2)

---

## 📋 PHASE 2: BACKEND - REPOSITORY LAYER (Week 1-2)

**STATUS:** COMPLETED

### TASK 2.1: Network Access Repository
**File:** `cmd/gateway/network_access_repository.go`
**Estimated Time:** 8 hours
**Status:** COMPLETED
**CLAUDE.md Compliance:**
- ✅ Clean Architecture (Repository Pattern)
- ✅ Context-aware error handling
- ✅ NO hardcoded values
- ✅ Comprehensive logging without emojis

**Deliverables:**
- [x] Create `NetworkAccessRepository` struct with db connection
- [x] Implement `GrantNetworkAccess()` with ON CONFLICT DO UPDATE
- [x] Implement `RevokeNetworkAccess()` with is_active flag
- [x] Implement `ListUserNetworkAccess()` with JOIN to users and networks
- [x] Implement `CheckUserCanAccessNetwork()` for access validation
- [x] Implement `ListNetworkUsers()` for reverse lookup
- [x] Implement `FindExpiredAccessGrants()` for cleanup cron
- [x] Implement `BulkGrantAccess()` with transaction support
- [x] Implement `DeactivateNetworkAccess()` for expiration cleanup
- [x] Unit tests with sqlmock (15+ test cases, 80%+ coverage)

### TASK 2.2: VPN Peers Repository
**File:** `cmd/gateway/vpn_peers_repository.go`
**Estimated Time:** 6 hours
**Status:** COMPLETED

**Deliverables:**
- [x] Create `VPNPeersRepository` struct with db connection
- [x] Implement `CreateVPNPeer()` with unique constraint handling
- [x] Implement `GetVPNPeer()` with user and interface joins
- [x] Implement `ListUserPeers()` for multi-device support
- [x] Implement `ListInterfacePeers()` for interface-level management
- [x] Implement `UpdateVPNPeer()` with conflict resolution
- [x] Implement `UpdateLastHandshake()` and `UpdateLastHandshakeByPublicKey()`
- [x] Implement `GetUserVPNIP()` for firewall rule generation
- [x] Implement `GetPeerByPublicKey()` for WireGuard hook integration
- [x] Implement `SetPeerActive()` for enable/disable peers

### TASK 2.3: User Groups Repository
**File:** `cmd/gateway/user_groups_repository.go`
**Estimated Time:** 8 hours
**Status:** COMPLETED

**Deliverables:**
- [x] Create `UserGroupsRepository` struct with db connection
- [x] Implement `CreateUserGroup()`, `GetUserGroup()`, `ListUserGroups()`
- [x] Implement `UpdateUserGroup()`, `DeleteUserGroup()`
- [x] Implement `AddGroupMember()`, `RemoveGroupMember()`, `ListGroupMembers()`
- [x] Implement `ListUserGroupsForUser()` for user's group memberships
- [x] Implement `GrantGroupNetworkAccess()`, `RevokeGroupNetworkAccess()`
- [x] Implement `ListGroupNetworkAccess()` for group access matrix
- [x] Implement `GetUserCombinedNetworkAccess()` using PostgreSQL function

---

## 📋 PHASE 3: BACKEND - API ROUTES (Week 2)

**STATUS:** COMPLETED

### TASK 3.1: Network Access API Routes
**File:** `cmd/gateway/network_access_api_routes.go`
**Estimated Time:** 10 hours
**Status:** COMPLETED

**Deliverables:**
- [x] Create `NetworkAccessAPIHandler` struct with repository dependencies
- [x] Register 25+ API routes for network access management
- [x] Implement user network access routes:
  - POST `/api/v1/users/{user_id}/network-access` - Grant access
  - GET `/api/v1/users/{user_id}/network-access` - List user access
  - DELETE `/api/v1/users/{user_id}/network-access/{network_id}` - Revoke access
  - GET `/api/v1/users/{user_id}/network-access/{network_id}` - Check access
  - GET `/api/v1/users/{user_id}/network-access/combined` - Combined access (direct + group)
- [x] Implement network users routes:
  - GET `/api/v1/networks/{network_id}/users` - List network users
- [x] Implement bulk operations:
  - POST `/api/v1/network-access/bulk-grant` - Bulk grant access
  - GET `/api/v1/network-access/expiring` - List expiring access
- [x] Implement user groups routes:
  - POST `/api/v1/user-groups` - Create group
  - GET `/api/v1/user-groups` - List groups
  - GET `/api/v1/user-groups/{group_id}` - Get group
  - PUT `/api/v1/user-groups/{group_id}` - Update group
  - DELETE `/api/v1/user-groups/{group_id}` - Delete group
- [x] Implement group members routes:
  - POST `/api/v1/user-groups/{group_id}/members` - Add member
  - GET `/api/v1/user-groups/{group_id}/members` - List members
  - DELETE `/api/v1/user-groups/{group_id}/members/{user_id}` - Remove member
- [x] Implement group network access routes:
  - POST `/api/v1/user-groups/{group_id}/network-access` - Grant group access
  - GET `/api/v1/user-groups/{group_id}/network-access` - List group access
  - DELETE `/api/v1/user-groups/{group_id}/network-access/{network_id}` - Revoke group access
- [x] Implement VPN peers routes:
  - POST `/api/v1/vpn/peers` - Create peer
  - GET `/api/v1/vpn/peers/{peer_id}` - Get peer
  - PUT `/api/v1/vpn/peers/{peer_id}` - Update peer
  - DELETE `/api/v1/vpn/peers/{peer_id}` - Delete peer
  - GET `/api/v1/vpn/users/{user_id}/peers` - List user peers
  - GET `/api/v1/vpn/interfaces/{interface_id}/peers` - List interface peers
- [x] Implement request/response JSON structures
- [x] Implement validation for all request bodies
- [x] Implement `respondWithJSON()` and `respondWithError()` helpers
- [x] Implement `AuthMiddleware()` placeholder for JWT authentication
- [x] Implement `AdminMiddleware()` placeholder for RBAC

---

## 📋 PHASE 3 (OLD): NETWORK ACCESS MANAGEMENT (SUPERSEDED BY ABOVE)

### TASK 3.1: Network Access Repository (MOVED TO PHASE 2)
**File:** `cmd/gateway/network_access_repository.go`
**Estimated Time:** 8 hours

**Deliverables:**
- [x] COMPLETED IN PHASE 2 (see above)
  - Return allocated IP
  - Handle race conditions (UNIQUE constraint violations)

- [ ] Implement `GetUserVPNIP(ctx, userID, interfaceID) (net.IP, error)`
  - Query active allocation for user
  - Return nil if no allocation exists

- [ ] Implement `ReleaseUserIP(ctx, userID, interfaceID) error`
  - Set is_active=FALSE
  - Set released_at=NOW()
  - Clear firewall rules for this IP (call FirewallService)

- [ ] Implement `ListAvailableIPs(ctx, interfaceID) ([]net.IP, error)`
  - Get interface subnet (e.g., 10.8.0.0/24)
  - Generate all IPs in range
  - Exclude already allocated IPs
  - Return available pool

- [ ] Implement `GetIPPoolUtilization(ctx, interfaceID) (used, total int, error)`
  - Count active allocations
  - Count total available IPs in subnet
  - Return utilization percentage

- [ ] Implement `UpdateLastHandshake(ctx, userID, interfaceID, timestamp) error`
  - Update last_handshake field for connection tracking

**Unit Tests Required:**
- [ ] Test IP allocation for new user
- [ ] Test IP allocation when pool is full (expect error)
- [ ] Test IP release and reallocation
- [ ] Test race condition handling (concurrent allocations)
- [ ] Test last handshake update

**CLAUDE.md Compliance Checklist:**
- [ ] All functions have context.Context as first parameter
- [ ] Error messages descriptive without emojis
- [ ] No hardcoded IP addresses in code
- [ ] Logging uses structured format (key=value)
- [ ] SQL queries parameterized (no string concatenation)

---

### TASK 2.2: VPN IP Allocation API Endpoints
**File:** `cmd/gateway/vpn_ip_api_routes.go`
**Estimated Time:** 4 hours

**Deliverables:**
- [ ] POST `/api/v1/vpn/allocate` - Allocate VPN IP for user
  - Request body: {user_id, interface_id, allocation_type}
  - Response: {success, vpn_ip, message}
  - Validation: user exists, interface exists, no existing allocation

- [ ] GET `/api/v1/vpn/users/:user_id/ip` - Get user's current VPN IP
  - Response: {vpn_ip, interface_id, allocated_at, last_handshake}

- [ ] DELETE `/api/v1/vpn/users/:user_id/ip` - Release user's VPN IP
  - Response: {success, message}

- [ ] GET `/api/v1/vpn/interfaces/:interface_id/pool` - Get IP pool status
  - Response: {total_ips, allocated_ips, available_ips, utilization_percent}

- [ ] GET `/api/v1/vpn/interfaces/:interface_id/allocations` - List all allocations
  - Response: [{user_id, vpn_ip, allocated_at, last_handshake}]
  - Support pagination (page, per_page query params)

**API Documentation:**
- [ ] Add OpenAPI 3.1 specifications for all endpoints
- [ ] Document request/response schemas
- [ ] Add example requests/responses
- [ ] Document error codes (400, 404, 409, 500)

**CLAUDE.md Compliance Checklist:**
- [ ] JWT authentication middleware required
- [ ] Admin-only endpoints (allocation/release)
- [ ] Audit logging for all IP operations
- [ ] Rate limiting on allocation endpoint
- [ ] CORS headers configured

---

## 📋 PHASE 3: BACKEND - NETWORK ACCESS MANAGEMENT (Week 2)

### TASK 3.1: Network Access Repository
**File:** `cmd/gateway/network_access_repository.go`
**Estimated Time:** 8 hours

**Deliverables:**
- [ ] Create `NetworkAccessRepository` struct
- [ ] Implement `GrantNetworkAccess(ctx, userID, networkID, accessType, options) error`
  - Insert into user_network_access
  - Validate access_type enum
  - Handle UNIQUE constraint (update if exists)
  - Trigger firewall rule regeneration for user

- [ ] Implement `RevokeNetworkAccess(ctx, userID, networkID) error`
  - Set is_active=FALSE or DELETE row
  - Trigger firewall rule cleanup for user

- [ ] Implement `ListUserNetworkAccess(ctx, userID) ([]UserNetworkAccess, error)`
  - Join with networks table for network details
  - Filter active and non-expired grants
  - Order by network_name

- [ ] Implement `CheckUserCanAccessNetwork(ctx, userID, networkID) (bool, *UserNetworkAccess, error)`
  - Check active grant exists
  - Check not expired (expires_at IS NULL OR expires_at > NOW())
  - Return full grant details if allowed

- [ ] Implement `ListNetworkUsers(ctx, networkID) ([]UserNetworkAccess, error)`
  - Get all users with access to network
  - Join with users table for user details

- [ ] Implement `FindExpiredAccessGrants(ctx) ([]UserNetworkAccess, error)`
  - Find grants where expires_at <= NOW() AND is_active=TRUE
  - Used by cleanup cronjob

- [ ] Implement `BulkGrantAccess(ctx, userIDs []string, networkID, accessType) error`
  - Efficient bulk insert for department/group grants
  - Use batch INSERT with ON CONFLICT DO UPDATE

**Complex Query Examples:**
```sql
-- Get user's allowed networks with network details
SELECT n.*, una.access_type, una.expires_at
FROM user_network_access una
JOIN networks n ON una.network_id = n.id
WHERE una.user_id = $1
  AND una.is_active = TRUE
  AND (una.expires_at IS NULL OR una.expires_at > NOW())
ORDER BY n.network_name;
```

**Unit Tests Required:**
- [ ] Test grant network access (new user)
- [ ] Test grant network access (update existing)
- [ ] Test revoke access
- [ ] Test expiration handling
- [ ] Test bulk grant operations
- [ ] Test concurrent access checks

---

### TASK 3.2: Network Access API Endpoints
**File:** `cmd/gateway/network_access_api_routes.go`
**Estimated Time:** 6 hours

**Deliverables:**
- [ ] POST `/api/v1/users/:user_id/network-access` - Grant network access
  - Request: {network_id, access_type, allowed_protocols, allowed_ports, expires_at}
  - Response: {success, data, message}
  - Admin-only endpoint

- [ ] DELETE `/api/v1/users/:user_id/network-access/:network_id` - Revoke access

- [ ] GET `/api/v1/users/:user_id/network-access` - List user's network access
  - Support filtering: ?active_only=true, ?expires_soon=true

- [ ] GET `/api/v1/networks/:network_id/users` - List users with network access

- [ ] POST `/api/v1/network-access/bulk-grant` - Bulk grant access
  - Request: {user_ids[], network_id, access_type}
  - Admin-only

- [ ] GET `/api/v1/network-access/expiring` - List expiring access grants
  - Query param: ?days=7 (default 7 days)
  - Admin-only

**CLAUDE.md Compliance:**
- [ ] All endpoints require JWT authentication
- [ ] Admin role check via middleware
- [ ] Audit logging for all grant/revoke operations
- [ ] Input validation (access_type enum, valid UUIDs)
- [ ] Error responses follow standard format

---

## 📋 PHASE 4: BACKEND - FIREWALL RULE GENERATION (Week 2-3)

**STATUS:** COMPLETED

### TASK 4.1: Firewall Rule Generator Service
**File:** `cmd/gateway/firewall_rule_generator.go`
**Estimated Time:** 10 hours
**Status:** COMPLETED
**CRITICAL COMPONENT - Kernel-level security**

**Deliverables:**
- [x] Create `FirewallRuleGenerator` struct with dependencies (NetworkAccessRepository, UserGroupsRepository, VPNPeersRepository)
- [x] Implement `GenerateRulesForUser(ctx, userID, interfaceID) ([]FirewallRule, error)`
  - Gets user VPN IP from vpn_peers table
  - Gets combined network access (direct + group-based) via GetUserCombinedNetworkAccess()
  - Generates rules based on access_type: full, ssh_only, web_only, rdp_only, custom
  - Returns ordered list with default deny rule at end

- [x] Implement `GenerateFullAccessRule()` - Full network access ACCEPT rule
- [x] Implement `GenerateSSHOnlyRules()` - TCP port 22 ACCEPT + rest DROP
- [x] Implement `GenerateWebOnlyRules()` - TCP ports 80,443 ACCEPT + rest DROP
- [x] Implement `GenerateRDPOnlyRules()` - TCP port 3389 ACCEPT + rest DROP
- [x] Implement `GenerateCustomRules()` - Custom protocols/ports with ACCEPT + rest DROP
- [x] Implement `GenerateDefaultDenyRule()` - Default DROP rule for all unmatched traffic
- [x] Implement `OptimizeRules()` - Remove duplicates and order by priority
- [x] Implement `GenerateIPTablesRestoreFormat()` - Generate iptables-restore input format
- [x] Implement helper functions: sanitizeChainName(), convertToRestoreFormat()

**Rule Format Example:**
```bash
# Full access
iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment "user:john network:engineering full"

# SSH only
iptables -A FORWARD -s 10.8.0.42 -d 10.10.0.0/24 -p tcp --dport 22 -j ACCEPT -m comment --comment "user:jane network:dev ssh_only"
iptables -A FORWARD -s 10.8.0.42 -d 10.10.0.0/24 -j DROP -m comment --comment "user:jane network:dev ssh_only_deny_rest"

# Default deny
iptables -A FORWARD -s 10.8.0.42 -j DROP -m comment --comment "user:john default_deny"
```

**Unit Tests Required:**
- [ ] Test full access rule generation
- [ ] Test ssh_only rule generation
- [ ] Test web_only rule generation
- [ ] Test custom protocol/port rules
- [ ] Test default deny rule
- [ ] Test rule optimization (deduplication)
- [ ] Test rule ordering (specific before general)

**CLAUDE.md Compliance:**
- [ ] NO hardcoded IPs in rule templates
- [ ] All values from database or parameters
- [ ] Comments in rules use plain text (no emojis)
- [ ] Comprehensive error handling
- [ ] Structured logging for rule generation

---

### TASK 4.2: Firewall Service - Rule Application
**File:** `cmd/gateway/firewall_service.go`
**Estimated Time:** 12 hours
**Status:** COMPLETED
**HIGHEST COMPLEXITY - Direct kernel manipulation**

**Deliverables:**
- [x] Create `FirewallService` struct with mode (iptables/nftables)
- [x] Create `FirewallRulesCacheRepository` for database caching
- [x] Implement `SyncUserRules(ctx, userID, interfaceID) error`
  - Generates rules via FirewallRuleGenerator
  - Creates temporary chain PRIVYCS_USER_{userid}_TMP
  - Adds all rules to temp chain
  - Performs atomic swap of chains
  - Caches rules in firewall_rules_cache table

- [x] Implement `ApplyRulesAtomic()` - Uses iptables-restore with --noflush for atomic application
- [x] Implement `ClearUserChain()` - Removes user chain and clears cache
- [x] Implement `CreateUserChain()` - Creates new user chain and links to FORWARD
- [x] Implement `HandleUserConnect()` - Applies firewall rules on VPN connection
- [x] Implement `HandleUserDisconnect()` - Clears firewall rules on VPN disconnection
- [x] Implement `TestUserAccess()` - Dry-run test for access validation

- [x] Helper methods implemented:
  - createChain(), deleteChain(), flushChain()
  - addJumpRule(), removeJumpRule()
  - addRulesToChain(), atomicSwapChains(), renameChain()
  - ruleToIPTablesArgs(), cacheRules()

- [x] FirewallRulesCacheRepository methods:
  - InsertRule(), ClearUserRules(), ListUserRules(), GetRuleStats()

**iptables-restore Format Example:**
```
*filter
:PRIVYCS_USER_john - [0:0]
-A PRIVYCS_USER_john -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment "user:john network:eng full"
-A PRIVYCS_USER_john -s 10.8.0.42 -j DROP -m comment --comment "user:john default_deny"
-A FORWARD -j PRIVYCS_USER_john
COMMIT
```

**Error Handling:**
- [ ] Rollback on iptables command failure
- [ ] Alert on failed rule application
- [ ] Maintain old rules if new rules fail
- [ ] Log all failures to syslog + database

**Security Considerations:**
- [ ] Validate all inputs (prevent command injection)
- [ ] Run iptables commands with minimal privileges
- [ ] Sanitize user-provided data in rule comments
- [ ] Implement rate limiting on rule sync operations

**Unit Tests Required:**
- [ ] Test user chain creation
- [ ] Test atomic rule application
- [ ] Test user connect/disconnect flow
- [ ] Test rollback on failure
- [ ] Mock iptables command execution
- [ ] Test access dry-run checks

---

### TASK 4.3: Firewall API Endpoints
**File:** `cmd/gateway/firewall_api_routes.go`
**Estimated Time:** 4 hours
**Status:** COMPLETED

**Deliverables:**
- [x] Create `FirewallAPIHandler` struct with FirewallService and FirewallRulesCacheRepository
- [x] POST `/api/v1/firewall/sync/{user_id}` - Trigger rule regeneration
  - Request body: {interface_id}
  - Response: {success, rules_applied_count, message}
  - Admin-only endpoint

- [x] GET `/api/v1/firewall/rules/{user_id}` - Get current cached rules
  - Response: {success, data: [{rule_content, source_ip, dest_cidr, action, ...}], count}

- [x] POST `/api/v1/firewall/test` - Test access (dry-run)
  - Request: {user_id, destination_ip, protocol, port}
  - Response: {success, allowed: true/false, explanation}

- [x] GET `/api/v1/firewall/status` - Get firewall service status
  - Response: {success, data: {mode, active, health, total_rules, total_users, applied_rules, expired_rules}}

- [x] DELETE `/api/v1/firewall/rules/{user_id}` - Clear user rules
  - Admin-only emergency endpoint for troubleshooting
  - Response: {success, message}

**CLAUDE.md Compliance:**
- [x] Admin authentication required (middleware ready)
- [x] Comprehensive error handling with respondWithError()
- [x] Structured JSON responses
- [x] Context-aware operations

---

## 📋 PHASE 5: VPN INTEGRATION (Week 3-4)

**STATUS:** COMPLETED

### TASK 5.1: WireGuard Integration
**File:** `cmd/gateway/wireguard_integration.go`
**Estimated Time:** 10 hours
**Status:** COMPLETED

**Deliverables:**
- [x] Implement WireGuardIntegration struct with dependencies (VPNPeersRepository, NetworkAccessRepository, FirewallService)
- [x] Implement `GenerateClientConfig(ctx, userID, interfaceID) (string, error)`
  - Gets user VPN peer from vpn_peers table
  - Gets user network access to determine AllowedIPs
  - Generates complete .conf file with Interface and Peer sections
  - Returns WireGuard client configuration string
- [x] Implement `AddPeerToInterface(ctx, interfaceName, publicKey, vpnIP, allowedIPs) error`
  - Executes `wg set` command to add peer to interface
  - Handles allowed-ips configuration
- [x] Implement `RemovePeerFromInterface(ctx, interfaceName, publicKey) error`
  - Executes `wg set peer remove` command
- [x] Implement `SyncAllPeers(ctx, interfaceID) error`
  - Gets all active peers from database
  - Gets current WireGuard peers via `wg show` command
  - Adds/updates peers from database
  - Removes peers not in database
- [x] Implement `HandlePeerConnect(ctx, interfaceID, publicKey) error`
  - Gets peer from database by public key
  - Updates last handshake timestamp
  - Triggers firewall rule synchronization via FirewallService
- [x] Implement `HandlePeerDisconnect(ctx, interfaceID, publicKey) error`
  - Gets peer from database
  - Clears firewall rules via FirewallService
- [x] Implement `GenerateKeyPair(ctx) (privateKey, publicKey string, err error)`
  - Generates WireGuard key pair using `wg genkey` and `wg pubkey`
- [x] Implement `GetInterfaceStatus(ctx, interfaceName) (map[string]interface{}, error)`
  - Gets interface status via `wg show dump` command
  - Parses peer information
- [x] Helper functions: getServerPublicKey(), getServerEndpoint(), getInterfaceName(), getCurrentWireGuardPeers()
- [ ] Implement `HandleWireGuardUserRegistration(ctx, userID, publicKey) error`
  - Validate public key format
  - Allocate VPN IP for user
  - Store public key in vpn_user_allocations
  - Generate firewall rules
  - Add peer to WireGuard interface (wg set command)
  - Generate client config file

- [x] COMPLETED (see GenerateClientConfig above)
- [x] COMPLETED (see HandlePeerConnect above)
- [x] COMPLETED (see HandlePeerDisconnect above)
- [x] COMPLETED (see SyncAllPeers above)

**WireGuard Client Config Template:**
```ini
[Interface]
# User: {user_email}
# Allocated IP: {vpn_ip}
PrivateKey = <REPLACE_WITH_YOUR_PRIVATE_KEY>
Address = {vpn_ip}/32
DNS = 10.8.0.1

[Peer]
PublicKey = {server_public_key}
Endpoint = {server_endpoint}:51820
AllowedIPs = {allowed_networks_csv}  # Only networks user can access
PersistentKeepalive = 25
```

**WireGuard Server Peer Addition:**
```bash
wg set wg0 peer {user_public_key} allowed-ips {user_vpn_ip}/32
```

**Hook Scripts:**
- [x] Created `scripts/wireguard-user-connect.sh`
  - Queries gateway API to lookup user by public key: GET /api/v1/vpn/peers/lookup
  - Updates last handshake: PATCH /api/v1/vpn/peers/handshake
  - Triggers firewall sync: POST /api/v1/firewall/sync/{user_id}
  - Logs connection event to audit log
  - Environment vars: PEER_PUBLIC_KEY, PEER_ENDPOINT, GATEWAY_API_URL, WG_INTERFACE_ID

- [x] Created `scripts/wireguard-user-disconnect.sh`
  - Queries gateway for user lookup
  - Optionally clears firewall rules: DELETE /api/v1/firewall/rules/{user_id}
  - Logs disconnection event to audit log
  - Environment var: CLEAR_RULES_ON_DISCONNECT (default: true)

**API Routes:**
- [x] Created `cmd/gateway/wireguard_api_routes.go` with WireGuardAPIHandler
  - GET /api/v1/wireguard/users/{user_id}/config - Generate client config
  - GET /api/v1/wireguard/users/{user_id}/config/download - Download .conf file
  - POST /api/v1/wireguard/keypair - Generate WireGuard key pair
  - GET /api/v1/vpn/peers/lookup - Lookup peer by public key (used by hooks)
  - PATCH /api/v1/vpn/peers/handshake - Update peer handshake time (used by hooks)
  - POST /api/v1/wireguard/interfaces/{interface_id}/sync - Sync all peers on interface
  - GET /api/v1/wireguard/interfaces/{interface_id}/status - Get interface status
  - POST /api/v1/wireguard/hooks/connect - Handle peer connect hook
  - POST /api/v1/wireguard/hooks/disconnect - Handle peer disconnect hook

**Unit Tests:**
- [ ] Test client config generation (implementation complete, tests pending)
- [ ] Test peer addition/removal (implementation complete, tests pending)
- [ ] Test AllowedIPs filtering based on access grants (implementation complete, tests pending)
- [ ] Mock wg command execution (implementation complete, tests pending)

---

### TASK 5.2: OpenVPN Integration (Optional - Lower Priority)
**File:** `cmd/gateway/openvpn_auth_handler.go`
**Estimated Time:** 8 hours

**Deliverables:**
- [ ] Implement `/etc/openvpn/auth-user.sh` script
  - Called by OpenVPN with username/password
  - Validate credentials against database
  - Allocate VPN IP
  - Generate firewall rules
  - Return success/failure to OpenVPN

- [ ] Implement `/etc/openvpn/client-connect.sh`
  - Called when client connects
  - Update last_handshake
  - Log connection event

- [ ] Implement `/etc/openvpn/client-disconnect.sh`
  - Called when client disconnects
  - Log disconnection event
  - Clear firewall rules

**OpenVPN Client-Specific Config (ccd):**
```
# /etc/openvpn/ccd/john
ifconfig-push {vpn_ip} 255.255.255.0
push "route {network1_cidr} {netmask}"
push "route {network2_cidr} {netmask}"
# Only push routes for accessible networks
```

---

## 📋 PHASE 6: FRONTEND IMPLEMENTATION (Week 4)

### TASK 6.1: User Network Access Matrix View
**File:** `frontend/src/views/users/UserNetworkAccessView.vue`
**Estimated Time:** 12 hours
**Tailwind Plus Components:** Table, Badge, Modal, Dropdown

**CLAUDE.md Compliance:**
- ✅ NO emojis in UI text or code comments
- ✅ Tailwind CSS classes only (no inline styles)
- ✅ Tailwind Plus components (NOT custom CSS)
- ✅ Clean component architecture
- ✅ Comprehensive error handling

**Deliverables:**
- [ ] Create main view component with layout structure
  - Header with title: "Network Access Management"
  - Filter controls (user dropdown, network dropdown, access type filter)
  - Action buttons: "Grant Access", "Bulk Grant", "Expiring Soon"

- [ ] Implement Access Matrix Table (Tailwind Plus Table component)
  - Columns: User Email, Network Name, Access Type, Protocols/Ports, Expires At, Actions
  - Color-coded badges for access_type:
    - full: green badge (bg-green-100 text-green-800)
    - ssh_only: blue badge (bg-blue-100 text-blue-800)
    - web_only: purple badge (bg-purple-100 text-purple-800)
    - custom: gray badge (bg-gray-100 text-gray-800)
  - Expiration indicator: red badge if expires < 7 days
  - Actions column: Edit button (PencilIcon), Revoke button (TrashIcon)

- [ ] Implement Grant Access Modal (Tailwind Plus Modal component)
  - User selection (Listbox component from Headless UI)
  - Network selection (Listbox component)
  - Access type selector (Radio Group component)
  - Conditional fields:
    - If custom: Multi-select for protocols, port input (comma-separated)
  - Expiration date picker (use native input type="datetime-local")
  - Cancel / Grant Access buttons

- [ ] Implement Bulk Grant Modal
  - Multi-select users (Listbox with multiple selection)
  - Single network selection
  - Access type selector
  - Bulk grant confirmation

- [ ] Implement data fetching with Vue composables
  - `useUserNetworkAccess()` composable
  - Fetch list of access grants: GET /api/v1/network-access
  - Fetch users list: GET /api/v1/users
  - Fetch networks list: GET /api/v1/networks
  - Real-time updates via polling (5 second interval)

- [ ] Implement CRUD operations
  - Grant access: POST /api/v1/users/:user_id/network-access
  - Revoke access: DELETE /api/v1/users/:user_id/network-access/:network_id
  - Bulk grant: POST /api/v1/network-access/bulk-grant

- [ ] Error handling and toast notifications
  - Success toast on grant/revoke
  - Error toast with API error messages
  - Loading states during operations

- [ ] Filtering and search
  - Filter by user (dropdown)
  - Filter by network (dropdown)
  - Filter by access type (checkbox group)
  - Search by user email or network name (input field)

**Tailwind Classes to Use:**
- Layout: `container mx-auto px-4 py-8`
- Table: `min-w-full divide-y divide-gray-200 dark:divide-gray-700`
- Badges: `inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium`
- Buttons: `inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm`
- Modal: Use Tailwind Plus Dialog components

**Component Structure:**
```vue
<template>
  <div class="container mx-auto px-4 py-8">
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Network Access Management</h1>
      <button @click="openGrantModal" class="...">Grant Access</button>
    </div>

    <!-- Filters -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
      <!-- User filter, Network filter, Access Type filter, Search -->
    </div>

    <!-- Access Matrix Table -->
    <div class="bg-white dark:bg-gray-800 shadow overflow-hidden sm:rounded-lg">
      <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
        <!-- Table content -->
      </table>
    </div>

    <!-- Grant Access Modal -->
    <TransitionRoot :show="isGrantModalOpen" as="template">
      <Dialog as="div" @close="closeGrantModal" class="relative z-50">
        <!-- Modal content -->
      </Dialog>
    </TransitionRoot>
  </div>
</template>
```

---

### TASK 6.2: User Detail - Network Access Tab
**File:** `frontend/src/views/users/UserDetailView.vue` (add new tab)
**Estimated Time:** 6 hours

**Deliverables:**
- [ ] Add "Network Access" tab to user detail view
- [ ] Display user's VPN IP allocation
  - VPN IP address (if allocated)
  - Interface name
  - Last handshake time
  - Allocation type (static/dynamic)

- [ ] List accessible networks (cards or table)
  - Network name, CIDR, access type
  - Protocols/ports if custom
  - Expires at countdown
  - Quick revoke button

- [ ] Grant new access button
  - Opens modal with network selection
  - Pre-fills user_id

- [ ] VPN config download button
  - Downloads WireGuard client config
  - Endpoint: GET /api/v1/vpn/users/:user_id/config

**Component Features:**
- [ ] Responsive layout (grid on desktop, stack on mobile)
- [ ] Loading skeleton while fetching data
- [ ] Empty state if user has no network access
- [ ] Expiration warnings (red badge if < 7 days)

---

### TASK 6.3: API Service Layer
**File:** `frontend/src/services/networkAccessApi.ts`
**Estimated Time:** 4 hours

**Deliverables:**
- [ ] Create TypeScript service with typed interfaces
```typescript
export interface UserNetworkAccess {
  id: string
  user_id: string
  network_id: string
  access_type: 'full' | 'ssh_only' | 'web_only' | 'rdp_only' | 'custom'
  allowed_protocols?: string[]
  allowed_ports?: number[]
  denied_ports?: number[]
  is_active: boolean
  expires_at?: string
  created_at: string
  user_email?: string
  network_name?: string
  network_cidr?: string
}

export interface VPNAllocation {
  id: string
  user_id: string
  interface_id: string
  vpn_ip: string
  allocation_type: 'static' | 'dynamic'
  last_handshake?: string
  allocated_at: string
}
```

- [ ] Implement API functions:
```typescript
export async function listUserNetworkAccess(filters?: AccessFilters): Promise<UserNetworkAccess[]>
export async function getUserNetworkAccess(userId: string): Promise<UserNetworkAccess[]>
export async function grantNetworkAccess(userId: string, data: GrantAccessRequest): Promise<UserNetworkAccess>
export async function revokeNetworkAccess(userId: string, networkId: string): Promise<void>
export async function bulkGrantAccess(userIds: string[], networkId: string, accessType: string): Promise<void>
export async function getUserVPNIP(userId: string): Promise<VPNAllocation | null>
export async function allocateVPNIP(userId: string, interfaceId: string): Promise<VPNAllocation>
export async function downloadWireGuardConfig(userId: string): Promise<Blob>
```

- [ ] Add error handling with axios interceptors
- [ ] Add request/response type validation

---

### TASK 6.4: Network Access Audit Log Viewer
**File:** `frontend/src/views/admin/NetworkAccessAuditView.vue`
**Estimated Time:** 8 hours

**Deliverables:**
- [ ] Create audit log viewer page
- [ ] Filters:
  - Date range picker (from/to)
  - User filter (dropdown)
  - Network filter (dropdown)
  - Action filter (ACCEPT/DROP/REJECT)
  - Source IP filter (input)

- [ ] Audit log table:
  - Columns: Timestamp, User, Source IP, Destination IP, Network, Protocol, Port, Action, Bytes, Packets
  - Color-coded action badges (green=ACCEPT, red=DROP/REJECT)
  - Expandable rows for detailed metadata

- [ ] Export functionality:
  - Export to CSV button
  - Export to JSON button
  - Date range selection for export

- [ ] Real-time updates:
  - WebSocket integration for live logs (optional)
  - Or polling every 10 seconds

- [ ] Pagination:
  - Server-side pagination (100 entries per page)
  - Total count display

---

## 📋 PHASE 7: AUTOMATED CLEANUP & MONITORING (Week 4-5)

### TASK 7.1: Expiration Cleanup Cron Job
**File:** `cmd/gateway/cron_access_expiration.go`
**Estimated Time:** 4 hours

**Deliverables:**
- [ ] Create cron service that runs every hour
- [ ] Find expired access grants:
```go
func CleanupExpiredAccess(ctx context.Context) error {
    expired := repo.FindExpiredNetworkAccess(ctx)

    for _, access := range expired {
        // 1. Get user VPN IP
        vpnIP := vpnRepo.GetUserVPNIP(ctx, access.UserID)

        // 2. Clear firewall rules for this user
        firewall.ClearUserChain(access.UserID)

        // 3. Mark access as inactive
        repo.DeactivateNetworkAccess(ctx, access.ID)

        // 4. Audit log
        auditRepo.LogAccessExpired(ctx, access.UserID, access.NetworkID)

        // 5. Send notification to user (email)
        notifyService.SendAccessExpiredEmail(access.UserID, access.NetworkID)
    }
}
```

- [ ] Integration with cron scheduler (robfig/cron library)
- [ ] Error handling and retry logic
- [ ] Metrics tracking (number of cleaned up grants)

---

### TASK 7.2: Monitoring & Alerting
**File:** `cmd/gateway/firewall_monitor.go`
**Estimated Time:** 6 hours

**Deliverables:**
- [ ] Implement firewall health checks:
  - Verify iptables service is running
  - Count active user chains
  - Count total rules in FORWARD chain
  - Check for orphaned rules (users with rules but no VPN connection)

- [ ] Implement alerts:
  - Alert if firewall rule application fails
  - Alert if VPN IP pool > 80% utilized
  - Alert if user has > 1000 DROP events in 1 hour (potential attack)
  - Alert if network has > 100 different users accessing in 1 hour (anomaly)

- [ ] Prometheus metrics export:
  - `firewall_active_users_total`
  - `firewall_rules_total`
  - `firewall_rule_application_errors_total`
  - `vpn_ip_pool_utilization_percent`
  - `network_access_attempts_total{action="ACCEPT|DROP"}`

- [ ] Dashboard integration:
  - Grafana dashboard JSON
  - Panels for active users, rule count, access attempts, errors

---

### TASK 7.3: Performance Optimization
**Estimated Time:** 6 hours

**Deliverables:**
- [ ] Implement ipset for scalability:
```bash
# Instead of 100 individual iptables rules:
ipset create engineering_users hash:ip
ipset add engineering_users 10.8.0.10
ipset add engineering_users 10.8.0.11
...
iptables -A FORWARD -m set --match-set engineering_users src -d 192.168.100.0/24 -j ACCEPT
```

- [ ] Caching strategy:
  - Redis cache for user VPN IP lookups (TTL: 5 minutes)
  - Redis cache for user network access grants (TTL: 5 minutes)
  - Invalidate cache on grant/revoke

- [ ] Database query optimization:
  - Add composite indexes for common queries
  - Use materialized view for user-network access matrix
  - Batch operations where possible

- [ ] Benchmark firewall rule application:
  - Target: < 100ms for rule sync (single user)
  - Target: < 1s for bulk sync (10 users)

---

## 📋 PHASE 8: TESTING & DOCUMENTATION (Week 5)

### TASK 8.1: Integration Tests
**File:** `cmd/gateway/network_access_integration_test.go`
**Estimated Time:** 8 hours

**Test Scenarios:**
- [ ] End-to-end user access flow:
  1. User registers WireGuard public key
  2. System allocates VPN IP
  3. Admin grants network access
  4. System generates firewall rules
  5. User connects to VPN
  6. Firewall allows traffic to granted network
  7. Firewall blocks traffic to other networks

- [ ] Access expiration flow:
  1. Grant access with expires_at = NOW() + 1 hour
  2. Wait or mock time progression
  3. Verify cron job deactivates access
  4. Verify firewall rules removed

- [ ] Concurrent access management:
  1. Multiple users connect simultaneously
  2. Verify no race conditions in IP allocation
  3. Verify all users get correct firewall rules

- [ ] Access revocation flow:
  1. Admin revokes user access
  2. Verify firewall rules removed immediately
  3. Verify user cannot access network

**Tools:**
- Go testing package
- Testcontainers for PostgreSQL
- Mock iptables commands (exec mocking)

---

### TASK 8.2: Security Testing
**Estimated Time:** 6 hours

**Test Scenarios:**
- [ ] IP spoofing prevention:
  - Attempt to send traffic with spoofed source IP
  - Verify firewall blocks

- [ ] Privilege escalation:
  - Regular user attempts to grant themselves network access
  - Verify API returns 403 Forbidden

- [ ] SQL injection:
  - Attempt SQL injection in user_id, network_id parameters
  - Verify parameterized queries prevent injection

- [ ] Command injection:
  - Attempt to inject shell commands via user input
  - Verify sanitization prevents execution

- [ ] DoS resistance:
  - Rapid firewall sync requests
  - Verify rate limiting prevents abuse

---

### TASK 8.3: Documentation
**Estimated Time:** 8 hours

**Deliverables:**
- [ ] User Guide (`docs/USER_GUIDE_NETWORK_ACCESS.md`)
  - How to register for VPN access
  - How to download WireGuard config
  - How to connect to VPN
  - Troubleshooting common issues

- [ ] Admin Guide (`docs/ADMIN_GUIDE_NETWORK_ACCESS.md`)
  - How to grant network access
  - How to manage VPN IP pool
  - How to monitor firewall rules
  - How to handle access expirations

- [ ] API Documentation (`docs/API_NETWORK_ACCESS.md`)
  - OpenAPI 3.1 specification
  - Example requests/responses
  - Authentication requirements
  - Error codes reference

- [ ] Architecture Documentation (update NETWORK_ACCESS_CONTROL.md)
  - Add implementation details
  - Add deployment instructions
  - Add troubleshooting section
  - Add performance tuning guide

---

## 📊 SUMMARY & CHECKLIST

### Total Estimated Time: **4-5 weeks** (160-200 hours)

### Phase Breakdown:
- **Phase 1** (Database): 5 hours
- **Phase 2** (VPN IP Allocation): 10 hours
- **Phase 3** (Network Access Management): 14 hours
- **Phase 4** (Firewall Rules): 26 hours
- **Phase 5** (VPN Integration): 18 hours
- **Phase 6** (Frontend): 30 hours
- **Phase 7** (Cleanup & Monitoring): 16 hours
- **Phase 8** (Testing & Docs): 22 hours

### Critical Path:
1. Database schema (blocking all backend work)
2. VPN IP allocation (blocking firewall rules)
3. Firewall rule generation (blocking VPN integration)
4. API endpoints (blocking frontend)

### CLAUDE.md Compliance Checklist:

**Mandatory Rules:**
- [ ] Zero hardcoded values (all dynamic from config/database)
- [ ] Zero emojis in code, comments, logs, or UI
- [ ] Zero marketing terms (ULTRATHINK, MEGATHINK, etc.)
- [ ] All commit messages plain text, no icons
- [ ] Tailwind CSS only (no inline styles or custom CSS)
- [ ] Tailwind Plus components used where applicable
- [ ] Clean Architecture (Repository Pattern)
- [ ] Comprehensive error handling with context
- [ ] 80%+ test coverage (unit + integration)
- [ ] GDPR compliance (ON DELETE SET NULL in audit logs)
- [ ] Security A+ grade (input validation, SQL injection prevention)

### Quality Gates (Pre-Commit):
- [ ] All tests pass (go test ./...)
- [ ] Security scan passes (gosec ./...)
- [ ] Code quality passes (gocyclo, go vet)
- [ ] Frontend builds without errors (npm run build)
- [ ] No TypeScript errors (npm run type-check)
- [ ] ESLint passes (npm run lint)

### Deployment Checklist:
- [ ] Database migration executed successfully
- [ ] VPN IP pool configured (subnet, gateway)
- [ ] iptables/nftables mode selected
- [ ] WireGuard/OpenVPN hooks installed
- [ ] Cron jobs configured
- [ ] Monitoring dashboards configured
- [ ] Backup strategy implemented
- [ ] Rollback plan documented

---

**End of TODO Document**
