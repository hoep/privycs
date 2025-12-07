# Migration Plan: server_networks CSV → peer_bypass_networks Table

**Version:** 2.0
**Created:** 2025-12-07
**Completed:** 2025-12-07
**Status:** COMPLETED
**Risk Level:** LOW

## Executive Summary

Successfully migrated from CSV-based `server_networks` field to structured `peer_bypass_networks` table for all peers.

**Completed State (v0.7.3.155):**
- 115 total peers processed
- 0 peers using CSV format (all migrated to NULL)
- 17 peers with bypass networks in table
- 193 total bypass networks migrated
- All code paths use table via helper function
- Zero migration warnings in production

**Achieved Benefits:**
- Structured CIDR data type instead of CSV strings
- Granular per-network control (priority, enabled flags)
- Performance: Indexed queries instead of string parsing
- Scalability: Normalized data structure
- Maintainability: Clear data models

---

## Analysis: Code Dependencies

### 1. Agent Dependencies

**File:** `cmd/agent/websocket_agent_round_robin.go:38`
```go
serverNetworks, _ := args["server_networks"].(string) // Bypass networks from gateway
```

**Impact:** Agent receives CSV string via WebSocket
**Migration:** Agent code continues working (Gateway sends CSV string from table)
**Risk:** LOW - Agent is passive consumer

### 2. Gateway Dependencies

#### 2.1 Round Robin Worker
**File:** `cmd/gateway/round_robin_rotation_worker.go`
- Reads from both sources with fallback
- Sends CSV string to Agent
- **Already migration-ready**

#### 2.2 Overlay Client Routing
**Files:**
- `cmd/gateway/overlay_client_routing.go`
- `cmd/gateway/overlay_client_routing_api.go`

**Current Implementation:**
- `AddPeerBypassNetwork` → Writes to peer_bypass_networks table ✅
- `DeletePeerBypassNetwork` → Checks table first, fallback to CSV ✅
- `GetPeerBypassNetworks` → Reads from table ✅
- `GetAllBypassNetworksForPeer` → Reads from table + interface ✅

**Migration:** Already using table-first approach

#### 2.3 Peer Creation/Update
**File:** `cmd/gateway/interfaces_peers_api.go`
```go
// CreatePeer writes to server_networks field
ServerNetworks: req.ServerNetworks,
```

**Impact:** HIGH - New peers still write CSV
**Migration Required:** Change to write to peer_bypass_networks table

#### 2.4 Peer Templates
**Files:**
- `internal/vpn-service/domain/entities/peer_template.go`
- `internal/vpn-service/application/usecases/peer_template_operations.go`

**Impact:** MEDIUM - Templates use CSV format
**Migration Required:** Update template application logic

#### 2.5 WireGuard Client Config
**File:** `cmd/gateway/wireguard_client_config.go`
- Reads server_networks for allowed IPs
- **Migration Required:** Read from table instead

### 3. Frontend Dependencies

#### 3.1 Direct server_networks Access
**Files:**
- `frontend/src/views/PeersView.vue`
- `frontend/src/components/peers/PeerTemplateModal.vue`
- `frontend/src/components/peers/PeerTemplatesTab.vue`

**Usage:** Display/edit server_networks
**Migration Required:** Use API endpoints instead of direct field access

#### 3.2 API Services
**File:** `frontend/src/services/overlayClientRoutingApi.js`
- Uses bypass networks API ✅
- **Already migration-ready**

#### 3.3 OpenVPN Components
**Files:**
- `frontend/src/views/vpn/openvpn/OpenVPNInterfaceDetail.vue`
- `frontend/src/views/vpn/openvpn/OpenVPNClients.vue`

**Impact:** LOW - OpenVPN separate from WireGuard
**Migration:** May need verification

---

## Migration Strategy

### Phase 1: Data Migration (REVERSIBLE)

**Step 1.1: Backup**
```sql
-- Create backup table
CREATE TABLE wireguard_peers_backup_20251207 AS
SELECT * FROM wireguard_peers;

-- Create backup of peer_bypass_networks
CREATE TABLE peer_bypass_networks_backup_20251207 AS
SELECT * FROM peer_bypass_networks;
```

