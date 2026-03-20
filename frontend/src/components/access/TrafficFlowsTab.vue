<template>
  <div class="space-y-6">
    <!-- Summary Cards (4 cards: Total Flows, Unique Destinations, TCP, UDP) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Flows</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatNumber(flowSummary.total_flows) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <ArrowsRightLeftIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Total connections in time range</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unique Destinations</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatNumber(flowSummary.unique_destinations) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <GlobeAltIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Distinct destination IPs</p>
        </div>
        <div class="h-1 bg-info-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">TCP Flows</p>
              <p class="mt-3 text-4xl font-bold text-primary-600 dark:text-primary-400 tabular-nums leading-tight">{{ formatNumber(flowSummary.protocols?.tcp || 0) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <SignalIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">TCP connection flows</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">UDP Flows</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ formatNumber(flowSummary.protocols?.udp || 0) }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">UDP connection flows</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="card rounded-xl shadow-sm p-4">
      <div class="flex flex-wrap items-center gap-3">
        <!-- Agent Filter (HeadlessUI Menu, Users pattern) -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
            {{ selectedAgentLabel }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.agent_id = ''; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    All Agents
                  </button>
                </MenuItem>
                <MenuItem v-for="a in agents" :key="a.agent_id" v-slot="{ active }">
                  <button @click="filters.agent_id = a.agent_id; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <ServerIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    {{ a.hostname || a.agent_id }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Protocol Filter (HeadlessUI Menu, Users pattern) -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
            {{ filters.protocol ? filters.protocol.toUpperCase() : 'All Protocols' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute left-0 z-10 mt-2 w-44 origin-top-left divide-y divide-border rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.protocol = ''; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    All Protocols
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.protocol = 'tcp'; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    TCP
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.protocol = 'udp'; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    UDP
                  </button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.protocol = 'icmp'; fetchData()"
                    :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <SignalIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" />
                    ICMP
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Port Filter -->
        <div class="relative">
          <input v-model="filters.dst_port" type="text" placeholder="Port..."
            @keyup.enter="fetchData()"
            class="block w-24 rounded-md border-0 py-1.5 pl-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface" />
        </div>

        <!-- Time Range Selector (Alerts pattern: 1H/1D/1W/1M/1Y) -->
        <div class="flex items-center space-x-1 card border border-border rounded-lg p-0.5 ml-auto">
          <button
            v-for="range in timeRanges"
            :key="range.value"
            @click="selectTimeRange(range.value)"
            :class="[
              filters.time_range === range.value
                ? 'bg-primary-600 text-white font-semibold'
                : 'text-text hover:bg-surface-tertiary',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ range.label }}
          </button>
        </div>

        <!-- Data Source Badge -->
        <span :class="[
          'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset',
          flowData.table === 'traffic_flows_timeseries'
            ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/20 dark:text-success-300 dark:ring-success-500/20'
            : 'bg-surface-tertiary text-text-secondary ring-border'
        ]">
          {{ flowData.table === 'traffic_flows_timeseries' ? 'Raw Data' : 'Aggregated' }}
          <span class="ml-1 text-text-tertiary">({{ sortedFlows.length }})</span>
        </span>

        <!-- Refresh -->
        <button @click="fetchData()"
          class="inline-flex items-center px-3 py-1.5 card border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors">
          <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', refreshing && 'animate-spin']" />
          Refresh
        </button>
      </div>
    </div>

    <!-- Flows Table (Users pattern: header sorting, pagination 20/page) -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <h3 class="text-lg font-semibold text-text">Traffic Flows</h3>
          <span class="text-xs text-text-tertiary">({{ flowData.table }})</span>
        </div>
        <div v-if="totalPages > 1" class="flex items-center space-x-1">
          <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
            <ChevronLeftIcon class="h-5 w-5" />
          </button>
          <span class="text-sm text-text-secondary px-2">
            {{ ((currentPage - 1) * pageSize) + 1 }}-{{ Math.min(currentPage * pageSize, sortedFlows.length) }} of {{ sortedFlows.length }}
          </span>
          <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages"
            class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
            <ChevronRightIcon class="h-5 w-5" />
          </button>
        </div>
      </div>
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('time')" class="group inline-flex">
                  Time
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'time' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'time' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('agent_id')" class="group inline-flex">
                  Agent
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('protocol')" class="group inline-flex">
                  Protocol
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('src_ip')" class="group inline-flex">
                  Source
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'src_ip' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'src_ip' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('dst_ip')" class="group inline-flex">
                  Destination:Port
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'dst_ip' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'dst_ip' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Process</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('rx_bytes')" class="group inline-flex">
                  RX
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'rx_bytes' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'rx_bytes' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('tx_bytes')" class="group inline-flex">
                  TX
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'tx_bytes' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'tx_bytes' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('connection_count')" class="group inline-flex">
                  Conns
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'connection_count' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'connection_count' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="(flow, idx) in paginatedFlows" :key="idx" class="hover:bg-surface-hover transition-colors">
              <td class="px-4 py-3 text-xs text-text-secondary whitespace-nowrap">{{ formatFlowTime(flow.time) }}</td>
              <td class="px-4 py-3 text-xs text-text">{{ getAgentName(flow.agent_id) }}</td>
              <td class="px-6 py-4">
                <span :class="[
                  'inline-flex items-center rounded-md px-2 py-1 text-xs font-bold ring-1 ring-inset',
                  flow.protocol === 'tcp'
                    ? 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-300 dark:ring-primary-500/20'
                    : flow.protocol === 'udp'
                    ? 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/20 dark:text-success-300 dark:ring-success-500/20'
                    : 'bg-warning-50 text-warning-700 ring-warning-600/20 dark:bg-warning-900/20 dark:text-warning-300 dark:ring-warning-500/20'
                ]">{{ flow.protocol }}</span>
              </td>
              <td class="px-4 py-3 text-xs text-text-secondary font-mono">{{ flow.src_ip || '-' }}</td>
              <td class="px-4 py-3 text-xs text-text font-mono">{{ flow.dst_ip }}:{{ flow.dst_port }}</td>
              <td class="px-4 py-3 text-xs text-text-secondary">{{ flow.process_name || '-' }}</td>
              <td class="px-4 py-3 text-xs text-text-secondary text-right tabular-nums">{{ formatBytes(flow.rx_bytes) }}</td>
              <td class="px-4 py-3 text-xs text-text-secondary text-right tabular-nums">{{ formatBytes(flow.tx_bytes) }}</td>
              <td class="px-4 py-3 text-xs text-text text-right font-medium tabular-nums">{{ flow.connection_count }}</td>
            </tr>
            <tr v-if="flows.length === 0">
              <td colspan="9" class="px-6 py-8 text-center text-text-secondary text-sm">
                No traffic flows found for the selected filters and time range.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="sortedFlows.length > 0" class="px-6 py-4 border-t border-border">
        <div class="text-sm text-text-secondary">
          Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, sortedFlows.length) }} of {{ sortedFlows.length }} flow(s)
        </div>
      </div>
    </div>

    <!-- Top Destinations -->
    <div class="card rounded-xl shadow-sm">
      <div class="px-6 py-4 border-b border-border">
        <h3 class="text-lg font-semibold text-text">Top Destinations</h3>
      </div>
      <div class="p-6 space-y-3">
        <div v-for="(dest, idx) in topDestinations" :key="idx" class="flex items-center space-x-3">
          <span class="w-6 text-xs text-text-secondary text-right tabular-nums">#{{ idx + 1 }}</span>
          <div class="flex-1">
            <div class="flex items-center justify-between mb-1">
              <span class="text-sm font-mono text-text">{{ dest.dst_ip }}:{{ dest.dst_port }}</span>
              <span class="text-xs text-text-secondary tabular-nums">{{ formatNumber(dest.connection_count) }} connections</span>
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
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  GlobeAltIcon,
  SignalIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ServerIcon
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
const agents = ref<{ agent_id: string; hostname: string }[]>([])
const refreshing = ref(false)

