<template>
  <div>
    <!-- Stats Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Total Providers</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
            </div>
            <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
            </div>
          </div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">WireGuard</p>
              <p class="mt-2 text-3xl font-bold text-info-600 dark:text-info-400">{{ stats.wireguard }}</p>
            </div>
            <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
              <span class="text-sm font-bold text-info-600 dark:text-info-400">WG</span>
            </div>
          </div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">OpenVPN</p>
              <p class="mt-2 text-3xl font-bold text-warning-600 dark:text-warning-400">{{ stats.openvpn }}</p>
            </div>
            <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-warning-600 dark:text-warning-400" />
            </div>
          </div>
        </div>
      </div>
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Healthy</p>
              <p class="mt-2 text-3xl font-bold text-success-600 dark:text-success-400">{{ stats.healthy }}</p>
            </div>
            <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
              <CheckCircleIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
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
            class="block w-full rounded-md border-0 py-1.5 pl-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm bg-white dark:bg-gray-800 dark:text-white dark:ring-gray-600"
          />
          <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
        </div>
        <select
          v-model="filters.protocol"
          class="rounded-md border-0 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm bg-white dark:bg-gray-800 dark:text-white dark:ring-gray-600"
        >
          <option value="all">All Protocols</option>
          <option value="wireguard">WireGuard</option>
          <option value="openvpn">OpenVPN</option>
        </select>
        <select
          v-model="filters.status"
          class="rounded-md border-0 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm bg-white dark:bg-gray-800 dark:text-white dark:ring-gray-600"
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
        class="inline-flex items-center px-3 py-1.5 text-sm font-medium rounded-md text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700"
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
    <div v-else-if="filteredProviders.length === 0" class="text-center py-12 bg-white dark:bg-gray-800 rounded-lg border border-gray-200 dark:border-gray-700">
      <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No providers</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Import a VPN provider configuration to get started.</p>
    </div>

    <!-- Provider Table -->
    <div v-else class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
      <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
        <thead class="bg-gray-50 dark:bg-gray-900/50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Provider</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Protocol</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Country</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Endpoint</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Latency</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Health</th>
            <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">Actions</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200 dark:divide-gray-700">
          <tr v-for="provider in filteredProviders" :key="provider.id + '-' + provider.type" class="hover:bg-gray-50 dark:hover:bg-gray-700/50">
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center gap-2">
                <span v-if="provider.type === 'wireguard'" class="text-xs font-bold text-info-600 dark:text-info-400 bg-info-100 dark:bg-info-900/30 px-2 py-0.5 rounded">WG</span>
                <ShieldCheckIcon v-else class="h-5 w-5 text-warning-600 dark:text-warning-400" />
                <span class="font-medium text-gray-900 dark:text-white">{{ provider.name || provider.peer_name || 'Unnamed' }}</span>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300">
              {{ provider.type === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm">
              <div class="flex items-center gap-2">
                <span class="text-lg">{{ getCountryFlag(provider.country_code) }}</span>
                <span class="text-gray-700 dark:text-gray-300">{{ provider.country_code || 'N/A' }}</span>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-700 dark:text-gray-300 font-mono">
              {{ provider.endpoint || provider.server_hostname || 'N/A' }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm">
              <span v-if="provider.latency_ms" :class="getLatencyColor(provider.latency_ms)">{{ provider.latency_ms }}ms</span>
              <span v-else class="text-gray-400">N/A</span>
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
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-success-100 dark:bg-success-900/30 text-success-700 dark:text-success-400 hover:bg-success-200 disabled:opacity-50"
                  title="Activate"
                >
                  <PlayIcon class="h-3.5 w-3.5" />
                </button>
                <button
                  @click="healthCheckProvider(provider)"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-info-100 dark:bg-info-900/30 text-info-700 dark:text-info-400 hover:bg-info-200"
                  title="Health Check"
                >
                  <HeartIcon class="h-3.5 w-3.5" />
                </button>
                <button
                  @click="deleteProvider(provider)"
                  class="inline-flex items-center px-2 py-1 text-xs font-medium rounded bg-error-100 dark:bg-error-900/30 text-error-700 dark:text-error-400 hover:bg-error-200"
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
  if (!confirm(`Delete ${name}?`)) return

  try {
    if (provider.type === 'wireguard') {
      await overlayApi.deleteProvider(provider.id)
    } else {
      await apiRequest(`/api/v1/openvpn-overlay/providers/${provider.id}`, { method: 'DELETE' })
    }
    await loadProviders()
  } catch (err) {
    console.error('Failed to delete provider:', err)
  }
}

const getCountryFlag = (code) => {
  if (!code || code.length !== 2) return ''
  const codePoints = [...code.toUpperCase()].map(c => 0x1F1E6 + c.charCodeAt(0) - 65)
  return String.fromCodePoint(...codePoints)
}

const getLatencyColor = (ms) => {
  if (ms < 50) return 'text-success-600 dark:text-success-400'
  if (ms < 100) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

const getHealthClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-100 dark:bg-success-900/30 text-success-800 dark:text-success-300'
    case 'unhealthy': return 'bg-warning-100 dark:bg-warning-900/30 text-warning-800 dark:text-warning-300'
    case 'offline': return 'bg-error-100 dark:bg-error-900/30 text-error-800 dark:text-error-300'
    default: return 'bg-gray-100 dark:bg-gray-700 text-gray-800 dark:text-gray-300'
  }
}

onMounted(() => {
  loadProviders()
})
</script>
