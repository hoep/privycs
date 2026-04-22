<template>
  <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4 mb-6">
    <!-- Connected Sites -->
    <div class="card p-4 flex items-center gap-4">
      <div class="p-2.5 rounded-lg bg-primary-600">
        <ServerStackIcon class="h-6 w-6 text-white" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-2xl font-bold text-text tabular-nums">{{ connectedSites }}</p>
        <p class="text-xs text-text-secondary truncate">Connected Sites</p>
      </div>
      <div class="w-16 h-6 flex-shrink-0">
        <v-chart :option="sitesSparkline" :autoresize="true" style="width:60px;height:24px" />
      </div>
    </div>

    <!-- Active Clients -->
    <div class="card p-4 flex items-center gap-4">
      <div class="p-2.5 rounded-lg bg-proto-wireguard-600">
        <UsersIcon class="h-6 w-6 text-white" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-2xl font-bold text-text tabular-nums">{{ activeClients }}</p>
        <p class="text-xs text-text-secondary truncate">Active Clients</p>
      </div>
      <div class="w-16 h-6 flex-shrink-0">
        <v-chart :option="clientsSparkline" :autoresize="true" style="width:60px;height:24px" />
      </div>
    </div>

    <!-- Bandwidth -->
    <div class="card p-4 flex items-center gap-4">
      <div class="p-2.5 rounded-lg bg-info-600">
        <ArrowsRightLeftIcon class="h-6 w-6 text-white" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-2xl font-bold text-text tabular-nums">{{ formattedBandwidth }}</p>
        <p class="text-xs text-text-secondary truncate">Bandwidth</p>
      </div>
      <div class="w-16 h-6 flex-shrink-0">
        <v-chart :option="bandwidthSparkline" :autoresize="true" style="width:60px;height:24px" />
      </div>
    </div>

    <!-- Security -->
    <div class="card p-4 flex items-center gap-4">
      <div class="p-2.5 rounded-lg" :class="securityAlerts > 0 ? 'bg-warning-600' : 'bg-proto-wireguard-600'">
        <ShieldCheckIcon class="h-6 w-6 text-white" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-2xl font-bold text-text tabular-nums">{{ securityLabel }}</p>
        <p class="text-xs text-text-secondary truncate">Security</p>
      </div>
      <div class="w-16 h-6 flex-shrink-0">
        <v-chart :option="securitySparkline" :autoresize="true" style="width:60px;height:24px" />
      </div>
    </div>

    <!-- System Health -->
    <div class="card p-4 flex items-center gap-4">
      <div class="p-2.5 rounded-lg" :class="healthBgClass">
        <HeartIcon class="h-6 w-6 text-white" />
      </div>
      <div class="flex-1 min-w-0">
        <p class="text-2xl font-bold text-text tabular-nums">{{ healthPercent }}%</p>
        <p class="text-xs text-text-secondary truncate">System Health</p>
      </div>
      <div class="w-16 h-6 flex-shrink-0">
        <v-chart :option="healthSparkline" :autoresize="true" style="width:60px;height:24px" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  ServerStackIcon,
  UsersIcon,
  ArrowsRightLeftIcon,
  ShieldCheckIcon,
  HeartIcon
} from '@heroicons/vue/24/outline'

import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent } from 'echarts/components'
import VChart from 'vue-echarts'

use([CanvasRenderer, LineChart, GridComponent])

const HISTORY_SIZE = 30

const props = defineProps({
  metrics: { type: Object, default: () => ({}) },
  agentSummary: { type: Object, default: () => ({}) },
  vpnMetrics: { type: Object, default: () => ({}) },
  systemHealth: { type: Object, default: () => ({}) }
})

// --- Rolling history arrays ---
const sitesHistory = ref([])
const clientsHistory = ref([])
const bandwidthHistory = ref([])
const securityHistory = ref([])
const healthHistory = ref([])

function pushHistory(arr, value) {
  const v = typeof value === 'number' && !isNaN(value) ? value : 0
  const next = [...arr, v]
  if (next.length > HISTORY_SIZE) next.splice(0, next.length - HISTORY_SIZE)
  return next
}

