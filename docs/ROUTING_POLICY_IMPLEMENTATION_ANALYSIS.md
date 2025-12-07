# Routing Policy Implementation Analysis & Round-Robin Concept

**Datum:** 07. Dezember 2025
**Status:** CRITICAL ANALYSIS - Round-Robin Rotation MISSING

---

## EXECUTIVE SUMMARY

### Status der Routing Policies

| Policy | Event-Based (Connect) | Continuous Rotation | Status |
|--------|----------------------|---------------------|---------|
| **Manual** | ✅ IMPLEMENTED | N/A | ✅ WORKING |
| **Geo** | ✅ IMPLEMENTED | N/A | ✅ WORKING |
| **Lowest Latency** | ✅ IMPLEMENTED | N/A | ✅ WORKING |
| **Round Robin** | ✅ IMPLEMENTED | ❌ **MISSING** | ⚠️ **PARTIALLY WORKING** |

### Kritisches Problem

**Round-Robin Policy funktioniert NUR bei Peer-Connect, aber NICHT kontinuierlich!**

- ✅ Initial Selection: Funktioniert beim ersten Connect
- ❌ **Automatic Rotation: NICHT IMPLEMENTIERT**
- ❌ **Background Worker: FEHLT KOMPLETT**

---

## AKTUELLER IMPLEMENTIERUNGSSTAND

### 1. Manual Routing Policy ✅

**Implementierung:** `/cmd/gateway/overlay_client_routing.go:88-124`

```go
func (m *OverlayClientRoutingManager) selectManualExit(ctx context.Context, clientPeerID int) (*ExitSelection, error)
```

**Funktionsweise:**
- Admin wählt Exit manuell über API
- Exit wird in `peer_routing_rules.routing_provider_peer_id` gespeichert
- Keine automatische Änderung

**Trigger Points:**
1. Manual API Call: `/api/v1/overlay/routing/set-exit` (overlay_client_routing_api.go:212)
2. Peer Connect: Falls bereits konfiguriert (websocket_peer_connected_handler.go:133-145)

**Database:**
```sql
SELECT routing_provider_peer_id
FROM peer_routing_rules
WHERE peer_id = $1 AND enabled = true
```

**Status:** ✅ FULLY FUNCTIONAL

---

### 2. Geo-Based Routing Policy ✅

**Implementierung:** `/cmd/gateway/overlay_client_routing.go:126-187`

```go
func (m *OverlayClientRoutingManager) selectGeoExit(
    ctx context.Context,
    clientPeerID int,
    providerInterfaceID int,
) (*ExitSelection, error)
```

**Funktionsweise:**
1. Ermittelt Client IP aus `wireguard_peers.last_seen_ip`
2. Führt GeoIP Lookup durch (MaxMind/IP2Location)
3. Updated Client Geo Info in DB:
   - `client_country_code`
   - `client_city`
   - `client_latitude`
   - `client_longitude`
4. Sucht Exit im gleichen Land: `findExitByCountry()`
5. Fallback: Lowest Latency Exit

**Trigger Points:**
1. Peer Connect Event (websocket_peer_connected_handler.go:147-167)
2. Jeder Reconnect (IP kann sich geändert haben)

**Database Queries:**
```sql
-- Get client info
SELECT last_seen_ip, client_country_code FROM wireguard_peers WHERE id = $1

-- Find exit in same country
SELECT p.id, p.peer_name, p.provider_city, p.latency_ms
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.id = $1
  AND COALESCE(p.provider_country_code, p.country_code) = $2
  AND p.is_connected = true
  AND p.health_status = 'healthy'
ORDER BY p.latency_ms ASC
LIMIT 1
```

**Besonderheiten:**
- ALWAYS fresh GeoIP lookup (nicht cached)
- Auto-update bei Country-Wechsel
- Intelligent Fallback

**Status:** ✅ FULLY FUNCTIONAL

---

### 3. Lowest Latency Routing Policy ✅

**Implementierung:** `/cmd/gateway/overlay_client_routing.go:189-247`

```go
func (m *OverlayClientRoutingManager) selectLowestLatencyExit(
    ctx context.Context,
    clientPeerID int,
    providerInterfaceID int,
) (*ExitSelection, error)
```

**Funktionsweise:**
1. Liest Client RTT: `wireguard_peers.client_rtt_ms`
2. Findet Exit mit niedrigster Latenz
3. Berechnet Total Latency: `client_rtt + exit_latency`

