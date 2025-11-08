# WIREGUARD PEER MANAGEMENT - EDGE CASE ANALYSIS

**Date:** 2025-11-08
**Version:** 1.0
**Status:** COMPREHENSIVE SECURITY ANALYSIS

---

## EXECUTIVE SUMMARY

This document provides a comprehensive analysis of edge cases in the WireGuard peer management system, identifying scenarios where database state and configuration file state can diverge, leading to orphaned entries, zombie peers, or operational failures.

**Critical Findings:**
- 18 identified edge cases across peer creation, deletion, and synchronization
- Multiple race conditions in concurrent operations
- Gaps in error recovery mechanisms
- Missing idempotency guarantees

---

## TABLE OF CONTENTS

1. [System Architecture Overview](#system-architecture-overview)
2. [Edge Cases: Config File NOT Updated](#edge-cases-config-file-not-updated)
3. [Edge Cases: Orphaned Database Entries](#edge-cases-orphaned-database-entries)
4. [Edge Cases: Config File Updated Without Database](#edge-cases-config-file-updated-without-database)
5. [Workflow Stability Assessment](#workflow-stability-assessment)
6. [Recommendations](#recommendations)

---

## SYSTEM ARCHITECTURE OVERVIEW

### Components

```
┌─────────────┐         WebSocket          ┌──────────────┐
│   Gateway   │◄────────peer.add───────────►│    Agent     │
│  (Database) │         RequestID           │ (/etc/wire   │
│             │◄──────command_response──────┤  guard/*.    │
│             │                              │  conf)       │
└─────────────┘                              └──────────────┘
       │                                              │
       │ Optimistic update:                          │
       │ in_config_file=true                         │
       │                                              │
       ▼                                              ▼
  PostgreSQL                                  WireGuard Config
  wireguard_peers                             /etc/wireguard/wgX.conf
  - in_config_file flag                       - [Peer] sections
```

### Key Workflows

#### Peer Creation Flow (interfaces_peers_api.go:64-148)
1. **Gateway API** receives peer creation request
2. **Database insert** creates peer with `in_config_file = false`
3. **WebSocket command** sent to agent with peer.add
4. **Optimistic update** sets `in_config_file = true` (LINE 142)
5. **Agent** appends [Peer] section to config file
6. **Agent** runs `wg syncconf` to apply without restart
7. **Agent** sends success/failure response
8. **WireGuard Sync** periodically confirms peer in config file

#### Peer Deletion Flow (peers_api.go:306-406)
1. **Gateway API** receives peer deletion request
2. **Database deletion** removes peer IMMEDIATELY (LINE 357)
3. **WebSocket command** sent to agent with remove_wireguard_peer
4. **Agent** removes [Peer] from config file
5. **Agent** runs `wg set INTERFACE peer PUBKEY remove`
6. **Rollback** on failure restores original config
7. **Agent** sends success/failure response
8. **Gateway** logs success (no DB update needed, already deleted)

#### WireGuard Sync Flow (websocket_wireguard_sync.go:11-159)
1. **Agent** periodically reads WireGuard interfaces
2. **Agent** sends InterfaceSyncPayload via WebSocket
3. **Gateway** resets ALL peers to `in_config_file = false` (LINE 112)
4. **Gateway** upserts peers from payload with `in_config_file = true` (LINE 139)
5. **Peers NOT in payload** remain `in_config_file = false` → **ORPHANED**

---

## EDGE CASES: CONFIG FILE NOT UPDATED

### Category: Peer Creation Failures

#### EC-001: Agent Offline During Peer Creation

**Location:** `interfaces_peers_api.go:127-148`

**Scenario:**
```
1. User creates peer via API
2. Gateway inserts peer into database (id=1234, in_config_file=false)
3. Gateway sends peer.add command via WebSocket
4. Gateway optimistically sets in_config_file=true
5. ❌ Agent is offline/disconnected
6. Command never received by agent
```

**Result:**
- Database: peer exists with `in_config_file = true`
- Config file: peer does NOT exist
- User believes peer is active
- Peer appears in UI but does not function
- WireGuard sync will eventually detect and mark as `in_config_file = false` → ORPHANED

**Current Mitigation:** None - optimistic update is unconditional
**Risk Level:** HIGH
**Frequency:** Common during agent restarts or network issues

---

#### EC-002: Agent Receives Command But Fails Validation

**Location:** `websocket_agent_peer_add.go:105-127`

**Scenario:**
```
1. Gateway sends peer.add command
2. Agent receives command successfully
3. ❌ Agent validation fails:
   - Invalid interface name (security.ValidateInterface)
   - Invalid public key length (!= 44)
   - Missing wg_interface_ip
   - Empty allowed_ips
4. Agent returns CommandResult{Success: false}
```

**Result:**
- Database: peer exists with `in_config_file = true` (optimistic)
- Config file: peer does NOT exist (validation failed before write)
- Agent response indicates failure but database not updated
- Gateway logs error but does not revert `in_config_file` flag

**Current Mitigation:** None - response handler ignores validation failures
**Risk Level:** MEDIUM
**Frequency:** Rare (frontend validation prevents most cases)

---

#### EC-003: Config File Write Permission Denied

**Location:** `websocket_agent_peer_add.go:82-87`

**Scenario:**
```
1. Agent validates peer payload successfully
2. Agent reads /etc/wireguard/wgX.conf successfully
3. Agent builds peer section
4. ❌ writeConfigFile fails:
   - sudo tee /etc/wireguard/wgX.conf permission denied
   - Disk full
   - Filesystem read-only
   - SELinux/AppArmor policy denial
5. Agent returns CommandResult{Success: false, Error: "failed to write config"}
```

**Result:**
- Database: peer exists with `in_config_file = true` (optimistic)
- Config file: original content unchanged
- Agent response indicates failure but database not updated

**Current Mitigation:** Agent returns error, but gateway does not revert optimistic update
**Risk Level:** LOW
**Frequency:** Very rare (requires system misconfiguration)

---

#### EC-004: WireGuard Sync Failure After Config Write

**Location:** `websocket_agent_peer_add.go:89-95`

**Scenario:**
```
1. Agent writes peer to config file successfully
2. ❌ wg syncconf fails:
   - Invalid WireGuard config syntax
   - Interface not running
   - wg-quick strip command failure
   - Kernel module not loaded
3. Agent executes rollbackConfig to restore original
4. Agent returns CommandResult{Success: false, Error: "failed to sync config"}
```

**Result:**
- Database: peer exists with `in_config_file = true` (optimistic)
- Config file: rolled back to original (NO peer)
- Agent properly restored state but database not updated

**Current Mitigation:** Agent rollback prevents config corruption
**Risk Level:** MEDIUM
**Frequency:** Uncommon (depends on system state)

---

#### EC-005: RequestID Missing in Agent Response

**Location:** `websocket_special_handlers.go:28-34`

**Scenario:**
```
1. Gateway sends peer.add command with RequestID="peer-cmd-123"
2. Agent processes command successfully
3. ❌ Agent sends response WITHOUT RequestID field
4. Gateway logs: "WARNING: Command response from agent missing request_id"
5. Gateway handleAgentCommandResponse returns early
6. Response is lost - no tracking, no database update
```

**Result:**
- Database: peer exists with `in_config_file = true` (optimistic)
- Config file: peer exists (agent succeeded)
- Gateway never processes response
- No logging of success/failure

**Current Mitigation:** Warning logged but response is dropped
**Risk Level:** LOW
**Frequency:** Should never occur (agent implementation includes RequestID)

---

#### EC-006: Agent Response Lost Due to Full Channel

**Location:** `websocket_special_handlers.go:82-87`

**Scenario:**
```
1. Gateway sends peer.add command
2. Agent processes successfully and sends response
3. Gateway receives response via WebSocket
4. ❌ Response channel full or closed:
   - select default case triggered
   - Response dropped silently
5. Gateway logs: "WARNING: Response channel full or closed for request"
```

**Result:**
- Database: peer exists with `in_config_file = true` (optimistic)
- Config file: peer exists (agent succeeded)
- Response acknowledgment lost
- User may retry operation, creating duplicate peer

**Current Mitigation:** Warning logged but operation appears incomplete to user
**Risk Level:** MEDIUM
**Frequency:** Rare (requires channel saturation)

---

### Category: Peer Deletion Failures

#### EC-007: Agent Config File Read Failure During Deletion

**Location:** `websocket_agent_wireguard.go:236-243`

**Scenario:**
```
1. Gateway deletes peer from database IMMEDIATELY (DATABASE FIRST)
2. Gateway sends remove_wireguard_peer command to agent
3. ❌ Agent fails to read config file:
   - Permission denied (sudo cat failed)
   - File not found (interface deleted manually)
   - Disk I/O error
4. Agent returns CommandResult{Success: false, Error: "failed to read config"}
```

**Result:**
- Database: peer DELETED (already removed at step 1)
- Config file: peer STILL EXISTS (removal never attempted)
- **ZOMBIE PEER** created - exists in config but not in database
- Agent will report this peer in next WireGuard sync
- Gateway will see peer NOT in database → no action taken
- Peer continues to function but is unmanageable via UI

**Current Mitigation:** None - database deletion is irreversible
**Risk Level:** **CRITICAL**
**Frequency:** Rare but has occurred (see session history)

---

#### EC-008: Peer Not Found in Config During Deletion

**Location:** `websocket_agent_wireguard.go:245-250`

**Scenario:**
```
1. Gateway deletes peer from database
2. Gateway sends remove_wireguard_peer command
3. Agent reads config file successfully
4. ❌ removePeerFromConfig returns found=false:
   - Peer public key does not match any [Peer] section
   - Config file already manually edited
   - Peer was never added to config (orphaned)
5. Agent logs: "[WARNING] Peer XYZ not found in config file"
6. Agent continues to write config anyway (line 250-255)
7. Agent attempts wg set ... remove
```

**Result:**
- Database: peer DELETED
- Config file: unchanged (peer was not there)
- Agent logs warning but continues execution
- `wg set` command may fail if peer not in running interface

**Current Mitigation:** Agent logs warning but does not fail operation
**Risk Level:** LOW
**Frequency:** Expected for ORPHANED peers

---

#### EC-009: WireGuard Command Failure During Peer Removal

**Location:** `websocket_agent_wireguard.go:258-283`

**Scenario:**
```
1. Gateway deletes peer from database
2. Gateway sends remove_wireguard_peer command
3. Agent removes peer from config file successfully
4. ❌ wg set INTERFACE peer PUBKEY remove fails:
   - Invalid public key format
   - Peer not in running interface
   - Interface not running
   - Permission denied
   - Command validation failure
5. Agent executes rollbackConfig (restores peer to config file)
6. Agent returns CommandResult{Success: false, Error: "failed to remove peer from running interface"}
```

**Result:**
- Database: peer DELETED (irreversible)
- Config file: peer RESTORED by rollback
- **ZOMBIE PEER** created
- Peer will be reported in next WireGuard sync
- This is the EXACT scenario from session history (peer 22DPcyRF)

**Current Mitigation:** Agent rollback prevents config/runtime mismatch
**Risk Level:** **CRITICAL**
**Frequency:** Uncommon but has occurred

---

### Category: Race Conditions

#### EC-010: Concurrent Peer Creation to Same Interface

**Location:** Multiple locations (no locking)

**Scenario:**
```
1. User A creates peer with IP 10.100.110.5/32 on interface wgMobile1
2. User B creates peer with IP 10.100.110.5/32 on interface wgMobile1
3. Both requests arrive simultaneously
4. Both pass database validation (no unique constraint on wg_interface_ip)
5. Both commands sent to agent
6. Agent processes BOTH commands sequentially
7. Config file now has TWO peers with same IP
```

**Result:**
- Database: two peers with identical IP addresses
- Config file: two [Peer] sections with identical AllowedIPs
- WireGuard accepts but routing is undefined
- **This exact scenario occurred** (session history shows peers with same IP)

**Current Mitigation:** None - no database constraint, no agent validation
**Risk Level:** **CRITICAL**
**Frequency:** Can occur during concurrent operations

---

#### EC-011: WireGuard Sync During Peer Creation

**Location:** `websocket_wireguard_sync.go:111-149`

**Scenario:**
```
1. Gateway creates peer (in_config_file=false)
2. Gateway sends peer.add command
3. Gateway optimistically sets in_config_file=true
4. ⚠️ WireGuard sync message arrives from agent (periodic sync)
5. Sync handler resets ALL peers to in_config_file=false (line 112)
6. Sync handler processes peer list (does NOT include new peer yet)
7. New peer marked as in_config_file=false (ORPHANED)
8. Agent finishes peer.add and adds to config
9. Next sync will correct the state, but temporary inconsistency
```

**Result:**
- Database: peer shows in_config_file=false temporarily
- Config file: peer exists
- Temporary ORPHAN state until next sync (30-60 seconds)
- UI may show peer as orphaned briefly

**Current Mitigation:** Next sync corrects the state
**Risk Level:** MEDIUM
**Frequency:** Common (depends on sync timing)

---

## EDGE CASES: ORPHANED DATABASE ENTRIES

### Category: Agent Communication Failures

#### EC-012: Agent Command Timeout Without Response

**Location:** No timeout implementation found

**Scenario:**
```
1. Gateway creates peer in database
2. Gateway sends peer.add command
3. Gateway optimistically sets in_config_file=true
4. Agent receives command and starts processing
5. ❌ Agent process hangs/crashes during execution
   - No response ever sent
   - No timeout mechanism in gateway
6. Gateway waits indefinitely
```

**Result:**
- Database: peer exists with `in_config_file = true`
- Config file: unknown state (may be partially written)
- Gateway has no timeout to revert optimistic update
- Peer appears functional in UI but may not be

**Current Mitigation:** None - no command timeout implementation
**Risk Level:** **HIGH**
**Frequency:** Rare but possible during agent crashes

---

#### EC-013: Database Transaction Rollback After Optimistic Update

**Location:** `interfaces_peers_api.go:142`

**Scenario:**
```
1. Gateway inserts peer in transaction (id=1234)
2. Gateway sends peer.add command
3. Gateway optimistically updates in_config_file=true
4. ❌ Another database operation in same transaction fails
5. Transaction rolls back
6. Peer insert is reverted
7. Optimistic update was separate statement (line 142: separate Exec call)
8. Optimistic update may or may not be committed
```

**Result:**
- Database: peer may exist with in_config_file=true OR may not exist
- Config file: peer may exist (agent succeeded before rollback)
- Inconsistent state between database and config

**Current Mitigation:** None - optimistic update is separate statement
**Risk Level:** MEDIUM
**Frequency:** Depends on transaction error rate

---

#### EC-014: Manual Config File Modification

**Scenario:**
```
1. System administrator manually edits /etc/wireguard/wgX.conf
2. Admin adds new [Peer] section with public key ABC123
3. Admin runs: wg syncconf wgX <(wg-quick strip wgX)
4. Peer is now active in WireGuard
5. Next WireGuard sync reports peer ABC123
6. Gateway receives InterfaceSyncPayload with peer ABC123
7. Gateway inserts peer into database with in_config_file=true
8. ⚠️ Peer was never created via API - no peer_name, no metadata
```

**Result:**
- Database: peer exists with peer_name="" and peer_type="other"
- Config file: peer exists with full config
- Peer functional but poorly documented
- User cannot manage via UI without adding metadata

**Current Mitigation:** WireGuard sync creates database entry with minimal data
**Risk Level:** LOW
**Frequency:** Expected in manual administration scenarios

---

### Category: Sync Failures

#### EC-015: Partial WireGuard Sync Processing

**Location:** `websocket_wireguard_sync.go:111-159`

**Scenario:**
```
1. Agent sends sync with 50 peers
2. Gateway resets ALL peers to in_config_file=false (line 112)
3. Gateway starts upserting peers from sync payload
4. ❌ Database error on peer 25:
   - Constraint violation
   - Connection timeout
   - Deadlock
5. Transaction rolls back
6. Peers 1-24 upserted successfully, then reverted
7. ALL peers remain in_config_file=false
```

**Result:**
- Database: ALL peers marked in_config_file=false (ORPHANED)
- Config file: all 50 peers exist
- Entire interface appears non-functional in UI
- Next sync will retry and correct state

**Current Mitigation:** Transaction ensures all-or-nothing update
**Risk Level:** MEDIUM
**Frequency:** Rare (depends on database errors)

---

#### EC-016: WireGuard Sync Message Lost

**Scenario:**
```
1. Agent sends InterfaceSyncPayload via WebSocket
2. ❌ Network packet loss / WebSocket disconnection
3. Gateway never receives sync message
4. Agent assumes sync succeeded (fire-and-forget)
5. Peers remain in previous sync state
6. New peers added manually remain in_config_file=false
```

**Result:**
- Database: stale sync data
- Config file: current state
- Orphaned peers until next sync (30-60 seconds)

**Current Mitigation:** Periodic sync retries (every 30-60 seconds)
**Risk Level:** LOW
**Frequency:** Common in unreliable networks

---

## EDGE CASES: CONFIG FILE UPDATED WITHOUT DATABASE

### Category: Database Failures

#### EC-017: Database Connection Lost During Peer Creation

**Location:** `interfaces_peers_api.go:127-142`

**Scenario:**
```
1. Gateway receives peer creation request
2. ❌ Database connection pool exhausted/disconnected
3. insertPeerToDB fails immediately
4. Gateway returns HTTP 500 error to user
5. User retries request via UI
6. ⚠️ If agent command was sent before database failure:
   - Agent added peer to config file
   - Database insert never happened
```

**Result:**
- Database: no peer entry
- Config file: peer exists
- **ZOMBIE PEER** if agent command sent before DB failure
- Next sync will create database entry from config

**Current Mitigation:** Agent command sent AFTER database insert (correct order)
**Risk Level:** LOW
**Frequency:** Rare (requires precise timing)

---

#### EC-018: WireGuard Sync Creates Peer But Database Rejects

**Location:** `websocket_wireguard_sync.go:118-148`

**Scenario:**
```
1. Agent sends sync with new peer
2. Gateway attempts to upsert peer
3. ❌ Database constraint violation:
   - UNIQUE constraint on (interface_id, public_key)
   - CHECK constraint failure
   - FOREIGN KEY violation (interface_id invalid)
4. Peer insert fails but config file has peer
```

**Result:**
- Database: peer does NOT exist
- Config file: peer exists
- ZOMBIE PEER
- Next sync will retry insert

**Current Mitigation:** Transaction rollback prevents partial update
**Risk Level:** LOW
**Frequency:** Very rare (indicates data corruption)

---

## WORKFLOW STABILITY ASSESSMENT

### Overall Architecture Score: 6/10

**Strengths:**
1. ✅ **Agent rollback mechanism** properly restores config on wg sync failure
2. ✅ **WireGuard sync** provides periodic reconciliation (self-healing)
3. ✅ **Database-first deletion** prevents orphaned database entries
4. ✅ **Transaction usage** in sync handler ensures atomicity
5. ✅ **RequestID tracking** allows response correlation

**Critical Weaknesses:**
1. ❌ **No command timeout** - hung agents cause indefinite wait
2. ❌ **Optimistic update before agent confirmation** - creates false positives
3. ❌ **Database-first deletion** creates zombie peers on agent failure
4. ❌ **No idempotency** - duplicate peer IPs possible
5. ❌ **No response handler for failed peer.add** - optimistic update never reverted
6. ❌ **No distributed lock** - concurrent operations can conflict
7. ❌ **No database constraint** on wg_interface_ip uniqueness per interface

### Workflow Stability by Operation

#### Peer Creation: 5/10
- **Success path:** Robust when agent responds successfully
- **Failure path:** Poor - optimistic update never reverted
- **Recovery:** Depends on WireGuard sync (30-60 second delay)

#### Peer Deletion: 4/10
- **Success path:** Reliable when agent and config are aligned
- **Failure path:** **CRITICAL** - zombie peers created on agent failure
- **Recovery:** Manual intervention required (no automated cleanup)

#### WireGuard Sync: 8/10
- **Success path:** Excellent - provides ground truth reconciliation
- **Failure path:** Good - transaction rollback prevents partial updates
- **Recovery:** Automatic retry on next sync interval

### Risk Summary by Severity

| Severity | Count | Edge Cases |
|----------|-------|------------|
| CRITICAL | 4 | EC-007, EC-009, EC-010, EC-012 |
| HIGH | 1 | EC-001 |
| MEDIUM | 7 | EC-002, EC-004, EC-006, EC-011, EC-013, EC-015 |
| LOW | 6 | EC-003, EC-005, EC-008, EC-014, EC-016, EC-017, EC-018 |

---

## RECOMMENDATIONS

### Immediate Fixes (Critical Priority)

#### 1. Implement Command Response Handler for Peer Creation

**Problem:** Optimistic `in_config_file=true` update never reverted on failure
**Location:** `websocket_special_handlers.go:274-331`
**Solution:**

```go
// In handlePeerCommandResponse
case "add":
    if success {
        // Already set to true optimistically - confirm it
        log.Printf("[INFO] Peer %d successfully added to config", cmd.PeerID)
    } else {
        // REVERT optimistic update
        _, err := g.dbManager.GetDB().Exec(`
            UPDATE wireguard_peers
            SET in_config_file = false
            WHERE id = $1
        `, cmd.PeerID)

        if err != nil {
            log.Printf("[ERROR] Failed to revert in_config_file for peer %d: %v",
                cmd.PeerID, err)
        } else {
            log.Printf("[INFO] Reverted in_config_file=false for peer %d after agent failure: %s",
                cmd.PeerID, errorMsg)
        }
    }
```

**Impact:** Eliminates false-positive active peers
**Effort:** 30 minutes

---

#### 2. Change Peer Deletion to Two-Phase Commit

**Problem:** Database-first deletion creates zombie peers
**Location:** `peers_api.go:355-362`
**Solution:**

```go
// PHASE 1: Mark peer for deletion (soft delete)
_, err = db.Exec(`
    UPDATE wireguard_peers
    SET pending_deletion = true, in_config_file = false
    WHERE id = $1
`, peerID)

// Send delete command to agent
// ... existing WebSocket command code ...

// PHASE 2: On successful agent response
// In handlePeerCommandResponse:
case "delete":
    if success {
        // Now delete from database
        _, err := g.dbManager.GetDB().Exec(`
            DELETE FROM wireguard_peers WHERE id = $1
        `, cmd.PeerID)
    } else {
        // Revert pending_deletion flag
        _, err := g.dbManager.GetDB().Exec(`
            UPDATE wireguard_peers
            SET pending_deletion = false
            WHERE id = $1
        `, cmd.PeerID)
    }
```

**Migration Required:**
```sql
ALTER TABLE wireguard_peers
ADD COLUMN pending_deletion BOOLEAN DEFAULT false;

CREATE INDEX idx_wireguard_peers_pending_deletion
ON wireguard_peers(pending_deletion)
WHERE pending_deletion = true;
```

**Impact:** Eliminates zombie peer creation
**Effort:** 2-3 hours (including migration)

---

#### 3. Add Command Timeout Mechanism

**Problem:** Hung agents cause indefinite wait
**Solution:**

```go
// In interfaces_peers_api.go
const COMMAND_TIMEOUT = 10 * time.Second

ctx, cancel := context.WithTimeout(r.Context(), COMMAND_TIMEOUT)
defer cancel()

if err := g.sendAddPeerCommand(ctx, agentID, wsPayload); err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        // Timeout - revert optimistic update
        _, _ = g.dbManager.GetDB().ExecContext(ctx, `
            UPDATE wireguard_peers
            SET in_config_file = false
            WHERE id = $1
        `, peerID)

        http.Error(w, `{"error":"agent command timeout"}`, http.StatusGatewayTimeout)
        return
    }
    // ... existing error handling
}
```

**Impact:** Prevents indefinite wait on hung agents
**Effort:** 1 hour

---

#### 4. Add Database Constraint for Unique Peer IPs

**Problem:** Duplicate peers with same IP possible
**Solution:**

```sql
-- Create unique partial index
CREATE UNIQUE INDEX idx_wireguard_peers_unique_ip_per_interface
ON wireguard_peers (interface_id, wg_interface_ip)
WHERE wg_interface_ip IS NOT NULL
  AND wg_interface_ip != '';

-- Add CHECK constraint for valid CIDR
ALTER TABLE wireguard_peers
ADD CONSTRAINT chk_wg_interface_ip_cidr
CHECK (
    wg_interface_ip IS NULL
    OR wg_interface_ip ~ '^([0-9]{1,3}\.){3}[0-9]{1,3}/[0-9]{1,2}$'
    OR wg_interface_ip ~ '^([0-9a-fA-F:]+)/[0-9]{1,3}$'
);
```

**Impact:** Prevents IP address conflicts
**Effort:** 30 minutes

---

### Medium Priority Improvements

#### 5. Implement Idempotent Peer Creation

Add duplicate detection:
```go
// Check if peer with same public_key already exists
var existingPeerID int
err := db.QueryRow(`
    SELECT id FROM wireguard_peers
    WHERE interface_id = $1 AND public_key = $2
`, interfaceID, req.PublicKey).Scan(&existingPeerID)

if err == nil {
    // Peer already exists - return existing peer
    return &existingPeer, nil
}
```

#### 6. Add Zombie Peer Detection and Cleanup

Periodic job to detect and clean zombie peers:
```go
func (g *Gateway) cleanupZombiePeers() {
    // Find peers in config but not in database
    // Based on last WireGuard sync
    // Option 1: Delete from config file
    // Option 2: Import into database
}
```

#### 7. Implement Distributed Locking

Prevent concurrent modifications to same interface:
```sql
-- Use PostgreSQL advisory locks
SELECT pg_try_advisory_lock(interface_id);
-- Perform operation
SELECT pg_advisory_unlock(interface_id);
```

---

### Long-term Architecture Improvements

#### 8. Event Sourcing for Peer Management

Maintain immutable audit log of all operations:
- Create peer event
- Update peer event
- Delete peer event
- Sync detected peer event

Benefits:
- Complete audit trail
- Reproducible state
- Easy rollback
- Debugging support

#### 9. Reconciliation Service

Separate background service that:
- Compares database state vs config file state
- Detects orphaned peers
- Detects zombie peers
- Proposes corrections
- Auto-fixes or alerts operators

---

## CONCLUSION

The WireGuard peer management system has **18 identified edge cases**, with **4 critical-severity issues** that can lead to zombie peers or orphaned database entries.

**Critical Issues:**
1. Database-first deletion creates zombie peers on agent failure
2. Optimistic update without response handling creates false-positive peers
3. No command timeout allows indefinite wait states
4. No IP uniqueness constraint allows duplicate peer IPs

**Immediate Actions Required:**
1. Implement command response handler to revert optimistic updates
2. Change peer deletion to two-phase commit (soft delete → confirm → hard delete)
3. Add command timeout mechanism
4. Add database constraint for IP uniqueness

**Expected Outcomes After Fixes:**
- Zero zombie peers (eliminated by two-phase deletion)
- Zero false-positive peers (eliminated by response handler)
- Zero hung operations (eliminated by timeouts)
- Zero duplicate IPs (eliminated by database constraint)

**Stability Score After Fixes: 9/10**

The system will achieve production-grade reliability with proper error handling, idempotency, and reconciliation mechanisms.

---

**END OF ANALYSIS**
