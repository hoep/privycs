<template>
  <div class="min-h-screen">
    <div>
      <!-- Header -->
      <div class="phead">
        <div>
          <span class="k">[ SECURITY ALERTS ]</span>
          <h1>Security Alerts</h1>
          <p class="sub">Real-time security alerts across all agents.</p>
        </div>
        <div class="phact" style="gap:12px;flex-wrap:wrap">
          <!-- Severity legend (clickable filter) -->
          <span class="sev-legend">
            <i
              v-for="sev in ['critical', 'high', 'medium', 'low']"
              :key="sev"
              :class="[sev === 'critical' ? 'crit' : sev === 'medium' ? 'med' : sev, { off: !selectedSeverities.includes(sev) }]"
              @click="toggleSeverity(sev)"
            >{{ sev.charAt(0).toUpperCase() + sev.slice(1) }}</i>
          </span>

          <!-- Time range -->
          <div class="timeseg">
            <button
              v-for="range in timeRanges"
              :key="range.value"
              :class="{ on: selectedTimeRange === range.value }"
              @click="selectTimeRange(range.value)"
            >{{ range.label }}</button>
          </div>

          <!-- Agent filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="allagents">
              <ServerIcon class="h-3.5 w-3.5" style="color:var(--fg-4)" />
              {{ selectedAgentId ? getAgentName(selectedAgentId) : 'All Agents' }}
              <ChevronDownIcon class="h-3.5 w-3.5" style="color:var(--fg-4)" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-20 mt-2 w-64 origin-top-right dx-menu max-h-72 overflow-y-auto">
                <MenuItem v-slot="{ active }">
                  <button :class="{ active }" @click="selectedAgentId = ''; currentPage = 1">All Agents</button>
                </MenuItem>
                <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                  <button :class="{ active }" @click="selectedAgentId = agent.id; currentPage = 1">{{ agent.id }}</button>
                </MenuItem>
              </MenuItems>
            </transition>
          </Menu>

          <button @click="refreshAlerts" :disabled="isRefreshing" class="btn btn-ghost btn-sm">
            <ArrowPathIcon :class="['h-4 w-4', isRefreshing && 'animate-spin']" />
            Refresh
          </button>
        </div>
      </div>

      <!-- Loading -->
      <div v-if="isLoading" class="panel" style="margin:0">
        <div class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-r-transparent" style="border-color:var(--teal);border-right-color:transparent"></div>
          <p class="mt-2 text-sm" style="color:var(--fg-3)">Loading alerts...</p>
        </div>
      </div>

      <template v-else>
        <!-- Severity KPIs. Each card owns one severity; clicking narrows the feed
             to it, clicking the active card (or Total) restores all severities. -->
        <div class="dx-kpis kpis-5">
          <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--danger-fg),transparent)" v-bind="statCard('critical')">
            <div class="top"><span class="l">Critical</span><span class="mk" style="background:rgba(238,66,61,.12);color:var(--danger-fg)"><ExclamationTriangleIcon /></span></div>
            <div class="v tabular-nums" style="color:var(--danger-fg)">{{ criticalAlerts }}</div>
            <div class="d">Highest severity threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)" v-bind="statCard('high')">
            <div class="top"><span class="l">High</span><span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ExclamationTriangleIcon /></span></div>
            <div class="v tabular-nums" style="color:var(--warn-fg)">{{ highAlerts }}</div>
            <div class="d">High priority threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" v-bind="statCard('medium')">
            <div class="top"><span class="l">Medium</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><BellIcon /></span></div>
            <div class="v tabular-nums">{{ mediumAlerts }}</div>
            <div class="d">Moderate threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)" v-bind="statCard('low')">
            <div class="top"><span class="l">Low</span><span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><BellIcon /></span></div>
            <div class="v tabular-nums">{{ lowAlerts }}</div>
            <div class="d">Low priority events</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" v-bind="statCard('all')">
            <div class="top"><span class="l">Total</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><ShieldCheckIcon /></span></div>
            <div class="v tabular-nums">{{ totalAlerts }}</div>
            <div class="d">All alerts in time range</div>
          </button>
        </div>

        <!-- Event feed -->
        <div class="panel" style="margin:0">
          <div class="feed-head">
            <div class="fl">
              <span class="fi">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z" /><path d="M9 12l2 2 4-4" /></svg>
              </span>
              <h3>{{ filteredAlerts.length }} Alerts</h3>
            </div>
            <div class="fr">
              <span>{{ paginationStart }}-{{ paginationEnd }} of {{ filteredAlerts.length }}</span>
              <div class="pager">
                <button @click="currentPage--" :disabled="currentPage <= 1"><ChevronLeftIcon /></button>
                <button @click="currentPage++" :disabled="currentPage >= totalPages"><ChevronRightIcon /></button>
              </div>
            </div>
          </div>

          <div v-scroll-hint class="ev-feed" style="max-height:640px;overflow-y:auto">
            <!-- Empty -->
            <div v-if="filteredAlerts.length === 0" class="px-4 py-12 text-center">
              <ShieldCheckIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
              <p class="mt-2 text-sm" style="color:var(--fg-3)">No security alerts in selected time range</p>
              <p class="text-xs" style="color:var(--fg-4)">All systems secure</p>
            </div>

            <!-- Rows -->
            <div v-for="alert in paginatedAlerts" :key="alert.id" class="ev-row">
              <span class="ev-icon" :class="evSev(effSeverity(alert))">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z" /><path d="M12 8v4M12 16h.01" /></svg>
              </span>
              <div class="ev-body">
                <div class="ev-top">
                  <span
                    class="ev-ip"
                    @mouseenter="showTooltip($event, alert.ip_address)"
                    @mouseleave="hideTooltip"
                  >
                    <span v-if="geolocationAvailable && getGeoData(alert.ip_address)" class="flag">
                      <FlagIcon :country-code="getGeoData(alert.ip_address)?.country_code" :show-tooltip="false" size="sm" />
                    </span>
                    {{ formatIP(alert.ip_address) || 'N/A' }}
                  </span>
                  <span class="ev-sev" :class="evSev(effSeverity(alert))">{{ effSeverity(alert) }}</span>
                  <span v-if="alert.banned || isBlocked(alert.ip_address)" class="ev-blocked" title="Source IP is already on the blocklist (repeat offender)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" /><path d="M5 5l14 14" /></svg>
                    Banned
                  </span>
                  <span v-if="alert.events_count" class="ev-events">{{ alert.events_count }} events</span>
                  <span v-if="alert.simulated" class="ev-events">Sim</span>
                </div>
                <div class="ev-desc">{{ formatAlertTitle(alert) }}<span v-if="alertSid(alert)" class="sid"> (SID: {{ alertSid(alert) }})</span></div>
                <div v-if="alert.threat_category_name || formatAlertReason(alert) || alert.agent_id" class="ev-tags">
                  <span v-if="alert.threat_category_name || formatAlertReason(alert)" class="ev-cat">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z" /></svg>
                    <template v-if="alert.threat_category_name">{{ alert.threat_domain || 'Threat' }} <span class="arr">&rarr;</span> {{ alert.threat_category_name }}</template>
                    <template v-else>{{ formatAlertReason(alert) }}</template>
                  </span>
                  <span v-if="alert.agent_id" class="ev-agent">{{ getAgentName(alert.agent_id) }}</span>
                </div>
              </div>
              <span class="ev-when">{{ formatDate(alert.created_at) }}</span>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Geolocation Tooltip -->
    <GeolocationTooltip
      :geo-data="tooltipGeoData"
      :target-element="tooltipTargetElement"
      :is-visible="tooltipVisible"
    />
  </div>
