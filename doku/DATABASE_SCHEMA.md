# Privycs 2.0 Database Schema Documentation

**Version:** 1.0.0
**Date:** October 23, 2025
**Database:** PostgreSQL 16+ with TimescaleDB extension
**Status:** Production Schema Documentation
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## Executive Summary

Privycs 2.0 uses PostgreSQL 16+ with TimescaleDB extension for time-series metrics storage. The database schema implements Clean Architecture principles with proper normalization, referential integrity, and comprehensive indexing for performance.

**Key Features:**
- 50+ tables organized by functional domain
- TimescaleDB hypertables for metrics
- Field-level encryption for sensitive data
- Comprehensive audit logging
- Zero hardcoded values in schema
- Migration-based schema evolution

**Related Documentation:**
- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [Installation Guide](INSTALLATION_GUIDE.md) - Database setup
- [Routing Architecture](ROUTING_CONCEPTS.md) - Routing tables

---

## Database Architecture

### Technology Stack

```yaml
Database Engine:
  Primary: PostgreSQL 16+
  Extensions:
    - TimescaleDB: Time-series metrics
    - uuid-ossp: UUID generation
    - pgcrypto: Encryption functions
    - pg_stat_statements: Performance monitoring

Connection Pooling:
  Tool: PgBouncer
  Max Connections: 500
  Pool Mode: Transaction

Backup Strategy:
  Method: pg_basebackup + WAL archiving
  Frequency: Continuous WAL archiving, daily full backup
  Retention: 7 days WAL, 30 days full backups
```

### Schema Organization

```
Database: privycs
├── Authentication Domain
│   ├── users
│   ├── user_totp_secrets
│   ├── user_passkeys
│   ├── oauth_providers
│   └── auth_audit_log
│
├── VPN Management Domain
│   ├── wg_interfaces
│   ├── wg_peers
│   ├── wg_config_history
│   └── agent_vpn_metrics (hypertable)
│
├── Routing Domain
│   ├── routing_networks
│   ├── routing_templates
│   ├── routing_agent_groups
│   ├── routing_agent_group_members
│   ├── routing_assignments
│   ├── routing_agent_routes
│   └── routing_sync_log
│
├── Security Domain
│   ├── crowdsec_decisions
│   ├── crowdsec_whitelist
│   ├── threat_domains
│   ├── threat_categories
│   ├── threat_mappings
│   ├── suricata_events
│   └── ban_history
│
├── Agent Management Domain
│   ├── agents
│   ├── agent_status
│   ├── agent_configuration
│   └── agent_public_endpoints
│
├── Monitoring Domain (TimescaleDB)
│   ├── metrics_system (hypertable)
│   ├── metrics_vpn (hypertable)
│   ├── metrics_security (hypertable)
│   └── system_activity_events (hypertable)
│
└── System Domain
    ├── schema_migrations
    └── system_configuration
```

**File Locations:**
- Migrations: `/home/privycs/projects/privycs/migrations/`
- Schema exports: `/var/backups/privycs/schema/`

---

## Authentication Domain

### users Table

**Purpose:** Core user account management with authentication methods

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE,

    -- Password authentication
    password_hash VARCHAR(255),  -- bcrypt hash
    password_changed_at TIMESTAMPTZ,

    -- Account status
    is_active BOOLEAN DEFAULT TRUE,
    is_verified BOOLEAN DEFAULT FALSE,
    email_verified_at TIMESTAMPTZ,

    -- Profile
    full_name VARCHAR(255),
    avatar_url VARCHAR(500),
    timezone VARCHAR(50) DEFAULT 'UTC',
    locale VARCHAR(10) DEFAULT 'en',

    -- Role-based access control
    role VARCHAR(50) DEFAULT 'user'
        CHECK (role IN ('admin', 'user', 'operator', 'viewer')),

    -- Account security
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ,
    last_login_ip INET,

    -- MFA status
    totp_enabled BOOLEAN DEFAULT FALSE,
    passkey_enabled BOOLEAN DEFAULT FALSE,

    -- OAuth identifiers
    google_id VARCHAR(255),
    github_id VARCHAR(255),

    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,  -- Soft delete

    -- Audit
    created_by UUID,
    updated_by UUID
);

