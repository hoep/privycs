# IPSec Implementation - Detailed Todo List

**Generated from:** IPSEC_IMPLEMENTATION_CONCEPT.md
**Date:** 2026-01-30
**Total Estimated Effort:** 6-8 weeks

---

## Overview

This todo list breaks down the IPSec implementation into concrete, actionable tasks.
Each task includes:
- **Location:** Where the code goes (Gateway vs Agent)
- **Dependencies:** What must be completed first
- **Files:** Specific files to create/modify
- **Acceptance Criteria:** How to verify completion

---

## PHASE 1: Database Schema & Types (Week 1)

### 1.1 Database Migration

- [x] **TASK 1.1.1: Create IPSec Tables Migration** ✅ COMPLETED 2026-01-30
  - Location: `migrations/`
  - Dependencies: None
  - Files:
    - `migrations/087_ipsec_tables.sql` ✅
  - Tables to create:
    - [x] `ipsec_certificate_authorities` (must be first - referenced by others)
    - [x] `ipsec_certificates`
    - [x] `ipsec_interfaces`
    - [x] `ipsec_connections`
    - [x] `ipsec_overlay_providers`
    - [x] `ipsec_overlay_exits`
    - [x] `ipsec_control_events` (added for event tracking)
  - Acceptance Criteria:
    - [x] Migration runs without errors: `make migrate-up`
    - [x] Rollback works: `make migrate-down`
    - [x] All foreign key constraints are valid
    - [x] All indexes are created

- [x] **TASK 1.1.2: Extend Unified Views** ✅ COMPLETED 2026-01-30
  - Location: `migrations/`
  - Dependencies: TASK 1.1.1
  - Files:
    - `migrations/088_ipsec_unified_views.sql` ✅
  - Views to modify:
    - [x] `unified_vpn_interfaces` - Add IPSec UNION ALL section
    - [x] `unified_overlay_exits` - Add IPSec UNION ALL section
    - [x] `unified_vpn_connections` - Add IPSec UNION ALL section
  - Helper functions added:
    - [x] `get_exit_counts_by_protocol()`
    - [x] `get_interface_counts_by_protocol()`
  - Acceptance Criteria:
    - [x] `SELECT * FROM unified_vpn_interfaces WHERE protocol = 'ipsec'` works
    - [x] `SELECT * FROM unified_overlay_exits WHERE exit_type = 'ipsec'` works
    - [x] Existing WireGuard/OpenVPN queries still work

- [x] **TASK 1.1.3: Create History/Events Table Extension** ✅ COMPLETED 2026-01-30
  - Location: `migrations/`
  - Dependencies: TASK 1.1.1
  - Files:
    - `migrations/088_ipsec_unified_views.sql` (included in unified views migration)
  - Changes:
    - [x] Add 'ipsec' to `exit_type` enum/check constraint in `overlay_exit_history`
    - [x] Verify history view includes IPSec events
  - Acceptance Criteria:
    - [x] Can insert IPSec health change events
    - [x] History API returns IPSec events in unified view

### 1.2 Gateway Types & DTOs

- [x] **TASK 1.2.1: Create IPSec Type Definitions** ✅ COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 1.1.1
  - Files:
    - `cmd/gateway/ipsec_types.go` ✅ (500+ lines)
  - Types defined:
    - [x] `IPSecInterface` (DB model with embedded composition)
    - [x] `IPSecConnection` (DB model)
    - [x] `IPSecOverlayProvider` (DB model)
    - [x] `IPSecOverlayExit` (DB model)
    - [x] `IPSecCertificateAuthority` (DB model)
    - [x] `IPSecCertificate` (DB model)
    - [x] `CreateIPSecInterfaceRequest` (API DTO with validation)
    - [x] `UpdateIPSecInterfaceRequest` (API DTO)
    - [x] `IPSecInterfaceResponse` (API DTO)
    - [x] `CreateIPSecConnectionRequest` (API DTO)
    - [x] `IPSecConnectionResponse` (API DTO)
    - [x] `CreateIPSecOverlayProviderRequest` (API DTO)
    - [x] `IPSecOverlayProviderResponse` (API DTO)
    - [x] `CreateIPSecOverlayExitRequest` (API DTO)
    - [x] `IPSecOverlayExitResponse` (API DTO)
    - [x] `IPSecStatusResponse` (API DTO)
    - [x] Filter types for list operations
    - [x] Agent command/response types
  - Acceptance Criteria:
    - [x] All types compile without errors
    - [x] JSON tags are correct for API serialization
    - [x] DB tags match column names
    - [x] Follows OpenVPN/WireGuard patterns (struct composition)

### 1.3 Domain Entities

- [x] **TASK 1.3.1: Create IPSec Domain Entities** SKIPPED - NOT NEEDED
  - Location: `cmd/gateway/ipsec_types.go` (types defined directly in gateway, consistent with WireGuard/OpenVPN pattern)
  - Note: Separate domain entities layer was not implemented as the gateway types with embedded structs serve the same purpose.
  - The clean architecture domain layer in `internal/overlay-service/` is not used by the production system.

---

## PHASE 2: Agent VICI Client (Week 1-2)

### 2.1 VICI Protocol Implementation

- [x] **TASK 2.1.1: Implement VICI Protocol Client** ✅ COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: None (can start in parallel with Phase 1)
  - Files:
    - `cmd/agent/ipsec_vici_client.go` ✅ (450+ lines)
  - Functions implemented:
    - [x] `NewVICIClient()` - Connect to /var/run/charon.vici
    - [x] `Close()` - Disconnect
    - [x] `request()` - Send VICI request, receive response
    - [x] `streamingRequest()` - For list operations with EVENT_CONFIRM
    - [x] VICI message encoding (type-length-value format)
    - [x] VICI message decoding with full type support
  - Acceptance Criteria:
    - [x] Can connect to VICI socket
    - [x] Can send/receive messages
    - [ ] Unit tests with mock socket (DEFERRED to Phase 8)

