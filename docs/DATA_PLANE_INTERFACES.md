# Data Plane Access Control - Interface Specification

**Version:** 1.0.0
**Date:** 2025-01-24
**Status:** DESIGN VALIDATION
**Message Flow:** Agent <-> Gateway (WebSocket only) | Frontend -> Gateway (HTTP API)

---

## Message Flow Architecture Compliance

### Critical Rules:
1. **Agent <-> Gateway**: WebSocket ONLY (bidirectional)
2. **Frontend <-> Gateway**: HTTP REST API (JWT authenticated)
3. **Database Access**: Gateway ONLY (agents never touch DB)
4. **Firewall Rules**: Gateway applies locally (agents receive sync commands)

---

## 1. DATABASE SCHEMA INTERFACES

### Table: user_network_access

**Purpose**: Maps which users can access which networks

```sql
CREATE TABLE user_network_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full', 'ssh_only', 'web_only', 'rdp_only', 'custom')),
    allowed_protocols TEXT[], -- ['tcp', 'udp', 'icmp'] or NULL for all
    allowed_ports INTEGER[], -- [22, 80, 443] or NULL for all
    denied_ports INTEGER[], -- [3389, 23] explicitly blocked
    is_active BOOLEAN DEFAULT TRUE,
    priority INTEGER DEFAULT 100,
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(user_id, network_id)
);
```

### Table: vpn_user_allocations

**Purpose**: Tracks VPN IP allocations per user per interface

```sql
CREATE TABLE vpn_user_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interface_id UUID REFERENCES interfaces(id) ON DELETE CASCADE,
    vpn_ip INET NOT NULL,
    allocation_type VARCHAR(50) NOT NULL DEFAULT 'dynamic' CHECK (allocation_type IN ('static', 'dynamic')),
    is_active BOOLEAN DEFAULT TRUE,
    public_key TEXT, -- WireGuard public key
    last_handshake TIMESTAMPTZ,
    allocated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(interface_id, vpn_ip),
    UNIQUE(user_id, interface_id)
);
```

### Table: firewall_rules_cache

**Purpose**: Cache generated firewall rules for performance

```sql
CREATE TABLE firewall_rules_cache (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    agent_id VARCHAR(255), -- Which agent should apply this rule (NULL = gateway)
    rule_chain VARCHAR(100) NOT NULL, -- 'FORWARD', 'INPUT', 'OUTPUT'
    rule_type VARCHAR(50) NOT NULL CHECK (rule_type IN ('iptables', 'nftables')),
    rule_content TEXT NOT NULL,
    source_ip INET,
    destination_cidr CIDR,
    protocol VARCHAR(20),
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL CHECK (action IN ('ACCEPT', 'DROP', 'REJECT')),
    is_applied BOOLEAN DEFAULT FALSE,
    applied_at TIMESTAMPTZ,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    metadata JSONB DEFAULT '{}'::jsonb
);
```

### Table: network_access_audit_log

**Purpose**: Audit trail for network access attempts

```sql
CREATE TABLE network_access_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    agent_id VARCHAR(255), -- Which agent logged this
    source_ip INET NOT NULL,
    destination_ip INET NOT NULL,
    destination_network_id UUID REFERENCES networks(id) ON DELETE SET NULL,
    protocol VARCHAR(20),
    destination_port INTEGER,
    action VARCHAR(20) NOT NULL CHECK (action IN ('ACCEPT', 'DROP', 'REJECT')),
    bytes_sent BIGINT DEFAULT 0,
    bytes_received BIGINT DEFAULT 0,
    packets_sent BIGINT DEFAULT 0,
    packets_received BIGINT DEFAULT 0,
    connection_duration INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata JSONB DEFAULT '{}'::jsonb
);
```

---

## 2. WEBSOCKET MESSAGE PROTOCOL (Agent <-> Gateway)

### Message Type: firewall_rules_sync

**Direction**: Gateway -> Agent

**Purpose**: Send firewall rules to agent for application

**Payload Structure**:
```json
{
  "type": "firewall_rules_sync",
  "timestamp": "2025-01-24T12:00:00Z",
  "agent_id": "agent-123",
  "data": {
    "operation": "sync",
    "rules": [
      {
        "id": "uuid",
        "user_id": "user-456",
        "vpn_ip": "10.8.0.42",
        "rule_chain": "FORWARD",
        "rule_type": "iptables",
        "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment 'user:john network:engineering full'",
        "action": "ACCEPT",
        "priority": 100
      }
    ],
    "sync_mode": "atomic"
  }
}
```

