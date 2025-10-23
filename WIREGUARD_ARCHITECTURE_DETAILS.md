# WireGuard Implementation Architecture - Technical Deep Dive

## File Structure & Code Locations

### Domain Layer Files

```
internal/vpn-service/domain/entities/
├── vpn_interface.go (244 lines)
│   ├── VPNInterfaceType enum (WireGuard, OpenVPN, IPSec)
│   ├── InterfaceStatus enum (Down, Up, Configuring, Error)
│   ├── InterfaceConfig struct
│   │   ├── Address []string
│   │   ├── ListenPort int
│   │   ├── DNS []string
│   │   ├── MTU int
│   │   ├── PreUp/PostUp/PreDown/PostDown []string
│   │   └── CustomOptions map[string]interface{}
│   ├── InterfaceStats struct
│   │   ├── BytesReceived/Transmitted
│   │   ├── PacketsReceived/Transmitted
│   │   ├── PeersConnected/TotalPeers
│   │   └── Uptime time.Duration
│   ├── InterfaceHealth struct (HealthStatus, Score 0-100)
│   └── Business Logic Methods:
│       ├── NewVPNInterface()
│       ├── Start(), MarkUp(), MarkDown(), MarkError()
│       ├── UpdateStatistics()
│       └── UpdateConfig()
│
├── peer.go (274 lines)
│   ├── PeerStatus enum (Active, Inactive, Handshaking, Disabled)
│   ├── Peer struct
│   │   ├── ID, InterfaceID, Name, PublicKey, PresharedKey
│   │   ├── AllowedIPs []net.IPNet
│   │   ├── Endpoint *net.UDPAddr
│   │   ├── PersistentKeepalive int
│   │   ├── Status, LastHandshake, TransferRX/TX
│   │   ├── Metadata map[string]string
│   │   └── ExpiresAt *time.Time
│   └── Business Logic Methods:
│       ├── NewPeer()
│       ├── SetEndpoint(), SetPresharedKey(), SetKeepalive()
│       ├── UpdateHandshake(), UpdateTransferStats()
│       ├── Enable(), Disable(), SetExpiration()
│       ├── AddAllowedIP(), RemoveAllowedIP()
│       ├── IsActive(), IsExpired()
│       └── ToWireGuardConfig() → string
│
├── firewall.go (firewall entity - separate from system firewall manager)
└── ip_pool.go (IP allocation management)

internal/vpn-service/domain/repositories/
├── vpn_interface_repository.go
├── vpn_interface_repository_test.go
├── peer_repository.go
└── peer_repository_test.go
```

### Infrastructure Layer Files