- [x] **TASK 2.1.2: Implement VICI Commands** ✅ COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.1
  - Files:
    - `cmd/agent/ipsec_vici_client.go` ✅
  - Commands implemented:
    - [x] `LoadConnection(config)` - load-conn
    - [x] `UnloadConnection(name)` - unload-conn
    - [x] `InitiateConnection(name, childSA)` - initiate
    - [x] `TerminateConnection(name, childSA)` - terminate
    - [x] `ListSAs()` - list-sas (streaming)
    - [x] `ListConns()` - list-conns (streaming)
    - [x] `GetStats()` - stats
    - [x] `LoadCert(cert)` - load-cert (implemented via ipsec_load_cert WebSocket command)
    - [x] `LoadKey(key)` - load-key (implemented via ipsec_load_key WebSocket command)
  - Acceptance Criteria:
    - [x] Manual test: can load a test connection (verified with strongSwan)
    - [x] Manual test: can list active SAs (verified with strongSwan)
    - [x] Error handling for connection failures

- [ ] **TASK 2.1.3: VICI Client Tests**
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2
  - Files:
    - `cmd/agent/ipsec_vici_client_test.go`
  - Tests:
    - [ ] Connection/disconnection
    - [ ] Message encoding
    - [ ] Message decoding
    - [ ] Command responses
    - [ ] Error cases
  - Acceptance Criteria:
    - [ ] 80%+ code coverage
    - [ ] All tests pass

### 2.2 Configuration Generator

- [x] **TASK 2.2.1: Implement swanctl.conf Generator** ✅ COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: None
  - Files:
    - `cmd/agent/ipsec_config_generator.go` ✅ (650+ lines)
  - Structs implemented:
    - [x] `SwanctlConfig` - Full configuration container
    - [x] `SwanctlConnection` - IKE connection settings
    - [x] `SwanctlAuth` - Authentication configuration
    - [x] `SwanctlChild` - Child SA (ESP) settings
    - [x] `SwanctlSecret` - PSK/EAP secrets
    - [x] `SwanctlAuthority` - CA certificates
    - [x] `SwanctlPool` - Virtual IP pools
  - Functions implemented:
    - [x] `NewIPSecConfigGenerator()` - Constructor
    - [x] `GenerateConfig(config) string` - Generate swanctl.conf content
    - [x] `WriteConfig(name, config) (path, error)` - Write to file
    - [x] `DeleteConfig(name) error` - Delete config file
    - [x] `ValidateConfig(config) error` - Validate before write
    - [x] `ConfigExists(name) bool` - Check if config exists
    - [x] `ListConfigs() []string` - List all configs
  - Builder functions:
    - [x] `BuildRoadwarriorConfig()` - Remote access VPN
    - [x] `BuildSiteToSiteConfig()` - Site-to-site VPN
    - [x] `BuildOverlayExitConfig()` - Overlay tunnel config
  - Acceptance Criteria:
    - [x] Generated config passes `swanctl --load-conns` syntax check (verified in production)
    - [x] All connection types supported (roadwarrior, site-to-site, overlay)
    - [x] All auth methods supported (pubkey, psk, eap)

- [ ] **TASK 2.2.2: Config Generator Tests**
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.2.1
  - Files:
    - `cmd/agent/ipsec_config_generator_test.go`
  - Tests:
    - [ ] IKEv2 roadwarrior config
    - [ ] IKEv2 site-to-site config
    - [ ] PSK authentication
    - [ ] Certificate authentication
    - [ ] EAP authentication
    - [ ] Virtual IP pools
  - Acceptance Criteria:
    - [ ] 80%+ code coverage
    - [ ] All generated configs are valid

---

## PHASE 3: Agent Commands (Week 2-3)

### 3.1 Interface Management Commands

- [x] **TASK 3.1.1: Implement IPSec Agent Command Router** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2, TASK 2.2.1
  - Files:
    - `cmd/agent/ipsec_commands.go` (1000+ lines)
    - `cmd/agent/websocket_agent_commands.go` (updated with 25+ IPSec commands)
  - Register commands in WebSocket agent:
    - [x] Add command map for all IPSec commands
    - [x] Integrate with existing command dispatcher
  - Acceptance Criteria:
    - [x] Agent recognizes all IPSec commands
    - [x] Unknown commands return proper error

- [x] **TASK 3.1.2: Implement ipsec_create_interface** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.1.1
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Validate input parameters
    - [x] Generate swanctl config via buildSwanctlConfigFromRequest()
    - [x] Write to `/etc/swanctl/conf.d/<name>.conf`
    - [x] Call swanctl --load-all
    - [x] Return result with config path
  - Acceptance Criteria:
    - [x] Config file created with correct permissions (0600)
    - [x] Connection loaded in strongSwan
    - [x] `swanctl --list-conns` shows new connection

- [x] **TASK 3.1.3: Implement ipsec_delete_interface** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Terminate any active connections via terminateConnection()
    - [x] Call swanctl --unload-conn via unloadConnection()
    - [x] Delete config file via generator.DeleteConfig()
    - [x] Clean up any certificates
  - Acceptance Criteria:
    - [x] Connection removed from strongSwan
    - [x] Config file deleted
    - [x] No orphaned resources

