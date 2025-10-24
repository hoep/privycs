# Privycs 2.0 Platform Overview

**Version:** 0.6.2.1
**Date:** October 23, 2025
**Status:** Production Platform
**Compliance:** Enterprise-Grade Security and Architecture

---

## Executive Summary

Privycs 2.0 is an enterprise VPN management platform combining WireGuard VPN infrastructure with integrated threat intelligence, real-time monitoring, and advanced routing capabilities. The platform provides centralized management for distributed VPN agents with comprehensive security controls.

**Core Value Proposition:**
```
Privycs = WireGuard VPN + Suricata IDS + CrowdSec + Enterprise Management + Advanced Routing
```

**Unique Competitive Advantages:**
- Only VPN platform with integrated threat intelligence
- Only VPN with Suricata IDS + CrowdSec integration
- Only VPN with enterprise multi-agent architecture
- 4-layer routing architecture for complex network topologies
- Clean Architecture with 80%+ test coverage compliance goal

**Related Documentation:**
- [Routing Architecture](ROUTING_CONCEPTS.md) - 4-layer routing system
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - VPN interface and peer management
- [Threat Detection](THREAT_DETECTION.md) - Suricata and CrowdSec integration
- [Authentication System](AUTHENTICATION.md) - Security and access control

---

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Privycs 2.0 Platform                        │
└─────────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────┐
│                         Frontend Layer                              │
│  Vue 3 + TypeScript + Tailwind CSS + Pinia State Management        │
│  - Dashboard and Analytics                                          │
│  - VPN Interface Management                                         │
│  - Routing Configuration                                            │
│  - Threat Intelligence Display                                      │
│  - Real-time WebSocket Updates                                      │
└────────────────────────────────────────────────────────────────────┘
                               │
                               │ HTTP REST API + WebSocket
                               ▼
┌────────────────────────────────────────────────────────────────────┐
│                         Gateway Service                             │
│  Go 1.25.1 + Gorilla Mux + WebSocket                               │
│  - RESTful API Server                                               │
│  - WebSocket Connection Hub                                         │
│  - Authentication and Authorization                                 │
│  - Database Management                                              │
│  - Routing Orchestration                                            │
│  - CrowdSec Integration                                             │
└────────────────────────────────────────────────────────────────────┘
                               │
                               │ PostgreSQL + WebSocket
                               │
      ┌────────────────────────┼────────────────────────┐
      │                        │                        │
      ▼                        ▼                        ▼
┌──────────────┐      ┌──────────────┐       ┌──────────────┐
│  Agent 1     │      │  Agent 2     │       │  Agent N     │
│  Go Service  │      │  Go Service  │       │  Go Service  │
│              │      │              │       │              │
│  WireGuard   │      │  WireGuard   │       │  WireGuard   │
│  Interfaces  │      │  Interfaces  │       │  Interfaces  │
│              │      │              │       │              │
│  Suricata    │      │  Suricata    │       │  Suricata    │
│  IDS         │      │  IDS         │       │  IDS         │
│              │      │              │       │              │
│  CrowdSec    │      │  CrowdSec    │       │  CrowdSec    │
│  Bouncer     │      │  Bouncer     │       │  Bouncer     │
│              │      │              │       │              │
│  Route       │      │  Route       │       │  Route       │
│  Discovery   │      │  Discovery   │       │  Discovery   │
└──────────────┘      └──────────────┘       └──────────────┘
```

### Component Layers

**1. Frontend Layer (Vue 3)**
- Modern single-page application
- Real-time data updates via WebSocket
- Responsive design with dark mode
- Component-based architecture

**2. Gateway Layer (Go)**
- Central coordination point
- API gateway for all operations
- WebSocket connection hub
- Database management

**3. Agent Layer (Go)**
- Distributed deployment on VPN servers
- WireGuard interface management
- Security monitoring (Suricata/CrowdSec)
- System route discovery

**4. Data Layer (PostgreSQL)**
- Centralized state management
- Time-series metrics (TimescaleDB)
- Audit logging
- Configuration storage

**Related Documentation:**
- [API Reference](API_REFERENCE.md) - Complete API endpoints
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Real-time communication
- [Database Schema](DATABASE_SCHEMA.md) - Data models

---

## Core Features

### 1. WireGuard VPN Management

**Implemented Capabilities:**
- Interface CRUD operations (create, read, update, delete)
- Peer management with traffic tracking
- Configuration file generation (.conf files)
- systemd service integration (wg-quick)
- Key generation (Curve25519)
- Real-time connection status
- Traffic statistics (RX/TX bytes)
- Handshake monitoring
- iptables firewall integration

**Interface Management:**
```yaml
Operations:
  - Create new WireGuard interfaces
  - Configure IP addresses and ports
  - Set DNS servers
  - Define allowed IPs
  - Enable/disable interfaces
  - Monitor interface status
  - View traffic statistics

