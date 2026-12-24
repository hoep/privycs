<template>
  <div>
    <!-- Toolbar -->
    <div class="an-tools">
      <!-- Agent selector -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ localSelectedAgent === ALL_SITES ? 'All Sites' : (localSelectedAgent || 'Select Agent') }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-56 overflow-auto rounded-md bg-surface py-1 text-sm shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none">
            <MenuItem v-slot="{ active }">
              <button
                @click="handleAgentChange(ALL_SITES)"
                :class="[active ? 'bg-surface-hover' : '', localSelectedAgent === ALL_SITES ? 'text-primary-600 font-medium' : 'text-text', 'px-3 py-2 w-full text-left text-xs border-b border-border']"
              >All Sites</button>
            </MenuItem>
            <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
              <button
                @click="handleAgentChange(agent.id)"
                :class="[active ? 'bg-surface-hover' : '', localSelectedAgent === agent.id ? 'text-primary-600 font-medium' : 'text-text', 'px-3 py-2 w-full text-left text-xs']"
              >{{ agent.id }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="an-spacer"></div>

      <!-- Time range segments -->
      <div class="timeseg">
        <button
          v-for="option in timeRangeOptions"
          :key="option.value"
          :class="timeRange === option.value ? 'on' : ''"
          @click="timeRange = option.value; loadMetrics()"
        >{{ option.label }}</button>
      </div>

      <!-- Refresh -->
      <button class="iconbtn" @click="loadMetrics()">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/>
        </svg>
      </button>

      <!-- Data source badge: reflects adaptive table selection (raw vs aggregated) -->
      <span class="an-agg" :class="{ raw: isRawData }">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-2"/>
        </svg>
        {{ isRawData ? 'Raw Data' : 'Aggregated Data' }}
      </span>
    </div>

    <!-- KPI cards -->
    <div class="dx-kpis" v-if="aggregatedMetrics">
      <!-- Alerts Generated -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Alerts Generated</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M12 3l9 16H3z"/><path d="M12 10v4M12 17h.01"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatNumber(aggregatedMetrics.alerts_generated) }}</div>
        <div class="d">Security alerts detected</div>
      </div>

      <!-- Events Processed -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Events Processed</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="5" y="3" width="14" height="18" rx="2"/><path d="M9 8h6M9 12h6M9 16h4"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatNumber(aggregatedMetrics.events_processed_total) }}</div>
        <div class="d">Total events analyzed</div>
      </div>

      <!-- Success Rate -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Success Rate</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="9"/><path d="M8 12l3 3 5-6"/>
            </svg>
          </span>
        </div>
        <div class="v" style="color:var(--teal)">{{ aggregatedMetrics.processing_success_rate.toFixed(1) }}%</div>
        <div class="d">Processing efficiency</div>
      </div>

      <!-- Active Threats -->
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Active Threats</span>
          <span class="mk">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M12 8v4M12 16h.01"/>
            </svg>
          </span>
        </div>
        <div class="v">{{ formatNumber(aggregatedMetrics.active_threats) }}</div>
        <div class="d">Currently tracked</div>
      </div>
    </div>

    <!-- Charts grid -->
    <div class="ch-grid">
      <!-- Alerts over time -->
      <div class="ch-card">
        <div class="chh"><h3>Alerts over time</h3></div>
        <v-chart
          :option="alertsChartOption"
          :theme="currentTheme"
          :autoresize="true"
          class="echart"
        />
      </div>

      <!-- Events processing rate -->
      <div class="ch-card">
        <div class="chh"><h3>Events processing rate</h3></div>
        <v-chart
          :option="eventsChartOption"
          :theme="currentTheme"
          :autoresize="true"
          class="echart"
        />
      </div>

      <!-- Resource usage -->
      <div class="ch-card">
        <div class="chh"><h3>Resource usage</h3></div>
        <v-chart
          :option="resourceChartOption"
          :theme="currentTheme"
          :autoresize="true"
          class="echart"
        />
      </div>

      <!-- Active threats trend -->
      <div class="ch-card">
        <div class="chh"><h3>Active threats trend</h3></div>
        <v-chart
          :option="threatsChartOption"
          :theme="currentTheme"
          :autoresize="true"
          class="echart"
        />
      </div>

      <!-- Bans created and released per time period (full width) -->
      <div class="ch-card full">
        <div class="chh">
          <h3>Bans created and released per time period</h3>
          <p>Created (positive): CrowdSec ban decisions + Suricata auto-bans &nbsp;|&nbsp; Released (negative): Expired bans</p>
        </div>
        <v-chart
          :option="sourceComparisonChartOption"
          :theme="currentTheme"
          :autoresize="true"
          class="echart tall"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import { ChevronDownIcon } from '@heroicons/vue/20/solid'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import {
  ExclamationTriangleIcon,
  DocumentTextIcon,
  CheckCircleIcon,
  ShieldExclamationIcon
} from '@heroicons/vue/24/outline'
import { getLatestMetrics, getAllAgentsMetrics, getBanStatistics, getBanReleaseStatistics } from '@/services/securityMetricsApi'

