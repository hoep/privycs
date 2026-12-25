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
              :class="[sev === 'critical' ? 'crit' : sev === 'medium' ? 'med' : sev, { off: !activeSeverities.includes(sev) }]"
              @click="toggleSeverity(sev)"
            >{{ wordTitle(sev) }}</i>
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
              {{ selectedAgentId || 'All Agents' }}
              <ChevronDownIcon class="h-3.5 w-3.5" style="color:var(--fg-4)" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform opacity-100 scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform opacity-100 scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-20 mt-2 w-64 origin-top-right dx-menu max-h-72 overflow-y-auto">
                <MenuItem v-slot="{ active }">
                  <button :class="{ active }" @click="selectAgent('')">All Agents</button>
                </MenuItem>
                <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                  <button :class="{ active }" @click="selectAgent(agent.id)">{{ agent.id }}</button>
                </MenuItem>
                <p v-if="agentsError" class="px-3 py-2 text-xs" style="color:var(--danger-fg)">The sites could not be loaded: {{ agentsError }}</p>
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
            <div class="v tabular-nums" style="color:var(--danger-fg)">{{ shownCount(['critical']) }}</div>
            <div class="d">Highest severity threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)" v-bind="statCard('high')">
            <div class="top"><span class="l">High</span><span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)"><ExclamationTriangleIcon /></span></div>
            <div class="v tabular-nums" style="color:var(--warn-fg)">{{ shownCount(['high']) }}</div>
            <div class="d">High priority threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" v-bind="statCard('medium')">
            <div class="top"><span class="l">Medium</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><BellIcon /></span></div>
            <div class="v tabular-nums">{{ shownCount(['medium']) }}</div>
            <div class="d">Moderate threats</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" style="--acc:linear-gradient(90deg,var(--fg-3),transparent)" v-bind="statCard('low')">
            <div class="top"><span class="l">Low</span><span class="mk" style="background:rgba(120,130,140,.14);color:var(--fg-3)"><BellIcon /></span></div>
            <div class="v tabular-nums">{{ shownCount(['low']) }}</div>
            <div class="d">Low priority events</div>
          </button>
          <button type="button" class="dx-kpi is-clickable" v-bind="statCard('all')">
            <div class="top"><span class="l">Total</span><span class="mk" style="background:rgba(0,205,171,.1);color:var(--teal)"><ShieldCheckIcon /></span></div>
            <div class="v tabular-nums">{{ shownCount(ALL_SEVERITIES) }}</div>
            <div class="d">All alerts in time range</div>
          </button>
        </div>

        <p v-if="countError" class="mb-3 text-sm" style="color:var(--danger-fg)">The alerts could not be counted: {{ countError }}</p>

        <!-- Event feed -->
        <div class="panel" style="margin:0">
          <div class="feed-head">
            <div class="fl">
              <span class="fi">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z" /><path d="M9 12l2 2 4-4" /></svg>
              </span>
              <h3>{{ filteredCount === null ? '' : filteredCount.toLocaleString() }} Alerts</h3>
            </div>
            <div class="fr">
              <span>{{ pageText }}</span>
              <div class="pager">
                <button aria-label="Newer alerts" @click="showPage(currentPage - 1)" :disabled="currentPage <= 1"><ChevronLeftIcon /></button>
                <button aria-label="Older alerts" @click="showPage(currentPage + 1)" :disabled="!hasNextPage"><ChevronRightIcon /></button>
              </div>
            </div>
          </div>

          <div v-scroll-hint class="ev-feed" style="max-height:640px;overflow-y:auto">
            <!-- A failed request is not an empty feed -->
            <div v-if="loadError" class="px-4 py-12 text-center">
              <ExclamationTriangleIcon class="mx-auto h-12 w-12" style="color:var(--danger-fg)" />
              <p class="mt-2 text-sm" style="color:var(--fg-3)">The alerts could not be loaded</p>
              <p class="text-xs" style="color:var(--fg-4)">{{ loadError }}</p>
            </div>

            <!-- Empty -->
            <div v-else-if="alerts.length === 0" class="px-4 py-12 text-center">
              <ShieldCheckIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
              <p class="mt-2 text-sm" style="color:var(--fg-3)">No security alerts for this selection</p>
            </div>

            <!-- Rows -->
            <div v-for="alert in alerts" :key="alert.id" class="ev-row">
              <span class="ev-icon" :class="evSev(alert.severity)">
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
                  <span class="ev-sev" :class="evSev(alert.severity)">{{ alert.severity }}</span>
                  <span v-if="alert.banned" class="ev-blocked" title="Source IP is already on the blocklist (repeat offender)">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9" /><path d="M5 5l14 14" /></svg>
                    Banned
                  </span>
                  <span v-if="alert.events_count > 1" class="ev-events">{{ alert.events_count }} events</span>
                  <span v-if="alert.simulated" class="ev-events">Sim</span>
                </div>
                <div class="ev-desc">{{ alert.source === 'crowdsec' ? 'CrowdSec' : 'Suricata' }}: {{ alert.title || 'Unknown Alert' }}<span v-if="alert.signature_id" class="sid"> (SID: {{ alert.signature_id }})</span></div>
                <div v-if="alert.threat_category_name || alert.detail || alert.agent_id" class="ev-tags">
                  <span v-if="alert.threat_category_name || alert.detail" class="ev-cat">
                    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z" /></svg>
                    <template v-if="alert.threat_category_name">{{ alert.threat_domain || 'Threat' }} <span class="arr">&rarr;</span> {{ alert.threat_category_name }}</template>
                    <template v-else>{{ alert.detail }}</template>
                  </span>
                  <span v-if="alert.agent_id" class="ev-agent">{{ alert.agent_id }}</span>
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
import { tr, wordTitle } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, shallowRef, computed, onMounted, onUnmounted } from 'vue'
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
import { apiErrorText } from '@/utils/apiErrorText'
import { useWebSocket } from '@/composables/useWebSocket'
import { formatIP } from '@/utils/ipFormat.js'
import { useStatCardFilter } from '@/composables/useStatCardFilter.js'
import FlagIcon from '@/components/ui/FlagIcon.vue'
import GeolocationTooltip from '@/components/ui/GeolocationTooltip.vue'
import { useGeolocation } from '@/composables/useGeolocation'