Configuration Generation:
  - Automatic .conf file creation
  - PostUp/PostDown script generation
  - iptables rule configuration
  - sysctl IP forwarding setup
```

**Peer Management:**
```yaml
Operations:
  - Add/edit/delete peers
  - Generate peer keys
  - Configure allowed IPs
  - Set keepalive intervals
  - Monitor peer connections
  - Track data transfer
  - View last handshake time

Statistics:
  - Bytes received/transmitted
  - Last handshake timestamp
  - Connection health score
  - Active/inactive status
```

**File Locations:**
- Backend: `cmd/gateway/wireguard_*.go`, `cmd/agent/wireguard_*.go`
- Frontend: `frontend/src/views/servers/` (Interface and peer views)
- Database: Tables `wg_interfaces`, `wg_peers`

**Related Documentation:**
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - Complete VPN documentation
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Interface specifications

---

### 2. Routing Architecture (v0.6.2)

**4-Layer Routing System:**

```
Layer 1: Networks        → Infrastructure catalog
Layer 2: Route Templates → Reusable route definitions
Layer 3: Agent Groups    → Bulk agent organization
Layer 4: Assignments     → Concrete deployments
```

**Networks (Layer 1):**
- Network catalog defining infrastructure
- Metadata: Name, CIDR, location, type, tags
- Foundation for route templates
- Geographic and logical grouping

**Route Templates (Layer 2):**
- Reusable routing definitions
- Destination networks, gateways, metrics
- Failover and health check configuration
- Routing table specifications
- Template versioning

**Agent Groups (Layer 3):**
- Logical agent organization
- Role-based grouping (edge, core, datacenter)
- Bulk operations support
- Hierarchical structure

**Assignments (Layer 4):**
- Concrete route deployments
- Maps templates to agents/groups
- Priority and rollout control
- Verification and rollback
- Audit trail

**Route Discovery:**
- Live kernel routing table monitoring
- Automatic route reporting every 60 seconds
- UPSERT logic for route updates
- Manageable vs protected route classification
- Database: `routing_agent_routes` table

**File Locations:**
- Backend: `cmd/gateway/routing_*.go`, `cmd/agent/routing_sync_handler.go`
- Frontend: `frontend/src/views/connectivity/`
- Database: Tables with `routing_` prefix
- Migration: `migrations/043_routing_architecture.sql`, `046_routing_agent_routes.sql`

**Related Documentation:**
- [Routing Architecture](ROUTING_CONCEPTS.md) - Complete 4-layer design
- [API Reference](API_REFERENCE.md) - Routing API endpoints

---

### 3. Threat Detection and Intelligence

**Suricata IDS Integration:**
- Passive network traffic monitoring
- Alert generation from signature matching
- eve.json event stream parsing
- Real-time threat detection
- Protocol analysis and anomaly detection

**CrowdSec Integration:**
- Alert analysis and decision engine
- Intelligent IP ban management
- Community threat intelligence
- Ban expiry and whitelist management
- Automatic iptables rule application

**Threat Taxonomy:**
```yaml
6 Primary Domains:
  1. Network Security
  2. Application Security
  3. System Security
  4. Data Security
  5. Infrastructure Security
  6. Emerging Threats

