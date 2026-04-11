<template>
  <div class="space-y-6">
    <!-- Controls -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Filters (LEFT) -->
      <div class="flex items-center gap-3">
        <!-- Agent Selector -->
        <label class="text-sm font-medium text-text whitespace-nowrap">Agent:</label>
        <Menu as="div" class="relative min-w-[180px]">
          <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2 pl-3 pr-10 text-left border border-border focus:outline-none focus:ring-2 focus:ring-primary-500">
            <span class="block truncate text-sm text-text">{{ selectedAgent || 'Select Agent' }}</span>
            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
            </span>
          </MenuButton>
          <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
            <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
              <MenuItem v-for="agent in agents" :key="agent" v-slot="{ active }">
                <button
                  @click="selectedAgent = agent"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-text',
                    selectedAgent === agent ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <span class="block truncate">{{ agent }}</span>
                  <span v-if="selectedAgent === agent" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Interface Filter -->
        <Menu v-if="interfaces.length > 0" as="div" class="relative min-w-[160px]">
          <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2 pl-3 pr-10 text-left border border-border focus:outline-none focus:ring-2 focus:ring-primary-500">
            <span class="block truncate text-sm text-text">{{ selectedInterface || 'All Interfaces' }}</span>
            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
            </span>
          </MenuButton>
          <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
            <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
              <MenuItem v-slot="{ active }">
                <button
                  @click="selectedInterface = null"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-text',
                    !selectedInterface ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <span class="block truncate">All Interfaces</span>
                  <span v-if="!selectedInterface" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
              <MenuItem v-for="iface in interfaces" :key="iface" v-slot="{ active }">
                <button
                  @click="selectedInterface = iface"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-text',
                    selectedInterface === iface ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <span class="block truncate">{{ iface }}</span>
                  <span v-if="selectedInterface === iface" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Time Range & Controls (RIGHT) -->
      <div class="flex items-center gap-4">
        <div class="flex items-center space-x-1 card p-0.5">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="timeRange = range.value"
            :class="[
              timeRange === range.value
                ? 'bg-primary-600 text-white font-semibold'
                : 'text-text hover:bg-surface-tertiary',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ range.label }}
          </button>
        </div>

        <!-- Refresh Button -->
        <button
          @click="loadData()"
          :disabled="loading"
          class="p-2 rounded-lg card hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-all duration-200"
          title="Refresh data"
        >
          <ArrowPathIcon :class="['h-4 w-4 text-text-secondary', { 'animate-spin': loading }]" />
        </button>

        <!-- Adaptive Table Badge -->
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <template v-else-if="chartData.length > 0">
      <!-- Stats Cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="card p-4">
          <p class="text-[11px] font-semibold text-text-secondary uppercase">IP Frag Fails</p>
          <p class="mt-1 text-2xl font-bold text-text tabular-nums">{{ formatNumber(latestStats.ipFragFails) }}</p>
          <p class="text-[11px] text-text-tertiary">Packets dropped (DF bit set)</p>
        </div>
        <div class="card p-4">
          <p class="text-[11px] font-semibold text-text-secondary uppercase">IP Frag Creates</p>
          <p class="mt-1 text-2xl font-bold text-text tabular-nums">{{ formatNumber(latestStats.ipFragCreates) }}</p>
          <p class="text-[11px] text-text-tertiary">Fragments created</p>
        </div>
        <div class="card p-4">
          <p class="text-[11px] font-semibold text-text-secondary uppercase">TX Dropped</p>
          <p class="mt-1 text-2xl font-bold text-warning-600 dark:text-warning-400 tabular-nums">{{ formatNumber(latestStats.txDropped) }}</p>
          <p class="text-[11px] text-text-tertiary">Across all interfaces</p>
        </div>
        <div class="card p-4">
          <p class="text-[11px] font-semibold text-text-secondary uppercase">TX Errors</p>
          <p class="mt-1 text-2xl font-bold text-text tabular-nums">{{ formatNumber(latestStats.txErrors) }}</p>
          <p class="text-[11px] text-text-tertiary">Across all interfaces</p>
        </div>
      </div>

      <!-- IP Fragmentation Over Time -->
      <div class="card p-6">
        <h3 class="text-sm font-semibold text-text mb-4">IP Fragmentation Over Time</h3>
        <v-chart :option="fragChartOption" :theme="currentTheme" :autoresize="true" class="h-80" />
      </div>

      <!-- TX Dropped Per Interface -->
      <div class="card p-6">
        <h3 class="text-sm font-semibold text-text mb-4">TX Dropped Per Interface</h3>
        <v-chart :option="txDroppedChartOption" :theme="currentTheme" :autoresize="true" class="h-80" />
      </div>

      <!-- TX Errors Per Interface -->
      <div class="card p-6">
        <h3 class="text-sm font-semibold text-text mb-4">TX Errors Per Interface</h3>
        <v-chart :option="txErrorsChartOption" :theme="currentTheme" :autoresize="true" class="h-80" />
      </div>
    </template>

    <!-- Empty State -->
    <div v-else class="card p-12 text-center">
      <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No fragmentation data</h3>
      <p class="mt-1 text-sm text-text-secondary">Data will appear after the first metrics collection cycle</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { ExclamationTriangleIcon, ArrowPathIcon, ChevronUpDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import { TitleComponent, TooltipComponent, LegendComponent, GridComponent } from 'echarts/components'
import { useChartTheme } from '@/composables/useChartTheme'
import { apiRequest } from '@/config/api'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'

use([CanvasRenderer, LineChart, BarChart, TitleComponent, TooltipComponent, LegendComponent, GridComponent])

const props = defineProps({
  agentId: { type: String, default: null }
})

const { currentTheme, themeColors, tooltipColors } = useChartTheme()

const timeRanges = [
  { value: '1h', label: '1H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' }
]

const timeRange = ref('1d')
const loading = ref(true)
const chartData = ref([])
const dataPoints = ref(0)
const dataSource = ref('')
const agents = ref([])
const selectedAgent = ref(null)
const selectedInterface = ref(null)
const adaptiveMetadata = ref(null)

// Load available agents
async function loadAgents() {
  try {
    const response = await apiRequest('/api/v1/agents')
    const agentList = (response || []).map(a => a.id)
    agents.value = agentList
    if (props.agentId) {
      selectedAgent.value = props.agentId
    } else if (agentList.length > 0) {
      selectedAgent.value = agentList[0]
    }
  } catch (e) {
    console.error('Failed to load agents:', e)
  }
}

async function loadData() {
  if (!selectedAgent.value) return
  loading.value = true
  try {
    const params = { time_range: timeRange.value, agent_id: selectedAgent.value }
    const response = await apiRequest('/api/v1/analytics/fragmentation', { params })
    chartData.value = response.data || []
    dataPoints.value = response.data_points || 0
    dataSource.value = response.table || ''

    // Build adaptive metadata for badge
    if (response.table) {
      adaptiveMetadata.value = {
        table_name: response.table,
        table_type: response.table.includes('hourly') ? 'hourly' : response.table.includes('5min') ? '5min' : 'raw',
        granularity: response.table.includes('hourly') ? '1 hour' : response.table.includes('5min') ? '5 minutes' : '1 minute',
        rows_returned: response.data_points || 0,
        reason: `${(response.data_points || 0).toLocaleString()} data points`
      }
    }
  } catch (e) {
    console.error('Failed to load fragmentation data:', e)
    chartData.value = []
  } finally {
    loading.value = false
  }
}

// Latest stats (last data point per interface, summed) - respects interface filter
const latestStats = computed(() => {
  if (chartData.value.length === 0) return { ipFragFails: 0, ipFragCreates: 0, txDropped: 0, txErrors: 0 }
  // Filter by selected interface if any
  let data = chartData.value
  if (selectedInterface.value) {
    data = data.filter(d => d.interface_name === selectedInterface.value)
  }
  if (data.length === 0) return { ipFragFails: 0, ipFragCreates: 0, txDropped: 0, txErrors: 0 }
  // Get latest timestamp
  const sorted = [...data].sort((a, b) => new Date(b.time) - new Date(a.time))
  const latestTime = sorted[0]?.time
  const latest = sorted.filter(d => d.time === latestTime)
  return {
    ipFragFails: latest[0]?.ip_frag_fails || 0,
    ipFragCreates: latest[0]?.ip_frag_creates || 0,
    txDropped: latest.reduce((sum, d) => sum + (d.tx_dropped || 0), 0),
    txErrors: latest.reduce((sum, d) => sum + (d.tx_errors || 0), 0)
  }
})

// Get unique interface names
const interfaces = computed(() => {
  const names = new Set(chartData.value.map(d => d.interface_name).filter(n => n && n !== '_global'))
  return [...names].sort()
})

// Filtered interfaces for chart display
const filteredInterfaces = computed(() => {
  if (selectedInterface.value) {
    return interfaces.value.filter(i => i === selectedInterface.value)
  }
  return interfaces.value
})

// Group data by interface for per-interface charts
function getSeriesForInterface(iface, field) {
  return chartData.value
    .filter(d => d.interface_name === iface)
    .map(d => [new Date(d.time).getTime(), d[field] || 0])
}

// Chart: IP Fragmentation (respects interface filter, falls back to first interface)
const fragChartOption = computed(() => {
  const globalIface = selectedInterface.value || interfaces.value[0] || '_global'
  const failsData = getSeriesForInterface(globalIface, 'ip_frag_fails')
  const createsData = getSeriesForInterface(globalIface, 'ip_frag_creates')

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: ['Frag Fails', 'Frag Creates'], textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: [
      { name: 'Frag Fails', type: 'line', data: failsData, smooth: true, symbolSize: 4, lineStyle: { width: 2, color: themeColors.value[3] }, itemStyle: { color: themeColors.value[3] }, areaStyle: { color: themeColors.value[3], opacity: 0.1 } },
      { name: 'Frag Creates', type: 'line', data: createsData, smooth: true, symbolSize: 4, lineStyle: { width: 2, color: themeColors.value[0] }, itemStyle: { color: themeColors.value[0] } }
    ]
  }
})