const FEED = '/api/v1/admin/security/alert-feed'
const PAGE_SIZE = 50
const ALL_SEVERITIES = ['critical', 'high', 'medium', 'low']
const timeRanges = [
  { label: '1H', value: '1h', api: '1h' },
  { label: '1D', value: '1d', api: '24h' },
  { label: '1W', value: '1w', api: '7d' },
  { label: '1M', value: '1m', api: '30d' },
  { label: '1Y', value: '1y', api: '1y' }
]

// The server sends one page and the counts; the browser never holds the feed.
const alerts = shallowRef([])
const counts = ref(null)
const loadError = ref('')
const countError = ref('')
const isLoading = ref(true)
const isRefreshing = ref(false)
const currentPage = ref(1)

const agents = ref([])
const agentsError = ref('')
const sortedAgents = computed(() =>
  [...agents.value].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true }))
)

// Time range and severities persist across reloads.
const selectedTimeRange = usePersistedRef('privycs:alerts-time-range', '1h')
const selectedAgentId = ref('')
const selectedSeverities = usePersistedRef('privycs:alerts-severities-v2', [...ALL_SEVERITIES])
const activeSeverities = computed(() => {
  const chosen = ALL_SEVERITIES.filter((s) => selectedSeverities.value?.includes(s))
  return chosen.length ? chosen : ALL_SEVERITIES
})

// A card owns one severity, the legend switches single ones; both drive the
// same selection.
const severityFocus = computed({
  get: () => activeSeverities.value.length === 1 ? activeSeverities.value[0] : 'all',
  set: (value) => {
    selectedSeverities.value = value === 'all' ? [...ALL_SEVERITIES] : [value]
  }
})
const { statCard } = useStatCardFilter(severityFocus, { allValue: 'all', onChange: () => showPage(1) })

const toggleSeverity = (severity) => {
  const shown = activeSeverities.value
  const next = shown.includes(severity) ? shown.filter((s) => s !== severity) : [...shown, severity]
  selectedSeverities.value = next.length ? next : [...ALL_SEVERITIES]
  return showPage(1)
}

const countOf = (severities) => counts.value === null
  ? null
  : severities.reduce((sum, s) => sum + (counts.value[s] || 0), 0)
const shownCount = (severities) => countOf(severities)?.toLocaleString() ?? '–'
const filteredCount = computed(() => countOf(activeSeverities.value))
// Without the counts, a full page means that there may be another one.
const hasNextPage = computed(() => filteredCount.value === null
  ? alerts.value.length === PAGE_SIZE
  : currentPage.value * PAGE_SIZE < filteredCount.value)
const pageText = computed(() => {
  if (!alerts.value.length) return '0'
  const start = (currentPage.value - 1) * PAGE_SIZE + 1
  const range = `${start.toLocaleString()}-${(start + alerts.value.length - 1).toLocaleString()}`
  return filteredCount.value === null ? range : tr('{0} of {1}', [range, filteredCount.value.toLocaleString()])
})

const feedUrl = (extra) => {
  const query = new URLSearchParams({
    time_range: timeRanges.find((r) => r.value === selectedTimeRange.value)?.api || '1h',
    ...extra
  })
  if (selectedAgentId.value) query.set('agent_id', selectedAgentId.value)
  return `${FEED}?${query}`
}

