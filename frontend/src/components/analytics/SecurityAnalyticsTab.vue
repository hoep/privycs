<template>
  <div class="space-y-8">
    <!-- Agent Selector & Time Range -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between space-y-4 sm:space-y-0">
      <div class="flex items-center space-x-4">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">Agent:</label>
        <select
          v-model="localSelectedAgent"
          @change="handleAgentChange"
          class="rounded-lg border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
        >
          <option v-for="agent in agents" :key="agent.id" :value="agent.id">
            {{ agent.hostname || agent.id }}
          </option>
        </select>
      </div>

      <div class="flex items-center space-x-4">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300">Time Range:</label>
        <select
          v-model="timeRange"
          @change="loadMetrics"
          class="rounded-lg border-gray-300 dark:border-gray-600 dark:bg-gray-800 text-sm"
        >
          <option value="1h">Last Hour</option>
          <option value="6h">Last 6 Hours</option>
          <option value="24h">Last 24 Hours</option>
          <option value="7d">Last 7 Days</option>
          <option value="30d">Last 30 Days</option>
        </select>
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatNumber(latestMetrics?.alerts_generated || 0) }}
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatNumber(latestMetrics?.events_processed_total || 0) }}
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ (latestMetrics?.processing_success_rate || 0).toFixed(1) }}%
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
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums">
                {{ formatNumber(latestMetrics?.active_threats || 0) }}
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
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">
          Alerts Over Time
        </h3>
        <v-chart
          :option="alertsChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Events Processing Rate -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">
          Events Processing Rate
        </h3>
        <v-chart
          :option="eventsChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Resource Usage (CPU & Memory) -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">
          Resource Usage
        </h3>
        <v-chart
          :option="resourceChartOption"
          :autoresize="true"
          class="h-80"
        />
      </div>

      <!-- Active Threats Trend -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">
          Active Threats Trend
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
      <h3 class="text-sm font-semibold text-gray-900 dark:text-white uppercase tracking-wider mb-4">
        CrowdSec vs Suricata Comparison
      </h3>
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
import { getLatestMetrics, getMetricsHistory } from '@/services/securityMetricsApi'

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
const timeRange = ref('24h')
const latestMetrics = ref(null)
const metricsHistory = ref([])
const isLoading = ref(false)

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

// Calculate time range
function getTimeRange() {
  const now = new Date()
  const from = new Date()

  switch (timeRange.value) {
    case '1h':
      from.setHours(now.getHours() - 1)
      break
    case '6h':
      from.setHours(now.getHours() - 6)
      break
    case '24h':
      from.setHours(now.getHours() - 24)
      break
    case '7d':
      from.setDate(now.getDate() - 7)
      break
    case '30d':
      from.setDate(now.getDate() - 30)
      break
  }

  return { from, to: now }
}

// Load metrics data
async function loadMetrics() {
  if (!localSelectedAgent.value) return

  isLoading.value = true
  try {
    // Load latest metrics
    latestMetrics.value = await getLatestMetrics(localSelectedAgent.value)

    // Load historical data
    const { from, to } = getTimeRange()
    const historyData = await getMetricsHistory(localSelectedAgent.value, from, to)
    metricsHistory.value = historyData.metrics || []
  } catch (error) {
    console.error('Failed to load metrics:', error)
  } finally {
    isLoading.value = false
  }
}

// Alerts Over Time Chart
const alertsChartOption = computed(() => {
  const timestamps = metricsHistory.value.map(m => new Date(m.timestamp).toLocaleTimeString())
  const alerts = metricsHistory.value.map(m => m.alerts_generated)

  return {
    tooltip: {
      trigger: 'axis'
    },
    xAxis: {
      type: 'category',
      data: timestamps,
      axisLabel: {
        rotate: 45
      }
    },
    yAxis: {
      type: 'value',
      name: 'Alerts'
    },
    series: [
      {
        name: 'Alerts',
        type: 'line',
        data: alerts,
        smooth: true,
        itemStyle: {
          color: '#ef4444'
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(239, 68, 68, 0.3)' },
              { offset: 1, color: 'rgba(239, 68, 68, 0)' }
            ]
          }
        }
      }
    ]
  }
})