// Sentinel agent id for the fleet-wide "All Sites" aggregation.
const ALL_SITES = '__all_sites__'

// Sum the numeric fields of several latest-metrics objects (fleet aggregation);
// rate/percent fields take the max instead of summing. Returns null if empty.
function aggregateLatest(items) {
  const valid = (items || []).filter(Boolean)
  if (!valid.length) return null
  const maxFields = new Set(['cpu_usage_percent', 'cpu_percent', 'memory_usage_percent', 'processing_success_rate'])
  const out = {}
  for (const m of valid) {
    for (const [k, v] of Object.entries(m)) {
      if (typeof v !== 'number') continue
      out[k] = maxFields.has(k) ? Math.max(out[k] || 0, v) : (out[k] || 0) + v
    }
  }
  return out
}

// Merge ban-stat rows from multiple agents, summing ban_count per (timestamp,
// source) so downstream bucketing (which assigns rather than adds per source)
// stays correct.
function mergeBanStats(rows) {
  const m = new Map()
  for (const s of rows || []) {
    const key = `${s.timestamp}|${s.source || ''}`
    if (!m.has(key)) m.set(key, { ...s })
    else m.get(key).ban_count = (m.get(key).ban_count || 0) + (s.ban_count || 0)
  }
  return [...m.values()]
}
import { getAdaptiveSecurityMetricsHistory } from '@/services/adaptiveSecurityMetricsApi'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

// Use chart theme composable for consistent theming
const { currentTheme, themeColors, isDarkMode, tooltipColors } = useChartTheme()

const props = defineProps({
  // Changes when the page is refreshed.
  refreshToken: {
    type: Number,
    default: 0
  },
  agents: {
    type: Array,
    required: true
  },
  selectedAgent: {
    type: String,
    default: null
  }
})

const emit = defineEmits(['agent-changed'])

const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

// State
const localSelectedAgent = ref(props.selectedAgent)
const timeRange = usePersistedRef('privycs:analytics-security-range', '1d')
const latestMetrics = ref(null)
const metricsHistory = ref([])
const crowdsecHistory = ref([])
const suricataHistory = ref([])
const banStatistics = ref([]) // Ban statistics from actual ban tables
const banReleaseStatistics = ref([]) // Ban release statistics from actual ban tables
const adaptiveMetadata = ref(null) // Metadata from adaptive table selection
const isRawData = computed(() => {
  const t = adaptiveMetadata.value?.table_type
  return t === 'raw' || t === '1min'
})
const isLoading = ref(false)

// Time range options (aligned with data retention policy)
const timeRangeOptions = [
  { value: '1h', label: '1H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' },
  { value: '1y', label: '1Y' }
]

// Handle agent change
function handleAgentChange(newAgentId) {
  localSelectedAgent.value = newAgentId
  // The other tabs show one site: they keep theirs.
  if (newAgentId !== ALL_SITES) emit('agent-changed', newAgentId)
  loadMetrics()
}

