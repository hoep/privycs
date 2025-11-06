# Kill Switch Frontend Integration Strategy (Task 3.2)

**Version:** 0.7.1.48
**Datum:** 06. November 2025
**Status:** Planning Phase
**Priorität:** HIGH (Privacy Feature)

---

## Übersicht

Vollständige Frontend-Integration für Kill Switch mit Vue 3 Composition API, Tailwind CSS und reaktiven WebSocket-Updates. Die Integration erfolgt in bestehende Interface-Settings und bietet eine intuitive Benutzeroberfläche für Kill Switch Management mit Whitelist/Blacklist-Verwaltung.

---

## 1. Komponenten-Architektur

### 1.1 Neue Vue-Komponenten

#### **KillSwitchToggle.vue** (Primary Component)
- **Zweck:** Haupt-Toggle für Kill Switch Enable/Disable mit Mode-Auswahl
- **Location:** `/frontend/src/components/vpn/KillSwitchToggle.vue`
- **Features:**
  - Toggle Switch (Enabled/Disabled)
  - Mode Selector (Strict/Relaxed/Custom)
  - Real-time Status Indicator
  - WebSocket Live Updates
  - Enable/Disable Confirmation Dialog
  - Mode-spezifische Descriptions

**UI Layout:**
```
┌──────────────────────────────────────────┐
│  Kill Switch                             │
│  ┌──────────────────────────────────┐   │
│  │ [●●●●●○] Enabled                 │   │
│  └──────────────────────────────────┘   │
│                                          │
│  Mode: ┌──────────┐                     │
│        │ Strict ▼ │                     │
│        └──────────┘                     │
│                                          │
│  ℹ Strict: Block all non-VPN traffic    │
│                                          │
│  Status: [●] Active - 5 rules applied   │
└──────────────────────────────────────────┘
```

#### **WhitelistManager.vue** (Subnet Management)
- **Zweck:** Verwaltung von allowed_subnets und blocked_subnets
- **Location:** `/frontend/src/components/vpn/WhitelistManager.vue`
- **Features:**
  - Subnet List mit Add/Remove Actions
  - CIDR Validation
  - Subnet Categories (LAN, Loopback, Custom)
  - Bulk Add Support
  - Import/Export Subnet Lists

**UI Layout:**
```
┌──────────────────────────────────────────┐
│  Whitelist (Allowed Subnets)            │
│  ┌──────────────────────────────────┐   │
│  │ + Add Subnet                     │   │
│  └──────────────────────────────────┘   │
│                                          │
│  ● 192.168.1.0/24   [LAN]      [×]      │
│  ● 10.0.0.0/8       [Private]  [×]      │
│  ● 172.16.0.0/12    [Custom]   [×]      │
│                                          │
│  Blacklist (Blocked Subnets)            │
│  ┌──────────────────────────────────┐   │
│  │ + Add Blocked Subnet             │   │
│  └──────────────────────────────────┘   │
│                                          │
│  ● 203.0.113.0/24   [Test]     [×]      │
└──────────────────────────────────────────┘
```

#### **KillSwitchAdvancedSettings.vue** (Optional)
- **Zweck:** Advanced Configuration (DNS, Ports, Auto-Reconnect)
- **Location:** `/frontend/src/components/vpn/KillSwitchAdvancedSettings.vue`
- **Features:**
  - DNS Server Configuration
  - Port Whitelist/Blacklist
  - Leak Protection Settings (DNS/IPv6/WebRTC)
  - Auto-Reconnect Configuration
  - Rules Count Display

### 1.2 Integration in Bestehende Views

#### **InterfaceDetail.vue** (Modification)
- **Location:** `/frontend/src/views/servers/InterfaceDetail.vue`
- **Integration:**
  - Neuer Tab "Kill Switch" in der Interface-Detail-View
  - Status-Badge im Interface-Header (wenn enabled)
  - Quick-Toggle im Action-Menu

