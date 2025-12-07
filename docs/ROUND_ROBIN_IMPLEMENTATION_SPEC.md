# Round-Robin Rotation Implementation Specification

**Datum:** 07. Dezember 2025
**Status:** IMPLEMENTATION READY

---

## VERBINDLICHE ARCHITEKTUR-REGELN

### 1. Gateway Responsibilities
- ✅ Background Worker (Ticker alle 30 Sekunden)
- ✅ Query DB: Find peers needing rotation
- ✅ Send WebSocket Command: `rotate_round_robin_exit`
- ✅ Wait for Agent confirmation
- ✅ **ONLY** after confirmation: Update DB

### 2. Agent Responsibilities
- ✅ Receive WebSocket Command
- ✅ Execute system commands with `sudo`
- ✅ Update routing rules (ip rule, iptables)
- ✅ Send confirmation (CommandResult)
- ✅ Include new exit info in response

### 3. Database Updates
- ❌ Gateway does NOT update DB before Agent confirmation
- ✅ Gateway updates DB ONLY after successful Agent response
- ✅ On failure: Log error, keep old routing state

---

## IMPLEMENTATION FLOW

```
┌─────────────────────────────────────────────────────────────────┐
│ Gateway: Round-Robin Rotation Worker (Ticker: 30s)            │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Step 1: Query Database                                         │
│                                                                 │
│ SELECT prr.id, prr.peer_id, prr.round_robin_region, ...       │
│ FROM peer_routing_rules prr                                    │
│ WHERE prr.routing_policy = 'round_robin'                       │
│   AND prr.enabled = true                                       │
│   AND p.is_connected = true                                    │
│   AND (NOW() - last_rotation >= interval)                      │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Step 2: Calculate Next Exit                                    │
│                                                                 │
│ - Get exits in region (europe, asia, etc.)                     │
│ - Calculate next index: (current_index + 1) % len(exits)      │
│ - Select exit: exits[next_index]                              │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Step 3: Send WebSocket Command to Agent                        │
│                                                                 │
│ Command: "rotate_round_robin_exit"                            │
│ Args:                                                          │
│   - peer_id: 29789                                            │
│   - new_exit_peer_id: 18005                                   │
│   - new_exit_namespace: "ns-DE-FRA-001"                       │
│   - region: "europe"                                          │
│   - next_index: 2                                             │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Agent: Receive & Execute                                       │
│                                                                 │
│ 1. sudo ip rule del from <client_ip> (old rule)               │
│ 2. sudo ip rule add from <client_ip> table <new_table>        │
│ 3. sudo ip route replace default via <new_gateway>            │
│ 4. sudo iptables -t mangle -D PREROUTING -s <client> ...      │
│ 5. sudo iptables -t mangle -A PREROUTING -s <client> ...      │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Agent: Send Confirmation                                        │
│                                                                 │
│ CommandResult {                                                │
│   Success: true,                                               │
│   Result: {                                                    │
│     peer_id: 29789,                                           │
│     old_exit_peer_id: 18004,                                  │
│     new_exit_peer_id: 18005,                                  │
│     new_exit_namespace: "ns-DE-FRA-001",                      │
│     execution_time_ms: 45                                     │
│   }                                                            │
│ }                                                              │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Gateway: Update Database (ONLY after confirmation!)            │
│                                                                 │
│ UPDATE peer_routing_rules                                      │
│ SET round_robin_current_index = 2,                            │
│     round_robin_last_rotation = NOW(),                        │
│     routing_provider_peer_id = 18005,                         │
│     updated_at = NOW()                                         │
│ WHERE id = <rule_id>                                          │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ▼
┌─────────────────────────────────────────────────────────────────┐
│ Gateway: Log Rotation Event                                    │
│                                                                 │
│ INSERT INTO routing_events (                                   │
│   peer_id, exit_peer_id, routing_policy,                      │
│   trigger_type, success, created_at                            │
│ ) VALUES (29789, 18005, 'round_robin',                        │
│           'timer_rotation', true, NOW())                       │
└─────────────────────────────────────────────────────────────────┘
```