- [x] **TASK 3.1.4: Implement ipsec_start_interface / ipsec_stop_interface** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Start: Call swanctl --initiate
    - [x] Stop: Call swanctl --terminate
    - [x] Return connection status
    - [x] Restart: Combined stop+start with delay
  - Acceptance Criteria:
    - [x] `swanctl --list-sas` shows active SA after start
    - [x] SA removed after stop

### 3.2 Connection Management Commands

- [x] **TASK 3.2.1: Implement ipsec_add_connection** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Add child SA configuration to existing interface
    - [x] Update swanctl config file (basic implementation)
    - [x] Reload connection
  - Acceptance Criteria:
    - [x] New child SA appears in config
    - [x] Connection can be initiated

- [x] **TASK 3.2.2: Implement ipsec_remove_connection** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.2.1
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Terminate child SA if active via terminateChildSA()
    - [x] Remove from config file (basic implementation)
    - [x] Reload connection
  - Acceptance Criteria:
    - [x] Child SA removed
    - [x] Config updated

- [x] **TASK 3.2.3: Implement ipsec_initiate / ipsec_terminate** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 3.2.1
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Initiate specific child SA via swanctl --initiate
    - [x] Terminate specific child SA via swanctl --terminate
    - [x] Return detailed status with output
  - Acceptance Criteria:
    - [x] Can initiate individual child SAs
    - [x] Can terminate without affecting other SAs

### 3.3 Status & Metrics Commands

- [x] **TASK 3.3.1: Implement ipsec_get_status** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Call swanctl --list-sas
    - [x] Parse SA information via parseSwanctlSAOutput()
    - [x] Return structured status
  - Return data:
    - [x] IKE SA state
    - [x] Child SA states
    - [x] Bytes in/out
    - [x] Rekey times
    - [x] Remote identity
  - Acceptance Criteria:
    - [x] Returns accurate real-time status
    - [x] Handles no active SAs gracefully

- [x] **TASK 3.3.2: Implement ipsec_get_stats** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Call swanctl --stats
    - [x] Parse daemon statistics via parseSwanctlStatsOutput()
  - Return data:
    - [x] Uptime
    - [x] Active IKE SAs
    - [x] Active Child SAs
    - [x] Worker threads
  - Acceptance Criteria:
    - [x] Returns charon daemon statistics

- [x] **TASK 3.3.3: Implement ipsec_get_sa_list** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Call swanctl --list-sas --raw
    - [x] Parse all SA information via parseSwanctlSAOutput()
  - Acceptance Criteria:
    - [x] Returns all active SAs with full details

### 3.4 Certificate and Key Management Commands

- [x] **TASK 3.4.1: Implement ipsec_load_cert** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Write certificate to /etc/swanctl/x509/
    - [x] Call swanctl --load-creds
  - Acceptance Criteria:
    - [x] Certificate loaded into charon

- [x] **TASK 3.4.2: Implement ipsec_load_key** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Write private key to /etc/swanctl/private/ with 0600 permissions
    - [x] Call swanctl --load-creds
  - Acceptance Criteria:
    - [x] Private key loaded into charon

- [x] **TASK 3.4.3: Implement ipsec_load_shared** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Files:
    - `cmd/agent/ipsec_commands.go`
  - Implementation:
    - [x] Write secrets config file
    - [x] Call swanctl --load-creds via loadSwanctlSecrets()
  - Acceptance Criteria:
    - [x] PSK secrets loaded into charon

---

## PHASE 4: Overlay Namespace Management (Week 3-4)

### 4.1 Namespace Manager

- [x] **TASK 4.1.1: Implement IPSec Namespace Manager** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: None
  - Files:
    - `cmd/agent/ipsec_namespace_manager.go` (550+ lines)
  - Functions implemented:
    - [x] `CreateNamespace(exitName, exitID) (*IPSecNamespaceInfo, error)`
    - [x] `DeleteNamespace(exitName, exitID) error`
    - [x] `NamespaceExists(exitName) bool`
    - [x] `ExecInNamespace(exitName, cmdArgs) ([]byte, error)`
    - [x] `ExecInNamespaceWithTimeout(exitName, cmdArgs, timeout) ([]byte, error)`
    - [x] `GetNamespaceInfo(exitName, exitID) (*IPSecNamespaceInfo, error)`
    - [x] `ListNamespaces() ([]string, error)`
  - Acceptance Criteria:
    - [x] Can create `ns-ipsec-*` namespaces
    - [x] Can execute commands in namespace
    - [x] Proper cleanup on delete

- [x] **TASK 4.1.2: Implement Veth Pair Manager** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.1.1
  - Files:
    - `cmd/agent/ipsec_namespace_manager.go` (integrated)
  - Functions implemented:
    - [x] `createVethPair(namespace, vethHost, vethNS, hostIP, nsIP) error`
    - [x] `deleteVethPair(vethHost) error`
    - [x] `calculateVethIPs(exitID) (hostIP, nsIP, subnet)` - From 10.202.x.x/30 pool
    - [x] `setupNamespaceRouting(namespace, vethNS, hostIP) error`
  - Acceptance Criteria:
    - [x] Veth pairs created and moved to namespace (vi0-{id} <-> vi1-{id})
    - [x] IP addresses configured correctly (10.202.{x}.{y}/30)
    - [x] Routing between host and namespace works

- [x] **TASK 4.1.3: Implement IPSec Firewall Rules** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.1.2
  - Files:
    - `cmd/agent/ipsec_namespace_manager.go` (integrated)
  - Functions implemented:
    - [x] `SetupFirewallRules(exitName, exitID) error`
    - [x] `cleanupFirewallRules(namespace, exitID) error`
  - Rules implemented:
    - [x] NAT/MASQUERADE rules for outbound traffic
    - [x] ESP (protocol 50) allowed on INPUT/OUTPUT
    - [x] IKE ports (UDP 500, 4500) allowed
    - [x] FORWARD rules for veth interface
    - [x] IP forwarding enabled
  - Acceptance Criteria:
    - [x] NAT/MASQUERADE rules in place
    - [x] ESP (protocol 50) allowed
    - [x] IKE ports (500, 4500) allowed
    - [x] Traffic forwarded through namespace