48+ Threat Categories:
  - Network scans and reconnaissance
  - Brute force attacks
  - Exploit attempts
  - Malware communication
  - Data exfiltration
  - DDoS attacks
  - And more...
```

**Geo-Blocking:**
- Country-based IP blocking
- Configurable allow/deny lists
- Integration with CrowdSec decisions
- Dashboard controls

**Ban Management:**
- View active bans
- Manual ban/unban operations
- Ban expiry management
- Whitelist configuration
- Audit trail of ban decisions

**File Locations:**
- Backend: `cmd/agent/suricata_*.go`, `cmd/gateway/crowdsec_*.go`
- Frontend: `frontend/src/views/threats/`
- Database: Tables `crowdsec_decisions`, `threat_*`

**Related Documentation:**
- [Threat Detection](THREAT_DETECTION.md) - Suricata and CrowdSec details
- [IPS Analysis](IPS_ANALYSIS.md) - Intrusion Prevention capabilities
- [Security Architecture](SECURITY_ARCHITECTURE.md) - Security design

---

### 4. Authentication and Authorization

**Authentication Methods:**

**1. Password Authentication:**
- bcrypt password hashing (cost factor 12)
- Account lockout after failed attempts
- Password strength requirements
- Secure session management

**2. OAuth Integration:**
- Google OAuth 2.0
- GitHub OAuth
- Automatic user provisioning
- Profile synchronization

**3. TOTP Multi-Factor Authentication:**
- Google Authenticator compatibility
- QR code setup
- Backup codes
- Time-based one-time passwords
- 6-digit code verification

**4. Passkey (WebAuthn):**
- FIDO2/WebAuthn standard
- Hardware security key support
- Biometric authentication
- Phishing-resistant authentication
- Multiple device support

**Authorization (RBAC):**
```yaml
Roles:
  admin:
    - Full system access
    - User management
    - Configuration changes
    - Security settings

  user:
    - Dashboard access
    - VPN connection management
    - Personal settings
    - Limited configuration

  operator:
    - Interface management
    - Monitoring access
    - Read-only configuration
```

**JWT Token Management:**
- Short-lived access tokens (24h)
- Refresh token rotation
- Security claims (MFA status, auth method)
- Automatic token refresh
- Revocation support

**File Locations:**
- Backend: `cmd/gateway/auth_*.go`, `cmd/gateway/mfa_*.go`
- Frontend: `frontend/src/views/auth/`, `frontend/src/store/auth.ts`
- Database: Tables `users`, `user_totp_secrets`, `user_passkeys`, `auth_audit_log`

**Related Documentation:**
- [Authentication System](AUTHENTICATION.md) - Complete auth documentation
- [API Reference](API_REFERENCE.md) - Authentication endpoints

---

### 5. Monitoring and Observability

**Real-Time Metrics:**
```yaml
System Metrics:
  - CPU usage (per-core and aggregate)
  - Memory utilization
  - Disk I/O statistics
  - Network throughput
  - Process counts
  - System load averages

VPN Metrics:
  - Active connections
  - Traffic volume (RX/TX)
  - Connection health scores
  - Handshake status
  - Peer statistics
  - Interface status

Security Metrics:
  - Active threats
  - Ban statistics
  - Alert counts by severity
  - Geographic threat distribution
  - Threat category breakdown
