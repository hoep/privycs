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