</template>

<script setup>
import { ref, shallowRef, computed, onMounted, onUnmounted, watch } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import {
  BellIcon,
  ArrowPathIcon,
  ExclamationTriangleIcon,
  ServerIcon,
  ShieldCheckIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { useWebSocket } from '@/composables/useWebSocket'
import { formatIP } from '@/utils/ipFormat.js'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import ThreatCategoryBadge from '@/components/security/ThreatCategoryBadge.vue'
import { useGeolocation } from '@/composables/useGeolocation'

// shallowRef: the feed holds up to ~120k rows and is only ever replaced as a
// whole (never mutated per row). A deep ref wrapped every row in a proxy and
// tracked every field read in the computeds -- seconds of work per change.
const alerts = shallowRef([])
const agents = ref([])
// Alphabetical (case-insensitive) agent list for the agent filter dropdown.
const sortedAgents = computed(() =>
  [...(agents.value ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true }))
)
const isLoading = ref(true)
const isRefreshing = ref(false)
// Time range + severity filter persist to localStorage across reloads/navigation
const selectedTimeRange = usePersistedRef('privycs:alerts-time-range', '1h')
const selectedAgentId = ref('')

// Severity filter - default: all severities visible (medium/low now flow in)
const ALL_SEVERITIES = ['critical', 'high', 'medium', 'low']
const selectedSeverities = usePersistedRef('privycs:alerts-severities-v2', [...ALL_SEVERITIES])