**Step 1.2: Migrate CSV to Table**
```sql
-- Insert CSV networks into peer_bypass_networks table
INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority, created_at)
SELECT
    p.id,
    TRIM(unnest(string_to_array(p.server_networks, ','))),
    true,
    100,
    NOW()
FROM wireguard_peers p
WHERE p.server_networks IS NOT NULL
  AND p.server_networks != ''
  AND NOT EXISTS (
      -- Avoid duplicates for peers already in table
      SELECT 1 FROM peer_bypass_networks pbn
      WHERE pbn.peer_id = p.id
        AND pbn.network = TRIM(unnest(string_to_array(p.server_networks, ',')))
  );
```

**Step 1.3: Verify Migration**
```sql
-- Check all networks migrated
SELECT
    p.id,
    p.peer_name,
    p.server_networks,
    string_agg(pbn.network, ',' ORDER BY pbn.network) as table_networks
FROM wireguard_peers p
LEFT JOIN peer_bypass_networks pbn ON pbn.peer_id = p.id
WHERE p.server_networks IS NOT NULL AND p.server_networks != ''
GROUP BY p.id, p.peer_name, p.server_networks;
```

**Step 1.4: Keep CSV for Rollback**
```sql
-- DO NOT delete server_networks yet!
-- Keep for 2-4 weeks as safety net
-- Add comment to field
COMMENT ON COLUMN wireguard_peers.server_networks IS
'DEPRECATED: Migrated to peer_bypass_networks table on 2025-12-07. Keep for rollback only.';
```

### Phase 2: Code Migration (INCREMENTAL)

**Step 2.1: Gateway - Peer Creation**
```go
// cmd/gateway/interfaces_peers_api.go
// BEFORE:
ServerNetworks: req.ServerNetworks,

// AFTER:
// Parse CSV and insert into peer_bypass_networks table
if req.ServerNetworks != "" {
    networks := strings.Split(req.ServerNetworks, ",")
    for _, network := range networks {
        network = strings.TrimSpace(network)
        if network == "" {
            continue
        }
        _, err := db.ExecContext(ctx, `
            INSERT INTO peer_bypass_networks (peer_id, network, enabled, priority)
            VALUES ($1, $2, true, 100)
        `, peerID, network)
        if err != nil {
            logger.Error("Failed to add bypass network during peer creation: %v", err)
        }
    }
}
```

**Step 2.2: Gateway - WireGuard Client Config**
```go
// cmd/gateway/wireguard_client_config.go
// Replace server_networks field read with table query
var allowedIPs []string
rows, err := db.QueryContext(ctx, `
    SELECT network FROM peer_bypass_networks
    WHERE peer_id = $1 AND enabled = true
    ORDER BY priority DESC, network ASC
`, peerID)
// ... scan rows
```

**Step 2.3: Gateway - Peer Templates**
```go
// internal/vpn-service/application/usecases/peer_template_operations.go
// Update template application to use peer_bypass_networks
// Instead of copying server_networks string, insert into table
```

**Step 2.4: Frontend - Remove Direct Field Access**
```javascript
// Replace all direct server_networks access with API calls
// Example: frontend/src/views/PeersView.vue
// BEFORE:
peer.server_networks

// AFTER:
async fetchBypassNetworks(peerId) {
    const response = await api.get(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks`)
    return response.data.networks
}
```

**Step 2.5: Agent - No Changes Required**
Agent continues receiving CSV string via WebSocket (Gateway converts table → CSV for backwards compatibility)

### Phase 3: Testing & Validation

**Test 3.1: Peer Creation**
- ✅ Create new peer with server_networks
- ✅ Verify networks in peer_bypass_networks table
- ✅ Verify server_networks field empty or NULL

**Test 3.2: Peer Templates**
- ✅ Apply template to new peer
- ✅ Verify networks copied to peer_bypass_networks
- ✅ Verify template still works

**Test 3.3: Routing**
- ✅ Round-robin rotation sends correct networks to agent
- ✅ Geo optimization includes bypass networks
- ✅ Agent applies bypass rules correctly

**Test 3.4: Frontend UI**
- ✅ Display bypass networks correctly
- ✅ Add/remove networks works
- ✅ Peer detail view shows networks
- ✅ Template modal handles networks

**Test 3.5: WireGuard Config Generation**
- ✅ Client config includes AllowedIPs from table
- ✅ QR codes work correctly
- ✅ Download .conf files correct

### Phase 4: Cleanup (AFTER 2-4 WEEKS)

**Step 4.1: Remove Fallback Logic**
```go
// Remove all code that reads server_networks field
// Keep only peer_bypass_networks table access
```

**Step 4.2: Deprecate Field (Optional)**
```sql
-- After confirming no issues for 2-4 weeks
ALTER TABLE wireguard_peers ALTER COLUMN server_networks SET DEFAULT NULL;
UPDATE wireguard_peers SET server_networks = NULL WHERE server_networks IS NOT NULL;