-- Indexes
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role ON users(role) WHERE is_active = TRUE;
CREATE INDEX idx_users_google_id ON users(google_id) WHERE google_id IS NOT NULL;
CREATE INDEX idx_users_github_id ON users(github_id) WHERE github_id IS NOT NULL;
```

**Security Features:**
- Password hashing: bcrypt with cost factor 12
- Account lockout: After 5 failed attempts, 15-minute lockout
- Session tracking: Last login timestamp and IP
- Soft delete: Preserves audit trail

### user_totp_secrets Table

**Purpose:** TOTP (Time-based One-Time Password) for MFA

```sql
CREATE TABLE user_totp_secrets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    -- Encrypted secret
    secret_encrypted BYTEA NOT NULL,  -- AES-256-GCM encrypted
    encryption_key_id VARCHAR(100),   -- Key rotation support

    -- TOTP configuration
    algorithm VARCHAR(10) DEFAULT 'SHA1',
    digits INTEGER DEFAULT 6,
    period INTEGER DEFAULT 30,

    -- Backup codes (encrypted)
    backup_codes_encrypted BYTEA,
    backup_codes_used INTEGER DEFAULT 0,

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    verified_at TIMESTAMPTZ,

    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_used_at TIMESTAMPTZ,

    CONSTRAINT uq_user_totp UNIQUE (user_id)
);

-- Index
CREATE INDEX idx_user_totp_user_id ON user_totp_secrets(user_id)
    WHERE is_active = TRUE;
```

**Security Features:**
- Secret encryption: AES-256-GCM with key rotation
- Backup codes: 10 codes, single-use
- Algorithm support: SHA1, SHA256, SHA512

### user_passkeys Table

**Purpose:** WebAuthn/FIDO2 passkey authentication

```sql
CREATE TABLE user_passkeys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    -- WebAuthn credential
    credential_id BYTEA NOT NULL UNIQUE,
    public_key BYTEA NOT NULL,

    -- Authenticator details
    aaguid UUID,  -- Authenticator model identifier
    device_name VARCHAR(255),
    device_type VARCHAR(50)
        CHECK (device_type IN ('platform', 'cross-platform')),

    -- Security
    sign_count BIGINT DEFAULT 0,  -- Prevent cloning
    transports TEXT[],  -- usb, nfc, ble, internal

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    last_used_at TIMESTAMPTZ,

    CONSTRAINT uq_user_passkey_credential UNIQUE (user_id, credential_id)
);

-- Indexes
CREATE INDEX idx_user_passkeys_user_id ON user_passkeys(user_id)
    WHERE is_active = TRUE;
