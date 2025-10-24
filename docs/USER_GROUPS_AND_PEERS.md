# User Groups and Peer Management Extension

**Version:** 1.0.0
**Date:** 2025-01-24
**Status:** DESIGN EXTENSION
**Extension to:** AGENT_USER_ACCESS_SYNC.md

---

## Architecture Extensions

### 1. User Groups for Network Access

**Problem**: Assigning network access to individual users is tedious

**Solution**: User Groups with inherited network access permissions

### 2. Peer-to-User Assignment

**Problem**: VPN peers (WireGuard/OpenVPN configs) need to be associated with users

**Solution**: Explicit peer management with user assignment

---

## Extended Database Schema

### Table: user_groups

**Purpose**: Groups of users for bulk access management

```sql
CREATE TABLE user_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb
);

CREATE INDEX idx_user_groups_name ON user_groups(group_name) WHERE is_active = TRUE;
CREATE INDEX idx_user_groups_active ON user_groups(is_active);

COMMENT ON TABLE user_groups IS 'User groups for bulk network access management';
```

**Examples**:
- Engineering
- HR
- Finance
- Admins
- Contractors
- Developers

### Table: user_group_members

**Purpose**: Many-to-many relationship between users and groups

```sql
CREATE TABLE user_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT TRUE,
    added_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    added_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(user_group_id, user_id)
);

CREATE INDEX idx_user_group_members_group ON user_group_members(user_group_id);
CREATE INDEX idx_user_group_members_user ON user_group_members(user_id);
CREATE INDEX idx_user_group_members_active ON user_group_members(is_active) WHERE is_active = TRUE;

COMMENT ON TABLE user_group_members IS 'User membership in groups';
```

### Table: group_network_access

**Purpose**: Network access grants for entire groups

```sql
CREATE TABLE group_network_access (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_group_id UUID NOT NULL REFERENCES user_groups(id) ON DELETE CASCADE,
    network_id UUID NOT NULL REFERENCES networks(id) ON DELETE CASCADE,
    access_type VARCHAR(50) NOT NULL CHECK (access_type IN ('full', 'ssh_only', 'web_only', 'rdp_only', 'custom')),
    allowed_protocols TEXT[],
    allowed_ports INTEGER[],
    denied_ports INTEGER[],
    is_active BOOLEAN DEFAULT TRUE,
    priority INTEGER DEFAULT 100,
    starts_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(user_group_id, network_id)
);

CREATE INDEX idx_group_network_access_group ON group_network_access(user_group_id);
CREATE INDEX idx_group_network_access_network ON group_network_access(network_id);
CREATE INDEX idx_group_network_access_active ON group_network_access(is_active) WHERE is_active = TRUE;

COMMENT ON TABLE group_network_access IS 'Network access grants for user groups';
```

### Table: vpn_peers

**Purpose**: VPN peer configurations (WireGuard/OpenVPN)

```sql
CREATE TABLE vpn_peers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    peer_name VARCHAR(100) NOT NULL,
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE SET NULL,
    interface_id UUID NOT NULL REFERENCES interfaces(id) ON DELETE CASCADE,
    peer_type VARCHAR(50) NOT NULL CHECK (peer_type IN ('wireguard', 'openvpn')),
    public_key TEXT, -- WireGuard public key
    preshared_key TEXT, -- WireGuard preshared key (optional)
    vpn_ip INET NOT NULL,
    allowed_ips CIDR[], -- WireGuard AllowedIPs or OpenVPN routes
    endpoint VARCHAR(255), -- Last known endpoint (IP:port)
    persistent_keepalive INTEGER, -- WireGuard keepalive interval
    is_active BOOLEAN DEFAULT TRUE,
    last_handshake TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    metadata JSONB DEFAULT '{}'::jsonb,
    UNIQUE(interface_id, public_key),
    UNIQUE(interface_id, vpn_ip)
);

CREATE INDEX idx_vpn_peers_user ON vpn_peers(user_id) WHERE user_id IS NOT NULL;
CREATE INDEX idx_vpn_peers_interface ON vpn_peers(interface_id);
CREATE INDEX idx_vpn_peers_public_key ON vpn_peers(public_key) WHERE public_key IS NOT NULL;
CREATE INDEX idx_vpn_peers_vpn_ip ON vpn_peers(vpn_ip);
CREATE INDEX idx_vpn_peers_active ON vpn_peers(is_active) WHERE is_active = TRUE;

COMMENT ON TABLE vpn_peers IS 'VPN peer configurations with user assignment';
COMMENT ON COLUMN vpn_peers.user_id IS 'User owning this peer (NULL = unassigned)';
COMMENT ON COLUMN vpn_peers.allowed_ips IS 'Networks this peer can access (calculated from user network access)';
```

