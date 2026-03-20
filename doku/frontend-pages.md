# Frontend Pages

[Back to Index](README.md) | [Overview](overview.md) | [Frontend Components](frontend-components.md) | [API Reference](api-reference.md)

---

## Navigation Structure

The sidebar navigation (Sidebar.vue) organizes pages into groups with dynamic count badges.

```
Dashboard
Sites
  |-- Overview (Site Health, Enrollment)
VPN
  |-- Overview
  |-- Active Shields
  |-- WireGuard
  |     |-- Interfaces
  |     |-- Peers (Clients, Connect, Exit Points, Geo, Templates)
  |-- OpenVPN
  |     |-- Interfaces
  |     |-- Clients (Overview, Exit Points, Geo, Templates)
  |     |-- PKI
  |-- IPSec
  |     |-- Interfaces
  |     |-- Clients (Overview, Exit Points, Geo, Templates)
  |-- Unified
  |     |-- Interfaces
  |     |-- Connections (Overview, Connect, Templates, Site-to-Site)
  |     |-- Exit Points
  |     |-- Certificates (CAs, List)
Users (Users, Groups, Devices)
Access Control (Network Access, Firewall, Topology, Device Posture, Traffic Flows)
Connectivity
  |-- Networks
  |-- Network Groups
  |-- Route Templates
  |-- Agent Groups
  |-- Route Assignments
  |-- Domain Routing
  |-- Service Discovery
  |-- Site-to-Site
Web Access
Security (Metrics, Bans, Intrusion, Analytics, Audit, Geo)
Alerts
Analytics (Security, Network, VPN, Peers, Fragmentation)
Maintenance (Aggregation, Database, Backup)
Tools
  |-- Subnet Calculator
Documentation
Settings (SSL, System, OAuth, Email, Tools, Data Retention, DNS, Threat Intel,
          Maintenance, Updates, NAT Traversal, Web Access, Compliance)
```

---

## Authentication Pages

### Login (`/login`)
**File**: `views/auth/LoginView.vue`
- Email/password form
- OAuth provider buttons (Google, GitHub, Microsoft)
- WebAuthn/Passkey option
- MFA challenge (TOTP) when required
- "Forgot password" link
- Registration link

### Register (`/register`)
**File**: `views/auth/RegisterView.vue`
- Name, email, password form
- Terms acceptance
- OAuth registration option

### Forgot Password (`/forgot-password`)
**File**: `views/auth/ForgotPasswordView.vue`
- Email-based password reset flow

### OAuth Callback (`/oauth/callback`)
**File**: `views/auth/OAuthCallbackView.vue`
- Handles OAuth provider redirects
- Token exchange and session creation

---

## Dashboard (`/dashboard`)

**File**: `views/DashboardView.vue`

**Layout:**
- 4 stat cards (Sites Health, VPN Status, Traffic 24h, Alerts)
- Sites breakdown: Healthy / Degraded / Connected counts
- Mini latency chart with per-agent lines
- Key averages: Latency, CPU, Memory
- VPN breakdown: WireGuard / OpenVPN / IPSec counts
- Real-time WebSocket updates
- Refresh button

---

## Sites (`/sites/:tab`)

**File**: `views/ServersView.vue`

### Overview Tab
- Site health summary cards
- VPN status aggregation
- Traffic metrics (24h)
- Uptime information

### Site Health Tab
- Ranking table with per-agent: latency chart, CPU, memory
- Color-coded health indicators

### Enrollment Tab
- Create enrollment token button
- Token list with usage tracking
- Install command display
- QR code for mobile enrollment

---

## Site Detail (`/sites/:serverId`)

**File**: `views/servers/ServerDetailView.vue`

**Header:**
- Breadcrumb navigation
- Server hostname + ID
- Status indicator (animated dot)
- Action menu (dropdown)
- Quick stats: Public IPv4, IPv6, FQDN, Endpoint preference