// Format large numbers
function formatNumber(num) {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

// Y-axis formatter for charts
function formatYAxis(value) {
  if (value >= 1000000) {
    return (value / 1000000).toFixed(1) + 'M'
  }
  if (value >= 1000) {
    return (value / 1000).toFixed(1) + 'K'
  }
  return value.toString()
}

// Calculate time range
function getTimeRange() {
  const now = new Date()
  const from = new Date()

  switch (timeRange.value) {
    case '1h':
      from.setHours(now.getHours() - 1)
      break
    case '1d':
      from.setDate(now.getDate() - 1)
      break
    case '1w':
    case '1W':
      from.setDate(now.getDate() - 7)
      break
    case '1m':
    case '1M':
      from.setMonth(now.getMonth() - 1)
      break
    case '1y':
    case '1Y':
      from.setFullYear(now.getFullYear() - 1)
      break
  }

  return { from, to: now }
}

// Generate X-axis ticks based on time range
// Returns array of objects with label and timestamp, matching 1:1 with metricsData
function generateXAxisTicks(metricsData) {
  if (!metricsData || metricsData.length === 0) return []

  const labels = []
  const range = timeRange.value

  metricsData.forEach(metric => {
    const date = new Date(metric.timestamp)
    let label = ''

    switch (range) {
      case '1h':
        // Show tick every 10 minutes (00, 10, 20, 30, 40, 50) - exact minutes only
        if (date.getMinutes() % 10 === 0 && date.getSeconds() < 10) {
          label = date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
        break

      case '1d':
        // Show tick every 4 hours (00:00, 04:00, 08:00, 12:00, 16:00, 20:00) - exact hours only
        if (date.getHours() % 4 === 0 && date.getMinutes() === 0 && date.getSeconds() < 10) {
          label = date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
        break

      case '1w':
      case '1W':
        // Show tick once per day at midnight (00:00)
        if (date.getHours() === 0 && date.getMinutes() === 0 && date.getSeconds() < 10) {
          label = date.toLocaleDateString('de-DE', { weekday: 'short', day: 'numeric' })
        }
        break

      case '1m':
      case '1M':
        // Show tick every 7 days at midnight
        if (date.getDate() % 7 === 1 && date.getHours() === 0 && date.getMinutes() === 0) {
          label = date.toLocaleDateString('de-DE', { day: 'numeric', month: 'short' })
        }
        break

      case '1y':
      case '1Y':
        // Show tick once per month (first day of month at midnight)
        if (date.getDate() === 1 && date.getHours() === 0 && date.getMinutes() === 0) {
          label = date.toLocaleDateString('de-DE', { month: 'short', year: '2-digit' })
        }
        break
    }

    labels.push({ label, timestamp: metric.timestamp })
  })

  return labels
}

// Load metrics data
async function loadMetrics() {
  if (!localSelectedAgent.value) return

  isLoading.value = true
  try {
    const { from, to } = getTimeRange()

    // Determine ban statistics interval based on time range
    const getBanInterval = () => {
      switch (timeRange.value) {
        case '1h': return 'minute'
        case '1d': return 'hour'
        case '1w': return 'hour'
        case '1m': return 'day'
        case '1y': return 'month'
        default: return 'hour'
      }
    }

    // "All Sites" aggregates the whole fleet; otherwise just the selected site.
    const isAllSites = localSelectedAgent.value === ALL_SITES
    const fleetIds = sortedAgents.value.map(a => a.id)
    const interval = getBanInterval()

    // Latest metrics: fleet-wide via getAllAgentsMetrics (summed), else single agent.
    const [crowdsecLatest, suricataLatest] = isAllSites
      ? await Promise.all([
          getAllAgentsMetrics(fleetIds, 'crowdsec').then(aggregateLatest).catch(() => null),
          getAllAgentsMetrics(fleetIds, 'suricata').then(aggregateLatest).catch(() => null),
        ])
      : await Promise.all([
          getLatestMetrics(localSelectedAgent.value, 'crowdsec').catch(() => null),
          getLatestMetrics(localSelectedAgent.value, 'suricata').catch(() => null),
        ])

    // Histories + ban stats per agent, then merged. Histories are concatenated
    // (the timestamp merge below sums them per bucket); ban stats are pre-merged
    // per (timestamp, source). For a single agent every merge is an identity.
    const histAgents = isAllSites ? fleetIds : [localSelectedAgent.value]
    const histPer = await Promise.all(histAgents.map(async (aid) => {
      const [ch, sh, bs, brs] = await Promise.all([
        getAdaptiveSecurityMetricsHistory(aid, from, to, 'crowdsec').catch(() => ({ metrics: [], metadata: null })),
        getAdaptiveSecurityMetricsHistory(aid, from, to, 'suricata').catch(() => ({ metrics: [], metadata: null })),
        getBanStatistics(aid, from, to, interval).catch(() => ({ statistics: [] })),
        getBanReleaseStatistics(aid, from, to, interval).catch(() => ({ statistics: [] })),
      ])
      return { ch, sh, bs, brs }
    }))
    const crowdsecHistoryData = { metrics: histPer.flatMap(p => p.ch.metrics || []), metadata: histPer.find(p => p.ch.metadata)?.ch.metadata || null }
    const suricataHistoryData = { metrics: histPer.flatMap(p => p.sh.metrics || []), metadata: histPer.find(p => p.sh.metadata)?.sh.metadata || null }
    const banStats = { statistics: mergeBanStats(histPer.flatMap(p => p.bs.statistics || [])) }
    const banReleaseStats = { statistics: mergeBanStats(histPer.flatMap(p => p.brs.statistics || [])) }

    // Store adaptive metadata (use CrowdSec metadata as representative)
    adaptiveMetadata.value = crowdsecHistoryData.metadata || suricataHistoryData.metadata

    // Store ban statistics
    banStatistics.value = banStats.statistics || []
    banReleaseStatistics.value = banReleaseStats.statistics || []

    // Aggregate latest metrics (sum values from both sources)
    latestMetrics.value = {
      alerts_generated: (crowdsecLatest?.alerts_generated || 0) + (suricataLatest?.alerts_generated || 0),
      events_processed_total: (crowdsecLatest?.events_processed_total || 0) + (suricataLatest?.events_processed_total || 0),
      events_processed_ok: (crowdsecLatest?.events_processed_ok || 0) + (suricataLatest?.events_processed_ok || 0),
      events_processed_failed: (crowdsecLatest?.events_processed_failed || 0) + (suricataLatest?.events_processed_failed || 0),
      active_threats: (crowdsecLatest?.active_threats || 0) + (suricataLatest?.active_threats || 0),
      memory_usage_mb: (crowdsecLatest?.memory_usage_mb || 0) + (suricataLatest?.memory_usage_mb || 0),
      cpu_usage_percent: Math.max(crowdsecLatest?.cpu_usage_percent || 0, suricataLatest?.cpu_usage_percent || 0),
      processing_success_rate: calculateSuccessRate(
        (crowdsecLatest?.events_processed_ok || 0) + (suricataLatest?.events_processed_ok || 0),
        (crowdsecLatest?.events_processed_total || 0) + (suricataLatest?.events_processed_total || 0)
      )
    }

    // Merge historical data by timestamp (aggregate values from both sources)
    const crowdsecMetrics = crowdsecHistoryData.metrics || []
    const suricataMetrics = suricataHistoryData.metrics || []

    // Store separate histories for comparison chart
    crowdsecHistory.value = crowdsecMetrics
    suricataHistory.value = suricataMetrics

    // Create a map with aggregated values by timestamp
    const timeMap = new Map()

    // Helper function to round timestamp to nearest 10 seconds for aggregation
    const roundTimestamp = (timestamp) => {
      const date = new Date(timestamp)
      // Round to nearest 10 seconds
      const seconds = date.getSeconds()
      const roundedSeconds = Math.floor(seconds / 10) * 10
      date.setSeconds(roundedSeconds, 0) // Set seconds and milliseconds
      return date.toISOString()
    }

    // Add CrowdSec metrics
    crowdsecMetrics.forEach(m => {
      const key = roundTimestamp(m.timestamp)
      if (!timeMap.has(key)) {
        timeMap.set(key, {
          timestamp: key,
          alerts_generated: 0,
          events_processed_total: 0,
          events_processed_ok: 0,
          events_processed_failed: 0,
          cpu_usage_percent: 0,
          memory_usage_mb: 0,
          active_threats: 0,
          block_decisions_total: 0
        })
      }
      const entry = timeMap.get(key)
      entry.alerts_generated += m.alerts_generated || 0
      entry.events_processed_total += m.events_processed_total || 0
      entry.events_processed_ok += m.events_processed_ok || 0
      entry.events_processed_failed += m.events_processed_failed || 0
      entry.memory_usage_mb += m.memory_usage_mb || 0
      entry.cpu_usage_percent = Math.max(entry.cpu_usage_percent, m.cpu_usage_percent || 0)
      entry.active_threats += m.active_threats || 0
      entry.block_decisions_total += m.block_decisions_total || 0
    })

    // Add Suricata metrics
    suricataMetrics.forEach(m => {
      const key = roundTimestamp(m.timestamp)
      if (!timeMap.has(key)) {
        timeMap.set(key, {
          timestamp: key,
          alerts_generated: 0,
          events_processed_total: 0,
          events_processed_ok: 0,
          events_processed_failed: 0,
          cpu_usage_percent: 0,
          memory_usage_mb: 0,
          active_threats: 0,
          block_decisions_total: 0
        })
      }
      const entry = timeMap.get(key)
      entry.alerts_generated += m.alerts_generated || 0
      entry.events_processed_total += m.events_processed_total || 0
      entry.events_processed_ok += m.events_processed_ok || 0
      entry.events_processed_failed += m.events_processed_failed || 0
      entry.memory_usage_mb += m.memory_usage_mb || 0
      entry.cpu_usage_percent = Math.max(entry.cpu_usage_percent, m.cpu_usage_percent || 0)
      entry.active_threats += m.active_threats || 0
      entry.block_decisions_total += m.block_decisions_total || 0
    })

    // Convert map to sorted array
    metricsHistory.value = Array.from(timeMap.values()).sort((a, b) =>
      new Date(a.timestamp) - new Date(b.timestamp)
    )
  } catch (error) {
    console.error('Failed to load metrics:', error)
  } finally {
    isLoading.value = false
  }
}

// Calculate success rate percentage
function calculateSuccessRate(ok, total) {
  if (total === 0) return 0
  return (ok / total) * 100
}

// Compute aggregated metrics from history for stat cards
// IMPORTANT: Backend returns DELTAS (MAX-MIN per minute), so we SUM them
const aggregatedMetrics = computed(() => {
  if (metricsHistory.value.length === 0) {
    return {
      alerts_generated: 0,
      events_processed_total: 0,
      processing_success_rate: 0,
      active_threats: 0
    }
  }

  // Sum all deltas from backend (backend already calculates MAX-MIN per minute)
  const totalNewAlerts = metricsHistory.value.reduce((sum, m) => sum + (m.alerts_generated || 0), 0)
  const totalNewEvents = metricsHistory.value.reduce((sum, m) => sum + (m.events_processed_total || 0), 0)
  const totalNewEventsOk = metricsHistory.value.reduce((sum, m) => sum + (m.events_processed_ok || 0), 0)

  // Active threats: use MAX value across period (GAUGE metric)
  const threats = Math.max(...metricsHistory.value.map(m => m.active_threats || 0))

  // Calculate success rate for the period
  const successRate = calculateSuccessRate(totalNewEventsOk, totalNewEvents)

  return {
    alerts_generated: totalNewAlerts,
    events_processed_total: totalNewEvents,
    processing_success_rate: successRate,
    active_threats: threats
  }
})

// Alerts Over Time Chart
const alertsChartOption = computed(() => {
  const chartData = metricsHistory.value.map(m => [m.timestamp, m.alerts_generated])

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const timestamp = params[0].value[0]
        let result = ''
        if (timestamp) {
          const date = new Date(timestamp)
          result = date.toLocaleString('de-DE', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
          }) + '<br/>'
        }
        params.forEach(param => {
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value[1]) + '<br/>'
        })
        return result
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: {
      type: 'value',
      name: 'Alerts',
      nameTextStyle: {
        color: tooltipColors.value.axisLabelColor
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: formatYAxis
      }
    },
    series: [
      {
        name: 'Alerts',
        type: 'bar',
        data: chartData,
        itemStyle: {
          color: themeColors.value[0],
          borderRadius: [4, 4, 0, 0]
        },
        barMaxWidth: 40
      }
    ]
  }
})