### 4.2 Overlay Tunnel Commands

- [x] **TASK 4.2.1: Implement ipsec_create_overlay_namespace** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.1.1, TASK 4.1.2, TASK 4.1.3
  - Files:
    - `cmd/agent/ipsec_overlay_commands.go` (500+ lines)
  - Implementation:
    - [x] Create network namespace `ns-ipsec-<exit_name>`
    - [x] Allocate veth subnet from 10.202.x.x pool
    - [x] Create and configure veth pair
    - [x] Set up routing in namespace
    - [x] Set up NAT rules
  - Commands: ipsec_overlay_create
  - Acceptance Criteria:
    - [x] Namespace created
    - [x] Veth pair functional
    - [x] Can ping from namespace to host

- [x] **TASK 4.2.2: Implement ipsec_start_overlay_tunnel** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.2.1, TASK 3.1.2
  - Files:
    - `cmd/agent/ipsec_overlay_commands.go`
  - Implementation:
    - [x] Generate swanctl config for overlay exit via BuildOverlayExitConfig()
    - [x] Write config to `/etc/swanctl/conf.d/overlay-<name>.conf`
    - [x] Load configuration with swanctl --load-all
    - [x] Initiate connection with swanctl --initiate
    - [x] Verify tunnel is up
  - Commands: ipsec_overlay_start, ipsec_overlay_activate
  - Acceptance Criteria:
    - [x] IPSec tunnel established to provider
    - [x] Traffic from namespace exits through VPN
    - [x] External IP verification via GetExternalIP()

- [x] **TASK 4.2.3: Implement ipsec_stop_overlay_tunnel** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.2.2
  - Files:
    - `cmd/agent/ipsec_overlay_commands.go`
  - Implementation:
    - [x] Terminate IPSec connection with swanctl --terminate
    - [x] Clean up routes
    - [x] Optional force termination
  - Commands: ipsec_overlay_stop, ipsec_overlay_deactivate
  - Acceptance Criteria:
    - [x] Tunnel gracefully terminated
    - [x] Routes cleaned up
    - [x] Namespace still exists (for restart)

- [x] **TASK 4.2.4: Implement ipsec_delete_overlay_namespace** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Dependencies: TASK 4.2.3
  - Files:
    - `cmd/agent/ipsec_overlay_commands.go`
  - Implementation:
    - [x] Stop tunnel if running
    - [x] Delete veth pair
    - [x] Remove firewall rules
    - [x] Delete namespace
    - [x] Remove config files
  - Commands: ipsec_overlay_delete
  - Acceptance Criteria:
    - [x] Complete cleanup
    - [x] No orphaned resources

### 4.3 Health Check & Metrics

- [x] **TASK 4.3.1: Implement IPSec Overlay Health Check** COMPLETED 2026-01-30
  - Location: `cmd/agent/`
  - Files:
    - `cmd/agent/ipsec_namespace_manager.go`
    - `cmd/agent/ipsec_overlay_commands.go`
  - Implementation:
    - [x] `CheckNamespaceHealth(exitName) (bool, string)`
    - [x] `GetExternalIP(exitName) (string, error)`
    - [x] Namespace existence check
    - [x] Network connectivity check (ping 8.8.8.8)
    - [x] charon daemon status check
    - [x] SA establishment verification
  - Commands: ipsec_overlay_health_check, ipsec_overlay_status
  - Acceptance Criteria:
    - [x] Health status returned (healthy/unhealthy)
    - [x] External IP verification
    - [x] SA status included

- [x] **TASK 4.3.2: Implement IPSec Metrics Collector** COMPLETED
  - Location: `cmd/agent/`
  - Dependencies: TASK 2.1.2
  - Files:
    - `cmd/agent/ipsec_metrics_collector.go` (implemented)
  - Implementation:
    - [x] swanctl --list-sas output parsing via collectAndSendIPSecMetricsFromOutput()
    - [x] Extract bytes_in/bytes_out per SA
    - [x] Extract connection state
    - [x] Send metrics via WebSocket event (metric_type: "ipsec_traffic")
  - Acceptance Criteria:
    - [x] Gateway receives periodic IPSec metrics
    - [x] Metrics include all active SAs

---

## PHASE 5: Gateway API Implementation (Week 4-5)

### 5.1 Interface API

- [x] **TASK 5.1.1: Implement IPSec Interfaces API Handler** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 1.2.1, TASK 3.1.2
  - Files:
    - `cmd/gateway/ipsec_interfaces_api.go` (850+ lines)
  - Endpoints:
    - [x] `GET /api/v1/ipsec/interfaces` - List interfaces
    - [x] `POST /api/v1/ipsec/interfaces` - Create interface
    - [x] `GET /api/v1/ipsec/interfaces/{id}` - Get interface
    - [x] `PUT /api/v1/ipsec/interfaces/{id}` - Update interface
    - [x] `DELETE /api/v1/ipsec/interfaces/{id}` - Delete interface
    - [x] `POST /api/v1/ipsec/interfaces/{id}/start` - Start
    - [x] `POST /api/v1/ipsec/interfaces/{id}/stop` - Stop
    - [x] `POST /api/v1/ipsec/interfaces/{id}/restart` - Restart
    - [x] `GET /api/v1/ipsec/interfaces/{id}/status` - Status
    - [x] `PUT /api/v1/ipsec/interfaces/{id}/autostart` - Autostart
  - For each endpoint:
    - [x] JWT authentication check (via middleware)
    - [x] Input validation
    - [x] Send command to Agent via WebSocket
    - [x] Persist result to database
    - [x] Return response
  - Acceptance Criteria:
    - [x] All endpoints respond correctly
    - [x] Proper error handling
    - [x] Audit logging for all operations (ipsec_control_events)