// Pagination state
const currentPage = ref(1)
const itemsPerPage = ref(50)

// The severity filter is a multi-select array (the legend toggles individual
// severities), while a KPI card owns exactly one severity. This adapter reads
// the array as a single value -- a lone selected severity, otherwise the 'all'
// sentinel -- and writes back a one-element or a full selection, so the cards
// and the legend keep driving the same selectedSeverities ref.
const severityFocus = computed({
  get: () => selectedSeverities.value.length === 1 ? selectedSeverities.value[0] : 'all',
  set: (value) => {
    selectedSeverities.value = value === 'all' ? [...ALL_SEVERITIES] : [value]
  }
})

const { statCard } = useStatCardFilter(severityFocus, {
  allValue: 'all',
  onChange: () => { currentPage.value = 1 }
})

const {
  geolocationAvailable,
  checkGeolocationStatus,
  batchLookupIPs
} = useGeolocation()

const geoLookupResults = ref(new Map())

// IPs that are already on the blocklist and re-attacked (the gateway emits a
// `suricata_threat_blocked` event for these -- the same stream the dashboard
// Security Events card surfaces as low-priority "already blocked" entries).
// We mark matching alert rows with a "Blocked" badge instead of duplicating rows.
// Repeat-offender events: when an already-banned IP re-attacks the gateway emits
// a `suricata_threat_blocked` event (NOT a stored Suricata alert -- so these are
// absent from the alert feed). This is the same stream the dashboard surfaces as
// "low". We add them as their own low-severity feed entries, each with a Banned
// badge, so they show up under Low and the Low KPI counts them.
const blockedEvents = ref([])

// Live alerts grow the feed up to this size before the oldest rows make room.
const LIVE_FEED_CAP = 50000
const blockedIpSet = computed(() => new Set(blockedEvents.value.map(e => e.ip_address)))
const isBlocked = (ip) => !!ip && blockedIpSet.value.has(ip)
const effSeverity = (a) => (a && (a.banned || isBlocked(a.ip_address))) ? 'low' : (a?.severity?.toLowerCase() || 'unknown')

function mapBlockedHttp(e) {
  return {
    id: e.id,
    alert_id: e.id,
    ip_address: e.ip,
    // The HTTP feed only carries the event type as title (no signature), so use
    // a friendly fixed description; the live WS path supplies the signature.
    scenario: 'Repeat alert — source already on the blocklist',
    category: '',
    reason: '',
    severity: 'low',
    banned: true,
    created_at: e.timestamp,
    agent_id: e.agent_id || '',
    events_count: 1,
    source: 'blocked'
  }
}

// Tooltip state
const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '1d' },
  { label: '1W', value: '1w' },
  { label: '1M', value: '1m' },
  { label: '1Y', value: '1y' }
]

// Newest first by the time pick(row) returns. Each row's time is parsed once
// up front: building two Date objects per comparison cost ~0.8 s for a 60k
// feed (a busy agent returns well over 50k rows), the decorated sort ~50 ms.
function sortNewestFirst(rows, pick) {
  return rows
    .map((row) => [Date.parse(pick(row)), row])
    .sort((a, b) => b[0] - a[0])
    .map((e) => e[1])
}

// Real Suricata alerts + blocked-repeat events, newest first. Sorted once here
// so downstream filters don't re-sort.
const mergedAlerts = computed(() => {
  if (blockedEvents.value.length === 0) return alerts.value
  return sortNewestFirst([...blockedEvents.value, ...alerts.value], (a) => a.created_at || 0)
})

// Filter alerts by selected severities and agent
const filteredAlerts = computed(() => {
  return mergedAlerts.value.filter(alert => {
    // Agent filter
    if (selectedAgentId.value && alert.agent_id !== selectedAgentId.value) return false
    // Severity filter (blocked repeats count as "low")
    if (selectedSeverities.value.length > 0) {
      if (!selectedSeverities.value.includes(effSeverity(alert))) return false
    }
    return true
  })
})

// Agent-filtered alerts (for stat cards -- filters by agent but NOT by severity)
const agentFilteredAlerts = computed(() => {
  if (!selectedAgentId.value) return mergedAlerts.value
  return mergedAlerts.value.filter(a => a.agent_id === selectedAgentId.value)
})

const totalAlerts = computed(() => agentFilteredAlerts.value.length)

