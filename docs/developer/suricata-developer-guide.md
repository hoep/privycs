# Suricata IDS/IPS Developer Guide

**Version:** 1.0.0
**Last Updated:** October 16, 2025
**Target Audience:** Backend & Frontend Developers

---

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Database Schema](#database-schema)
3. [Backend Implementation](#backend-implementation)
4. [Frontend Implementation](#frontend-implementation)
5. [WebSocket Protocol](#websocket-protocol)
6. [API Integration](#api-integration)
7. [Testing](#testing)
8. [Contributing](#contributing)

---

## Architecture Overview

### System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                           Admin UI                               │
│  (Vue 3 + Composition API + Tailwind CSS)                       │
└────────────────────┬────────────────────────────────────────────┘
                     │ HTTP REST (Admin Auth Required)
                     │
┌────────────────────▼────────────────────────────────────────────┐
│                      Gateway Backend                             │
│  - HTTP API Handlers (Admin-only)                               │
│  - WebSocket Message Handlers (Agent ↔ Gateway)                 │
│  - Auto-Ban Service (CrowdSec Integration)                      │
│  - Live Activity Broadcaster                                    │
│  - Repository Layer (Database Access)                           │
└────────────┬──────────────┬──────────────────────────────────────┘
             │              │
             │ WebSocket    │ PostgreSQL + TimescaleDB
             │              │
┌────────────▼────┐   ┌────▼────────────────────────────────┐
│  Agent Backend  │   │     Database Schema                  │
│  - WebSocket    │   │  - suricata_status (hypertable)     │
│    Client       │   │  - suricata_alerts (hypertable)     │
│  - Command      │   │  - suricata_auto_bans               │
│    Handlers     │   │  - suricata_config                  │
│  - EVE Log      │   │  - suricata_rules                   │
│    Parser       │   │  - compliance_violations            │
│  - Suricata     │   │  - unified_activity_feed (view)     │
│    Reporter     │   └─────────────────────────────────────┘
└─────────────────┘
```

### Component Interaction Flow

**Installation Flow:**
```
1. Admin → [HTTP] → Gateway: POST /api/v1/suricata/install
2. Gateway → [WebSocket] → Agent: {type: "suricata_install", data: {...}}
3. Agent: Execute installation script (/opt/privycs/scripts/install_suricata.sh)
4. Agent → [WebSocket] → Gateway: Installation progress updates
5. Gateway → [WebSocket] → Admin UI: Real-time progress broadcast
6. Agent → [WebSocket] → Gateway: Installation complete
7. Gateway → Database: Update configuration
8. Gateway → [WebSocket] → Admin UI: Success notification
```

**Alert Processing Flow:**
```
1. Suricata: Detects threat → Writes to EVE JSON log
2. Agent Reporter: Parses EVE log → Creates alert event
3. Agent → [WebSocket] → Gateway: {type: "suricata_alert_event", data: {...}}
4. Gateway: Store alert in database (suricata_alerts table)
5. Gateway Auto-Ban Service: Check if alert triggers ban
   - IF severity threshold met:
     a. Check CrowdSec whitelist
     b. Create CrowdSec ban decision
     c. Record in suricata_auto_bans table
     d. Broadcast ban event
6. Gateway → [WebSocket] → Admin UI: Broadcast alert
7. Admin UI: Display in live activity feed + security dashboard
```

---

## Database Schema

### Tables

#### 1. suricata_status (TimescaleDB Hypertable)

**Purpose:** Store real-time Suricata performance metrics

```sql
CREATE TABLE suricata_status (
    id                  SERIAL PRIMARY KEY,
    agent_id            UUID NOT NULL,
    installed           BOOLEAN NOT NULL DEFAULT FALSE,
    service_running     BOOLEAN NOT NULL DEFAULT FALSE,
    version             VARCHAR(50),
    mode                VARCHAR(10),  -- 'ids' or 'ips'
    interface           VARCHAR(50),
    home_net            VARCHAR(100),
    packets_per_second  BIGINT DEFAULT 0,
    drop_rate           DECIMAL(5,2) DEFAULT 0.00,
    cpu_usage           DECIMAL(5,2) DEFAULT 0.00,
    memory_usage        BIGINT DEFAULT 0,  -- bytes
    uptime_seconds      BIGINT DEFAULT 0,
    last_rule_update    TIMESTAMP WITH TIME ZONE,
    timestamp           TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('suricata_status', 'timestamp');

-- Indexes
CREATE INDEX idx_suricata_status_agent ON suricata_status(agent_id, timestamp DESC);
CREATE INDEX idx_suricata_status_timestamp ON suricata_status(timestamp DESC);
```

**Usage:**
```go
// Store status update
status := &SuricataStatus{
    AgentID:          agentID,
    Installed:        true,
    ServiceRunning:   true,
    Version:          "7.0.0",
    PacketsPerSecond: 1000,
    DropRate:         0.02,
    Timestamp:        time.Now(),
}
err := repo.RecordStatus(ctx, status)
```

#### 2. suricata_alerts (TimescaleDB Hypertable)

**Purpose:** Store all security alerts detected by Suricata

```sql
CREATE TABLE suricata_alerts (
    id                  BIGSERIAL PRIMARY KEY,
    alert_id            VARCHAR(255) NOT NULL UNIQUE,
    agent_id            UUID NOT NULL,
    timestamp           TIMESTAMP WITH TIME ZONE NOT NULL,
    flow_id             BIGINT,
    in_iface            VARCHAR(50),
    event_type          VARCHAR(50),
    src_ip              INET NOT NULL,
    src_port            INTEGER,
    dest_ip             INET NOT NULL,
    dest_port           INTEGER,
    proto               VARCHAR(20),
    signature           TEXT NOT NULL,
    signature_id        INTEGER NOT NULL,
    category            VARCHAR(255),
    severity            VARCHAR(20) NOT NULL,  -- critical, high, medium, low
    action              VARCHAR(50),
    auto_ban_triggered  BOOLEAN DEFAULT FALSE,
    http                JSONB,  -- HTTP-specific details
    tls                 JSONB,  -- TLS-specific details
    dns                 JSONB,  -- DNS-specific details
    payload_printable   TEXT,
    metadata            JSONB,

    CONSTRAINT fk_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

-- Convert to TimescaleDB hypertable
SELECT create_hypertable('suricata_alerts', 'timestamp');

-- Indexes (20 total for optimal query performance)
CREATE INDEX idx_suricata_alerts_agent_timestamp ON suricata_alerts(agent_id, timestamp DESC);
CREATE INDEX idx_suricata_alerts_severity ON suricata_alerts(severity);
CREATE INDEX idx_suricata_alerts_src_ip ON suricata_alerts USING hash(src_ip);
CREATE INDEX idx_suricata_alerts_signature_id ON suricata_alerts(signature_id);
CREATE INDEX idx_suricata_alerts_category ON suricata_alerts(category);
CREATE INDEX idx_suricata_alerts_auto_ban ON suricata_alerts(auto_ban_triggered);
-- ... (14 more indexes - see migration file for complete list)
```

**Usage:**
```go
// Get alerts with filters
filters := map[string]interface{}{
    "agent_id": agentID,
    "severity": "critical",
    "limit":    100,
    "offset":   0,
}
alerts, err := repo.GetAlerts(ctx, filters)
```

#### 3. suricata_auto_bans

**Purpose:** Audit trail for automatic IP banning triggered by Suricata alerts

```sql
CREATE TABLE suricata_auto_bans (
    id                    BIGSERIAL PRIMARY KEY,
    alert_id              VARCHAR(255) NOT NULL,
    agent_id              UUID NOT NULL,
    ip_address            INET NOT NULL,
    ban_duration          VARCHAR(10) NOT NULL,  -- e.g., "24h", "48h"
    severity              VARCHAR(20) NOT NULL,
    signature             TEXT NOT NULL,
    signature_id          INTEGER NOT NULL,
    category              VARCHAR(255),
    alert_timestamp       TIMESTAMP WITH TIME ZONE NOT NULL,
    src_port              INTEGER,
    dest_ip               INET,
    dest_port             INTEGER,
    protocol              VARCHAR(20),
    payload               TEXT,
    ban_timestamp         TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    crowdsec_decision_id  INTEGER,  -- Cross-reference to CrowdSec

    CONSTRAINT fk_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
    CONSTRAINT fk_alert FOREIGN KEY (alert_id) REFERENCES suricata_alerts(alert_id) ON DELETE CASCADE
);

-- Indexes
CREATE INDEX idx_suricata_auto_bans_agent ON suricata_auto_bans(agent_id, ban_timestamp DESC);
CREATE INDEX idx_suricata_auto_bans_ip ON suricata_auto_bans USING hash(ip_address);
CREATE INDEX idx_suricata_auto_bans_timestamp ON suricata_auto_bans(ban_timestamp DESC);
```

#### 4. suricata_config

**Purpose:** Per-agent Suricata configuration

```sql
CREATE TABLE suricata_config (
    id                          BIGSERIAL PRIMARY KEY,
    agent_id                    UUID NOT NULL UNIQUE,
    interface                   VARCHAR(50) NOT NULL,
    home_net                    VARCHAR(100) NOT NULL,
    mode                        VARCHAR(10) NOT NULL,  -- 'ids' or 'ips'
    auto_ban_enabled            BOOLEAN NOT NULL DEFAULT TRUE,
    auto_ban_critical           BOOLEAN NOT NULL DEFAULT TRUE,
    auto_ban_high               BOOLEAN NOT NULL DEFAULT TRUE,
    auto_ban_medium             BOOLEAN NOT NULL DEFAULT FALSE,
    auto_ban_low                BOOLEAN NOT NULL DEFAULT FALSE,
    ban_duration_critical       VARCHAR(10) NOT NULL DEFAULT '48h',
    ban_duration_high           VARCHAR(10) NOT NULL DEFAULT '24h',
    ban_duration_medium         VARCHAR(10) NOT NULL DEFAULT '12h',
    ban_duration_low            VARCHAR(10) NOT NULL DEFAULT '6h',
    respect_crowdsec_whitelist  BOOLEAN NOT NULL DEFAULT TRUE,
    rule_update_frequency       VARCHAR(20) DEFAULT 'daily',
    created_at                  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at                  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    CONSTRAINT fk_agent FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

-- Index
CREATE UNIQUE INDEX idx_suricata_config_agent ON suricata_config(agent_id);
```

#### 5. unified_activity_feed (View)

**Purpose:** Unified view combining all activity types including Suricata

```sql
CREATE OR REPLACE VIEW unified_activity_feed AS
    -- ... interface events ...
    UNION ALL
    -- ... peer events ...
    UNION ALL
    -- ... system events ...
    UNION ALL
    -- Suricata alert events (NEW)
    SELECT
        'security_suricata' as type,
        alert_id as event_id,
        CASE
            WHEN auto_ban_triggered THEN 'suricata_alert_banned'
            ELSE 'suricata_alert'
        END as event_type,
        agent_id as interface_name,
        agent_id,
        timestamp as event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        'suricata' as triggered_by,
        NOT auto_ban_triggered as success,
        '' as actor_username,
        signature as target_name,
        severity,
        src_ip::text as ip_address,
        signature
    FROM suricata_alerts
    WHERE timestamp >= NOW() - INTERVAL '7 days'

    UNION ALL

    -- Suricata auto-ban events (NEW)
    SELECT
        'security_autoban' as type,
        id::text as event_id,
        'suricata_auto_ban' as event_type,
        agent_id as interface_name,
        agent_id,
        ban_timestamp as event_timestamp,
        '' as peer_key,
        '' as peer_name,
        'other' as peer_type,
        '' as peer_endpoint,
        'suricata' as triggered_by,
        true as success,
        '' as actor_username,
        signature as target_name,
        severity,
        ip_address::text as ip_address,
        signature
    FROM suricata_auto_bans
    WHERE ban_timestamp >= NOW() - INTERVAL '7 days';
```

---

## Backend Implementation

### Repository Pattern

**File:** `cmd/gateway/suricata_repository.go` (1,103 lines)

```go
type SuricataRepository struct {
    db *sql.DB
}

func NewSuricataRepository(db *sql.DB) *SuricataRepository {
    return &SuricataRepository{db: db}
}

// Core Methods (12 total):
// - RecordStatus(ctx, status) - Store metrics
// - RecordAlert(ctx, alert) - Store alerts
// - GetAlerts(ctx, filters) - Query alerts with dynamic filters
// - RecordAutoBan(ctx, ban) - Store auto-ban audit
// - UpsertConfig(ctx, config) - Atomic configuration updates
// - GetConfig(agentID) - Retrieve configuration
// - GetStatistics(ctx, agentID, timeRange) - Aggregate statistics
// - UpdateAlertAutoBanStatus(ctx, alertID, decisionID) - Mark alert as banned
// - GetLatestStatus(ctx, agentID) - Latest metrics
// - ... 3 more methods
```

**Example Usage:**

```go
// Store alert
alert := &SuricataAlert{
    AlertID:     uuid.New().String(),
    AgentID:     agentID,
    Timestamp:   time.Now(),
    SrcIP:       "192.168.1.100",
    DestIP:      "10.0.0.50",
    Signature:   "ET MALWARE Suspicious HTTP Request",
    SignatureID: 2024001,
    Severity:    "critical",
}
err := repo.RecordAlert(ctx, alert)

// Query alerts
filters := map[string]interface{}{
    "agent_id": agentID,
    "severity": "critical",
    "time_range": "24h",
    "limit":    100,
}
alerts, err := repo.GetAlerts(ctx, filters)

// Get statistics
stats, err := repo.GetStatistics(ctx, agentID, "24h")
fmt.Printf("Critical: %d, High: %d\n", stats.CriticalAlerts, stats.HighAlerts)
```

### Auto-Ban Service

**File:** `cmd/gateway/suricata_autoban_service.go` (571 lines)

**Key Methods:**

```go
type SuricataAutoBanService struct {
    db      *sql.DB
    gateway *Gateway
}

// ProcessAlert - Main entry point for auto-ban decision
func (s *SuricataAutoBanService) ProcessAlert(ctx context.Context, alert *SuricataAlertEvent) error {
    // 1. Load agent configuration
    config, err := s.GetSuricataConfig(ctx, alert.AgentID)

    // 2. Check if alert should trigger ban
    shouldBan, reason := s.ShouldTriggerAutoBan(alert, config)
    if !shouldBan {
        return nil
    }

    // 3. Check CrowdSec whitelist (ALWAYS respected)
    if config.RespectCrowdSecWhitelist {
        isWhitelisted, err := s.CheckWhitelist(ctx, alert.AgentID, alert.SrcIP)
        if isWhitelisted {
            return nil // Never ban whitelisted IPs
        }
    }

    // 4. Check for existing ban (avoid duplicates)
    exists, err := s.CheckExistingBan(ctx, alert.AgentID, alert.SrcIP)
    if exists {
        return nil
    }

    // 5. Trigger CrowdSec ban
    decisionID, err := s.CreateCrowdSecDecision(ctx, alert, banDuration)

    // 6. Record in audit trail
    err = s.RecordAutoBan(ctx, alert, decisionID, banDuration)

    // 7. Broadcast to admins
    s.broadcastAutoBanEvent(alert, decisionID, banDuration)

    return nil
}

// ShouldTriggerAutoBan - Decision logic
func (s *SuricataAutoBanService) ShouldTriggerAutoBan(
    alert *SuricataAlertEvent,
    config *SuricataConfig,
) (bool, string) {
    if !config.AutoBanEnabled {
        return false, "auto-ban globally disabled"
    }

    switch alert.Severity {
    case "critical":
        if config.AutoBanCritical {
            return true, "critical severity with auto-ban enabled"
        }
    case "high":
        if config.AutoBanHigh {
            return true, "high severity with auto-ban enabled"
        }
    case "medium":
        if config.AutoBanMedium {
            return true, "medium severity with auto-ban enabled"
        }
    case "low":
        if config.AutoBanLow {
            return true, "low severity with auto-ban enabled"
        }
    }

    return false, fmt.Sprintf("auto-ban disabled for %s severity", alert.Severity)
}
```

### WebSocket Handler

**File:** `cmd/gateway/suricata_websocket_handler.go` (1,185 lines)

**Message Types:**

```go
const (
    CmdSuricataInstall      = "suricata_install"
    CmdSuricataStart        = "suricata_start"
    CmdSuricataStop         = "suricata_stop"
    CmdSuricataRestart      = "suricata_restart"
    CmdSuricataGetStatus    = "suricata_get_status"
    CmdSuricataGetAlerts    = "suricata_get_alerts"
    CmdSuricataReloadRules  = "suricata_reload_rules"
)

// Handler registration (in main Gateway setup)
func (g *Gateway) setupSuricataHandlers() {
    g.wsHandlers["suricata_status_update"] = g.handleSuricataStatusUpdate
    g.wsHandlers["suricata_alert_event"] = g.handleSuricataAlertEvent
    g.wsHandlers["suricata_install_progress"] = g.handleSuricataInstallProgress
}

// Handle status updates from agent
func (g *Gateway) handleSuricataStatusUpdate(agent *AgentConnection, msg GatewayMessage) {
    // 1. Parse status from message
    // 2. Validate fields
    // 3. Store in database (TimescaleDB)
    // 4. Broadcast to admin clients
}

// Handle alert events from agent
func (g *Gateway) handleSuricataAlertEvent(agent *AgentConnection, msg GatewayMessage) {
    // 1. Parse alert from message
    // 2. Store in database
    // 3. Check for auto-ban trigger
    // 4. Broadcast alert to admins
    // 5. Update alert count badges
}
```

### Live Activity Broadcaster

**File:** `cmd/gateway/suricata_activity_broadcaster.go` (371 lines)

```go
// broadcastSuricataAlertActivity - Send alert to unified activity feed
func (g *Gateway) broadcastSuricataAlertActivity(alert *SuricataAlertEvent) {
    eventType := "suricata_alert"
    if alert.AutoBanTriggered {
        eventType = "suricata_alert_banned"
    }

    updateMessage := map[string]interface{}{
        "type": "suricata_activity_update",
        "data": map[string]interface{}{
            "activity_type":   "security_suricata",
            "event_id":        alert.AlertID,
            "event_type":      eventType,
            "event_timestamp": alert.Timestamp.Unix(),
            "agent_id":        alert.AgentID,
            "severity":        alert.Severity,
            "signature":       alert.Signature,
            "src_ip":          alert.SrcIP,
            "auto_ban":        alert.AutoBanTriggered,
        },
    }

    g.BroadcastToFrontendClients(updateMessage)
}

// Other broadcast functions:
// - broadcastSuricataAutoBanActivity()
// - broadcastSuricataInstallationActivity()
// - broadcastSuricataServiceActivity()
// - broadcastSuricataConfigActivity()
// - broadcastSuricataRuleActivity()
// - broadcastSuricataMetricsActivity()
```

---

## Frontend Implementation

### API Service

**File:** `frontend/src/services/suricataApi.js` (430+ lines)

```javascript
import { apiRequest } from '@/config/api.js'

// Get Suricata status for agent
export async function getSuricataStatus(agentId) {
  return await apiRequest(`/api/v1/suricata/status`, {
    method: 'GET',
    params: { agent_id: agentId }
  })
}

// Install Suricata on agent
export async function installSuricata(agentId, config) {
  // Validation
  if (!config.interface) throw new Error('Interface is required')
  if (!validateCIDR(config.home_net)) throw new Error('Invalid CIDR notation')
  if (!['ids', 'ips'].includes(config.mode)) throw new Error('Invalid mode')

  return await apiRequest(`/api/v1/suricata/install`, {
    method: 'POST',
    body: JSON.stringify({
      agent_id: agentId,
      interface: config.interface,
      home_net: config.home_net,
      mode: config.mode
    })
  })
}

// Connect to installation progress WebSocket
export function connectToInstallProgress(sessionId) {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${window.location.host}/api/v1/suricata/stream/${sessionId}`
  return new WebSocket(wsUrl)
}

// Get alerts with filters
export async function getSuricataAlerts(agentId, filters = {}) {
  const params = new URLSearchParams({
    agent_id: agentId,
    limit: filters.limit || 100,
    offset: filters.offset || 0
  })

  if (filters.severity) params.append('severity', filters.severity)
  if (filters.time_range) params.append('time_range', filters.time_range)

  return await apiRequest(`/api/v1/suricata/alerts?${params}`, {
    method: 'GET'
  })
}

// Update configuration
export async function updateSuricataConfig(agentId, config) {
  // Validate ban durations
  if (config.ban_duration_critical && !validateDuration(config.ban_duration_critical)) {
    throw new Error('Invalid ban_duration_critical')
  }

  return await apiRequest(`/api/v1/suricata/config`, {
    method: 'PUT',
    body: JSON.stringify({
      agent_id: agentId,
      ...config
    })
  })
}

// Helper: Validate CIDR notation
export function validateCIDR(cidr) {
  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  return cidrRegex.test(cidr)
}

// Helper: Validate duration format
export function validateDuration(duration) {
  const durationRegex = /^\d+h$/
  return durationRegex.test(duration)
}

// Helper: Format severity for display
export function formatSeverity(severity) {
  const severityMap = {
    critical: { label: 'Critical', bgColor: 'bg-red-100', textColor: 'text-red-800' },
    high:     { label: 'High',     bgColor: 'bg-orange-100', textColor: 'text-orange-800' },
    medium:   { label: 'Medium',   bgColor: 'bg-yellow-100', textColor: 'text-yellow-800' },
    low:      { label: 'Low',      bgColor: 'bg-blue-100', textColor: 'text-blue-800' }
  }
  return severityMap[severity] || { label: 'Unknown', bgColor: 'bg-gray-100', textColor: 'text-gray-800' }
}
```

### Main Config Component

**File:** `frontend/src/views/servers/config/security/SuricataConfig.vue` (500+ lines)

**Key Sections:**

```vue
<template>
  <div>
    <!-- Status Header -->
    <div class="bg-gradient-to-r from-purple-600 to-pink-600">
      <StatusBadge :running="status.service_running" />
      <MetricsDisplay :packets-per-second="status.packets_per_second" />
    </div>

    <!-- Service Control -->
    <div class="flex space-x-3">
      <button @click="deploySuricata">Deploy Suricata</button>
      <button @click="controlService('start')">Start</button>
      <button @click="controlService('stop')">Stop</button>
      <button @click="controlService('restart')">Restart</button>
    </div>

    <!-- Metrics Grid -->
    <div class="grid grid-cols-4 gap-4">
      <SuricataMetricCard
        title="Packets/sec"
        :value="status.packets_per_second"
        icon="BoltIcon"
        color="blue"
      />
      <!-- 3 more metric cards -->
    </div>

    <!-- Alert Statistics -->
    <div class="grid grid-cols-4 gap-4">
      <StatCard title="Critical" :count="stats.critical_alerts" color="red" />
      <!-- 3 more stat cards -->
    </div>

    <!-- Real-Time Alert Stream -->
    <div class="space-y-2">
      <SuricataAlertCard
        v-for="alert in recentAlerts"
        :key="alert.alert_id"
        :alert="alert"
        @click="showAlertDetails(alert)"
        @ban="banIP(alert)"
      />
    </div>

    <!-- Auto-Ban Configuration -->
    <div class="space-y-4">
      <div class="flex items-center">
        <input type="checkbox" v-model="config.auto_ban_enabled" />
        <label>Enable Auto-Ban</label>
      </div>
      <!-- Severity checkboxes -->
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useWebSocket } from '@/composables/useWebSocket'
import { getSuricataStatus, getSuricataStatistics, controlSuricataService } from '@/services/suricataApi'

const props = defineProps({
  serverId: { type: String, required: true }
})

const status = ref({})
const stats = ref({})
const recentAlerts = ref([])
const config = ref({})

// WebSocket subscriptions
const { on } = useWebSocket()

onMounted(() => {
  loadStatus()
  loadStatistics()

  // Subscribe to real-time updates
  const unsubscribeStatus = on('suricata_status_update', (data) => {
    if (data.agent_id === props.serverId) {
      status.value = { ...status.value, ...data }
    }
  })

  const unsubscribeAlert = on('suricata_security_alert', (data) => {
    if (data.agent_id === props.serverId) {
      recentAlerts.value.unshift(data)
      if (recentAlerts.value.length > 20) {
        recentAlerts.value.pop()
      }
    }
  })
})

async function controlService(action) {
  await controlSuricataService(props.serverId, action)
}
</script>
```

### Live Activity Integration

**File:** `frontend/src/components/dashboard/LiveActivityCard.vue` (619 lines)

**Suricata Event Handling:**

```javascript
// Handle Suricata activity updates via WebSocket
const handleSuricataActivityUpdate = (data) => {
  const newActivity = {
    id: `ws_suricata_${Date.now()}_${Math.random()}`,
    type: data.activity_type || 'security_suricata',
    event_type: data.event_type,
    timestamp: new Date(data.event_timestamp * 1000),
    severity: data.severity || 'info',
    src_ip: data.src_ip,
    signature: data.signature,
    auto_ban: data.auto_ban
  }

  if (isWithinTimeRange(newActivity.timestamp)) {
    activities.value.unshift(newActivity)
  }
}

// Subscribe to Suricata events
const unsubscribeSuricata = on('suricata_activity_update', handleSuricataActivityUpdate)

// Icon mapping
function getActivityIcon(type, eventType) {
  if (type === 'security_suricata' || eventType === 'suricata_alert') {
    if (eventType === 'suricata_alert_banned') return ShieldExclamationIcon
    return ExclamationCircleIcon
  }
  if (type === 'security_autoban' || eventType === 'suricata_auto_ban') {
    return ShieldExclamationIcon
  }
  // ... other mappings
}

// Color mapping
function getActivityColor(eventType, severity) {
  if (eventType === 'suricata_alert' || eventType === 'suricata_alert_banned') {
    if (severity === 'critical') return 'bg-red-100 text-red-800'
    if (severity === 'high') return 'bg-orange-100 text-orange-800'
    if (severity === 'medium') return 'bg-yellow-100 text-yellow-800'
    if (severity === 'low') return 'bg-blue-100 text-blue-800'
  }
  if (eventType === 'suricata_auto_ban') {
    return 'bg-red-100 text-red-800'
  }
  // ... other mappings
}

// Message formatting
function getActivityMessage(activity) {
  if (activity.type === 'security_suricata') {
    const signature = activity.signature || 'Security threat'
    const srcIp = activity.src_ip || 'unknown'
    const autoBan = activity.auto_ban || activity.event_type === 'suricata_alert_banned'

    if (autoBan) {
      return `${signature} detected from ${srcIp} (auto-banned)`
    }
    return `${signature} detected from ${srcIp}`
  }

  if (activity.type === 'security_autoban') {
    const ipAddress = activity.ip_address || activity.src_ip || 'unknown'
    const signature = activity.signature || 'security threat'
    return `Auto-banned ${ipAddress} for ${signature}`
  }
  // ... other mappings
}
```

---

## WebSocket Protocol

### Message Format

All WebSocket messages follow this structure:

```json
{
  "type": "message_type",
  "agent_id": "uuid",
  "timestamp": "2025-10-16T10:30:00Z",
  "data": {
    // Message-specific data
  },
  "request_id": "optional-uuid"
}
```

### Gateway → Agent Messages

#### Install Command
```json
{
  "type": "suricata_install",
  "agent_id": "agent-123",
  "timestamp": "2025-10-16T10:30:00Z",
  "data": {
    "interface": "eth0",
    "home_net": "10.8.0.0/24",
    "mode": "ids"
  },
  "request_id": "req-456"
}
```

#### Control Command
```json
{
  "type": "suricata_control",
  "agent_id": "agent-123",
  "data": {
    "action": "start"  // start, stop, restart
  }
}
```

### Agent → Gateway Messages

#### Status Update
```json
{
  "type": "suricata_status_update",
  "agent_id": "agent-123",
  "timestamp": "2025-10-16T10:30:00Z",
  "data": {
    "installed": true,
    "service_running": true,
    "version": "7.0.0",
    "mode": "ids",
    "interface": "eth0",
    "packets_per_second": 1000,
    "drop_rate": 0.02,
    "cpu_usage": 15.3,
    "memory_usage": 536870912,
    "uptime_seconds": 3600
  }
}
```

#### Alert Event
```json
{
  "type": "suricata_alert_event",
  "agent_id": "agent-123",
  "timestamp": "2025-10-16T10:30:15Z",
  "data": {
    "alert_id": "alert-789",
    "flow_id": 12345,
    "in_iface": "eth0",
    "event_type": "alert",
    "src_ip": "192.168.1.100",
    "src_port": 54321,
    "dest_ip": "10.0.0.50",
    "dest_port": 80,
    "proto": "TCP",
    "signature": "ET MALWARE Suspicious HTTP Request",
    "signature_id": 2024001,
    "category": "Malware Command and Control Activity Detected",
    "severity": "critical",
    "action": "allowed",
    "http": {
      "hostname": "malicious.example.com",
      "url": "/malware.exe",
      "http_method": "GET",
      "http_user_agent": "Mozilla/5.0..."
    },
    "payload_printable": "GET /malware.exe HTTP/1.1..."
  }
}
```

#### Installation Progress
```json
{
  "type": "suricata_install_progress",
  "agent_id": "agent-123",
  "timestamp": "2025-10-16T10:30:30Z",
  "data": {
    "session_id": "session-123",
    "step": "packages",
    "status": "in_progress",
    "progress": 40,
    "log": "Installing Suricata packages..."
  }
}
```

---

## API Integration

### Authentication

All API endpoints require admin authentication:

```http
Authorization: Bearer <jwt_token>
X-Admin-Role: admin
```

### HTTP Endpoints

#### GET /api/v1/suricata/status

**Query Parameters:**
```
agent_id: UUID (required)
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "installed": true,
    "service_running": true,
    "version": "7.0.0",
    "packets_per_second": 1000,
    "drop_rate": 0.02,
    "cpu_usage": 15.3,
    "memory_usage": 536870912
  }
}
```

#### POST /api/v1/suricata/install

**Request Body:**
```json
{
  "agent_id": "agent-123",
  "interface": "eth0",
  "home_net": "10.8.0.0/24",
  "mode": "ids"
}
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "session_id": "session-456",
    "message": "Installation started"
  }
}
```

#### GET /api/v1/suricata/alerts

**Query Parameters:**
```
agent_id: UUID (required)
severity: string (optional) - critical, high, medium, low
time_range: string (optional) - 1h, 24h, 7d, 30d
category: string (optional)
limit: integer (default: 100)
offset: integer (default: 0)
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "alerts": [
      {
        "alert_id": "alert-789",
        "timestamp": "2025-10-16T10:30:15Z",
        "severity": "critical",
        "signature": "ET MALWARE Suspicious HTTP Request",
        "src_ip": "192.168.1.100",
        "dest_ip": "10.0.0.50",
        "auto_ban_triggered": true
      }
    ],
    "total": 1234,
    "limit": 100,
    "offset": 0
  }
}
```

#### GET /api/v1/suricata/statistics

**Query Parameters:**
```
agent_id: UUID (required)
time_range: string (default: 24h)
```

**Response:**
```json
{
  "status": "success",
  "data": {
    "total_alerts": 1234,
    "critical_alerts": 12,
    "high_alerts": 45,
    "medium_alerts": 567,
    "low_alerts": 610,
    "auto_bans_triggered": 8,
    "unique_source_ips": 234,
    "unique_signatures": 89,
    "top_categories": [
      {"category": "Malware", "count": 456},
      {"category": "Exploit", "count": 234}
    ]
  }
}
```

#### PUT /api/v1/suricata/config

**Request Body:**
```json
{
  "agent_id": "agent-123",
  "auto_ban_enabled": true,
  "auto_ban_critical": true,
  "auto_ban_high": true,
  "auto_ban_medium": false,
  "auto_ban_low": false,
  "ban_duration_critical": "48h",
  "ban_duration_high": "24h",
  "respect_crowdsec_whitelist": true
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Configuration updated successfully"
}
```

---

## Testing

### Unit Tests

**Run Tests:**
```bash
# Backend
cd cmd/gateway
go test -v -cover

# Frontend
cd frontend
npm run test:unit
```

**Coverage Requirements:**
- Backend: 80%+ overall, 90%+ for critical paths
- Frontend: 80%+ overall

**Example Test:**
```go
func TestSuricataRepository_RecordAlert(t *testing.T) {
    db := setupTestDB(t)
    defer db.Close()

    repo := NewSuricataRepository(db)
    ctx := context.Background()

    alert := &SuricataAlert{
        AlertID:     "test-001",
        AgentID:     "agent-1",
        Severity:    "critical",
        SrcIP:       "1.2.3.4",
        Signature:   "Test Alert",
        Timestamp:   time.Now(),
    }

    err := repo.RecordAlert(ctx, alert)
    require.NoError(t, err)

    // Verify stored
    var count int
    err = db.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM suricata_alerts WHERE alert_id = $1
    `, alert.AlertID).Scan(&count)
    require.NoError(t, err)
    assert.Equal(t, 1, count)
}
```

### Integration Tests

```bash
# Requires PostgreSQL test database
export TEST_DB_URL="postgres://test:test@localhost/privycs_test"

# Run integration tests
go test -v -tags=integration ./...
```

### E2E Tests

```bash
cd frontend
npm run test:e2e
```

**E2E Scenarios:**
1. Full installation flow
2. Alert processing → auto-ban flow
3. Configuration management
4. Live activity updates

---

## Contributing

### Code Style

**Backend (Go):**
- Follow `gofmt` standard formatting
- Use `golint` for linting
- Run `go vet` before committing

**Frontend (JavaScript/Vue):**
- Use ESLint with Airbnb config
- Follow Vue 3 Composition API patterns
- Use Prettier for formatting

### Commit Messages

**Format:**
```
type(scope): subject

body

footer
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `refactor`: Code refactoring
- `test`: Adding tests
- `perf`: Performance improvements

**Example:**
```
feat(suricata): add auto-ban whitelist integration

Implement CrowdSec whitelist checking before triggering
automatic IP bans from Suricata alerts. Ensures trusted
infrastructure is never banned.

Closes #123
```

### Pull Request Process

1. Create feature branch from `develop`
2. Implement changes with tests
3. Ensure all tests pass (80%+ coverage)
4. Run security scans (gosec, npm audit)
5. Update documentation
6. Submit PR with description
7. Wait for code review (2 reviewers required)
8. Address review feedback
9. Merge to `develop` after approval

---

## Resources

- **Suricata Documentation:** https://suricata.io/docs/
- **CrowdSec Documentation:** https://docs.crowdsec.net/
- **TimescaleDB Documentation:** https://docs.timescale.com/
- **Vue 3 Documentation:** https://vuejs.org/
- **Go Documentation:** https://go.dev/doc/

---

**End of Developer Guide**

For administration guide, see: `docs/admin/suricata-admin-guide.md`
For deployment guide, see: `docs/deployment/suricata-deployment.md`
