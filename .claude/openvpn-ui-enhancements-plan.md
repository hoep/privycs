# OpenVPN UI Enhancements - Implementation Plan

## Executive Summary
Implementierung von 8 Features für OpenVPN Interfaces UI, um Feature-Parität mit WireGuard Interfaces herzustellen und die Benutzerfreundlichkeit zu verbessern.

## Current State Analysis

### Already Implemented (Backend)
✅ **PKI Infrastructure** - Vollständig implementiert
- Agent: `websocket_agent_openvpn_pki.go` mit CA-Erstellung, Server-Zertifikaten, DH-Parametern, TLS-Auth
- Gateway: `openvpn_pki_api.go` mit GET/POST CAs API endpoints
- Datenbank: `openvpn_cas` Tabelle existiert

✅ **Autostart Control** - Backend vorhanden
- Gateway API: `HandleSetOpenVPNAutostart` (PUT /api/v1/openvpn/interfaces/{id}/autostart)
- WebSocket Command: `openvpn_set_autostart`
- Datenbank: `autostart` Feld in `openvpn_interfaces` Tabelle

✅ **Activity Logging Infrastructure**
- `LiveActivityCard.vue` - Real-time activity display via WebSocket
- Event types: peer, interface, system
- Icons und Color Coding vorhanden

### Missing (Frontend)
❌ **OpenVPN Events in Activity Card** - Keine OpenVPN interface events
❌ **Autostart Toggle UI** - Kein Toggle Button im Table View
❌ **Table Header Count** - Fehlt "X interface(s) total"
❌ **Card View** - Nur Table View, keine Card View
❌ **Filter Box** - Keine Filter-Funktionalität
❌ **Edit Modal Inconsistencies** - Protocol Dropdown und Port Chevrons fehlen
❌ **PKI View** - `/vpn/openvpn/pki` zeigt keine CAs an

## Implementation Plan

### Phase 1: Quick Wins (Simple Frontend Changes)

#### Task 1.1: Table Header Count
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** LOW
**Estimated Lines:** 5-10

**Implementation:**
```vue
<!-- Current -->
<th scope="col">Interface</th>

<!-- New -->
<th scope="col">
  Interface
  <span class="text-gray-400 font-normal">
    ({{ filteredInterfaces.length }} interface{{ filteredInterfaces.length !== 1 ? 's' : '' }} total)
  </span>
</th>
```

**Dependencies:** None

---

#### Task 1.2: Edit Modal Protocol Dropdown
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** LOW
**Estimated Lines:** 50-70

**Implementation:**
- Copy Headless UI `Listbox` component structure from Create Modal (Expert Mode)
- Replace current `<select>` in Edit Modal with `Listbox`
- Use same options: UDP, TCP, UDP6, TCP6

**Dependencies:** None
**Reference:** Lines where Create Modal Expert uses Headless UI Listbox

---

#### Task 1.3: Edit Modal Port Chevrons
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** LOW
**Estimated Lines:** 30-40

**Implementation:**
```vue
<!-- Add chevron buttons to port input -->
<div class="relative">
  <input type="number" v-model="editForm.listen_port" />
  <div class="absolute right-0 top-0 bottom-0 flex flex-col">
    <button @click="editForm.listen_port++" class="chevron-up">▲</button>
    <button @click="editForm.listen_port--" class="chevron-down">▼</button>
  </div>
</div>
```

**Dependencies:** None
**Reference:** Create Modal Expert port input implementation

---

### Phase 2: Filter & View Toggle (Medium Complexity)

#### Task 2.1: View Toggle (Table/Card)
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** MEDIUM
**Estimated Lines:** 150-200

**Implementation:**
1. Add state: `const viewMode = ref('table')` // 'table' or 'card'
2. Add toggle buttons in header (similar to WireGuard)
3. Add conditional rendering: `v-if="viewMode === 'table'"` vs `v-if="viewMode === 'card'"`
4. Create Card View template (copy WireGuard card structure)