---

## FILE 1: Gateway Worker

**Datei:** `/cmd/gateway/round_robin_rotation_worker.go`

```go
package main

import (
	"context"
	"database/sql"
	"fmt"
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
	logger.Info("[ROUND-ROBIN] Starting Rotation Worker (check interval: 30s)")

	go func() {
		for {
			select {
			case <-w.ticker.C:
				w.processRotations()
			case <-w.stopCh:
				logger.Info("[ROUND-ROBIN] Rotation Worker stopped")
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

// PeerRotationInfo contains info for a peer that needs rotation
type PeerRotationInfo struct {
	RuleID              int
	PeerID              int
	PeerName            string
	AgentID             string
	ClientInterfaceID   int
	ClientInterfaceName string
	ClientAllowedIP     string
	ServerInterfaceID   int
	ProviderInterfaceID int
	Region              string
	IntervalSeconds     int
	CurrentIndex        int
	CurrentExitPeerID   int
	CurrentExitName     string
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
			p.peer_name,
			i_client.agent_id,
			p.interface_id as client_interface_id,
			i_client.interface_name as client_interface_name,
			p.allowed_ips as client_allowed_ip,
			prr.server_interface_id,
			i_server.overlay_provider_interface_id,
			prr.round_robin_region,
			prr.round_robin_interval_seconds,
			prr.round_robin_current_index,
			COALESCE(prr.routing_provider_peer_id, 0) as current_exit_peer_id,
			COALESCE(p_exit.peer_name, 'none') as current_exit_name
		FROM peer_routing_rules prr
		JOIN wireguard_peers p ON prr.peer_id = p.id
		JOIN wireguard_interfaces i_client ON p.interface_id = i_client.id
		JOIN wireguard_interfaces i_server ON prr.server_interface_id = i_server.id
		LEFT JOIN wireguard_peers p_exit ON prr.routing_provider_peer_id = p_exit.id
		WHERE prr.routing_policy = 'round_robin'
		  AND prr.enabled = true
		  AND p.is_connected = true
		  AND (
		      prr.round_robin_last_rotation IS NULL
		      OR NOW() - prr.round_robin_last_rotation >=
		         INTERVAL '1 second' * prr.round_robin_interval_seconds
		  )
		ORDER BY prr.round_robin_last_rotation ASC NULLS FIRST
		LIMIT 10
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("[ROUND-ROBIN] Failed to query peers needing rotation: %v", err)
		return
	}
	defer rows.Close()

	var peers []PeerRotationInfo
	for rows.Next() {
		var peer PeerRotationInfo
		err := rows.Scan(
			&peer.RuleID, &peer.PeerID, &peer.PeerName, &peer.AgentID,
			&peer.ClientInterfaceID, &peer.ClientInterfaceName, &peer.ClientAllowedIP,
			&peer.ServerInterfaceID, &peer.ProviderInterfaceID,
			&peer.Region, &peer.IntervalSeconds, &peer.CurrentIndex,
			&peer.CurrentExitPeerID, &peer.CurrentExitName,
		)
		if err != nil {
			logger.Error("[ROUND-ROBIN] Failed to scan peer info: %v", err)
			continue
		}
		peers = append(peers, peer)
	}

	if len(peers) == 0 {
		return // No rotations needed
	}

	logger.Info("[ROUND-ROBIN] Found %d peer(s) needing rotation", len(peers))

	// Process each peer
	for _, peer := range peers {
		if err := w.rotatePeer(ctx, &peer); err != nil {
			logger.Error("[ROUND-ROBIN] Failed to rotate peer %d (%s): %v",
				peer.PeerID, peer.PeerName, err)
		}
	}
}

// rotatePeer performs rotation for a single peer
func (w *RoundRobinRotationWorker) rotatePeer(ctx context.Context, peer *PeerRotationInfo) error {
	db := w.gateway.dbManager.GetDB()

	// Step 1: Get exits in region
	routingManager := NewOverlayClientRoutingManager(w.gateway)
	exits, err := routingManager.getExitsInRegion(ctx, peer.ProviderInterfaceID, peer.Region)
	if err != nil || len(exits) == 0 {
		return fmt.Errorf("no exits in region %s: %w", peer.Region, err)
	}

	// Step 2: Calculate next index
	nextIndex := (peer.CurrentIndex + 1) % len(exits)
	newExit := exits[nextIndex]

	logger.Info("[ROUND-ROBIN] Rotating peer %d (%s): %s → %s (index: %d→%d, region: %s)",
		peer.PeerID, peer.PeerName,
		peer.CurrentExitName, newExit.ExitPeerName,
		peer.CurrentIndex, nextIndex, peer.Region)

	// Step 3: Get agent connection
	agent := w.gateway.GetAgentByID(peer.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", peer.AgentID)
	}

	// Step 4: Get new exit namespace
	var exitNamespace string
	err = db.QueryRowContext(ctx, `
		SELECT 'ns-' || peer_name FROM wireguard_peers WHERE id = $1
	`, newExit.ExitPeerID).Scan(&exitNamespace)
	if err != nil {
		return fmt.Errorf("failed to get exit namespace: %w", err)
	}

	// Step 5: Send WebSocket command to Agent
	commandArgs := map[string]interface{}{
		"client_peer_id":   float64(peer.PeerID),
		"old_exit_peer_id": float64(peer.CurrentExitPeerID),
		"exit_peer_id":     float64(newExit.ExitPeerID),
		"exit_namespace":   exitNamespace,
		"client_interface": peer.ClientInterfaceName,
		"client_allowed_ip": extractFirstIP(peer.ClientAllowedIP),
		"region":           peer.Region,
		"next_index":       float64(nextIndex),
	}

	logger.Debug("[ROUND-ROBIN] Sending rotate command to agent %s: %+v", peer.AgentID, commandArgs)

	result, err := w.gateway.SendCommandToAgent(peer.AgentID, "rotate_round_robin_exit", commandArgs, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to send rotate command to agent: %w", err)
	}

	if !result.Success {
		return fmt.Errorf("agent rotation failed: %s", result.Error)
	}

	logger.Info("[ROUND-ROBIN] Agent confirmed rotation for peer %d (%s): %s → %s",
		peer.PeerID, peer.PeerName, peer.CurrentExitName, newExit.ExitPeerName)

	// Step 6: ONLY NOW update database (after Agent confirmation)
	_, err = db.ExecContext(ctx, `
		UPDATE peer_routing_rules
		SET round_robin_current_index = $1,
		    round_robin_last_rotation = NOW(),
		    routing_provider_peer_id = $2,
		    updated_at = NOW()
		WHERE id = $3
	`, nextIndex, newExit.ExitPeerID, peer.RuleID)

	if err != nil {
		// Log error but rotation was successful on agent side
		logger.Error("[ROUND-ROBIN] Failed to update database after successful rotation: %v", err)
		return fmt.Errorf("rotation succeeded on agent but DB update failed: %w", err)
	}

	// Step 7: Log rotation event
	w.logRotationEvent(ctx, peer.PeerID, newExit.ExitPeerID, peer.Region, nextIndex)

	logger.Info("[ROUND-ROBIN] ✅ Successfully rotated peer %d (%s) to %s (index: %d)",
		peer.PeerID, peer.PeerName, newExit.ExitPeerName, nextIndex)

	return nil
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

	metadata := fmt.Sprintf(`{"region":"%s","index":%d}`, region, index)

	_, err := db.ExecContext(ctx, `
		INSERT INTO routing_events (
			peer_id,
			exit_peer_id,
			routing_policy,
			trigger_type,
			metadata,
			success,
			created_at
		) VALUES ($1, $2, 'round_robin', 'timer_rotation', $3::jsonb, true, NOW())
	`, peerID, exitPeerID, metadata)

	if err != nil {
		logger.Error("[ROUND-ROBIN] Failed to log rotation event: %v", err)
	}
}

// extractFirstIP extracts first IP from allowed_ips string
func extractFirstIP(allowedIPs string) string {
	if allowedIPs == "" {
		return ""
	}
	// Format can be: "10.100.113.2/32" or "10.100.113.2/32,fd00::2/128"
	parts := strings.Split(allowedIPs, ",")
	if len(parts) > 0 {
		ip := strings.TrimSpace(parts[0])
		// Remove CIDR suffix
		if idx := strings.Index(ip, "/"); idx != -1 {
			return ip[:idx]
		}
		return ip
	}
	return ""
}
```