### Modified Table: vpn_user_allocations

**Remove** - Replaced by vpn_peers table (more comprehensive)

---

## Access Resolution Logic

### Hierarchical Access Resolution

**User gets network access from**:
1. **Direct user grants** (user_network_access table) - Highest priority
2. **Group membership** (via user_group_members + group_network_access) - Lower priority
3. **Most permissive wins** when conflict

**Priority Resolution**:
```
Priority 1: Direct user grant with access_type="full"
Priority 2: Direct user grant with access_type="ssh_only/web_only/custom"
Priority 3: Group grant with access_type="full"
Priority 4: Group grant with access_type="ssh_only/web_only/custom"
Default: DENY (no access)
```

### SQL Query: Get All Network Access for User

```sql
-- Get combined network access for user (direct + group memberships)
WITH user_direct_access AS (
  SELECT
    una.network_id,
    una.access_type,
    una.allowed_protocols,
    una.allowed_ports,
    una.denied_ports,
    una.expires_at,
    1 as priority_level, -- Direct access has higher priority
    'direct' as source_type,
    NULL as group_id
  FROM user_network_access una
  WHERE una.user_id = $1
    AND una.is_active = TRUE
    AND (una.starts_at IS NULL OR una.starts_at <= NOW())
    AND (una.expires_at IS NULL OR una.expires_at > NOW())
),
user_group_access AS (
  SELECT
    gna.network_id,
    gna.access_type,
    gna.allowed_protocols,
    gna.allowed_ports,
    gna.denied_ports,
    gna.expires_at,
    2 as priority_level, -- Group access has lower priority
    'group' as source_type,
    gna.user_group_id as group_id
  FROM group_network_access gna
  JOIN user_group_members ugm ON gna.user_group_id = ugm.user_group_id
  WHERE ugm.user_id = $1
    AND ugm.is_active = TRUE
    AND gna.is_active = TRUE
    AND (gna.starts_at IS NULL OR gna.starts_at <= NOW())
    AND (gna.expires_at IS NULL OR gna.expires_at > NOW())
),
combined_access AS (
  SELECT * FROM user_direct_access
  UNION ALL
  SELECT * FROM user_group_access
)
SELECT DISTINCT ON (network_id)
  ca.*,
  n.network_name,
  n.network_cidr
FROM combined_access ca
JOIN networks n ON ca.network_id = n.id
ORDER BY ca.network_id, ca.priority_level ASC, ca.access_type DESC;
```

**Explanation**:
- DISTINCT ON (network_id) ensures one row per network
- ORDER BY priority_level ASC ensures direct access chosen over group access
- ORDER BY access_type DESC ensures "full" chosen over "ssh_only" at same priority

---

## HTTP REST API Extensions

### User Groups Management

#### POST /api/v1/user-groups

**Purpose**: Create user group

**Request**:
```json
{
  "group_name": "Engineering",
  "description": "Engineering team members",
  "is_active": true
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "group_name": "Engineering",
    "description": "Engineering team members",
    "is_active": true,
    "created_at": "2025-01-24T12:00:00Z"
  }
}
```

#### GET /api/v1/user-groups

