<template>
  <div class="space-y-6">
    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="relative overflow-hidden card rounded-xl shadow-sm">
        <div class="p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-text-secondary">Total Flows</p>
              <p class="text-3xl font-bold text-text">{{ formatNumber(flowSummary.total_flows) }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ArrowsRightLeftIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
      <div class="relative overflow-hidden card rounded-xl shadow-sm">
        <div class="p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-text-secondary">Unique Destinations</p>
              <p class="text-3xl font-bold text-text">{{ formatNumber(flowSummary.unique_destinations) }}</p>
            </div>
            <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
              <GlobeAltIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-info-500"></div>
      </div>
      <div class="relative overflow-hidden card rounded-xl shadow-sm">
        <div class="p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-text-secondary">Protocol Distribution</p>
              <div class="flex items-center space-x-3 mt-1">
                <span v-for="(count, proto) in flowSummary.protocols" :key="proto"
                  class="inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium bg-surface-tertiary text-text-secondary">
                  {{ proto }}: {{ formatNumber(count) }}
                </span>
                <span v-if="!flowSummary.protocols || Object.keys(flowSummary.protocols).length === 0"
                  class="text-sm text-text-secondary">-</span>
              </div>
            </div>
            <div class="p-2.5 bg-surface-tertiary rounded-lg">
              <SignalIcon class="h-7 w-7 text-text-secondary" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-surface-tertiary"></div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="card rounded-xl shadow-sm p-4">
      <div class="flex flex-wrap items-center gap-3">
        <select v-model="filters.agent_id"
          class="px-3 py-1.5 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500">
          <option value="">All Agents</option>
          <option v-for="a in agents" :key="a.agent_id" :value="a.agent_id">{{ a.hostname || a.agent_id }}</option>
        </select>
        <select v-model="filters.protocol"
          class="px-3 py-1.5 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500">
          <option value="">All Protocols</option>
          <option value="tcp">TCP</option>
          <option value="udp">UDP</option>
        </select>
        <select v-model="filters.time_range"
          class="px-3 py-1.5 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500">
          <option value="15m">Last 15 min</option>
          <option value="1h">Last 1 hour</option>
          <option value="6h">Last 6 hours</option>
          <option value="24h">Last 24 hours</option>
          <option value="7d">Last 7 days</option>
        </select>
        <input v-model="filters.dst_port" type="text" placeholder="Port filter"
          class="w-24 px-3 py-1.5 bg-surface border border-border rounded-lg text-text text-sm focus:ring-2 focus:ring-primary-500" />
        <button @click="fetchData"
          class="inline-flex items-center px-3 py-1.5 bg-primary-600 text-white rounded-lg text-sm font-medium hover:bg-primary-700 transition-colors">
          <ArrowPathIcon class="h-4 w-4 mr-1" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Flows Table -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <h3 class="text-lg font-semibold text-text">Traffic Flows</h3>
          <span class="text-xs text-text-secondary">({{ flowData.table }})</span>
        </div>
        <div class="flex items-center space-x-2 text-sm text-text-secondary">
          <button @click="prevPage" :disabled="currentPage <= 1"
            :class="['px-2 py-1 rounded', currentPage <= 1 ? 'opacity-50 cursor-not-allowed' : 'hover:bg-surface-tertiary']">
            <ChevronLeftIcon class="h-4 w-4" />
          </button>
          <span>Page {{ currentPage }}</span>
          <button @click="nextPage" :disabled="flows.length < 50"
            :class="['px-2 py-1 rounded', flows.length < 50 ? 'opacity-50 cursor-not-allowed' : 'hover:bg-surface-tertiary']">
            <ChevronRightIcon class="h-4 w-4" />
          </button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Time</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Agent</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Protocol</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Destination:Port</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Process</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">RX</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">TX</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Conns</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="(flow, idx) in flows" :key="idx" class="hover:bg-surface-hover transition-colors">
              <td class="px-4 py-3 text-xs text-text-secondary whitespace-nowrap">{{ formatFlowTime(flow.time) }}</td>
              <td class="px-4 py-3 text-sm text-text">{{ getAgentName(flow.agent_id) }}</td>
              <td class="px-4 py-3">
                <span :class="[
                  'inline-flex items-center rounded px-1.5 py-0.5 text-xs font-medium',
                  flow.protocol === 'tcp' ? 'bg-primary-50 text-primary-700 dark:bg-primary-900/20 dark:text-primary-300' :
                  'bg-info-50 text-info-700 dark:bg-info-900/20 dark:text-info-300'
                ]">{{ flow.protocol }}</span>
              </td>
              <td class="px-4 py-3 text-sm text-text font-mono">{{ flow.dst_ip }}:{{ flow.dst_port }}</td>
              <td class="px-4 py-3 text-sm text-text-secondary">{{ flow.process_name || '-' }}</td>
              <td class="px-4 py-3 text-sm text-text-secondary text-right">{{ formatBytes(flow.rx_bytes) }}</td>
              <td class="px-4 py-3 text-sm text-text-secondary text-right">{{ formatBytes(flow.tx_bytes) }}</td>
              <td class="px-4 py-3 text-sm text-text text-right font-medium">{{ flow.connection_count }}</td>
            </tr>
            <tr v-if="flows.length === 0">
              <td colspan="8" class="px-6 py-8 text-center text-text-secondary text-sm">
                No traffic flows found for the selected filters and time range.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Top Destinations -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border">
        <h3 class="text-lg font-semibold text-text">Top Destinations</h3>
      </div>
      <div class="p-6 space-y-3">
        <div v-for="(dest, idx) in topDestinations" :key="idx" class="flex items-center space-x-3">
          <span class="w-6 text-xs text-text-secondary text-right">#{{ idx + 1 }}</span>
          <div class="flex-1">
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-mono text-text">{{ dest.dst_ip }}:{{ dest.dst_port }}</span>
              <span class="text-xs text-text-secondary">{{ formatNumber(dest.connection_count) }} connections</span>
            </div>
            <div class="h-2 bg-surface-tertiary rounded-full overflow-hidden">
              <div class="h-full bg-primary-500 rounded-full transition-all"
                :style="{ width: destBarWidth(dest) }"></div>
            </div>
          </div>
        </div>
        <div v-if="topDestinations.length === 0" class="text-center text-text-secondary text-sm py-4">
          No destination data available.
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import {
  ArrowsRightLeftIcon,
  GlobeAltIcon,
  SignalIcon,
  ArrowPathIcon,
  ChevronLeftIcon,
  ChevronRightIcon
} from '@heroicons/vue/24/outline'
import {
  listFlows, getTopDestinations, getFlowSummary,
  type TrafficFlow, type TopDestination, type FlowSummary
} from '@/services/trafficFlowApi'