```
internal/vpn-service/infrastructure/

wireguard/
├── interface_manager.go (654 lines)
│   ├── Type: InterfaceManager
│   │   ├── Fields: keyManager, configPath, systemdPath
│   │   └── Methods:
│   │       ├── CreateInterface() - Write config, enable systemd
│   │       ├── UpdateInterface() - Stop, update config, restart
│   │       ├── StartInterface() - wg-quick up
│   │       ├── StopInterface() - wg-quick down
│   │       ├── DeleteInterface() - Remove config, disable service
│   │       ├── GetInterfaceStatus() - Parse wg show output
│   │       └── (Validation & Formatting methods)
│   │
│   ├── Type: InterfaceSection
│   │   ├── PrivateKey, Address[], ListenPort, DNS[]
│   │   ├── MTU, Table, PreUp/PostUp/PreDown/PostDown
│   │   └── SaveConfig bool
│   │
│   ├── Type: PeerSection
│   │   ├── PublicKey, PresharedKey
│   │   ├── AllowedIPs[], Endpoint
│   │   └── PersistentKeepalive
│   │
│   └── Implementation Details:
│       ├── Validation: Interface names, addresses, ports, keys
│       ├── Config formatting with formatInterfaceSection()
│       ├── File I/O with permissions 0600
│       ├── systemd service management (wg-quick@interface)
│       └── Health score calculation based on peer status
│
├── interface_manager_test.go (comprehensive test suite)
│
├── key_manager.go (143 lines)
│   ├── Type: KeyManager
│   ├── Methods:
│   │   ├── GenerateKeyPair() → *KeyPair
│   │   ├── GeneratePrivateKey() → string (32 bytes, base64)
│   │   ├── DerivePublicKey() → string
│   │   ├── GeneratePresharedKey() → string
│   │   └── Validation methods
│   │
│   └── Implementation:
│       ├── Uses crypto/rand for randomness
│       ├── Curve25519 clamping applied (lines 52-54)
│       ├── Base64 encoding
│       └── NOTE: Production should use golang.org/x/crypto/curve25519
│
├── key_manager_test.go (test suite)
│
├── websocket_streamer.go (WebSocket interface updates)
└── statistics_collector.go (Metrics collection)

config/
├── peer_config_engine.go (200+ lines)
│   ├── Type: PeerConfigEngine
│   ├── Fields:
│   │   ├── configDir, backupDir, templateDir
│   │   ├── fileManager, configParser, validator
│   │   └── mutex (sync.RWMutex)
│   │
│   ├── Methods:
│   │   ├── GeneratePeerConfig() - Generate and write config
│   │   ├── UpdatePeerConfig() - Backup old, generate new
│   │   ├── DeletePeerConfig() - Remove config file
│   │   ├── generateConfigByType() - Type-specific generation
│   │   │   ├── VPNTypeWireGuard → generateWireGuardPeerConfig()
│   │   │   ├── VPNTypeOpenVPN → generateOpenVPNPeerConfig()
│   │   │   └── VPNTypeIPSec → generateIPSecPeerConfig()
│   │   └── addQRCodeIfSupported() (WireGuard only)
│   │
│   └── Types Defined:
│       ├── WireGuardConfig { Interface, Peers[] }
│       ├── WireGuardInterface { PrivateKey, Address[], DNS[] }
│       ├── WireGuardPeer { PublicKey, AllowedIPs[] }
│       ├── OpenVPNConfig { Mode, Protocol, Port, Certs }
│       └── PeerConfigInfo { PeerID, ConfigPath, CheckSum, QRCode }
│
├── config_parser.go (200+ lines)
│   ├── Type: ConfigParser (interface)
│   ├── Implementation: DefaultConfigParser
│   │
│   ├── Parsing Methods:
│   │   ├── ParseWireGuardConfig() - Parse .conf text
│   │   ├── ParseOpenVPNConfig()
│   │   └── ValidateConfig()
│   │
│   ├── Generation Methods:
│   │   ├── GenerateWireGuardPeerConfig()
│   │   ├── GenerateOpenVPNPeerConfig()
│   │   └── GenerateConfig() from WireGuardConfig struct
│   │
│   └── Helper Methods:
│       ├── shouldSkipLine() - Handle comments/blanks
│       ├── isSection() - Detect [Interface], [Peer]
│       ├── handleSectionLine() - Parse section headers
│       ├── handleDirectiveLine() - Parse key=value
│       ├── parseInterfaceDirective() - Extract interface settings
│       └── parsePeerDirective() - Extract peer settings
│
├── file_manager.go (FileManager interface)
└── config_validator.go (Validation logic)

system/
├── firewall_manager.go (488 lines)
│   ├── Type: FirewallManager
│   ├── Fields:
│   │   ├── commandExecutor CommandExecutor (interface)
│   │   └── validator *FirewallValidator
│   │
│   ├── Main Methods:
│   │   ├── SetupInterfaceFirewall(ctx, iface)
│   │   │   ├── enableIPForwarding()
│   │   │   ├── setupNATRules()
│   │   │   ├── setupInputRules()
│   │   │   └── setupForwardRules()
│   │   │
│   │   ├── CleanupInterfaceFirewall(ctx, iface)
│   │   │   ├── removeNATRules()
│   │   │   ├── removeInputRules()
│   │   │   └── removeForwardRules()
│   │   │
│   │   ├── SetupPeerFirewall(ctx, peer)
│   │   └── RemovePeerFirewall(ctx, peer)
│   │
│   ├── Implementation Details:
│   │   ├── IP Forwarding:
│   │   │   ├── sysctl net.ipv4.ip_forward=1
│   │   │   ├── sysctl net.ipv6.conf.all.forwarding=1
│   │   │   └── Persistence to /etc/sysctl.conf
│   │   │
│   │   ├── NAT Rules (POSTROUTING chain):
│   │   │   ├── MASQUERADE target
│   │   │   ├── Source-based filtering
│   │   │   ├── Comment tracking
│   │   │   └── IPv4 & IPv6 support
│   │   │
│   │   ├── Rule Building:
│   │   │   ├── buildRuleArguments() → []string
│   │   │   ├── appendProtocolArgs()
│   │   │   ├── appendNetworkArgs() (source/dest)
│   │   │   ├── appendInterfaceArgs()
│   │   │   ├── appendPortArgs()
│   │   │   ├── appendTargetArgs()
│   │   │   └── appendCommentArgs()
│   │   │
│   │   └── Command Execution:
│   │       ├── executeRule() → iptables/ip6tables
│   │       ├── addRule() operation="-A"
│   │       ├── removeRule() operation="-D"
│   │       ├── addNATRule() → iptables -t nat
│   │       └── removeNATRule() → iptables -t nat
│   │
│   └── Types Defined:
│       ├── FirewallRule {
│       │   Chain, Target, Protocol,
│       │   Source, Destination, Port,
│       │   Interface, Comment
│       │ }
│       └── FirewallValidator
│
├── firewall_manager_test.go
│
└── interface_manager.go (system-level interface management)

networking/
├── ip_pool_manager_core.go (150+ lines)
│   ├── Type: IPPoolManager
│   ├── Fields:
│   │   ├── routingTable string
│   │   ├── commandRunner CommandRunner
│   │   ├── validator *NetworkValidator
│   │   ├── activePools map[string]*IPPool
│   │   └── routeCache map[string][]RouteEntry
│   │
│   ├── Methods:
│   │   ├── ActivatePool(ctx, pool, ifaceName)
│   │   │   ├── configurePoolInterface()
│   │   │   ├── setupPoolRouting()
│   │   │   └── setupPoolFirewall()
│   │   │
│   │   ├── DeactivatePool(ctx, poolID, ifaceName)
│   │   ├── AllocateIP(ctx, pool, peerID, ifaceID, requestedIP)
│   │   └── ReleaseIP(ctx, pool, ip)
│   │
│   ├── Types:
│   │   ├── RouteEntry { Destination, Gateway, Interface, Metric, Table, Type }
│   │   ├── NetworkInterface { Name, Type, State, Addresses[], MTU }
│   │   └── NetworkValidator
│   │
│   └── Note: Integration with IP pools for peer addressing
│
└── ip_pool_manager_utils.go
```