// Severity-based counts (react to agent filter, show all severities)
const criticalAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => effSeverity(a) === 'critical').length
})
const highAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => effSeverity(a) === 'high').length
})
const mediumAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => effSeverity(a) === 'medium').length
})
const lowAlerts = computed(() => {
  return agentFilteredAlerts.value.filter(a => effSeverity(a) === 'low').length
})

const activeAlerts = computed(() => {
  const now = new Date()
  const oneHour = 60 * 60 * 1000 // 1 hour in milliseconds

  return filteredAlerts.value.filter(alert => {
    if (alert.simulated) return false
    if (!alert.created_at) return false

    const alertDate = new Date(alert.created_at)
    const timeDiff = now - alertDate
    return timeDiff <= oneHour
  }).length
})
const affectedAgents = computed(() => {
  const agentIds = new Set(filteredAlerts.value.map(a => a.agent_id))
  return agentIds.size
})
const totalEvents = computed(() => filteredAlerts.value.reduce((sum, a) => sum + (a.events_count || 0), 0))

// Pagination computed properties
const totalPages = computed(() => Math.max(1, Math.ceil(filteredAlerts.value.length / itemsPerPage.value)))
const paginatedAlerts = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredAlerts.value.slice(start, end)
})
const paginationStart = computed(() => filteredAlerts.value.length === 0 ? 0 : ((currentPage.value - 1) * itemsPerPage.value) + 1)
const paginationEnd = computed(() => Math.min(currentPage.value * itemsPerPage.value, filteredAlerts.value.length))

function severityDotClass(severity) {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'bg-error-500'
    case 'high': return 'bg-warning-500'
    case 'medium': return 'bg-warning-400'
    default: return 'bg-primary-400'
  }
}

function severityBadgeClass(severity) {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
    case 'high': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    case 'medium': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
    default: return 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
  }
}

// Console design-system severity class for the event feed (.ev-icon / .ev-sev)
function evSev(severity) {
  switch (severity?.toLowerCase()) {
    case 'critical': return 'crit'
    case 'high': return 'high'
    case 'medium': return 'med'
    default: return 'low'
  }
}

// Suricata signature ID for the alert description, when available
function alertSid(alert) {
  return alert?._suricata?.signature_id || alert?._suricata?.sid || alert?.signature_id || null
}

// Seed the already-blocked IP set from the persistent unified security-events
// feed (the same source the dashboard card reads), filtered to the repeat-block
// events. Then it's kept current live via the WebSocket subscription below.
const seedBlockedEvents = async () => {
  const rangeMap = { '1h': '1h', '1d': '24h', '1w': '7d', '1m': '30d', '1y': '90d' }
  const range = rangeMap[selectedTimeRange.value] || '24h'
  try {
    const resp = await apiRequest(`/api/v1/admin/security-events?range=${range}&limit=200`)
    blockedEvents.value = (resp?.events || [])
      .filter(e => e.event_type === 'suricata_threat_blocked' && e.ip)
      .map(mapBlockedHttp)
  } catch {
    // non-fatal: the live subscription still populates new entries
  }
}

// Registered here and not after an await, where Vue no longer knows the
// component: the subscriptions stayed after leaving the page.
let unsubscribeAlert = () => {}
let unsubscribeBlocked = () => {}
let left = false
onUnmounted(() => {
  left = true
  unsubscribeAlert()
  unsubscribeBlocked()
})