// Chart: TX Dropped per interface
const txDroppedChartOption = computed(() => {
  const colors = themeColors.value
  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: filteredInterfaces.value, textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', name: 'TX Dropped', nameTextStyle: { color: tooltipColors.value.axisLabelColor }, axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: filteredInterfaces.value.map((iface, idx) => ({
      name: iface,
      type: 'line',
      data: getSeriesForInterface(iface, 'tx_dropped'),
      smooth: true,
      symbolSize: 4,
      lineStyle: { width: 2, color: colors[idx % colors.length] },
      itemStyle: { color: colors[idx % colors.length] }
    }))
  }
})

// Chart: TX Errors per interface
const txErrorsChartOption = computed(() => {
  const colors = themeColors.value
  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: filteredInterfaces.value, textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', name: 'TX Errors', nameTextStyle: { color: tooltipColors.value.axisLabelColor }, axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: filteredInterfaces.value.map((iface, idx) => ({
      name: iface,
      type: 'line',
      data: getSeriesForInterface(iface, 'tx_errors'),
      smooth: true,
      symbolSize: 4,
      lineStyle: { width: 2, color: colors[idx % colors.length] },
      itemStyle: { color: colors[idx % colors.length] }
    }))
  }
})

function formatNumber(val) {
  if (val >= 1000000) return (val / 1000000).toFixed(1) + 'M'
  if (val >= 1000) return (val / 1000).toFixed(1) + 'k'
  return String(val)
}

function formatTimeAxis(value) {
  const d = new Date(value)
  if (timeRange.value === '1h') return d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  if (timeRange.value === '1d') return d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  return d.toLocaleDateString('de-DE', { month: '2-digit', day: '2-digit' })
}

watch([timeRange, selectedAgent], loadData)
onMounted(async () => {
  await loadAgents()
  await loadData()
})
</script>