// Events Processing Chart
const eventsChartOption = computed(() => {
  const totalData = metricsHistory.value.map(m => [m.timestamp, m.events_processed_total])
  const okData = metricsHistory.value.map(m => [m.timestamp, m.events_processed_ok])
  const failedData = metricsHistory.value.map(m => [m.timestamp, m.events_processed_failed])

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const timestamp = params[0].value[0]
        let result = ''
        if (timestamp) {
          const date = new Date(timestamp)
          result = date.toLocaleString('de-DE', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
          }) + '<br/>'
        }
        params.forEach(param => {
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value[1]) + '<br/>'
        })
        return result
      }
    },
    legend: {
      data: ['Total', 'Success', 'Failed'],
      textStyle: {
        color: '#d1d5db'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: {
      type: 'value',
      name: 'Events',
      nameTextStyle: {
        color: tooltipColors.value.axisLabelColor
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: formatYAxis
      }
    },
    series: [
      {
        name: 'Total',
        type: 'line',
        data: totalData,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: themeColors.value[0]
        },
        itemStyle: { color: themeColors.value[0] }
      },
      {
        name: 'Success',
        type: 'line',
        data: okData,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: themeColors.value[2]
        },
        itemStyle: { color: themeColors.value[2] }
      },
      {
        name: 'Failed',
        type: 'line',
        data: failedData,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: themeColors.value[3]
        },
        itemStyle: { color: themeColors.value[3] }
      }
    ]
  }
})

