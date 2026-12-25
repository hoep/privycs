<template>
  <div class="h-full flex flex-col card border border-border">
    <!-- Header with Filters -->
    <div class="p-4 border-b border-border">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-lg font-semibold text-text">
          Active Connections
        </h3>
        <div class="flex items-center space-x-2">
          <span class="text-sm text-text-secondary">
            {{ filteredConnections.length }} of {{ connections.length }}
          </span>
        </div>
      </div>

      <!-- Search and Filters -->
      <div class="flex flex-col sm:flex-row gap-3">
        <!-- Search -->
        <div class="flex-1 relative">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-5 w-5 text-text-tertiary" />
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search by peer, exit point..."
            class="w-full pl-10 pr-4 py-2 border border-border rounded-lg bg-surface text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500 dark:focus:ring-primary-400"
          />
        </div>

        <!-- Latency Filter -->
        <Menu as="div" class="relative">
          <MenuButton class="inline-flex items-center px-4 py-2 border border-border rounded-lg bg-surface text-sm font-medium text-text hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
            <FunnelIcon class="h-5 w-5 mr-2" />
            Latency
          </MenuButton>
          <transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="transform opacity-0 scale-95"
            enter-to-class="transform opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="transform opacity-100 scale-100"
            leave-to-class="transform opacity-0 scale-95"
          >
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-lg bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-border">
              <div class="py-1">
                <MenuItem v-for="filter in latencyFilters" :key="filter.value" v-slot="{ active }">
                  <button
                    @click="selectedLatencyFilter = filter.value"
                    :class="[
                      active ? 'bg-surface-secondary' : '',
                      selectedLatencyFilter === filter.value ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-600 dark:text-primary-400' : 'text-text',
                      'block w-full text-left px-4 py-2 text-sm'
                    ]"
                  >
                    {{ filter.label }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Sort -->
        <Menu as="div" class="relative">
          <MenuButton class="inline-flex items-center px-4 py-2 border border-border rounded-lg bg-surface text-sm font-medium text-text hover:bg-surface-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500">
            <ArrowsUpDownIcon class="h-5 w-5 mr-2" />
            Sort
          </MenuButton>
          <transition
            enter-active-class="transition ease-out duration-100"
            enter-from-class="transform opacity-0 scale-95"
            enter-to-class="transform opacity-100 scale-100"
            leave-active-class="transition ease-in duration-75"
            leave-from-class="transform opacity-100 scale-100"
            leave-to-class="transform opacity-0 scale-95"
          >
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-lg bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-border">
              <div class="py-1">
                <MenuItem v-for="option in sortOptions" :key="option.value" v-slot="{ active }">
                  <button
                    @click="selectedSort = option.value"
                    :class="[
                      active ? 'bg-surface-secondary' : '',
                      selectedSort === option.value ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-600 dark:text-primary-400' : 'text-text',
                      'block w-full text-left px-4 py-2 text-sm'
                    ]"
                  >
                    {{ option.label }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>
    </div>

    <!-- Connections Table -->
    <div class="flex-1 overflow-y-auto">
      <table class="min-w-full divide-y divide-border">
        <thead class="bg-surface-secondary sticky top-0 z-10">
          <tr>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
              Client
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
              Exit Point
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
              Latency
            </th>
            <th scope="col" class="px-4 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
              Policy
            </th>
            <th scope="col" class="px-4 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
              Actions
            </th>
          </tr>
        </thead>
        <tbody class="bg-surface divide-y divide-border">
          <tr
            v-for="conn in paginatedConnections"
            :key="conn.peer_id"
            :class="[
              'hover:bg-surface-secondary/50 cursor-pointer transition-colors',
              selectedConnection?.peer_id === conn.peer_id ? 'bg-primary-50 dark:bg-primary-900/20' : ''
            ]"
            @click="$emit('connection-click', conn)"
          >
            <!-- Client -->
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="flex items-center gap-3">
                <PeerAvatar :peer-type="conn.peer_type || 'other'" size="md" />
                <div>
                  <div class="text-sm font-medium text-text">
                    {{ formatPeerName(conn.peer_name) }}
                  </div>
                  <div class="text-xs text-text-secondary">
                    {{ conn.client_city || 'Unknown' }}, {{ conn.client_country_code || '??' }}
                  </div>
                </div>
              </div>
            </td>

            <!-- Exit Point -->
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="flex items-center">
                <GlobeAltIcon class="h-5 w-5 text-info-500 dark:text-info-400 mr-2" />
                <div>
                  <div class="text-sm font-medium text-text">
                    {{ conn.exit_peer_name || 'Unknown' }}
                  </div>
                  <div class="text-xs text-text-secondary">
                    {{ conn.exit_city || 'Unknown' }}, {{ conn.exit_country_code || '??' }}
                  </div>
                </div>
              </div>
            </td>

            <!-- Latency -->
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="flex items-center">
                <div
                  class="w-2 h-2 rounded-full mr-2"
                  :class="getLatencyColorClass(conn.latency_ms)"
                ></div>
                <span class="text-sm text-text">
                  {{ conn.latency_ms ? conn.latency_ms.toFixed(1) + 'ms' : 'N/A' }}
                </span>
              </div>
            </td>

            <!-- Policy -->
            <td class="px-4 py-3 whitespace-nowrap">
              <span :class="[
                'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium',
                getPolicyColorClass(conn.routing_policy)
              ]">
                {{ formatPolicy(conn.routing_policy) }}
              </span>
            </td>

            <!-- Actions -->
            <td class="px-4 py-3 whitespace-nowrap text-right text-sm font-medium">
              <div class="flex items-center justify-end space-x-2">
                <!-- Change Exit -->
                <AppTooltip text="Change Exit Point">
                <button
                  @click.stop="$emit('change-exit', conn)"
                  class="p-1.5 rounded-lg text-primary-600 dark:text-primary-400 hover:bg-info-50 dark:hover:bg-info-900/30 hover:text-info-900 dark:hover:text-info-300 transition-colors"
                 
                >
                  <ArrowPathRoundedSquareIcon class="w-5 h-5" />
                </button>
                </AppTooltip>
                <!-- Manage Routing -->
                <AppTooltip text="Manage Routing Policy">
                <button
                  @click.stop="$emit('manage-routing', conn)"
                  class="p-1.5 rounded-lg text-primary-600 dark:text-primary-400 hover:bg-secondary-50 dark:hover:bg-secondary-900/30 hover:text-secondary-900 dark:hover:text-secondary-300 transition-colors"
                 
                >
                  <GlobeAltIcon class="w-5 h-5" />
                </button>
                </AppTooltip>
                <!-- View Details -->
                <AppTooltip text="View Details">
                <button
                  @click.stop="$emit('view-details', conn)"
                  class="p-1.5 rounded-lg text-text-secondary hover:bg-surface-secondary hover:text-text transition-colors"
                 
                >
                  <InformationCircleIcon class="w-5 h-5" />
                </button>
                </AppTooltip>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <!-- Empty State -->
      <div v-if="filteredConnections.length === 0" class="flex flex-col items-center justify-center py-12">
        <ShieldExclamationIcon class="h-12 w-12 text-text-tertiary mb-4" />
        <p class="text-sm text-text-secondary">No connections found</p>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="filteredConnections.length > 0" class="px-6 py-4 border-t border-border flex items-center justify-between">
      <div class="text-sm text-text-secondary">
        Showing {{ ((currentPage - 1) * pageSize) + 1 }} to {{ Math.min(currentPage * pageSize, filteredConnections.length) }} of {{ filteredConnections.length }} results
      </div>
      <div class="flex items-center space-x-2">
        <button
          @click="currentPage--"
          :disabled="currentPage === 1"
          :class="[
            'px-3 py-1 rounded-md text-sm font-medium',
            currentPage === 1
              ? 'bg-surface-secondary text-text-secondary cursor-not-allowed'
              : 'bg-surface text-text hover:bg-surface-tertiary border border-border'
          ]"
        >
          Previous
        </button>
        <button
          @click="currentPage++"
          :disabled="currentPage >= totalPages"
          :class="[
            'px-3 py-1 rounded-md text-sm font-medium',
            currentPage >= totalPages
              ? 'bg-surface-secondary text-text-secondary cursor-not-allowed'
              : 'bg-surface text-text hover:bg-surface-tertiary border border-border'
          ]"
        >
          Next
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr, wordTitle } from '@/i18n'
import { ref, computed } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  MagnifyingGlassIcon,
  FunnelIcon,
  ArrowsUpDownIcon,
  GlobeAltIcon,
  ShieldExclamationIcon,
  ArrowPathRoundedSquareIcon,
  InformationCircleIcon
} from '@heroicons/vue/24/outline'
import PeerAvatar from '@/components/peers/PeerAvatar.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const props = defineProps({
  connections: {
    type: Array,
    required: true,
    default: () => []
  },
  selectedConnection: {
    type: Object,
    default: null
  }
})

