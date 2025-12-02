# Active Shields Visualization - Gateway Integration Instructions

## Files Created

1. **`cmd/gateway/websocket_shield_handler.go`** (227 lines)
   - `handleOverlayShieldMetrics()` - processes shield metrics from agent
   - `upsertShieldConnection()` - database upsert with ON CONFLICT
   - `broadcastShieldUpdate()` - WebSocket broadcast to frontend clients
   - Helper functions for safe type extraction

2. **`cmd/gateway/shield_api.go`** (527 lines)
   - `HandleGetActiveShields()` - GET /api/v1/vpn/overlay/active-shields
   - `HandleGetShieldDetails()` - GET /api/v1/vpn/overlay/shields/{peer_id}
   - `HandleChangeShieldExit()` - POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit
   - `HandleGetExitPoints()` - GET /api/v1/vpn/overlay/exit-points
   - `HandleGetShieldStats()` - GET /api/v1/vpn/overlay/shield-stats
   - `calculateShieldStats()` - statistics calculation helper
   - Data types: `ShieldConnection`, `ExitPoint`

3. **`cmd/gateway/shield_api_routes.go`** (37 lines)
   - `registerShieldRoutes()` - register all routes with JWT middleware

## Integration Steps

### Step 1: Add WebSocket Message Handler

**File:** `cmd/gateway/websocket_message_router.go`

Add the following case to the `processAgentMessage()` switch statement (around line 150):

```go
case "overlay_shield_metrics":
	// Agent sends shield connection metrics
	logger.Debug("Received overlay_shield_metrics from agent %s", agent.ID)
	g.handleOverlayShieldMetrics(agent, msg)
```

**Location:** After the `case "system_activity_event":` block, before `default:`.

### Step 2: Register Shield Routes

**File:** `cmd/gateway/gateway_core.go`

Add the following line to the `registerAllRoutes()` function (around line 108):

```go
// Active Shields visualization API
g.registerShieldRoutes(router, authMiddleware)
```

**Location:** After the `g.registerOpenVPNRoutes(router)` line.

### Step 3: Update Endpoint Logging

**File:** `cmd/gateway/gateway_core.go`

Add the following line to the `logRegisteredEndpoints()` function (around line 127):

```go
log.Println("Active Shields API endpoints registered (Overlay Client Visualization)")
```

**Location:** After the OpenVPN log line.

## API Endpoints Summary

All endpoints require JWT authentication via `Authorization: Bearer <token>` header.

### 1. GET /api/v1/vpn/overlay/active-shields
**Description:** Get all active shield connections with optional filters

**Query Parameters:**
- `interface` (optional) - Filter by interface name
- `policy` (optional) - Filter by routing policy (geo, latency, manual, round_robin)
- `max_latency` (optional) - Filter by maximum latency in ms

**Response:**
```json
{
  "status": "success",
  "shields": [
    {
      "id": 1,
      "peer_id": 123,
      "peer_name": "client-laptop",
      "client_ip": "10.8.0.5",
      "client_country_code": "US",
      "client_latitude": 37.7749,
      "client_longitude": -122.4194,
      "exit_peer_id": 456,
      "exit_peer_name": "NL-AMS-001",
      "exit_country_code": "NL",
      "exit_latitude": 52.3702,
      "exit_longitude": 4.8952,
      "latency_ms": 45.3,
      "connection_status": "active",
      "routing_policy": "geo",
      "latency_quality": "excellent"
    }
  ],
  "count": 15,
  "stats": {
    "total_active": 15,
    "countries": 8,
    "avg_latency_ms": 67.2,
    "latency_excellent": 8,
    "latency_good": 5,
    "latency_acceptable": 2,
    "latency_poor": 0
  },
  "timestamp": 1701465600
}
```

### 2. GET /api/v1/vpn/overlay/shields/{peer_id}
**Description:** Get detailed information for specific shield connection