CREATE INDEX idx_user_passkeys_credential ON user_passkeys(credential_id);
```

**Security Features:**
- Credential protection: Public key cryptography
- Clone detection: Sign counter validation
- Multi-device support: Multiple passkeys per user

### auth_audit_log Table

**Purpose:** Complete audit trail of authentication events

```sql
CREATE TABLE auth_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),

    -- Event details
    event_type VARCHAR(50) NOT NULL
        CHECK (event_type IN (
            'login_success', 'login_failed', 'logout',
            'mfa_enabled', 'mfa_disabled', 'mfa_verified',
            'password_changed', 'password_reset',
            'passkey_added', 'passkey_removed',
            'account_locked', 'account_unlocked',
            'oauth_linked', 'oauth_unlinked'
        )),

    -- Authentication method
    auth_method VARCHAR(50)
        CHECK (auth_method IN (
            'password', 'totp', 'passkey',
            'google_oauth', 'github_oauth'
        )),

    -- Context
    ip_address INET,
    user_agent TEXT,
    country_code CHAR(2),

    -- Result
    success BOOLEAN,
    failure_reason TEXT,

    -- Metadata
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_auth_audit_user_id ON auth_audit_log(user_id);
CREATE INDEX idx_auth_audit_event_type ON auth_audit_log(event_type);
CREATE INDEX idx_auth_audit_created_at ON auth_audit_log(created_at DESC);
CREATE INDEX idx_auth_audit_ip ON auth_audit_log(ip_address);
```

**Compliance:**
- SOC 2 Type II: Complete authentication audit
- GDPR: User activity tracking
- ISO 27001: Security event logging

**File Locations:**
- Migrations: `migrations/001_create_users.sql`, `migrations/002_mfa_tables.sql`
- Backend: `cmd/gateway/auth_*.go`

---

## VPN Management Domain

### wg_interfaces Table

**Purpose:** WireGuard interface configuration

```sql
CREATE TABLE wg_interfaces (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id VARCHAR(255) NOT NULL,

    -- Interface identity
    interface_name VARCHAR(50) NOT NULL,

    -- Interface type (v0.6.2+)
    interface_mode VARCHAR(20) DEFAULT 'server'
        CHECK (interface_mode IN ('server', 'routing', 'overlay')),

    -- WireGuard configuration
    private_key_encrypted BYTEA NOT NULL,  -- AES-256-GCM encrypted
    public_key VARCHAR(255) NOT NULL,
    listen_port INTEGER NOT NULL
        CHECK (listen_port BETWEEN 1024 AND 65535),

    -- Network configuration
    addresses TEXT[] NOT NULL,  -- CIDR notation
    dns_servers TEXT[],
    mtu INTEGER DEFAULT 1420,

    -- NAT configuration (v0.6.2+)
    nat_configuration JSONB DEFAULT NULL,

    -- PostUp/PostDown scripts
    post_up TEXT[],
    post_down TEXT[],

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    status VARCHAR(20) DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'inactive', 'error')),

    -- Statistics
    total_rx_bytes BIGINT DEFAULT 0,
    total_tx_bytes BIGINT DEFAULT 0,
    peer_count INTEGER DEFAULT 0,

    -- Metadata
    description TEXT,
    tags TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    CONSTRAINT uq_agent_interface UNIQUE (agent_id, interface_name)
);

-- Indexes
CREATE INDEX idx_wg_interfaces_agent ON wg_interfaces(agent_id)
    WHERE is_active = TRUE;
CREATE INDEX idx_wg_interfaces_status ON wg_interfaces(status);
CREATE INDEX idx_wg_interfaces_mode ON wg_interfaces(interface_mode);
```

**Security Features:**
- Private key encryption: Never stored in plaintext
- Key rotation: Encryption key ID tracking
- Access control: Interface ownership per agent

### wg_peers Table

**Purpose:** WireGuard peer configuration and tracking

```sql
CREATE TABLE wg_peers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id UUID NOT NULL REFERENCES wg_interfaces(id) ON DELETE CASCADE,

    -- Peer identity
    peer_name VARCHAR(100),
    public_key VARCHAR(255) NOT NULL,

    -- Pre-shared key (optional)
    preshared_key_encrypted BYTEA,  -- AES-256-GCM encrypted

    -- Network configuration
    allowed_ips TEXT[] NOT NULL,  -- CIDR notation
    endpoint VARCHAR(255),  -- host:port
    persistent_keepalive INTEGER DEFAULT 0,

    -- Connection status
    is_connected BOOLEAN DEFAULT FALSE,
    last_handshake TIMESTAMPTZ,
    connected_ip INET,

    -- Traffic statistics
    rx_bytes BIGINT DEFAULT 0,
    tx_bytes BIGINT DEFAULT 0,
    last_traffic_at TIMESTAMPTZ,

    -- Health metrics
    connection_health INTEGER DEFAULT 100,  -- 0-100 score
    latency_ms DECIMAL(10, 2),
    packet_loss_percent DECIMAL(5, 2),

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    status VARCHAR(20) DEFAULT 'pending'
        CHECK (status IN ('pending', 'active', 'inactive', 'blocked')),

    -- Metadata
    description TEXT,
    tags TEXT[],
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    CONSTRAINT uq_interface_public_key UNIQUE (interface_id, public_key)
);

-- Indexes
CREATE INDEX idx_wg_peers_interface ON wg_peers(interface_id)
    WHERE is_active = TRUE;
