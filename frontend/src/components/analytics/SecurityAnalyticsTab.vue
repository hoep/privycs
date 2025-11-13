<template>
  <div class="space-y-8">
    <!-- Agent Selector & Time Range -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Agent Selector -->
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300 whitespace-nowrap">
          Agent:
        </label>
        <Listbox v-model="localSelectedAgent" @update:modelValue="handleAgentChange">
          <div class="relative min-w-[200px]">
            <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-800 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-indigo-500">
              <span class="block truncate text-sm text-gray-900 dark:text-gray-100">
                {{ agents.find(a => a.id === localSelectedAgent)?.hostname || localSelectedAgent }}
              </span>
              <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
              </span>
            </ListboxButton>
            <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
              <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                <ListboxOption v-slot="{ active, selected }" v-for="agent in agents" :key="agent.id" :value="agent.id" as="template">
                  <li :class="[active ? 'bg-indigo-600 text-white' : 'text-gray-900 dark:text-gray-100', 'relative cursor-pointer select-none py-2 pl-10 pr-4']">
                    <span :class="[selected ? 'font-medium' : 'font-normal', 'block truncate']">{{ agent.hostname || agent.id }}</span>
                    <span v-if="selected" class="absolute inset-y-0 left-0 flex items-center pl-3 text-indigo-600">
                      <CheckIcon class="h-5 w-5" aria-hidden="true" />
                    </span>
                  </li>
                </ListboxOption>
              </ListboxOptions>
            </transition>
          </div>
        </Listbox>
      </div>

      <!-- Time Range Selector & Adaptive Badge -->
      <div class="flex items-center gap-4">
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="option in timeRangeOptions"
            :key="option.value"
            @click="timeRange = option.value; loadMetrics()"
            :class="[
              timeRange === option.value
                ? 'bg-red-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ option.label }}
          </button>
        </div>
        <!-- Adaptive Table Badge -->
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- Key Metrics Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
      <!-- Alerts Generated -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Alerts Generated</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatNumber(aggregatedMetrics.alerts_generated) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
                <ExclamationTriangleIcon class="h-7 w-7 text-red-600 dark:text-red-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Security alerts detected</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-red-500 to-red-600"></div>
      </div>

      <!-- Events Processed -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Events Processed</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatNumber(aggregatedMetrics.events_processed_total) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                <DocumentTextIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Total events analyzed</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-blue-500 to-blue-600"></div>
      </div>

      <!-- Success Rate -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Success Rate</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ aggregatedMetrics.processing_success_rate.toFixed(1) }}%
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Processing efficiency</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-green-500 to-green-600"></div>
      </div>

      <!-- Active Threats -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Threats</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatNumber(aggregatedMetrics.active_threats) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-purple-100 dark:bg-purple-900/30 rounded-lg">
                <ShieldExclamationIcon class="h-7 w-7 text-purple-600 dark:text-purple-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Currently tracked</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-purple-500 to-purple-600"></div>
      </div>
    </div>

    <!-- Charts Section -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Alerts Over Time -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Alerts over time
        </h3>
        <v-chart
          :option="alertsChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Events Processing Rate -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Events processing rate
        </h3>
        <v-chart
          :option="eventsChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Resource Usage (CPU & Memory) -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Resource usage
        </h3>
        <v-chart
          :option="resourceChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Active Threats Trend -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Active threats trend
        </h3>
        <v-chart
          :option="threatsChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>
    </div>

    <!-- Source Comparison -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
        Bans created and released per time period
      </h3>
      <p class="text-xs text-gray-500 dark:text-gray-400 mb-4">
        Created (positive): CrowdSec ban decisions + Suricata auto-bans | Released (negative): Expired bans
      </p>
      <v-chart
        :option="sourceComparisonChartOption"
        :autoresize="true"
        class="h-96"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import { ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/20/solid'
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
import { getLatestMetrics, getBanStatistics, getBanReleaseStatistics } from '@/services/securityMetricsApi'
import { getAdaptiveSecurityMetricsHistory } from '@/services/adaptiveSecurityMetricsApi'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'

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

const props = defineProps({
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

// State
const localSelectedAgent = ref(props.selectedAgent)
const timeRange = ref('1d')
const latestMetrics = ref(null)
const metricsHistory = ref([])
const crowdsecHistory = ref([])
const suricataHistory = ref([])
const banStatistics = ref([]) // Ban statistics from actual ban tables
const banReleaseStatistics = ref([]) // Ban release statistics from actual ban tables
const adaptiveMetadata = ref(null) // Metadata from adaptive table selection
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
function handleAgentChange() {
  emit('agent-changed', localSelectedAgent.value)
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

    // Load metrics for both sources separately + ban statistics
    // Use adaptive API for history queries to enable intelligent table selection
    const [crowdsecLatest, suricataLatest, crowdsecHistoryData, suricataHistoryData, banStats, banReleaseStats] = await Promise.all([
      getLatestMetrics(localSelectedAgent.value, 'crowdsec').catch(err => {
        console.error('[loadMetrics] CrowdSec latest error:', err)
        return null
      }),
      getLatestMetrics(localSelectedAgent.value, 'suricata').catch(err => {
        console.error('[loadMetrics] Suricata latest error:', err)
        return null
      }),
      getAdaptiveSecurityMetricsHistory(localSelectedAgent.value, from, to, 'crowdsec').catch(err => {
        console.error('[loadMetrics] CrowdSec history error:', err)
        return { metrics: [], metadata: null }
      }),
      getAdaptiveSecurityMetricsHistory(localSelectedAgent.value, from, to, 'suricata').catch(err => {
        console.error('[loadMetrics] Suricata history error:', err)
        return { metrics: [], metadata: null }
      }),
      getBanStatistics(localSelectedAgent.value, from, to, getBanInterval()).catch(err => {
        console.error('[loadMetrics] Ban statistics error:', err)
        return { statistics: [] }
      }),
      getBanReleaseStatistics(localSelectedAgent.value, from, to, getBanInterval()).catch(err => {
        console.error('[loadMetrics] Ban release statistics error:', err)
        return { statistics: [] }
      })
    ])

    // Store adaptive metadata (use CrowdSec metadata as representative)
    adaptiveMetadata.value = crowdsecHistoryData.metadata || suricataHistoryData.metadata
    console.log('[loadMetrics] Adaptive metadata:', adaptiveMetadata.value)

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
  const ticks = generateXAxisTicks(metricsHistory.value)
  const timestamps = ticks.map(t => t.label)
  const alerts = metricsHistory.value.map(m => m.alerts_generated)

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: '#374151',
      textStyle: {
        color: '#f3f4f6'
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const dataIndex = params[0].dataIndex
        const timestamp = metricsHistory.value[dataIndex]?.timestamp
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
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value) + '<br/>'
        })
        return result
      }
    },
    xAxis: {
      type: 'category',
      data: timestamps,
      axisLabel: {
        color: '#9ca3af',
        interval: (index, value) => value !== '', // Only show labels for non-empty values
        hideOverlap: false
      },
      axisTick: {
        interval: (index, value) => value !== '' // Only show tick marks for labeled points
      }
    },
    yAxis: {
      type: 'value',
      name: 'Alerts',
      nameTextStyle: {
        color: '#9ca3af'
      },
      axisLabel: {
        color: '#9ca3af',
        formatter: formatYAxis
      }
    },
    series: [
      {
        name: 'Alerts',
        type: 'bar',
        data: alerts,
        itemStyle: {
          color: '#ef4444',
          borderRadius: [4, 4, 0, 0]
        },
        barMaxWidth: 40
      }
    ]
  }
})