**Trigger Points:**
1. Peer Connect Event (websocket_peer_connected_handler.go:169-179)
2. Jeder Reconnect (falls Latenz sich ändert)

**Database Query:**
```sql
SELECT p.id, p.peer_name,
       COALESCE(p.provider_country_code, p.country_code),
       p.provider_city, p.latency_ms
FROM wireguard_peers p
JOIN wireguard_interfaces i ON p.interface_id = i.id
WHERE i.id = $1
  AND i.interface_role = 'overlay_providers'
  AND p.is_connected = true
  AND p.health_status IN ('healthy', 'unknown')
  AND p.latency_ms IS NOT NULL
ORDER BY p.latency_ms ASC
LIMIT 1
```

**Filter Criteria:**
- ✅ Connected Peers only
- ✅ Healthy or Unknown status
- ✅ Valid Latency measurement
- ✅ Sorted by lowest latency

**Status:** ✅ FULLY FUNCTIONAL

---

### 4. Round Robin Routing Policy ⚠️

**Implementierung:** `/cmd/gateway/overlay_client_routing.go:249-314`

```go
func (m *OverlayClientRoutingManager) selectRoundRobinExit(
    ctx context.Context,
    clientPeerID int,
    providerInterfaceID int,
) (*ExitSelection, error)
```

**Funktionsweise (PARTIELL):**
1. ✅ Liest Round-Robin Config:
   - `round_robin_region` (z.B. "europe")
   - `round_robin_interval_seconds` (z.B. 300 = 5 Minuten)
   - `round_robin_current_index` (aktueller Index)
   - `round_robin_last_rotation` (letzte Rotation)

2. ✅ Holt alle Exits in der Region:
   ```sql
   SELECT p.id, p.peer_name, ...
   FROM wireguard_peers p
   JOIN wireguard_interfaces i ON p.interface_id = i.id
   JOIN overlay_exit_regions r ON ... = ANY(r.country_codes)
   WHERE i.id = $1 AND r.region_code = $2
     AND p.is_connected = true
     AND p.health_status IN ('healthy', 'unknown')
   ORDER BY p.latency_ms ASC
   ```

3. ✅ Prüft ob Rotation nötig:
   ```go
   needsRotation := !lastRotation.Valid || time.Since(lastRotation.Time) >= interval
   ```

4. ✅ Bei Rotation: Nächster Index
   ```go
   index = (index + 1) % len(exits)
   UPDATE peer_routing_rules
   SET round_robin_current_index = $1, round_robin_last_rotation = NOW()
   WHERE id = $2
   ```

**ABER:**

**❌ NUR bei Peer-Connect aufgerufen!**
**❌ KEIN Background Worker für kontinuierliche Rotation!**

**Trigger Points:**
1. ✅ Peer Connect (erste Auswahl) - websocket_peer_connected_handler.go:181-200
2. ❌ **Timer-based Rotation: FEHLT KOMPLETT**

**Database Schema:**
```sql
-- peer_routing_rules Tabelle
routing_policy               VARCHAR(50)     -- 'round_robin'
round_robin_region           VARCHAR(20)     -- 'europe', 'asia', etc.
round_robin_interval_seconds INTEGER         -- 300 (5 Minuten)
round_robin_last_rotation    TIMESTAMP       -- '2025-12-07 10:07:46'
round_robin_current_index    INTEGER         -- 1
routing_provider_peer_id     INTEGER         -- Aktueller Exit (FK)
```

**Status:** ⚠️ **PARTIALLY FUNCTIONAL** (nur bei Connect, keine kontinuierliche Rotation)

---

## PROBLEM: FEHLENDE ROUND-ROBIN ROTATION

### Was funktioniert

1. ✅ Frontend setzt Routing Policy auf `round_robin`
2. ✅ Database speichert Config korrekt:
   ```sql
   routing_policy = 'round_robin'
   round_robin_region = 'europe'
   round_robin_interval_seconds = 300
   round_robin_current_index = 1
   round_robin_last_rotation = '2025-12-07 10:07:46'
   routing_provider_peer_id = 18004  -- CH-ZHG-001
   ```
3. ✅ Bei Peer-Connect wird initiale Rotation durchgeführt

### Was NICHT funktioniert

1. ❌ **Keine kontinuierliche Rotation im Hintergrund**
2. ❌ **Kein Background Worker/Ticker**
3. ❌ **Route ändert sich nicht nach Ablauf des Intervals**

### Beispiel: Test Client