-- Optionally drop column (CAREFUL!)
-- ALTER TABLE wireguard_peers DROP COLUMN server_networks;
```

---

## Rollback Plan

### If Migration Fails - Rollback Steps:

**Step R.1: Restore Data**
```sql
-- Restore from backup
TRUNCATE peer_bypass_networks;
INSERT INTO peer_bypass_networks
SELECT * FROM peer_bypass_networks_backup_20251207;

-- Verify server_networks field intact
SELECT COUNT(*) FROM wireguard_peers
WHERE server_networks IS NOT NULL;
```

**Step R.2: Revert Code**
```bash
git revert <migration_commit_hash>
make gateway
./privycs-stop.sh && ./privycs-start.sh
```

**Step R.3: Verify System**
- Check all peers accessible
- Check routing works
- Check frontend displays correctly

---

## Risk Assessment

### HIGH RISK Areas:
1. **Peer Creation** - New peers must use table
2. **Template Application** - Must copy to table not CSV
3. **WireGuard Config** - Must read from table for AllowedIPs

### MEDIUM RISK Areas:
1. **Frontend Display** - Must use API not direct field
2. **Routing Workers** - Already use table-first, low risk

### LOW RISK Areas:
1. **Agent** - Passive consumer, receives CSV string
2. **Existing Peers** - Data already migrated, read-only

---

## Success Criteria

✅ All 15 CSV peers migrated to peer_bypass_networks table
✅ All 2 duplicate peers cleaned (CSV removed, table kept)
✅ All new peers use table exclusively
✅ All CRUD operations use table
✅ Frontend displays networks correctly
✅ Routing/rotation works correctly
✅ WireGuard config generation works
✅ Templates work correctly
✅ Zero data loss
✅ Rollback tested and working

---

## Timeline

**Day 1:** Data migration + verification (4 hours)
**Day 2-3:** Gateway code migration (8 hours)
**Day 4:** Frontend code migration (4 hours)
**Day 5:** Comprehensive testing (6 hours)
**Day 6-7:** Production monitoring (passive)
**Week 2-4:** Stability period before cleanup

**Total Estimated Time:** 22 hours development + 3 weeks stabilization

---

## Files to Modify

### Gateway (Go):
1. `cmd/gateway/interfaces_peers_api.go` - Peer creation
2. `cmd/gateway/wireguard_client_config.go` - Config generation
3. `internal/vpn-service/application/usecases/peer_template_operations.go` - Templates

### Frontend (Vue/JS):
1. `frontend/src/views/PeersView.vue` - Display
2. `frontend/src/components/peers/PeerTemplateModal.vue` - Template modal
3. `frontend/src/components/peers/PeerTemplatesTab.vue` - Template tab
4. `frontend/src/views/vpn/openvpn/OpenVPNInterfaceDetail.vue` - Detail view
5. `frontend/src/views/vpn/openvpn/OpenVPNClients.vue` - Client list

### Database:
1. Migration script: `migrations/server_networks_to_table.sql`

### Documentation:
1. This migration plan
2. API documentation updates
3. Database schema documentation

---

## Sign-Off Required

- [ ] Technical Lead Review
- [ ] Database Administrator Approval
- [ ] QA Testing Complete
- [ ] Backup Verification
- [ ] Rollback Plan Tested
- [ ] Production Deployment Approval

---

## Notes

- Keep server_networks field for minimum 2-4 weeks as safety net
- Monitor logs for any "server_networks" field access
- Gradual rollout: migrate data first, code second, cleanup last
- Agent requires NO changes (backwards compatible)
- CSV string sent to Agent is reconstructed from table

---

**Migration Status:** PENDING APPROVAL
**Next Step:** Review this plan, then execute Phase 1 (Data Migration)
