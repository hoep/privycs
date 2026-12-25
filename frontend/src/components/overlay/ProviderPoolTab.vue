<template>
  <div>
    <!-- Stats Overview Cards (Same style as ActiveShields) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Providers -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Providers</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <GlobeAltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">WireGuard + OpenVPN exits</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- WireGuard -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.wireguard }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <span class="text-sm font-bold text-primary-600 dark:text-primary-400">WG</span>
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">{{ stats.wgHealthy }} healthy</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- OpenVPN -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.openvpn }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <ShieldCheckIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">{{ stats.ovpnHealthy }} healthy</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Avg Latency -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Avg Latency</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.avgLatency.toFixed(0) }}ms</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <BoltIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">{{ stats.healthy }}/{{ stats.total }} healthy</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
    </div>

    <!-- View Mode Toggle -->
    <div class="flex items-center justify-between mb-6">
      <nav class="flex space-x-1" aria-label="View toggle">
        <AppTooltip text="Map + Table">
        <button
          @click="viewMode = 'both'"
          :class="[
            viewMode === 'both'
              ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
              : 'text-text-secondary hover:text-text',
            'rounded-md px-3 py-2 text-sm font-medium'
          ]"
         
        >
          <Square3Stack3DIcon class="h-5 w-5" />
        </button>
        </AppTooltip>
        <AppTooltip text="Map Only">
        <button
          @click="viewMode = 'map'"
          :class="[
            viewMode === 'map'
              ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
              : 'text-text-secondary hover:text-text',
            'rounded-md px-3 py-2 text-sm font-medium'
          ]"
         
        >
          <MapIcon class="h-5 w-5" />
        </button>
        </AppTooltip>
        <AppTooltip text="Table Only">
        <button
          @click="viewMode = 'table'"
          :class="[
            viewMode === 'table'
              ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
              : 'text-text-secondary hover:text-text',
            'rounded-md px-3 py-2 text-sm font-medium'
          ]"
         
        >
          <TableCellsIcon class="h-5 w-5" />
        </button>
        </AppTooltip>
        <AppTooltip text="Health Status">
        <button
          @click="viewMode = 'health'"
          :class="[
            viewMode === 'health'
              ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
              : 'text-text-secondary hover:text-text',
            'rounded-md px-3 py-2 text-sm font-medium'
          ]"
         
        >
          <HeartIcon class="h-5 w-5" />
        </button>
        </AppTooltip>
      </nav>
      <button
        @click="loadProviders"
        :disabled="loading"
        class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md text-text bg-surface border border-border hover:bg-surface-secondary"
      >
        <ArrowPathIcon :class="['h-4 w-4 mr-1.5', loading ? 'animate-spin' : '']" />
        Refresh
      </button>
    </div>

    <!-- Filter Bar (only show for table and both views) -->
    <div v-if="viewMode !== 'map' && viewMode !== 'health'" class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
      <div class="flex items-center space-x-2 flex-wrap gap-2">
        <div class="relative">
          <input
            v-model="filters.search"
            type="text"
            placeholder="Search providers..."
            class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset border-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm bg-surface dark:text-white"
          />
          <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-text-secondary" />
        </div>
        <AppListbox
          v-model="filters.protocol"
          :options="[
            { value: 'all', label: 'All Protocols' },
            { value: 'wireguard', label: 'WireGuard' },
            { value: 'openvpn', label: 'OpenVPN' },
          ]"
          placeholder="All Protocols"
          button-class="min-w-[10rem]"
        />
        <AppListbox
          v-model="filters.status"
          :options="[
            { value: 'all', label: 'All Status' },
            { value: 'healthy', label: 'Healthy' },
            { value: 'unhealthy', label: 'Unhealthy' },
            { value: 'offline', label: 'Offline' },
          ]"
          placeholder="All Status"
          button-class="min-w-[10rem]"
        />
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="allProviders.length === 0" class="text-center py-12 card">
      <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No providers</h3>
      <p class="mt-1 text-sm text-text-secondary">Import a VPN provider configuration to get started.</p>
    </div>

    <!-- Content Views -->
    <template v-else>
      <!-- Map View (both and map modes) -->
      <div v-if="viewMode === 'both' || viewMode === 'map'" class="mb-8">
        <OverlayExitPointsGeoGraph
          title="Provider Exit Points"
          subtitle="Geographic distribution of all overlay exit points"
          @exit-click="handleExitClick"
        />
      </div>

      <!-- Table View (both and table modes) -->
      <div v-if="viewMode === 'both' || viewMode === 'table'" class="card overflow-hidden">
        <div v-if="filteredProviders.length === 0" class="text-center py-12">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No matching providers</h3>
          <p class="mt-1 text-sm text-text-secondary">Try adjusting your filters.</p>
        </div>
        <table v-else class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Provider</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Protocol</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Country</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Endpoint</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Latency</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Health</th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="provider in filteredProviders" :key="provider.id + '-' + provider.type" class="hover:bg-surface-secondary">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center gap-2">
                  <span v-if="provider.type === 'wireguard'" class="text-xs font-bold text-primary-600 dark:text-primary-400 bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 rounded">WG</span>
                  <ShieldCheckIcon v-else class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  <span class="font-medium text-text">{{ provider.name || provider.peer_name || 'Unnamed' }}</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                {{ provider.type === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm">
                <div class="flex items-center gap-2">
                  <span class="text-lg">{{ getCountryFlag(provider.country_code) }}</span>
                  <span class="text-text">{{ provider.country_code || 'N/A' }}</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text font-mono">
                {{ provider.endpoint || provider.server_hostname || 'N/A' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm">
                <span v-if="provider.latency_ms" :class="getLatencyColor(provider.latency_ms)">{{ provider.latency_ms }}ms</span>
                <span v-else class="text-text-secondary">N/A</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm">
                <span :class="['inline-flex items-center px-2 py-0.5 rounded text-xs font-medium', getHealthClass(provider.health_status)]">
                  {{ provider.health_status || 'unknown' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm">
                <div class="flex items-center justify-end gap-1">
                  <AppTooltip text="Activate">
                  <button
                    @click="activateProvider(provider)"
                    :disabled="provider.is_active"
                    class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-success-700 dark:text-success-400 hover:bg-success-200 disabled:opacity-50"
                   
                  >
                    <PlayIcon class="h-3.5 w-3.5" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Health Check">
                  <button
                    @click="healthCheckProvider(provider)"
                    class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-info-700 dark:text-info-400 hover:bg-info-200"
                   
                  >
                    <HeartIcon class="h-3.5 w-3.5" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Delete">
                  <button
                    @click="deleteProvider(provider)"
                    class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-error-700 dark:text-error-400 hover:bg-error-200"
                   
                  >
                    <TrashIcon class="h-3.5 w-3.5" />
                  </button>
                  </AppTooltip>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="px-6 py-4 border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              {{ filteredProviders.length }} item(s)
            </span>
          </div>
        </div>
      </div>

      <!-- Health View -->
      <div v-if="viewMode === 'health'" class="space-y-6">
        <!-- Health Summary Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
          <!-- WireGuard Health -->
          <div class="card p-6">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-2">
                <span class="text-sm font-bold text-primary-600 dark:text-primary-400 bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 rounded">WG</span>
                <span class="text-sm font-medium text-text">WireGuard</span>
              </div>
              <span class="text-2xl font-bold text-text">{{ stats.wgHealthy }}/{{ stats.wireguard }}</span>
            </div>
            <div class="h-2 bg-surface-tertiary rounded-full overflow-hidden">
              <div
                class="h-full bg-success-500 transition-all duration-300"
                :style="{ width: stats.wireguard > 0 ? `${(stats.wgHealthy / stats.wireguard) * 100}%` : '0%' }"
              ></div>
            </div>
            <p class="mt-2 text-xs text-text-secondary">{{ stats.wgHealthy }} healthy exits</p>
          </div>

          <!-- OpenVPN Health -->
          <div class="card p-6">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-2">
                <ShieldCheckIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                <span class="text-sm font-medium text-text">OpenVPN</span>
              </div>
              <span class="text-2xl font-bold text-text">{{ stats.ovpnHealthy }}/{{ stats.openvpn }}</span>
            </div>
            <div class="h-2 bg-surface-tertiary rounded-full overflow-hidden">
              <div
                class="h-full bg-success-500 transition-all duration-300"
                :style="{ width: stats.openvpn > 0 ? `${(stats.ovpnHealthy / stats.openvpn) * 100}%` : '0%' }"
              ></div>
            </div>
            <p class="mt-2 text-xs text-text-secondary">{{ stats.ovpnHealthy }} healthy exits</p>
          </div>

          <!-- Combined Health -->
          <div class="card p-6">
            <div class="flex items-center justify-between mb-4">
              <div class="flex items-center gap-2">
                <HeartIcon class="h-5 w-5 text-success-600 dark:text-success-400" />
                <span class="text-sm font-medium text-text">Overall Health</span>
              </div>
              <span class="text-2xl font-bold text-text">{{ stats.healthy }}/{{ stats.total }}</span>
            </div>
            <div class="h-2 bg-surface-tertiary rounded-full overflow-hidden">
              <div
                class="h-full bg-success-500 transition-all duration-300"
                :style="{ width: stats.total > 0 ? `${(stats.healthy / stats.total) * 100}%` : '0%' }"
              ></div>
            </div>
            <p class="mt-2 text-xs text-text-secondary">{{ Math.round((stats.healthy / stats.total) * 100) || 0 }}% healthy</p>
          </div>
        </div>

        <!-- Health Status Table -->
        <div class="card overflow-hidden">
          <div class="px-6 py-4 border-b border-border">
            <h3 class="text-lg font-semibold text-text">Provider Health Status</h3>
            <p class="text-sm text-text-secondary">Detailed health information for all exit points</p>
          </div>
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Provider</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Protocol</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Location</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Status</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Latency</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase">Last Check</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-for="provider in allProviders" :key="provider.id + '-health-' + provider.type" class="hover:bg-surface-secondary">
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="font-medium text-text">{{ provider.name || provider.peer_name || 'Unnamed' }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span v-if="provider.type === 'wireguard'" class="text-xs font-bold text-primary-600 dark:text-primary-400 bg-primary-100 dark:bg-primary-900/30 px-2 py-0.5 rounded">WG</span>
                  <span v-else class="text-xs font-bold text-warning-600 dark:text-warning-400 bg-warning-100 dark:bg-warning-900/30 px-2 py-0.5 rounded">OVPN</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <div class="flex items-center gap-2">
                    <span class="text-lg">{{ getCountryFlag(provider.country_code) }}</span>
                    <span class="text-text">{{ provider.country_code || 'N/A' }}</span>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span :class="['inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium', getHealthBadgeClass(provider.health_status)]">
                    <span class="w-1.5 h-1.5 rounded-full mr-1.5" :class="getHealthDotClass(provider.health_status)"></span>
                    {{ provider.health_status || 'unknown' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm">
                  <span v-if="provider.latency_ms" :class="getLatencyColor(provider.latency_ms)">{{ provider.latency_ms }}ms</span>
                  <span v-else class="text-text-secondary">-</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  {{ formatLastCheck(provider.last_health_check) }}
                </td>
              </tr>
            </tbody>
          </table>
          <div class="px-6 py-4 border-t border-border">
            <div class="flex items-center justify-between">
              <span class="text-sm text-text-secondary">
                {{ allProviders.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import {
  GlobeAltIcon,
  ShieldCheckIcon,
  CheckCircleIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  PlayIcon,
  HeartIcon,
  TrashIcon,
  BoltIcon,
  Square3Stack3DIcon,
  MapIcon,
  TableCellsIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import { apiRequest } from '@/config/api'
import AppListbox from '@/components/ui/AppListbox.vue'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'
import OverlayExitPointsGeoGraph from './OverlayExitPointsGeoGraph.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const emit = defineEmits(['import'])

const loading = ref(false)
const wireGuardProviders = ref([])
const openVPNProviders = ref([])
const viewMode = ref('both')

const filters = ref({
  search: '',
  protocol: 'all',
  status: 'all'
})

const allProviders = computed(() => {
  const wg = wireGuardProviders.value.map(p => ({ ...p, type: 'wireguard' }))
  const ovpn = openVPNProviders.value.map(p => ({ ...p, type: 'openvpn' }))
  return [...wg, ...ovpn]
})

const filteredProviders = computed(() => {
  return allProviders.value.filter(p => {
    const searchTerm = filters.value.search.toLowerCase()
    const matchesSearch = !searchTerm ||
      (p.name || '').toLowerCase().includes(searchTerm) ||
      (p.peer_name || '').toLowerCase().includes(searchTerm) ||
      (p.endpoint || '').toLowerCase().includes(searchTerm) ||
      (p.server_hostname || '').toLowerCase().includes(searchTerm)

    const matchesProtocol = filters.value.protocol === 'all' || p.type === filters.value.protocol

    const matchesStatus = filters.value.status === 'all' || p.health_status === filters.value.status

    return matchesSearch && matchesProtocol && matchesStatus
  })
})

const stats = computed(() => {
  const all = allProviders.value
  const wg = wireGuardProviders.value
  const ovpn = openVPNProviders.value
  const healthyAll = all.filter(p => p.health_status === 'healthy')
  const wgHealthy = wg.filter(p => p.health_status === 'healthy').length
  const ovpnHealthy = ovpn.filter(p => p.health_status === 'healthy').length

  // Calculate average latency from all providers with latency data
  const withLatency = all.filter(p => p.latency_ms && p.latency_ms > 0)
  const avgLatency = withLatency.length > 0
    ? withLatency.reduce((sum, p) => sum + p.latency_ms, 0) / withLatency.length
    : 0

  return {
    total: all.length,
    wireguard: wg.length,
    openvpn: ovpn.length,
    healthy: healthyAll.length,
    wgHealthy,
    ovpnHealthy,
    avgLatency
  }
})

const loadProviders = async () => {
  loading.value = true
  try {
    // Load WireGuard providers
    try {
      const wgResponse = await overlayApi.getProviders()
      wireGuardProviders.value = wgResponse.providers || []
    } catch {
      wireGuardProviders.value = []
    }

    // Load OpenVPN providers
    try {
      const ovpnResponse = await apiRequest('/api/v1/openvpn-overlay/providers')
      openVPNProviders.value = ovpnResponse.providers || []
    } catch {
      openVPNProviders.value = []
    }
  } finally {
    loading.value = false
  }
}

const activateProvider = async (provider) => {
  try {
    if (provider.type === 'wireguard') {
      await overlayApi.activateProvider(provider.id)
    } else {
      await apiRequest(`/api/v1/openvpn-overlay/exits/${provider.id}/activate`, { method: 'POST' })
    }
    await loadProviders()
  } catch (err) {
    console.error('Failed to activate provider:', err)
  }
}

const healthCheckProvider = async (provider) => {
  try {
    if (provider.type === 'wireguard') {
      await overlayApi.healthCheckProvider(provider.id)
    } else {
      await apiRequest(`/api/v1/openvpn-overlay/exits/${provider.id}/health-check`, { method: 'POST' })
    }
    await loadProviders()
  } catch (err) {
    console.error('Failed to health check provider:', err)
  }
}

const deleteProvider = async (provider) => {
  const name = provider.name || provider.peer_name || tr('this provider')
  const confirmed = await showConfirm({
    title: tr('Delete Provider'),
    message: tr('Are you sure you want to delete {0}?', [name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    if (provider.type === 'wireguard') {
      await overlayApi.deleteProvider(provider.id)
    } else {
      await apiRequest(`/api/v1/openvpn-overlay/providers/${provider.id}`, { method: 'DELETE' })
    }
    await loadProviders()
  } catch (err) {
    console.error('Failed to delete provider:', err)
    showToast(tr('Failed to delete provider'), 'error')
  }
}

const getCountryFlag = (code) => {
  if (!code || code.length !== 2) return ''
  const codePoints = [...code.toUpperCase()].map(c => 0x1F1E6 + c.charCodeAt(0) - 65)
  return String.fromCodePoint(...codePoints)
}

const getLatencyColor = (ms) => {
  if (ms < 50) return 'text-success-600 dark:text-success-400 font-medium'
  if (ms < 100) return 'text-success-600 dark:text-success-400'
  if (ms < 200) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

const getHealthClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'degraded': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300'
    case 'unhealthy': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    case 'unreachable': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    case 'offline': return 'bg-surface-tertiary text-text-secondary'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const getHealthBadgeClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-300'
    case 'degraded': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-700 dark:text-warning-300'
    case 'unhealthy': return 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
    case 'unreachable': return 'bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-300'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const getHealthDotClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-500'
    case 'degraded': return 'bg-warning-500'
    case 'unhealthy': return 'bg-error-500'
    case 'unreachable': return 'bg-error-500'
    default: return 'bg-text-tertiary'
  }
}

const formatLastCheck = (timestamp) => {
  if (!timestamp) return tr('Never')
  const date = new Date(timestamp)
  const now = new Date()
  const diffMs = now - date
  const diffMins = Math.floor(diffMs / 60000)

  if (diffMins < 1) return tr('Just now')
  if (diffMins < 60) return tr('{0}m ago', [diffMins])
  const diffHours = Math.floor(diffMins / 60)
  if (diffHours < 24) return tr('{0}h ago', [diffHours])
  const diffDays = Math.floor(diffHours / 24)
  return tr('{0}d ago', [diffDays])
}

const handleExitClick = (exit) => {
  // Could navigate to detail view or show a modal
}

onMounted(() => {
  loadProviders()
})
</script>
