<template>
  <div class="card overflow-hidden">
    <div class="px-4 py-3 border-b border-border">
      <h3 class="text-lg font-semibold text-text">Agent Health Ranking</h3>
      <p class="mt-1 text-sm text-text-secondary">
        VPN Agents ranked by weighted health score (lower is better)
      </p>
    </div>

    <div class="overflow-x-auto">
      <table class="w-full divide-y divide-border">
        <thead class="bg-surface-secondary/50">
          <tr>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              #
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              <button @click="sortBy('hostname')" class="group inline-flex items-center">
                Agent
                <SortIcon :column="'hostname'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              <button @click="sortBy('latency_ms')" class="group inline-flex items-center">
                Lat.
                <SortIcon :column="'latency_ms'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase hidden lg:table-cell">
              <button @click="sortBy('packet_loss_percent')" class="group inline-flex items-center">
                Loss
                <SortIcon :column="'packet_loss_percent'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              <button @click="sortBy('cpu_usage_percent')" class="group inline-flex items-center">
                CPU
                <SortIcon :column="'cpu_usage_percent'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              <button @click="sortBy('memory_usage_percent')" class="group inline-flex items-center">
                Mem
                <SortIcon :column="'memory_usage_percent'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase hidden lg:table-cell">
              Conn
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              <button @click="sortBy('health_score')" class="group inline-flex items-center">
                Health
                <SortIcon :column="'health_score'" :sortColumn="sortColumn" :sortOrder="sortOrder" />
              </button>
            </th>
            <th class="px-2 py-2.5 text-left text-[11px] font-medium text-text-secondary uppercase">
              Status
            </th>
          </tr>
        </thead>
        <tbody class="bg-surface divide-y divide-border">
          <tr
            v-for="server in sortedServers"
            :key="server.agent_id"
            :class="[
              server.rank === 1 ? 'bg-success-50 dark:bg-success-900/10' : '',
              'hover:bg-surface-secondary/50 transition-colors'
            ]"
          >
            <td class="px-2 py-2.5 whitespace-nowrap">
              <span
                v-if="server.rank === 1"
                class="flex items-center justify-center h-6 w-6 rounded-full bg-primary-100 dark:bg-primary-900/30"
              >
                <StarIcon class="h-3.5 w-3.5 text-primary-600 dark:text-primary-400" />
              </span>
              <span v-else class="text-xs font-medium text-text pl-1">#{{ server.rank }}</span>
            </td>

            <td class="px-2 py-2.5 max-w-[8rem] lg:max-w-none">
              <div class="text-xs font-medium text-text truncate">{{ server.hostname }}</div>
              <div class="text-[11px] text-text-secondary truncate">{{ server.agent_id }}</div>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap">
              <span class="text-xs font-medium text-text tabular-nums">{{ formatLatency(server.latency_ms) }}</span>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap hidden lg:table-cell">
              <span
                :class="[getPacketLossColor(server.packet_loss_percent), 'inline-flex items-center px-1.5 py-0.5 rounded-full text-[11px] font-medium tabular-nums']"
              >{{ server.packet_loss_percent?.toFixed(1) || 0 }}%</span>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap">
              <div class="flex items-center gap-1">
                <div class="w-8 bg-surface-tertiary rounded-full h-1.5 hidden sm:block">
                  <div
                    :class="[getUsageColor(server.cpu_usage_percent), 'h-1.5 rounded-full']"
                    :style="{ width: `${Math.min(server.cpu_usage_percent || 0, 100)}%` }"
                  />
                </div>
                <span class="text-[11px] text-text-secondary tabular-nums">{{ (server.cpu_usage_percent || 0).toFixed(0) }}%</span>
              </div>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap">
              <div class="flex items-center gap-1">
                <div class="w-8 bg-surface-tertiary rounded-full h-1.5 hidden sm:block">
                  <div
                    :class="[getUsageColor(server.memory_usage_percent), 'h-1.5 rounded-full']"
                    :style="{ width: `${Math.min(server.memory_usage_percent || 0, 100)}%` }"
                  />
                </div>
                <span class="text-[11px] text-text-secondary tabular-nums">{{ (server.memory_usage_percent || 0).toFixed(0) }}%</span>
              </div>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap hidden lg:table-cell">
              <span class="text-xs text-text tabular-nums">{{ server.vpn_active_connections || 0 }}/{{ server.vpn_total_peers || 0 }}</span>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap">
              <div class="flex items-center gap-1">
                <div class="w-8 bg-surface-tertiary rounded-full h-1.5 hidden sm:block">
                  <div
                    :class="[getHealthScoreColor(server.health_score), 'h-1.5 rounded-full']"
                    :style="{ width: `${Math.min(server.health_score || 0, 100)}%` }"
                  />
                </div>
                <span class="text-[11px] font-medium text-text tabular-nums">{{ (server.health_score || 0).toFixed(1) }}</span>
              </div>
            </td>

            <td class="px-2 py-2.5 whitespace-nowrap">
              <span
                :class="[getStatusColor(server.status), 'inline-flex items-center px-1.5 py-0.5 rounded-full text-[11px] font-medium capitalize']"
              >{{ server.status || 'unknown' }}</span>
            </td>
          </tr>

          <tr v-if="!isLoading && sortedServers.length === 0">
            <td colspan="9" class="px-4 py-12 text-center">
              <ServerIcon class="mx-auto h-12 w-12 text-text-tertiary" />
              <p class="mt-2 text-sm text-text-secondary">No agent health data available</p>
              <p class="mt-1 text-xs text-text-secondary">Health ranking requires both latency and agent metrics data</p>
            </td>
          </tr>

          <tr v-if="isLoading">
            <td colspan="9" class="px-4 py-12 text-center">
              <div class="flex items-center justify-center">
                <svg class="animate-spin h-8 w-8 text-primary-600" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                <span class="ml-3 text-sm text-text-secondary">Loading agent rankings...</span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Scoring Model Info -->
    <div class="px-3 py-2.5 border-t border-border">
      <div class="flex items-center justify-between text-[11px] flex-wrap gap-1">
        <span class="font-medium text-text-secondary">Health Score:</span>
        <div class="flex items-center gap-3 flex-wrap">
          <span class="flex items-center gap-1">
            <span class="inline-block w-1.5 h-1.5 rounded-full bg-success-500"></span>
            <span class="text-text-secondary">0-20 Optimal</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-1.5 h-1.5 rounded-full bg-info-500"></span>
            <span class="text-text-secondary">20-40 Good</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-1.5 h-1.5 rounded-full bg-warning-500"></span>
            <span class="text-text-secondary">40-70 Degraded</span>
          </span>
          <span class="flex items-center gap-1">
            <span class="inline-block w-1.5 h-1.5 rounded-full bg-error-500"></span>
            <span class="text-text-secondary">70+ Critical</span>
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, h } from 'vue'
import { StarIcon, ServerIcon } from '@heroicons/vue/24/outline'
import { ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon } from '@heroicons/vue/20/solid'