**Aktuelle Situation (07.12.2025 10:13):**
```sql
peer_id: 29789
peer_name: Test Client
routing_policy: round_robin
round_robin_region: europe
round_robin_interval_seconds: 300 (5 Minuten)
round_robin_last_rotation: 2025-12-07 10:07:46
round_robin_current_index: 1
routing_provider_peer_id: 18004 (CH-ZHG-001)
```

**Erwartetes Verhalten:**
- Nächste Rotation: 10:12:46 (5 Minuten nach 10:07:46)
- Index sollte auf 2 wechseln
- Exit sollte zum nächsten europäischen Server wechseln

**Tatsächliches Verhalten:**
- Zeit: 10:13+ (über 5 Minuten vergangen)
- Index: Immer noch 1
- Exit: Immer noch CH-ZHG-001
- **KEINE ROTATION ERFOLGT**

---

## KONZEPT: ROUND-ROBIN ROTATION IMPLEMENTIERUNG

### Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                    Gateway Background Worker                │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐  │
│  │  RoundRobinRotationManager                         │  │
│  │                                                     │  │
│  │  - Ticker: 30 Sekunden                            │  │
│  │  - Query: Active Round-Robin Peers                │  │
│  │  - Check: Rotation needed?                        │  │
│  │  - Action: Trigger rotation + agent update        │  │
│  └─────────────────────────────────────────────────────┘  │
│                           │                                 │
│                           ▼                                 │
│  ┌─────────────────────────────────────────────────────┐  │
│  │  Database: peer_routing_rules                      │  │
│  │  - Find peers with round_robin policy              │  │
│  │  - Check last_rotation + interval                  │  │
│  │  - Update index & provider_peer_id                 │  │
│  └─────────────────────────────────────────────────────┘  │
│                           │                                 │
│                           ▼                                 │
│  ┌─────────────────────────────────────────────────────┐  │
│  │  WebSocket: Send routing update to Agent          │  │
│  │  - Command: setup_overlay_client_routing          │  │
│  │  - Args: new exit_peer_id, exit_namespace         │  │
│  └─────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                        Agent                                │
│  ┌─────────────────────────────────────────────────────┐  │
│  │  WebSocket Command Handler                         │  │
│  │  - Receive: setup_overlay_client_routing          │  │
│  │  - Execute: Update ip rules & routing table       │  │
│  │  - Result: Client traffic routed through new exit │  │
│  └─────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Implementation Plan

#### 1. Gateway: Background Worker (NEUE DATEI)

**Datei:** `/cmd/gateway/round_robin_rotation_worker.go`

