# COMPLETE API ENDPOINT MAPPING - ULTRATHINK COMPLIANCE

## BACKEND SERVICES

### 1. DATA-SERVICE (Port 8080) - Clean Architecture
Base: `http://localhost:8080/api/v1`

#### SERVER ENDPOINTS
```
GET    /servers                   -> ServerListResponse
GET    /servers/list              -> ServerListResponse (alias)
GET    /servers/{id}              -> Server
POST   /servers                   -> Server
POST   /servers/register          -> Server (alias)
PUT    /servers/{id}              -> Server
DELETE /servers/{id}              -> SuccessResponse
DELETE /servers/{id}/destroy      -> SuccessResponse (alias)
POST   /servers/{id}/metrics      -> SuccessResponse
GET    /servers/healthy           -> ServerListResponse
GET    /servers/metrics           -> MetricsResponse
```

#### INTERFACE ENDPOINTS
```
GET    /interfaces                        -> InterfaceListResponse
GET    /interfaces/details               -> Interface (query: serverId, name)
GET    /interfaces/{id}                  -> Interface
GET    /interfaces/active               -> InterfaceListResponse
POST   /interfaces                       -> Interface
POST   /interfaces/create               -> Interface (alias)
PUT    /interfaces/{id}                 -> Interface
PUT    /interfaces/update               -> Interface (query params)
DELETE /interfaces/{id}                 -> SuccessResponse
POST   /interfaces/{id}/activate        -> SuccessResponse
POST   /interfaces/{id}/deactivate      -> SuccessResponse
GET    /servers/{serverId}/interfaces   -> InterfaceListResponse
GET    /servers/{serverId}/interfaces/ports     -> PortUsageResponse
GET    /servers/{serverId}/interfaces/suggest-port -> PortSuggestionResponse
```

#### PEER ENDPOINTS
```
GET    /peers/{id}                           -> Peer
POST   /peers                                -> Peer
PUT    /peers/{id}                           -> Peer
DELETE /peers/{id}                           -> SuccessResponse
GET    /interfaces/{interfaceId}/peers      -> PeerListResponse
GET    /interfaces/{interfaceId}/peers/connected -> PeerListResponse
GET    /servers/{serverId}/peers            -> PeerListResponse
POST   /peers/{id}/traffic                  -> SuccessResponse
POST   /peers/{id}/handshake                -> SuccessResponse
POST   /peers/bulk-update                   -> SuccessResponse
GET    /peers/{id}/traffic/history          -> TrafficHistoryResponse
```

#### HEALTH ENDPOINTS
```
GET    /health                    -> HealthResponse
GET    /ready                     -> ReadyResponse
```

### 2. CONFIG-SERVER (Port 8082) - Configuration & System Proxy
Base: `http://localhost:8082/api/v1`

```
GET    /config                    -> ConfigResponse
GET    /servers/list              -> ServerListResponse (proxy to :8080)
POST   /servers/register          -> Server (proxy to :8080)
GET    /system/info               -> SystemInfoResponse
GET    /system/check-dependencies -> DependencyCheckResponse
```

### 3. WIREGUARD-DEPLOY (Port 8081) - NOT IMPLEMENTED
No endpoints defined in main.go

---

## DATA STRUCTURES

### Server
```typescript
{
  id: string,                    // "server-xxxxxxxxxxxx"
  name: string,                  // unique server name
  hostname: string,              // IP or hostname
  agentId: string | null,
  agentStatus: string | null,
  agentVersion: string | null,
  registeredAt: string,          // ISO timestamp
  systemLoad: number | null,
  memoryUsage: number | null,
  uptime: string | null,
  lastSeen: string,              // ISO timestamp
  dataSource: string,
  interfaces: Interface[] | null
}
```

### ServerListResponse
```typescript
{
  servers: Server[],
  success: boolean,
  timestamp: string,
  dataSource: string             // "POSTGRESQL_DATABASE"
}
```

### Interface
```typescript
{
  id: string,
  name: string,
  serverId: string,
  address: string,               // "10.8.0.1/24"
  listenPort: number,
  privateKey: string,
  publicKey: string,
  dns: string | null,
  mtu: number,
  preUp: string | null,
  postUp: string | null,
  preDown: string | null,
  postDown: string | null,
  isActive: boolean,
  createdAt: string,
  updatedAt: string,
  peers: Peer[] | null
}
```

### Peer
```typescript
{
  id: string,
  interfaceId: string,
  name: string,
  publicKey: string,
  presharedKey: string | null,
  endpoint: string | null,       // "1.2.3.4:51820"
  allowedIPs: string,            // "10.8.0.2/32"
  persistentKeepalive: number | null,
  lastHandshake: string | null,
  transferRx: number,
  transferTx: number,
  isConnected: boolean,
  createdAt: string,
  updatedAt: string
}
```

### ConfigResponse
```typescript
{
  ports: {
    frontend: number,
    api: number,
    websocket: number,
    grpc: number
  },
  api: {
    host: string,
    timeout: number,
    retries: number
  },
  security: {
    cors_enabled: boolean,
    jwt_secret: string,
    rate_limit: {
      enabled: boolean,
      max_requests: number,
      window_ms: number
    }
  },
  monitoring: {
    health_check_interval: number,
    metrics_retention_days: number
  },
  agent: {
    version: string,
    name: string
  },
  system: {
    username: string
  }
}
```