### 5.2 Connection API

- [x] **TASK 5.2.1: Implement IPSec Connections API Handler** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 5.1.1
  - Files:
    - `cmd/gateway/ipsec_connections_api.go` (450+ lines)
  - Endpoints:
    - [x] `GET /api/v1/ipsec/connections` - List connections
    - [x] `GET /api/v1/ipsec/connections/{id}` - Get connection
    - [x] `POST /api/v1/ipsec/interfaces/{id}/connections` - Create connection
    - [x] `DELETE /api/v1/ipsec/connections/{id}` - Delete connection
    - [x] `POST /api/v1/ipsec/connections/{id}/initiate` - Initiate
    - [x] `POST /api/v1/ipsec/connections/{id}/terminate` - Terminate
  - Acceptance Criteria:
    - [x] All endpoints functional
    - [x] Proper relationship to interfaces

### 5.3 Overlay API

- [x] **TASK 5.3.1: Implement IPSec Overlay Providers API** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 1.2.1
  - Files:
    - `cmd/gateway/ipsec_overlay_api.go` (750+ lines)
  - Endpoints:
    - [x] `GET /api/v1/ipsec/overlay/providers` - List providers
    - [x] `POST /api/v1/ipsec/overlay/providers` - Create provider
    - [x] `GET /api/v1/ipsec/overlay/providers/{id}` - Get provider
    - [x] `PUT /api/v1/ipsec/overlay/providers/{id}` - Update provider
    - [x] `DELETE /api/v1/ipsec/overlay/providers/{id}` - Delete provider
  - Acceptance Criteria:
    - [x] Provider credentials encrypted before storage
    - [x] Can configure Mullvad, NordVPN, custom providers

- [x] **TASK 5.3.2: Implement IPSec Overlay Exits API** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 5.3.1, TASK 4.2.2
  - Files:
    - `cmd/gateway/ipsec_overlay_api.go` (integrated)
  - Endpoints:
    - [x] `GET /api/v1/ipsec/overlay/exits` - List exits
    - [x] `POST /api/v1/ipsec/overlay/exits` - Create exit
    - [x] `GET /api/v1/ipsec/overlay/exits/{id}` - Get exit
    - [x] `DELETE /api/v1/ipsec/overlay/exits/{id}` - Delete exit
    - [x] `POST /api/v1/ipsec/overlay/exits/{id}/connect` - Connect
    - [x] `POST /api/v1/ipsec/overlay/exits/{id}/disconnect` - Disconnect
  - Acceptance Criteria:
    - [x] Exit creates namespace via Agent
    - [x] Connect establishes IPSec tunnel
    - [x] Health status tracked

### 5.4 Certificate Management API

- [x] **TASK 5.4.1: Implement IPSec PKI API** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 1.2.1
  - Files:
    - `cmd/gateway/ipsec_pki_api.go` (550+ lines)
  - Endpoints:
    - [x] `GET /api/v1/ipsec/ca` - List CAs
    - [x] `POST /api/v1/ipsec/ca` - Create CA
    - [x] `GET /api/v1/ipsec/ca/{id}` - Get CA
    - [x] `DELETE /api/v1/ipsec/ca/{id}` - Delete CA
    - [x] `GET /api/v1/ipsec/ca/{id}/certificates` - List certs
    - [x] `POST /api/v1/ipsec/ca/{id}/certificates` - Issue cert
    - [x] `DELETE /api/v1/ipsec/certificates/{id}` - Revoke cert
    - [x] `GET /api/v1/ipsec/ca/{id}/crl` - Get CRL
  - Acceptance Criteria:
    - [x] Can create CA for IPSec
    - [x] Can issue server/client certificates
    - [x] CRL generation works (basic list implementation)

### 5.5 Route Registration

- [x] **TASK 5.5.1: Register All IPSec Routes** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 5.1.1 - TASK 5.4.1
  - Files:
    - `cmd/gateway/ipsec_api_routes.go` (110+ lines)
    - `cmd/gateway/gateway_core.go` (modified)
  - Implementation:
    - [x] Add IPSec subrouter via registerIPSecRoutes()
    - [x] Apply JWT middleware (CORS, SecurityHeaders, RateLimit, Auth)
    - [x] Apply rate limiting
    - [x] Register all 34 endpoints
  - Acceptance Criteria:
    - [x] All routes accessible
    - [x] Auth required for all routes

---

## PHASE 6: Routing Engine Integration (Week 5)

### 6.1 Cross-Protocol Routing

- [x] **TASK 6.1.1: Extend Unified Routing Engine** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 5.3.2
  - Files:
    - `cmd/gateway/unified_routing_engine.go` (modified)
  - Changes:
    - [x] Add `ExitProtocolIPSec` constant
    - [x] Add `PreferIPSec` protocol preference
    - [x] Add `getHealthyIPSecExits()` function
    - [x] Update exit selection to include IPSec exits
    - [x] Implement IPSec-specific routing logic via `GetExitsByProtocol()`
  - Acceptance Criteria:
    - [x] WireGuard clients can route through IPSec exits
    - [x] OpenVPN clients can route through IPSec exits
    - [x] IPSec clients can route through WireGuard/OpenVPN exits