### Gateway/API Layer Files

```
cmd/gateway/

interfaces_api.go (Comprehensive API handlers)
├── Type: InterfaceResponse
│   ├── ID, AgentID, InterfaceName, InterfaceType
│   ├── ListenPort, PublicKey, Address[], DNS[]
│   ├── MTU, PreUp/PostUp/PreDown/PostDown, ConfigFilePath
│   ├── Status, PeerCount, ConnectedPeers
│   ├── Peers []PeerResponse, Statistics *InterfaceStatistics
│   └── CreatedAt, UpdatedAt
│
├── Type: PeerResponse
│   ├── ID, PublicKey, PeerName, Endpoint, ConnectedIP
│   ├── AllowedIPs[], PersistentKeepalive
│   ├── PeerType, LastHandshake, RxBytes, TxBytes
│   ├── IsConnected, LatencyMs
│   └── CreatedAt, UpdatedAt
│
├── Type: InterfaceCreateRequest
│   ├── AgentID, InterfaceName, InterfaceType
│   ├── ListenPort, Address[], DNS[], MTU
│   ├── PreUp, PostUp, PreDown, PostDown
│   └── Peers []PeerCreateRequest
│
├── Handlers:
│   ├── HandleGetInterfaces() - Query all with filtering
│   │   ├── Query parameters: agent_id, type, status
│   │   ├── LEFT JOIN peer metrics for connected count
│   │   └── Response: []InterfaceResponse
│   │
│   └── HandleGetInterface() - Single interface with peers
│       ├── Path parameter: id (interface ID)
│       └── Response: InterfaceResponse with Peers[]
│
├── Database Integration:
│   └── Query:
│       SELECT i.*, p.*, tm.is_connected
│       FROM wireguard_interfaces i
│       LEFT JOIN wireguard_peers p ON i.id = p.interface_id
│       LEFT JOIN peer_traffic_metrics tm ON ... (latest)
│
└── Status Codes:
    ├── 200 OK - Successful retrieve
    ├── 404 Not Found - Interface/peer not found
    └── 500 Internal Server Error - Database error

interfaces_control.go (Interface management)
├── Type: InterfaceCommandContext
│   ├── RequestID, InterfaceID, InterfaceName
│   ├── AgentID, CommandType, UserEmail
│   ├── SentAt, ResponseChan
│   └── Used for request tracking
│
├── Methods:
│   ├── SendInterfaceControlCommand()
│   │   ├── Looks up agent connection
│   │   ├── Creates command context for tracking
│   │   ├── Registers in g.interfaceCommands map
│   │   └── Sends GatewayMessage to agent
│   │
│   ├── HandleStartInterface() - Start WireGuard interface
│   │   ├── Extract interface ID from URL
│   │   ├── Query database for interface details
│   │   ├── Build command: {"command": "start_wireguard_interface", "arguments": {...}}
│   │   ├── Send via SendInterfaceControlCommand()
│   │   ├── Log event to interface_control_events table
│   │   ├── Log system activity
│   │   └── Response: 200 OK or error
│   │
│   ├── HandleStopInterface() - Stop WireGuard interface
│   │   └── Similar flow to HandleStartInterface
│   │
│   └── logInterfaceControlEvent()
│       ├── Insert into interface_control_events
│       ├── Columns: event_id, interface_id, event_type, user_email, success, error_message, command_sent
│       └── Used for audit trail
│
└── Event Logging:
    Table: interface_control_events
    Tracks: All start/stop commands, user, success/failure, errors

wireguard_sync_handler.go (Agent sync handler)
├── Type: WireGuardInterfaceSync
│   ├── AgentID, InterfaceName, InterfaceType
│   ├── ListenPort, PrivateKeyEncrypted, PublicKey
│   ├── Address, DNS, MTU, PreUp/PostUp/PreDown/PostDown
│   ├── ConfigFilePath, ConfigFileMtime, Status
│   └── Received from agent via WebSocket
│
└── Synchronization Flow:
    ├── Agent sends WireGuardInterfaceSync message
    ├── Gateway upserts to wireguard_interfaces table
    ├── ON CONFLICT (agent_id, interface_name) DO UPDATE
    ├── Updates: interface_type, listen_port, keys, addresses, dns, mtu, status
    └── Same for wireguard_peers synchronization

wireguard_upsert_operations.go (Database operations)
├── Type: WireGuardInterface
│   └── Fields mirror database schema
│
├── Type: WireGuardPeer
│   └── Fields mirror database schema
│
├── Methods:
│   ├── UpsertWireGuardInterface()
│   │   ├── INSERT ... ON CONFLICT (agent_id, interface_name) DO UPDATE
│   │   ├── Prevents duplicate interfaces per agent
│   │   ├── Updates timestamp and status
│   │   └── RETURNING id, interface_name, status, created_at, updated_at
│   │
│   ├── UpsertWireGuardPeer()
│   │   ├── INSERT ... ON CONFLICT (interface_id, public_key) DO UPDATE
│   │   ├── Prevents duplicate peers per interface
│   │   └── Updates peer configuration and timestamps
│   │
│   └── SyncWireGuardConfiguration()
│       ├── Transaction-based atomic sync
│       └── Comprehensive configuration update
│
└── Used by WebSocket handler to persist agent state

dashboard_service.go (Dashboard metrics)
├── Queries interfaces with statistics
├── Aggregates peer counts and status
└── Powers InterfacesView.vue dashboard

system_activity_logger.go (Audit trail)
└── LogInterfaceControlAction()
    ├── User ID, Email, Interface ID, Interface Name
    ├── Action (start, stop, create, delete)
    ├── Agent ID, Success/Failure
    └── Metadata with interface_type
```