**Modified Layout:**
```
┌──────────────────────────────────────────┐
│ Interface: wg0  [Kill Switch: Enabled]  │
│                                          │
│ [Overview] [Peers] [Kill Switch] [...]  │
│                                          │
│ ┌──────────────────────────────────┐   │
│ │ <KillSwitchToggle />             │   │
│ │                                  │   │
│ │ <WhitelistManager />             │   │
│ │                                  │   │
│ │ <KillSwitchAdvancedSettings />   │   │
│ └──────────────────────────────────┘   │
└──────────────────────────────────────────┘
```

#### **InterfaceSettings.vue** (Modification)
- **Location:** `/frontend/src/views/vpn/InterfaceSettings.vue`
- **Integration:**
  - Kill Switch Section in Settings
  - Quick Enable/Disable Toggle
  - Link zu Advanced Settings

---

## 2. API Integration Layer

### 2.1 API Service

#### **killSwitchApi.js** (New)
- **Location:** `/frontend/src/services/killSwitchApi.js`
- **Funktionen:**
```javascript
// CRUD Operations
createKillSwitch(interfaceId, config)
getKillSwitch(interfaceId)
updateKillSwitch(interfaceId, config)
deleteKillSwitch(interfaceId)
listKillSwitches()

// Actions
enableKillSwitch(interfaceId)
disableKillSwitch(interfaceId)

// Whitelist Management
addWhitelistSubnet(interfaceId, subnet)
removeWhitelistSubnet(interfaceId, subnet)

// Blacklist Management
addBlacklistSubnet(interfaceId, subnet)
removeBlacklistSubnet(interfaceId, subnet)
```

**Implementation:**
```javascript
import axios from 'axios'

const API_BASE = '/api/v1/kill-switch'

export const killSwitchApi = {
  async createKillSwitch(interfaceId, config) {
    const response = await axios.post(API_BASE, {
      interface_id: interfaceId,
      ...config
    })
    return response.data
  },

  async getKillSwitch(interfaceId) {
    const response = await axios.get(`${API_BASE}/${interfaceId}`)
    return response.data.config
  },

  async enableKillSwitch(interfaceId) {
    const response = await axios.post(`${API_BASE}/${interfaceId}/enable`)
    return response.data
  },

  async disableKillSwitch(interfaceId) {
    const response = await axios.post(`${API_BASE}/${interfaceId}/disable`)
    return response.data
  },

  async addWhitelistSubnet(interfaceId, subnet) {
    const response = await axios.post(
      `${API_BASE}/${interfaceId}/whitelist/subnet`,
      { subnet }
    )
    return response.data
  },

  async removeWhitelistSubnet(interfaceId, subnet) {
    const response = await axios.delete(
      `${API_BASE}/${interfaceId}/whitelist/subnet`,
      { data: { subnet } }
    )
    return response.data
  },

  // ... weitere Funktionen
}
```

### 2.2 Pinia Store (State Management)

#### **killSwitchStore.js** (New)
- **Location:** `/frontend/src/stores/killSwitchStore.js`
- **State Management:**
```javascript
import { defineStore } from 'pinia'
import { killSwitchApi } from '@/services/killSwitchApi'

export const useKillSwitchStore = defineStore('killSwitch', {
  state: () => ({
    configs: {},           // { interfaceId: config }
    loading: false,
    error: null,
    activeCommands: []     // WebSocket command tracking
  }),

  getters: {
    getConfigByInterface: (state) => (interfaceId) => {
      return state.configs[interfaceId]
    },
    isEnabled: (state) => (interfaceId) => {
      return state.configs[interfaceId]?.enabled || false
    },
    isActive: (state) => (interfaceId) => {
      return state.configs[interfaceId]?.active || false
    }
  },

  actions: {
    async fetchConfig(interfaceId) {
      this.loading = true
      try {
        const config = await killSwitchApi.getKillSwitch(interfaceId)
        this.configs[interfaceId] = config
      } catch (error) {
        this.error = error.message
      } finally {
        this.loading = false
      }
    },

    async enableKillSwitch(interfaceId) {
      this.loading = true
      try {
        const response = await killSwitchApi.enableKillSwitch(interfaceId)
        this.configs[interfaceId] = response.config
        return response
      } catch (error) {
        this.error = error.message
        throw error
      } finally {
        this.loading = false
      }
    },

    // WebSocket update handler
    handleWebSocketUpdate(data) {
      if (data.type === 'command_completed' &&
          data.command_type?.startsWith('killswitch.')) {
        const interfaceId = data.payload?.interface_id
        if (interfaceId) {
          this.fetchConfig(interfaceId) // Refresh config
        }
      }
    },

    // ... weitere Actions
  }
})
```