// Every selection starts a new request; a late answer to an older one must not
// replace the newer one.
let pageRequest = 0
let countRequest = 0

const loadPage = async () => {
  const request = ++pageRequest
  try {
    const answer = await apiRequest(feedUrl({
      severity: activeSeverities.value.join(','),
      limit: PAGE_SIZE,
      offset: (currentPage.value - 1) * PAGE_SIZE
    }))
    if (request !== pageRequest) return
    alerts.value = answer?.alerts || []
    loadError.value = ''
    locateAlerts()
  } catch (error) {
    if (request !== pageRequest) return
    alerts.value = []
    loadError.value = apiErrorText(error)
  }
}

const loadCounts = async () => {
  const request = ++countRequest
  try {
    const answer = await apiRequest(feedUrl({ view: 'counts' }))
    if (request !== countRequest) return
    counts.value = answer?.counts || null
    countError.value = ''
  } catch (error) {
    if (request !== countRequest) return
    counts.value = null
    countError.value = apiErrorText(error)
  }
}

const showPage = (page) => {
  currentPage.value = page
  return loadPage()
}

// The counts depend on the time range and the site, not on the severity.
const reload = () => {
  counts.value = null
  loadCounts()
  return showPage(1)
}
const selectTimeRange = (range) => {
  selectedTimeRange.value = range
  return reload()
}
const selectAgent = (agentId) => {
  selectedAgentId.value = agentId
  return reload()
}

const refreshAlerts = async () => {
  isRefreshing.value = true
  await Promise.all([loadPage(), loadCounts(), agentsError.value ? loadAgents() : null])
  isRefreshing.value = false
}

const loadAgents = async () => {
  try {
    agents.value = (await apiRequest('/api/servers')) || []
    agentsError.value = ''
  } catch (error) {
    agentsError.value = apiErrorText(error)
  }
}

// throttled runs load at most once per pause; a slow query (the counts of a
// year take seconds) makes the pause longer.
let left = false
const throttled = (load) => {
  let timer = null
  let pause = 5000
  const run = () => {
    if (timer || left) return
    timer = setTimeout(async () => {
      const start = Date.now()
      if (!document.hidden) await load()
      pause = Math.max(5000, 20 * (Date.now() - start))
      timer = null
    }, pause)
  }
  run.stop = () => clearTimeout(timer)
  return run
}
const refreshPageSoon = throttled(() => currentPage.value === 1 ? loadPage() : null)
const refreshCountsSoon = throttled(loadCounts)

// Registered here and not after an await, where Vue no longer knows the
// component: the subscription would stay after leaving the page.
let unsubscribe = () => {}
onUnmounted(() => {
  left = true
  refreshPageSoon.stop()
  refreshCountsSoon.stop()
  unsubscribe()
})

onMounted(async () => {
  const { on, connect } = useWebSocket()
  connect()
  unsubscribe = on('suricata_security_alert', (data) => {
    if (selectedAgentId.value && data?.agent_id !== selectedAgentId.value) return
    refreshPageSoon()
    refreshCountsSoon()
  })
  loadAgents()
  loadCounts()
  await Promise.all([checkGeolocationStatus(), loadPage()])
  isLoading.value = false
  locateAlerts()
})

// Position of the addresses on the page.
const { geolocationAvailable, checkGeolocationStatus, batchLookupIPs } = useGeolocation()
const geoLookupResults = shallowRef(new Map())
const locateAlerts = async () => {
  if (!geolocationAvailable.value) return
  const unknown = [...new Set(alerts.value.map((a) => a.ip_address))]
    .filter((ip) => ip && !geoLookupResults.value.has(ip))
  if (!unknown.length) return
  try {
    const found = await batchLookupIPs(unknown)
    geoLookupResults.value = new Map([...geoLookupResults.value, ...found])
  } catch (error) {
    console.error('Failed to look up the position of the addresses:', error)
  }
}
const getGeoData = (ip) => (geolocationAvailable.value && geoLookupResults.value.get(ip)) || null

const tooltipVisible = ref(false)
const tooltipGeoData = ref(null)
const tooltipTargetElement = ref(null)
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

// Severity class of the event feed (.ev-icon / .ev-sev).
const evSev = (severity) => ({ critical: 'crit', high: 'high', medium: 'med' })[severity] || 'low'

const formatDate = (dateString) => {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  const diff = Date.now() - date
  const minutes = Math.floor(diff / 60000)
  const hours = Math.floor(diff / 3600000)
  const days = Math.floor(diff / 86400000)

  if (minutes < 1) return tr('Just now')
  if (minutes < 60) return tr('{0}m ago', [minutes])
  if (hours < 24) return tr('{0}h ago', [hours])
  if (days < 7) return tr('{0}d ago', [days])
  return showDate(date)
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