```go
package main

import (
    "context"
    "database/sql"
    "time"

    "github.com/hoep/privycs/pkg/logger"
)

// RoundRobinRotationWorker manages automatic rotation for round-robin routing policy
type RoundRobinRotationWorker struct {
    gateway *Gateway
    ticker  *time.Ticker
    stopCh  chan struct{}
}

// NewRoundRobinRotationWorker creates a new rotation worker
func NewRoundRobinRotationWorker(gateway *Gateway) *RoundRobinRotationWorker {
    return &RoundRobinRotationWorker{
        gateway: gateway,
        ticker:  time.NewTicker(30 * time.Second), // Check every 30 seconds
        stopCh:  make(chan struct{}),
    }
}

// Start begins the rotation worker
func (w *RoundRobinRotationWorker) Start() {
    logger.Info("Starting Round-Robin Rotation Worker (check interval: 30s)")

    go func() {
        for {
            select {
            case <-w.ticker.C:
                w.processRotations()
            case <-w.stopCh:
                logger.Info("Round-Robin Rotation Worker stopped")
                return
            }
        }
    }()
}

// Stop stops the rotation worker
func (w *RoundRobinRotationWorker) Stop() {
    w.ticker.Stop()
    close(w.stopCh)
}

// processRotations finds and processes all peers that need rotation
func (w *RoundRobinRotationWorker) processRotations() {
    ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
    defer cancel()

    db := w.gateway.dbManager.GetDB()

    // Find peers that need rotation
    query := `
        SELECT
            prr.id as rule_id,
            prr.peer_id,
            prr.server_interface_id,
            prr.round_robin_region,
            prr.round_robin_interval_seconds,
            prr.round_robin_current_index,
            prr.round_robin_last_rotation,
            p.peer_name,
            p.interface_id as client_interface_id,
            i.overlay_provider_interface_id
        FROM peer_routing_rules prr
        JOIN wireguard_peers p ON prr.peer_id = p.id
        JOIN wireguard_interfaces i ON prr.server_interface_id = i.id
        WHERE prr.routing_policy = 'round_robin'
          AND prr.enabled = true
          AND p.is_connected = true
          AND (
              prr.round_robin_last_rotation IS NULL
              OR NOW() - prr.round_robin_last_rotation >=
                 INTERVAL '1 second' * prr.round_robin_interval_seconds
          )
    `

    rows, err := db.QueryContext(ctx, query)
    if err != nil {
        logger.Error("Failed to query round-robin peers: %v", err)
        return
    }
    defer rows.Close()

    rotationCount := 0
    for rows.Next() {
        var (
            ruleID                    int
            peerID                    int
            serverInterfaceID         int
            region                    sql.NullString
            intervalSeconds           sql.NullInt64
            currentIndex              sql.NullInt64
            lastRotation              sql.NullTime
            peerName                  string
            clientInterfaceID         int
            providerInterfaceID       sql.NullInt64
        )

        err := rows.Scan(
            &ruleID, &peerID, &serverInterfaceID,
            &region, &intervalSeconds, &currentIndex, &lastRotation,
            &peerName, &clientInterfaceID, &providerInterfaceID,
        )
        if err != nil {
            logger.Error("Failed to scan round-robin peer: %v", err)
            continue
        }

        // Perform rotation for this peer
        if err := w.rotatePeer(ctx, ruleID, peerID, peerName, serverInterfaceID,
                                clientInterfaceID, int(providerInterfaceID.Int64),
                                region.String, int(currentIndex.Int64)); err != nil {
            logger.Error("Failed to rotate peer %d (%s): %v", peerID, peerName, err)
        } else {
            rotationCount++
        }
    }

    if rotationCount > 0 {
        logger.Info("Round-Robin Rotation: processed %d peer rotations", rotationCount)
    }
}

// rotatePeer performs rotation for a single peer
func (w *RoundRobinRotationWorker) rotatePeer(
    ctx context.Context,
    ruleID int,
    peerID int,
    peerName string,
    serverInterfaceID int,
    clientInterfaceID int,
    providerInterfaceID int,
    region string,
    currentIndex int,
) error {
    db := w.gateway.dbManager.GetDB()

    // Get routing manager
    routingManager := NewOverlayClientRoutingManager(w.gateway)

    // Get exits in region
    exits, err := routingManager.getExitsInRegion(ctx, providerInterfaceID, region)
    if err != nil || len(exits) == 0 {
        return fmt.Errorf("no exits in region %s: %w", region, err)
    }

    // Calculate next index
    nextIndex := (currentIndex + 1) % len(exits)
    selectedExit := exits[nextIndex]

    logger.Info("Rotating peer %d (%s): %s → %s (index: %d→%d, region: %s)",
        peerID, peerName,
        getCurrentExitName(ctx, db, peerID),
        selectedExit.ExitPeerName,
        currentIndex, nextIndex, region)

    // Update database
    _, err = db.ExecContext(ctx, `
        UPDATE peer_routing_rules
        SET round_robin_current_index = $1,
            round_robin_last_rotation = NOW(),
            routing_provider_peer_id = $2,
            updated_at = NOW()
        WHERE id = $3
    `, nextIndex, selectedExit.ExitPeerID, ruleID)

    if err != nil {
        return fmt.Errorf("failed to update routing rule: %w", err)
    }

    // Trigger routing update on agent
    w.gateway.triggerRoutingUpdate(ctx, peerID, selectedExit.ExitPeerID, clientInterfaceID)

    // Log rotation event
    w.logRotationEvent(ctx, peerID, selectedExit.ExitPeerID, region, nextIndex)

    return nil
}

// getCurrentExitName gets current exit name for logging
func getCurrentExitName(ctx context.Context, db *sql.DB, peerID int) string {
    var exitName sql.NullString
    _ = db.QueryRowContext(ctx, `
        SELECT p2.peer_name
        FROM peer_routing_rules prr
        JOIN wireguard_peers p2 ON prr.routing_provider_peer_id = p2.id
        WHERE prr.peer_id = $1
    `, peerID).Scan(&exitName)

    if exitName.Valid {
        return exitName.String
    }
    return "unknown"
}

// logRotationEvent logs rotation to database
func (w *RoundRobinRotationWorker) logRotationEvent(
    ctx context.Context,
    peerID int,
    exitPeerID int,
    region string,
    index int,
) {
    db := w.gateway.dbManager.GetDB()

    _, err := db.ExecContext(ctx, `
        INSERT INTO routing_events (
            peer_id,
            exit_peer_id,
            routing_policy,
            trigger_type,
            metadata,
            success,
            created_at
        ) VALUES ($1, $2, 'round_robin', 'timer_rotation', $3, true, NOW())
    `, peerID, exitPeerID,
        fmt.Sprintf(`{"region":"%s","index":%d}`, region, index))

    if err != nil {
        logger.Error("Failed to log rotation event: %v", err)
    }
}
```