// Events Processing Chart
const eventsChartOption = computed(() => {
  const ticks = generateXAxisTicks(metricsHistory.value)
  const timestamps = ticks.map(t => t.label)
  const total = metricsHistory.value.map(m => m.events_processed_total)
  const ok = metricsHistory.value.map(m => m.events_processed_ok)
  const failed = metricsHistory.value.map(m => m.events_processed_failed)

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: '#374151',
      textStyle: {
        color: '#f3f4f6'
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const dataIndex = params[0].dataIndex
        const timestamp = metricsHistory.value[dataIndex]?.timestamp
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
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value) + '<br/>'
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
      type: 'category',
      data: timestamps,
      axisLabel: {
        color: '#9ca3af',
        interval: (index, value) => value !== '', // Only show labels for non-empty values
        hideOverlap: false
      },
      axisTick: {
        interval: (index, value) => value !== '' // Only show tick marks for labeled points
      }
    },
    yAxis: {
      type: 'value',
      name: 'Events',
      nameTextStyle: {
        color: '#9ca3af'
      },
      axisLabel: {
        color: '#9ca3af',
        formatter: formatYAxis
      }
    },
    series: [
      {
        name: 'Total',
        type: 'line',
        data: total,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: '#3b82f6'
        },
        itemStyle: { color: '#3b82f6' }
      },
      {
        name: 'Success',
        type: 'line',
        data: ok,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: '#10b981'
        },
        itemStyle: { color: '#10b981' }
      },
      {
        name: 'Failed',
        type: 'line',
        data: failed,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: '#ef4444'
        },
        itemStyle: { color: '#ef4444' }
      }
    ]
  }
})