const filters = ref({
  agent_id: '',
  protocol: '',
  time_range: '1h',
  dst_port: ''
})

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '1D', value: '24h' },
  { label: '1W', value: '7d' },
  { label: '1M', value: '30d' },
  { label: '1Y', value: '365d' }
]

// --- Sorting (3-state: asc -> desc -> clear) ---
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)
const pageSize = 20
const currentPage = ref(1)

const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else if (sortOrder.value === 'desc') { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column; sortOrder.value = 'asc'
  }
  currentPage.value = 1
}

const sortedFlows = computed(() => {
  let result = [...flows.value]
  if (sortColumn.value && sortOrder.value) {
    const col = sortColumn.value
    const dir = sortOrder.value === 'asc' ? 1 : -1
    result.sort((a: any, b: any) => {
      const av = a[col] ?? ''
      const bv = b[col] ?? ''
      if (typeof av === 'number' && typeof bv === 'number') return (av - bv) * dir
      return String(av).localeCompare(String(bv)) * dir
    })
  }
  return result
})

const totalPages = computed(() => Math.ceil(sortedFlows.value.length / pageSize))
const paginatedFlows = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedFlows.value.slice(start, start + pageSize)
})

watch(sortColumn, () => { currentPage.value = 1 })

const selectedAgentLabel = computed(() => {
  if (!filters.value.agent_id) return 'All Agents'
  const agent = agents.value.find(a => a.agent_id === filters.value.agent_id)
  return agent?.hostname || filters.value.agent_id
})