### Frontend Files

```
frontend/src/

views/InterfacesView.vue (893 lines)
├── Template:
│   ├── Header with "Network Interfaces" title + icon
│   ├── "Create Interface" button
│   ├── Stats cards:
│   │   ├── Total Interfaces
│   │   ├── Active Interfaces
│   │   ├── Total Peers
│   │   └── Connected Peers
│   │
│   ├── View controls:
│   │   ├── Table/Card view toggle
│   │   ├── Search bar
│   │   ├── Agent filter dropdown
│   │   ├── Type filter dropdown (All, Server, Client, Routing)
│   │   └── Status filter dropdown
│   │
│   ├── Content:
│   │   ├── Table view (if viewMode === 'table')
│   │   │   ├── Columns: Name, Type, Status, Peers, IP, Port, Actions
│   │   │   └── Row actions: View, Edit, Start, Stop, Delete
│   │   │
│   │   └── Card view (if viewMode === 'cards')
│   │       └── Interface cards with status badge + actions
│   │
│   └── Modals:
│       ├── Create/Edit modal
│       └── Delete confirmation
│
├── Script (setup()):
│   ├── State:
│   │   ├── interfaces [] - All interfaces
│   │   ├── stats {} - Aggregated statistics
│   │   ├── filters {search, agent, type, status}
│   │   ├── viewMode 'table' or 'cards'
│   │   ├── loading, error
│   │   └── selectedInterface
│   │
│   ├── Methods:
│   │   ├── fetchInterfaces() - GET /api/v1/interfaces
│   │   ├── createInterface() - POST /api/v1/interfaces
│   │   ├── updateInterface() - PUT /api/v1/interfaces/:id
│   │   ├── deleteInterface() - DELETE /api/v1/interfaces/:id
│   │   ├── startInterface() - POST /api/v1/interfaces/:id/start
│   │   ├── stopInterface() - POST /api/v1/interfaces/:id/stop
│   │   ├── calculateStats() - Aggregate from interfaces[]
│   │   ├── filteredInterfaces() - Apply search + filters
│   │   ├── openAddModal() - Show creation dialog
│   │   └── setupWebSocket() - Real-time updates
│   │
│   ├── Computed:
│   │   ├── availableAgents - Extract from interfaces[]
│   │   ├── interfaceTypes - ['server', 'client', 'routing'] options
│   │   └── displayInterfaces - Apply all filters + sorting
│   │
│   └── Lifecycle:
│       ├── onMounted: fetchInterfaces(), setupWebSocket()
│       ├── onUnmounted: closeWebSocket()
│       └── Watch filters: refetch when changed
│
├── Styling:
│   ├── Tailwind CSS classes
│   ├── Dark mode support (dark: classes)
│   └── Custom component styles (primary-600, text-secondary, etc)
│
└── Icons Used:
    ├── GlobeAltIcon (interface icon)
    ├── CheckCircleIcon (active status)
    ├── UsersIcon (peer count)
    ├── SignalIcon (connected peers)
    ├── TableCellsIcon (table view)
    ├── Squares2X2Icon (card view)
    ├── MagnifyingGlassIcon (search)
    ├── ChevronDownIcon (dropdown)
    ├── ServerIcon (agent icon)
    └── Plus/Trash/Edit icons (actions)

services/
└── InterfaceService.ts or similar (API client)
    ├── getInterfaces()
    ├── getInterface(id)
    ├── createInterface(data)
    ├── updateInterface(id, data)
    ├── deleteInterface(id)
    ├── startInterface(id)
    └── stopInterface(id)

stores/ (Pinia state management)
├── interfaceStore.ts
│   ├── State: interfaces[], selectedInterface, filters
│   ├── Getters: activeInterfaces(), totalPeers(), connectedPeers()
│   ├── Actions: fetchInterfaces(), updateInterface(), etc
│   └── Used by InterfacesView for reactive updates
```