**Response Structure**:
```json
{
  "type": "firewall_rules_sync_response",
  "timestamp": "2025-01-24T12:00:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "rules_applied": 15,
    "rules_failed": 0,
    "errors": [],
    "applied_at": "2025-01-24T12:00:01Z"
  }
}
```

### Message Type: vpn_user_connected

**Direction**: Agent -> Gateway

**Purpose**: Notify gateway when VPN user connects

**Payload Structure**:
```json
{
  "type": "vpn_user_connected",
  "timestamp": "2025-01-24T12:00:00Z",
  "agent_id": "agent-123",
  "data": {
    "user_id": "user-456",
    "vpn_ip": "10.8.0.42",
    "interface_id": "uuid-of-wireguard-interface",
    "public_key": "wireguard-public-key-base64",
    "endpoint": "1.2.3.4:51820",
    "connection_type": "wireguard"
  }
}
```

**Response Structure**:
```json
{
  "type": "vpn_user_connected_response",
  "timestamp": "2025-01-24T12:00:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "user_id": "user-456",
    "vpn_ip": "10.8.0.42",
    "firewall_rules": [
      {
        "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT ...",
        "action": "ACCEPT"
      }
    ],
    "allowed_networks": [
      {
        "network_id": "uuid",
        "network_cidr": "192.168.100.0/24",
        "network_name": "Engineering Network",
        "access_type": "full"
      }
    ]
  }
}
```

### Message Type: vpn_user_disconnected

**Direction**: Agent -> Gateway

**Purpose**: Notify gateway when VPN user disconnects

**Payload Structure**:
```json
{
  "type": "vpn_user_disconnected",
  "timestamp": "2025-01-24T12:30:00Z",
  "agent_id": "agent-123",
  "data": {
    "user_id": "user-456",
    "vpn_ip": "10.8.0.42",
    "interface_id": "uuid-of-wireguard-interface",
    "connection_duration": 1800,
    "bytes_sent": 1048576,
    "bytes_received": 2097152
  }
}
```

**Response Structure**:
```json
{
  "type": "vpn_user_disconnected_response",
  "timestamp": "2025-01-24T12:30:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "user_id": "user-456",
    "cleanup_rules": true,
    "release_ip": false
  }
}
```

### Message Type: network_access_log

**Direction**: Agent -> Gateway

**Purpose**: Send network access logs to gateway for audit

**Payload Structure**:
```json
{
  "type": "network_access_log",
  "timestamp": "2025-01-24T12:15:00Z",
  "agent_id": "agent-123",
  "data": {
    "logs": [
      {
        "user_id": "user-456",
        "source_ip": "10.8.0.42",
        "destination_ip": "192.168.100.50",
        "destination_network_id": "uuid",
        "protocol": "tcp",
        "destination_port": 22,
        "action": "ACCEPT",
        "bytes_sent": 1024,
        "bytes_received": 2048,
        "packets_sent": 10,
        "packets_received": 15,
        "connection_duration": 60,
        "timestamp": "2025-01-24T12:14:00Z"
      }
    ]
  }
}
```

**Response Structure**:
```json
{
  "type": "network_access_log_response",
  "timestamp": "2025-01-24T12:15:01Z",
  "agent_id": "agent-123",
  "data": {
    "success": true,
    "logs_received": 1,
    "logs_stored": 1
  }
}
```

---

## 3. HTTP REST API (Frontend <-> Gateway)

### 3.1 User Network Access Endpoints

#### POST /api/v1/users/:user_id/network-access

**Purpose**: Grant user access to network

**Authentication**: JWT required, Admin role

**Request Body**:
```json
{
  "network_id": "uuid",
  "access_type": "ssh_only",
  "allowed_protocols": ["tcp"],
  "allowed_ports": [22],
  "denied_ports": [],
  "starts_at": null,
  "expires_at": "2025-02-24T00:00:00Z"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "user-456",
    "network_id": "uuid",
    "access_type": "ssh_only",
    "allowed_protocols": ["tcp"],
    "allowed_ports": [22],
    "is_active": true,
    "expires_at": "2025-02-24T00:00:00Z",
    "created_at": "2025-01-24T12:00:00Z"
  },
  "message": "Network access granted successfully"
}
```

#### GET /api/v1/users/:user_id/network-access

**Purpose**: List user's network access grants

