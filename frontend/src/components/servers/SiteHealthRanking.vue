<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
    <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
      <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Agent Health Ranking</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        VPN Agents ranked by weighted health score (lower is better)
      </p>
    </div>

    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
        <thead class="bg-gray-50 dark:bg-gray-900/50">
          <tr>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              Rank
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('hostname')" class="group inline-flex">
                Agent
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'hostname' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'hostname' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('latency_ms')" class="group inline-flex">
                Latency
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'latency_ms' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'latency_ms' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('packet_loss_percent')" class="group inline-flex">
                Packet Loss
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'packet_loss_percent' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'packet_loss_percent' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('cpu_usage_percent')" class="group inline-flex">
                CPU
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'cpu_usage_percent' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'cpu_usage_percent' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('memory_usage_percent')" class="group inline-flex">
                Memory
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'memory_usage_percent' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'memory_usage_percent' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              Connections
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              <button @click="sortBy('health_score')" class="group inline-flex">
                Health Score
                <span class="ml-2 flex-none rounded text-gray-400 group-hover:text-gray-500">
                  <ChevronDownIcon v-if="sortColumn === 'health_score' && sortOrder === 'desc'" class="h-5 w-5" />
                  <ChevronUpIcon v-else-if="sortColumn === 'health_score' && sortOrder === 'asc'" class="h-5 w-5" />
                  <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                </span>
              </button>
            </th>
            <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
              Status
            </th>
          </tr>
        </thead>
        <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
          <tr
            v-for="server in sortedServers"
            :key="server.agent_id"
            :class="[
              server.rank === 1 ? 'bg-success-50 dark:bg-success-900/10' : '',
              'hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors'
            ]"
          >
            <!-- Rank -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <span
                  v-if="server.rank === 1"
                  class="flex items-center justify-center h-8 w-8 rounded-full bg-warning-100 dark:bg-warning-900/30"
                >
                  <StarIcon class="h-5 w-5 text-warning-600 dark:text-warning-400" />
                </span>
                <span
                  v-else
                  class="text-sm font-medium text-gray-900 dark:text-white"
                >
                  #{{ server.rank }}
                </span>
              </div>
            </td>

            <!-- Agent -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex flex-col">
                <div class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ server.hostname }}
                </div>
                <div class="text-xs text-gray-500 dark:text-gray-400">
                  {{ server.agent_id }}
                </div>
              </div>
            </td>

            <!-- Latency -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <BoltIcon class="h-4 w-4 mr-1.5 text-primary-500" />
                <span class="text-sm font-medium text-gray-900 dark:text-white tabular-nums">
                  {{ formatLatency(server.latency_ms) }}
                </span>
              </div>
            </td>

            <!-- Packet Loss -->
            <td class="px-6 py-4 whitespace-nowrap">
              <span
                :class="[
                  getPacketLossColor(server.packet_loss_percent),
                  'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium tabular-nums'
                ]"
              >
                {{ server.packet_loss_percent?.toFixed(1) || 0 }}%
              </span>
            </td>

            <!-- CPU -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <div class="flex-1 mr-2">
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="[
                        getUsageColor(server.cpu_usage_percent),
                        'h-2 rounded-full transition-all duration-300'
                      ]"
                      :style="{ width: `${Math.min(server.cpu_usage_percent || 0, 100)}%` }"
                    ></div>
                  </div>
                </div>
                <span class="text-xs text-gray-600 dark:text-gray-400 tabular-nums min-w-[3rem] text-right">
                  {{ (server.cpu_usage_percent || 0).toFixed(0) }}%
                </span>
              </div>
            </td>

            <!-- Memory -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <div class="flex-1 mr-2">
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="[
                        getUsageColor(server.memory_usage_percent),
                        'h-2 rounded-full transition-all duration-300'
                      ]"
                      :style="{ width: `${Math.min(server.memory_usage_percent || 0, 100)}%` }"
                    ></div>
                  </div>
                </div>
                <span class="text-xs text-gray-600 dark:text-gray-400 tabular-nums min-w-[3rem] text-right">
                  {{ (server.memory_usage_percent || 0).toFixed(0) }}%
                </span>
              </div>
            </td>

            <!-- Connections -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="text-sm text-gray-900 dark:text-white tabular-nums">
                {{ server.vpn_active_connections || 0 }} / {{ server.vpn_total_peers || 0 }}
              </div>
            </td>

            <!-- Health Score -->
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <div class="flex-1 mr-2">
                  <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div
                      :class="[
                        getHealthScoreColor(server.health_score),
                        'h-2 rounded-full transition-all duration-300'
                      ]"
                      :style="{ width: `${Math.min(server.health_score || 0, 100)}%` }"
                    ></div>
                  </div>
                </div>
                <span class="text-sm font-medium text-gray-900 dark:text-white tabular-nums min-w-[3rem] text-right">
                  {{ (server.health_score || 0).toFixed(1) }}
                </span>
              </div>
            </td>

            <!-- Status -->
            <td class="px-6 py-4 whitespace-nowrap">
              <span
                :class="[
                  getStatusColor(server.status),
                  'inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium capitalize'
                ]"
              >
                {{ server.status || 'unknown' }}
              </span>
            </td>
          </tr>

          <!-- Empty State -->
          <tr v-if="!isLoading && sortedServers.length === 0">
            <td colspan="9" class="px-6 py-12 text-center">
              <ServerIcon class="mx-auto h-12 w-12 text-gray-400" />
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No agent health data available</p>
              <p class="mt-1 text-xs text-gray-400 dark:text-gray-500">Health ranking requires both latency and agent metrics data</p>
            </td>
          </tr>

          <!-- Loading State -->
          <tr v-if="isLoading">
            <td colspan="9" class="px-6 py-12 text-center">
              <div class="flex items-center justify-center">
                <svg class="animate-spin h-8 w-8 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                <span class="ml-3 text-sm text-gray-600 dark:text-gray-400">Loading agent rankings...</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Scoring Model Info -->
    <div class="px-6 py-3 bg-gray-50 dark:bg-gray-900/50 border-t border-gray-200 dark:border-gray-700">
      <div class="flex items-center justify-between text-xs">
        <div class="text-gray-500 dark:text-gray-400">
          <span class="font-medium">Health Score Interpretation:</span>
        </div>
        <div class="flex items-center gap-4">
          <span class="flex items-center gap-1">
            <span class="inline-block w-2 h-2 rounded-full bg-success-500"></span>
            <span class="text-gray-600 dark:text-gray-400">0-20: Optimal</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-2 h-2 rounded-full bg-info-500"></span>
            <span class="text-gray-600 dark:text-gray-400">20-40: Good</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-2 h-2 rounded-full bg-warning-500"></span>
            <span class="text-gray-600 dark:text-gray-400">40-70: Degraded</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-2 h-2 rounded-full bg-error-500"></span>
            <span class="text-gray-600 dark:text-gray-400">70+: Critical</span>
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { StarIcon, BoltIcon, ServerIcon } from '@heroicons/vue/24/outline'
import { ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon } from '@heroicons/vue/20/solid'