### Database Schema Files

```
database/migrations/

005_create_wireguard_interfaces_peers.sql (93 lines)
├── Table: wireguard_interfaces
│   ├── id (SERIAL PRIMARY KEY)
│   ├── agent_id VARCHAR(100) - Agent identifier
│   ├── interface_name VARCHAR(50) - wg0, wg1, etc
│   ├── interface_type VARCHAR(20) - 'server', 'client', 'routing'
│   ├── listen_port INTEGER - VPN port
│   ├── private_key VARCHAR(100) - Encrypted storage
│   ├── public_key VARCHAR(100) - Public key (no CIDR, just key)
│   ├── address TEXT - Comma-separated: "10.8.0.1/24,10.9.0.1/24"
│   ├── dns TEXT - Comma-separated: "8.8.8.8,8.8.4.4"
│   ├── mtu INTEGER DEFAULT 1420
│   ├── pre_up, post_up, pre_down, post_down TEXT - Hook commands
│   ├── config_file_path VARCHAR(255) - /etc/wireguard/wg0.conf
│   ├── config_file_mtime BIGINT - File modification tracking
│   ├── status VARCHAR(20) - 'active', 'inactive', 'error'
│   ├── created_at, updated_at TIMESTAMP WITH TIME ZONE
│   ├── UNIQUE(agent_id, interface_name)
│   └── Indexes:
│       ├── idx_wireguard_interfaces_agent_id
│       ├── idx_wireguard_interfaces_status
│       └── Update trigger for updated_at
│
├── Table: wireguard_peers
│   ├── id (SERIAL PRIMARY KEY)
│   ├── interface_id INTEGER - FK to wireguard_interfaces(id)
│   ├── public_key VARCHAR(100) - Peer's public key
│   ├── peer_name VARCHAR(100) - Display name
│   ├── preshared_key VARCHAR(100) - Optional PSK
│   ├── endpoint VARCHAR(100) - "192.168.1.100:51820" (from peer)
│   ├── allowed_ips TEXT - Comma-separated CIDR: "10.8.0.2/32,192.168.1.0/24"
│   ├── persistent_keepalive INTEGER - Seconds, 0 for none
│   ├── peer_type VARCHAR(20) - 'routing', 'client', 'server'
│   ├── last_handshake TIMESTAMP WITH TIME ZONE
│   ├── rx_bytes BIGINT DEFAULT 0 - Received bytes counter
│   ├── tx_bytes BIGINT DEFAULT 0 - Transmitted bytes counter
│   ├── is_connected BOOLEAN DEFAULT FALSE
│   ├── latency_ms FLOAT - Ping latency
│   ├── created_at, updated_at TIMESTAMP WITH TIME ZONE
│   ├── UNIQUE(interface_id, public_key)
│   └── Indexes:
│       ├── idx_wireguard_peers_interface_id
│       ├── idx_wireguard_peers_is_connected
│       └── Update trigger for updated_at
│
├── Table: wireguard_metrics_timeseries
│   ├── time TIMESTAMP WITH TIME ZONE - Metric timestamp
│   ├── agent_id VARCHAR(100)
│   ├── interface_name VARCHAR(50)
│   ├── peer_public_key VARCHAR(100)
│   ├── rx_bytes, tx_bytes BIGINT - Cumulative counters
│   ├── rx_rate_bytes_per_sec, tx_rate_bytes_per_sec BIGINT
│   ├── latency_ms FLOAT
│   ├── last_handshake_seconds_ago INTEGER
│   ├── connected_peers, total_peers INTEGER
│   ├── PRIMARY KEY (time, agent_id, interface_name, peer_public_key)
│   ├── TimescaleDB: create_hypertable('wireguard_metrics_timeseries', 'time')
│   └── Indexes: idx_wireguard_metrics_time_agent
│
└── Note: Also TimescaleDB for time-series optimization

011_create_peer_traffic_metrics.sql (41 lines)
├── Table: peer_traffic_metrics (Detailed traffic history)
│   ├── id BIGSERIAL PRIMARY KEY
│   ├── agent_id VARCHAR(255)
│   ├── interface_name VARCHAR(255)
│   ├── peer_public_key VARCHAR(255)
│   ├── timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW()
│   ├── rx_bytes, tx_bytes BIGINT DEFAULT 0
│   ├── connected_ip INET - Peer's current IP
│   ├── last_handshake TIMESTAMP WITH TIME ZONE
│   ├── is_connected BOOLEAN
│   ├── created_at TIMESTAMP WITH TIME ZONE
│   └── Indexes:
│       ├── idx_peer_traffic_metrics_agent_id
│       ├── idx_peer_traffic_metrics_interface
│       ├── idx_peer_traffic_metrics_peer_key
│       ├── idx_peer_traffic_metrics_timestamp
│       ├── idx_peer_traffic_metrics_agent_timestamp
│       ├── idx_peer_traffic_metrics_peer_timestamp
│       └── idx_peer_traffic_metrics_time_series (composite)
│
└── Purpose: High-cardinality time-series storage for peer metrics
```