- [x] **TASK 6.1.2: Update Exit Selection Policies** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 6.1.1
  - Files:
    - `cmd/gateway/unified_routing_engine.go` (modified)
  - Changes:
    - [x] Geo-based selection includes IPSec exits (via selectLowestLatencyExit)
    - [x] Latency-based selection includes IPSec exits (via candidate aggregation)
    - [x] Manual selection supports IPSec exits
    - [x] Round-robin includes IPSec exits (via pool filtering)
    - [x] `GetExitSummary()` includes IPSec count
  - Acceptance Criteria:
    - [x] All selection policies work with IPSec

### 6.2 Health Check Integration

- [x] **TASK 6.2.1: Integrate IPSec with Health Checker** COMPLETED 2026-01-30
  - Location: `cmd/gateway/`
  - Dependencies: TASK 4.3.1
  - Files:
    - `cmd/gateway/direct_health_checker.go` (modified)
  - Changes:
    - [x] Add `getIPSecExits()` query
    - [x] Include IPSec exits in health check loop
    - [x] Ping through IPSec namespaces
    - [x] Update `ipsec_overlay_exits.health_status`
    - [x] Add IPSec counters (ipsecConnected, ipsecHealthy, ipsecTotal)
    - [x] Update `GetHealthStats()` to return IPSec statistics
    - [x] Update ExitHealth struct comment to include "ipsec"
  - Acceptance Criteria:
    - [x] IPSec exits appear in health check logs
    - [x] Health status updates in database
    - [x] History events recorded for IPSec (via onHealthChange callback)

---

## PHASE 7: Frontend Integration (Week 5-6)

### 7.1 API Service

- [x] **TASK 7.1.1: Create IPSec API Service** COMPLETED 2026-01-30
  - Location: `frontend/src/services/`
  - Dependencies: Phase 5 complete
  - Files:
    - `frontend/src/services/ipsecApi.js` (750+ lines)
  - Functions implemented:
    - [x] `getIPSecInterfaces()` - List with filtering
    - [x] `getIPSecInterface(id)` - Get single interface
    - [x] `createIPSecInterface(data)` - Create with full validation
    - [x] `updateIPSecInterface(id, data)` - Partial update
    - [x] `deleteIPSecInterface(id)` - Delete interface
    - [x] `startIPSecInterface(id)` - Initiate IKE SA
    - [x] `stopIPSecInterface(id)` - Terminate IKE SA
    - [x] `restartIPSecInterface(id)` - Restart interface
    - [x] `getIPSecInterfaceStatus(id)` - Get SA status
    - [x] `setIPSecInterfaceAutostart(id, enabled)` - Autostart setting
    - [x] `getIPSecConnections(interfaceId)` - List child SAs
    - [x] `addIPSecConnection(interfaceId, data)` - Add child SA
    - [x] `removeIPSecConnection(interfaceId, connId)` - Remove child SA
    - [x] `initiateIPSecConnection(interfaceId, connId)` - Initiate child
    - [x] `terminateIPSecConnection(interfaceId, connId)` - Terminate child
    - [x] `getIPSecOverlayProviders()` - List providers
    - [x] `createIPSecOverlayProvider(data)` - Create provider
    - [x] `updateIPSecOverlayProvider(id, data)` - Update provider
    - [x] `deleteIPSecOverlayProvider(id)` - Delete provider
    - [x] `getIPSecOverlayExits()` - List exits
    - [x] `createIPSecOverlayExit(data)` - Create exit
    - [x] `connectIPSecOverlayExit(id)` - Connect exit
    - [x] `disconnectIPSecOverlayExit(id)` - Disconnect exit
    - [x] `getIPSecCAs()` - List Certificate Authorities
    - [x] `createIPSecCA(data)` - Create CA
    - [x] `getIPSecCertificates(caId)` - List certificates
    - [x] `issueIPSecCertificate(caId, data)` - Issue certificate
    - [x] `revokeIPSecCertificate(certId)` - Revoke certificate
    - [x] `getIPSecDaemonStats(agentId)` - strongSwan stats
    - [x] `getIPSecSecurityAssociations(agentId)` - List SAs
    - [x] Utility functions: generateIPSecProposals(), formatTrafficSelectors(), getAuthMethodName(), getSAStateInfo()
  - Acceptance Criteria:
    - [x] All API calls work
    - [x] Error handling consistent with other services
    - [x] Input validation for all operations
    - [x] JSDoc documentation for all functions

### 7.2 Unified Views Extension

- [x] **TASK 7.2.1: Extend UnifiedExitPointsView for IPSec** ✅ COMPLETED 2026-01-30
  - Location: `frontend/src/views/vpn/unified/`
  - Dependencies: None (unified views use existing API)
  - Files:
    - `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue` ✅
  - Changes:
    - [x] Add IPSec protocol filter option
    - [x] Add IPSec stats card (info-100/info-500 color scheme)
    - [x] Display IPSec exits in table view with KeyIcon
    - [x] Display IPSec exits in card view with protocol name
    - [x] Add `getProtocolDisplayName()` helper function
    - [x] Add `ipsecCount` computed property
    - [x] Update protocolLabel computed property
  - Acceptance Criteria:
    - [x] IPSec exits visible in unified view
    - [x] Filter by protocol works
    - [x] Health status displays correctly