**Authentication**: JWT required

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user_id": "user-456",
      "network_id": "uuid",
      "network_name": "Engineering Network",
      "network_cidr": "192.168.100.0/24",
      "access_type": "full",
      "is_active": true,
      "expires_at": null,
      "created_at": "2025-01-24T12:00:00Z"
    }
  ],
  "count": 1
}
```

#### DELETE /api/v1/users/:user_id/network-access/:network_id

**Purpose**: Revoke user access to network

**Authentication**: JWT required, Admin role

**Response**:
```json
{
  "success": true,
  "message": "Network access revoked successfully"
}
```

### 3.2 VPN IP Allocation Endpoints

#### POST /api/v1/vpn/allocate

**Purpose**: Allocate VPN IP for user

**Authentication**: JWT required, Admin role

**Request Body**:
```json
{
  "user_id": "user-456",
  "interface_id": "uuid",
  "allocation_type": "static",
  "preferred_ip": "10.8.0.42"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_id": "user-456",
    "interface_id": "uuid",
    "vpn_ip": "10.8.0.42",
    "allocation_type": "static",
    "is_active": true,
    "allocated_at": "2025-01-24T12:00:00Z"
  },
  "message": "VPN IP allocated successfully"
}
```

#### GET /api/v1/vpn/users/:user_id/ip

**Purpose**: Get user's current VPN IP allocation

**Authentication**: JWT required

**Response**:
```json
{
  "success": true,
  "data": {
    "vpn_ip": "10.8.0.42",
    "interface_id": "uuid",
    "interface_name": "wg0",
    "allocation_type": "static",
    "last_handshake": "2025-01-24T12:00:00Z",
    "allocated_at": "2025-01-24T10:00:00Z"
  }
}
```

#### DELETE /api/v1/vpn/users/:user_id/ip

**Purpose**: Release user's VPN IP

**Authentication**: JWT required, Admin role

**Response**:
```json
{
  "success": true,
  "message": "VPN IP released successfully"
}
```

### 3.3 Firewall Management Endpoints

#### POST /api/v1/firewall/sync/:user_id

**Purpose**: Trigger firewall rules sync for user

**Authentication**: JWT required, Admin role

**Response**:
```json
{
  "success": true,
  "data": {
    "user_id": "user-456",
    "rules_generated": 5,
    "rules_applied": 5,
    "sync_timestamp": "2025-01-24T12:00:00Z"
  },
  "message": "Firewall rules synced successfully"
}
```

#### GET /api/v1/firewall/rules/:user_id

**Purpose**: Get current firewall rules for user

**Authentication**: JWT required, Admin role

**Response**:
```json
{
  "success": true,
  "data": {
    "user_id": "user-456",
    "vpn_ip": "10.8.0.42",
    "rules": [
      {
        "id": "uuid",
        "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT -m comment --comment 'user:john network:engineering full'",
        "destination_cidr": "192.168.100.0/24",
        "action": "ACCEPT",
        "is_applied": true,
        "generated_at": "2025-01-24T12:00:00Z"
      }
    ],
    "total_rules": 1
  }
}
```

#### POST /api/v1/firewall/test

**Purpose**: Test if user can access destination (dry-run)

**Authentication**: JWT required, Admin role

**Request Body**:
```json
{
  "user_id": "user-456",
  "destination_ip": "192.168.100.50",
  "protocol": "tcp",
  "port": 22
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "allowed": true,
    "matched_rule": {
      "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -p tcp --dport 22 -j ACCEPT",
      "network_name": "Engineering Network",
      "access_type": "ssh_only"
    },
    "explanation": "User has ssh_only access to Engineering Network (192.168.100.0/24)"
  }
}
```

### 3.4 Bulk Operations Endpoints

#### POST /api/v1/network-access/bulk-grant

**Purpose**: Grant network access to multiple users

**Authentication**: JWT required, Admin role

**Request Body**:
```json
{
  "user_ids": ["user-1", "user-2", "user-3"],
  "network_id": "uuid",
  "access_type": "full",
  "expires_at": null
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "total_users": 3,
    "grants_created": 3,
    "grants_failed": 0,
    "errors": []
  },
  "message": "Bulk network access granted successfully"
}
```

---

## 4. GATEWAY INTERNAL INTERFACES

### 4.1 Repository Layer

**File**: `cmd/gateway/network_access_repository.go`

```go
type NetworkAccessRepository struct {
    db *sql.DB
}

// User Network Access
func (r *NetworkAccessRepository) GrantNetworkAccess(ctx context.Context, grant *UserNetworkAccess) error
func (r *NetworkAccessRepository) RevokeNetworkAccess(ctx context.Context, userID string, networkID uuid.UUID) error
func (r *NetworkAccessRepository) ListUserNetworkAccess(ctx context.Context, userID string, activeOnly bool) ([]UserNetworkAccess, error)
func (r *NetworkAccessRepository) CheckUserCanAccessNetwork(ctx context.Context, userID string, networkID uuid.UUID) (bool, *UserNetworkAccess, error)
func (r *NetworkAccessRepository) FindExpiredAccessGrants(ctx context.Context) ([]UserNetworkAccess, error)

