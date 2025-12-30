<template>
  <div>
    <!-- Stats Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="card">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase">Total Providers</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ stats.total }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
      </div>
      <div class="card">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase">WireGuard</p>
              <p class="mt-2 text-3xl font-bold text-primary-600 dark:text-primary-400">{{ stats.wireguard }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <span class="text-sm font-bold text-primary-600 dark:text-primary-400">WG</span>
            </div>
          </div>
        </div>
      </div>
      <div class="card">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase">OpenVPN</p>
              <p class="mt-2 text-3xl font-bold text-primary-600 dark:text-primary-400">{{ stats.openvpn }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
      </div>
      <div class="card">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase">Healthy</p>
              <p class="mt-2 text-3xl font-bold text-primary-600 dark:text-primary-400">{{ stats.healthy }}</p>
            </div>
            <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <CheckCircleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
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
        <select
          v-model="filters.protocol"
          class="rounded-md border-0 py-1.5 text-text ring-1 ring-inset border-border focus:ring-2 focus:ring-primary-600 sm:text-sm bg-surface dark:text-white"
        >
          <option value="all">All Protocols</option>
          <option value="wireguard">WireGuard</option>
          <option value="openvpn">OpenVPN</option>
        </select>
        <select
          v-model="filters.status"
          class="rounded-md border-0 py-1.5 text-text ring-1 ring-inset border-border focus:ring-2 focus:ring-primary-600 sm:text-sm bg-surface dark:text-white"
        >
          <option value="all">All Status</option>
          <option value="healthy">Healthy</option>
          <option value="unhealthy">Unhealthy</option>
          <option value="offline">Offline</option>
        </select>
      </div>
      <button
        @click="loadProviders"
        :disabled="loading"
        class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md text-text bg-surface border border-border hover:bg-surface-secondary"
      >
        <ArrowPathIcon :class="['h-4 w-4 mr-1.5', loading ? 'animate-spin' : '']" />
        Refresh
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex justify-center items-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredProviders.length === 0" class="text-center py-12 card">
      <GlobeAltIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No providers</h3>
      <p class="mt-1 text-sm text-text-secondary">Import a VPN provider configuration to get started.</p>
    </div>

    <!-- Provider Table -->
    <div v-else class="card overflow-hidden">
      <table class="min-w-full divide-y divide-border">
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
                <button
                  @click="activateProvider(provider)"
                  :disabled="provider.is_active"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-success-700 dark:text-success-400 hover:bg-success-200 disabled:opacity-50"
                  title="Activate"
                >
                  <PlayIcon class="h-3.5 w-3.5" />
                </button>
                <button
                  @click="healthCheckProvider(provider)"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-info-700 dark:text-info-400 hover:bg-info-200"
                  title="Health Check"
                >
                  <HeartIcon class="h-3.5 w-3.5" />
                </button>
                <button
                  @click="deleteProvider(provider)"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-primary-100 dark:bg-primary-900/30 text-error-700 dark:text-error-400 hover:bg-error-200"
                  title="Delete"
                >
                  <TrashIcon class="h-3.5 w-3.5" />
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  GlobeAltIcon,
  ShieldCheckIcon,
  CheckCircleIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  PlayIcon,
  HeartIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'
import { useToast } from '@/composables/useToast'

const { showConfirm } = useDialog()
const { showToast } = useToast()

const emit = defineEmits(['import'])

const loading = ref(false)
const wireGuardProviders = ref([])
const openVPNProviders = ref([])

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

const stats = computed(() => ({
  total: allProviders.value.length,
  wireguard: wireGuardProviders.value.length,
  openvpn: openVPNProviders.value.length,
  healthy: allProviders.value.filter(p => p.health_status === 'healthy').length
}))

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
  const name = provider.name || provider.peer_name || 'this provider'
  const confirmed = await showConfirm({
    title: 'Delete Provider',
    message: `Are you sure you want to delete ${name}?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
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
    showToast('Failed to delete provider', 'error')
  }
}

const getCountryFlag = (code) => {
  if (!code || code.length !== 2) return ''
  const codePoints = [...code.toUpperCase()].map(c => 0x1F1E6 + c.charCodeAt(0) - 65)
  return String.fromCodePoint(...codePoints)
}

const getLatencyColor = (ms) => {
  if (ms < 50) return 'text-primary-600 dark:text-primary-400'
  if (ms < 100) return 'text-primary-600 dark:text-primary-400'
  return 'text-primary-600 dark:text-primary-400'
}

const getHealthClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'unhealthy': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    case 'offline': return 'bg-primary-100 dark:bg-primary-900/30 text-primary-800 dark:text-primary-300'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

onMounted(() => {
  loadProviders()
})
</script>