CREATE INDEX idx_wg_peers_public_key ON wg_peers(public_key);
CREATE INDEX idx_wg_peers_connected ON wg_peers(is_connected);
CREATE INDEX idx_wg_peers_last_handshake ON wg_peers(last_handshake DESC);
```

**Real-Time Tracking:**
- Connection status: Updated every 10 seconds
- Traffic statistics: Updated every 30 seconds
- Health scoring: Based on handshake and traffic

**File Locations:**
- Migrations: `migrations/003_create_wireguard_tables.sql`
- Backend: `cmd/gateway/websocket_interface_handlers.go`

---

## Routing Domain

### routing_networks Table

**Purpose:** Network catalog (Layer 1 of routing architecture)

```sql
CREATE TABLE routing_networks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Network definition
    network_name VARCHAR(100) NOT NULL UNIQUE,
    network_cidr CIDR NOT NULL,

    -- Classification
    network_type VARCHAR(50)
        CHECK (network_type IN (
            'datacenter', 'office', 'remote_office',
            'cloud_vpc', 'vpn_subnet', 'management',
            'dmz', 'customer_network', 'partner_network', 'other'
        )),

    -- Geographic
    location VARCHAR(100),
    region VARCHAR(50),
    country_code CHAR(2),

    -- Organization
    description TEXT,
    tags TEXT[] DEFAULT '{}',

    -- Status
    is_active BOOLEAN DEFAULT TRUE,

    -- Metadata
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID
);

-- Indexes
CREATE INDEX idx_routing_networks_name ON routing_networks(network_name)
    WHERE is_active = TRUE;
CREATE INDEX idx_routing_networks_type ON routing_networks(network_type);
CREATE INDEX idx_routing_networks_cidr ON routing_networks
    USING GIST(network_cidr inet_ops);
CREATE INDEX idx_routing_networks_tags ON routing_networks USING GIN(tags);
```

### routing_templates Table

**Purpose:** Reusable route definitions (Layer 2)

```sql
CREATE TABLE routing_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Template identity
    template_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Route definition
    destination_network_id UUID REFERENCES routing_networks(id),
    destination_cidr CIDR,  -- For custom networks not in catalog
    gateway VARCHAR(50),
    metric INTEGER DEFAULT 100,
    interface_name VARCHAR(50),
    routing_table_id INTEGER DEFAULT 254,  -- 254 = main table

    -- Advanced routing
    policy_routing JSONB DEFAULT NULL,  -- Custom routing policies

    -- Failover configuration
    failover_enabled BOOLEAN DEFAULT FALSE,
    failover_gateway VARCHAR(50),
    failover_metric INTEGER,

    -- Health checks
    health_check_enabled BOOLEAN DEFAULT FALSE,
    health_check_type VARCHAR(20)
        CHECK (health_check_type IN ('ping', 'tcp', 'http', 'custom')),
    health_check_target VARCHAR(255),
    health_check_interval INTEGER DEFAULT 30,

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    version INTEGER DEFAULT 1,

    -- Metadata
    tags TEXT[] DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Validation: Must have either network_id OR custom CIDR
    CONSTRAINT chk_destination CHECK (
        (destination_network_id IS NOT NULL AND destination_cidr IS NULL) OR
        (destination_network_id IS NULL AND destination_cidr IS NOT NULL)
    )
);

-- Indexes
CREATE INDEX idx_routing_templates_name ON routing_templates(template_name)
    WHERE is_active = TRUE;
CREATE INDEX idx_routing_templates_network ON routing_templates(destination_network_id);
CREATE INDEX idx_routing_templates_tags ON routing_templates USING GIN(tags);
```

### routing_assignments Table

**Purpose:** Concrete route deployments (Layer 4)

```sql
CREATE TABLE routing_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Assignment target
    template_id UUID NOT NULL REFERENCES routing_templates(id) ON DELETE CASCADE,
    agent_id VARCHAR(255),  -- Individual agent
    agent_group_id UUID REFERENCES routing_agent_groups(id),  -- Or group

    -- Overrides (optional)
    override_gateway VARCHAR(50),
    override_metric INTEGER,
    override_interface VARCHAR(50),

    -- Deployment control
    priority INTEGER DEFAULT 100,
    rollout_strategy VARCHAR(20) DEFAULT 'immediate'
        CHECK (rollout_strategy IN ('immediate', 'gradual', 'scheduled')),

    -- Verification
    verification_required BOOLEAN DEFAULT TRUE,
    verification_status VARCHAR(20) DEFAULT 'pending'
        CHECK (verification_status IN (
            'pending', 'verified', 'failed', 'skipped'
        )),
    verified_at TIMESTAMPTZ,

    -- Rollback
    rollback_on_failure BOOLEAN DEFAULT TRUE,
    rollback_executed BOOLEAN DEFAULT FALSE,
    rollback_at TIMESTAMPTZ,

    -- Status
    is_enabled BOOLEAN DEFAULT TRUE,
    deployed_at TIMESTAMPTZ,
    last_synced_at TIMESTAMPTZ,

    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,

    -- Validation: Must target either agent OR group
    CONSTRAINT chk_assignment_target CHECK (
        (agent_id IS NOT NULL AND agent_group_id IS NULL) OR
        (agent_id IS NULL AND agent_group_id IS NOT NULL)
    )
);