**Card View Structure:**
```vue
<div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
  <div v-for="iface in filteredInterfaces" :key="iface.id" class="card">
    <!-- Interface Card -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm p-6">
      <!-- Status Badge -->
      <!-- Interface Name -->
      <!-- Protocol & Port -->
      <!-- Action Buttons -->
    </div>
  </div>
</div>
```

**Dependencies:** None

---

#### Task 2.2: Filter Box
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** MEDIUM
**Estimated Lines:** 100-120

**Implementation:**
1. Add filter state:
```javascript
const filters = ref({
  search: '',
  status: 'all', // all, active, inactive, error
  protocol: 'all', // all, udp, tcp
  role: 'all' // all, server, client
})
```

2. Add computed property:
```javascript
const filteredInterfaces = computed(() => {
  return interfaces.value.filter(iface => {
    // Search filter
    if (filters.value.search && !iface.interface_name.toLowerCase().includes(filters.value.search.toLowerCase())) {
      return false
    }
    // Status filter
    if (filters.value.status !== 'all' && iface.status !== filters.value.status) {
      return false
    }
    // Protocol filter
    if (filters.value.protocol !== 'all' && iface.protocol.toLowerCase() !== filters.value.protocol) {
      return false
    }
    // Role filter
    if (filters.value.role !== 'all' && iface.interface_role !== filters.value.role) {
      return false
    }
    return true
  })
})
```

3. Add filter UI above table/cards:
```vue
<div class="flex items-center space-x-4 mb-6">
  <!-- Search Input -->
  <input v-model="filters.search" placeholder="Search interfaces..." class="filter-input" />

  <!-- Status Dropdown -->
  <select v-model="filters.status" class="filter-select">
    <option value="all">All Status</option>
    <option value="active">Active</option>
    <option value="inactive">Inactive</option>
    <option value="error">Error</option>
  </select>

  <!-- Protocol Dropdown -->
  <select v-model="filters.protocol" class="filter-select">
    <option value="all">All Protocols</option>
    <option value="udp">UDP</option>
    <option value="tcp">TCP</option>
  </select>

  <!-- Role Dropdown -->
  <select v-model="filters.role" class="filter-select">
    <option value="all">All Roles</option>
    <option value="server">Server</option>
    <option value="client">Client</option>
  </select>

  <!-- Clear Filters Button -->
  <button @click="clearFilters" class="btn-secondary">Clear</button>
</div>
```

**Dependencies:** None

---

### Phase 3: Autostart Toggle (Backend Integration)

#### Task 3.1: Autostart Toggle Button
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** MEDIUM
**Estimated Lines:** 80-100

**Implementation:**
1. Add toggle column to table (after Status column)
2. Add toggle component from Headless UI (`Switch`)
3. Add API call function:

```javascript
const toggleAutostart = async (iface) => {
  try {
    const newAutostart = !iface.autostart

    const response = await setOpenVPNAutostart(iface.id, newAutostart)

    if (response && response.success) {
      // Update local state
      iface.autostart = newAutostart
      showToast(`Autostart ${newAutostart ? 'enabled' : 'disabled'} for ${iface.interface_name}`, 'success')
    } else {
      showToast(`Failed to update autostart for ${iface.interface_name}`, 'error')
    }
  } catch (error) {
    console.error('Failed to toggle autostart:', error)
    showToast(`Error: ${error.message}`, 'error')
  }
}
```

4. Add API service function:

**File:** `frontend/src/services/openvpnApi.js`
```javascript
export async function setOpenVPNAutostart(interfaceId, autostart) {
  return apiRequest(`/api/v1/openvpn/interfaces/${interfaceId}/autostart`, {
    method: 'PUT',
    body: JSON.stringify({ autostart })
  })
}
```

**Dependencies:** Backend already exists (HandleSetOpenVPNAutostart)

---

### Phase 4: PKI View (High Complexity)

#### Task 4.1: PKI View Component
**File:** `frontend/src/views/vpn/openvpn/OpenVPNPKI.vue` (NEW)
**Complexity:** HIGH
**Estimated Lines:** 300-400

**Implementation:**
1. Create new view component for `/vpn/openvpn/pki`
2. Add CA List display
3. Add Create CA button/modal
4. Add CA details view