// Resource Usage Chart
const resourceChartOption = computed(() => {
  const cpuData = metricsHistory.value.map(m => [m.timestamp, m.cpu_usage_percent])
  const memoryData = metricsHistory.value.map(m => [m.timestamp, m.memory_usage_mb])

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const timestamp = params[0].value[0]
        let result = ''
        if (timestamp) {
          const date = new Date(timestamp)
          result = date.toLocaleString('de-DE', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
          }) + '<br/>'
        }
        params.forEach(param => {
          let formattedValue
          if (param.seriesName === 'CPU (%)') {
            // CPU: max 1 decimal place
            formattedValue = param.value[1].toFixed(1) + '%'
          } else {
            formattedValue = formatYAxis(param.value)
          }
          result += param.marker + ' ' + param.seriesName + ': ' + formattedValue + '<br/>'
        })
        return result
      }
    },
    legend: {
      data: ['CPU (%)', 'Memory (MB)'],
      textStyle: {
        color: '#d1d5db'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'CPU (%)',
        max: 100,
        nameTextStyle: {
          color: tooltipColors.value.axisLabelColor
        },
        axisLabel: {
          color: tooltipColors.value.axisLabelColor
        },
        splitLine: {
          show: true
        }
      },
      {
        type: 'value',
        name: 'Memory (MB)',
        nameTextStyle: {
          color: tooltipColors.value.axisLabelColor
        },
        axisLabel: {
          color: tooltipColors.value.axisLabelColor,
          formatter: formatYAxis
        },
        splitLine: {
          show: false
        }
      }
    ],
    series: [
      {
        name: 'CPU (%)',
        type: 'line',
        data: cpuData,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: themeColors.value[0]
        },
        itemStyle: { color: themeColors.value[0] },
        yAxisIndex: 0
      },
      {
        name: 'Memory (MB)',
        type: 'line',
        data: memoryData,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: themeColors.value[3]
        },
        itemStyle: { color: themeColors.value[3] },
        yAxisIndex: 1
      }
    ]
  }
})