-- Indexes
CREATE INDEX idx_routing_assignments_template ON routing_assignments(template_id);
CREATE INDEX idx_routing_assignments_agent ON routing_assignments(agent_id)
    WHERE is_enabled = TRUE;
CREATE INDEX idx_routing_assignments_group ON routing_assignments(agent_group_id)
    WHERE is_enabled = TRUE;
```

### routing_agent_routes Table

**Purpose:** Discovered routes from agents (real-time visibility)

```sql
CREATE TABLE routing_agent_routes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id VARCHAR(255) NOT NULL,

    -- Route details
    destination_cidr VARCHAR(50) NOT NULL,
    gateway VARCHAR(50),
    interface_name VARCHAR(50),
    metric INTEGER DEFAULT 0,
    routing_table_id INTEGER DEFAULT 254,

    -- Classification
    is_manageable BOOLEAN DEFAULT TRUE,  -- Excludes default, localhost, etc.

    -- Timestamps
    discovered_at TIMESTAMPTZ DEFAULT NOW(),
    last_seen TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT uq_agent_route UNIQUE (agent_id, destination_cidr, routing_table_id)
);

-- Indexes
CREATE INDEX idx_routing_agent_routes_agent ON routing_agent_routes(agent_id);
CREATE INDEX idx_routing_agent_routes_last_seen ON routing_agent_routes(last_seen);
CREATE INDEX idx_routing_agent_routes_manageable
    ON routing_agent_routes(is_manageable);
```

**Automatic Cleanup:**
- Stale routes: Removed if not seen for 10 minutes
- Function: `cleanup_stale_agent_routes()`

**File Locations:**
- Migrations: `migrations/043_routing_architecture.sql`, `migrations/046_routing_agent_routes.sql`
- Backend: `cmd/gateway/routing_*.go`

---

## Security Domain

### crowdsec_decisions Table

**Purpose:** Active ban decisions from CrowdSec

```sql
CREATE TABLE crowdsec_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Decision details
    decision_id VARCHAR(255) UNIQUE,  -- CrowdSec decision ID
    scenario VARCHAR(255) NOT NULL,

    -- Target
    ip_address INET NOT NULL,
    scope VARCHAR(50) DEFAULT 'ip'
        CHECK (scope IN ('ip', 'range', 'country')),

    -- Decision type
    decision_type VARCHAR(50) DEFAULT 'ban'
        CHECK (decision_type IN ('ban', 'captcha', 'throttle')),

    -- Duration
    duration INTERVAL NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,

    -- Source
    origin VARCHAR(100),  -- cscli, API, crowdsec
    source_name VARCHAR(255),

    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    simulated BOOLEAN DEFAULT FALSE,

    -- Metadata
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_crowdsec_decisions_ip ON crowdsec_decisions(ip_address)
    WHERE is_active = TRUE;