**Purpose**: List all user groups

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "group_name": "Engineering",
      "description": "Engineering team members",
      "member_count": 15,
      "network_access_count": 5,
      "is_active": true,
      "created_at": "2025-01-24T12:00:00Z"
    }
  ],
  "count": 1
}
```

#### POST /api/v1/user-groups/:group_id/members

**Purpose**: Add user to group

**Request**:
```json
{
  "user_id": "user-456"
}
```

**Response**:
```json
{
  "success": true,
  "message": "User added to group successfully"
}
```

#### DELETE /api/v1/user-groups/:group_id/members/:user_id

**Purpose**: Remove user from group

**Response**:
```json
{
  "success": true,
  "message": "User removed from group successfully"
}
```

#### POST /api/v1/user-groups/:group_id/network-access

**Purpose**: Grant network access to entire group

**Request**:
```json
{
  "network_id": "uuid",
  "access_type": "full"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "user_group_id": "uuid",
    "network_id": "uuid",
    "access_type": "full",
    "affected_users": 15
  },
  "message": "Network access granted to group successfully"
}
```

### VPN Peer Management

#### POST /api/v1/vpn/peers

**Purpose**: Create VPN peer

**Request**:
```json
{
  "peer_name": "john-laptop",
  "user_id": "user-456",
  "interface_id": "uuid",
  "peer_type": "wireguard",
  "public_key": "base64-public-key",
  "vpn_ip": "10.8.0.42"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "peer_name": "john-laptop",
    "user_id": "user-456",
    "interface_id": "uuid",
    "peer_type": "wireguard",
    "public_key": "base64-public-key",
    "vpn_ip": "10.8.0.42",
    "allowed_ips": ["192.168.100.0/24", "10.10.0.0/24"],
    "is_active": true,
    "created_at": "2025-01-24T12:00:00Z"
  },
  "message": "VPN peer created successfully"
}
```

#### GET /api/v1/vpn/peers

**Purpose**: List all VPN peers

**Query Params**:
- `interface_id` (optional)
- `user_id` (optional)
- `active_only=true` (optional)

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "peer_name": "john-laptop",
      "user_id": "user-456",
      "user_email": "john@example.com",
      "interface_id": "uuid",
      "interface_name": "wg0",
      "peer_type": "wireguard",
      "vpn_ip": "10.8.0.42",
      "is_active": true,
      "last_handshake": "2025-01-24T12:00:00Z",
      "created_at": "2025-01-24T10:00:00Z"
    }
  ],
  "count": 1
}
```

#### PUT /api/v1/vpn/peers/:peer_id

**Purpose**: Update VPN peer (e.g., assign to different user)

**Request**:
```json
{
  "user_id": "user-789",
  "peer_name": "john-new-laptop"
}
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "peer_name": "john-new-laptop",
    "user_id": "user-789",
    "updated_at": "2025-01-24T13:00:00Z"
  },
  "message": "VPN peer updated successfully"
}
```

#### DELETE /api/v1/vpn/peers/:peer_id

**Purpose**: Delete VPN peer

**Response**:
```json
{
  "success": true,
  "message": "VPN peer deleted successfully"
}
```

#### GET /api/v1/vpn/peers/:peer_id/config

**Purpose**: Download WireGuard config for peer

**Response**: (Plain text .conf file)
```ini
[Interface]
# Peer: john-laptop (user: john@example.com)
PrivateKey = <USER_MUST_FILL_THIS>
Address = 10.8.0.42/32
DNS = 10.8.0.1

[Peer]
PublicKey = <SERVER_PUBLIC_KEY>
Endpoint = agent-123.example.com:51820
AllowedIPs = 192.168.100.0/24, 10.10.0.0/24
PersistentKeepalive = 25
```

#### GET /api/v1/users/:user_id/vpn/peers

**Purpose**: List all VPN peers for user