// Resource Usage Chart
const resourceChartOption = computed(() => {
  const ticks = generateXAxisTicks(metricsHistory.value)
  const timestamps = ticks.map(t => t.label)
  const cpu = metricsHistory.value.map(m => m.cpu_usage_percent)
  const memory = metricsHistory.value.map(m => m.memory_usage_mb)

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: '#374151',
      textStyle: {
        color: '#f3f4f6'
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const dataIndex = params[0].dataIndex
        const timestamp = metricsHistory.value[dataIndex]?.timestamp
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
            formattedValue = param.value.toFixed(1) + '%'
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
      type: 'category',
      data: timestamps,
      axisLabel: {
        color: '#9ca3af',
        interval: (index, value) => value !== '', // Only show labels for non-empty values
        hideOverlap: false
      },
      axisTick: {
        interval: (index, value) => value !== '' // Only show tick marks for labeled points
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'CPU (%)',
        max: 100,
        nameTextStyle: {
          color: '#9ca3af'
        },
        axisLabel: {
          color: '#9ca3af'
        },
        splitLine: {
          show: true
        }
      },
      {
        type: 'value',
        name: 'Memory (MB)',
        nameTextStyle: {
          color: '#9ca3af'
        },
        axisLabel: {
          color: '#9ca3af',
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
        data: cpu,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: '#8b5cf6'
        },
        itemStyle: { color: '#8b5cf6' },
        yAxisIndex: 0
      },
      {
        name: 'Memory (MB)',
        type: 'line',
        data: memory,
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: {
          width: 3,
          color: '#06b6d4'
        },
        itemStyle: { color: '#06b6d4' },
        yAxisIndex: 1
      }
    ]
  }
})