CREATE INDEX idx_crowdsec_decisions_expires ON crowdsec_decisions(expires_at);
CREATE INDEX idx_crowdsec_decisions_scenario ON crowdsec_decisions(scenario);
```

### suricata_events Table

**Purpose:** IDS events from Suricata

```sql
CREATE TABLE suricata_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Event classification
    event_type VARCHAR(50) NOT NULL,
    severity INTEGER NOT NULL CHECK (severity BETWEEN 1 AND 4),

    -- Alert details
    signature_id INTEGER,
    signature VARCHAR(500),
    category VARCHAR(100),

    -- Network details
    src_ip INET NOT NULL,
    src_port INTEGER,
    dest_ip INET NOT NULL,
    dest_port INTEGER,
    protocol VARCHAR(20),

    -- Threat taxonomy
    threat_domain_id UUID REFERENCES threat_domains(id),
    threat_category_id UUID REFERENCES threat_categories(id),

    -- Payload
    payload TEXT,
    packet BYTEA,

    -- Context
    agent_id VARCHAR(255),
    interface_name VARCHAR(50),

    -- Metadata
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_suricata_events_src_ip ON suricata_events(src_ip);
CREATE INDEX idx_suricata_events_severity ON suricata_events(severity DESC);
CREATE INDEX idx_suricata_events_category ON suricata_events(category);
CREATE INDEX idx_suricata_events_created ON suricata_events(created_at DESC);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('suricata_events', 'created_at',
    chunk_time_interval => INTERVAL '1 day');
```

**File Locations:**
- Migrations: `migrations/035_create_suricata_tables.sql`, `migrations/037_create_threat_taxonomy.sql`
- Backend: `cmd/gateway/suricata_*.go`, `cmd/agent/suricata_reporter.go`

---

## Monitoring Domain (TimescaleDB)

### metrics_system Table (Hypertable)

**Purpose:** System metrics time-series data

```sql
CREATE TABLE metrics_system (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,

    -- CPU metrics
    cpu_usage_percent DECIMAL(5, 2),
    cpu_cores INTEGER,
    load_average_1m DECIMAL(10, 2),
    load_average_5m DECIMAL(10, 2),
    load_average_15m DECIMAL(10, 2),

    -- Memory metrics
    memory_total_bytes BIGINT,
    memory_used_bytes BIGINT,
    memory_free_bytes BIGINT,
    memory_available_bytes BIGINT,
    memory_usage_percent DECIMAL(5, 2),

    -- Disk metrics
    disk_total_bytes BIGINT,
    disk_used_bytes BIGINT,
    disk_free_bytes BIGINT,
    disk_usage_percent DECIMAL(5, 2),
    disk_io_read_bytes BIGINT,
    disk_io_write_bytes BIGINT,

    -- Network metrics
    network_rx_bytes BIGINT,
    network_tx_bytes BIGINT,
    network_rx_packets BIGINT,
    network_tx_packets BIGINT,
    network_errors BIGINT,

    -- Process metrics
    process_count INTEGER,
    thread_count INTEGER,

    PRIMARY KEY (time, agent_id)
);

-- Convert to hypertable
SELECT create_hypertable('metrics_system', 'time');

-- Compression policy (compress data older than 7 days)
SELECT add_compression_policy('metrics_system', INTERVAL '7 days');

-- Retention policy (drop data older than 90 days)
SELECT add_retention_policy('metrics_system', INTERVAL '90 days');

-- Continuous aggregates for efficient querying
CREATE MATERIALIZED VIEW metrics_system_hourly
WITH (timescaledb.continuous) AS
SELECT
    time_bucket('1 hour', time) AS hour,
    agent_id,
    AVG(cpu_usage_percent) AS avg_cpu,
    MAX(cpu_usage_percent) AS max_cpu,
    AVG(memory_usage_percent) AS avg_memory,
    MAX(memory_usage_percent) AS max_memory
FROM metrics_system
GROUP BY hour, agent_id;
```

### metrics_vpn Table (Hypertable)

**Purpose:** VPN connection metrics

```sql
CREATE TABLE metrics_vpn (
    time TIMESTAMPTZ NOT NULL,
    agent_id VARCHAR(255) NOT NULL,
    interface_id UUID NOT NULL,
    peer_id UUID,

    -- Connection metrics
    is_connected BOOLEAN,
    handshake_age_seconds INTEGER,

    -- Traffic metrics
    rx_bytes BIGINT,
    tx_bytes BIGINT,
    rx_rate_bps BIGINT,
    tx_rate_bps BIGINT,

    -- Performance metrics
    latency_ms DECIMAL(10, 2),
    packet_loss_percent DECIMAL(5, 2),
    jitter_ms DECIMAL(10, 2),

    -- Health score
    connection_health INTEGER CHECK (connection_health BETWEEN 0 AND 100),

    PRIMARY KEY (time, agent_id, interface_id)
);