---

## 3. WebSocket Integration

### 3.1 Real-time Updates

**Implementierung:**
```javascript
// In WebSocket Service
const ws = new WebSocket('ws://localhost:8080/ws')

ws.onmessage = (event) => {
  const data = JSON.parse(event.data)

  if (data.type === 'command_completed') {
    const commandType = data.command_type

    if (commandType === 'killswitch.enable' ||
        commandType === 'killswitch.disable' ||
        commandType === 'killswitch.update') {

      // Update Kill Switch Store
      const killSwitchStore = useKillSwitchStore()
      killSwitchStore.handleWebSocketUpdate(data)

      // Show Toast Notification
      const toastStore = useToastStore()
      toastStore.addToast({
        type: data.success ? 'success' : 'error',
        message: `Kill Switch ${commandType.split('.')[1]}: ${data.message}`,
        duration: 5000
      })
    }
  }
}
```

### 3.2 Command Status Tracking

**Visual Feedback während Command Execution:**
```
┌──────────────────────────────────────────┐
│  Kill Switch                             │
│  ┌──────────────────────────────────┐   │
│  │ [●●●●●●] Enabling...             │   │
│  │ ⌛ Command sent, waiting for      │   │
│  │    agent acknowledgment...        │   │
│  └──────────────────────────────────┘   │
└──────────────────────────────────────────┘
```

---

## 4. UI/UX Design Patterns

### 4.1 Tailwind Components

**Toggle Switch:**
```vue
<template>
  <div class="flex items-center justify-between">
    <div>
      <h3 class="text-lg font-medium">Kill Switch</h3>
      <p class="text-sm text-gray-500">Block all traffic when VPN disconnects</p>
    </div>
    <button
      @click="toggle"
      :class="[
        'relative inline-flex h-6 w-11 items-center rounded-full transition-colors',
        enabled ? 'bg-green-600' : 'bg-gray-200'
      ]"
    >
      <span
        :class="[
          'inline-block h-4 w-4 transform rounded-full bg-white transition-transform',
          enabled ? 'translate-x-6' : 'translate-x-1'
        ]"
      />
    </button>
  </div>
</template>
```

**Mode Selector:**
```vue
<select
  v-model="mode"
  class="block w-full rounded-md border-gray-300 shadow-sm focus:border-blue-500 focus:ring-blue-500"
>
  <option value="strict">Strict - Block all non-VPN traffic</option>
  <option value="relaxed">Relaxed - Allow LAN and loopback</option>
  <option value="custom">Custom - User-defined rules</option>
</select>
```

**Status Badge:**
```vue
<span
  :class="[
    'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
    isActive ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'
  ]"
>
  <span :class="['mr-1.5 h-2 w-2 rounded-full', isActive ? 'bg-green-400' : 'bg-gray-400']" />
  {{ isActive ? 'Active' : 'Inactive' }}
</span>
```

### 4.2 Confirmation Dialogs

**Enable Kill Switch Warnung:**
```vue
<ConfirmDialog
  title="Enable Kill Switch?"
  message="This will block all non-VPN traffic. Your internet connection will be interrupted if the VPN disconnects."
  confirmText="Enable"
  confirmColor="green"
  @confirm="enableKillSwitch"
  @cancel="cancelEnable"
/>
```

**Disable Kill Switch Warnung:**
```vue
<ConfirmDialog
  title="Disable Kill Switch?"
  message="Your traffic will no longer be protected if the VPN disconnects. Continue?"
  confirmText="Disable"
  confirmColor="red"
  @confirm="disableKillSwitch"
  @cancel="cancelDisable"
/>
```

### 4.3 Validation & Error Handling