**Structure:**
```vue
<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="header">
      <h1>Certificate Authorities</h1>
      <button @click="showCreateCAModal = true">Create CA</button>
    </div>

    <!-- CA List -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="ca in cas" :key="ca.id" class="ca-card">
        <!-- CA Name -->
        <!-- Common Name -->
        <!-- Created Date -->
        <!-- Actions -->
      </div>
    </div>

    <!-- Create CA Modal -->
    <CreateCAModal
      v-if="showCreateCAModal"
      @close="showCreateCAModal = false"
      @created="loadCAs"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api.js'

const cas = ref([])
const showCreateCAModal = ref(false)

const loadCAs = async () => {
  try {
    const response = await apiRequest('/api/v1/openvpn/cas')
    cas.value = response.cas || []
  } catch (error) {
    console.error('Failed to load CAs:', error)
  }
}

onMounted(() => {
  loadCAs()
})
</script>
```

**Dependencies:** Backend GET /api/v1/openvpn/cas already exists

---

#### Task 4.2: Auto-CA Creation on Interface Creation
**File:** `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue`
**Complexity:** MEDIUM
**Estimated Lines:** 50-70

**Implementation:**
1. Add checkbox in Create Interface Modal: "Auto-create CA if none exists"
2. Before creating interface, check if CA exists:

```javascript
const createInterface = async (formData) => {
  // Check if CA exists
  const casResponse = await apiRequest('/api/v1/openvpn/cas')

  if (casResponse.total === 0 && formData.autoCreateCA) {
    // Create default CA first
    const caResponse = await apiRequest('/api/v1/openvpn/cas', {
      method: 'POST',
      body: JSON.stringify({
        name: 'Default CA',
        agent_id: formData.agent_id,
        common_name: 'Privycs OpenVPN CA'
      })
    })

    if (caResponse.success) {
      // Use new CA for interface
      formData.ca_id = caResponse.id
    }
  }

  // Proceed with interface creation
  // ...
}
```

**Dependencies:**
- Backend POST /api/v1/openvpn/cas (already exists)
- Backend GET /api/v1/openvpn/cas (already exists)

---

### Phase 5: Activity Card Events (Backend + Frontend)

#### Task 5.1: Agent Event Logging
**File:** `cmd/agent/websocket_agent_handlers.go`
**Complexity:** MEDIUM
**Estimated Lines:** 50-70

**Implementation:**
Add logging for OpenVPN interface operations in command handlers:

```go
// In openvpn_start handler
func (w *WebSocketAgent) handleOpenVPNStart(args map[string]interface{}) *CommandResult {
    interfaceName := args["interface_name"].(string)

    // Start interface logic...

    // Log activity event
    w.logActivityEvent("interface", "openvpn_started", map[string]interface{}{
        "interface_name": interfaceName,
        "interface_type": "openvpn",
        "action": "start",
    })

    // Return result...
}
```

**Similar for:**
- `openvpn_stop` → `openvpn_stopped` event
- `openvpn_restart` → `openvpn_restarted` event
- `openvpn_set_autostart` → `openvpn_autostart_changed` event

**Dependencies:** Verify if `logActivityEvent` exists or needs to be created

---

#### Task 5.2: Gateway Activity Storage
**File:** `cmd/gateway/websocket_gateway_handlers.go`
**Complexity:** LOW
**Estimated Lines:** 20-30

**Implementation:**
Ensure OpenVPN events are stored in activity table and broadcast via WebSocket:

```go
// In WebSocket message handler
case "activity_event":
    eventType := msg.Data["event_type"].(string)

    // Store in database
    activityRepo.Create(ctx, &Activity{
        EventType: eventType,
        InterfaceName: msg.Data["interface_name"].(string),
        InterfaceType: msg.Data["interface_type"].(string),
        // ...
    })

    // Broadcast to connected clients
    g.broadcastToAllClients(msg)
```

**Dependencies:** Verify activity_events table schema supports OpenVPN events

---

#### Task 5.3: Frontend Event Display
**File:** `frontend/src/components/dashboard/LiveActivityCard.vue`
**Complexity:** LOW
**Estimated Lines:** 40-50