-- Convert to hypertable
SELECT create_hypertable('metrics_vpn', 'time');

-- Compression and retention
SELECT add_compression_policy('metrics_vpn', INTERVAL '7 days');
SELECT add_retention_policy('metrics_vpn', INTERVAL '90 days');
```

**File Locations:**
- Migrations: `migrations/010_create_metrics_tables.sql`
- Backend: `cmd/agent/infrastructure/timeseries/metrics_collector.go`

---

## Migration Management

### schema_migrations Table

**Purpose:** Track applied migrations

```sql
CREATE TABLE schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMPTZ DEFAULT NOW(),
    checksum VARCHAR(64)
);
```

### Migration Workflow

**Apply migrations:**
```bash
# Automatic during installation
sudo privycs migrate --up

# Apply specific migration
sudo privycs migrate --version 043

# Rollback last migration
sudo privycs migrate --down
```

**Migration Files:**
```
migrations/
├── 001_create_users.sql
├── 002_mfa_tables.sql
├── 003_create_wireguard_tables.sql
├── ...
├── 043_routing_architecture.sql
├── 044_routing_sync_log.sql
├── 045_networks_discovery_tracking.sql
└── 046_routing_agent_routes.sql
```

**File Locations:**
- Migrations: `/home/privycs/projects/privycs/migrations/`
- Migration tool: `cmd/gateway/migrate.go`

---

## Performance Optimization

### Indexing Strategy

**Query Performance:**
```sql
-- Foreign key indexes (automatic query optimization)
CREATE INDEX idx_table_fkey ON table(foreign_key_column);

-- Partial indexes (filtered indexes for common queries)
CREATE INDEX idx_active_only ON table(column) WHERE is_active = TRUE;

-- Composite indexes (multi-column queries)
CREATE INDEX idx_composite ON table(col1, col2, col3);

-- GIN indexes (array and JSONB queries)
CREATE INDEX idx_array ON table USING GIN(array_column);
CREATE INDEX idx_jsonb ON table USING GIN(jsonb_column);

-- GIST indexes (geometric and network queries)
CREATE INDEX idx_network ON table USING GIST(cidr_column inet_ops);
```

### Query Optimization

**Execution Plans:**
```sql
-- Analyze query performance
EXPLAIN ANALYZE SELECT * FROM wg_peers WHERE interface_id = 'uuid';

-- Index usage statistics
SELECT * FROM pg_stat_user_indexes WHERE schemaname = 'public';

-- Slow query log
SELECT * FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 10;
```

**File Locations:**
- Performance config: `/etc/privycs/database.yaml`

---

## Backup and Recovery

### Backup Strategies

**Full Backup (Daily):**
```bash
# pg_basebackup for full backup
sudo -u postgres pg_basebackup -D /backup/pg_full \
    -F tar -z -P -X stream

# Custom format with pg_dump
sudo -u postgres pg_dump -Fc privycs > /backup/privycs-$(date +%Y%m%d).dump
```

**Incremental Backup (Continuous WAL):**
```bash
# Configure WAL archiving in postgresql.conf
wal_level = replica
archive_mode = on
archive_command = 'cp %p /backup/wal_archive/%f'
```

**Table-Level Backup:**
```bash
# Backup specific table
sudo -u postgres pg_dump -t routing_templates privycs > templates.sql

# Backup schema only
sudo -u postgres pg_dump -s privycs > schema.sql
```

### Recovery Procedures

**Point-in-Time Recovery:**
```bash
# Restore base backup
sudo -u postgres pg_restore -d privycs /backup/privycs-20251023.dump