---

## FILE 2: Agent Command Handler

**Datei:** `/cmd/agent/websocket_agent_round_robin.go`

```go
package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// ROUND-ROBIN ROTATION COMMAND
// ============================================================================
//
// This command handles automatic rotation of exits for round-robin routing policy.
// Called by Gateway's RoundRobinRotationWorker every N seconds.
//
// Flow:
//   1. Gateway detects rotation needed (interval expired)
//   2. Gateway sends rotate_round_robin_exit command
//   3. Agent updates routing rules (this file)
//   4. Agent sends confirmation
//   5. Gateway updates DB (ONLY after confirmation)

// rotateRoundRobinExitCommand rotates a client to a new VPN exit
func (w *WebSocketAgent) rotateRoundRobinExitCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientPeerID, _ := args["client_peer_id"].(float64)
	oldExitPeerID, _ := args["old_exit_peer_id"].(float64)
	newExitPeerID, _ := args["exit_peer_id"].(float64)
	newExitNamespace, _ := args["exit_namespace"].(string)
	clientInterface, _ := args["client_interface"].(string)
	clientAllowedIP, _ := args["client_allowed_ip"].(string)
	region, _ := args["region"].(string)
	nextIndex, _ := args["next_index"].(float64)

	if clientPeerID == 0 || newExitPeerID == 0 || newExitNamespace == "" {
		return &CommandResult{
			Success: false,
			Error:   "client_peer_id, exit_peer_id, and exit_namespace required",
		}
	}

	clientPeerIDInt := int(clientPeerID)
	oldExitPeerIDInt := int(oldExitPeerID)
	newExitPeerIDInt := int(newExitPeerID)

	logger.Info("[ROUND-ROBIN] Rotating client peer %d: exit %d → %d (namespace: %s, region: %s, index: %.0f)",
		clientPeerIDInt, oldExitPeerIDInt, newExitPeerIDInt, newExitNamespace, region, nextIndex)

	// Step 1: Get client WireGuard IP
	var clientWGIP string
	var err error

	if clientAllowedIP != "" {
		clientWGIP = clientAllowedIP
		logger.Debug("[ROUND-ROBIN] Using provided client IP: %s", clientWGIP)
	} else {
		clientWGIP, err = w.getClientWireGuardIP(clientInterface, clientPeerIDInt)
		if err != nil {
			return &CommandResult{
				Success: false,
				Error:   fmt.Sprintf("failed to get client WG IP: %v", err),
			}
		}
		logger.Debug("[ROUND-ROBIN] Looked up client IP: %s", clientWGIP)
	}

	// Step 2: Get new veth gateway IP
	newVethGatewayIP, err := w.getVethGatewayIP(newExitPeerIDInt)
	if err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to get new veth gateway IP: %v", err),
		}
	}

	// Step 3: Update routing table
	tableNum := overlayClientTableBase + clientPeerIDInt
	if err := w.setupClientRoutingTable(tableNum, newVethGatewayIP, newExitPeerIDInt); err != nil {
		return &CommandResult{
			Success: false,
			Error:   fmt.Sprintf("failed to update routing table: %v", err),
		}
	}

	// Step 4: Update iptables mangle rules (mark packets for new table)
	mark := fmt.Sprintf("0x%x", tableNum)

	// Remove old mangle rule
	delMarkCmd := exec.Command("sudo", "iptables", "-t", "mangle", "-D", "PREROUTING",
		"-s", clientWGIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
	_ = delMarkCmd.Run() // Ignore errors - might not exist

	// Add new mangle rule
	addMarkCmd := exec.Command("sudo", "iptables", "-t", "mangle", "-A", "PREROUTING",
		"-s", clientWGIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
	if output, err := addMarkCmd.CombinedOutput(); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to add mangle mark rule: %v (%s)", err, string(output))
	}

	// Step 5: Ensure NAT MASQUERADE in new exit namespace
	if err := w.ensureNATMasquerade(newExitPeerIDInt, newExitNamespace); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to setup NAT MASQUERADE in new namespace: %v", err)
		// Non-fatal - might already exist
	}

	// Step 6: Add return route in new namespace for client subnet
	clientSubnet := w.getClientSubnet(clientWGIP)
	if err := w.ensureNamespaceReturnRoute(newExitNamespace, clientSubnet, newVethGatewayIP); err != nil {
		logger.Warning("[ROUND-ROBIN] Failed to setup namespace return route: %v", err)
		// Non-fatal
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("[ROUND-ROBIN] ✅ Rotation completed for client %d in %dms: routing via %s (table %d)",
		clientPeerIDInt, executionTime, newExitNamespace, tableNum)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"client_peer_id":    clientPeerIDInt,
			"old_exit_peer_id":  oldExitPeerIDInt,
			"new_exit_peer_id":  newExitPeerIDInt,
			"exit_namespace":    newExitNamespace,
			"client_wg_ip":      clientWGIP,
			"routing_table":     tableNum,
			"veth_gateway":      newVethGatewayIP,
			"region":            region,
			"next_index":        int(nextIndex),
			"execution_time_ms": executionTime,
		},
	}
}
```