**Implementation:**
Add OpenVPN event handling to existing event types:

```javascript
const getActivityIcon = (type, eventType) => {
  // Existing cases...

  // Add OpenVPN cases
  if (eventType === 'openvpn_started') return PlayIcon
  if (eventType === 'openvpn_stopped') return StopIcon
  if (eventType === 'openvpn_restarted') return ArrowPathIcon
  if (eventType === 'openvpn_autostart_changed') return ServerIcon

  return InformationCircleIcon
}

const getActivityMessage = (activity) => {
  // Existing cases...

  // Add OpenVPN cases
  if (activity.event_type === 'openvpn_started') {
    return `OpenVPN interface ${activity.interface_name} started`
  }
  if (activity.event_type === 'openvpn_stopped') {
    return `OpenVPN interface ${activity.interface_name} stopped`
  }
  if (activity.event_type === 'openvpn_restarted') {
    return `OpenVPN interface ${activity.interface_name} restarted`
  }
  if (activity.event_type === 'openvpn_autostart_changed') {
    return `Autostart ${activity.autostart ? 'enabled' : 'disabled'} for ${activity.interface_name}`
  }

  return activity.message
}
```

**Dependencies:** Backend event logging (Task 5.1, 5.2)

---

## Implementation Order & Dependencies

### Iteration 1: Quick Visual Fixes (No Backend Changes)
1. Task 1.1: Table Header Count ✅
2. Task 1.2: Edit Modal Protocol Dropdown ✅
3. Task 1.3: Edit Modal Port Chevrons ✅

**Deliverable:** Visual consistency improvements
**Testing:** Manual UI testing
**Risk:** LOW

---

### Iteration 2: View Enhancements (Frontend Only)
4. Task 2.1: View Toggle (Table/Card) ✅
5. Task 2.2: Filter Box ✅

**Deliverable:** Better UX for managing many interfaces
**Testing:** Test with 10+ interfaces
**Risk:** LOW-MEDIUM

---

### Iteration 3: Backend Integration Features
6. Task 3.1: Autostart Toggle Button ✅

**Deliverable:** Autostart management from UI
**Testing:** Test systemctl enable/disable on agent
**Risk:** MEDIUM

---

### Iteration 4: PKI Management
7. Task 4.1: PKI View Component ✅
8. Task 4.2: Auto-CA Creation ✅

**Deliverable:** Complete PKI management UI
**Testing:** Create CA, verify DB storage, test auto-creation
**Risk:** MEDIUM-HIGH

---

### Iteration 5: Activity Logging
9. Task 5.1: Agent Event Logging ✅
10. Task 5.2: Gateway Activity Storage ✅
11. Task 5.3: Frontend Event Display ✅

**Deliverable:** Real-time activity monitoring for OpenVPN
**Testing:** Trigger events, verify WebSocket delivery, check activity card
**Risk:** MEDIUM

---

## Files to be Modified/Created

### Frontend (Vue Components)
- ✏️ `frontend/src/views/vpn/openvpn/OpenVPNInterfaces.vue` (MODIFY - major changes)
- ✏️ `frontend/src/components/dashboard/LiveActivityCard.vue` (MODIFY - add event types)
- ➕ `frontend/src/views/vpn/openvpn/OpenVPNPKI.vue` (CREATE - new view)
- ➕ `frontend/src/components/openvpn/CreateCAModal.vue` (CREATE - optional)
- ✏️ `frontend/src/services/openvpnApi.js` (MODIFY - add autostart function)

### Backend (Go)
- ✏️ `cmd/agent/websocket_agent_handlers.go` (MODIFY - add event logging)
- ✏️ `cmd/gateway/websocket_gateway_handlers.go` (MODIFY - handle OpenVPN events)
- ❓ `cmd/gateway/activity_repository.go` (VERIFY - check schema support)

### Routing
- ✏️ `frontend/src/router/index.js` (MODIFY - add /vpn/openvpn/pki route)

---

## Testing Strategy

### Unit Tests
- Filter logic (filteredInterfaces computed property)
- Event message generation (getActivityMessage)
- CA API integration