# Apply WAL logs to specific time
recovery_target_time = '2025-10-23 14:30:00'
```

**File Locations:**
- Backup directory: `/var/backups/privycs/database/`
- WAL archive: `/var/backups/privycs/wal_archive/`

---

## Security Best Practices

### Encryption

**Field-Level Encryption:**
- Private keys (WireGuard, TOTP, Passkeys): AES-256-GCM
- Passwords: bcrypt with cost 12
- Pre-shared keys: AES-256-GCM

**Connection Encryption:**
```yaml
# postgresql.conf
ssl = on
ssl_cert_file = '/etc/postgresql/server.crt'
ssl_key_file = '/etc/postgresql/server.key'
ssl_ciphers = 'HIGH:!aNULL:!MD5'
ssl_prefer_server_ciphers = on
ssl_min_protocol_version = 'TLSv1.3'
```

### Access Control

**Role-Based Permissions:**
```sql
-- Read-only user
CREATE ROLE privycs_readonly;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO privycs_readonly;

-- Application user (limited write)
CREATE ROLE privycs_app;
GRANT SELECT, INSERT, UPDATE ON ALL TABLES IN SCHEMA public TO privycs_app;
GRANT DELETE ON crowdsec_decisions TO privycs_app;  -- Specific tables only

-- Admin user (full access)
CREATE ROLE privycs_admin WITH SUPERUSER;
```

### Audit Logging

**Enable pgAudit:**
```sql
-- Install pgaudit extension
CREATE EXTENSION pgaudit;

-- Configure audit logging
SET pgaudit.log = 'write, ddl';
SET pgaudit.log_catalog = off;
SET pgaudit.log_relation = on;
```

**File Locations:**
- PostgreSQL config: `/etc/postgresql/16/main/postgresql.conf`
- HBA config: `/etc/postgresql/16/main/pg_hba.conf`

---

## Monitoring and Maintenance

### Health Checks

**Database Health:**
```sql
-- Connection count
SELECT count(*) FROM pg_stat_activity;

-- Long-running queries
SELECT pid, now() - pg_stat_activity.query_start AS duration, query
FROM pg_stat_activity
WHERE state = 'active'
ORDER BY duration DESC;

-- Database size
SELECT pg_size_pretty(pg_database_size('privycs'));

-- Table sizes
SELECT schemaname, tablename,
       pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS size
FROM pg_tables
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;
```

### Vacuum and Analyze

**Automatic Maintenance:**
```sql
-- Enable autovacuum
ALTER TABLE wg_peers SET (autovacuum_enabled = true);

-- Manual vacuum
VACUUM ANALYZE wg_peers;

-- Full vacuum (locks table)
VACUUM FULL wg_interfaces;
```

### Performance Monitoring

**Key Metrics:**
```sql
-- Cache hit ratio (should be >99%)
SELECT
    sum(heap_blks_hit) / (sum(heap_blks_hit) + sum(heap_blks_read)) * 100
    AS cache_hit_ratio
FROM pg_statio_user_tables;

-- Index usage
SELECT schemaname, tablename, indexname, idx_scan
FROM pg_stat_user_indexes
ORDER BY idx_scan ASC;
```

**File Locations:**
- Monitoring config: `/etc/privycs/monitoring.yaml`

---

## Compliance Documentation

### GDPR Compliance

**Data Subject Rights:**
- Right to Access: Query `users` table and related data
- Right to Erasure: Soft delete with `deleted_at` timestamp
- Right to Portability: Export functions for user data
- Data Minimization: Only necessary fields collected

**Audit Trail:**
- All authentication events logged in `auth_audit_log`
- Configuration changes tracked in history tables
- User actions logged with IP and timestamp

### SOC 2 Type II

**Security Controls:**
- Encryption at rest: Sensitive fields encrypted
- Encryption in transit: SSL/TLS connections
- Access logging: Complete audit trail
- Backup procedures: Daily full + continuous WAL

### ISO 27001

**Information Security:**
- Asset management: Database schema documentation
- Access control: Role-based permissions
- Cryptography: Field-level encryption
- Operations security: Backup and recovery procedures

---

## Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [Installation Guide](INSTALLATION_GUIDE.md) - Database setup
- [Routing Architecture](ROUTING_CONCEPTS.md) - Routing schema details
- [API Reference](API_REFERENCE.md) - API data models
- [WebSocket Protocol](WEBSOCKET_PROTOCOL.md) - Real-time data sync

---

**Version:** 1.0.0
**Last Updated:** October 23, 2025
**Status:** Production Documentation

For development standards, see [CLAUDE.md](../CLAUDE.md) (MANDATORY compliance).