const flows = ref<TrafficFlow[]>([])
const topDestinations = ref<TopDestination[]>([])
const flowSummary = ref<FlowSummary>({
  total_flows: 0, unique_destinations: 0, total_rx_bytes: 0, total_tx_bytes: 0, protocols: {}, table: ''
})
const flowData = ref({ table: '' })
const currentPage = ref(1)
const agents = ref<{ agent_id: string; hostname: string }[]>([])

const filters = ref({
  agent_id: '',
  protocol: '',
  time_range: '1h',
  dst_port: ''
})

const formatNumber = (n: number) => {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'K'
  return String(n || 0)
}

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let val = bytes
  while (val >= 1024 && i < units.length - 1) { val /= 1024; i++ }
  return val.toFixed(i > 0 ? 1 : 0) + ' ' + units[i]
}

const formatFlowTime = (t: string) => {
  if (!t) return '-'
  const d = new Date(t)
  return d.toLocaleTimeString()
}

const getAgentName = (agentId: string) => {
  const agent = agents.value.find(a => a.agent_id === agentId)
  return agent?.hostname || agentId
}

const destBarWidth = (dest: TopDestination) => {
  if (topDestinations.value.length === 0) return '0%'
  const max = topDestinations.value[0].connection_count
  return max > 0 ? Math.max(5, (dest.connection_count / max) * 100) + '%' : '0%'
}

const prevPage = () => {
  if (currentPage.value > 1) {
    currentPage.value--
    fetchFlows()
  }
}

const nextPage = () => {
  if (flows.value.length >= 50) {
    currentPage.value++
    fetchFlows()
  }
}

const fetchFlows = async () => {
  try {
    const result = await listFlows({
      agent_id: filters.value.agent_id || undefined,
      protocol: filters.value.protocol || undefined,
      dst_port: filters.value.dst_port || undefined,
      time_range: filters.value.time_range,
      page: currentPage.value
    })
    flows.value = result.flows
    flowData.value = { table: result.table }
  } catch (err: any) {
    console.error('Failed to load flows:', err)
  }
}

const fetchData = async () => {
  currentPage.value = 1
  try {
    const [, destsData, summaryData] = await Promise.all([
      fetchFlows(),
      getTopDestinations(filters.value.time_range),
      getFlowSummary(filters.value.time_range)
    ])
    topDestinations.value = destsData
    flowSummary.value = summaryData

    // Load agents for dropdown
    const { apiRequest } = await import('@/config/api')
    const agentsResp = await apiRequest('/api/v1/agents')
    agents.value = agentsResp.agents || agentsResp || []
  } catch (err: any) {
    console.error('Failed to load traffic flow data:', err)
  }
}

watch(() => filters.value.time_range, () => {
  currentPage.value = 1
  fetchData()
})

onMounted(fetchData)

defineExpose({ refresh: fetchData })
</script>