**Sub-routes (14 configuration tabs):**
See [Settings & Configuration - Per-Agent Configuration](settings-configuration.md#per-agent-configuration).

---

## VPN Pages

### VPN Overview (`/vpn`)
**File**: `views/vpn/VPNOverview.vue`
- Total Connections, Healthy Exits, Total Interfaces, Traffic (24h)
- Protocol breakdown stats

### Active Shields (`/vpn/active-shields`)
**File**: `views/vpn/ActiveShields.vue`
- Geographic map of client-to-exit connections
- Per-exit bandwidth and latency
- Connection health status

### WireGuard Interfaces (`/vpn/wireguard/interfaces`)
**File**: `views/InterfacesView.vue`
- Stats: Total, Active, Total Peers, Connected Peers
- Create dropdown: Setup Wizard / Expert Mode
- Interface list with status indicators

### WireGuard Peers (`/vpn/wireguard/peers/:tab`)
**File**: `views/PeersView.vue`
- Tabs: Standard Clients, Connect, Exit Points, Geo, Templates
- Add dropdown: Simple / Manual / From Template
- Peer table with edit/delete actions
- Client config download (QR code, .conf)

### OpenVPN Interfaces (`/vpn/openvpn/interfaces`)
**File**: `views/vpn/openvpn/OpenVPNInterfaces.vue`
- Stats: Total, Active, Total Clients, Connected
- Create interface button

### OpenVPN Clients (`/vpn/openvpn/clients/:tab`)
**File**: `views/vpn/openvpn/OpenVPNClients.vue`
- Tabs: Overview, Exit Points, Geo, Templates
- Client list with status

### OpenVPN PKI (`/vpn/openvpn/pki`)
**File**: `views/vpn/openvpn/OpenVPNPKI.vue`
- CA list and management
- Certificate lifecycle

### IPSec Interfaces (`/vpn/ipsec/interfaces`)
**File**: `views/vpn/ipsec/IPSecInterfaces.vue`
- Create menu: Road Warrior, Site-to-Site, Overlay Exit
- Interface list with health

### IPSec Clients (`/vpn/ipsec/clients/:tab`)
**File**: `views/vpn/ipsec/IPSecClients.vue`
- Tabs: Overview, Exit Points, Geo, Templates

### Unified Interfaces (`/vpn/unified/interfaces`)
**File**: `views/vpn/unified/UnifiedInterfacesView.vue`
- Combined WG + OpenVPN + IPSec view
- Protocol filtering

### Unified Connections (`/vpn/unified/connections/:tab`)
**File**: `views/vpn/unified/UnifiedConnectionsView.vue`
- Tabs: Overview, Connect, Templates, Site-to-Site
- Multi-protocol connection list

### Unified Exit Points (`/vpn/unified/exits`)
**File**: `views/vpn/unified/UnifiedExitPointsView.vue`
- Combined overlay exits across protocols

### Unified Certificates (`/vpn/certificates/:tab`)
**File**: `views/vpn/certificates/UnifiedCertificatesView.vue`
- Tabs: CAs, List
- Combined OpenVPN + IPSec certificates

---

## Users (`/users/:tab`)

**File**: `views/UsersView.vue`

### Users Tab
- Stats: Total Users, Active, Admins, Pending
- Add User button
- User table: name, email, role, status, last login
- Edit/delete actions

### User Groups Tab
- Create Group button
- Group list with member counts
- Group CRUD operations

### Devices Tab
- Device enrollment list
- Device type, status, last seen
- Device management

---

## Access Control (`/access-control/:tab`)

**File**: `views/AccessControlView.vue`

### Network Access Tab
- Access control matrix (users x resources)
- Grant/revoke access

### Firewall Rules Tab
- Per-agent firewall rules
- Add/edit/delete rules

### Access Topology Tab
- Network topology visualization
- Agent interconnections

### Device Posture Tab
- See [Security Features - Device Posture](security-features.md#device-posture-checks)

### Traffic Flows Tab
- See [Security Features - Traffic Flow Logging](security-features.md#traffic-flow-logging)

---

## Security Center (`/security/:tab`)

**File**: `views/SecurityView.vue`

See [Security Features - Security Center](security-features.md#security-center).

Global agent filter dropdown applies to all 6 tabs.

---

## Alerts (`/alerts`)

**File**: `views/AlertsView.vue`

See [Monitoring & Analytics - Alerts](monitoring-analytics.md#alerts).

---

## Analytics (`/analytics/:tab`)

**File**: `views/AnalyticsView.vue`

See [Monitoring & Analytics - Analytics](monitoring-analytics.md#analytics).

---

## Connectivity Pages

| Route | File | Purpose |
|-------|------|---------|
| `/connectivity/networks` | `views/connectivity/NetworksView.vue` | Network catalog |
| `/connectivity/network-groups` | `views/connectivity/NetworkGroupsView.vue` | Network groups |
| `/connectivity/templates` | `views/connectivity/RouteTemplatesView.vue` | Route templates |
| `/connectivity/groups` | `views/connectivity/AgentGroupsView.vue` | Agent groups |
| `/connectivity/assignments` | `views/connectivity/RouteAssignmentsView.vue` | Route assignments |
| `/connectivity/domain-routing` | `views/connectivity/DomainRoutingView.vue` | Domain routing |
| `/connectivity/services` | `views/connectivity/ServiceDiscoveryView.vue` | Service discovery |
| `/connectivity/site-to-site` | `views/connectivity/SiteToSiteView.vue` | Site-to-site links |

---

## Overlay Providers (`/overlay/providers`)

**File**: `views/overlay/OverlayProvidersUnified.vue`

Unified view for managing WireGuard and OpenVPN overlay providers:
- Import provider configurations
- Link providers to overlay interfaces
- Configure exit pools
- Monitor exit health

---

## Web Access (`/web-access`)

**File**: `views/WebAccessView.vue`

See [Web Access](web-access.md).

---

## Maintenance (`/maintenance/:tab`)

**File**: `views/maintenance/MaintenanceView.vue`

### Aggregation Tab
- Aggregation job status
- Manual trigger
- Job history

### Database Tab
- Table sizes
- Vacuum/analyze operations
- Index management

### Backup Tab
- Agent backup management
- Backup/restore operations

---

## Tools

### Subnet Calculator (`/tools/subnet-calculator`)
**File**: `views/tools/SubnetCalculatorView.vue`
- CIDR input
- Subnet mask, network address, broadcast, host range
- Host count calculation

---

## Settings (`/settings`)

**File**: `views/SettingsViewNew.vue` (layout with nested routes)

See [Settings & Configuration](settings-configuration.md).

---

## Error Pages

| Route | File | Purpose |
|-------|------|---------|
| `/403` | `views/errors/ForbiddenView.vue` | Access denied |
| `/404` | `views/errors/NotFoundView.vue` | Page not found |

---

## Common UI Patterns

### Stat Cards
Most pages open with 3-4 stat cards showing key metrics. Severity-colored stat cards use font color for severity indication (not background).

### Tab Navigation
Multi-tab pages use URL-based tab selection (`:tab` route param) for bookmarkable tabs.

### Table Pattern
- Search/filter bar
- Sortable column headers
- Pagination (client-side, typically 20 per page)
- Action buttons per row (edit, delete, view)

### Modal Pattern
- HeadlessUI Dialog + TransitionRoot for smooth transitions
- Form validation with error messages
- Loading states during API calls
- Toast notifications on success/error

### Refresh Pattern
- Manual refresh button (ArrowPathIcon with animate-spin)
- `Promise.allSettled` with 5s safety timeout prevents spinner hang
- Stats reset before re-aggregation

### Real-Time Updates
- WebSocket events trigger UI updates
- Custom events (`web-access-changed`, etc.) for cross-component communication
- Animated status dots for live indicators