**Response:**
```json
{
  "status": "success",
  "shield": {
    "id": 1,
    "peer_id": 123,
    "peer_name": "client-laptop",
    "interface_name": "wgShield1",
    "client_ip": "10.8.0.5",
    "exit_peer_name": "NL-AMS-001",
    "latency_ms": 45.3,
    "bandwidth_up_mbps": 2.5,
    "bandwidth_down_mbps": 8.3,
    "connected_at": "2024-12-01T10:30:00Z",
    "last_handshake": "2024-12-01T12:45:00Z"
  }
}
```

### 3. POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit
**Description:** Change the exit point for a specific overlay client

**Request Body:**
```json
{
  "new_exit_peer_id": 789,
  "reason": "manual"
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Exit point changed successfully",
  "new_exit_name": "DE-FRA-002",
  "peer_id": "123"
}
```

### 4. GET /api/v1/vpn/overlay/exit-points
**Description:** Get all available VPN exit points with statistics

**Response:**
```json
{
  "status": "success",
  "exit_points": [
    {
      "id": 456,
      "peer_name": "NL-AMS-001",
      "agent_id": "agent-nl-001",
      "country_code": "NL",
      "country_name": "Netherlands",
      "city": "Amsterdam",
      "latitude": 52.3702,
      "longitude": 4.8952,
      "active_clients": 8,
      "avg_latency_ms": 45.2,
      "status": "online"
    }
  ],
  "count": 12
}
```

### 5. GET /api/v1/vpn/overlay/shield-stats
**Description:** Get statistics for all active shields

**Response:**
```json
{
  "status": "success",
  "stats": {
    "total_active": 15,
    "countries": 8,
    "avg_latency_ms": 67.2,
    "latency_excellent": 8,
    "latency_good": 5,
    "latency_acceptable": 2,
    "latency_poor": 0
  },
  "timestamp": 1701465600
}
```

## WebSocket Real-time Updates

### Incoming from Agent

**Message Type:** `overlay_shield_metrics`

**Data Structure:**
```json
{
  "type": "overlay_shield_metrics",
  "data": {
    "agent_id": "agent-001",
    "timestamp": 1701465600,
    "connections": [
      {
        "peer_id": 123,
        "peer_name": "client-laptop",
        "peer_public_key": "...",
        "interface_id": 5,
        "client_ip": "10.8.0.5",
        "client_country_code": "US",
        "client_latitude": 37.7749,
        "client_longitude": -122.4194,
        "exit_peer_id": 456,
        "exit_peer_name": "NL-AMS-001",
        "exit_country_code": "NL",
        "exit_latitude": 52.3702,
        "exit_longitude": 4.8952,
        "latency_ms": 45.3,
        "connection_status": "active",
        "routing_policy": "geo",
        "routing_via": "wgShield1 -> NL-AMS-001"
      }
    ],
    "count": 1
  }
}
```

### Outgoing to Frontend Clients

**Message Type:** `overlay_shield_update`

**Data Structure:**
```json
{
  "type": "overlay_shield_update",
  "data": {
    "agent_id": "agent-001",
    "connections": [...],
    "count": 1,
    "timestamp": 1701465600
  }
}
```

## Database Dependencies

The implementation expects the following database table to exist:

### Table: `overlay_shield_connections`