// VPN IP Allocation
func (r *NetworkAccessRepository) AllocateVPNIP(ctx context.Context, userID string, interfaceID uuid.UUID, allocationType string, preferredIP *net.IP) (*VPNAllocation, error)
func (r *NetworkAccessRepository) GetUserVPNIP(ctx context.Context, userID string, interfaceID uuid.UUID) (*VPNAllocation, error)
func (r *NetworkAccessRepository) ReleaseVPNIP(ctx context.Context, userID string, interfaceID uuid.UUID) error
func (r *NetworkAccessRepository) UpdateLastHandshake(ctx context.Context, userID string, interfaceID uuid.UUID) error

// Firewall Rules Cache
func (r *NetworkAccessRepository) CacheFirewallRules(ctx context.Context, userID string, rules []FirewallRule) error
func (r *NetworkAccessRepository) GetCachedRules(ctx context.Context, userID string) ([]FirewallRule, error)
func (r *NetworkAccessRepository) ClearCachedRules(ctx context.Context, userID string) error

// Audit Logging
func (r *NetworkAccessRepository) LogNetworkAccess(ctx context.Context, log *NetworkAccessLog) error
func (r *NetworkAccessRepository) GetAccessLogs(ctx context.Context, filters *AuditLogFilters) ([]NetworkAccessLog, error)
```

### 4.2 Firewall Service

**File**: `cmd/gateway/firewall_service.go`

```go
type FirewallService struct {
    repo       *NetworkAccessRepository
    wsManager  *WebSocketManager
    mode       string // "iptables" or "nftables"
}

// Rule Generation
func (s *FirewallService) GenerateRulesForUser(ctx context.Context, userID string) ([]FirewallRule, error)

// Rule Application (Gateway-local)
func (s *FirewallService) ApplyRulesLocal(ctx context.Context, rules []FirewallRule) error

// Rule Synchronization (to Agents via WebSocket)
func (s *FirewallService) SyncRulesToAgent(ctx context.Context, agentID string, rules []FirewallRule) error

// User Connect/Disconnect Handlers
func (s *FirewallService) HandleUserConnect(ctx context.Context, userID string, vpnIP net.IP, interfaceID uuid.UUID, agentID string) error
func (s *FirewallService) HandleUserDisconnect(ctx context.Context, userID string, interfaceID uuid.UUID, agentID string) error

// Testing
func (s *FirewallService) TestUserAccess(ctx context.Context, userID string, destIP net.IP, protocol string, port int) (bool, *FirewallRule, error)
```

### 4.3 Data Structures

```go
// UserNetworkAccess represents a user's access grant to a network
type UserNetworkAccess struct {
    ID               uuid.UUID      `json:"id"`
    UserID           string         `json:"user_id"`
    NetworkID        uuid.UUID      `json:"network_id"`
    AccessType       string         `json:"access_type"`
    AllowedProtocols []string       `json:"allowed_protocols,omitempty"`
    AllowedPorts     []int          `json:"allowed_ports,omitempty"`
    DeniedPorts      []int          `json:"denied_ports,omitempty"`
    IsActive         bool           `json:"is_active"`
    Priority         int            `json:"priority"`
    StartsAt         *time.Time     `json:"starts_at,omitempty"`
    ExpiresAt        *time.Time     `json:"expires_at,omitempty"`
    CreatedAt        time.Time      `json:"created_at"`
    UpdatedAt        time.Time      `json:"updated_at"`
    CreatedBy        *uuid.UUID     `json:"created_by,omitempty"`
    UpdatedBy        *uuid.UUID     `json:"updated_by,omitempty"`
    Metadata         map[string]any `json:"metadata,omitempty"`

    // Joined fields (from networks table)
    NetworkName      string         `json:"network_name,omitempty"`
    NetworkCIDR      string         `json:"network_cidr,omitempty"`
}