const props = defineProps({
  rankings: {
    type: Array,
    default: () => []
  },
  isLoading: {
    type: Boolean,
    default: false
  }
})

// Sorting state
const sortColumn = ref(null)
const sortOrder = ref(null)

// Sorted servers computed property
const sortedServers = computed(() => {
  if (!sortColumn.value || !sortOrder.value) {
    return props.rankings
  }

  const sorted = [...props.rankings]
  sorted.sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) aVal = sortOrder.value === 'asc' ? Infinity : -Infinity
    if (bVal === null || bVal === undefined) bVal = sortOrder.value === 'asc' ? Infinity : -Infinity

    // String comparison
    if (typeof aVal === 'string') {
      aVal = aVal.toLowerCase()
      bVal = bVal.toLowerCase()
    }

    if (sortOrder.value === 'asc') {
      return aVal > bVal ? 1 : aVal < bVal ? -1 : 0
    } else {
      return aVal < bVal ? 1 : aVal > bVal ? -1 : 0
    }
  })

  return sorted
})

// Sort function (3-state: asc → desc → null)
function sortBy(column) {
  if (sortColumn.value === column) {
    // Same column clicked: cycle through states
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      // Third click: clear sorting
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    // Different column clicked: start with ascending
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

function formatLatency(ms) {
  if (ms === null || ms === undefined) return 'N/A'
  if (ms < 1) return `${(ms * 1000).toFixed(0)}μs`
  if (ms < 1000) return `${ms.toFixed(1)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

function getPacketLossColor(loss) {
  if (loss === null || loss === undefined) return 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
  if (loss < 1) return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
  if (loss < 5) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
}

function getUsageColor(usage) {
  if (usage === null || usage === undefined) return 'bg-gray-400'
  if (usage < 50) return 'bg-success-500'
  if (usage < 75) return 'bg-warning-500'
  return 'bg-error-500'
}

function getHealthScoreColor(score) {
  if (score === null || score === undefined) return 'bg-gray-400'
  if (score < 20) return 'bg-success-500' // Lower score = better health
  if (score < 40) return 'bg-info-500'
  if (score < 70) return 'bg-warning-500'
  return 'bg-error-500'
}

function getStatusColor(status) {
  const colors = {
    optimal: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    good: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400',
    degraded: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    unavailable: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
  }
  return colors[status] || 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400'
}
</script>