---

## FILE 3: Agent Command Registration

**Datei:** `/cmd/agent/websocket_agent_commands.go` (zu modifizieren)

```go
// In registerCommandHandlers() function, add:

func (w *WebSocketAgent) registerCommandHandlers() {
	// ... existing commands ...

	// Round-Robin Rotation
	w.commandHandlers["rotate_round_robin_exit"] = w.rotateRoundRobinExitCommand
}
```

---

## FILE 4: Gateway Integration

**Datei:** `/cmd/gateway/gateway.go` (zu modifizieren)

```go
// Add field to Gateway struct:
type Gateway struct {
	// ... existing fields ...
	roundRobinWorker *RoundRobinRotationWorker
}

// In main() or Start() function:
func (g *Gateway) Start() error {
	// ... existing code ...

	// Start Round-Robin Rotation Worker
	g.roundRobinWorker = NewRoundRobinRotationWorker(g)
	g.roundRobinWorker.Start()

	logger.Info("Round-Robin Rotation Worker started")

	// ... existing code ...
}

// In shutdown/Stop() function:
func (g *Gateway) Stop() {
	// ... existing code ...

	if g.roundRobinWorker != nil {
		g.roundRobinWorker.Stop()
	}

	// ... existing code ...
}
```

---

## TESTING PROCEDURE