// VPNAllocation represents a VPN IP allocation
type VPNAllocation struct {
    ID             uuid.UUID  `json:"id"`
    UserID         string     `json:"user_id"`
    InterfaceID    uuid.UUID  `json:"interface_id"`
    VPNIP          net.IP     `json:"vpn_ip"`
    AllocationType string     `json:"allocation_type"`
    IsActive       bool       `json:"is_active"`
    PublicKey      string     `json:"public_key,omitempty"`
    LastHandshake  *time.Time `json:"last_handshake,omitempty"`
    AllocatedAt    time.Time  `json:"allocated_at"`
    ReleasedAt     *time.Time `json:"released_at,omitempty"`
    Metadata       map[string]any `json:"metadata,omitempty"`
}

// FirewallRule represents a generated firewall rule
type FirewallRule struct {
    ID              uuid.UUID  `json:"id"`
    UserID          string     `json:"user_id"`
    AgentID         string     `json:"agent_id,omitempty"`
    RuleChain       string     `json:"rule_chain"`
    RuleType        string     `json:"rule_type"`
    RuleContent     string     `json:"rule_content"`
    SourceIP        *net.IP    `json:"source_ip,omitempty"`
    DestinationCIDR string     `json:"destination_cidr,omitempty"`
    Protocol        string     `json:"protocol,omitempty"`
    DestinationPort *int       `json:"destination_port,omitempty"`
    Action          string     `json:"action"`
    Priority        int        `json:"priority"`
    IsApplied       bool       `json:"is_applied"`
    AppliedAt       *time.Time `json:"applied_at,omitempty"`
    GeneratedAt     time.Time  `json:"generated_at"`
    ExpiresAt       *time.Time `json:"expires_at,omitempty"`
}

// NetworkAccessLog represents an audit log entry
type NetworkAccessLog struct {
    ID                   uuid.UUID  `json:"id"`
    UserID               string     `json:"user_id,omitempty"`
    AgentID              string     `json:"agent_id,omitempty"`
    SourceIP             net.IP     `json:"source_ip"`
    DestinationIP        net.IP     `json:"destination_ip"`
    DestinationNetworkID *uuid.UUID `json:"destination_network_id,omitempty"`
    Protocol             string     `json:"protocol,omitempty"`
    DestinationPort      *int       `json:"destination_port,omitempty"`
    Action               string     `json:"action"`
    BytesSent            int64      `json:"bytes_sent"`
    BytesReceived        int64      `json:"bytes_received"`
    PacketsSent          int64      `json:"packets_sent"`
    PacketsReceived      int64      `json:"packets_received"`
    ConnectionDuration   *int       `json:"connection_duration,omitempty"`
    CreatedAt            time.Time  `json:"created_at"`
    Metadata             map[string]any `json:"metadata,omitempty"`
}
```

---

## 5. VALIDATION QUESTIONS

Bevor ich mit der Implementierung starte, bitte ich um Bestätigung:

### 5.1 Message Flow
- ✅ Agent <-> Gateway: Nur WebSocket, keine HTTP API calls von Agent
- ✅ Gateway -> Agent: firewall_rules_sync zum Pushen von Rules
- ✅ Agent -> Gateway: vpn_user_connected/disconnected Events
- ✅ Agent -> Gateway: network_access_log für Audit Trails
- ❓ **Frage**: Sollen Agents firewall rules selbst anwenden, oder nur Gateway?

### 5.2 Database Access
- ✅ Nur Gateway schreibt/liest Database
- ✅ Agents bekommen Daten via WebSocket Messages
- ✅ Agents senden Events zurück zu Gateway für DB-Speicherung

### 5.3 Firewall Rule Application
- **Option A**: Gateway wendet Rules lokal an (für Gateway-hosted VPN)
- **Option B**: Agents wenden Rules lokal an (für Agent-hosted VPN)
- **Option C**: Beide (Gateway für eigene VPN, Agents für Remote-VPN)
- ❓ **Frage**: Welche Option ist gewünscht?

### 5.4 VPN User Authentication
- ❓ **Frage**: Läuft WireGuard auf Gateway oder auf Agents?
- ❓ **Frage**: OpenVPN Integration erforderlich oder nur WireGuard?
- ❓ **Frage**: Sollen Users sich über Web-UI registrieren (Public Key Upload)?

### 5.5 Frontend Authentication
- ✅ JWT Token von /api/v1/auth/login
- ✅ Token in Authorization Header bei allen API Calls
- ✅ Admin role check für management operations
- ❓ **Frage**: Existing JWT middleware ok oder neue needed?

### 5.6 Prioritäten
- ❓ **Frage**: Soll ich mit Gateway-only Implementation starten (Phase 1-4)?
- ❓ **Frage**: Oder parallel auch Agent-Integration (Phase 5)?

Bitte bestätigen Sie die Schnittstellen oder geben Sie Änderungswünsche an, dann starte ich die Implementierung!