---

## Data Flow Diagrams

### Interface Creation Flow

```
User submits form in InterfacesView.vue
    ↓
POST /api/v1/interfaces/create
    ↓
Gateway.HandleCreateInterface()
    ↓
InterfaceManager.CreateInterface(entity)
    ├→ Validate entity (type, port, addresses)
    ├→ buildInterfaceConfig()
    │   ├→ KeyManager.GenerateKeyPair() [if no key provided]
    │   ├→ formatInterfaceSection()
    │   └→ formatPeerSections()
    │
    ├→ writeConfigFile("/etc/wireguard/wg0.conf", mode 0600)
    │
    ├→ enableInterface()
    │   ├→ systemctl enable wg-quick@wg0
    │   └→ systemctl start wg-quick@wg0
    │
    ├→ FirewallManager.SetupInterfaceFirewall()
    │   ├→ enableIPForwarding()
    │   ├→ setupNATRules() ← NO TYPE CHECK
    │   ├→ setupInputRules()
    │   └→ setupForwardRules()
    │
    ├→ UpsertWireGuardInterface(db)
    │   └→ INSERT ... ON CONFLICT ... DO UPDATE
    │
    └→ Response: 200 OK {id, status, created_at}
        ↓
    Frontend updates interfaces list
        ↓
    Real-time: WebSocket sync from agent
```