defineEmits(['connection-click', 'change-exit', 'view-details', 'manage-routing'])

// Search and filters
const searchQuery = ref('')
const selectedLatencyFilter = ref('all')
const selectedSort = ref('latency')

const latencyFilters = [
  { label: tr('All Latencies'), value: 'all' },
  { label: tr('Excellent (< 50ms)'), value: 'excellent' },
  { label: tr('Good (50-100ms)'), value: 'good' },
  { label: tr('Acceptable (100-200ms)'), value: 'acceptable' },
  { label: tr('Poor (> 200ms)'), value: 'poor' }
]

const sortOptions = [
  { label: tr('Latency (Low to High)'), value: 'latency' },
  { label: tr('Latency (High to Low)'), value: 'latency_desc' },
  { label: tr('Client Name'), value: 'name' },
  { label: tr('Exit Point'), value: 'exit' }
]

// Pagination
const currentPage = ref(1)
const pageSize = 10

// Filtered and sorted connections
const filteredConnections = computed(() => {
  let filtered = props.connections

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(conn =>
      conn.peer_name?.toLowerCase().includes(query) ||
      conn.exit_peer_name?.toLowerCase().includes(query) ||
      conn.client_city?.toLowerCase().includes(query) ||
      conn.exit_city?.toLowerCase().includes(query)
    )
  }

  // Latency filter
  if (selectedLatencyFilter.value !== 'all') {
    filtered = filtered.filter(conn => {
      const latency = conn.latency_ms || 0
      switch (selectedLatencyFilter.value) {
        case 'excellent': return latency < 50
        case 'good': return latency >= 50 && latency < 100
        case 'acceptable': return latency >= 100 && latency < 200
        case 'poor': return latency >= 200
        default: return true
      }
    })
  }

  // Sort
  filtered = [...filtered].sort((a, b) => {
    switch (selectedSort.value) {
      case 'latency':
        return (a.latency_ms || 0) - (b.latency_ms || 0)
      case 'latency_desc':
        return (b.latency_ms || 0) - (a.latency_ms || 0)
      case 'name':
        return (a.peer_name || '').localeCompare(b.peer_name || '')
      case 'exit':
        return (a.exit_peer_name || '').localeCompare(b.exit_peer_name || '')
      default:
        return 0
    }
  })

  return filtered
})