onMounted(async () => {
  await checkGeolocationStatus()
  await loadData()
  await seedBlockedEvents()
  if (left) return

  // Live feed: prepend each new Suricata alert as it arrives (all time ranges).
  // The gateway broadcasts one message per stored alert (whitelisted-source
  // alerts are already suppressed upstream, so they never arrive here).
  const { on, connect } = useWebSocket()
  // Ensure the shared WS is up even when arriving directly on /alerts (the
  // dashboard normally owns its lifecycle); connect() is idempotent.
  connect()
  unsubscribeAlert = on('suricata_security_alert', async (data) => {
    if (!data || !data.alert_id) return
    // Respect the active agent filter
    if (selectedAgentId.value && data.agent_id !== selectedAgentId.value) return
    // De-duplicate
    if (alerts.value.some(a => a.id === data.alert_id || a.alert_id === data.alert_id)) return

    const signature = data.signature || 'Unknown Alert'
    const newAlert = {
      id: data.alert_id,
      alert_id: data.alert_id,
      agent_id: data.agent_id,
      source: 'suricata',
      scenario: `Suricata: ${signature}`,
      reason: data.category || '',
      category: data.category || '',
      ip_address: data.src_ip || 'N/A',
      created_at: data.timestamp ? new Date(data.timestamp * 1000).toISOString() : new Date().toISOString(),
      events_count: 1,
      simulated: false,
      severity: data.severity || 'medium',
      signature_id: data.signature_id
    }

    // Newest first. The cap bounds growth across a long live session, but it
    // must never cut what loadAlerts() already loaded: a busy agent returns well
    // over 50k rows for 24h, and a fixed cap made the count collapse to exactly
    // 50000 on the first live alert. Above the cap, the oldest row makes room.
    alerts.value = [newAlert, ...alerts.value].slice(0, Math.max(LIVE_FEED_CAP, alerts.value.length))

    // Geolocate the new source IP for the flag/tooltip
    if (geolocationAvailable.value && newAlert.ip_address && newAlert.ip_address !== 'N/A' && !geoLookupResults.value.get(newAlert.ip_address)) {
      try {
        const results = await batchLookupIPs([newAlert.ip_address])
        results.forEach((v, k) => geoLookupResults.value.set(k, v))
      } catch {
        // ignore geolocation failures for live alerts
      }
    }
  })

  // Live: an already-blocked IP re-attacked -> add a low "Banned" feed entry
  unsubscribeBlocked = on('system_activity_update', (data) => {
    if (!data || data.event_type !== 'suricata_threat_blocked') return
    const ip = data.target_name || (data.metadata && data.metadata.ip_address)
    if (!ip) return
    const id = `blocked-ws-${data.event_id || (ip + '-' + (data.event_timestamp || Date.now()))}`
    if (blockedEvents.value.some(e => e.id === id)) return
    const entry = {
      id,
      alert_id: id,
      ip_address: ip,
      scenario: (data.metadata && data.metadata.signature) || data.signature || 'Repeat alert (already on blocklist)',
      category: '',
      reason: '',
      severity: 'low',
      banned: true,
      created_at: data.event_timestamp ? new Date(data.event_timestamp * 1000).toISOString() : new Date().toISOString(),
      agent_id: data.actor_id || '',
      events_count: 1,
      source: 'blocked'
    }
    blockedEvents.value = [entry, ...blockedEvents.value].slice(0, 500)
  })
})

const loadData = async () => {
  isLoading.value = true
  try {
    // First load agents
    await loadAgents()
    // Then load alerts from all agents
    await loadAlerts()
    // Perform geolocation lookups if available
    await performGeoLookups()
  } catch (error) {
    console.error('Failed to load alerts data:', error)
  } finally {
    isLoading.value = false
  }
}

const performGeoLookups = async () => {
  if (!geolocationAvailable.value) return

  // Extract unique IPs from alerts
  const ips = [...new Set(alerts.value.map(a => a.ip_address).filter(Boolean))]

  if (ips.length === 0) return

  try {
    const results = await batchLookupIPs(ips)
    geoLookupResults.value = results
  } catch (error) {
    console.error('Failed to perform geolocation lookups:', error)
  }
}

const getGeoData = (ip) => {
  if (!ip || !geolocationAvailable.value) return null
  return geoLookupResults.value.get(ip) || null
}

// Tooltip handlers
const showTooltip = (event, ip) => {
  const geoData = getGeoData(ip)
  if (!geoData) return

  tooltipGeoData.value = geoData
  tooltipTargetElement.value = event.currentTarget
  tooltipVisible.value = true
}

const hideTooltip = () => {
  tooltipVisible.value = false
  tooltipGeoData.value = null
  tooltipTargetElement.value = null
}

const loadAgents = async () => {
  try {
    const response = await apiRequest('/api/servers')
    agents.value = response || []
  } catch (error) {
    console.error('Failed to load agents:', error)
    agents.value = []
  }
}

