# Frontend Components

[Back to Index](README.md) | [Frontend Pages](frontend-pages.md) | [API Reference](api-reference.md)

---

## Overview

The Privycs frontend uses **162 Vue 3 components** including **49+ dialog/modal components**. All use the Composition API with HeadlessUI for accessible interactions, Heroicons for icons, and Tailwind CSS for styling.

---

## VPN Setup Wizards

### InterfaceSetupWizard.vue
**Path**: `components/interfaces/InterfaceSetupWizard.vue`
**Purpose**: Multi-step WireGuard interface creation

**Steps:**
1. Select agent (site)
2. Choose interface role (server, overlay_clients, overlay_providers, routing)
3. Configure network (name, address, port, MTU)
4. Set DNS servers
5. Configure PostUp/PostDown scripts
6. Review and create

### IPSecSetupWizardModal.vue
**Path**: `components/vpn/ipsec/IPSecSetupWizardModal.vue`
**Purpose**: Multi-step IPSec interface creation

**Steps:**
1. Basic Configuration (type, agent, overlay parent)
2. IKE Configuration (version, encryption, integrity, DH group)
3. ESP Configuration (encryption, integrity, DH group)
4. Advanced Settings (DPD, NAT traversal, fragmentation)
5. Review and Create

### OpenVPNSetupWizardModal.vue
**Path**: `components/vpn/openvpn/OpenVPNSetupWizardModal.vue`
**Purpose**: Multi-step OpenVPN interface creation

### SiteToSiteLinkWizard.vue
**Path**: `components/connectivity/SiteToSiteLinkWizard.vue`
**Purpose**: Quick site-to-site VPN link creation

