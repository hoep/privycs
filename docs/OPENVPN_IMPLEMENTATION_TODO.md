# OpenVPN Implementation - Detailed TODO List

**Project:** Privycs 2.0 - Enterprise VPN Management Platform
**Version:** 1.0.0
**Date:** 28. November 2025
**Status:** IMPLEMENTATION ROADMAP

---

## Architecture Constraints (MANDATORY)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                              FRONTEND                                    │
│                         (Vue 3 + TypeScript)                            │
│                                                                          │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐         │
│  │ OpenVPN Mgmt UI │  │ Client Mgmt UI  │  │ PKI Mgmt UI     │         │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘         │
└───────────┼─────────────────────┼─────────────────────┼─────────────────┘
            │ HTTP REST API       │                     │
            │ + WebSocket         │                     │
            ▼                     ▼                     ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              GATEWAY                                     │
│                         (Go + PostgreSQL)                               │
│                                                                          │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐         │
│  │ OpenVPN API     │  │ Auth Middleware │  │ DB Repository   │         │
│  │ Handlers        │  │ (JWT Required)  │  │ (ONLY HERE)     │         │
│  └────────┬────────┘  └─────────────────┘  └─────────────────┘         │
│           │                                                              │
│           │ WebSocket Commands (ONLY)                                   │
│           ▼                                                              │
│  ┌─────────────────────────────────────────────────────────────┐       │
│  │              WebSocket Agent Connection Manager              │       │
│  │              (Persistent Connection per Agent)               │       │
│  └────────┬────────────────────────────────────────────────────┘       │
└───────────┼─────────────────────────────────────────────────────────────┘
            │ WebSocket (wss://)
            │ JSON Commands + Responses
            ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                               AGENT                                      │
│                    (Go + System Commands)                               │
│                                                                          │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐         │
│  │ OpenVPN Command │  │ PKI Command     │  │ Metrics         │         │
│  │ Handlers        │  │ Handlers        │  │ Collector       │         │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘         │
│           │                    │                    │                   │
│           ▼                    ▼                    ▼                   │
│  ┌─────────────────────────────────────────────────────────────┐       │
│  │                    System Command Executor                   │       │
│  │  - openvpn daemon      - easy-rsa/openssl                   │       │
│  │  - systemctl           - ip netns                           │       │
│  │  - iptables/sysctl     - Management Interface               │       │
│  └─────────────────────────────────────────────────────────────┘       │
└─────────────────────────────────────────────────────────────────────────┘
```

### Constraint Summary

| Rule | Description |
|------|-------------|
| **C1** | ALL database operations ONLY in Gateway |
| **C2** | ALL system commands ONLY in Agent |
| **C3** | Gateway ↔ Agent communication ONLY via WebSocket |
| **C4** | Frontend ↔ Gateway via HTTP REST + WebSocket |
| **C5** | ALL API endpoints require JWT authentication |
| **C6** | NO direct Agent ↔ Database communication |
| **C7** | NO direct Frontend ↔ Agent communication |

---

## Phase 1: Database Schema & Types [COMPLETED]

### 1.1 Database Migrations [COMPLETED]

**File:** `migrations/058_openvpn_tables.sql`

```
[x] TODO-1.1.1: Create openvpn_interfaces table
- id, agent_id, interface_name, interface_type, interface_role, interface_mode
- listen_address, listen_port, protocol, device_type, topology
- server_network, server_network_ipv6, push_routes, push_dns
- ca_id (FK), server_cert_path, server_key_encrypted, dh_params_path
- tls_auth_key_path, tls_crypt_key_path, crl_path
- auth_type, cipher, auth_digest, tls_version_min
- keepalive_interval, keepalive_timeout, max_clients, duplicate_cn
- log_file, log_verbosity, status_file, status_interval
- management_port, management_password_encrypted
- client_connect_script, client_disconnect_script
- config_file_path, status, process_id, autostart, systemd_enabled
- created_at, updated_at
- UNIQUE(agent_id, interface_name)
- INDEX on agent_id, status

[x] TODO-1.1.2: Create openvpn_clients table
- id, interface_id (FK ON DELETE CASCADE)
- client_name, client_type, user_id
- certificate_cn, certificate_serial, certificate_fingerprint
- certificate_expires_at, certificate_revoked, certificate_path
- private_key_encrypted
- assigned_ip, assigned_ip_ipv6, push_routes, iroute
- ccd_config
- connected_since, real_address, virtual_address
- bytes_received, bytes_sent, is_connected, last_ref
- created_at, updated_at
- UNIQUE(interface_id, client_name)
- INDEX on interface_id, is_connected, user_id

[x] TODO-1.1.3: Create openvpn_certificate_authorities table
- id, name, agent_id
- ca_cert, ca_key_encrypted, ca_serial
- key_size, digest, days_valid
- crl, crl_updated_at
- created_at, updated_at
- UNIQUE(agent_id, name)

[x] TODO-1.1.4: Create openvpn_control_events table (audit log)
- event_id, interface_id, interface_name, agent_id
- event_type, user_email, success, error_message
- command_sent, timestamp
- INDEX on interface_id, timestamp

[x] TODO-1.1.5: Update shared tables
- ALTER peer_traffic_metrics ADD COLUMN vpn_protocol VARCHAR(20) DEFAULT 'wireguard'
- Same for _1min, _hourly, _daily tables
- ALTER vpn_peers ADD COLUMN vpn_protocol, openvpn_client_id
```

**Compliance:** Parameterized queries, proper indexes, CASCADE deletes

---

### 1.2 Gateway Type Definitions [COMPLETED]

**File:** `cmd/gateway/openvpn_types.go`

```
[x] TODO-1.2.1: Define OpenVPNInterfaceResponse struct
- All fields from database with JSON tags
- Nested: Statistics, Clients array
- Computed: ClientCount, ConnectedClients

[x] TODO-1.2.2: Define OpenVPNClientResponse struct
- All client fields with JSON tags
- Connection state fields
- Certificate info fields

[x] TODO-1.2.3: Define OpenVPNCAResponse struct
- CA certificate info (NO private key in response)
- Serial, CRL info

[x] TODO-1.2.4: Define Request structs
- OpenVPNInterfaceCreateRequest (with validation tags)
- OpenVPNInterfaceUpdateRequest
- OpenVPNClientCreateRequest
- OpenVPNClientUpdateRequest
- OpenVPNCACreateRequest

[x] TODO-1.2.5: Define WebSocket command payloads
- OpenVPNCreateInterfacePayload
- OpenVPNClientAddPayload
- OpenVPNClientRemovePayload
- OpenVPNStatusPayload
```

**Compliance:** Go naming conventions, validation tags, no hardcoded values

---

### 1.3 Agent Type Definitions [COMPLETED]

**File:** `cmd/agent/infrastructure/openvpn/types.go`

```
[x] TODO-1.3.1: Define OpenVPNInterface struct (runtime state)
- Name, Type, Status
- ProcessID, ManagementPort
- Clients map[string]*OpenVPNClientState

[x] TODO-1.3.2: Define OpenVPNClientState struct
- CommonName, RealAddress, VirtualAddress
- BytesReceived, BytesSent, ConnectedSince
- IsConnected

[x] TODO-1.3.3: Define OpenVPNManagementResponse struct
- Raw response parsing from management interface

[x] TODO-1.3.4: Define PKICertificate struct
- CN, Serial, Fingerprint, ExpiresAt
- CertPEM, KeyPEM (for generation only)
```

**Compliance:** Memory-only sensitive data, no DB structs in Agent

---

## Phase 2: Gateway Repository Layer [COMPLETED]

### 2.1 OpenVPN Interfaces Repository [COMPLETED]

**File:** `cmd/gateway/openvpn_interfaces_repository.go`

```
[x] TODO-2.1.1: Create OpenVPNInterfacesRepository struct
- getDB func() *sql.DB

[x] TODO-2.1.2: Implement Create(ctx, interface) error
- INSERT with parameterized query
- Encrypt server_key before storage
- Return created ID

[x] TODO-2.1.3: Implement GetByID(ctx, id) (*OpenVPNInterface, error)
- SELECT with JOIN to get CA info
- Decrypt sensitive fields

[x] TODO-2.1.4: Implement GetByAgentID(ctx, agentID) ([]OpenVPNInterface, error)
- List all interfaces for agent
- Include client counts (subquery)

[x] TODO-2.1.5: Implement GetAll(ctx, filters) ([]OpenVPNInterface, error)
- Support filters: agent_id, status, type
- Pagination support

[x] TODO-2.1.6: Implement Update(ctx, id, data) error
- Partial update support
- Re-encrypt keys if changed

[x] TODO-2.1.7: Implement Delete(ctx, id) error
- CASCADE handles clients
- Return error if not found

[x] TODO-2.1.8: Implement UpdateStatus(ctx, id, status, pid) error
- Quick status update from agent events

[x] TODO-2.1.9: Implement GetByName(ctx, agentID, name) (*OpenVPNInterface, error)
- Lookup by name for duplicate checks

[x] BONUS: Implemented additional methods:
- UpdateConfigFilePath(ctx, id, configPath) error
- SetAutostart(ctx, id, autostart) error
- SetSystemdEnabled(ctx, id, enabled) error
- GetAutostartInterfaces(ctx, agentID) ([]OpenVPNInterface, error)
- GetActiveInterfaces(ctx, agentID) ([]OpenVPNInterface, error)
```

**Compliance:** Parameterized queries, encryption for keys, proper error handling

---

### 2.2 OpenVPN Clients Repository [COMPLETED]

**File:** `cmd/gateway/openvpn_clients_repository.go`

```
[x] TODO-2.2.1: Create OpenVPNClientsRepository struct

[x] TODO-2.2.2: Implement Create(ctx, client) error
- INSERT with interface_id FK validation
- Encrypt private_key before storage

[x] TODO-2.2.3: Implement GetByID(ctx, id) (*OpenVPNClient, error)
- Include interface info via JOIN

[x] TODO-2.2.4: Implement GetByInterfaceID(ctx, interfaceID) ([]OpenVPNClient, error)
- List all clients for interface
- Order by client_name

[x] TODO-2.2.5: Implement GetByUserID(ctx, userID) ([]OpenVPNClient, error)
- List all clients assigned to user
- Include interface info

[x] TODO-2.2.6: Implement GetByCommonName(ctx, interfaceID, cn) (*OpenVPNClient, error)
- Lookup by certificate CN

[x] TODO-2.2.7: Implement Update(ctx, id, data) error
- Partial update support

[x] TODO-2.2.8: Implement UpdateConnectionState(ctx, cn, state) error
- Batch-friendly connection updates
- Used by metrics collector

[x] TODO-2.2.9: Implement Delete(ctx, id) error
- Soft delete (mark revoked) option

[x] TODO-2.2.10: Implement BulkUpdateConnectionState(ctx, interfaceID, states) error
- Efficient bulk update from status polling

[x] BONUS: Implemented additional methods:
- GetByName(ctx, interfaceID, clientName) (*OpenVPNClient, error)
- RevokeClient(ctx, id, reason) error
- UnrevokeClient(ctx, id) error
- UpdateCertificate(ctx, id, certPEM, keyEncrypted, cn, serial, fingerprint, issuedAt, expiresAt) error
- GetRevokedClients(ctx, interfaceID) ([]OpenVPNClient, error)
- GetExpiringCertificates(ctx, withinDays) ([]OpenVPNClient, error)
- UpdateConnectionStatusByCommonName(ctx, interfaceID, cn, ...) error
- DisconnectAllClients(ctx, interfaceID) error
- GetConnectedClients(ctx, interfaceID) ([]OpenVPNClient, error)
- GetClientCount(ctx, interfaceID) (total, connected int, err error)
```

**Compliance:** FK validation, bulk operations, encryption

---

### 2.3 OpenVPN CA Repository [COMPLETED]

**File:** `cmd/gateway/openvpn_ca_repository.go`

```
[x] TODO-2.3.1: Create OpenVPNCARepository struct

[x] TODO-2.3.2: Implement Create(ctx, ca) error
- Store encrypted CA key
- Initialize serial counter

[x] TODO-2.3.3: Implement GetByID(ctx, id) (*OpenVPNCA, error)
- Decrypt CA key for operations

[x] TODO-2.3.4: Implement GetByAgentID(ctx, agentID) ([]OpenVPNCA, error)
- List CAs for agent

[x] TODO-2.3.5: Implement IncrementSerial(ctx, id) (int, error)
- Atomic serial increment
- Return new serial

[x] TODO-2.3.6: Implement UpdateCRL(ctx, id, crl) error
- Update CRL after revocation

[x] TODO-2.3.7: Implement Delete(ctx, id) error
- Check no interfaces reference this CA

[x] BONUS: Implemented additional methods:
- GetByIDPublic(ctx, id) (*OpenVPNCAPublic, error) - Safe for API responses
- GetByAgentIDPublic(ctx, agentID) ([]OpenVPNCAPublic, error)
- GetAll(ctx, filters) ([]OpenVPNCA, int, error)
- GetAllPublic(ctx, filters) ([]OpenVPNCAPublic, int, error)
- GetByName(ctx, agentID, name) (*OpenVPNCA, error)
- Update(ctx, id, req) (*OpenVPNCA, error)
- GetCRL(ctx, id) (crl, updatedAt, nextUpdate, error)
- GetCAsWithExpiredCRL(ctx) ([]OpenVPNCA, error)
- GetSerial(ctx, id) (int, error)
- ToPublic() method on OpenVPNCA struct
```

**Compliance:** Atomic operations, CA key encryption, Public structs for API safety

---

## Phase 3: Gateway API Handlers

### 3.1 OpenVPN Interface API

**File:** `cmd/gateway/openvpn_interfaces_api.go`

```
TODO-3.1.1: Implement HandleGetOpenVPNInterfaces
- GET /api/v1/openvpn/interfaces
- Auth: RequireAuthentication middleware
- Query params: agent_id, status, type
- Response: []OpenVPNInterfaceResponse
- Include client counts

TODO-3.1.2: Implement HandleGetOpenVPNInterface
- GET /api/v1/openvpn/interfaces/{id}
- Auth: RequireAuthentication
- Response: OpenVPNInterfaceResponse with clients array
- 404 if not found

TODO-3.1.3: Implement HandleCreateOpenVPNInterface
- POST /api/v1/openvpn/interfaces
- Auth: RequireAuthentication
- Validate: interface_name, listen_port, server_network, agent_id
- Send WebSocket command to agent: openvpn_create_interface
- Wait for agent response
- Store in DB on success
- Log audit event

TODO-3.1.4: Implement HandleUpdateOpenVPNInterface
- PUT /api/v1/openvpn/interfaces/{id}
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_update_interface
- Update DB on success
- Log audit event

TODO-3.1.5: Implement HandleDeleteOpenVPNInterface
- DELETE /api/v1/openvpn/interfaces/{id}
- Query param: ?force=true for DB-only delete
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_delete_interface
- Delete from DB on success
- Log audit event
```

**Compliance:** Auth middleware, validation, audit logging, WebSocket-only agent communication

---

### 3.2 OpenVPN Interface Control API

**File:** `cmd/gateway/openvpn_interfaces_control.go`

```
TODO-3.2.1: Implement HandleStartOpenVPNInterface
- POST /api/v1/openvpn/interfaces/{id}/start
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_start_interface
- Update status in DB
- Log control event

TODO-3.2.2: Implement HandleStopOpenVPNInterface
- POST /api/v1/openvpn/interfaces/{id}/stop
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_stop_interface
- Update status in DB
- Log control event

TODO-3.2.3: Implement HandleRestartOpenVPNInterface
- POST /api/v1/openvpn/interfaces/{id}/restart
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_restart_interface
- Log control event

TODO-3.2.4: Implement HandleReloadOpenVPNInterface
- POST /api/v1/openvpn/interfaces/{id}/reload
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_reload_interface (SIGHUP)
- Log control event

TODO-3.2.5: Implement HandleGetOpenVPNInterfaceStatus
- GET /api/v1/openvpn/interfaces/{id}/status
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_get_status
- Return real-time status from agent
```

**Compliance:** All commands via WebSocket, audit logging

---

### 3.3 OpenVPN Clients API

**File:** `cmd/gateway/openvpn_clients_api.go`

```
TODO-3.3.1: Implement HandleGetOpenVPNClients
- GET /api/v1/openvpn/interfaces/{id}/clients
- Auth: RequireAuthentication
- Response: []OpenVPNClientResponse

TODO-3.3.2: Implement HandleGetOpenVPNClient
- GET /api/v1/openvpn/interfaces/{id}/clients/{client_id}
- Auth: RequireAuthentication
- 404 if not found

TODO-3.3.3: Implement HandleCreateOpenVPNClient
- POST /api/v1/openvpn/interfaces/{id}/clients
- Auth: RequireAuthentication
- Validate: client_name (unique per interface)
- Send WebSocket command: openvpn_generate_client_cert
- Agent generates cert, returns cert data
- Store in DB with encrypted private key
- Return client with CanDownloadConfig=true

TODO-3.3.4: Implement HandleUpdateOpenVPNClient
- PATCH /api/v1/openvpn/interfaces/{id}/clients/{client_id}
- Auth: RequireAuthentication
- Update: assigned_ip, push_routes, iroutes
- Send WebSocket command: openvpn_update_client_ccd
- Update DB

TODO-3.3.5: Implement HandleDeleteOpenVPNClient
- DELETE /api/v1/openvpn/interfaces/{id}/clients/{client_id}
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_revoke_client
- Agent revokes cert and updates CRL
- Mark as revoked in DB (soft delete)

TODO-3.3.6: Implement HandleDisconnectOpenVPNClient
- POST /api/v1/openvpn/interfaces/{id}/clients/{client_id}/disconnect
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_disconnect_client
- Kill active session via management interface

TODO-3.3.7: Implement HandleRegenerateOpenVPNClientCert
- POST /api/v1/openvpn/interfaces/{id}/clients/{client_id}/regenerate
- Auth: RequireAuthentication
- Revoke old cert
- Generate new cert
- Update DB
```

**Compliance:** Cert operations via Agent, encryption, soft delete

---

### 3.4 OpenVPN Client Config API

**File:** `cmd/gateway/openvpn_client_config_api.go`

```
TODO-3.4.1: Implement HandleGetOpenVPNClientConfig
- GET /api/v1/openvpn/clients/{client_id}/config
- Auth: RequireAuthentication
- Generate .ovpn file content
- Embed certs if requested (?embed=true)
- Response: { config: string, filename: string }

TODO-3.4.2: Implement HandleDownloadOpenVPNClientConfig
- GET /api/v1/openvpn/clients/{client_id}/config/download
- Auth: RequireAuthentication
- Content-Type: application/x-openvpn-profile
- Content-Disposition: attachment; filename="{client_name}.ovpn"

TODO-3.4.3: Implement HandleGetUserOpenVPNConfig
- GET /api/v1/openvpn/users/{user_id}/config
- Auth: RequireAuthentication
- Find client assigned to user
- Generate config

TODO-3.4.4: Implement generateOpenVPNClientConfig helper
- Build [Interface] section with embedded certs
- Build server connection info
- Include push options
- Template-based generation
```

**Compliance:** Auth required, template-based config

---

### 3.5 OpenVPN PKI API

**File:** `cmd/gateway/openvpn_pki_api.go`

```
TODO-3.5.1: Implement HandleCreateOpenVPNCA
- POST /api/v1/openvpn/ca
- Auth: RequireAuthentication
- Validate: name, agent_id, key_size, days_valid
- Send WebSocket command: openvpn_create_ca
- Agent generates CA cert/key
- Store encrypted in DB

TODO-3.5.2: Implement HandleGetOpenVPNCA
- GET /api/v1/openvpn/ca/{id}
- Auth: RequireAuthentication
- Return CA info (NO private key)

TODO-3.5.3: Implement HandleListOpenVPNCAs
- GET /api/v1/openvpn/ca
- Auth: RequireAuthentication
- Query param: agent_id

TODO-3.5.4: Implement HandleGetOpenVPNCRL
- GET /api/v1/openvpn/ca/{id}/crl
- Auth: RequireAuthentication
- Return CRL PEM

TODO-3.5.5: Implement HandleGenerateDHParams
- POST /api/v1/openvpn/dh
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_generate_dh
- Long-running operation (2048-bit takes ~30s)
- Return DH params path

TODO-3.5.6: Implement HandleGenerateTLSAuth
- POST /api/v1/openvpn/tls-auth
- Auth: RequireAuthentication
- Send WebSocket command: openvpn_generate_tls_auth
- Return ta.key content
```

**Compliance:** Never expose private keys via API, long-running ops handling

---

### 3.6 OpenVPN Hooks API

**File:** `cmd/gateway/openvpn_hooks_api.go`

```
TODO-3.6.1: Implement HandleOpenVPNClientConnectHook
- POST /api/v1/openvpn/hooks/connect
- Auth: API key or internal auth (from agent scripts)
- Body: { interface_name, common_name, real_address, virtual_address, bytes_received, bytes_sent }
- Update client connection state in DB
- Broadcast WebSocket event to frontend

TODO-3.6.2: Implement HandleOpenVPNClientDisconnectHook
- POST /api/v1/openvpn/hooks/disconnect
- Auth: API key or internal auth
- Body: { interface_name, common_name, duration, bytes_received, bytes_sent }
- Update client connection state
- Log disconnect event
- Broadcast WebSocket event

TODO-3.6.3: Implement HandleOpenVPNAuthHook (optional)
- POST /api/v1/openvpn/hooks/auth
- For username/password auth mode
- Validate credentials against user DB
- Return accept/reject
```

**Compliance:** Secure hook authentication, event broadcasting

---

### 3.7 OpenVPN Analytics Repository

**File:** `cmd/gateway/openvpn_analytics_repository.go`

```
TODO-3.7.1: Implement OpenVPNAnalyticsRepository struct
- Reuse adaptive table selection pattern from WireGuard

TODO-3.7.2: Implement GetOpenVPNMetrics(ctx, agentID, from, to)
- Query peer_traffic_metrics WHERE vpn_protocol='openvpn'
- Aggregate totals

TODO-3.7.3: Implement GetOpenVPNClientStats(ctx, agentID, from, to)
- Per-client traffic stats

TODO-3.7.4: Implement selectOpenVPNMetricsTable(from, to) string
- Same logic as WireGuard:
  - <=24h: _1min
  - <=7d: _hourly
  - >7d: _daily
```

**Compliance:** Reuse existing patterns, parameterized queries

---

### 3.8 OpenVPN Route Registration

**File:** `cmd/gateway/openvpn_api_routes.go`

```
TODO-3.8.1: Create RegisterOpenVPNRoutes function
- Group all OpenVPN routes
- Apply middleware chain:
  - CORSMiddleware
  - SecurityHeadersMiddleware
  - LoggingMiddleware
  - RequireAuthentication

TODO-3.8.2: Register interface routes
- /api/v1/openvpn/interfaces (GET, POST)
- /api/v1/openvpn/interfaces/{id} (GET, PUT, DELETE)
- /api/v1/openvpn/interfaces/{id}/start (POST)
- /api/v1/openvpn/interfaces/{id}/stop (POST)
- /api/v1/openvpn/interfaces/{id}/restart (POST)
- /api/v1/openvpn/interfaces/{id}/reload (POST)
- /api/v1/openvpn/interfaces/{id}/status (GET)

TODO-3.8.3: Register client routes
- /api/v1/openvpn/interfaces/{id}/clients (GET, POST)
- /api/v1/openvpn/interfaces/{id}/clients/{client_id} (GET, PATCH, DELETE)
- /api/v1/openvpn/interfaces/{id}/clients/{client_id}/disconnect (POST)
- /api/v1/openvpn/interfaces/{id}/clients/{client_id}/regenerate (POST)

TODO-3.8.4: Register config routes
- /api/v1/openvpn/clients/{client_id}/config (GET)
- /api/v1/openvpn/clients/{client_id}/config/download (GET)
- /api/v1/openvpn/users/{user_id}/config (GET)

TODO-3.8.5: Register PKI routes
- /api/v1/openvpn/ca (GET, POST)
- /api/v1/openvpn/ca/{id} (GET, DELETE)
- /api/v1/openvpn/ca/{id}/crl (GET)
- /api/v1/openvpn/dh (POST)
- /api/v1/openvpn/tls-auth (POST)

TODO-3.8.6: Register hook routes (different auth)
- /api/v1/openvpn/hooks/connect (POST)
- /api/v1/openvpn/hooks/disconnect (POST)
- /api/v1/openvpn/hooks/auth (POST)
```

**Compliance:** Consistent middleware, proper grouping

---

### 3.9 WebSocket Handlers (Gateway Side)

**File:** `cmd/gateway/websocket_openvpn_handlers.go`

```
TODO-3.9.1: Implement handleOpenVPNStateChange
- Process: openvpn_state_change messages from agent
- Update interface status in DB
- Broadcast to frontend WebSocket clients

TODO-3.9.2: Implement handleOpenVPNClientEvent
- Process: openvpn_client_connected, openvpn_client_disconnected
- Update client state in DB
- Broadcast to frontend

TODO-3.9.3: Implement handleOpenVPNMetrics
- Process: openvpn_metrics messages
- Store in peer_traffic_metrics with vpn_protocol='openvpn'
- Use batch writer if available

TODO-3.9.4: Implement handleOpenVPNCommandResponse
- Process command responses (success/failure)
- Route to waiting handler via request_id
```

**Compliance:** Event-driven, batch writing, frontend broadcast

---

## Phase 4: Agent Implementation

### 4.1 OpenVPN Command Handlers

**File:** `cmd/agent/websocket_agent_openvpn.go`

```
TODO-4.1.1: Implement createOpenVPNInterfaceCommand
- Receive: interface config from gateway
- Generate server.conf from template
- Write to /etc/openvpn/server/{name}.conf
- Create ccd directory
- Set permissions (600)
- Return: success/failure

TODO-4.1.2: Implement updateOpenVPNInterfaceCommand
- Stop interface if running
- Update config file
- Restart if was running
- Return: success/failure

TODO-4.1.3: Implement deleteOpenVPNInterfaceCommand
- Stop interface
- Disable systemd service
- Remove config file
- Remove ccd directory
- Return: success/failure

TODO-4.1.4: Implement startOpenVPNInterfaceCommand
- Validate: security.ValidateCommand("systemctl")
- Execute: systemctl start openvpn-server@{name}
- Wait for process to start
- Return: success/failure with PID

TODO-4.1.5: Implement stopOpenVPNInterfaceCommand
- Execute: systemctl stop openvpn-server@{name}
- Wait for process to stop
- Return: success/failure

TODO-4.1.6: Implement restartOpenVPNInterfaceCommand
- Execute: systemctl restart openvpn-server@{name}
- Return: success/failure with new PID

TODO-4.1.7: Implement reloadOpenVPNInterfaceCommand
- Execute: systemctl reload openvpn-server@{name}
- Or: kill -SIGHUP {pid}
- Return: success/failure

TODO-4.1.8: Implement getOpenVPNStatusCommand
- Connect to management interface
- Send: status 2
- Parse response
- Return: client list with stats
```

**Compliance:** security.ValidateCommand, security.ValidateArguments

---

### 4.2 OpenVPN Client Handlers

**File:** `cmd/agent/websocket_agent_openvpn_client.go`

```
TODO-4.2.1: Implement generateOpenVPNClientCertCommand
- Receive: client_name, interface_id, ca_info
- Generate key: openssl genrsa
- Generate CSR: openssl req
- Sign with CA: openssl x509
- Return: cert_pem, key_pem, serial, fingerprint, expires_at

TODO-4.2.2: Implement updateOpenVPNClientCCDCommand
- Receive: client_name, assigned_ip, push_routes, iroutes
- Write ccd file: /etc/openvpn/server/{interface}/ccd/{client_name}
- Return: success/failure

TODO-4.2.3: Implement revokeOpenVPNClientCommand
- Receive: client_name, ca_info
- Add to CRL: openssl ca -revoke
- Generate new CRL: openssl ca -gencrl
- Return: new_crl_pem

TODO-4.2.4: Implement disconnectOpenVPNClientCommand
- Connect to management interface
- Send: kill {common_name}
- Return: success/failure
```

**Compliance:** No direct DB access, return data for gateway to store

---

### 4.3 OpenVPN PKI Handlers

**File:** `cmd/agent/websocket_agent_openvpn_pki.go`

```
TODO-4.3.1: Implement createOpenVPNCACommand
- Receive: name, key_size, days_valid, subject
- Generate CA key: openssl genrsa -out ca.key {key_size}
- Generate CA cert: openssl req -x509 -new -nodes ...
- Return: ca_cert_pem, ca_key_pem (gateway encrypts for storage)

TODO-4.3.2: Implement generateOpenVPNServerCertCommand
- Receive: server_name, ca_cert, ca_key, days_valid
- Generate server key
- Generate server CSR
- Sign with CA
- Return: server_cert_pem, server_key_pem

TODO-4.3.3: Implement generateOpenVPNDHCommand
- Execute: openssl dhparam -out dh.pem {bits}
- Long-running (30s+ for 2048-bit)
- Return: dh_pem

TODO-4.3.4: Implement generateOpenVPNTLSAuthCommand
- Execute: openvpn --genkey secret ta.key
- Return: ta_key_content
```

**Compliance:** Secure key handling, proper command validation

---

### 4.4 OpenVPN Config Generator

**File:** `cmd/agent/openvpn_config_generator.go`

```
TODO-4.4.1: Implement OpenVPNConfigGenerator struct
- Templates for server.conf
- Templates for client.ovpn
- Templates for ccd files

TODO-4.4.2: Implement GenerateServerConfig(config *OpenVPNInterfaceConfig) string
- Use text/template
- Handle all optional fields
- Validate output

TODO-4.4.3: Implement GenerateCCDConfig(config *OpenVPNClientCCDConfig) string
- ifconfig-push for assigned IP
- iroute for client networks
- push for client-specific routes

TODO-4.4.4: Define server config template
- See Phase 1 design doc for full template

TODO-4.4.5: Define client config template
- Embedded certs option
- All security options
```

**Compliance:** Template-based, no hardcoded values

---

### 4.5 OpenVPN Management Interface Client

**File:** `cmd/agent/openvpn_management_client.go`

```
TODO-4.5.1: Implement OpenVPNManagementClient struct
- address, port, password
- conn net.Conn
- mutex for thread safety

TODO-4.5.2: Implement Connect() error
- TCP dial to management interface
- Send password if required
- Verify connection

TODO-4.5.3: Implement Close() error
- Clean disconnect

TODO-4.5.4: Implement SendCommand(cmd string) (string, error)
- Send command
- Read until END or error
- Parse response

TODO-4.5.5: Implement GetStatus() (*OpenVPNStatus, error)
- Send: status 2
- Parse client list
- Return structured data

TODO-4.5.6: Implement KillClient(cn string) error
- Send: kill {cn}
- Verify success

TODO-4.5.7: Implement GetLoadStats() (*LoadStats, error)
- Send: load-stats
- Parse bandwidth/connection stats

TODO-4.5.8: Implement GetVersion() (string, error)
- Send: version
- Return version string
```

**Compliance:** Thread-safe, proper error handling

---

### 4.6 OpenVPN Metrics Collector

**File:** `cmd/agent/infrastructure/openvpn/metrics_collector.go`

```
TODO-4.6.1: Implement OpenVPNMetricsCollector struct
- agent reference
- interfaces map[string]*OpenVPNInterface
- checkInterval time.Duration
- stopCh chan struct{}

TODO-4.6.2: Implement Start()
- Discover active OpenVPN interfaces
- Start collection loop

TODO-4.6.3: Implement Stop()
- Signal stop
- Clean up connections

TODO-4.6.4: Implement collectMetrics()
- For each interface:
  - Connect to management interface
  - Get status
  - Parse client stats
  - Send metrics via WebSocket

TODO-4.6.5: Implement discoverInterfaces() []string
- List /etc/openvpn/server/*.conf
- Or: systemctl list-units openvpn-server@*

TODO-4.6.6: Implement sendClientMetrics(interface, client)
- Build WebSocket message
- Send: openvpn_metrics
```

**Compliance:** Interval-based, WebSocket-only communication

---

### 4.7 OpenVPN Log Monitor

**File:** `cmd/agent/openvpn_log_monitor.go`

```
TODO-4.7.1: Implement OpenVPNLogMonitor struct
- logFile string
- tailCmd *exec.Cmd
- agent reference

TODO-4.7.2: Implement Start()
- Open log file or journalctl
- Start tail -f or journalctl -f
- Parse lines in goroutine

TODO-4.7.3: Implement Stop()
- Kill tail process
- Clean up

TODO-4.7.4: Implement parseLine(line string)
- Detect client connect
- Detect client disconnect
- Detect auth failure
- Detect TLS errors

TODO-4.7.5: Define log patterns
- "peer_id=N, real_address=IP:PORT, common_name=CN" -> connected
- "SIGTERM[soft,remote-exit]" -> disconnected
- "AUTH-FAILURE" -> auth failed
- "VERIFY ERROR" -> cert error
```

**Compliance:** Non-blocking, event-driven

---

## Phase 5: Frontend Integration

### 5.1 API Service

**File:** `frontend/src/services/openvpnApi.ts`

```
TODO-5.1.1: Create openvpnApi service
- Base URL: /api/v1/openvpn
- Auth header: Bearer {token}

TODO-5.1.2: Implement interface methods
- getInterfaces(filters?)
- getInterface(id)
- createInterface(data)
- updateInterface(id, data)
- deleteInterface(id)
- startInterface(id)
- stopInterface(id)
- restartInterface(id)
- getInterfaceStatus(id)

TODO-5.1.3: Implement client methods
- getClients(interfaceId)
- getClient(interfaceId, clientId)
- createClient(interfaceId, data)
- updateClient(interfaceId, clientId, data)
- deleteClient(interfaceId, clientId)
- disconnectClient(interfaceId, clientId)
- regenerateClientCert(interfaceId, clientId)

TODO-5.1.4: Implement config methods
- getClientConfig(clientId)
- downloadClientConfig(clientId)
- getUserConfig(userId)

TODO-5.1.5: Implement PKI methods
- getCAs()
- createCA(data)
- generateDH()
- generateTLSAuth()
```

**Compliance:** TypeScript types, error handling, auth headers

---

### 5.2 TypeScript Types

**File:** `frontend/src/types/openvpn.ts`

```
TODO-5.2.1: Define OpenVPNInterface type
- Match OpenVPNInterfaceResponse from Gateway
- Include optional nested types

TODO-5.2.2: Define OpenVPNClient type
- Match OpenVPNClientResponse

TODO-5.2.3: Define OpenVPNCA type

TODO-5.2.4: Define request types
- CreateInterfaceRequest
- UpdateInterfaceRequest
- CreateClientRequest
- UpdateClientRequest
- CreateCARequest

TODO-5.2.5: Define enum types
- InterfaceType: 'server' | 'client' | 'p2p'
- Protocol: 'udp' | 'tcp' | 'udp6' | 'tcp6'
- DeviceType: 'tun' | 'tap'
- AuthType: 'certificate' | 'password' | 'both'
- Status: 'active' | 'inactive' | 'error' | 'starting' | 'stopping'
```

**Compliance:** Strict TypeScript, match backend types

---

### 5.3 Views

**File:** `frontend/src/views/openvpn/`

```
TODO-5.3.1: Create OpenVPNInterfaces.vue
- List all OpenVPN interfaces
- Filter by agent, status
- Actions: create, start, stop, delete

TODO-5.3.2: Create OpenVPNInterfaceDetail.vue
- Show interface details
- List clients with connection status
- Control buttons: start, stop, restart, reload
- Real-time status via WebSocket

TODO-5.3.3: Create OpenVPNInterfaceCreate.vue
- Multi-step wizard
- Step 1: Basic info (name, agent, type)
- Step 2: Network (port, protocol, server network)
- Step 3: PKI (select CA or create new)
- Step 4: Security (cipher, auth, TLS)
- Step 5: Options (keepalive, max clients)
- Step 6: Review and create

TODO-5.3.4: Create OpenVPNClients.vue
- List clients for interface
- Show connection status, traffic stats
- Actions: add, edit, delete, disconnect

TODO-5.3.5: Create OpenVPNClientCreate.vue
- Form: client_name, assigned_ip, routes
- Auto-generate certificate option

TODO-5.3.6: Create OpenVPNClientConfig.vue
- Display generated .ovpn content
- Download button
- QR code for mobile (optional)

TODO-5.3.7: Create OpenVPNCAs.vue
- List certificate authorities
- Create new CA wizard
- Show CA info, serial, CRL status
```

**Compliance:** Vue 3 Composition API, TypeScript

---

### 5.4 Router

**File:** `frontend/src/router/index.ts`

```
TODO-5.4.1: Add OpenVPN routes
- /openvpn -> OpenVPNInterfaces
- /openvpn/create -> OpenVPNInterfaceCreate
- /openvpn/:id -> OpenVPNInterfaceDetail
- /openvpn/:id/clients -> OpenVPNClients
- /openvpn/:id/clients/create -> OpenVPNClientCreate
- /openvpn/:id/clients/:clientId -> OpenVPNClientDetail
- /openvpn/:id/clients/:clientId/config -> OpenVPNClientConfig
- /openvpn/ca -> OpenVPNCAs
- /openvpn/ca/create -> OpenVPNCACreate

TODO-5.4.2: Add navigation guards
- Require authentication
- Check permissions (admin only for CA management)
```

**Compliance:** Auth guards, proper route structure

---

### 5.5 WebSocket Integration

**File:** `frontend/src/composables/useOpenVPNWebSocket.ts`

```
TODO-5.5.1: Create useOpenVPNWebSocket composable
- Subscribe to OpenVPN events
- Handle: openvpn_state_change
- Handle: openvpn_client_connected
- Handle: openvpn_client_disconnected
- Handle: openvpn_metrics

TODO-5.5.2: Implement event handlers
- Update local state on events
- Show toast notifications
- Trigger re-fetches if needed
```

**Compliance:** Vue 3 composables, reactive state

---

## Phase 6: Testing

### 6.1 Gateway Unit Tests

**File:** `cmd/gateway/openvpn_*_test.go`

```
TODO-6.1.1: Test OpenVPN interfaces repository
- TestCreateOpenVPNInterface
- TestGetOpenVPNInterface
- TestUpdateOpenVPNInterface
- TestDeleteOpenVPNInterface
- TestListOpenVPNInterfaces

TODO-6.1.2: Test OpenVPN clients repository
- TestCreateOpenVPNClient
- TestGetOpenVPNClient
- TestUpdateOpenVPNClient
- TestDeleteOpenVPNClient
- TestBulkUpdateConnectionState

TODO-6.1.3: Test OpenVPN API handlers
- TestHandleGetOpenVPNInterfaces_RequiresAuth
- TestHandleCreateOpenVPNInterface_Validation
- TestHandleStartOpenVPNInterface_Success
- TestHandleStartOpenVPNInterface_NotFound

TODO-6.1.4: Test config generation
- TestGenerateServerConfig
- TestGenerateClientConfig
- TestGenerateCCDConfig
```

**Compliance:** 80%+ coverage, test edge cases

---

### 6.2 Agent Unit Tests

**File:** `cmd/agent/websocket_agent_openvpn_test.go`

```
TODO-6.2.1: Test command handlers
- TestCreateOpenVPNInterfaceCommand
- TestStartOpenVPNInterfaceCommand
- TestGenerateClientCertCommand

TODO-6.2.2: Test management client
- TestManagementClientConnect
- TestManagementClientGetStatus
- TestManagementClientKillClient

TODO-6.2.3: Test config generator
- TestGenerateServerConfig
- TestGenerateCCDConfig

TODO-6.2.4: Test metrics collector
- TestCollectMetrics
- TestParseStatusOutput
```

**Compliance:** Mock system commands, test parsing

---

### 6.3 Integration Tests

**File:** `tests/integration/openvpn_test.go`

```
TODO-6.3.1: Test full workflow
- Create interface via API
- Verify agent received command
- Verify config file created
- Start interface
- Verify process running
- Add client
- Verify cert generated
- Verify client can connect (if test env allows)
- Delete client
- Delete interface
- Verify cleanup

TODO-6.3.2: Test error scenarios
- Create with invalid config
- Start non-existent interface
- Add client with duplicate name
- Delete running interface
```

**Compliance:** Full E2E tests, cleanup after tests

---

## Phase 7: Documentation

### 7.1 API Documentation

**File:** `docs/api/openvpn.md`

```
TODO-7.1.1: Document all endpoints
- Request/response examples
- Error codes
- Authentication requirements

TODO-7.1.2: Generate OpenAPI spec
- Add to existing openapi.yaml
- Include all OpenVPN endpoints
```

---

### 7.2 User Guide

**File:** `docs/user-guide/openvpn.md`

```
TODO-7.2.1: Write setup guide
- Prerequisites
- Creating first interface
- Adding clients
- Distributing configs

TODO-7.2.2: Write troubleshooting guide
- Common errors
- Log locations
- Debugging tips
```

---

## Implementation Order

### Week 1: Foundation
1. TODO-1.1.* (Database migrations)
2. TODO-1.2.* (Gateway types)
3. TODO-1.3.* (Agent types)
4. TODO-2.1.* (Interfaces repository)
5. TODO-2.2.* (Clients repository)
6. TODO-2.3.* (CA repository)

### Week 2: Gateway API
7. TODO-3.1.* (Interface API)
8. TODO-3.2.* (Control API)
9. TODO-3.3.* (Clients API)
10. TODO-3.4.* (Config API)
11. TODO-3.5.* (PKI API)
12. TODO-3.8.* (Route registration)

### Week 3: Agent Implementation
13. TODO-4.1.* (Interface handlers)
14. TODO-4.2.* (Client handlers)
15. TODO-4.3.* (PKI handlers)
16. TODO-4.4.* (Config generator)
17. TODO-4.5.* (Management client)

### Week 4: Integration & Monitoring
18. TODO-4.6.* (Metrics collector)
19. TODO-4.7.* (Log monitor)
20. TODO-3.6.* (Hooks API)
21. TODO-3.7.* (Analytics)
22. TODO-3.9.* (WebSocket handlers)

### Week 5: Frontend
23. TODO-5.1.* (API service)
24. TODO-5.2.* (Types)
25. TODO-5.3.* (Views)
26. TODO-5.4.* (Router)
27. TODO-5.5.* (WebSocket)

### Week 6: Testing & Documentation
28. TODO-6.1.* (Gateway tests)
29. TODO-6.2.* (Agent tests)
30. TODO-6.3.* (Integration tests)
31. TODO-7.1.* (API docs)
32. TODO-7.2.* (User guide)

---

## Verification Checklist

Before marking any TODO as complete:

- [ ] Code follows CLAUDE.md guidelines
- [ ] No hardcoded values
- [ ] Parameterized SQL queries
- [ ] Proper error handling
- [ ] Auth middleware applied (API endpoints)
- [ ] WebSocket-only agent communication
- [ ] Gateway-only DB access
- [ ] Security validation for system commands
- [ ] Tests written with 80%+ coverage
- [ ] Audit logging for control operations
- [ ] Frontend types match backend
- [ ] No emojis in commit messages

---

## API Endpoint Summary

| Method | Endpoint | Auth | Handler |
|--------|----------|------|---------|
| GET | /api/v1/openvpn/interfaces | JWT | HandleGetOpenVPNInterfaces |
| POST | /api/v1/openvpn/interfaces | JWT | HandleCreateOpenVPNInterface |
| GET | /api/v1/openvpn/interfaces/{id} | JWT | HandleGetOpenVPNInterface |
| PUT | /api/v1/openvpn/interfaces/{id} | JWT | HandleUpdateOpenVPNInterface |
| DELETE | /api/v1/openvpn/interfaces/{id} | JWT | HandleDeleteOpenVPNInterface |
| POST | /api/v1/openvpn/interfaces/{id}/start | JWT | HandleStartOpenVPNInterface |
| POST | /api/v1/openvpn/interfaces/{id}/stop | JWT | HandleStopOpenVPNInterface |
| POST | /api/v1/openvpn/interfaces/{id}/restart | JWT | HandleRestartOpenVPNInterface |
| POST | /api/v1/openvpn/interfaces/{id}/reload | JWT | HandleReloadOpenVPNInterface |
| GET | /api/v1/openvpn/interfaces/{id}/status | JWT | HandleGetOpenVPNInterfaceStatus |
| GET | /api/v1/openvpn/interfaces/{id}/clients | JWT | HandleGetOpenVPNClients |
| POST | /api/v1/openvpn/interfaces/{id}/clients | JWT | HandleCreateOpenVPNClient |
| GET | /api/v1/openvpn/interfaces/{id}/clients/{cid} | JWT | HandleGetOpenVPNClient |
| PATCH | /api/v1/openvpn/interfaces/{id}/clients/{cid} | JWT | HandleUpdateOpenVPNClient |
| DELETE | /api/v1/openvpn/interfaces/{id}/clients/{cid} | JWT | HandleDeleteOpenVPNClient |
| POST | /api/v1/openvpn/interfaces/{id}/clients/{cid}/disconnect | JWT | HandleDisconnectOpenVPNClient |
| POST | /api/v1/openvpn/interfaces/{id}/clients/{cid}/regenerate | JWT | HandleRegenerateOpenVPNClientCert |
| GET | /api/v1/openvpn/clients/{id}/config | JWT | HandleGetOpenVPNClientConfig |
| GET | /api/v1/openvpn/clients/{id}/config/download | JWT | HandleDownloadOpenVPNClientConfig |
| GET | /api/v1/openvpn/users/{id}/config | JWT | HandleGetUserOpenVPNConfig |
| GET | /api/v1/openvpn/ca | JWT | HandleListOpenVPNCAs |
| POST | /api/v1/openvpn/ca | JWT | HandleCreateOpenVPNCA |
| GET | /api/v1/openvpn/ca/{id} | JWT | HandleGetOpenVPNCA |
| DELETE | /api/v1/openvpn/ca/{id} | JWT | HandleDeleteOpenVPNCA |
| GET | /api/v1/openvpn/ca/{id}/crl | JWT | HandleGetOpenVPNCRL |
| POST | /api/v1/openvpn/dh | JWT | HandleGenerateDHParams |
| POST | /api/v1/openvpn/tls-auth | JWT | HandleGenerateTLSAuth |
| POST | /api/v1/openvpn/hooks/connect | APIKey | HandleOpenVPNClientConnectHook |
| POST | /api/v1/openvpn/hooks/disconnect | APIKey | HandleOpenVPNClientDisconnectHook |
| POST | /api/v1/openvpn/hooks/auth | APIKey | HandleOpenVPNAuthHook |

---

## WebSocket Commands (Gateway → Agent)

| Command | Payload | Response |
|---------|---------|----------|
| openvpn_create_interface | InterfaceConfig | success, config_path |
| openvpn_update_interface | InterfaceConfig | success |
| openvpn_delete_interface | interface_name | success |
| openvpn_start_interface | interface_name | success, pid |
| openvpn_stop_interface | interface_name | success |
| openvpn_restart_interface | interface_name | success, pid |
| openvpn_reload_interface | interface_name | success |
| openvpn_get_status | interface_name | clients[], stats |
| openvpn_generate_client_cert | client_name, ca_info | cert_pem, key_pem, serial |
| openvpn_update_client_ccd | client_name, ccd_config | success |
| openvpn_revoke_client | client_name, ca_info | new_crl_pem |
| openvpn_disconnect_client | interface_name, cn | success |
| openvpn_create_ca | name, key_size, subject | ca_cert_pem, ca_key_pem |
| openvpn_generate_server_cert | server_name, ca_info | cert_pem, key_pem |
| openvpn_generate_dh | bits | dh_pem |
| openvpn_generate_tls_auth | - | ta_key |

---

## WebSocket Events (Agent → Gateway)

| Event | Payload | Action |
|-------|---------|--------|
| openvpn_state_change | interface_name, state, pid | Update DB, broadcast |
| openvpn_client_connected | interface, cn, real_addr, virtual_addr | Update DB, broadcast |
| openvpn_client_disconnected | interface, cn, duration, bytes | Update DB, broadcast, log |
| openvpn_metrics | interface, clients[] | Store metrics, broadcast |
| openvpn_error | interface, error, details | Log, alert |