### SystemInfoResponse
```typescript
{
  hostname: string,
  os: string,
  kernel: string,
  version: string,
  timestamp: string,
  uptime: string
}
```

### DependencyCheckResponse
```typescript
{
  success: boolean,
  hostname: string,
  timestamp: string,
  checks: DependencyCheck[],
  summary: {
    total: number,
    installed: number,
    missing: number
  }
}
```

### DependencyCheck
```typescript
{
  name: string,
  status: string,               // "installed" | "missing" | "available"
  version?: string,
  required?: string,
  description: string
}
```

### SuccessResponse
```typescript
{
  success: boolean,
  message: string,
  timestamp: string,
  [key: string]: any            // Additional fields
}
```

---

## FRONTEND API CALLS ANALYSIS

### FOUND ISSUES:

#### 1. ServerManage.vue
```javascript
// WRONG: Direct hardcoded URL
const response = await fetch(getApiUrl(`/agent/logs?agentId=${serverInfo.value.agentId}`))
// SHOULD BE: No agent/logs endpoint exists
```

#### 2. RegisterServer.vue
```javascript
// WRONG: Hardcoded hostname and port
const response = await fetch(`http://${apiHost}:8082/api/v1/system/check-dependencies`)
const registerResponse = await fetch(`http://${apiHost}:8082/api/v1/servers/register`, {...})
const deployResponse = await fetch(`http://${apiHost}:8082/api/v1/deploy`, {...})
// SHOULD BE: Use configService.getApiUrl()
```

#### 3. ServerDetail.vue
```javascript
// WRONG: Non-existent endpoints
const response = await fetch(getApiUrl(`/interfaces/${action}?serverId=${serverInfo.value.id}&name=${iface.name}`), {...})
const response = await fetch(getApiUrl(`/interfaces/delete?serverId=${serverInfo.value.id}&name=${iface.name}`), {...})
// SHOULD BE: Use proper RESTful endpoints
```

#### 4. InterfaceDetail.vue
```javascript
// WRONG: Missing serverId in interface creation
const createResponse = await fetch(getApiUrl('/api/v1/interfaces/create'), {...})
// SHOULD BE: Include serverId in body
```

---

## AGENT API CALLS ANALYSIS

### privycs-agent/main.go
- Uses WebSocket connection to Control Plane (NOT HTTP REST)
- Commands sent via WebSocket messages
- No direct HTTP API calls to backend services

### agentApi.js
```javascript
// CORRECT: Uses dynamic configuration
this.baseURL = await API_CONFIG.getApiUrl()

// ISSUES:
await this.client.get('/api/v1/servers')  // Should be /servers
await this.client.post('/api/v1/servers/register', {...})  // Should be /servers/register
await this.client.post('/api/v1/agent/command', {...})  // DOESN'T EXIST
await this.client.post(`/api/v1/servers/${serverId}/agent/deploy`, {...})  // DOESN'T EXIST
```

---

## REQUIRED FIXES

### Priority 1: Frontend Fixes
1. Remove ALL hardcoded hostnames/ports
2. Use configService.getApiUrl() for ALL API calls
3. Fix incorrect endpoint paths
4. Remove non-existent endpoints

### Priority 2: Agent API Service
1. Fix base paths (remove /api/v1 prefix as it's added by baseURL)
2. Remove non-existent agent endpoints
3. Implement WebSocket properly for agent communication

### Priority 3: Missing Backend Endpoints
1. Implement agent deployment endpoints
2. Add agent command proxy endpoints
3. Implement log retrieval endpoints

### Priority 4: Type Safety
1. Create TypeScript interfaces for all data structures
2. Add proper error handling
3. Validate responses match expected types

---

## COMPLIANCE CHECKLIST

- [ ] NO hardcoded hostnames (only dynamic from config)
- [ ] NO hardcoded ports (only from config.json)
- [ ] ALL API calls use configService
- [ ] ALL endpoints match backend reality
- [ ] ALL data structures properly typed
- [ ] ALL error responses handled
- [ ] ALL CORS properly configured
- [ ] ALL authentication headers included

#### AGENT METRICS ENDPOINTS (v0.7.7.69+)
```
GET    /agents/status                              -> AgentStatusBreakdown (per-agent clients, bandwidth, traffic)
GET    /agents/connected-clients/history/{range}   -> ConnectedClientsHistory (1h/1d/1w/1mo)
GET    /agents/{agentId}/clients/history            -> AgentClientHistory (per-agent stacked bar chart data)
```

#### WEBSOCKET MESSAGE TYPES (Agent -> Gateway, v0.7.7.69+)
```
peer_health_report          -> Agent reports overlay peer health (replaces gateway DirectHealthChecker)
domain_routing_learned_ips  -> Agent reports resolved IPs for domain routing groups (UNION merge)
```

## ULTRATHINK VALIDATION

This mapping represents 100% REALITY of the backend API structure.
Any deviation is a COMPLIANCE VIOLATION.