// Inline functional sort icon component
const SortIcon = (props) => {
  const cls = 'ml-1 h-3.5 w-3.5'
  if (props.sortColumn === props.column && props.sortOrder === 'desc')
    return h(ChevronDownIcon, { class: cls + ' text-text-secondary' })
  if (props.sortColumn === props.column && props.sortOrder === 'asc')
    return h(ChevronUpIcon, { class: cls + ' text-text-secondary' })
  return h(ChevronUpDownIcon, { class: cls + ' text-text-tertiary invisible group-hover:visible' })
}
SortIcon.props = ['column', 'sortColumn', 'sortOrder']

const props = defineProps({
  rankings: { type: Array, default: () => [] },
  isLoading: { type: Boolean, default: false }
})

const sortColumn = ref(null)
const sortOrder = ref(null)

const sortedServers = computed(() => {
  if (!sortColumn.value || !sortOrder.value) return props.rankings
  const sorted = [...props.rankings]
  sorted.sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]
    if (aVal == null) aVal = sortOrder.value === 'asc' ? Infinity : -Infinity
    if (bVal == null) bVal = sortOrder.value === 'asc' ? Infinity : -Infinity
    if (typeof aVal === 'string') { aVal = aVal.toLowerCase(); bVal = bVal.toLowerCase() }
    return sortOrder.value === 'asc' ? (aVal > bVal ? 1 : aVal < bVal ? -1 : 0) : (aVal < bVal ? 1 : aVal > bVal ? -1 : 0)
  })
  return sorted
})

function sortBy(column) {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

function formatLatency(ms) {
  if (ms == null) return 'N/A'
  if (ms < 1) return `${(ms * 1000).toFixed(0)}us`
  if (ms < 1000) return `${ms.toFixed(1)}ms`
  return `${(ms / 1000).toFixed(2)}s`
}

function getPacketLossColor(loss) {
  if (loss == null) return 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary'
  if (loss < 1) return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
  if (loss < 5) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
}

function getUsageColor(usage) {
  if (usage == null) return 'bg-text-tertiary'
  if (usage < 50) return 'bg-primary-500'
  if (usage < 75) return 'bg-primary-500'
  return 'bg-primary-500'
}

function getHealthScoreColor(score) {
  if (score == null) return 'bg-text-tertiary'
  if (score < 20) return 'bg-primary-500'
  if (score < 40) return 'bg-primary-500'
  if (score < 70) return 'bg-primary-500'
  return 'bg-primary-500'
}

function getStatusColor(status) {
  const colors = {
    optimal: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    good: 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400',
    degraded: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    unavailable: 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
  }
  return colors[status] || 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary'
}
</script>