```sql
CREATE TABLE overlay_shield_connections (
    id SERIAL PRIMARY KEY,

    -- Client Identification
    peer_id INTEGER NOT NULL REFERENCES wireguard_peers(id),
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id),
    agent_id VARCHAR(255) NOT NULL,
    peer_name VARCHAR(255),
    peer_public_key TEXT NOT NULL,

    -- Client Location
    client_ip INET NOT NULL,
    client_country_code CHAR(2),
    client_country_name VARCHAR(100),
    client_city VARCHAR(100),
    client_latitude DECIMAL(10, 8),
    client_longitude DECIMAL(11, 8),

    -- Exit Point Information
    exit_peer_id INTEGER REFERENCES wireguard_peers(id),
    exit_interface_id INTEGER REFERENCES wireguard_interfaces(id),
    exit_agent_id VARCHAR(255),
    exit_peer_name VARCHAR(255),
    exit_country_code CHAR(2),
    exit_country_name VARCHAR(100),
    exit_city VARCHAR(100),
    exit_latitude DECIMAL(10, 8),
    exit_longitude DECIMAL(11, 8),

    -- Connection Metrics
    connection_status VARCHAR(50) DEFAULT 'active',
    latency_ms DECIMAL(10, 2),
    bandwidth_up_mbps DECIMAL(10, 2),
    bandwidth_down_mbps DECIMAL(10, 2),
    packet_loss_percent DECIMAL(5, 2),

    -- Routing Information
    routing_policy VARCHAR(50),
    routing_via VARCHAR(255),

    -- Timestamps
    connected_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_handshake TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_active_connection UNIQUE (peer_id, exit_peer_id)
);

CREATE INDEX idx_shield_connections_status ON overlay_shield_connections(connection_status);
CREATE INDEX idx_shield_connections_agent ON overlay_shield_connections(agent_id);
CREATE INDEX idx_shield_connections_updated ON overlay_shield_connections(updated_at);
CREATE INDEX idx_shield_connections_latency ON overlay_shield_connections(latency_ms);
```

## Testing

### Manual API Testing

```bash
# Get authentication token
TOKEN=$(curl -s -X POST http://localhost:8090/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"Testuser007#"}' | jq -r '.token')

# Test active shields endpoint
curl -X GET "http://localhost:8090/api/v1/vpn/overlay/active-shields" \
  -H "Authorization: Bearer $TOKEN" | jq

# Test with filters
curl -X GET "http://localhost:8090/api/v1/vpn/overlay/active-shields?policy=geo&max_latency=100" \
  -H "Authorization: Bearer $TOKEN" | jq

# Test exit points
curl -X GET "http://localhost:8090/api/v1/vpn/overlay/exit-points" \
  -H "Authorization: Bearer $TOKEN" | jq

# Test change exit
curl -X POST "http://localhost:8090/api/v1/vpn/overlay/shields/123/change-exit" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"new_exit_peer_id":456,"reason":"manual"}' | jq
```

## Security Features Implemented

1. **JWT Authentication**: All endpoints require valid JWT token
2. **Input Validation**: All user inputs validated before processing
3. **SQL Injection Prevention**: Parameterized queries used throughout
4. **Rate Limiting**: Applied via middleware
5. **CORS Protection**: CORS middleware applied
6. **Security Headers**: Security headers middleware applied

## Performance Considerations

1. **Database Indexes**: Proper indexes on frequently queried columns
2. **Query Optimization**: Filters applied at database level
3. **ON CONFLICT Upsert**: Efficient database updates without race conditions
4. **Connection Pooling**: Uses existing database connection pool
5. **Active Connections Filter**: Only queries connections updated in last 5 minutes

## Dependencies Used

- **gorilla/mux**: HTTP routing
- **github.com/hoep/privycs/pkg/logger**: Structured logging
- Standard library: `database/sql`, `encoding/json`, `net/http`, `time`, `fmt`, `context`

## Notes

1. The `triggerRoutingUpdate()` function in `shield_api.go` is a placeholder that logs the action. The actual implementation should integrate with the existing agent routing update mechanism.

2. The implementation assumes geo-location data is populated in the `wireguard_peers` table with fields: `geo_country_code`, `geo_country_name`, `geo_city`, `geo_latitude`, `geo_longitude`.

3. All endpoints follow the existing gateway API patterns for consistency.

4. Error handling follows CLAUDE.md compliance: proper logging, meaningful HTTP status codes, and no sensitive data leakage.

## Next Steps

After integration:

1. Run database migration to create `overlay_shield_connections` table
2. Test WebSocket message flow from agent
3. Verify API endpoints with authentication
4. Test real-time broadcast to frontend clients
5. Implement frontend components as per SHIELD_VISU.md specification