// --- Formatting ---
const formatNumber = (n: number) => {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'K'
  return String(n || 0)
}

const formatBytes = (bytes: number) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0; let val = bytes
  while (val >= 1024 && i < units.length - 1) { val /= 1024; i++ }
  return val.toFixed(i > 0 ? 1 : 0) + ' ' + units[i]
}

const formatFlowTime = (t: string) => {
  if (!t) return '-'
  return new Date(t).toLocaleString()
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

const selectTimeRange = (value: string) => {
  filters.value.time_range = value
  currentPage.value = 1
  fetchData()
}

// --- Data fetching ---
const fetchFlows = async () => {
  try {
    const result = await listFlows({
      agent_id: filters.value.agent_id || undefined,
      protocol: filters.value.protocol || undefined,
      dst_port: filters.value.dst_port || undefined,
      time_range: filters.value.time_range
    })
    flows.value = result.flows
    flowData.value = { table: result.table }
  } catch (err: any) {
    console.error('Failed to load flows:', err)
  }
}

const fetchData = async () => {
  refreshing.value = true
  currentPage.value = 1
  try {
    const agentFilter = filters.value.agent_id || undefined
    const protoFilter = filters.value.protocol || undefined
    const [, destsData, summaryData] = await Promise.all([
      fetchFlows(),
      getTopDestinations(filters.value.time_range, agentFilter, protoFilter),
      getFlowSummary(filters.value.time_range, agentFilter, protoFilter)
    ])
    topDestinations.value = destsData
    flowSummary.value = summaryData

    // Load agents for dropdown -- use agent_id as display name (consistent with Sites, Posture views)
    try {
      const { apiRequest } = await import('@/config/api')
      const resp = await apiRequest('/api/v1/agents/status')
      agents.value = (resp.agents || []).map((a: any) => ({
        agent_id: a.agent_id,
        hostname: a.agent_id
      }))
    } catch {
      agents.value = []
    }
  } catch (err: any) {
    console.error('Failed to load traffic flow data:', err)
  } finally {
    refreshing.value = false
  }
}

onMounted(fetchData)

defineExpose({ refresh: fetchData })
</script>