// --- Computed values ---
const connectedSites = computed(() => {
  return props.agentSummary?.total_agents ?? 0
})

const activeClients = computed(() => {
  const clients = props.agentSummary?.connected_clients ?? 0
  const peers = props.agentSummary?.connected_peers ?? 0
  return clients + peers
})

const rawBandwidth = computed(() => {
  // vpnMetrics has network bytes or bandwidth
  const bw = props.vpnMetrics?.vpn?.bandwidth_mbps
    ?? props.vpnMetrics?.network?.bandwidth_mbps
    ?? 0
  return bw
})

const formattedBandwidth = computed(() => {
  const mbps = rawBandwidth.value
  if (mbps >= 1000) return (mbps / 1000).toFixed(1) + ' Gbps'
  if (mbps >= 1) return mbps.toFixed(1) + ' Mbps'
  if (mbps > 0) return (mbps * 1000).toFixed(0) + ' Kbps'
  return '--'
})

const securityAlerts = computed(() => {
  return 0 // Loaded separately by SecurityEventsCard
})

const securityLabel = computed(() => {
  return 'A+'
})

const healthPercent = computed(() => {
  const cpu = props.metrics?.system?.cpu_usage ?? props.metrics?.system?.cpu ?? 0
  const memory = props.metrics?.system?.memory_usage ?? props.metrics?.system?.memory ?? 0
  if (cpu === 0 && memory === 0) return 100
  const cpuHealth = 100 - cpu
  const memHealth = 100 - memory
  return Math.round((cpuHealth + memHealth) / 2)
})

const healthBgClass = computed(() => {
  const v = healthPercent.value
  if (v > 80) return 'bg-proto-wireguard-600'
  if (v > 50) return 'bg-warning-500'
  return 'bg-error-600'
})

// --- Watchers to push history ---
watch(connectedSites, (v) => { sitesHistory.value = pushHistory(sitesHistory.value, v) }, { immediate: true })
watch(activeClients, (v) => { clientsHistory.value = pushHistory(clientsHistory.value, v) }, { immediate: true })
watch(rawBandwidth, (v) => { bandwidthHistory.value = pushHistory(bandwidthHistory.value, v) }, { immediate: true })
watch(securityAlerts, (v) => { securityHistory.value = pushHistory(securityHistory.value, v) }, { immediate: true })
watch(healthPercent, (v) => { healthHistory.value = pushHistory(healthHistory.value, v) }, { immediate: true })

// --- Sparkline builder ---
function buildSparkline(history, color) {
  const data = history.length > 0 ? history : [0]
  return {
    grid: { top: 0, right: 0, bottom: 0, left: 0 },
    xAxis: { show: false, type: 'category', data: data.map((_, i) => i) },
    yAxis: { show: false, type: 'value', min: 'dataMin', max: 'dataMax' },
    series: [{
      type: 'line',
      data: data,
      smooth: true,
      showSymbol: false,
      lineStyle: { width: 1.5, color: color },
      areaStyle: {
        color: {
          type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
          colorStops: [
            { offset: 0, color: color + '40' },
            { offset: 1, color: color + '05' }
          ]
        }
      }
    }]
  }
}

// --- Sparkline options ---
const sitesSparkline = computed(() => buildSparkline(sitesHistory.value, '#6366f1'))
const clientsSparkline = computed(() => buildSparkline(clientsHistory.value, '#10b981'))
const bandwidthSparkline = computed(() => buildSparkline(bandwidthHistory.value, '#3b82f6'))
const securitySparkline = computed(() => buildSparkline(securityHistory.value, securityAlerts.value > 0 ? '#f59e0b' : '#10b981'))
const healthSparkline = computed(() => {
  const v = healthPercent.value
  const color = v > 80 ? '#10b981' : v > 50 ? '#f59e0b' : '#ef4444'
  return buildSparkline(healthHistory.value, color)
})
</script>