const loadAlerts = async () => {
  try {
    const allAlerts = []

    // Load alerts from all agents (both CrowdSec and Suricata)
    for (const agent of agents.value) {
      try {
        // Load CrowdSec alerts with reduced limit to avoid HTTP/2 protocol errors
        // Use limit=500 instead of 5000 to prevent frame size issues
        const crowdsecResponse = await apiRequest(`/api/v1/admin/agent/${agent.id}/crowdsec/alerts?limit=500`)
        if (crowdsecResponse.success && crowdsecResponse.alerts) {
          const crowdsecAlerts = crowdsecResponse.alerts.map(alert => ({
            ...alert,
            agent_id: agent.id,
            source: 'crowdsec'
          }))
          allAlerts.push(...crowdsecAlerts)
        }
      } catch (error) {
        // Silently fail for CrowdSec alerts if endpoint not available
        // This prevents endless retry loops in console
        if (error.message !== 'Failed to fetch') {
          console.error(`Failed to load CrowdSec alerts for agent ${agent.id}:`, error)
        }
      }

      try {
        // Load Suricata alerts with API time filtering
        // Map selectedTimeRange (1h, 1d, 1w, 1m, 1y) to API format (1h, 24h, 7d, 30d)
        let apiTimeRange = selectedTimeRange.value
        if (apiTimeRange === '1d') apiTimeRange = '24h'
        if (apiTimeRange === '1w') apiTimeRange = '7d'
        if (apiTimeRange === '1m') apiTimeRange = '30d'
        if (apiTimeRange === '1y') apiTimeRange = '' // No API support for 1 year, load all

        const suricataResponse = await apiRequest(
          apiTimeRange && apiTimeRange !== '1y'
            ? `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&time_range=${apiTimeRange}&limit=0`
            : `/api/v1/admin/suricata/alerts?agent_id=${agent.id}&limit=50000`
        )
        if (suricataResponse.status === 'success' && suricataResponse.data?.alerts) {
          const suricataAlerts = suricataResponse.data.alerts.map(alert => ({
            id: alert.id,
            agent_id: agent.id,
            source: 'suricata',
            // Map Suricata fields to CrowdSec-compatible format
            scenario: `Suricata: ${alert.signature || 'Unknown Alert'}`,
            reason: alert.category || 'Unknown Category',
            ip_address: alert.src_ip || 'N/A',
            created_at: alert.timestamp || alert.created_at,
            events_count: 1, // Suricata alerts are single events
            simulated: false, // Suricata alerts are always active
            severity: alert.severity || 'medium',
            // Unified Threat Taxonomy fields from Suricata
            threat_domain: alert.threat_domain,
            threat_category_id: alert.threat_category_id,
            threat_category_name: alert.threat_category_name,
            threat_subcategory_id: alert.threat_subcategory_id,
            threat_subcategory_name: alert.threat_subcategory_name,
            threat_severity: alert.threat_severity,
            threat_priority: alert.threat_priority,
            mitre_tactic_id: alert.mitre_tactic_id,
            classification_confidence: alert.classification_confidence,
            classified_at: alert.classified_at,
            // Keep original Suricata fields for reference
            _suricata: alert
          }))
          allAlerts.push(...suricataAlerts)
        }
      } catch (error) {
        console.error(`Failed to load Suricata alerts for agent ${agent.id}:`, error)
      }
    }

    // CrowdSec alerts still need client-side filtering (API doesn't support time_range)
    const now = new Date()
    const timeRangeMs = getTimeRangeMs(selectedTimeRange.value)

    const filteredAlerts = allAlerts.filter(alert => {
      // Suricata alerts are already filtered by API, only filter CrowdSec
      if (alert.source === 'suricata') return true

      // CrowdSec client-side filtering
      const alertTime = alert.created_at
      if (!alertTime) return false

      const alertDate = new Date(alertTime)
      const isInRange = (now - alertDate) <= timeRangeMs
      return isInRange
    })

    // Sort by date (newest first) - use timestamp OR created_at
    alerts.value = sortNewestFirst(filteredAlerts, (a) => a.timestamp || a.created_at)
  } catch (error) {
    console.error('Failed to load alerts:', error)
    alerts.value = []
  }
}

const getTimeRangeMs = (range) => {
  const ranges = {
    '1h': 60 * 60 * 1000,
    '1d': 24 * 60 * 60 * 1000,
    '1w': 7 * 24 * 60 * 60 * 1000,
    '1m': 30 * 24 * 60 * 60 * 1000,
    '1y': 365 * 24 * 60 * 60 * 1000
  }
  return ranges[range] || ranges['1h']
}

const selectTimeRange = async (range) => {
  selectedTimeRange.value = range
  currentPage.value = 1 // Reset pagination when time range changes
  await loadAlerts()
  await performGeoLookups()
  await seedBlockedEvents()
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  try {
    await loadAlerts()
    await performGeoLookups()
  } finally {
    isRefreshing.value = false
  }
}

const getAgentName = (agentId) => {
  return agentId
}

/**
 * Format alert title from scenario field
 * For Suricata alerts: "Suricata IDS Alert (severity:high)"
 * For CrowdSec alerts: Keep original scenario text
 */