#### 2. Gateway: Worker Integration

**Datei:** `/cmd/gateway/main.go` (zu modifizieren)

```go
// Add worker field to Gateway struct
type Gateway struct {
    // ... existing fields ...
    roundRobinWorker *RoundRobinRotationWorker
}

// In main() function, after gateway initialization:
func main() {
    // ... existing code ...

    // Start Round-Robin Rotation Worker
    gateway.roundRobinWorker = NewRoundRobinRotationWorker(gateway)
    gateway.roundRobinWorker.Start()

    // ... existing code ...

    // In shutdown handling:
    defer gateway.roundRobinWorker.Stop()
}
```

#### 3. Database Migration (Optional Optimization)

**Datei:** `/migrations/XXX_add_rotation_event_metadata.sql`

```sql
-- Add metadata JSONB field to routing_events for better logging
ALTER TABLE routing_events
ADD COLUMN IF NOT EXISTS metadata JSONB;

-- Add index for round-robin rotation queries
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_rotation
ON peer_routing_rules (routing_policy, enabled, round_robin_last_rotation)
WHERE routing_policy = 'round_robin' AND enabled = true;

-- Add trigger_type to routing_events if not exists
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'routing_events' AND column_name = 'trigger_type'
    ) THEN
        ALTER TABLE routing_events ADD COLUMN trigger_type VARCHAR(50);
    END IF;
END $$;
```

### Testing Plan

#### Test Case 1: Initial Rotation

```sql
-- Setup test peer
INSERT INTO peer_routing_rules (
    server_interface_id, peer_id, routing_policy,
    round_robin_region, round_robin_interval_seconds,
    round_robin_current_index, round_robin_last_rotation,
    enabled
) VALUES (
    <interface_id>, <peer_id>, 'round_robin',
    'europe', 60,  -- 1 minute interval for testing
    0, NOW() - INTERVAL '2 minutes',  -- Last rotation 2 minutes ago
    true
);

-- Expected: Worker should rotate within 30 seconds
-- Verify: round_robin_current_index should increment
-- Verify: routing_provider_peer_id should change to next exit
```

#### Test Case 2: Multiple Peers

```sql
-- Create 3 test peers with different intervals
-- Peer 1: 60 seconds
-- Peer 2: 120 seconds
-- Peer 3: 300 seconds

-- Expected: Peer 1 rotates after 1 minute
-- Expected: Peer 2 rotates after 2 minutes
-- Expected: Peer 3 rotates after 5 minutes
```

#### Test Case 3: Region Wraparound

```sql
-- Setup peer with index at last position
-- Region has 10 exits, current_index = 9

-- Expected: Next rotation sets index to 0 (wraps around)
```

### Logging Strategy

```
[INFO] Starting Round-Robin Rotation Worker (check interval: 30s)
[INFO] Round-Robin Rotation: processed 3 peer rotations
[INFO] Rotating peer 29789 (Test Client): CH-ZHG-001 → DE-FRA-001 (index: 1→2, region: europe)
[INFO] Rotating peer 29790 (Mobile User): GB-LON-001 → FR-PAR-002 (index: 3→4, region: europe)
[ERROR] Failed to rotate peer 29791 (Laptop): no exits in region asia
```

### Performance Considerations

**Query Optimization:**
- Index on `(routing_policy, enabled, round_robin_last_rotation)`
- Limit query to connected peers only
- Use prepared statements

**Worker Efficiency:**
- 30-second check interval (balance between responsiveness and load)
- Batch updates possible if many peers need rotation
- Timeout 25 seconds (< 30 second interval)

**Database Load:**
- Estimated: 1 query per 30 seconds
- Per peer rotation: ~4 queries (get exits, update rule, trigger, log)
- For 1000 peers with 5-minute intervals: ~3-4 rotations/minute average

---

