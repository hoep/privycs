<template>
  <div class="space-y-8">
    <!-- Peer Selector & Time Range -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <!-- Peer Selector -->
      <div class="flex items-center gap-3">
        <label class="text-sm font-medium text-gray-700 dark:text-gray-300 whitespace-nowrap">
          Peer:
        </label>
        <Menu as="div" class="relative min-w-[250px]">
          <MenuButton class="relative w-full cursor-pointer rounded-lg bg-white dark:bg-gray-800 py-2 pl-3 pr-10 text-left border border-gray-300 dark:border-gray-600 focus:outline-none focus:ring-2 focus:ring-primary-500">
            <span class="block truncate text-sm text-gray-900 dark:text-gray-100">
              {{ selectedPeerId === 'all' ? 'All Peers' : (peers.find(p => p.id === selectedPeerId)?.peer_name || selectedPeerId) }}
            </span>
            <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <ChevronUpDownIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
            </span>
          </MenuButton>
          <transition
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100"
            leave-to-class="opacity-0"
          >
            <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-md bg-white dark:bg-gray-800 py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
              <!-- All Peers Option -->
              <MenuItem v-slot="{ active }">
                <button
                  @click="handlePeerChange('all')"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100',
                    selectedPeerId === 'all' ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <span class="block truncate">All Peers</span>
                  <span v-if="selectedPeerId === 'all'" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
              <!-- Individual Peers -->
              <MenuItem v-for="peer in peers" :key="peer.id" v-slot="{ active }">
                <button
                  @click="handlePeerChange(peer.id)"
                  :class="[
                    active ? 'bg-primary-600 text-white' : 'text-gray-900 dark:text-gray-100',
                    selectedPeerId === peer.id ? 'font-bold' : 'font-normal',
                    'relative cursor-pointer select-none py-2 pl-10 pr-4 w-full text-left'
                  ]"
                >
                  <div class="flex items-center justify-between">
                    <div class="flex-1 min-w-0">
                      <span class="block truncate">{{ peer.peer_name || 'Unnamed Peer' }}</span>
                      <span class="block text-xs truncate opacity-70">{{ peer.interface_name }}</span>
                    </div>
                    <span
                      :class="[
                        peer.is_connected
                          ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
                          : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400',
                        'ml-2 inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium'
                      ]"
                    >
                      {{ peer.is_connected ? 'Online' : 'Offline' }}
                    </span>
                  </div>
                  <span v-if="selectedPeerId === peer.id" class="absolute inset-y-0 left-0 flex items-center pl-3">
                    <CheckIcon class="h-5 w-5 text-primary-600" aria-hidden="true" />
                  </span>
                </button>
              </MenuItem>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Time Range Selector & Controls -->
      <div class="flex items-center gap-4">
        <!-- Time Range Buttons -->
        <div class="flex items-center space-x-1 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg p-0.5">
          <button
            v-for="option in timeRangeOptions"
            :key="option.value"
            @click="timeRange = option.value; loadMetrics()"
            :class="[
              timeRange === option.value
                ? 'bg-primary-600 text-white font-semibold'
                : 'text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ option.label }}
          </button>
        </div>

        <!-- Refresh Button -->
        <button
          @click="loadMetrics()"
          :disabled="isLoading"
          :class="[
            'p-2 rounded-lg transition-all duration-200',
            'bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600',
            'hover:bg-gray-50 dark:hover:bg-gray-700',
            'disabled:opacity-50 disabled:cursor-not-allowed'
          ]"
          title="Refresh data"
        >
          <ArrowPathIcon
            :class="[
              'h-4 w-4 text-gray-600 dark:text-gray-400',
              { 'animate-spin': isLoading }
            ]"
          />
        </button>

        <!-- Adaptive Table Badge -->
        <AdaptiveTableBadge :metadata="adaptiveMetadata" />
      </div>
    </div>

    <!-- Key Metrics Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
      <!-- Total Peer Traffic -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Peer Traffic</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatBytes(aggregatedMetrics.total_traffic_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <ArrowsRightLeftIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Data transfer</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Active Connections -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Connections</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ aggregatedMetrics.active_connections }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <SignalIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Connected peers</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- Avg Handshake Time -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Avg Handshake</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatDuration(aggregatedMetrics.avg_handshake_age_seconds) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <ClockIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Last handshake age</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>

      <!-- Connection Stability -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Connection Stability</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ aggregatedMetrics.connection_stability.toFixed(1) }}%
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <BoltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Uptime percentage</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>
    </div>

    <!-- Traffic Details Row -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <!-- Total RX -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total RX</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatBytes(aggregatedMetrics.total_rx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ArrowDownTrayIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Received data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>

      <!-- Total TX -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total TX</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">
                {{ formatBytes(aggregatedMetrics.total_tx_bytes) }}
              </p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <ArrowUpTrayIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Transmitted data</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>
    </div>

    <!-- Traffic & Bandwidth Charts -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Peer Traffic Over Time -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Peer traffic over time
        </h3>
        <PeerTrafficChart
          v-if="!isLoading && trafficData && trafficData.length > 0"
          :data="trafficData"
          :time-range="timeRange"
        />
        <div v-else-if="isLoading" class="h-96 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-96 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No traffic data available
        </div>
      </div>

      <!-- Peer Bandwidth Over Time -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Peer bandwidth over time
        </h3>
        <PeerBandwidthChart
          v-if="!isLoading && trafficData && trafficData.length > 0"
          :data="trafficData"
          :time-range="timeRange"
        />
        <div v-else-if="isLoading" class="h-96 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-96 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No bandwidth data available
        </div>
      </div>
    </div>

    <!-- Additional Analytics Charts -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Connection Uptime Timeline -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Connection uptime timeline
        </h3>
        <PeerUptimeHeatmap
          v-if="!isLoading && connectionHistory && connectionHistory.length > 0"
          :data="connectionHistory"
          :time-range="timeRange"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No uptime data available
        </div>
      </div>

      <!-- Last Handshake Distribution -->
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
        <h3 class="text-sm font-semibold text-gray-900 dark:text-white mb-4">
          Last handshake distribution
        </h3>
        <PeerHandshakeDistribution
          v-if="!isLoading && peersData && peersData.length > 0"
          :data="peersData"
        />
        <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        </div>
        <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
          No handshake data available
        </div>
      </div>
    </div>

    <!-- Peer Comparison Table -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
      <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
          Peer comparison statistics
        </h3>
      </div>
      <div v-if="!isLoading && peersData && peersData.length > 0">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900/50">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('peer_name')" class="group inline-flex">
                    Peer Name
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'peer_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('is_connected')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'is_connected' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'is_connected' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('transfer_rx')" class="group inline-flex">
                    Traffic RX
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'transfer_rx' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'transfer_rx' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('transfer_tx')" class="group inline-flex">
                    Traffic TX
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'transfer_tx' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'transfer_tx' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('last_handshake')" class="group inline-flex">
                    Last Handshake
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'last_handshake' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'last_handshake' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 tracking-wider">
                  <button @click="sortBy('interface_name')" class="group inline-flex">
                    Interface
                    <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
              </tr>
            </thead>
            <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
              <tr v-for="peer in sortedPeers" :key="peer.id" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-medium text-gray-900 dark:text-white">
                    {{ peer.peer_name || 'Unnamed Peer' }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span
                    :class="[
                      peer.is_connected
                        ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
                        : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400',
                      'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
                    ]"
                  >
                    {{ peer.is_connected ? 'Connected' : 'Disconnected' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-gray-900 dark:text-white">
                    {{ formatBytes(peer.transfer_rx || 0) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-gray-900 dark:text-white">
                    {{ formatBytes(peer.transfer_tx || 0) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-gray-900 dark:text-white">
                    {{ formatTimestamp(peer.last_handshake) }}
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm text-gray-500 dark:text-gray-400">
                    {{ peer.interface_name }}
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
      <div v-else-if="isLoading" class="h-80 flex items-center justify-center">
        <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
      </div>
      <div v-else class="h-80 flex items-center justify-center text-gray-500 dark:text-gray-400 text-sm">
        No peer data available
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ArrowsRightLeftIcon,
  SignalIcon,
  ClockIcon,
  BoltIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowPathIcon,
  ChevronUpDownIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import PeerTrafficChart from './PeerTrafficChart.vue'
import PeerBandwidthChart from './PeerBandwidthChart.vue'
import PeerUptimeHeatmap from './PeerUptimeHeatmap.vue'
import PeerHandshakeDistribution from './PeerHandshakeDistribution.vue'
import AdaptiveTableBadge from '@/components/ui/AdaptiveTableBadge.vue'

const props = defineProps({
  agentId: {
    type: String,
    required: false,
    default: null
  }
})

// State
const timeRange = ref('1h')
const isLoading = ref(false)
const metricsData = ref(null)
const trafficData = ref(null)
const peersData = ref([])
const connectionHistory = ref([])
const dataSource = ref(null)
const adaptiveMetadata = ref(null)

// Peer selection
const peers = ref([])
const selectedPeerId = ref('all')

// Sorting state
const sortColumn = ref(null)
const sortOrder = ref(null)

// Time range options
const timeRangeOptions = [
  { value: '1h', label: '1H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' },
  { value: '1y', label: '1Y' }
]

// Computed aggregated metrics
const aggregatedMetrics = computed(() => {
  if (!metricsData.value) {
    return {
      total_traffic_bytes: 0,
      active_connections: 0,
      avg_handshake_age_seconds: 0,
      connection_stability: 0,
      total_rx_bytes: 0,
      total_tx_bytes: 0
    }
  }

  return {
    total_traffic_bytes: metricsData.value.total_traffic_bytes || 0,
    active_connections: metricsData.value.active_connections || 0,
    avg_handshake_age_seconds: metricsData.value.avg_handshake_age_seconds || 0,
    connection_stability: metricsData.value.connection_stability || 0,
    total_rx_bytes: metricsData.value.total_rx_bytes || 0,
    total_tx_bytes: metricsData.value.total_tx_bytes || 0
  }
})

// Sorted peers for table
const sortedPeers = computed(() => {
  if (!peersData.value || peersData.value.length === 0) {
    return []
  }

  let sorted = [...peersData.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a, b) => {
      let aVal = a[sortColumn.value]
      let bVal = b[sortColumn.value]

      // Handle null/undefined values
      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      // For string comparison (peer_name, interface_name)
      if (typeof aVal === 'string') {
        aVal = aVal.toLowerCase()
        bVal = bVal.toLowerCase()
      }

      // For boolean comparison (is_connected)
      if (typeof aVal === 'boolean') {
        aVal = aVal ? 1 : 0
        bVal = bVal ? 1 : 0
      }

      // For date comparison (last_handshake)
      if (sortColumn.value === 'last_handshake') {
        aVal = aVal ? new Date(aVal).getTime() : 0
        bVal = bVal ? new Date(bVal).getTime() : 0
      }

      if (sortOrder.value === 'asc') {
        return aVal > bVal ? 1 : aVal < bVal ? -1 : 0
      } else {
        return aVal < bVal ? 1 : aVal > bVal ? -1 : 0
      }
    })
  }

  return sorted
})

// Format bytes
function formatBytes(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(1) + ' ' + sizes[i]
}

// Format duration (seconds to human-readable)
function formatDuration(seconds) {
  if (seconds === 0) return '0s'
  if (seconds < 60) return seconds.toFixed(0) + 's'
  if (seconds < 3600) return (seconds / 60).toFixed(0) + 'm'
  if (seconds < 86400) return (seconds / 3600).toFixed(1) + 'h'
  return (seconds / 86400).toFixed(1) + 'd'
}

// Format timestamp
function formatTimestamp(timestamp) {
  if (!timestamp) return 'Never'
  const date = new Date(timestamp)
  const now = new Date()
  const diffSeconds = Math.floor((now - date) / 1000)
  return formatDuration(diffSeconds) + ' ago'
}

// Sort function (3-state: asc -> desc -> null)
function sortBy(column) {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Load peers list from analytics API
async function loadPeers() {
  try {
    // Load initial peer list to populate dropdown
    const params = new URLSearchParams({ time_range: '1h' })
    const response = await apiRequest(`/api/v1/analytics/peer-metrics?${params}`)

    // Extract peers from analytics response
    if (response?.peers && Array.isArray(response.peers)) {
      peers.value = response.peers
    } else {
      peers.value = []
    }
  } catch (error) {
    console.error('Failed to load peers:', error)
    peers.value = []
  }
}

// Handle peer change
function handlePeerChange(peerId) {
  selectedPeerId.value = peerId
  loadMetrics()
}

// Load metrics data
async function loadMetrics() {
  isLoading.value = true
  try {
    // Build query params
    const params = new URLSearchParams({
      time_range: timeRange.value
    })
    if (selectedPeerId.value !== 'all') {
      params.append('peer_id', selectedPeerId.value)
    }

    // Fetch peer analytics data
    const response = await apiRequest(`/api/v1/analytics/peer-metrics?${params}`)

    metricsData.value = response?.metrics || null
    trafficData.value = response?.traffic || []
    peersData.value = response?.peers || []
    connectionHistory.value = response?.connection_history || []
    dataSource.value = response?.data_source || null

    // Build adaptive metadata for badge
    if (response?.data_source) {
      const ds = response.data_source
      const granularityMap = {
        'raw': '1 minute',
        'hourly': '1 hour',
        'daily': '1 day'
      }
      adaptiveMetadata.value = {
        table_name: ds.table_name,
        table_type: ds.type,
        granularity: granularityMap[ds.type] || ds.type,
        rows_returned: ds.data_points,
        reason: `${ds.data_points.toLocaleString()} data points`
      }
    }
  } catch (error) {
    console.error('Failed to load peer analytics:', error)
    metricsData.value = null
    trafficData.value = []
    peersData.value = []
  } finally {
    isLoading.value = false
  }
}

// Watch time range changes
watch(timeRange, () => {
  loadMetrics()
})

// Initialize on mount
onMounted(async () => {
  await loadPeers()
  loadMetrics()
})
</script>