### Step 1: Build & Deploy

```bash
# Build Gateway & Agent (using make)
make gateway agent

# Restart system
./privycs-stop.sh && ./privycs-start.sh
```

### Step 2: Verify Test Client Config

```sql
SELECT id, peer_id, routing_policy, round_robin_region,
       round_robin_interval_seconds, round_robin_current_index,
       round_robin_last_rotation, routing_provider_peer_id
FROM peer_routing_rules
WHERE peer_id = 29789;
```

**Expected:**
```
routing_policy: round_robin
round_robin_region: europe
round_robin_interval_seconds: 300
```

### Step 3: Force Rotation (for testing)

```sql
-- Set last rotation to 6 minutes ago to trigger immediate rotation
UPDATE peer_routing_rules
SET round_robin_last_rotation = NOW() - INTERVAL '6 minutes'
WHERE peer_id = 29789;
```

### Step 4: Monitor Logs

```bash
# Gateway logs
tail -f logs/gateway.log | grep -i round-robin

# Agent logs
tail -f logs/agent.log | grep -i round-robin
```

**Expected Gateway Logs:**
```
[ROUND-ROBIN] Starting Rotation Worker (check interval: 30s)
[ROUND-ROBIN] Found 1 peer(s) needing rotation
[ROUND-ROBIN] Rotating peer 29789 (Test Client): CH-ZHG-001 → DE-FRA-001 (index: 1→2, region: europe)
[ROUND-ROBIN] Sending rotate command to agent agent-privycs-dev
[ROUND-ROBIN] Agent confirmed rotation for peer 29789 (Test Client): CH-ZHG-001 → DE-FRA-001
[ROUND-ROBIN] ✅ Successfully rotated peer 29789 (Test Client) to DE-FRA-001 (index: 2)
```