**Steps:**
1. Select Sites (two agent selectors)
2. Configure Networks (NetworkSelector for each site's LAN networks)
3. Review and Deploy (progress tracking with 2s status poll)

---

## Peer Management Modals

### AddSimplePeerModal.vue
**Path**: `components/peers/AddSimplePeerModal.vue`
**Purpose**: Quick WireGuard peer creation

**Fields:**
| Field | Type | Details |
|-------|------|---------|
| Peer Name | Text input | Optional display name |
| Device Type | PeerTypeSelector | Desktop, mobile, server, etc. |
| Interface | Menu dropdown | Required, shows interface list |
| Template | Optional selector | Apply preset configuration |
| Assigned User | Optional selector | Link to user account |
| Access Duration | Duration picker | 1h/4h/8h/24h/7d/30d/permanent |
| Public Key | Textarea | Auto-generated or manual |
| Private Key | Read-only | Generated, highlighted, copyable |
| Preshared Key | Text + Generate button | Optional symmetric key |
| Peer IPs | IPv4 + IPv6 inputs | Auto-suggested from interface |
| Tunnel Type | Full/Split selector | For overlay_clients only |
| Allowed IPs | Comma-separated | Networks routed through peer |
| Bypass Networks | Multi-input | For overlay_clients only |

### AddExtendedPeerModal.vue
**Path**: `components/peers/AddExtendedPeerModal.vue`
**Purpose**: Full WireGuard peer configuration (extends Simple)

**Additional Fields:**
- Template-first mode toggle
- Endpoint (IP:port for S2S/provider)
- Persistent Keepalive (0-65535, recommended 25)
- NetworkSelector (for routing interfaces)

### WireGuardPeerEditModal.vue
**Path**: `components/peers/WireGuardPeerEditModal.vue`
**Purpose**: Edit existing peer

**Props**: `open`, `peer`, `interfaceRole`

**Editable Fields:**
- Peer Name (strict validation for overlay_providers: max 15 bytes, no special chars)
- Device Type
- Assigned User (hidden for provider interfaces)
- Tunnel Type, Interface IPs, Network Selector
- Allowed IPs, Endpoint, Persistent Keepalive
- Bypass Networks (add/remove)

### AllowedIpsGeneratorModal.vue
**Path**: `components/peers/AllowedIpsGeneratorModal.vue`
**Purpose**: CIDR subnet calculator

**Presets:**
- Full Tunnel: `0.0.0.0/0, ::/0`
- Split Tunnel (Exclude Local): Full minus RFC1918
- Comprehensive Exclusion: Full minus all private/link-local
- Server Network Only: Just server subnet

**Exclusion Library:**
- Dual-Stack: Private (RFC1918 + ULA), All Local, Loopback, Link-Local, Multicast
- IPv4-Only: Private (RFC1918), All Local
- IPv6-Only: ULA, All Local, All Special-Use

**Output Formats:** WireGuard CIDR or OpenVPN route format.

### ClientConfigDownloadModal.vue
**Path**: `components/peers/ClientConfigDownloadModal.vue`
**Purpose**: Download peer config as QR code or .conf file

### PeerTemplateModal.vue
**Path**: `components/peers/PeerTemplateModal.vue`
**Purpose**: Create/edit peer templates

---

## OpenVPN Modals

| Component | Purpose |
|-----------|---------|
| AddSimpleClientModal.vue | Quick OpenVPN client creation |
| AddExtendedClientModal.vue | Full OpenVPN client configuration |
| ClientTemplateModal.vue | OpenVPN client template management |
| OpenVPNEditModal.vue | Edit OpenVPN interface |
| OpenVPNExpertModeModal.vue | Advanced OpenVPN configuration |
| OpenVPNClientEditModal.vue | Edit OpenVPN client |

---

## IPSec Modals

| Component | Purpose |
|-----------|---------|
| AddSimpleIPSecConnectionModal.vue | Quick IPSec connection creation |
| AddExtendedIPSecConnectionModal.vue | Full IPSec connection config |
| IPSecEditModal.vue | Edit IPSec interface |
| IPSecExpertModeModal.vue | Advanced IPSec/swanctl config |
| IPSecClientEditModal.vue | Edit IPSec client |
| IPSecTemplateModal.vue | IPSec connection templates |
| AddIPSecExitModal.vue | Add IPSec overlay exit |

---

## Security Modals

### CrowdSecDeploymentModal.vue
**Path**: `components/security/CrowdSecDeploymentModal.vue`
**Purpose**: Guided CrowdSec deployment with progress streaming

**Phase 1 - Configuration:**
- LAPI URL input (default: `http://127.0.0.1:8080`)
- Machine ID input (optional)

**Phase 2 - Progress:**
- 7-step progress tracker with animated states
- WebSocket connection for live streaming
- Step status: pending, running (animate-spin), complete (check), error (x)

### SuricataDeploymentModal.vue
**Path**: `components/security/SuricataDeploymentModal.vue`
**Purpose**: Guided Suricata deployment

### SuricataAlertDetailModal.vue
**Path**: `components/security/SuricataAlertDetailModal.vue`
**Purpose**: View full Suricata alert details with raw JSON

---

## Overlay Modals

| Component | Purpose |
|-----------|---------|
| ImportProviderModal.vue | Import WireGuard VPN provider |
| ImportOpenVPNProviderModal.vue | Import OpenVPN .ovpn provider |
| LinkProviderModal.vue | Link provider to overlay interface |
| ExitPoolConfigModal.vue | Configure VPN exit pool |
| ChangeExitModal.vue | Change shield exit point |
| AddExitModal.vue | Add OpenVPN overlay exit |
| AddProviderModal.vue | Add OpenVPN provider |

---

## Service & Enrollment Modals

### CreateServiceModal.vue
**Path**: `components/services/CreateServiceModal.vue`
**Purpose**: Register internal service for DNS and health monitoring

**Fields:**
| Field | Type | Widget |
|-------|------|--------|
| Network | Required | Listbox dropdown |
| Service Name | Required | Text input |
| Protocol | Required | Listbox (TCP/UDP/HTTP/HTTPS/gRPC) |
| Internal IP | Required | IP input |
| Port | Required | Number input with spinners (1-65535) |
| DNS Hostname | Required | Text + domain suffix Listbox |
| Description | Optional | Text input |
| Health Check Type | Optional | Listbox (none/tcp/http/https/icmp) |
| Health Check Interval | Optional | Listbox (15s/30s/1m/5m) |
| Health Check Path | Conditional | Text (shown for HTTP checks) |
| Tags | Optional | Comma-separated |

### CreateTokenModal.vue
**Path**: `components/enrollment/CreateTokenModal.vue`
**Purpose**: Generate agent enrollment token

**Fields:**
| Field | Type | Widget |
|-------|------|--------|
| Label | Required | Text input |
| Location | Optional | Text input |
| Validity | Required | Menu dropdown (1h/12h/24h/7d/30d) |
| Max Uses | Required | Menu dropdown (1/5/10/100) |
| Tags | Optional | Comma-separated |

---

## Access Control Components

### DevicePostureTab.vue
**Path**: `components/access/DevicePostureTab.vue`
**Purpose**: Device compliance management

**Sections:**
1. **Posture Policies**: Table with add/edit/delete, HeadlessUI Menu for actions
2. **Device Compliance**: 3 stat cards + agent compliance table + detail modal

**Policy Dialog Fields:**
- Name (text)
- Description (text)
- Action (Listbox: warn/block/quarantine)
- Priority (stepper 0-100 with presets)
- Rules (dynamic list): check_type Listbox, operator Listbox, expected_value input

### TrafficFlowsTab.vue
**Path**: `components/access/TrafficFlowsTab.vue`
**Purpose**: Network traffic flow analysis

**Layout:**
- 4 stat cards: Total Flows, Unique Destinations, TCP, UDP
- Filter bar: Agent (Listbox), Protocol (Listbox with ICMP sub-filter), Time pills (1H/1D/1W/1M/1Y)
- 9-column sortable table with client-side pagination (20/page)
- Raw Data / Aggregated badge
- Top Destinations horizontal bar chart

---

## UI Foundation Components

### ConfirmationModal.vue
**Path**: `components/ui/ConfirmationModal.vue`
**Props**: `isOpen`, `title`, `message`, `confirmText`, `cancelText`, `variant` (danger/info)
**Events**: `confirm`, `cancel`

### DialogContainer.vue
**Path**: `components/ui/DialogContainer.vue`
**Purpose**: Global dialog system via `useDialog()` composable

### ToastContainer.vue
**Path**: `components/ui/ToastContainer.vue`
**Purpose**: Global toast notification display
**Types**: Success (green), Error (red), Warning (yellow), Info (blue)
**Features**: Auto-dismiss (configurable duration), manual close, stacked display

### TimezoneModal.vue
**Path**: `components/ui/TimezoneModal.vue`
**Purpose**: Timezone selection with geographic regions and real-time clock

---

## Chart Components

| Component | Purpose |
|-----------|---------|
| AreaLineChart.vue | Time-series area chart |
| BandwidthEChart.vue | Bandwidth visualization |
| ConnectedClientsChart.vue | Client count over time |
| DualMetricChart.vue | Two metrics comparison |
| DualRingBandwidthChart.vue | Ring-style bandwidth |
| GeoMap.vue | Geographic map with agent filter |
| InterfaceStatusHeatmap.vue | Interface status grid |
| MetricTrendChart.vue | Single metric trend |
| NetworkTrafficChart.vue | Network traffic analysis |
| PeerHandshakeDistribution.vue | Handshake timing histogram |
| PeerUptimeHeatmap.vue | Peer uptime calendar |
| StorageHistoryChart.vue | Storage usage over time |
| SystemHealthGauge.vue | CPU/memory gauge |

---

## Reusable Selection Components

### NetworkSelector.vue
Dual-panel network selector for split tunnel routing:
- Left panel: Available networks (from network catalog)
- Right panel: Selected networks
- Add/remove with arrow buttons

### PeerTypeSelector.vue
Device type selector with icons (desktop, laptop, mobile, tablet, server, router, IoT, other).

### CountryMultiSelect.vue
Multi-country selection with flag icons and search.

### BypassNetworkSelector.vue
CIDR input for bypass networks with add/remove and validation.

---

## Layout Components

### Sidebar.vue
**Path**: `components/layout/Sidebar.vue`
**Features:**
- Collapsible navigation groups
- Dynamic count badges (loaded from API)
- VPN submenu (expandable)
- WebSocket event listeners for badge updates
- Site-to-Site entry with link count badge
- Active route highlighting

### Breadcrumbs.vue
Automatic breadcrumb generation from route hierarchy.

### UserMenu.vue
User dropdown: Profile, Settings, Logout.

### LiveStatusBar.vue
Real-time connection status indicator.

### MassDeleteIndicator.vue
Bulk delete operation progress bar.

---

## Common Composables

| Composable | Purpose |
|-----------|---------|
| `useDialog()` | Global dialog state management |
| `useToast()` | Toast notification system |
| `useRoute()` / `useRouter()` | Vue Router integration |

---

## HeadlessUI Usage Patterns

### Dialog (Modal)
```vue
<TransitionRoot :show="open">
  <Dialog @close="handleClose">
    <TransitionChild><!-- backdrop --></TransitionChild>
    <DialogPanel>
      <DialogTitle>Title</DialogTitle>
      <!-- content -->
    </DialogPanel>
  </Dialog>
</TransitionRoot>
```

### Menu (Dropdown)
```vue
<Menu as="div">
  <MenuButton><!-- trigger --></MenuButton>
  <MenuItems>
    <MenuItem v-slot="{ active }">
      <!-- option -->
    </MenuItem>
  </MenuItems>
</Menu>
```

### Listbox (Select)
```vue
<Listbox v-model="selected">
  <ListboxButton>{{ selected.name }}</ListboxButton>
  <ListboxOptions>
    <ListboxOption v-for="item in items" :value="item">
      {{ item.name }}
    </ListboxOption>
  </ListboxOptions>
</Listbox>
```

### Switch (Toggle)
```vue
<Switch v-model="enabled" :class="enabled ? 'bg-primary-600' : 'bg-surface-tertiary'">
  <span :class="enabled ? 'translate-x-5' : 'translate-x-0'" />
</Switch>
```

---

## Tailwind Color Tokens

| Token | Purpose |
|-------|---------|
| `bg-surface` | Primary background |
| `bg-surface-secondary` | Card/panel background |
| `bg-surface-tertiary` | Input/inactive background |
| `text-text` | Primary text |
| `text-text-secondary` | Secondary text |
| `text-text-tertiary` | Muted text |
| `border-border` | Standard borders |
| `bg-primary-*` | Brand color (blue) |
| `text-error-*` | Error/critical (red) |
| `text-warning-*` | Warning (orange/yellow) |
| `text-success-*` | Success (green) |
| `text-info-*` | Informational (blue) |

All tokens support `dark:` prefix for dark mode.

**Severity Colors (Security Center):**
- Critical/Error: `text-error-600 dark:text-error-400`
- Warning/High: `text-warning-600 dark:text-warning-400`
- Info/Medium: `text-info-600 dark:text-info-400`
- Success/Low: `text-success-600 dark:text-success-400`
- Icon backgrounds: Always `bg-surface-secondary` (neutral), only font carries color