### Integration Tests
- Autostart toggle → Database update → systemctl command
- Create CA → Agent command → Database storage
- Interface events → Activity logging → WebSocket broadcast → UI update

### E2E Tests
1. **Autostart Flow:**
   - Navigate to OpenVPN interfaces
   - Toggle autostart on
   - Verify DB updated
   - Verify systemctl enable called
   - Reboot test: Verify interface starts on boot

2. **CA Creation Flow:**
   - Navigate to PKI view
   - Create new CA
   - Verify CA appears in list
   - Create interface with new CA
   - Verify interface uses CA

3. **Activity Flow:**
   - Start OpenVPN interface
   - Verify event appears in activity card within 1 second
   - Stop interface
   - Verify event appears
   - Filter activity by time range
   - Verify correct events shown

---

## Risk Assessment

### HIGH RISK
- **PKI Auto-Creation:** Complex logic, potential race conditions
  - Mitigation: Transaction locks, idempotency checks

- **Activity Event Race Conditions:** Multiple simultaneous events
  - Mitigation: Message queue (already implemented in LiveActivityCard)

### MEDIUM RISK
- **Autostart systemctl Permissions:** Requires sudo
  - Mitigation: Verify agent runs with correct permissions

- **Card View Performance:** Many interfaces (100+)
  - Mitigation: Virtual scrolling or pagination

### LOW RISK
- **Visual Changes:** Table header, filters, etc.
  - Mitigation: Simple rollback if issues

---

## Rollback Strategy

### Per-Feature Rollback
Each feature is independently deployable:
- Feature flags in frontend (localStorage or config)
- Backend endpoints are additive (no breaking changes)
- Database migrations are forward-compatible

### Emergency Rollback
1. Revert frontend deployment (nginx serves previous build)
2. Revert backend binaries (`make gateway && make agent`)
3. Database rollback only if schema changes (unlikely)

---

## Success Criteria

### Must Have (P0)
✅ Table header shows interface count
✅ Autostart toggle works in UI
✅ PKI view shows existing CAs
✅ Activity card shows OpenVPN events

### Should Have (P1)
✅ Card view implemented
✅ Filter box functional
✅ Edit modal matches create modal UX

### Nice to Have (P2)
✅ Auto-CA creation on first interface
✅ Advanced filters (search, multi-select)
✅ Export CA certificates from UI

---

## Timeline Estimate

### Conservative (Full Implementation)
- Iteration 1: 2-3 hours
- Iteration 2: 4-5 hours
- Iteration 3: 3-4 hours
- Iteration 4: 6-8 hours
- Iteration 5: 4-5 hours
**Total: 19-25 hours**

### Aggressive (MVP)
- Skip Card View (use table only)
- Skip advanced filters
- Basic PKI view (no auto-creation)
- Basic activity events
**Total: 10-12 hours**

---

## Open Questions for User

1. **Card View Priority:** Is card view essential or can we deliver table view first?
2. **Filter Complexity:** Do we need multi-select filters or are dropdowns sufficient?
3. **CA Auto-Creation:** Should we always create a CA, or prompt the user?
4. **Activity Retention:** How long should activity events be kept in DB?
5. **Performance Target:** What's the maximum number of OpenVPN interfaces we expect?

---

## Next Steps

1. **User Approval:** Review plan and prioritize features
2. **Database Schema Verification:** Confirm activity_events supports OpenVPN
3. **Implementation:** Start with Iteration 1 (quick wins)
4. **Incremental Deployment:** Deploy and test each iteration separately
5. **Monitoring:** Track activity event volume and performance

---

## References

### Existing Code
- `websocket_agent_openvpn_pki.go` - PKI implementation
- `openvpn_interfaces_control.go` - Control API handlers
- `LiveActivityCard.vue` - Activity display pattern
- `HandleSetOpenVPNAutostart` - Autostart backend

### External Dependencies
- Headless UI - `@headlessui/vue` for toggles and dropdowns
- Heroicons - Icons for activity events
- systemctl - Service management (already used)
- openssl - Certificate generation (already used)

---

**Plan Version:** 1.0
**Last Updated:** 2025-11-30
**Author:** Claude (Plan Mode)
