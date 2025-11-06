# Routing Integration System Documentation

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Components](#components)
4. [Data Flow](#data-flow)
5. [API Reference](#api-reference)
6. [Configuration](#configuration)
7. [Peer Selection Algorithm](#peer-selection-algorithm)
8. [Testing Strategy](#testing-strategy)
9. [Troubleshooting](#troubleshooting)
10. [Performance Considerations](#performance-considerations)
11. [Security Considerations](#security-considerations)

---

## Overview

The Routing Integration System is a critical component of Privycs 2.0 that automatically synchronizes Route Assignments with WireGuard Peer AllowedIPs. This ensures that when administrators create or modify route assignments through the UI or API, the underlying WireGuard configuration is automatically updated without manual intervention.

### Key Features

- **Automatic Synchronization**: Route Assignments automatically sync to WireGuard peer AllowedIPs
- **Smart Peer Selection**: Three-tier algorithm for selecting the optimal peer for each route
- **Graceful Error Handling**: Continues syncing valid routes even when some fail
- **Agent Group Support**: Routes can target individual agents or agent groups
- **Override Capabilities**: Gateway and interface can be overridden per assignment
- **IPv4/IPv6 Support**: Full dual-stack routing support
- **Concurrent Safety**: Safe for concurrent sync operations
- **Comprehensive Testing**: 54+ tests covering unit, integration, and complex scenarios

### Problem Statement

Before this implementation, administrators had to:
1. Create Route Assignments in the database
2. Manually update WireGuard peer AllowedIPs
3. Manually restart WireGuard services
4. Deal with configuration drift between database and WireGuard

This system eliminates all manual steps and ensures configuration consistency.

---

## Architecture

### Clean Architecture Layers

The system follows Clean Architecture principles with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                     Presentation Layer                       │
│  (HTTP Handlers, API Endpoints, Frontend Components)        │
└────────────────────┬────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────────┐
│                   Application Layer                          │
│  (Use Cases, Business Logic, RoutingIntegrationManager)     │
└────────────────────┬────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────────┐
│                     Domain Layer                             │
│  (Entities, Value Objects, Domain Services)                  │
└────────────────────┬────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────────┐
│                 Infrastructure Layer                         │
│  (Database, External APIs, WireGuard Integration)           │
└─────────────────────────────────────────────────────────────┘
```

### Component Interaction

```
┌──────────────┐      ┌──────────────────────┐      ┌──────────────┐
│              │      │                      │      │              │
│  HTTP API    ├─────►│ RoutingIntegration  ├─────►│  PostgreSQL  │
│  Handlers    │      │     Manager          │      │  Database    │
│              │      │                      │      │              │
└──────────────┘      └──────────┬───────────┘      └──────────────┘
                                 │
                                 │
                      ┌──────────▼───────────┐
                      │                      │
                      │  WireGuard Peer      │
                      │  AllowedIPs Update   │
                      │                      │
                      └──────────────────────┘
```

---

## Components

### 1. RoutingIntegrationManager (Use Case Layer)

**Location**: `/internal/vpn-service/application/usecases/routing_integration_manager.go`

**Purpose**: Core business logic for synchronizing Route Assignments with WireGuard AllowedIPs.

**Key Methods**:

- `SyncRoutesWithWireGuardAllowedIPs(ctx, agentID)` - Sync all routes for an agent
- `SyncSingleRouteAssignment(ctx, assignment)` - Sync a single route assignment
- `RemoveRouteFromWireGuard(ctx, assignment)` - Remove a route from WireGuard
- `SyncAllRoutesForAllAgents(ctx)` - Full system sync (maintenance operation)

**Responsibilities**:
- Retrieve active route assignments from database
- Resolve destination CIDRs (from template or network catalog)
- Apply gateway/interface overrides
- Calculate and update peer AllowedIPs
- Handle errors gracefully
- Log all operations comprehensively

### 2. AllowedIPsCalculator (Use Case Layer)

**Location**: `/internal/vpn-service/application/usecases/allowed_ips_calculator.go`

**Purpose**: Calculate optimal AllowedIPs list for WireGuard peers based on route assignments.

**Key Method**:
- `CalculateAllowedIPsForPeer(existingAllowedIPs, routes, vpnIP)` - Calculate merged AllowedIPs

**Algorithm**:
1. Start with existing AllowedIPs
2. Add VPN IP (/32 for IPv4, /128 for IPv6) if not present
3. Add route destination CIDRs
4. Remove duplicates
5. Sort for consistency

**Features**:
- IPv4/IPv6 dual-stack support
- Duplicate removal
- Preserve VPN IP assignments
- Deterministic ordering

### 3. RoutingIntegrationRepository (Infrastructure Layer)

**Location**: `/cmd/gateway/routing_integration_repository.go`

**Purpose**: Database access layer implementing the RoutingRepository interface.

**Key Methods**:
- `GetActiveRouteAssignmentsForAgent(ctx, agentID)` - Get active assignments
- `GetRouteTemplateByID(ctx, templateID)` - Get route template details
- `UpdatePeerAllowedIPs(ctx, peerID, allowedIPs)` - Update peer configuration
- `MarkInterfaceForConfigUpdate(ctx, interfaceID)` - Trigger config regeneration
- `GetPeersForInterface(ctx, interfaceID)` - Get all peers on an interface
- `GetInterfaceByNameAndAgent(ctx, name, agentID)` - Find interface by name
- `GetNetworkByCIDR(ctx, cidr)` - Lookup network in catalog

**Database Queries**:
All queries use parameterized statements to prevent SQL injection. Complex queries use CTEs (Common Table Expressions) for readability.

### 4. HTTP API Handlers (Presentation Layer)

**Location**: `/cmd/gateway/routing_api_assignments.go`

**Purpose**: HTTP endpoints for route assignment CRUD operations.

**Key Handlers**:
- `handleCreateRouteAssignment` - Create new assignment + sync
- `handleUpdateRouteAssignment` - Update assignment + resync if needed
- `handleEnableRouteAssignment` - Enable assignment + sync to WireGuard
- `handleDisableRouteAssignment` - Disable assignment + remove from WireGuard
- `handleDeleteRouteAssignment` - Delete assignment + cleanup

**Integration Points**:
All handlers automatically trigger appropriate sync operations:
- Create → `performPostCreateActions()` → `syncRouteAssignmentToWireGuard()`
- Update → `performPostUpdateActions()` → conditional resync
- Enable → direct `syncRouteAssignmentToWireGuard()` call
- Disable → `performPreDisableActions()` → `removeRouteAssignmentFromWireGuard()`
- Delete → `performPreDeleteActions()` → cleanup

---

## Data Flow

### Creating a Route Assignment

```
1. User creates Route Assignment via API
   POST /api/v1/routing/assignments
   {
     "route_template_id": "uuid",
     "target_type": "agent",
     "agent_id": "agent-123",
     "enabled": true
   }

2. handleCreateRouteAssignment validates input
   - Check target_type is "agent" or "agent_group"
   - Verify required IDs are present
   - Validate UUID formats

3. Repository creates database record
   INSERT INTO route_assignments (...)

4. performPostCreateActions triggers sync
   - Calls syncRouteAssignmentToWireGuard()
   - If agent_id == "gateway", triggers kernel routing

5. RoutingIntegrationManager.SyncSingleRouteAssignment
   - Resolves destination CIDR
   - Gets route template details
   - Applies overrides (gateway, interface)
   - Finds target agents
   - Updates WireGuard peers

6. AllowedIPsCalculator merges CIDRs
   - Existing AllowedIPs + VPN IP + Route CIDR
   - Removes duplicates
   - Returns sorted list

7. Repository updates peer configuration
   UPDATE wireguard_peers SET allowed_ips = $1

8. Repository marks interface for config update
   UPDATE wireguard_interfaces SET needs_config_update = true

9. Success response to user
   HTTP 201 Created
   {
     "success": true,
     "data": { ... },
     "message": "Route assignment created successfully"
   }
```

### Peer Selection Flow

```
For each Route Assignment:
  ├─► Get Route Template (destination, gateway, interface)
  │
  ├─► Apply Overrides
  │   ├─ Override Gateway? Use override_gateway
  │   └─ Override Interface? Use override_interface
  │
  ├─► Find WireGuard Interface
  │   └─ Query: agent_id + interface_name
  │
  ├─► Get All Peers for Interface
  │
  ├─► Select Target Peer (3-tier algorithm)
  │   │
  │   ├─► Tier 1: Endpoint IP Match
  │   │   └─ Find peer where endpoint IP == gateway
  │   │
  │   ├─► Tier 2: VPN IP Match
  │   │   └─ Find peer where VPN IP == gateway
  │   │
  │   └─► Tier 3: Single Peer Fallback
  │       └─ If only 1 peer, use it
  │
  ├─► Calculate New AllowedIPs
  │   └─ AllowedIPsCalculator.CalculateAllowedIPsForPeer()
  │
  └─► Update Peer Configuration
      └─ UpdatePeerAllowedIPs(peerID, newAllowedIPs)
```

---

## API Reference

### Create Route Assignment

**Endpoint**: `POST /api/v1/routing/assignments`

**Request Body**:
```json
{
  "route_template_id": "550e8400-e29b-41d4-a716-446655440000",
  "target_type": "agent",
  "agent_id": "agent-123",
  "enabled": true,
  "override_gateway": "10.100.10.20",
  "override_interface": "wgRouter1"
}
```

**Response** (201 Created):
```json
{
  "success": true,
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "route_template_id": "550e8400-e29b-41d4-a716-446655440000",
    "target_type": "agent",
    "agent_id": "agent-123",
    "enabled": true,
    "override_gateway": "10.100.10.20",
    "override_interface": "wgRouter1",
    "created_at": "2025-11-06T10:00:00Z"
  },
  "message": "Route assignment created successfully"
}
```

### Update Route Assignment

**Endpoint**: `PUT /api/v1/routing/assignments/{id}`

**Request Body**: Same as Create

**Response** (200 OK): Same structure as Create

**Resync Trigger**: Changes to route_template_id, override_gateway, or override_interface trigger WireGuard resync.

### Enable Route Assignment

**Endpoint**: `POST /api/v1/routing/assignments/{id}/enable`

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Route assignment enabled successfully"
}
```

**Side Effects**:
- Sets enabled = true in database
- Syncs route to WireGuard AllowedIPs
- If gateway target, applies kernel routes

### Disable Route Assignment

**Endpoint**: `POST /api/v1/routing/assignments/{id}/disable`

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Route assignment disabled successfully"
}
```

**Side Effects**:
- Sets enabled = false in database
- Removes route from WireGuard AllowedIPs
- If gateway target, deletes kernel routes

### Delete Route Assignment

**Endpoint**: `DELETE /api/v1/routing/assignments/{id}`

**Response** (200 OK):
```json
{
  "success": true,
  "message": "Route assignment deleted successfully"
}
```

**Side Effects**:
- Deletes record from database
- Removes route from WireGuard AllowedIPs
- If gateway target, deletes kernel routes

---

## Configuration

### Route Template Configuration

Route templates define reusable routing configurations:

```sql
CREATE TABLE route_templates (
  id UUID PRIMARY KEY,
  template_name VARCHAR(255) NOT NULL,
  destination_cidr CIDR,
  destination_network_id UUID REFERENCES network_catalog(id),
  gateway INET NOT NULL,
  interface_name VARCHAR(15) NOT NULL,
  metric INTEGER DEFAULT 100,
  description TEXT,
  created_at TIMESTAMP DEFAULT NOW()
);
```

**Example Templates**:

```sql
-- Static CIDR template
INSERT INTO route_templates (template_name, destination_cidr, gateway, interface_name, metric)
VALUES ('Munich Office', '192.168.50.0/24', '10.100.10.20', 'wgRouter1', 100);

-- Network catalog reference
INSERT INTO route_templates (template_name, destination_network_id, gateway, interface_name, metric)
VALUES ('AWS VPC', 'network-catalog-uuid', '10.100.10.30', 'wgRouter2', 150);
```

### Route Assignment Configuration

```sql
CREATE TABLE route_assignments (
  id UUID PRIMARY KEY,
  route_template_id UUID REFERENCES route_templates(id) ON DELETE CASCADE,
  target_type VARCHAR(20) NOT NULL CHECK (target_type IN ('agent', 'agent_group')),
  agent_id VARCHAR(255),
  agent_group_id UUID REFERENCES agent_groups(id),
  override_gateway INET,
  override_interface VARCHAR(15),
  enabled BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

**Example Assignments**:

```sql
-- Agent target
INSERT INTO route_assignments (route_template_id, target_type, agent_id, enabled)
VALUES ('template-uuid', 'agent', 'agent-123', true);

-- Agent group target with overrides
INSERT INTO route_assignments (
  route_template_id, target_type, agent_group_id,
  override_gateway, override_interface, enabled
)
VALUES (
  'template-uuid', 'agent_group', 'group-uuid',
  '10.100.10.50', 'wgCustom', true
);
```

---

## Peer Selection Algorithm

### Three-Tier Matching Strategy

The system uses a sophisticated three-tier algorithm to select the optimal peer for each route:

#### Tier 1: Endpoint IP Match (Highest Priority)

Matches the gateway IP against peer endpoint IPs. This is the most reliable method as endpoints are externally routable addresses.

```go
// Example: Gateway 203.0.113.20 matches peer endpoint
Peer {
  ID: "peer-123",
  Endpoint: "203.0.113.20:51820",
  VPNIPv4: "10.8.0.5"
}
// MATCHED: Endpoint IP 203.0.113.20 == Gateway 203.0.113.20
```

#### Tier 2: VPN IP Match (Medium Priority)

Matches the gateway IP against peer VPN IPs. Useful for internal routing within the VPN network.

```go
// Example: Gateway 10.8.0.10 matches peer VPN IP
Peer {
  ID: "peer-456",
  Endpoint: "192.0.2.50:51820",
  VPNIPv4: "10.8.0.10"
}
// MATCHED: VPN IP 10.8.0.10 == Gateway 10.8.0.10
```

#### Tier 3: Single Peer Fallback (Lowest Priority)

If only one peer exists on the interface, use it by default. This handles simple single-peer scenarios.

```go
// Example: Interface has only one peer
Interface {
  ID: "iface-123",
  Name: "wg0",
  Peers: [
    Peer { ID: "peer-789", VPNIPv4: "10.8.0.15" }
  ]
}
// MATCHED: Single peer fallback
```

### Error Handling

If no peer matches:
```
WARNING: No peer found for gateway 10.100.10.99 on interface wg0 for agent agent-123
```

The system logs a warning and continues with other routes (graceful degradation).

---

## Testing Strategy

### Test Coverage

The system has comprehensive test coverage across multiple dimensions:

**Total Tests**: 54+ tests
- Unit Tests: 17 tests (RoutingIntegrationManager, AllowedIPsCalculator)
- Integration Tests: 29 tests (Gateway integration, API handlers, Repository)
- Complex Scenarios: 8 tests (Multi-route, concurrent, error recovery)

### Unit Tests

**File**: `/internal/vpn-service/application/usecases/routing_integration_manager_test.go`

**Coverage**:
- Single agent route sync
- Agent group route sync (multiple agents)
- Destination CIDR resolution (template vs network catalog)
- Gateway/interface override handling
- Error handling for invalid data
- Peer selection algorithm verification

**Example**:
```go
func TestSyncRoutesWithWireGuardAllowedIPs_SingleAgent(t *testing.T) {
  // Setup mock repository
  mockRepo := NewMockRoutingRepository()

  // Define test data
  mockRepo.assignments = []RouteAssignment{...}
  mockRepo.templates = map[string]*RouteTemplate{...}

  // Execute
  manager := NewRoutingIntegrationManager(mockRepo)
  err := manager.SyncRoutesWithWireGuardAllowedIPs(ctx, "agent-1")

  // Verify
  assert.NoError(t, err)
  assert.Equal(t, expected, actual)
}
```

### Integration Tests

**Files**:
- `/cmd/gateway/routing_integration_repository_test.go`
- `/cmd/gateway/routing_wireguard_sync_test.go`
- `/cmd/gateway/routing_api_assignments_integration_test.go`

**Coverage**:
- Domain model conversion (RouteAssignment → UsecaseRouteAssignment)
- Input validation (target_type, agent_id, agent_group_id)
- Change detection (shouldResyncWireGuard logic)
- Context handling (timeout, cancellation)
- UUID validation and parsing
- PostgreSQL array handling (pq.StringArray)
- SQL injection prevention (parameterized queries)

### Complex Scenario Tests

**File**: `/internal/vpn-service/application/usecases/routing_integration_complex_scenarios_test.go`

**Scenarios**:

1. **Multiple Routes to Same Destination**: Verifies handling when two templates route to the same network
2. **Peer Selection with Multiple Peers**: Tests all three tiers of peer selection algorithm
3. **Agent Group Dynamic Membership**: Tests routing to dynamically changing agent groups
4. **Concurrent Route Syncs**: Verifies thread safety with 10 concurrent sync operations
5. **Error Recovery**: Tests graceful handling when some routes fail (continues with valid ones)
6. **Route Removal and Re-addition**: Tests idempotency of add/remove operations
7. **IPv4 and IPv6 Mixed Routes**: Verifies dual-stack routing support

### Running Tests

```bash
# All routing integration tests
go test ./internal/vpn-service/application/usecases/ -v

# Specific test suites
go test ./internal/vpn-service/application/usecases/ -v -run TestRoutingIntegrationManager
go test ./internal/vpn-service/application/usecases/ -v -run TestComplexScenario
go test ./cmd/gateway/ -v -run TestRouting

# With coverage
go test ./internal/vpn-service/application/usecases/ -v -cover
go test ./cmd/gateway/ -v -cover -coverprofile=coverage.out
go tool cover -html=coverage.out
```

---

## Troubleshooting

### Common Issues and Solutions

#### Issue: Routes not syncing to WireGuard

**Symptoms**:
- Route assignments created successfully
- No changes to peer AllowedIPs
- No error messages in logs

**Diagnosis**:
```bash
# Check logs for sync operations
grep "Synced peer" /var/log/privycs-gateway.log

# Check if routes were skipped
grep "WARNING.*No peer found" /var/log/privycs-gateway.log
```

**Solutions**:
1. Verify gateway IP matches a peer (endpoint or VPN IP)
2. Check interface name is correct
3. Ensure peer exists on the specified interface
4. Verify route assignment is enabled

#### Issue: Peer selection not working

**Symptoms**:
- Warning: "No peer found for gateway X on interface Y"
- Routes assigned to wrong peer

**Diagnosis**:
```bash
# Check peer configuration
psql -c "SELECT id, endpoint, vpn_ipv4, vpn_ipv6 FROM wireguard_peers WHERE interface_id = 'interface-uuid';"

# Check route template gateway
psql -c "SELECT gateway, interface_name FROM route_templates WHERE id = 'template-uuid';"
```

**Solutions**:
1. Ensure gateway IP matches peer endpoint or VPN IP
2. If using endpoint match, verify peer endpoint is set correctly
3. If using VPN IP match, check peer VPN IP assignment
4. Consider using single peer per interface for simplicity

#### Issue: Database constraint violations

**Symptoms**:
- Error: "violates check constraint"
- Failed to create route assignment

**Diagnosis**:
```bash
# Check target_type constraint
psql -c "SELECT target_type, agent_id, agent_group_id FROM route_assignments WHERE id = 'assignment-uuid';"
```

**Solutions**:
1. Ensure target_type is either "agent" or "agent_group"
2. If target_type = "agent", provide agent_id
3. If target_type = "agent_group", provide agent_group_id
4. Don't provide both agent_id and agent_group_id

#### Issue: Performance degradation with many routes

**Symptoms**:
- Slow API responses
- Timeout errors during sync operations
- High database CPU usage

**Diagnosis**:
```bash
# Check number of active assignments
psql -c "SELECT COUNT(*) FROM route_assignments WHERE enabled = true;"

# Check slow queries
psql -c "SELECT query, calls, total_time FROM pg_stat_statements ORDER BY total_time DESC LIMIT 10;"
```

**Solutions**:
1. Add database indexes on frequently queried columns
2. Implement caching for route templates
3. Batch peer updates in transactions
4. Consider async processing for large operations

### Debugging Tips

**Enable Detailed Logging**:
```go
// Set log level to DEBUG in main.go
logger.SetLevel(log.DebugLevel)
```

**Monitor Sync Operations**:
```bash
# Watch sync operations in real-time
tail -f /var/log/privycs-gateway.log | grep "Sync"
```

**Database Query Analysis**:
```sql
-- Check active assignments per agent
SELECT agent_id, COUNT(*) as route_count
FROM route_assignments
WHERE enabled = true AND target_type = 'agent'
GROUP BY agent_id
ORDER BY route_count DESC;

-- Check peer AllowedIPs
SELECT p.id, p.endpoint, p.vpn_ipv4, array_length(p.allowed_ips, 1) as cidr_count
FROM wireguard_peers p
ORDER BY cidr_count DESC;
```

---

## Performance Considerations

### Optimization Strategies

#### 1. Batch Operations

Instead of syncing one route at a time, sync all routes for an agent:

```go
// GOOD: Batch sync
err := manager.SyncRoutesWithWireGuardAllowedIPs(ctx, agentID)

// AVOID: Individual sync in loop
for _, assignment := range assignments {
  err := manager.SyncSingleRouteAssignment(ctx, assignment)
}
```

#### 2. Database Connection Pooling

Configure optimal pool settings:

```go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

#### 3. Transaction Usage

Group related updates in transactions:

```go
tx, err := repo.db.BeginTx(ctx, nil)
defer tx.Rollback()

// Multiple updates
tx.Exec("UPDATE wireguard_peers SET allowed_ips = $1 WHERE id = $2", ...)
tx.Exec("UPDATE wireguard_interfaces SET needs_config_update = true WHERE id = $1", ...)

tx.Commit()
```

#### 4. Caching Strategy

Cache frequently accessed data:

```go
// Route templates (rarely change)
templateCache := cache.New(15*time.Minute, 30*time.Minute)

// Network catalog (static data)
networkCache := cache.New(1*time.Hour, 2*time.Hour)
```

### Performance Benchmarks

**Target Metrics** (per sync operation):
- Single agent sync: < 100ms
- Agent group sync (10 agents): < 500ms
- Full system sync (100 agents): < 5 seconds

**Database Query Performance**:
- GetActiveRouteAssignmentsForAgent: < 50ms
- UpdatePeerAllowedIPs: < 20ms
- GetRouteTemplateByID: < 10ms (cached)

### Scalability Limits

**Recommended Limits**:
- Max routes per agent: 100
- Max peers per interface: 50
- Max concurrent sync operations: 10
- Max route assignments system-wide: 10,000

---

## Security Considerations

### SQL Injection Prevention

All database queries use parameterized statements:

```go
// SECURE: Parameterized query
query := `SELECT * FROM route_assignments WHERE agent_id = $1`
rows, err := repo.db.QueryContext(ctx, query, agentID)

// NEVER DO THIS: String concatenation
query := fmt.Sprintf("SELECT * FROM route_assignments WHERE agent_id = '%s'", agentID)
```

### Input Validation

All API inputs are validated before processing:

```go
func validateRouteAssignmentInput(assignment *RouteAssignment) error {
  if assignment.TargetType != "agent" && assignment.TargetType != "agent_group" {
    return fmt.Errorf("target_type must be 'agent' or 'agent_group'")
  }
  // Additional validation...
}
```

### Authorization Checks

**TODO**: Implement RBAC checks:
```go
// Before creating assignment
if !user.HasPermission("routing:assignments:create") {
  return ErrUnauthorized
}

// Before syncing to WireGuard
if !user.CanAccessAgent(agentID) {
  return ErrForbidden
}
```

### Audit Logging

All operations are logged for audit trails:

```go
log.Printf("INFO: User %s created route assignment %s for agent %s", userID, assignmentID, agentID)
log.Printf("INFO: Synced route assignment %s to peer %s", assignmentID, peerID)
log.Printf("WARNING: Failed to sync route assignment %s: %v", assignmentID, err)
```

### Sensitive Data Handling

- Gateway IPs: Public information, no masking needed
- Peer endpoints: Logged for debugging, consider masking in production
- VPN IPs: Internal addresses, minimal security concern
- Database credentials: Stored in environment variables, never logged

---

## Future Enhancements

### Planned Features

1. **Real-time WebSocket Updates**: Push route sync status to frontend
2. **Route Assignment Templates**: Predefined assignment patterns
3. **Conflict Detection**: Warn about overlapping CIDRs
4. **Route Priority System**: Control route preference with metrics
5. **A/B Testing**: Blue-green deployments for route changes
6. **Automated Rollback**: Revert failed route assignments
7. **Metric Collection**: Prometheus metrics for sync operations
8. **Health Checks**: Verify route reachability post-sync

### API Enhancements

1. **Bulk Operations API**: Create/update/delete multiple assignments
2. **Dry-Run Mode**: Preview changes before applying
3. **Validation API**: Check assignment validity before creation
4. **Import/Export**: JSON/YAML configuration import
5. **Terraform Provider**: Infrastructure as Code support

---

## Appendix

### Database Schema

Complete schema for routing integration tables:

```sql
-- Route Templates
CREATE TABLE route_templates (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  template_name VARCHAR(255) NOT NULL,
  destination_cidr CIDR,
  destination_network_id UUID REFERENCES network_catalog(id),
  gateway INET NOT NULL,
  interface_name VARCHAR(15) NOT NULL,
  metric INTEGER DEFAULT 100,
  description TEXT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT check_destination CHECK (
    (destination_cidr IS NOT NULL AND destination_network_id IS NULL) OR
    (destination_cidr IS NULL AND destination_network_id IS NOT NULL)
  )
);

-- Route Assignments
CREATE TABLE route_assignments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  route_template_id UUID REFERENCES route_templates(id) ON DELETE CASCADE,
  target_type VARCHAR(20) NOT NULL CHECK (target_type IN ('agent', 'agent_group')),
  agent_id VARCHAR(255),
  agent_group_id UUID REFERENCES agent_groups(id),
  override_gateway INET,
  override_interface VARCHAR(15),
  enabled BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  CONSTRAINT check_target CHECK (
    (target_type = 'agent' AND agent_id IS NOT NULL AND agent_group_id IS NULL) OR
    (target_type = 'agent_group' AND agent_group_id IS NOT NULL AND agent_id IS NULL)
  )
);

-- Indexes for performance
CREATE INDEX idx_route_assignments_agent ON route_assignments(agent_id) WHERE enabled = true;
CREATE INDEX idx_route_assignments_group ON route_assignments(agent_group_id) WHERE enabled = true;
CREATE INDEX idx_route_assignments_template ON route_assignments(route_template_id);
CREATE INDEX idx_route_templates_network ON route_templates(destination_network_id);
```

### Configuration Examples

**Environment Variables**:
```bash
# Database
DATABASE_URL=postgresql://user:pass@localhost:5432/privycs
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# Routing Integration
ROUTING_SYNC_ENABLED=true
ROUTING_SYNC_TIMEOUT=30s
ROUTING_BATCH_SIZE=50
```

**systemd Service**:
```ini
[Unit]
Description=Privycs Gateway Service
After=network.target postgresql.service

[Service]
Type=simple
User=privycs
WorkingDirectory=/opt/privycs
ExecStart=/opt/privycs/bin/gateway
Restart=on-failure
RestartSec=5s

Environment=DATABASE_URL=postgresql://...
Environment=ROUTING_SYNC_ENABLED=true

[Install]
WantedBy=multi-user.target
```

---

**Document Version**: 1.0.0
**Last Updated**: 2025-11-06
**Maintained By**: Privycs Development Team
**Related Documents**:
- PHASE_5.5_IMPLEMENTATION_PLAN.md
- SPECIFICATION.md
- API_DOCUMENTATION.md