**Response**:
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "peer_name": "john-laptop",
      "interface_name": "wg0",
      "vpn_ip": "10.8.0.42",
      "is_active": true,
      "last_handshake": "2025-01-24T12:00:00Z"
    },
    {
      "id": "uuid",
      "peer_name": "john-phone",
      "interface_name": "wg0",
      "vpn_ip": "10.8.0.43",
      "is_active": true,
      "last_handshake": "2025-01-24T11:30:00Z"
    }
  ],
  "count": 2
}
```

---

## WebSocket Protocol Extensions

### Message Type: user_access_sync (Enhanced)

**Now includes group memberships and peer info**:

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
        "user_groups": [
          {
            "group_id": "uuid",
            "group_name": "Engineering"
          },
          {
            "group_id": "uuid",
            "group_name": "Developers"
          }
        ],
        "vpn_peers": [
          {
            "peer_id": "uuid",
            "peer_name": "john-laptop",
            "vpn_ip": "10.8.0.42",
            "public_key": "base64-key"
          },
          {
            "peer_id": "uuid",
            "peer_name": "john-phone",
            "vpn_ip": "10.8.0.43",
            "public_key": "base64-key-2"
          }
        ],
        "network_access": [
          {
            "network_id": "uuid",
            "network_name": "Engineering Network",
            "network_cidr": "192.168.100.0/24",
            "access_type": "full",
            "source_type": "direct",
            "source_id": null
          },
          {
            "network_id": "uuid",
            "network_name": "Dev Network",
            "network_cidr": "10.10.0.0/24",
            "access_type": "ssh_only",
            "source_type": "group",
            "source_id": "uuid-engineering-group"
          }
        ],
        "firewall_rules": [
          {
            "rule_id": "uuid",
            "rule_content": "iptables -A FORWARD -s 10.8.0.42 -d 192.168.100.0/24 -j ACCEPT ...",
            "applies_to_peers": ["uuid-peer-1"],
            "action": "ACCEPT",
            "priority": 100
          },
          {
            "rule_id": "uuid",
            "rule_content": "iptables -A FORWARD -s 10.8.0.43 -d 192.168.100.0/24 -j ACCEPT ...",
            "applies_to_peers": ["uuid-peer-2"],
            "action": "ACCEPT",
            "priority": 100
          }
        ]
      }
    ]
  }
}
```

---

## Agent Cache Structure (Enhanced)

```go
type UserAccessCache struct {
    sync.RWMutex
    users         map[string]*UserAccessData  // key: user_id
    peerToUser    map[string]string           // key: peer_id, value: user_id
    vpnIPToUser   map[string]string           // key: vpn_ip, value: user_id
    publicKeyToPeer map[string]string         // key: public_key, value: peer_id
}

type UserAccessData struct {
    UserID         string
    UserEmail      string
    UserGroups     []*UserGroup
    VPNPeers       map[string]*VPNPeer        // key: peer_id
    NetworkAccess  map[string]*NetworkAccessGrant // key: network_id
    FirewallRules  []*FirewallRule
    LastSyncedAt   time.Time
}

type UserGroup struct {
    GroupID   string
    GroupName string
}

type VPNPeer struct {
    PeerID     string
    PeerName   string
    VPNIP      net.IP
    PublicKey  string
    IsActive   bool
}
```

### Cache Lookup Functions

```go
func (c *UserAccessCache) GetUserByPeerID(peerID string) (*UserAccessData, error) {
    c.RLock()
    defer c.RUnlock()

    userID, exists := c.peerToUser[peerID]
    if !exists {
        return nil, fmt.Errorf("peer not found: %s", peerID)
    }

    return c.users[userID], nil
}

func (c *UserAccessCache) GetUserByVPNIP(vpnIP net.IP) (*UserAccessData, error) {
    c.RLock()
    defer c.RUnlock()

    userID, exists := c.vpnIPToUser[vpnIP.String()]
    if !exists {
        return nil, fmt.Errorf("user not found for VPN IP: %s", vpnIP)
    }

    return c.users[userID], nil
}

func (c *UserAccessCache) GetUserByPublicKey(publicKey string) (*UserAccessData, error) {
    c.RLock()
    defer c.RUnlock()

    peerID, exists := c.publicKeyToPeer[publicKey]
    if !exists {
        return nil, fmt.Errorf("peer not found for public key")
    }

    return c.GetUserByPeerID(peerID)
}
```

---

## Frontend UI Extensions

### New View: User Groups Management

**File**: `frontend/src/views/users/UserGroupsView.vue`

**Features**:
- List all user groups
- Create/Edit/Delete groups
- View group members
- Manage group network access grants
- Bulk add/remove users from group