**CIDR Subnet Validation:**
```javascript
const validateCIDR = (subnet) => {
  const cidrRegex = /^(\d{1,3}\.){3}\d{1,3}\/\d{1,2}$/
  if (!cidrRegex.test(subnet)) {
    return 'Invalid CIDR notation (e.g., 192.168.1.0/24)'
  }

  const [ip, mask] = subnet.split('/')
  const octets = ip.split('.').map(Number)

  if (octets.some(octet => octet < 0 || octet > 255)) {
    return 'Invalid IP address range'
  }

  const maskNum = parseInt(mask)
  if (maskNum < 0 || maskNum > 32) {
    return 'Invalid subnet mask (0-32)'
  }

  return null // Valid
}
```

**Error Toast Notifications:**
```javascript
const handleApiError = (error) => {
  const toastStore = useToastStore()

  if (error.response) {
    toastStore.addToast({
      type: 'error',
      message: error.response.data.error || 'API request failed',
      duration: 5000
    })
  } else if (error.request) {
    toastStore.addToast({
      type: 'error',
      message: 'No response from server',
      duration: 5000
    })
  } else {
    toastStore.addToast({
      type: 'error',
      message: error.message,
      duration: 5000
    })
  }
}
```

---

## 5. Implementation Roadmap

### Phase 1: Core Components (1 Day)
1. **KillSwitchToggle.vue erstellen**
   - Basic Toggle UI
   - Mode Selector
   - Enable/Disable Actions
   - Loading States

2. **API Service Layer**
   - killSwitchApi.js implementieren
   - Error Handling
   - Request/Response Transformation

3. **Pinia Store**
   - killSwitchStore.js erstellen
   - State Management
   - Actions für CRUD

### Phase 2: Whitelist Management (0.5 Days)
1. **WhitelistManager.vue erstellen**
   - Subnet List UI
   - Add/Remove Funktionen
   - CIDR Validation
   - Categories

2. **Blacklist Support**
   - Blocked Subnets UI
   - Add/Remove Funktionen

### Phase 3: Integration (0.5 Days)
1. **InterfaceDetail.vue Integration**
   - Kill Switch Tab hinzufügen
   - Status Badge im Header
   - Quick Actions

2. **WebSocket Updates**
   - Command Status Tracking
   - Real-time Config Updates
   - Toast Notifications

### Phase 4: Testing & Polish (0.5 Day - optional)
1. **Unit Tests**
   - Component Tests mit Vitest
   - API Service Tests
   - Store Tests

2. **E2E Tests**
   - Enable/Disable Flow
   - Whitelist Management Flow

3. **UI Polish**
   - Animations
   - Error States
   - Loading Skeletons

---

## 6. File Structure

```
frontend/
├── src/
│   ├── components/
│   │   └── vpn/
│   │       ├── KillSwitchToggle.vue          (NEW - ~250 lines)
│   │       ├── WhitelistManager.vue          (NEW - ~300 lines)
│   │       └── KillSwitchAdvancedSettings.vue (NEW - ~200 lines)
│   │
│   ├── services/
│   │   └── killSwitchApi.js                  (NEW - ~200 lines)
│   │
│   ├── stores/
│   │   └── killSwitchStore.js                (NEW - ~150 lines)
│   │
│   └── views/
│       └── servers/
│           ├── InterfaceDetail.vue           (MODIFY - add Kill Switch tab)
│           └── InterfaceSettings.vue         (MODIFY - add Kill Switch section)
```

**Total Estimated Lines:**
- 3 neue Vue Components: ~750 lines
- 1 API Service: ~200 lines
- 1 Pinia Store: ~150 lines
- 2 View Modifications: ~100 lines
- **Total: ~1,200 lines** neue/modifizierte Frontend-Code

---

## 7. Testing Strategy

### 7.1 Component Tests (Vitest)

```javascript
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import KillSwitchToggle from '@/components/vpn/KillSwitchToggle.vue'

describe('KillSwitchToggle', () => {
  it('renders enabled state correctly', () => {
    const wrapper = mount(KillSwitchToggle, {
      props: {
        enabled: true,
        mode: 'strict'
      }
    })

    expect(wrapper.find('.bg-green-600').exists()).toBe(true)
    expect(wrapper.text()).toContain('Enabled')
  })

  it('calls enable action on toggle', async () => {
    const enableSpy = vi.fn()
    const wrapper = mount(KillSwitchToggle, {
      props: { enabled: false },
      global: {
        mocks: {
          killSwitchApi: { enableKillSwitch: enableSpy }
        }
      }
    })

    await wrapper.find('button').trigger('click')
    expect(enableSpy).toHaveBeenCalledOnce()
  })
})
```