// Active Threats Trend Chart
const threatsChartOption = computed(() => {
  const threatsData = metricsHistory.value.map(m => [m.timestamp, m.active_threats])

  // Calculate Block Decisions from ban statistics (CrowdSec + Suricata summed per timestamp)
  // Create a map of timestamp -> total bans created
  const banMap = new Map()

  banStatistics.value.forEach(stat => {
    const timestamp = new Date(stat.timestamp)
    const key = timestamp.getTime()

    if (!banMap.has(key)) {
      banMap.set(key, 0)
    }

    banMap.set(key, banMap.get(key) + stat.ban_count)
  })

  // Map metricsHistory timestamps to ban counts (non-cumulative)
  const blocksData = metricsHistory.value.map(m => {
    const timestamp = new Date(m.timestamp)
    const key = timestamp.getTime()
    const newBlocks = banMap.get(key) || 0
    return [m.timestamp, newBlocks]
  })

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const timestamp = params[0].value[0]
        let result = ''
        if (timestamp) {
          const date = new Date(timestamp)
          result = date.toLocaleString('de-DE', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
          }) + '<br/>'
        }
        params.forEach(param => {
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value[1]) + '<br/>'
        })
        return result
      }
    },
    legend: {
      data: ['Active Threats', 'Block Decisions (Created)'],
      textStyle: {
        color: '#d1d5db'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'Active Threats',
        position: 'left',
        nameTextStyle: {
          color: tooltipColors.value.axisLabelColor
        },
        axisLabel: {
          color: tooltipColors.value.axisLabelColor,
          formatter: formatYAxis
        }
      },
      {
        type: 'value',
        name: 'Block Decisions',
        position: 'right',
        nameTextStyle: {
          color: tooltipColors.value.axisLabelColor
        },
        axisLabel: {
          color: tooltipColors.value.axisLabelColor,
          formatter: formatYAxis
        },
        splitLine: {
          show: false
        }
      }
    ],
    series: [
      {
        name: 'Active Threats',
        type: 'bar',
        yAxisIndex: 0,
        data: threatsData,
        itemStyle: { color: themeColors.value[0] }
      },
      {
        name: 'Block Decisions (Created)',
        type: 'bar',
        yAxisIndex: 1,
        data: blocksData,
        itemStyle: { color: themeColors.value[3] }
      }
    ]
  }
})