### Peer Connection Flow

```
Agent detects peer connection (wg show)
    ↓
WebSocket: WireGuardSync message
    ↓
Gateway.HandleWireGuardSync()
    ├→ Parse WireGuardInterfaceSync
    ├→ UpsertWireGuardInterface(db)
    ├→ For each peer:
    │   ├→ UpsertWireGuardPeer(db)
    │   └→ Insert peer_traffic_metrics
    │
    └→ Broadcast to connected clients
        ↓
    Frontend: Real-time interface status update
        ↓
    InterfacesView.vue receives WebSocket message
        ↓
    Update interfaces[] state
        ↓
    Re-render stats cards with new peer counts
```

### Firewall Rule Application

```
SetupInterfaceFirewall(ctx, interface)
    ├→ enableIPForwarding()
    │   ├→ Execute: sysctl -w net.ipv4.ip_forward=1
    │   ├→ Execute: sysctl -w net.ipv6.conf.all.forwarding=1
    │   └→ Persist: tee -a /etc/sysctl.conf
    │
    ├→ setupNATRules(ctx, interface) ← Always called
    │   ├→ Get default interface: ip route show default
    │   └→ Execute: iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE
    │
    ├→ setupInputRules(ctx, interface)
    │   ├→ Execute: iptables -A INPUT -p udp --dport 51820 -j ACCEPT -m comment --comment "VPN wg0 port"
    │   └→ Execute: iptables -A INPUT -i wg0 -j ACCEPT -m comment --comment "VPN wg0 interface"
    │
    ├→ setupForwardRules(ctx, interface)
    │   ├→ Execute: iptables -A FORWARD -i wg0 -j ACCEPT -m comment --comment "VPN wg0 forward out"
    │   └→ Execute: iptables -A FORWARD -d 10.8.0.0/24 -j ACCEPT -m comment --comment "VPN wg0 forward in"
    │
    └→ All rules tagged with "-m comment --comment" for tracking
```

---

## Key Integration Points

### 1. Configuration Generation Pipeline
```
VPNInterface entity (domain)
    → InterfaceConfig {Address[], ListenPort, DNS, PreUp/PostUp/PostDown}
        → InterfaceManager.buildInterfaceConfig()
            → formatConfig() → InterfaceSection + PeerSections
                → WireGuard .conf text
                    → /etc/wireguard/wg0.conf (mode 0600)
```

