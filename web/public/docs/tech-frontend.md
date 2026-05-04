# Frontend Architecture

## Stack
Vue 3.4+ (Composition API), TypeScript, Tailwind CSS, HeadlessUI, Heroicons, ECharts, Pinia, Vue Router

## Project Structure
/frontend/src/router/index.ts - 80+ routes with lazy loading
/frontend/src/config/api.js - apiRequest() wrapper with JWT injection, 401 auto-logout
/frontend/src/services/ - 39+ API service modules (interfacesApi, openvpnApi, ipsecApi, securityMetricsApi, etc.)
/frontend/src/stores/ - Pinia stores (auth.ts, uiTheme.js, chartTheme.js, massDelete.js)
/frontend/src/composables/ - 20+ composables (useWebSocket, useToast, useTheme, useRealtimeMetrics, useDialog, etc.)
/frontend/src/views/ - 101 view components
/frontend/src/components/ - 162 UI components
/frontend/src/styles/main.css - CSS component classes (card, btn-primary, subcard, modal, badge-*, etc.)

## Key Patterns
apiRequest(url, options): fetch wrapper. Auto JWT from localStorage. Query params via options.params. Body via options.data. 401 auto-logout. Blob support.
useWebSocket(): Singleton WebSocket to /ws/metrics. Auto-reconnect 5s. Heartbeat 30s. on(type, handler) subscription.
Theme system: 22 pre-built themes (11 dark, 11 light). CSS variables (--ui-sidebar, --ui-card, --ui-text*, etc.). uiTheme.js Pinia store.

## Auth Flow
Login -> JWT + refresh token. If requires_mfa -> intermediate token -> TOTP/backup/passkey verification -> final token. Tokens in localStorage. Auto-refresh on 401. 30s early logout before expiration.

## Component Categories
Layout: Sidebar.vue (dynamic badges, external link support), Breadcrumbs, UserMenu, ToastContainer
Charts: AreaLineChart, BandwidthEChart, DualMetricChart, GeoMap, PeerUptimeHeatmap, SystemHealthGauge
Modals: InterfaceSetupWizard, AddSimplePeerModal, IPSecSetupWizardModal, CrowdSecDeploymentModal, SiteToSiteLinkWizard, AllowedIpsGeneratorModal
Security: SuricataAlertDetailModal, ThreatIntelPopover, DevicePostureTab, TrafficFlowsTab

## CSS Color Tokens
primary-50..950, surface/surface-secondary/surface-hover, text/text-secondary/text-tertiary, border/border-secondary, error-*, warning-*, success-*, info-*. All via CSS custom properties for dark/light mode.

## Build
Vite with code splitting: vendor (vue, vue-router, pinia), ui (headlessui, heroicons), leaflet, date-utils. Output: hashed filenames for cache busting.

## Design Token Discipline

The frontend uses semantic colour tokens, not raw Tailwind palette
classes. The pre-commit hook enforces this.

| Don't write | Write instead | Why |
|---|---|---|
| `bg-emerald-500` | `bg-success-500` | Wins on theme switch; the palette is remapped by the theme layer. |
| `bg-blue-600` | `bg-primary-600` or `bg-info-600` | `primary` is the brand colour, `info` is the neutral-blue informational token. Pick by intent. |
| `bg-red-500` | `bg-error-500` or `bg-danger-500` | `error` for validation/state failures, `danger` for destructive actions. |
| `bg-amber-500` | `bg-warning-500` | Same reason. |

The mapping covers `-50` through `-950` for each semantic family
(`success`, `info`, `error`, `danger`, `warning`, `primary`, plus
neutral `surface`, `text`, `border`). Pre-commit checks staged
`.vue` and `.css` files for accidental palette references and
fails the commit with a `gofmt`-style suggestion.

## Mobile Responsiveness Rules

Several pages were reviewed for phone-sized screens in the
v0.8.1.146 through v0.8.1.150 range. Concrete patterns adopted:

- **Stacked rows over horizontal tables** below the `md` breakpoint.
  Domain Routing test results, peer lists, and audit log rows fold
  the columns into vertical labels at small widths.
- **Action overflow menu** when more than two actions per row would
  push controls off-screen. Heroicons `EllipsisVerticalIcon`
  triggers a HeadlessUI `Menu`.
- **Drawer sidebar** on phones. The `Sidebar.vue` component swaps
  between fixed-side and drawer-overlay modes via a CSS-only media
  query plus a `Teleport` portal for the overlay.
- **No `body { overflow: hidden }` while a modal is open.** That
  pattern broke iPhone tap events in v0.8.1.149 because Safari fires
  synthetic taps that depend on scroll handling. Modals now manage
  scroll containment via the dialog itself.

## Shared Peer-Edit Modal Pattern

`WireGuardPeerEditModal.vue` is the canonical edit surface for
WireGuard peers and is opened from two places:

1. The protocol-specific page at `/vpn/wireguard/peers/exitpoints`
   (calls the modal directly with a `peer` from the locally fetched
   list).
2. The unified exit-point view at `/vpn/unified/exits`. The unified
   view fetches the full peer record from `GET /api/v1/peers/{id}`
   and hands it to the same modal, plus an `interfaceRole` prop for
   role-aware sections (overlay\_clients vs overlay\_providers vs
   routing).

The unified view also enriches the peer with `country_code` from
the `unified_provider_exits` row before opening the modal, because
geolocation lives in a separate pipeline and isn't on
`wireguard_peers`. This is a deliberate split: the modal renders
only what it sees, the call-site supplies the join.

## Nested-Modal Cascade Fix (Structural Rule)

When a parent modal needs to open a nested action modal (e.g. the
`AllowedIpsGenerator` from a peer-create modal, or the Push Routes
Calculator from an OpenVPN client modal), the nested modal **must**
be a child of the parent's `<DialogPanel>` in the template, not a
sibling of the parent's `<Dialog>` block.

If you place it as a sibling, HeadlessUI's outside-click detection
walks the DOM upwards from the click target and finds the parent's
panel does not contain the nested panel — it reads the click as
"outside the parent" and dismisses the parent dialog along with
the nested one. The fix is purely structural: nest the markup so
the parent's panel `contains()` the nested panel in DOM terms.

Defensive workarounds (`.stop` modifiers, document-level capture-
phase listeners, Teleport with DialogOverlay wrappers) all fail
under different conditions because they don't change what the
outside-click check actually walks. The structural fix is the only
durable answer; v0.8.1.170 applied it across all seven affected
parent modals.