### 7.2 API Service Tests

```javascript
import { describe, it, expect, vi } from 'vitest'
import { killSwitchApi } from '@/services/killSwitchApi'
import axios from 'axios'

vi.mock('axios')

describe('killSwitchApi', () => {
  it('enables kill switch', async () => {
    const mockResponse = { data: { success: true, config: { enabled: true } } }
    axios.post.mockResolvedValue(mockResponse)

    const result = await killSwitchApi.enableKillSwitch('interface-123')

    expect(axios.post).toHaveBeenCalledWith('/api/v1/kill-switch/interface-123/enable')
    expect(result.success).toBe(true)
  })
})
```

---

## 8. Security Considerations

### 8.1 Admin-Only Access

**Route Guards:**
```javascript
// In router/index.js
{
  path: '/interfaces/:id/kill-switch',
  component: InterfaceKillSwitch,
  meta: { requiresAuth: true, requiresAdmin: true }
}
```

**Component-Level Checks:**
```vue
<template>
  <div v-if="userStore.isAdmin">
    <KillSwitchToggle />
  </div>
  <div v-else>
    <p>Kill Switch management requires admin privileges.</p>
  </div>
</template>
```

### 8.2 CSRF Protection

**Axios Interceptors:**
```javascript
axios.interceptors.request.use((config) => {
  const token = localStorage.getItem('auth_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
```

---

## 9. Dependencies

**Bereits vorhanden (keine neuen Dependencies):**
- Vue 3.4+
- Pinia (State Management)
- Axios (HTTP Client)
- Tailwind CSS (Styling)
- Heroicons (Icons)
- vue-router (Routing)

**Optional (für Tests):**
- Vitest (Unit Testing)
- @vue/test-utils (Component Testing)

---

## 10. Timeline & Deliverables

### Day 1: Core Implementation
- ✅ KillSwitchToggle.vue (Basic)
- ✅ killSwitchApi.js (Complete)
- ✅ killSwitchStore.js (Complete)
- ✅ InterfaceDetail.vue Integration

### Day 2: Whitelist & Polish
- ✅ WhitelistManager.vue (Complete)
- ✅ Advanced Settings (Optional)
- ✅ WebSocket Integration
- ✅ Error Handling & Validation
- ✅ UI Polish & Animations

**Total Estimated Time:** 2 Days

---

## 11. Rollout Strategy

### Phase 1: Internal Testing
- Deploy auf Test-Umgebung
- Funktionale Tests mit allen 3 Modi
- Whitelist/Blacklist Tests
- WebSocket Command Tests

### Phase 2: Admin Beta
- Freigabe für Admin-User
- Feedback Collection
- Bug Fixes

### Phase 3: Production Release
- Deployment auf Production
- Monitoring & Logging
- User Documentation

---

## Zusammenfassung

Die Kill Switch Frontend-Integration erweitert die bestehende Interface-Management-UI um eine vollständige Kill Switch-Verwaltung mit:

✅ **3 neue Vue Components** (Toggle, Whitelist Manager, Advanced Settings)
✅ **API Service Layer** mit vollständiger Backend-Integration
✅ **Pinia Store** für zentrales State Management
✅ **WebSocket Integration** für Real-time Updates
✅ **CIDR Validation** für Subnet-Management
✅ **Confirmation Dialogs** für kritische Aktionen
✅ **Error Handling** mit Toast Notifications
✅ **Admin-Only Access** mit Route Guards

**Total Estimated Effort:** 2 Tage
**Total Code Volume:** ~1,200 Zeilen Frontend-Code
**Dependencies:** Keine neuen (alles bereits vorhanden)

Die Implementierung folgt Vue 3 Best Practices, Tailwind Design Patterns und integriert sich nahtlos in die bestehende Privycs UI-Architektur.
