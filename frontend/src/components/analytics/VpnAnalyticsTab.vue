<template>
  <div class="space-y-6">
    <TimeRangeSelector
      v-model="timeRange"
      :is-refreshing="isLoading"
      :metadata="metricsData"
      :last-updated="lastUpdated"
      @refresh="loadAllData"
    />

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <MetricCard
        title="Total VPN Traffic"
        :value="metricsData?.total_vpn_traffic_bytes || 0"
        format="bytes"
        :icon="LockClosedIcon"
        color="cyan"
        :metadata="metricsData"
      />
      <MetricCard
        title="Avg Connected Peers"
        :value="metricsData?.avg_connected_peers || 0"
        format="number"
        :icon="UsersIcon"
        color="purple"
      />
      <MetricCard
        title="Avg Latency"
        :value="metricsData?.avg_latency_ms || 0"
        unit="ms"
        format="number"
        :icon="ClockIcon"
        color="amber"
      />
      <MetricCard
        title="Connection Stability"
        :value="metricsData?.connection_stability || 0"
        format="percent"
        :icon="CheckCircleIcon"
        color="green"
      />
    </div>

    <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-6">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white mb-6">VPN Peers</h3>
      <div v-if="peersData && peersData.length > 0" class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-700">
            <tr>
              <th class="px-3 py-2 text-left text-xs font-medium text-gray-500 dark:text-gray-300">Peer</th>
              <th class="px-3 py-2 text-right text-xs font-medium text-gray-500 dark:text-gray-300">Traffic</th>
              <th class="px-3 py-2 text-right text-xs font-medium text-gray-500 dark:text-gray-300">Latency</th>
              <th class="px-3 py-2 text-center text-xs font-medium text-gray-500 dark:text-gray-300">Status</th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-for="peer in peersData" :key="peer.peer_public_key">
              <td class="px-3 py-2 text-sm font-mono text-gray-900 dark:text-white">{{ peer.peer_public_key.substring(0, 12) }}...</td>
              <td class="px-3 py-2 text-sm text-right">{{ formatBytes(peer.total_traffic_bytes) }}</td>
              <td class="px-3 py-2 text-sm text-right">{{ peer.avg_latency_ms?.toFixed(1) || 0 }} ms</td>
              <td class="px-3 py-2 text-center">
                <span :class="['px-2 py-1 text-xs rounded-full', peer.is_connected ? 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200' : 'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200']">
                  {{ peer.connection_status }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { LockClosedIcon, UsersIcon, ClockIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import MetricCard from './shared/MetricCard.vue'
import TimeRangeSelector from './shared/TimeRangeSelector.vue'
import { getVpnMetrics, getVpnTraffic, getVpnPeers, formatBytes } from '../../services/analyticsApi'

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
const peersData = ref(null)

let debounceTimer = null

async function loadAllData(useCache = true) {
  isLoading.value = true
  try {
    const [metrics, traffic, peers] = await Promise.all([
      getVpnMetrics(props.agentId, timeRange.value, useCache),
      getVpnTraffic(props.agentId, timeRange.value, useCache),
      getVpnPeers(props.agentId, timeRange.value, useCache)
    ])
    metricsData.value = metrics
    trafficData.value = traffic
    peersData.value = peers
    lastUpdated.value = new Date()
  } catch (error) {
    console.error('Failed to load VPN analytics data:', error)
  } finally {
    isLoading.value = false
  }
}

watch(timeRange, () => {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => loadAllData(false), 300)
})

onMounted(() => loadAllData())
onUnmounted(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