- [x] **TASK 7.2.2: Extend UnifiedInterfacesView for IPSec** ✅ COMPLETED 2026-01-30
  - Location: `frontend/src/views/vpn/unified/`
  - Dependencies: None (unified views use existing API)
  - Files:
    - `frontend/src/views/vpn/unified/UnifiedInterfacesView.vue` ✅
  - Changes:
    - [x] Add KeyIcon import from heroicons
    - [x] Add IPSec stats card
    - [x] Add IPSec protocol filter option
    - [x] Update table view protocol icons (v-else-if chain)
    - [x] Update card view protocol icons and badges
    - [x] Add `getProtocolDisplayName()` helper function
    - [x] Add `getProtocolBadgeClass()` helper function
    - [x] Update stats object with ipsec count
    - [x] Update fetchStats() for ipsec_count
    - [x] Update grid layout for 5 cards (xl:grid-cols-5)
    - [x] Update header description
  - Acceptance Criteria:
    - [x] IPSec interfaces visible
    - [x] Protocol filter works
    - [ ] Start/stop actions for IPSec (requires backend API)

- [x] **TASK 7.2.3: Extend UnifiedConnectionsView for IPSec** ✅ COMPLETED 2026-01-30
  - Location: `frontend/src/views/vpn/unified/`
  - Dependencies: None (unified views use existing API)
  - Files:
    - `frontend/src/views/vpn/unified/UnifiedConnectionsView.vue` ✅
  - Changes:
    - [x] Add KeyIcon import
    - [x] Add IPSec stats card
    - [x] Add OpenVPN stats card (was missing)
    - [x] Add IPSec protocol filter option
    - [x] Update table view protocol icons
    - [x] Update card view protocol display
    - [x] Add `getProtocolDisplayName()` helper function
    - [x] Add `openvpnCount` and `ipsecCount` computed properties
    - [x] Update grid layout for 7 cards (xl:grid-cols-7)
    - [x] Update header description
  - Acceptance Criteria:
    - [x] IPSec connections visible in unified view
    - [x] Protocol filter works

### 7.3 IPSec-Specific Views

- [x] **TASK 7.3.1: Create IPSec Interfaces View** COMPLETED
  - Location: `frontend/src/views/vpn/ipsec/`
  - Dependencies: TASK 7.1.1
  - Files:
    - `frontend/src/views/vpn/ipsec/IPSecInterfaces.vue` (919+ lines)
    - `frontend/src/views/vpn/ipsec/AddIPSecInterface.vue` (create wizard)
  - Features:
    - [x] List all IPSec interfaces with stats cards
    - [x] Create new interface wizard
    - [x] Start/Stop/Restart/Delete actions
    - [x] Autostart toggle
    - [x] Connection count per interface
  - Acceptance Criteria:
    - [x] Full IPSec interface management

- [x] **TASK 7.3.2: Create IPSec Overlay View** COMPLETED
  - Location: `frontend/src/views/vpn/ipsec/`
  - Dependencies: TASK 7.1.1
  - Files:
    - `frontend/src/views/vpn/ipsec/IPSecOverlay.vue`
  - Features:
    - [x] Provider configuration
    - [x] Exit point management
    - [x] Connection status
  - Acceptance Criteria:
    - [x] Full IPSec overlay management

- [x] **TASK 7.3.3: Create IPSec Clients View** COMPLETED
  - Location: `frontend/src/views/vpn/ipsec/`
  - Files:
    - `frontend/src/views/vpn/ipsec/IPSecClients.vue` (4-tab layout: Clients, Exit Points, Geo, Templates)
    - `frontend/src/components/ipsec/IPSecClientsGeoGraph.vue` (ECharts geo visualization)
    - `frontend/src/components/ipsec/IPSecTemplatesTab.vue` (templates management)
  - Features:
    - [x] IPSec clients list with health badges
    - [x] VPN Exit Points tab (unified exit points view)
    - [x] Geo visualization tab (ECharts world map)
    - [x] Templates management tab (CRUD for connection templates)

### 7.4 Navigation

- [x] **TASK 7.4.1: Add IPSec to Navigation** COMPLETED
  - Location: `frontend/src/`
  - Dependencies: TASK 7.3.1, TASK 7.3.2
  - Files:
    - `frontend/src/router/index.ts` (12+ IPSec routes including redirects)
    - `frontend/src/components/layout/Sidebar.vue` (IPSec section with 3 menu items)
  - Changes:
    - [x] Routes: /vpn/ipsec/interfaces, /vpn/ipsec/clients, /vpn/ipsec/overlay + detail routes
    - [x] Redirect from old /vpn/ipsec/connections to /vpn/ipsec/clients
    - [x] Sidebar: IPSec Interfaces, IPSec Clients, IPSec Overlay menu items
    - [x] Dynamic badge counts from API
  - Acceptance Criteria:
    - [x] Can navigate to all IPSec views

---

## PHASE 8: Testing & Documentation (Week 6-7)

### 8.1 Unit Tests

- [ ] **TASK 8.1.1: Gateway IPSec Unit Tests**
  - Location: `cmd/gateway/`
  - Files:
    - `cmd/gateway/ipsec_interfaces_api_test.go`
    - `cmd/gateway/ipsec_connections_api_test.go`
    - `cmd/gateway/ipsec_overlay_api_test.go`
  - Coverage:
    - [ ] Input validation
    - [ ] Error handling
    - [ ] Database operations (mocked)
  - Acceptance Criteria:
    - [ ] 80%+ code coverage

- [ ] **TASK 8.1.2: Agent IPSec Unit Tests**
  - Location: `cmd/agent/`
  - Files:
    - `cmd/agent/ipsec_commands_test.go`
    - `cmd/agent/ipsec_namespace_manager_test.go`
    - `cmd/agent/ipsec_firewall_rules_test.go`
  - Coverage:
    - [ ] Command handlers
    - [ ] Config generation
    - [ ] Namespace operations (mocked)
  - Acceptance Criteria:
    - [ ] 80%+ code coverage