// Paginated connections
const paginatedConnections = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  const end = start + pageSize
  return filteredConnections.value.slice(start, end)
})

const totalPages = computed(() => {
  return Math.ceil(filteredConnections.value.length / pageSize)
})

// Helper functions
function getInitials(peerName) {
  if (!peerName) return '??'
  const parts = peerName.split('-')
  if (parts.length >= 2) {
    return parts[0].substring(0, 2).toUpperCase()
  }
  return peerName.substring(0, 2).toUpperCase()
}

function formatPeerName(peerName) {
  if (!peerName) return tr('Unknown')
  if (peerName.length > 20) {
    return peerName.substring(0, 20) + '...'
  }
  return peerName
}

function formatPolicy(policy) {
  if (!policy) return tr('Unknown')
  return wordTitle(policy)
}

function getLatencyColorClass(latencyMs) {
  if (!latencyMs) return 'bg-text-tertiary'
  if (latencyMs < 50) return 'bg-primary-500'
  if (latencyMs < 100) return 'bg-primary-500'
  if (latencyMs < 200) return 'bg-primary-500'
  return 'bg-primary-500'
}

function getPolicyColorClass(policy) {
  switch (policy) {
    case 'geo':
      return 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
    case 'manual':
      return 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary'
    case 'latency':
      return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
    default:
      return 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary'
  }
}
</script>