// Events Processing Chart
const eventsChartOption = computed(() => {
  const timestamps = metricsHistory.value.map(m => new Date(m.timestamp).toLocaleTimeString())
  const total = metricsHistory.value.map(m => m.events_processed_total)
  const ok = metricsHistory.value.map(m => m.events_processed_ok)
  const failed = metricsHistory.value.map(m => m.events_processed_failed)

  return {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['Total', 'Success', 'Failed']
    },
    xAxis: {
      type: 'category',
      data: timestamps,
      axisLabel: {
        rotate: 45
      }
    },
    yAxis: {
      type: 'value',
      name: 'Events'
    },
    series: [
      {
        name: 'Total',
        type: 'line',
        data: total,
        itemStyle: { color: '#3b82f6' }
      },
      {
        name: 'Success',
        type: 'line',
        data: ok,
        itemStyle: { color: '#10b981' }
      },
      {
        name: 'Failed',
        type: 'line',
        data: failed,
        itemStyle: { color: '#ef4444' }
      }
    ]
  }
})

// Resource Usage Chart
const resourceChartOption = computed(() => {
  const timestamps = metricsHistory.value.map(m => new Date(m.timestamp).toLocaleTimeString())
  const cpu = metricsHistory.value.map(m => m.cpu_usage_percent)
  const memory = metricsHistory.value.map(m => m.memory_usage_mb)

  return {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['CPU (%)', 'Memory (MB)']
    },
    xAxis: {
      type: 'category',
      data: timestamps,
      axisLabel: {
        rotate: 45
      }
    },
    yAxis: [
      {
        type: 'value',
        name: 'CPU (%)',
        max: 100
      },
      {
        type: 'value',
        name: 'Memory (MB)'
      }
    ],
    series: [
      {
        name: 'CPU (%)',
        type: 'line',
        data: cpu,
        itemStyle: { color: '#8b5cf6' },
        yAxisIndex: 0
      },
      {
        name: 'Memory (MB)',
        type: 'line',
        data: memory,
        itemStyle: { color: '#06b6d4' },
        yAxisIndex: 1
      }
    ]
  }
})

// Active Threats Trend Chart
const threatsChartOption = computed(() => {
  const timestamps = metricsHistory.value.map(m => new Date(m.timestamp).toLocaleTimeString())
  const threats = metricsHistory.value.map(m => m.active_threats)
  const blocks = metricsHistory.value.map(m => m.block_decisions_total)

  return {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['Active Threats', 'Block Decisions']
    },
    xAxis: {
      type: 'category',
      data: timestamps,
      axisLabel: {
        rotate: 45
      }
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: 'Active Threats',
        type: 'bar',
        data: threats,
        itemStyle: { color: '#a855f7' }
      },
      {
        name: 'Block Decisions',
        type: 'line',
        data: blocks,
        itemStyle: { color: '#f59e0b' }
      }
    ]
  }
})

// Source Comparison Chart
const sourceComparisonChartOption = computed(() => {
  // This would require fetching both CrowdSec and Suricata metrics separately
  // For now, show placeholder data structure
  return {
    tooltip: {
      trigger: 'axis'
    },
    legend: {
      data: ['CrowdSec Alerts', 'Suricata Alerts']
    },
    xAxis: {
      type: 'category',
      data: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']
    },
    yAxis: {
      type: 'value'
    },
    series: [
      {
        name: 'CrowdSec Alerts',
        type: 'bar',
        data: [42, 38, 51, 47, 55, 49, 43],
        itemStyle: { color: '#3b82f6' }
      },
      {
        name: 'Suricata Alerts',
        type: 'bar',
        data: [85, 78, 91, 83, 97, 88, 81],
        itemStyle: { color: '#f97316' }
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