**Expected Agent Logs:**
```
[ROUND-ROBIN] Rotating client peer 29789: exit 18004 → 18005 (namespace: ns-DE-FRA-001, region: europe, index: 2)
[ROUND-ROBIN] Using provided client IP: 10.100.113.2
[ROUND-ROBIN] ✅ Rotation completed for client 29789 in 45ms: routing via ns-DE-FRA-001 (table 29889)
```

### Step 5: Verify Database Updates

```sql
-- Check updated routing rule
SELECT round_robin_current_index, round_robin_last_rotation,
       routing_provider_peer_id,
       (SELECT peer_name FROM wireguard_peers WHERE id = routing_provider_peer_id) as exit_name
FROM peer_routing_rules
WHERE peer_id = 29789;

-- Check rotation event log
SELECT peer_id, exit_peer_id, routing_policy, trigger_type, metadata, created_at
FROM routing_events
WHERE peer_id = 29789
ORDER BY created_at DESC
LIMIT 1;
```

### Step 6: Verify Actual Routing

```bash
# On agent system - check routing table
sudo ip route show table 29889

# Should show new gateway IP for new exit namespace
# Expected: default via 10.200.X.2 dev v0-18005 (new exit peer ID)
```

---

## ERROR HANDLING

### Scenario 1: Agent Not Connected

**Gateway Behavior:**
```go
agent := w.gateway.GetAgentByID(peer.AgentID)
if agent == nil {
    return fmt.Errorf("agent %s not connected", peer.AgentID)
}
```

**Result:**
- ❌ Rotation skipped
- ✅ DB unchanged (keeps old exit)
- ✅ Retry on next tick (30s)

### Scenario 2: Agent Command Fails

**Gateway Behavior:**
```go
if !result.Success {
    return fmt.Errorf("agent rotation failed: %s", result.Error)
}
```

**Result:**
- ❌ Rotation failed
- ✅ DB unchanged
- ✅ Error logged
- ✅ Retry on next tick

### Scenario 3: DB Update Fails (After Agent Success)

**Gateway Behavior:**
```go
if err != nil {
    logger.Error("Failed to update database after successful rotation: %v", err)
    return fmt.Errorf("rotation succeeded on agent but DB update failed: %w", err)
}
```

**Result:**
- ✅ Routing works (Agent updated)
- ❌ DB out of sync
- ⚠️ **CRITICAL LOG** for manual intervention
- ✅ Next rotation will resync

---

## PERFORMANCE METRICS

### Expected Load

**Per 30-second tick:**
- 1 SQL query to find peers needing rotation
- 0-10 rotations processed (LIMIT 10 per tick)
- Per rotation: ~5 WebSocket messages round-trip

**For 1000 peers with 5-minute intervals:**
- Average rotations per minute: ~3.3
- DB queries per minute: 2 (ticker)
- Negligible load

### Monitoring

**Add Prometheus metrics:**
```go
// In round_robin_rotation_worker.go
var (
    roundRobinRotationsTotal = prometheus.NewCounter(...)
    roundRobinRotationErrors = prometheus.NewCounter(...)
    roundRobinActivePeers    = prometheus.NewGauge(...)
)
```

---

**END OF SPECIFICATION**