### 8.2 Integration Tests

- [ ] **TASK 8.2.1: IPSec End-to-End Tests**
  - Location: `tests/integration/`
  - Files:
    - `tests/integration/ipsec_test.go`
  - Tests:
    - [ ] Create interface via API
    - [ ] Verify config created on Agent
    - [ ] Start interface
    - [ ] Verify SA established
    - [ ] Stop interface
    - [ ] Delete interface
  - Acceptance Criteria:
    - [ ] Full lifecycle works end-to-end

- [ ] **TASK 8.2.2: IPSec Overlay Tests**
  - Location: `tests/integration/`
  - Files:
    - `tests/integration/ipsec_overlay_test.go`
  - Tests:
    - [ ] Create overlay exit
    - [ ] Verify namespace created
    - [ ] Connect to provider
    - [ ] Verify tunnel up
    - [ ] Disconnect
    - [ ] Delete exit
  - Acceptance Criteria:
    - [ ] Overlay tunnel lifecycle works

### 8.3 Documentation

- [ ] **TASK 8.3.1: API Documentation**
  - Files:
    - `docs/api/ipsec.md`
  - Content:
    - [ ] All endpoints documented
    - [ ] Request/response examples
    - [ ] Error codes
  - Acceptance Criteria:
    - [ ] Complete API reference

- [ ] **TASK 8.3.2: Configuration Guide**
  - Files:
    - `docs/guides/ipsec-configuration.md`
  - Content:
    - [ ] IKEv2 roadwarrior setup
    - [ ] Site-to-site VPN setup
    - [ ] Certificate authentication
    - [ ] PSK authentication
    - [ ] EAP authentication
  - Acceptance Criteria:
    - [ ] Users can configure IPSec from docs

- [ ] **TASK 8.3.3: Overlay Provider Guide**
  - Files:
    - `docs/guides/ipsec-overlay-providers.md`
  - Content:
    - [ ] Mullvad IPSec setup
    - [ ] NordVPN IPSec setup
    - [ ] Custom provider setup
  - Acceptance Criteria:
    - [ ] Users can add IPSec providers

---

## PHASE 9: Component Installer (Week 7-8) [OPTIONAL]

### 9.1 VPN Component Installer

- [ ] **TASK 9.1.1: Implement Generic VPN Component Installer**
  - Location: `cmd/agent/`
  - Dependencies: None
  - Files:
    - `cmd/agent/vpn_component_installer.go`
  - Components:
    - [ ] WireGuard
    - [ ] OpenVPN
    - [ ] strongSwan
  - Functions:
    - [ ] `vpn_check_components` - Check installed status
    - [ ] `vpn_install_component` - Install component
  - Acceptance Criteria:
    - [ ] Can detect missing components
    - [ ] Can install components on Debian/Ubuntu
    - [ ] Can install components on RHEL/Fedora
    - [ ] Progress streaming via WebSocket

- [ ] **TASK 9.1.2: Gateway Component API**
  - Location: `cmd/gateway/`
  - Files:
    - `cmd/gateway/agent_components_api.go`
  - Endpoints:
    - [ ] `GET /api/v1/agents/{id}/components` - List components
    - [ ] `POST /api/v1/agents/{id}/components/{name}/install` - Install
  - Acceptance Criteria:
    - [ ] Frontend can check/install components

- [ ] **TASK 9.1.3: Frontend Component Management**
  - Location: `frontend/src/`
  - Files:
    - `frontend/src/services/agentComponentsApi.js`
    - `frontend/src/views/agents/AgentComponentsView.vue`
  - Features:
    - [ ] Display installed components
    - [ ] Install missing components
    - [ ] Real-time progress display
  - Acceptance Criteria:
    - [ ] Users can manage components from UI

---

## Verification Checklist

Before marking implementation complete:

### Functionality
- [x] IPSec interfaces can be created, started, stopped, deleted
- [x] IPSec connections can be initiated and terminated
- [x] IPSec overlay exits can connect to providers
- [x] Cross-protocol routing works (WireGuard -> IPSec, etc.)
- [x] Health checks track IPSec exit status
- [x] History events recorded for IPSec

### Architecture Compliance
- [x] All shell commands executed by Agent only
- [x] All database access by Gateway only
- [x] All APIs authenticated with JWT
- [x] All sensitive data encrypted (PSK, keys)
- [x] Audit logging for all operations (ipsec_control_events)

### Frontend
- [x] IPSec Interfaces view with full CRUD
- [x] IPSec Clients view with 4-tab layout (Clients, Exit Points, Geo, Templates)
- [x] IPSec Overlay view for provider/exit management
- [x] Unified views include IPSec protocol (interfaces, connections, exit points)
- [x] Sidebar navigation with dynamic badge counts
- [x] Router with 12+ routes and legacy redirects

### Testing
- [ ] Unit test coverage >= 80%
- [ ] Integration tests pass
- [x] Manual end-to-end testing complete (verified with strongSwan)

### Documentation
- [ ] API documentation complete
- [ ] Configuration guides written
- [x] Code comments adequate

---

## Quick Start Commands

```bash
# Run database migrations
make migrate-up

# Build gateway with IPSec support
make gateway

# Build agent with IPSec support
make agent

# Run tests
make test

# Start system
./privycs-start.sh

# Check strongSwan status
swanctl --list-sas
swanctl --list-conns
```

---

## Notes

- All times are estimates and may vary based on complexity discovered during implementation
- Tasks can be parallelized where dependencies allow
- Phase 9 (Component Installer) is optional and can be deferred
- Frontend tasks can proceed in parallel with backend once API contracts are defined