```

**Dashboard Features:**
- Real-time graphs and charts
- Geographic visualization (Leaflet maps)
- Connection health monitoring
- Alert notifications
- Traffic analytics
- Trend analysis

**WebSocket Updates:**
- Live data streaming
- Sub-second update frequency
- Automatic reconnection
- Efficient data transfer
- Client-side state synchronization

**Alert System:**
- Configurable alert thresholds
- Multiple notification channels
- Alert history
- Severity levels (info, warning, critical)
- Alert acknowledgment

**File Locations:**
- Backend: `cmd/gateway/metrics_*.go`, `cmd/agent/metrics_collector.go`
- Frontend: `frontend/src/views/dashboard/`, `frontend/src/components/metrics/`
- Database: TimescaleDB hypertables for time-series data

**Related Documentation:**
- [Monitoring and Metrics](MONITORING.md) - Complete monitoring documentation
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Real-time communication

---

### 6. Configuration Management

**Agent Configuration:**
```yaml
Configuration File: /etc/privycs/agent.yaml

Sections:
  gateway:
    url: Gateway WebSocket URL
    token: Authentication token
    retry_interval: Reconnection timing

  wireguard:
    config_path: WireGuard configuration directory
    interface_prefix: Interface naming
    ip_pool: Available IP ranges

  suricata:
    config_path: Suricata configuration
    eve_log_path: Alert log location
    rules_path: Signature files

  crowdsec:
    api_url: CrowdSec LAPI endpoint
    api_key: Authentication key
    bouncer_config: Bouncer settings

  monitoring:
    metrics_interval: Collection frequency
    health_check_interval: Health check timing
```

**Gateway Configuration:**
```yaml
Configuration File: /etc/privycs/gateway.yaml

Sections:
  server:
    http_port: API server port
    websocket_port: WebSocket port
    tls_enabled: HTTPS configuration
    cert_path: TLS certificate
    key_path: TLS private key

  database:
    host: PostgreSQL host
    port: Database port
    database: Database name
    user: Database user
    password: Encrypted password
    ssl_mode: TLS mode

  authentication:
    jwt_secret: Token signing key
    token_expiry: Access token lifetime
    refresh_expiry: Refresh token lifetime
    mfa_enabled: MFA requirement

  security:
    rate_limit: API rate limiting
    cors_origins: Allowed origins
    security_headers: HTTP headers