// Source Comparison Chart (CrowdSec vs Suricata BAN statistics with Releases)
const sourceComparisonChartOption = computed(() => {
  if (banStatistics.value.length === 0) {
    return {
      tooltip: {
        trigger: 'axis',
        backgroundColor: tooltipColors.value.backgroundColor,
        borderColor: tooltipColors.value.borderColor,
        textStyle: { color: tooltipColors.value.textColor }
      },
      xAxis: {
        type: 'category',
        data: [],
        axisLabel: { color: tooltipColors.value.axisLabelColor }
      },
      yAxis: {
        type: 'value',
        name: 'Bans Created / Released',
        nameTextStyle: { color: tooltipColors.value.axisLabelColor },
        axisLabel: { color: tooltipColors.value.axisLabelColor }
      },
      series: []
    }
  }

  // Group ban statistics by timestamp
  const timestampMap = new Map()

  banStatistics.value.forEach(stat => {
    const timestamp = new Date(stat.timestamp)
    const key = timestamp.getTime()

    if (!timestampMap.has(key)) {
      timestampMap.set(key, {
        timestamp: timestamp,
        crowdsec: 0,
        suricata: 0,
        crowdsecReleased: 0,
        suricataReleased: 0
      })
    }

    if (stat.source === 'crowdsec') {
      timestampMap.get(key).crowdsec = stat.ban_count
    } else if (stat.source === 'suricata') {
      timestampMap.get(key).suricata = stat.ban_count
    }
  })

  // Group ban release statistics by timestamp (as negative values)
  banReleaseStatistics.value.forEach(stat => {
    const timestamp = new Date(stat.timestamp)
    const key = timestamp.getTime()

    if (!timestampMap.has(key)) {
      timestampMap.set(key, {
        timestamp: timestamp,
        crowdsec: 0,
        suricata: 0,
        crowdsecReleased: 0,
        suricataReleased: 0
      })
    }

    if (stat.source === 'crowdsec') {
      timestampMap.get(key).crowdsecReleased = -stat.ban_count // Negative for releases
    } else if (stat.source === 'suricata') {
      timestampMap.get(key).suricataReleased = -stat.ban_count // Negative for releases
    }
  })

  // Sort by timestamp and extract arrays
  const sortedEntries = Array.from(timestampMap.values()).sort((a, b) =>
    a.timestamp.getTime() - b.timestamp.getTime()
  )

  // Convert to [timestamp, value] format for time axis
  const crowdsecBans = sortedEntries.map(entry => [entry.timestamp, entry.crowdsec])
  const suricataBans = sortedEntries.map(entry => [entry.timestamp, entry.suricata])
  const crowdsecReleased = sortedEntries.map(entry => [entry.timestamp, entry.crowdsecReleased])
  const suricataReleased = sortedEntries.map(entry => [entry.timestamp, entry.suricataReleased])

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: {
        color: tooltipColors.value.textColor
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const timestamp = params[0].value[0]
        let result = ''
        if (timestamp) {
          const date = new Date(timestamp)
          result = date.toLocaleString('de-DE', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit'
          }) + '<br/>'
        }
        let created = 0
        let released = 0
        params.forEach(param => {
          const value = Math.abs(param.value[1])
          if (param.value[1] >= 0) {
            created += value
            result += param.marker + ' ' + param.seriesName + ': +' + value + '<br/>'
          } else {
            released += value
            result += param.marker + ' ' + param.seriesName + ': -' + value + '<br/>'
          }
        })
        result += '<br/><strong>Net: ' + (created - released) + '</strong>'
        return result
      }
    },
    legend: {
      data: ['CrowdSec Bans', 'Suricata Bans', 'CrowdSec Released', 'Suricata Released'],
      textStyle: {
        color: '#d1d5db'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: (value) => {
          const date = new Date(value)
          return date.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
        }
      }
    },
    yAxis: {
      type: 'value',
      name: 'Bans Created / Released',
      nameTextStyle: {
        color: tooltipColors.value.axisLabelColor
      },
      axisLabel: {
        color: tooltipColors.value.axisLabelColor,
        formatter: function (value) {
          return value >= 0 ? '+' + formatYAxis(value) : formatYAxis(value)
        }
      }
    },
    series: [
      {
        name: 'CrowdSec Bans',
        type: 'bar',
        stack: 'total', // All series in same stack for vertical alignment
        data: crowdsecBans,
        itemStyle: {
          color: themeColors.value[0], // Primary theme color
          opacity: 0.9
        }
      },
      {
        name: 'Suricata Bans',
        type: 'bar',
        stack: 'total', // Same stack - stacks on top of CrowdSec
        data: suricataBans,
        itemStyle: {
          color: themeColors.value[1], // Second theme color
          opacity: 0.9
        }
      },
      {
        name: 'CrowdSec Released',
        type: 'bar',
        stack: 'total', // Same stack - negative values go below
        data: crowdsecReleased,
        itemStyle: {
          color: themeColors.value[2], // Third theme color
          opacity: 0.8
        }
      },
      {
        name: 'Suricata Released',
        type: 'bar',
        stack: 'total', // Same stack - stacks below CrowdSec releases
        data: suricataReleased,
        itemStyle: {
          color: themeColors.value[3], // Fourth theme color
          opacity: 0.8
        }
      }
    ]
  }
})

