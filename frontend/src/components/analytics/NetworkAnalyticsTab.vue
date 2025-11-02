<template>
  <div class="space-y-6">
    <!-- Time Range Selector -->
    <TimeRangeSelector
      v-model="timeRange"
      :is-refreshing="isLoading"
      :metadata="metricsData"
      :last-updated="lastUpdated"
      @refresh="loadAllData"
    />

    <!-- Metrics Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <MetricCard
        title="Total Traffic"
        :value="metricsData?.total_traffic_bytes || 0"
        format="bytes"
        :icon="ArrowsRightLeftIcon"
        color="blue"
        :metadata="metricsData"
      />

      <MetricCard
        title="Average Bandwidth"
        :value="metricsData?.avg_bandwidth_mbps || 0"
        :unit="formatBandwidthUnit(metricsData?.avg_bandwidth_mbps)"
        format="custom"
        :icon="SignalIcon"
        color="green"
        :metadata="metricsData"
      />

      <MetricCard
        title="Active Interfaces"
        :value="metricsData?.active_interfaces || 0"
        format="number"
        :icon="ServerIcon"
        color="cyan"
        :metadata="metricsData"
      />

      <MetricCard
        title="Network Efficiency"
        subtitle="Packets per MB"
        :value="metricsData?.network_efficiency || 0"
        format="number"
        :icon="BoltIcon"
        color="purple"
        :metadata="metricsData"
      />
    </div>

    <!-- RX/TX Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <MetricCard
        title="Total RX"
        subtitle="Received"
        :value="metricsData?.total_rx_bytes || 0"
        format="bytes"
        :icon="ArrowDownTrayIcon"
        color="blue"
      />

      <MetricCard
        title="Total TX"
        subtitle="Transmitted"
        :value="metricsData?.total_tx_bytes || 0"
        format="bytes"
        :icon="ArrowUpTrayIcon"
        color="green"
      />
    </div>

    <!-- Traffic Over Time Chart -->
    <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Network Traffic Over Time</h3>
        <div class="flex items-center gap-2 text-sm text-gray-500 dark:text-gray-400">
          <span>{{ trafficData?.length || 0 }} data points</span>
        </div>
      </div>
      <NetworkTrafficChart
        v-if="!isLoading && trafficData"
        :data="trafficData"
        :time-range="timeRange"
      />
      <div v-else-if="isLoading" class="h-96 flex items-center justify-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
      <div v-else class="h-96 flex items-center justify-center text-gray-500 dark:text-gray-400">
        No traffic data available
      </div>
    </div>

    <!-- Bandwidth by Interface Chart -->
    <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <div class="flex items-center justify-between mb-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Bandwidth Distribution by Interface</h3>
      </div>
      <BandwidthByInterfaceChart
        v-if="!isLoading && interfacesData"
        :data="interfacesData"
      />
      <div v-else-if="isLoading" class="h-96 flex items-center justify-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
      <div v-else class="h-96 flex items-center justify-center text-gray-500 dark:text-gray-400">
        No interface data available
      </div>
    </div>

    <!-- Interface Status & Comparison -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Interface Status Heatmap -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-6">Interface Availability</h3>
        <InterfaceStatusHeatmap
          v-if="!isLoading && interfacesData"
          :data="interfacesData"
        />
        <div v-else-if="isLoading" class="h-64 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
      </div>

      <!-- Interface Comparison Table -->
      <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-6">Interface Statistics</h3>
        <InterfaceComparisonTable
          v-if="!isLoading && interfacesData"
          :data="interfacesData"
        />
        <div v-else-if="isLoading" class="h-64 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import {
  ArrowsRightLeftIcon,
  SignalIcon,
  ServerIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon
} from '@heroicons/vue/24/outline'
import MetricCard from './shared/MetricCard.vue'
import TimeRangeSelector from './shared/TimeRangeSelector.vue'
import NetworkTrafficChart from './NetworkTrafficChart.vue'
import BandwidthByInterfaceChart from './BandwidthByInterfaceChart.vue'
import InterfaceStatusHeatmap from './InterfaceStatusHeatmap.vue'
import InterfaceComparisonTable from './InterfaceComparisonTable.vue'
import { getNetworkMetrics, getNetworkTraffic, getNetworkInterfaces } from '../../services/analyticsApi'

const props = defineProps({
  agentId: {
    type: String,
    required: true
  }
})

const timeRange = ref('1h')
const isLoading = ref(false)
const lastUpdated = ref(null)

const metricsData = ref(null)
const trafficData = ref(null)
const interfacesData = ref(null)

let debounceTimer = null

async function loadAllData(useCache = true) {
  isLoading.value = true

  try {
    const [metrics, traffic, interfaces] = await Promise.all([
      getNetworkMetrics(props.agentId, timeRange.value, useCache),
      getNetworkTraffic(props.agentId, timeRange.value, useCache),
      getNetworkInterfaces(props.agentId, timeRange.value, useCache)
    ])

    metricsData.value = metrics
    trafficData.value = traffic
    interfacesData.value = interfaces
    lastUpdated.value = new Date()
  } catch (error) {
    console.error('Failed to load network analytics data:', error)
  } finally {
    isLoading.value = false
  }
}

function formatBandwidthUnit(mbps) {
  if (!mbps) return ''
  if (mbps >= 1000) return 'Gbps'
  return 'Mbps'
}

// Watch time range with debouncing
watch(timeRange, () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    loadAllData(false) // Don't use cache when time range changes
  }, 300)
})

onMounted(() => {
  loadAllData()
})

onUnmounted(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