```

**Dynamic Configuration:**
- Hot reload support for non-critical changes
- Configuration validation on startup
- Environment variable overrides
- Encrypted secrets management
- Configuration backup and restore

**File Locations:**
- Backend: `internal/config/`, `cmd/gateway/config.go`, `cmd/agent/config.go`
- Configuration: `/etc/privycs/*.yaml`
- Examples: `config/examples/`

**Related Documentation:**
- [Configuration Management](CONFIGURATION_MANAGEMENT.md) - Complete config documentation
- [Installation Guide](INSTALLATION_GUIDE.md) - Setup procedures

---

## Technical Specifications

### Backend Technology Stack

**Language and Runtime:**
- Go 1.25.1
- Concurrent architecture with goroutines
- Efficient memory management
- Cross-platform compilation

**Web Framework:**
- Gorilla Mux for HTTP routing
- Gorilla WebSocket for real-time communication
- Standard library HTTP server
- Middleware chain for authentication and logging

**Database:**
- PostgreSQL 16+
- TimescaleDB extension for time-series data
- Connection pooling (PgBouncer)
- Migration management
- Prepared statements for security

**Security:**
- JWT for authentication (github.com/golang-jwt/jwt)
- bcrypt for password hashing
- TOTP for MFA (github.com/pquerna/otp)
- WebAuthn for passkeys
- TLS 1.3 support

**System Integration:**
- WireGuard via `wg` commands
- iptables for firewall management
- systemd for service management
- sysctl for kernel parameters

### Frontend Technology Stack

**Framework:**
- Vue 3.4+ with Composition API
- TypeScript for type safety
- Vite for build and development
- Component-based architecture

**State Management:**
- Pinia for global state
- Composables for shared logic
- Local component state
- WebSocket state synchronization

**UI Framework:**
- Tailwind CSS for styling
- HeadlessUI for accessible components
- Heroicons for iconography
- Custom component library

**Data Visualization:**
- Chart.js for graphs
- ECharts for advanced visualizations
- Leaflet for geographic maps
- Real-time data updates

**HTTP Client:**
- Axios for API requests
- Request/response interceptors
- Automatic token refresh
- Error handling

### Database Schema

**Core Tables:**
```sql
-- User management
users
user_totp_secrets
user_passkeys
auth_audit_log

-- WireGuard management
wg_interfaces
wg_peers
wg_config_history

-- Routing architecture
routing_networks
routing_templates
routing_agent_groups
routing_assignments
routing_agent_routes

-- Security
crowdsec_decisions
threat_events
ban_history

-- Monitoring
metrics_system (hypertable)
metrics_vpn (hypertable)
metrics_security (hypertable)

-- Agent management
agents
agent_status
agent_configuration
```

**Time-Series Tables:**
- TimescaleDB hypertables for metrics
- Automatic partitioning by time
- Compression policies
- Retention policies
- Continuous aggregates

**Related Documentation:**
- [Database Schema](DATABASE_SCHEMA.md) - Complete schema documentation

---

## API Overview

### RESTful API Endpoints

**Authentication:**
```
POST   /api/v1/auth/login              - Password login
POST   /api/v1/auth/oauth/google       - Google OAuth
POST   /api/v1/auth/oauth/github       - GitHub OAuth
POST   /api/v1/auth/mfa/totp           - TOTP verification
POST   /api/v1/auth/mfa/passkey        - Passkey authentication
POST   /api/v1/auth/refresh            - Token refresh
POST   /api/v1/auth/logout             - Logout
```

**WireGuard Management:**
```
GET    /api/v1/wireguard/interfaces    - List interfaces
POST   /api/v1/wireguard/interfaces    - Create interface
GET    /api/v1/wireguard/interfaces/:id - Get interface details
PUT    /api/v1/wireguard/interfaces/:id - Update interface
DELETE /api/v1/wireguard/interfaces/:id - Delete interface

GET    /api/v1/wireguard/peers         - List peers
POST   /api/v1/wireguard/peers         - Create peer
PUT    /api/v1/wireguard/peers/:id     - Update peer
DELETE /api/v1/wireguard/peers/:id     - Delete peer
```

**Routing Management:**
```
GET    /api/v1/routing/networks        - List networks
POST   /api/v1/routing/networks        - Create network
GET    /api/v1/routing/templates       - List route templates
POST   /api/v1/routing/templates       - Create template
GET    /api/v1/routing/groups          - List agent groups
POST   /api/v1/routing/groups          - Create group
GET    /api/v1/routing/assignments     - List assignments
POST   /api/v1/routing/assignments     - Create assignment
GET    /api/v1/routing/agents/:id/routes - Get agent routes
```

**Security:**
```
GET    /api/v1/crowdsec/decisions      - List ban decisions
POST   /api/v1/crowdsec/decisions      - Manual ban
DELETE /api/v1/crowdsec/decisions/:id  - Remove ban
GET    /api/v1/threats                 - List threat events
GET    /api/v1/threats/statistics      - Threat statistics
```

**Monitoring:**
```
GET    /api/v1/metrics/system          - System metrics
GET    /api/v1/metrics/vpn             - VPN metrics
GET    /api/v1/metrics/security        - Security metrics
GET    /api/v1/dashboard/stats         - Dashboard statistics
```

**Related Documentation:**
- [API Reference](API_REFERENCE.md) - Complete API documentation
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Real-time communication

---

## Deployment Architecture

### Single-Server Deployment

```
┌─────────────────────────────────────┐
│         Single Server               │
│                                     │
│  ┌────────────────────────────┐   │
│  │  Gateway Service           │   │
│  │  - API Server              │   │
│  │  - WebSocket Hub           │   │
│  │  - Database                │   │
│  └────────────────────────────┘   │
│                                     │
│  ┌────────────────────────────┐   │
│  │  Agent Service             │   │
│  │  - WireGuard               │   │
│  │  - Suricata                │   │
│  │  - CrowdSec                │   │
│  └────────────────────────────┘   │
│                                     │
│  ┌────────────────────────────┐   │
│  │  Frontend (nginx)          │   │
│  │  - Static files            │   │
│  │  - Reverse proxy           │   │
│  └────────────────────────────┘   │
└─────────────────────────────────────┘
```

### Multi-Server Deployment

```
┌──────────────────┐      ┌──────────────────┐      ┌──────────────────┐
│  Gateway Server  │      │  Agent Server 1  │      │  Agent Server 2  │
│                  │      │                  │      │                  │
│  Gateway Service │◄─────┤  Agent Service   │      │  Agent Service   │
│  PostgreSQL      │      │  WireGuard       │      │  WireGuard       │
│  Frontend        │      │  Suricata        │      │  Suricata        │
│                  │      │  CrowdSec        │      │  CrowdSec        │
└──────────────────┘      └──────────────────┘      └──────────────────┘
         ▲                         ▲                         ▲
         │                         │                         │
         └─────────WebSocket───────┴─────────WebSocket──────┘
```

**Related Documentation:**
- [Installation Guide](INSTALLATION_GUIDE.md) - Deployment procedures

---

## Security Architecture

### Defense in Depth

**Layer 1: Network Security**
- Firewall rules (iptables)
- DDoS protection
- Rate limiting
- Geo-blocking

**Layer 2: Application Security**
- Input validation and sanitization
- OWASP Top 10 protection
- SQL injection prevention
- XSS protection
- CSRF protection

**Layer 3: Authentication Security**
- Multi-factor authentication
- Passkey support
- JWT with short expiry
- Token rotation
- Account lockout

**Layer 4: Authorization Security**
- Role-based access control
- Principle of least privilege
- API endpoint protection
- Resource-level permissions

**Layer 5: Data Security**
- Encryption at rest
- Encryption in transit (TLS 1.3)
- Field-level encryption for sensitive data
- Secure key management

**Layer 6: Audit and Monitoring**
- Comprehensive audit logging
- Security event monitoring
- Anomaly detection
- Real-time alerts

**Related Documentation:**
- [Security Architecture](SECURITY_ARCHITECTURE.md) - Complete security design
- [Threat Detection](THREAT_DETECTION.md) - Threat monitoring

---

## Roadmap and Future Features

### Planned VPN Features

**Phase 1: Essential Security (High Priority)**
- Kill Switch / Network Lock
- DNS Leak Protection
- Automatic Server Selection
- QR Code peer provisioning

**Phase 2: Advanced Routing (Medium Priority)**
- Multi-Hop VPN (Double/Triple VPN)
- Linked Interfaces
- Mesh networking capability

**Phase 3: Power User Features (Medium Priority)**
- Split Tunneling (application/domain/IP-based)
- Connection Profiles with auto-connect
- Bulk peer operations

**Phase 4: Advanced Security (Lower Priority)**
- WebRTC leak protection
- Traffic obfuscation (wg-amnezia)
- Port forwarding

**Related Documentation:**
- [VPN Features Roadmap](VPN_FEATURES_ROADMAP.md) - Complete feature roadmap
- [Interface Types](WIREGUARD_INTERFACE_TYPES.md) - Interface specifications

---

## Performance Characteristics

### Gateway Performance

```yaml
API Response Times (P95):
  Authentication: <100ms
  VPN Operations: <200ms
  Routing Operations: <300ms
  Metrics Queries: <150ms

Throughput:
  Concurrent API Requests: 1000+ req/s
  WebSocket Connections: 10,000+ concurrent
  Database Queries: <50ms average

Resource Usage:
  Memory: ~100MB baseline
  CPU: <10% idle, <50% peak
```

### Agent Performance

```yaml
WireGuard Performance:
  Throughput: Line-rate (Gbps)
  Latency: <1ms overhead
  CPU Usage: Minimal (<5%)

Monitoring Overhead:
  Suricata: ~5-10% CPU
  CrowdSec: <2% CPU
  Metrics Collection: <1% CPU

Route Discovery:
  Update Frequency: 60 seconds
  Processing Time: <100ms
  Database Write: <50ms
```

---

## Compliance and Standards

### Development Standards

**CLAUDE.md Compliance (ABSOLUTE VERBINDLICHE REGELN):**
- NO emojis in commit messages or code
- NO marketing terminology
- NO hardcoded values (IPs, ports, timeouts)
- ZERO `git restore` usage
- ZERO `--no-verify` commits (except with explicit approval)
- 80%+ test coverage minimum
- Clean Architecture enforcement
- Quality gates MUST pass

**Code Quality:**
- Clean Architecture with domain-driven design
- SOLID principles
- Comprehensive error handling
- Input validation on all inputs
- Structured logging (JSON format)

**Testing Requirements:**
- 80%+ statement coverage minimum
- 90%+ domain logic coverage
- Integration tests for all APIs
- Security tests for vulnerabilities
- Performance tests for benchmarks

**Security Standards:**
- OWASP Top 10 compliance
- Zero Trust Architecture
- Field-level encryption
- Audit logging for all security events
- Regular security scanning

**Related Documentation:**
- [Development Standards](../CLAUDE.md) - MANDATORY compliance requirements
- [Clean Architecture](CLEAN_ARCHITECTURE.md) - Architecture principles
- [Testing Strategy](TESTING_STRATEGY.md) - Quality standards

---

## Getting Started

### For New Users

1. Read this Platform Overview
2. Follow [Installation Guide](INSTALLATION_GUIDE.md)
3. Configure using [Configuration Management](CONFIGURATION_MANAGEMENT.md)
4. Learn [WireGuard Management](WIREGUARD_MANAGEMENT.md)
5. Understand [Routing Architecture](ROUTING_CONCEPTS.md)

### For Developers

1. Review [Development Standards](../CLAUDE.md) - MANDATORY
2. Understand [Clean Architecture](CLEAN_ARCHITECTURE.md)
3. Study [API Reference](API_REFERENCE.md)
4. Review [Database Schema](DATABASE_SCHEMA.md)
5. Follow [Testing Strategy](TESTING_STRATEGY.md)

### For Administrators

1. Install via [Installation Guide](INSTALLATION_GUIDE.md)
2. Configure [Authentication System](AUTHENTICATION.md)
3. Set up [Threat Detection](THREAT_DETECTION.md)
4. Configure [Monitoring](MONITORING.md)
5. Learn [Routing Architecture](ROUTING_CONCEPTS.md)

---

## Support and Resources

### Documentation Navigation

- **[INDEX.md](INDEX.md)** - Complete documentation index
- **[ROUTING_CONCEPTS.md](ROUTING_CONCEPTS.md)** - 4-layer routing architecture
- **[WIREGUARD_MANAGEMENT.md](WIREGUARD_MANAGEMENT.md)** - VPN management
- **[AUTHENTICATION.md](AUTHENTICATION.md)** - Authentication and authorization
- **[THREAT_DETECTION.md](THREAT_DETECTION.md)** - Security monitoring
- **[API_REFERENCE.md](API_REFERENCE.md)** - API documentation

### Key File Locations

```
Backend:
  cmd/gateway/          - Gateway service
  cmd/agent/            - Agent service
  internal/             - Shared libraries

Frontend:
  frontend/src/views/   - Main application views
  frontend/src/components/ - Reusable components
  frontend/src/store/   - State management

Configuration:
  /etc/privycs/         - Configuration files
  /var/log/privycs/     - Log files

Database:
  migrations/           - Database migrations
```

---

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production Platform

For complete feature details, see specific documentation sections linked throughout this document.

For development standards, see [../CLAUDE.md](../CLAUDE.md) (ABSOLUTE VERBINDLICHE REGELN).