// Watch for agent changes
watch(() => props.selectedAgent, (newVal) => {
  localSelectedAgent.value = newVal
  loadMetrics()
})

// Initialize on mount
watch(() => props.refreshToken, loadMetrics)

onMounted(() => {
  if (localSelectedAgent.value) {
    loadMetrics()
  }
})
</script>

<style scoped>
/* ===== CANONICAL ANALYTICS TAB CSS (scoped) — paste verbatim into each tab's <style scoped> =====
   Design tokens (--card, --surface-2, --line, --line-2, --line-teal, --fg*, --teal, --mono)
   auto-flip for light mode at :root level, so NO `body.light{...}` overrides are needed. */

/* --- toolbar (.an-tools) --- */
.an-tools{display:flex;align-items:center;gap:12px;margin-bottom:22px;flex-wrap:wrap}
.an-sel{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:13px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 15px;cursor:pointer}
.an-sel:hover{border-color:var(--line-teal)}
.an-sel svg{width:13px;height:13px;color:var(--fg-4)}
.an-search{position:relative;min-width:180px}
.an-search svg{position:absolute;left:12px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--fg-4)}
.an-search input{width:100%;font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 12px 10px 34px;outline:none}
.an-spacer{flex:1}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 14px;cursor:pointer;transition:.18s}
.timeseg button.on{background:var(--teal);color:#04231d}
.an-agg{display:inline-flex;align-items:center;gap:8px;font-size:12.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:11px;padding:9px 14px}
.an-agg svg{width:14px;height:14px}
.an-agg.raw{color:#3B82F6;background:rgba(59,130,246,.1);border-color:rgba(59,130,246,.34)}
.iconbtn{width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center}
.iconbtn:hover{border-color:var(--line-teal);color:var(--teal)}
.iconbtn svg{width:16px;height:16px}

/* --- KPI cards (.dx-kpis / .dx-kpi) --- */
.dx-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.dx-kpi{position:relative;border:1px solid var(--line);border-radius:18px;background:var(--card);padding:20px 20px 22px;overflow:hidden;transition:.3s}
.dx-kpi:hover{border-color:var(--line-teal);transform:translateY(-2px);box-shadow:0 18px 40px -22px rgba(0,205,171,.4)}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:34px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}
.kpi2{grid-template-columns:1fr 1fr}
.kpi2 .v{font-size:40px}

/* --- chart cards (.ch-grid / .ch-card / .echart) --- */
.ch-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:18px}
.ch-card{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden}
.ch-card.full{grid-column:1 / -1}
.ch-card .chh{padding:18px 22px 0}
.ch-card .chh h3{font-size:16px;font-weight:700;margin:0}
.ch-card .chh p{font-size:12px;color:var(--fg-3);margin:5px 0 0}
.echart{width:100%;height:280px;padding:8px 10px 14px}
.echart.tall{height:340px}

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}.ch-grid{grid-template-columns:1fr}}
@media(max-width:680px){.dx-kpis{grid-template-columns:1fr}}
</style>