const formatAlertTitle = (alert) => {
  if (!alert.scenario) return 'Unknown Alert'

  // Check if this is a Suricata alert
  if (alert.scenario.startsWith('Suricata IDS Alert:')) {
    // Extract severity from the scenario text
    const severityMatch = alert.scenario.match(/\(Severity:\s*(\w+),/)
    const severity = severityMatch ? severityMatch[1] : 'unknown'
    return `Suricata IDS Alert (severity:${severity})`
  }

  // For CrowdSec alerts, return scenario as-is
  return alert.scenario
}

/**
 * Format alert reason/detail from scenario field
 * For Suricata alerts: Extract signature text (e.g., "ET CINS Active Threat Intelligence...")
 * For CrowdSec alerts: Use message field if different from scenario
 */
const formatAlertReason = (alert) => {
  if (!alert.scenario) return alert.message || ''

  // Check if this is a Suricata alert
  if (alert.scenario.startsWith('Suricata IDS Alert:')) {
    // Extract the signature text after "Suricata IDS Alert: "
    const signatureText = alert.scenario.replace(/^Suricata IDS Alert:\s*/, '')
    return signatureText
  }

  // For CrowdSec alerts, use message if it's different from scenario
  if (alert.message && alert.message !== alert.scenario) {
    return alert.message
  }

  // Otherwise return empty (title already shows scenario)
  return ''
}

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  const now = new Date()
  const diff = now - date
  const minutes = Math.floor(diff / 60000)
  const hours = Math.floor(diff / 3600000)
  const days = Math.floor(diff / 86400000)

  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  if (hours < 24) return `${hours}h ago`
  if (days < 7) return `${days}d ago`
  return date.toLocaleDateString()
}

// Severity filter functions
const toggleSeverity = (severity) => {
  // Reassign (not in-place mutate) so the persisted-ref watch fires and the
  // selection is saved to localStorage.
  selectedSeverities.value = selectedSeverities.value.includes(severity)
    ? selectedSeverities.value.filter(s => s !== severity)
    : [...selectedSeverities.value, severity]
}

const getSeverityButtonActiveClass = (severity) => {
  // Using semantic theme colors for severity levels
  const classes = {
    critical: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-error-300 dark:border-error-700',
    high: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    medium: 'bg-primary-100 dark:bg-primary-900/30 text-warning-700 dark:text-warning-300 border-warning-300 dark:border-warning-700',
    low: 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-300 border-info-300 dark:border-info-700'
  }
  return classes[severity] || 'bg-surface-tertiary'
}

const getSeverityDotClass = (severity) => {
  // Using distinct colors per severity level (matching Security/Intrusion view)
  const classes = {
    critical: 'bg-error-600 dark:bg-error-400',
    high: 'bg-warning-600 dark:bg-warning-400',
    medium: 'bg-warning-600 dark:bg-warning-400',
    low: 'bg-primary-600 dark:bg-info-400'
  }
  return classes[severity] || 'bg-surface-tertiary'
}
</script>

<style scoped>
/* ===== Security Alerts (mock) — .dx-kpi/.panel are global ===== */
/* Five severity KPI cards (Critical/High/Medium/Low/Total) — override the
   global 4-column .dx-kpis grid on this page only. */
.dx-kpis.kpis-5{grid-template-columns:repeat(5,1fr)}
@media(max-width:1100px){.dx-kpis.kpis-5{grid-template-columns:repeat(3,1fr)}}
@media(max-width:680px){.dx-kpis.kpis-5{grid-template-columns:1fr}}