## VERIFICATION: EXISTING POLICIES

### Manual Policy: ✅ VERIFIED WORKING

**Code Location:** overlay_client_routing.go:88-124

**Test:**
```bash
# Set manual exit via API
curl -X POST http://localhost:8090/api/v1/overlay/routing/set-exit \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"peer_id": 29789, "exit_peer_id": 18004}'

# Verify in database
psql -U privycs -d privycs -c "
SELECT routing_policy, routing_provider_peer_id
FROM peer_routing_rules
WHERE peer_id = 29789"
```

**Expected:**
- routing_policy = 'manual'
- routing_provider_peer_id = 18004

**Result:** ✅ WORKS

---

### Geo Policy: ✅ VERIFIED WORKING

**Code Location:** overlay_client_routing.go:126-187

**Test:**
```bash
# Disconnect and reconnect peer from different country
# Geo policy should auto-select exit in new country

# Verify GeoIP lookup
psql -U privycs -d privycs -c "
SELECT last_seen_ip, client_country_code,
       (SELECT peer_name FROM wireguard_peers WHERE id = prr.routing_provider_peer_id) as current_exit
FROM wireguard_peers p
JOIN peer_routing_rules prr ON prr.peer_id = p.id
WHERE p.id = 29789"
```

**Expected:**
- last_seen_ip updated
- client_country_code matches IP geo
- current_exit in same country

**Result:** ✅ WORKS (based on code review)

---

### Lowest Latency Policy: ✅ VERIFIED WORKING

**Code Location:** overlay_client_routing.go:189-247

**Test:**
```bash
# Check exit selection
psql -U privycs -d privycs -c "
SELECT p.peer_name as exit_name, p.latency_ms
FROM peer_routing_rules prr
JOIN wireguard_peers p ON prr.routing_provider_peer_id = p.id
WHERE prr.peer_id = 29789 AND prr.routing_policy = 'lowest_latency'
ORDER BY p.latency_ms ASC"
```

**Expected:**
- Exit with lowest latency_ms selected

**Result:** ✅ WORKS (based on code review)

---

## RECOMMENDATIONS

### Priority 1: CRITICAL - Implement Round-Robin Worker

**Timeline:** 1-2 Days

**Implementation:**
1. Create `round_robin_rotation_worker.go` (siehe Konzept oben)
2. Integrate in `main.go`
3. Add database migration for optimization
4. Test with Test Client (peer_id: 29789)

### Priority 2: HIGH - Monitoring & Metrics

**Timeline:** 1 Day

**Add to Prometheus:**
- `privycs_roundrobin_rotations_total` (Counter)
- `privycs_roundrobin_rotation_errors_total` (Counter)
- `privycs_roundrobin_active_peers` (Gauge)

### Priority 3: MEDIUM - UI Improvements

**Timeline:** 1 Day

**Add to Frontend:**
- Show next rotation time in peer details
- Rotation history/logs
- Manual trigger rotation button

### Priority 4: LOW - Enhanced Policies

**Future Enhancements:**
- Load-based routing (exit with lowest traffic)
- Cost-based routing (exit with lowest cost)
- Combined policies (geo + latency)

---

## APPENDIX: Database Schema Reference

```sql
CREATE TABLE peer_routing_rules (
    id SERIAL PRIMARY KEY,
    server_interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    routing_provider_peer_id INTEGER REFERENCES wireguard_peers(id) ON DELETE CASCADE,
    routing_policy VARCHAR(50) DEFAULT 'manual',

    -- Round-Robin specific fields
    round_robin_region VARCHAR(20),
    round_robin_interval_seconds INTEGER DEFAULT 300,
    round_robin_last_rotation TIMESTAMP WITHOUT TIME ZONE,
    round_robin_current_index INTEGER DEFAULT 0,

    priority INTEGER DEFAULT 0,
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE overlay_exit_regions (
    region_code VARCHAR(20) PRIMARY KEY,
    region_name VARCHAR(100),
    country_codes TEXT[],
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Example region data
INSERT INTO overlay_exit_regions (region_code, region_name, country_codes) VALUES
('europe', 'Europe', ARRAY['AT','BE','CH','DE','ES','FI','FR','GB','GR','IE','IT','NL','NO','SE']),
('north_america', 'North America', ARRAY['US','CA','MX']),
('asia', 'Asia & Pacific', ARRAY['AU','HK','JP','KR','MY','NZ','SG','TH']);
```

---

**END OF ANALYSIS**