### 2. Firewall Rule Pipeline
```
VPNInterface entity
    → FirewallManager.setupInterfaceFirewall()
        ├→ enableIPForwarding() → sysctl commands
        ├→ setupNATRules() → iptables -t nat -A POSTROUTING
        ├→ setupInputRules() → iptables -A INPUT
        └→ setupForwardRules() → iptables -A FORWARD
            → System firewall state
```

### 3. Peer Management Pipeline
```
Peer entity (domain)
    → PeerConfigEngine.GeneratePeerConfig()
        → WireGuard client .conf text
            → ~/.wg/config.conf (client-side)
    
    AND
    
    → FirewallManager.SetupPeerFirewall()
        → iptables -A INPUT -s <peer_allowed_ip> -j ACCEPT
            → System firewall state
```

### 4. Metrics Collection Pipeline
```
Agent: wg show <interface> (system command)
    → Parsed metrics (rx_bytes, tx_bytes, handshake_time)
        → WebSocket WireGuardSync message
            → Gateway.HandleWireGuardSync()
                → UpsertWireGuardPeer()
                → Insert peer_traffic_metrics
                    → Database storage + WebSocket broadcast
                        → Frontend real-time update
```

---

## Performance Characteristics

### Database Queries

1. **GetInterfaces**
   - Uses LEFT JOIN with LATERAL subquery for latest peer metrics
   - GROUP BY for aggregation (peer count, connected peers)
   - Complexity: O(n) where n = total peers across all interfaces

2. **GetInterface** (single)
   - Direct lookup by ID
   - Fetch all peers for interface
   - Join with latest metrics per peer
   - Complexity: O(p) where p = peers in interface

3. **UpsertWireGuardInterface**
   - INSERT ... ON CONFLICT uses unique index (agent_id, interface_name)
   - Single row operation
   - Complexity: O(1)

4. **UpsertWireGuardPeer**
   - INSERT ... ON CONFLICT uses unique index (interface_id, public_key)
   - Bulk operation: O(k) where k = peers being synced

### System Commands

1. **wg-quick up <interface>**
   - Reads /etc/wireguard/wg0.conf
   - Brings up interface
   - Executes PostUp hooks
   - Time: ~500ms typical

2. **iptables rules**
   - Each rule operation: ~10-50ms
   - Multiple rules per interface: 50-200ms total
   - No performance impact once loaded

3. **sysctl settings**
   - Write to /etc/sysctl.conf: ~50ms
   - sysctl -w command: ~10ms
   - One-time operation

---

## Security Implementation

### Input Validation

1. **Interface Names**
   - Max 15 characters (Linux limit)
   - Alphanumeric + underscore only
   - Must start with letter
   - Validated before shell execution

2. **IP Addresses**
   - CIDR format validation
   - net.ParseCIDR() Go stdlib
   - IPv4 and IPv6 supported

3. **Port Numbers**
   - Range check: 1-65535
   - Type: int (no string injection)

4. **Keys**
   - Base64 validation
   - 32 bytes (256 bits) length check
   - Curve25519 clamping applied

### Command Execution

1. **Security Package Validation**
   - ValidateCommand() - Check command exists
   - ValidateInterface() - Check interface name format
   - ValidateArguments() - Validate all arguments

2. **No Shell Injection**
   - exec.Command with argument array (not shell string)
   - Arguments validated individually
   - Comments are sanitized

3. **File Permissions**
   - Config files: 0600 (rw-------)
   - Config dirs: 0750 (rwxr-x---)
   - Private keys never readable by others

4. **Audit Logging**
   - interface_control_events table
   - Logs user, action, timestamp, success/failure
   - Error messages logged for forensics

---

## Missing Pieces Summary (from domain perspective)

```
What EXISTS:
├── Domain entities (VPNInterface, Peer)
├── Infrastructure managers (InterfaceManager, FirewallManager)
├── Database schema with interface_type field
├── API endpoints for CRUD
├── Frontend UI
└── WebSocket synchronization

What's MISSING:
├── Interface type validation logic
├── Type-driven PostUp/PostDown generation
├── NAT configuration as domain entity
├── IPv6 NAT rules for routing interfaces
├── Configuration templates
├── Type enforcement in API
└── Type-specific frontend forms
```