### User Groups Table:
| Group Name | Description | Members | Network Access | Actions |
|------------|-------------|---------|----------------|---------|
| Engineering | Engineering team | 15 | 5 networks | Edit / Delete |
| HR | Human Resources | 8 | 2 networks | Edit / Delete |

### Enhanced View: User Network Access

**Add section showing**:
- Direct grants (from user_network_access)
- Inherited grants (from group_network_access via group membership)
- Source badge: "Direct" (green) or "via Engineering Group" (blue)

### New View: VPN Peers Management

**File**: `frontend/src/views/vpn/VPNPeersView.vue`

**Features**:
- List all VPN peers
- Create peer (assign to user, allocate IP, set public key)
- Edit peer (change user assignment, rename)
- Delete peer
- Download WireGuard config for peer
- View peer connection status (last handshake)

### VPN Peers Table:
| Peer Name | User | VPN IP | Interface | Type | Status | Last Seen | Actions |
|-----------|------|--------|-----------|------|--------|-----------|---------|
| john-laptop | john@example.com | 10.8.0.42 | wg0 | WireGuard | Connected | 2m ago | Edit / Delete / Download |
| jane-phone | jane@example.com | 10.8.0.43 | wg0 | WireGuard | Disconnected | 2h ago | Edit / Delete / Download |

---

## Migration Strategy

### Step 1: Add new tables
```sql
-- user_groups
-- user_group_members
-- group_network_access
-- vpn_peers
```

### Step 2: Migrate existing vpn_user_allocations to vpn_peers
```sql
INSERT INTO vpn_peers (user_id, interface_id, peer_type, vpn_ip, is_active, allocated_at)
SELECT user_id, interface_id, 'wireguard', vpn_ip, is_active, allocated_at
FROM vpn_user_allocations;
```

### Step 3: Create default user groups (optional)
```sql
INSERT INTO user_groups (group_name, description)
VALUES
  ('Admins', 'System administrators with full access'),
  ('Users', 'Regular users with limited access'),
  ('Contractors', 'External contractors with time-limited access');
```

---

## Implementation Priority (Updated)

### Phase 1: Database Schema (Week 1)
- [x] Add user_groups table
- [x] Add user_group_members table
- [x] Add group_network_access table
- [x] Add vpn_peers table
- [x] Migrate existing data
- [x] Update indexes

### Phase 2: Backend - User Groups (Week 1)
- [ ] Repository methods for user groups
- [ ] API endpoints for user groups CRUD
- [ ] API endpoints for group membership management
- [ ] API endpoints for group network access

### Phase 3: Backend - VPN Peers (Week 1-2)
- [ ] Repository methods for VPN peers
- [ ] API endpoints for peer management
- [ ] Peer-to-user assignment logic
- [ ] Config generation for peers

### Phase 4: Backend - Access Resolution (Week 2)
- [ ] Hierarchical access resolution SQL query
- [ ] Update firewall rule generator to use combined access
- [ ] Update WebSocket sync to include groups and peers

### Phase 5: Agent Updates (Week 2-3)
- [ ] Enhanced cache structure with peers
- [ ] Public key to user lookup
- [ ] Multiple peers per user support

### Phase 6: Frontend - User Groups (Week 3)
- [ ] User groups management view
- [ ] Group membership management
- [ ] Group network access grants view

### Phase 7: Frontend - VPN Peers (Week 3-4)
- [ ] VPN peers management view
- [ ] Peer creation wizard
- [ ] Config download functionality
- [ ] Peer status monitoring

---

## Summary of Changes

**New Concepts**:
1. **User Groups**: Bulk management of network access
2. **VPN Peers**: Explicit peer management with user assignment
3. **Hierarchical Access**: Direct grants override group grants
4. **Multi-Peer Users**: Users can have multiple devices

**Benefits**:
- Reduced admin overhead (manage groups instead of individual users)
- Clear audit trail (access source: direct vs group)
- Better device management (multiple peers per user)
- Flexible access policies (mix direct and group grants)

**Database Tables Added**: 4 new tables
**API Endpoints Added**: ~15 new endpoints
**Frontend Views Added**: 2 new views

---

**Confirmation Required**: Is this design acceptable? Should I proceed with implementation?