/* Header controls */
.sev-legend{display:inline-flex;align-items:center;gap:15px;font-family:var(--mono);font-size:11.5px;color:var(--fg-3);background:var(--surface-2);border:1px solid var(--line);border-radius:11px;padding:9px 15px}
:global(body.light) .sev-legend{background:#fff}
.sev-legend i{display:inline-flex;align-items:center;gap:6px;font-style:normal;cursor:pointer;transition:opacity .15s}
.sev-legend i::before{content:"";width:8px;height:8px;border-radius:50%}
.sev-legend i.off{opacity:.35}
.sev-legend .crit::before{background:var(--danger-fg)}
.sev-legend .high::before{background:var(--warn-fg)}
.sev-legend .med::before{background:var(--teal)}
.sev-legend .low::before{background:var(--fg-3)}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 15px;cursor:pointer;transition:.18s}
.timeseg button:hover{color:var(--fg)}
.timeseg button.on{background:var(--teal);color:#04231d}
.allagents{display:inline-flex;align-items:center;gap:9px;font-size:14px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 15px;cursor:pointer;white-space:nowrap}
:global(body.light) .allagents{background:#fff}
.allagents:hover{border-color:var(--line-teal)}

/* Agent dropdown menu */
.dx-menu{min-width:200px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(button),.dx-menu :deep(a){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s}
.dx-menu :deep(button:hover),.dx-menu :deep(a:hover),.dx-menu :deep(.active){background:rgba(0,205,171,.1);color:var(--teal)}

/* Event feed header */
.feed-head{display:flex;align-items:center;justify-content:space-between;padding:14px 20px;border-bottom:1px solid var(--line);gap:14px;flex-wrap:wrap}
.feed-head .fl{display:flex;align-items:center;gap:13px}
.feed-head .fi{width:38px;height:38px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.feed-head .fi svg{width:20px;height:20px}
.feed-head h3{font-size:15px;font-weight:700;letter-spacing:.05em;text-transform:uppercase;font-family:var(--mono);margin:0;color:var(--fg)}
.feed-head .fr{display:flex;align-items:center;gap:12px;font-family:var(--mono);font-size:12px;color:var(--fg-4)}
.feed-head .pager{display:flex;align-items:center;gap:8px}
.feed-head .pager button{width:30px;height:30px;border-radius:8px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center;transition:.15s}
.feed-head .pager button:hover:not(:disabled){border-color:var(--line-teal);color:var(--teal)}
.feed-head .pager button:disabled{opacity:.4;cursor:not-allowed}
.feed-head .pager button svg{width:14px;height:14px}

/* Event rows */
.ev-row{display:flex;align-items:flex-start;gap:14px;padding:13px 20px;border-bottom:1px solid var(--line);transition:.15s}
.ev-row:last-child{border-bottom:0}
.ev-row:hover{background:rgba(0,205,171,.025)}
.ev-icon{width:34px;height:34px;border-radius:10px;flex:none;display:flex;align-items:center;justify-content:center;border:1px solid;margin-top:1px}
.ev-icon svg{width:17px;height:17px}
.ev-icon.high{color:var(--warn-fg);background:rgba(245,158,11,.1);border-color:rgba(245,158,11,.28)}
.ev-icon.crit{color:var(--danger-fg);background:rgba(238,66,61,.1);border-color:rgba(238,66,61,.28)}
.ev-icon.med{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.ev-icon.low{color:var(--fg-3);background:rgba(120,130,140,.1);border-color:var(--line)}
.ev-body{flex:1;min-width:0}
.ev-top{display:flex;align-items:center;gap:11px;flex-wrap:wrap}
.ev-ip{display:inline-flex;align-items:center;gap:8px;font-family:var(--mono);font-size:14.5px;font-weight:700;color:var(--fg);letter-spacing:-.01em;cursor:pointer}
.ev-ip .flag{display:inline-flex}
.ev-sev{font-family:var(--mono);font-size:11px;font-weight:700;padding:3px 9px;border-radius:7px;text-transform:capitalize}
.ev-sev.high{color:var(--warn-fg);background:rgba(245,158,11,.14)}
.ev-sev.crit{color:var(--danger-fg);background:rgba(238,66,61,.14)}
.ev-sev.med{color:var(--teal);background:rgba(0,205,171,.14)}
.ev-sev.low{color:var(--fg-3);background:var(--surface-2)}
.ev-events{font-family:var(--mono);font-size:11px;color:var(--fg-4);background:var(--surface-2);border:1px solid var(--line);border-radius:7px;padding:3px 8px}
:global(body.light) .ev-events{background:#f4f8f7}
.ev-blocked{display:inline-flex;align-items:center;gap:5px;font-family:var(--mono);font-size:11px;font-weight:700;color:var(--teal);background:rgba(0,205,171,.12);border:1px solid var(--line-teal);border-radius:7px;padding:3px 8px}
.ev-blocked svg{width:12px;height:12px}
.ev-desc{font-family:var(--mono);font-size:12.5px;color:var(--fg-2);margin-top:5px;line-height:1.5;overflow-wrap:anywhere}
.ev-desc .sid{color:var(--fg-4)}
.ev-tags{display:flex;align-items:center;gap:16px;margin-top:6px;flex-wrap:wrap}
.ev-cat{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:11px;color:var(--ok-fg)}
.ev-cat svg{width:12px;height:12px}
.ev-cat .arr{color:var(--fg-4)}
.ev-agent{display:inline-flex;align-items:center;gap:7px;font-family:var(--mono);font-size:11px;color:var(--fg-3)}
.ev-agent::before{content:"\2022";color:var(--teal)}
.ev-when{font-family:var(--mono);font-size:11px;color:var(--fg-4);flex:none;padding-top:2px;white-space:nowrap}
</style>