// Active Threats Trend Chart
const threatsChartOption = computed(() => {
  const ticks = generateXAxisTicks(metricsHistory.value)
  const timestamps = ticks.map(t => t.label)
  const threats = metricsHistory.value.map(m => m.active_threats)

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
  const blocks = metricsHistory.value.map(m => {
    const timestamp = new Date(m.timestamp)
    const key = timestamp.getTime()
    const newBlocks = banMap.get(key) || 0
    return newBlocks
  })

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: '#374151',
      textStyle: {
        color: '#f3f4f6'
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const dataIndex = params[0].dataIndex
        const timestamp = metricsHistory.value[dataIndex]?.timestamp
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
          result += param.marker + ' ' + param.seriesName + ': ' + formatYAxis(param.value) + '<br/>'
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
      type: 'category',
      data: timestamps,
      axisLabel: {
        color: '#9ca3af',
        interval: (index, value) => value !== '', // Only show labels for non-empty values
        hideOverlap: false
      },
      axisTick: {
        interval: (index, value) => value !== '' // Only show tick marks for labeled points
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'Active Threats',
        position: 'left',
        nameTextStyle: {
          color: '#9ca3af'
        },
        axisLabel: {
          color: '#9ca3af',
          formatter: formatYAxis
        }
      },
      {
        type: 'value',
        name: 'Block Decisions',
        position: 'right',
        nameTextStyle: {
          color: '#9ca3af'
        },
        axisLabel: {
          color: '#9ca3af',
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
        data: threats,
        itemStyle: { color: '#a855f7' }
      },
      {
        name: 'Block Decisions (Created)',
        type: 'bar',
        yAxisIndex: 1,
        data: blocks,
        itemStyle: { color: '#f59e0b' }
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
        backgroundColor: 'rgba(17, 24, 39, 0.95)',
        borderColor: '#374151',
        textStyle: { color: '#f3f4f6' }
      },
      xAxis: {
        type: 'category',
        data: [],
        axisLabel: { color: '#9ca3af' }
      },
      yAxis: {
        type: 'value',
        name: 'Bans Created / Released',
        nameTextStyle: { color: '#9ca3af' },
        axisLabel: { color: '#9ca3af' }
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

  // Generate filtered timestamps using same logic as other charts
  const banMetrics = sortedEntries.map(entry => ({ timestamp: entry.timestamp.toISOString() }))
  const ticks = generateXAxisTicks(banMetrics)
  const timestamps = ticks.map(t => t.label)

  const crowdsecBans = sortedEntries.map(entry => entry.crowdsec)
  const suricataBans = sortedEntries.map(entry => entry.suricata)
  const crowdsecReleased = sortedEntries.map(entry => entry.crowdsecReleased)
  const suricataReleased = sortedEntries.map(entry => entry.suricataReleased)

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: '#374151',
      textStyle: {
        color: '#f3f4f6'
      },
      formatter: function (params) {
        if (!params || params.length === 0) return ''
        const dataIndex = params[0].dataIndex
        const timestamp = sortedEntries[dataIndex]?.timestamp
        let result = ''
        if (timestamp) {
          result = timestamp.toLocaleString('de-DE', {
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
          const value = Math.abs(param.value)
          if (param.value >= 0) {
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
      type: 'category',
      data: timestamps,
      axisLabel: {
        color: '#9ca3af',
        interval: (index, value) => value !== '', // Only show labels for non-empty values
        hideOverlap: false
      },
      axisTick: {
        interval: (index, value) => value !== '' // Only show tick marks for labeled points
      }
    },
    yAxis: {
      type: 'value',
      name: 'Bans Created / Released',
      nameTextStyle: {
        color: '#9ca3af'
      },
      axisLabel: {
        color: '#9ca3af',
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
          color: '#3b82f6', // Blue for CrowdSec created
          opacity: 0.9
        }
      },
      {
        name: 'Suricata Bans',
        type: 'bar',
        stack: 'total', // Same stack - stacks on top of CrowdSec
        data: suricataBans,
        itemStyle: {
          color: '#f97316', // Orange for Suricata created
          opacity: 0.9
        }
      },
      {
        name: 'CrowdSec Released',
        type: 'bar',
        stack: 'total', // Same stack - negative values go below
        data: crowdsecReleased,
        itemStyle: {
          color: '#10b981', // Green for CrowdSec released (distinct contrast)
          opacity: 0.8
        }
      },
      {
        name: 'Suricata Released',
        type: 'bar',
        stack: 'total', // Same stack - stacks below CrowdSec releases
        data: suricataReleased,
        itemStyle: {
          color: '#8b5cf6', // Purple for Suricata released (distinct contrast)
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
onMounted(() => {
  if (localSelectedAgent.value) {
    loadMetrics()
  }
})
</script>
