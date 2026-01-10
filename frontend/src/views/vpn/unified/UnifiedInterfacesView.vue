<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  VPN Interfaces
                </h1>
                <p class="text-sm text-text-secondary">
                  Unified management for WireGuard, OpenVPN, and IPSec
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="refreshData"
              class="btn-secondary flex items-center space-x-2"
              :disabled="loading"
            >
              <ArrowPathIcon class="w-4 h-4" :class="{ 'animate-spin': loading }" />
              <span>Refresh</span>
            </button>
            <button
              @click="showCreateModal = true"
              class="btn-primary flex items-center space-x-2"
            >
              <PlusIcon class="w-4 h-4" />
              <span>New Interface</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Statistics Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Interfaces -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Interfaces</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ stats.total_interfaces || 0 }}</p>
            </div>
            <div class="p-3 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>

        <!-- Active Interfaces -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
              <p class="mt-2 text-3xl font-bold text-success-600">{{ stats.active_interfaces || 0 }}</p>
            </div>
            <div class="p-3 bg-success-100 dark:bg-success-900/30 rounded-lg">
              <CheckCircleIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
            </div>
          </div>
        </div>

        <!-- WireGuard Count -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">WireGuard</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ stats.wireguard_count || 0 }}</p>
            </div>
            <div class="p-3 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-blue-600 dark:text-blue-400" />
            </div>
          </div>
        </div>

        <!-- OpenVPN Count -->
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">OpenVPN</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ stats.openvpn_count || 0 }}</p>
            </div>
            <div class="p-3 bg-orange-100 dark:bg-orange-900/30 rounded-lg">
              <LockClosedIcon class="h-6 w-6 text-orange-600 dark:text-orange-400" />
            </div>
          </div>
        </div>
      </div>

      <!-- Filters -->
      <div class="card p-4 mb-6">
        <div class="flex flex-wrap items-center gap-4">
          <!-- Protocol Filter -->
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Protocol:</span>
            <div class="flex rounded-lg border border-border overflow-hidden">
              <button
                v-for="p in ['all', 'wireguard', 'openvpn']"
                :key="p"
                @click="filters.protocol = p === 'all' ? null : p"
                :class="[
                  'px-3 py-1.5 text-sm font-medium transition-colors',
                  (filters.protocol === null && p === 'all') || filters.protocol === p
                    ? 'bg-primary-600 text-white'
                    : 'bg-surface text-text-secondary hover:bg-surface-secondary'
                ]"
              >
                {{ p === 'all' ? 'All' : getProtocolDisplayName(p) }}
              </button>
            </div>
          </div>

          <!-- Status Filter -->
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Status:</span>
            <select
              v-model="filters.status"
              class="form-select text-sm rounded-lg"
            >
              <option :value="null">All</option>
              <option value="active">Active</option>
              <option value="inactive">Inactive</option>
            </select>
          </div>

          <!-- Role Filter -->
          <div class="flex items-center space-x-2">
            <span class="text-sm text-text-secondary">Role:</span>
            <select
              v-model="filters.role"
              class="form-select text-sm rounded-lg"
            >
              <option :value="null">All</option>
              <option value="server">Server</option>
              <option value="client">Client</option>
              <option value="routing">Routing</option>
              <option value="overlay">Overlay</option>
            </select>
          </div>

          <!-- Search -->
          <div class="flex-1 min-w-[200px]">
            <div class="relative">
              <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-text-secondary" />
              <input
                v-model="filters.search"
                type="text"
                placeholder="Search interfaces..."
                class="form-input pl-9 text-sm w-full rounded-lg"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Interfaces Table -->
      <div class="card overflow-hidden">
        <div v-if="loading" class="p-8 text-center">
          <ArrowPathIcon class="w-8 h-8 animate-spin mx-auto text-primary-500" />
          <p class="mt-2 text-text-secondary">Loading interfaces...</p>
        </div>

        <div v-else-if="interfaces.length === 0" class="p-8 text-center">
          <GlobeAltIcon class="w-12 h-12 mx-auto text-text-secondary opacity-50" />
          <p class="mt-2 text-text-secondary">No interfaces found</p>
        </div>

        <table v-else class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Interface
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Protocol
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Role / Mode
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Port
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Connections
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Status
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-for="iface in interfaces" :key="`${iface.protocol}-${iface.id}`" class="hover:bg-surface-secondary transition-colors">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-8 w-8 rounded-lg flex items-center justify-center"
                       :class="iface.protocol === 'wireguard' ? 'bg-blue-100 dark:bg-blue-900/30' : 'bg-orange-100 dark:bg-orange-900/30'">
                    <component
                      :is="iface.protocol === 'wireguard' ? ShieldCheckIcon : LockClosedIcon"
                      class="h-4 w-4"
                      :class="iface.protocol === 'wireguard' ? 'text-blue-600' : 'text-orange-600'"
                    />
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-text">{{ iface.interface_name }}</div>
                    <div class="text-xs text-text-secondary">{{ iface.agent_id }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="px-2 py-1 text-xs font-medium rounded-full"
                  :class="iface.protocol === 'wireguard' ? 'bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-300' : 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-300'"
                >
                  {{ getProtocolDisplayName(iface.protocol) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm text-text">{{ iface.interface_role }}</div>
                <div class="text-xs text-text-secondary">{{ iface.interface_mode }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                {{ iface.listen_port || '-' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center space-x-2">
                  <span class="text-sm font-medium text-success-600">{{ iface.connected_count }}</span>
                  <span class="text-text-secondary">/</span>
                  <span class="text-sm text-text-secondary">{{ iface.connection_count }}</span>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span
                  class="px-2 py-1 text-xs font-medium rounded-full"
                  :class="iface.status === 'active' ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-300' : 'bg-gray-100 text-gray-800 dark:bg-gray-900/30 dark:text-gray-300'"
                >
                  {{ iface.status }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right">
                <div class="flex items-center justify-end space-x-2">
                  <button
                    v-if="iface.status !== 'active'"
                    @click="startInterface(iface)"
                    class="p-1.5 text-success-600 hover:bg-success-100 rounded-lg transition-colors"
                    title="Start"
                  >
                    <PlayIcon class="w-4 h-4" />
                  </button>
                  <button
                    v-else
                    @click="stopInterface(iface)"
                    class="p-1.5 text-warning-600 hover:bg-warning-100 rounded-lg transition-colors"
                    title="Stop"
                  >
                    <StopIcon class="w-4 h-4" />
                  </button>
                  <button
                    @click="restartInterface(iface)"
                    class="p-1.5 text-primary-600 hover:bg-primary-100 rounded-lg transition-colors"
                    title="Restart"
                  >
                    <ArrowPathIcon class="w-4 h-4" />
                  </button>
                  <router-link
                    :to="`/vpn/unified/${iface.protocol}/${iface.id}`"
                    class="p-1.5 text-text-secondary hover:bg-surface-secondary rounded-lg transition-colors"
                    title="View Details"
                  >
                    <EyeIcon class="w-4 h-4" />
                  </router-link>
                  <button
                    @click="confirmDelete(iface)"
                    class="p-1.5 text-error-600 hover:bg-error-100 rounded-lg transition-colors"
                    title="Delete"
                  >
                    <TrashIcon class="w-4 h-4" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="px-6 py-4 border-t border-border flex items-center justify-between">
          <div class="text-sm text-text-secondary">
            Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, totalItems) }} of {{ totalItems }} interfaces
          </div>
          <div class="flex items-center space-x-2">
            <button
              @click="currentPage--"
              :disabled="currentPage === 1"
              class="px-3 py-1 rounded-lg border border-border text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-surface-secondary"
            >
              Previous
            </button>
            <span class="text-sm text-text-secondary">Page {{ currentPage }} of {{ totalPages }}</span>
            <button
              @click="currentPage++"
              :disabled="currentPage === totalPages"
              class="px-3 py-1 rounded-lg border border-border text-sm disabled:opacity-50 disabled:cursor-not-allowed hover:bg-surface-secondary"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useToast } from '@/composables/useToast'
import {
  GlobeAltIcon,
  ArrowPathIcon,
  PlusIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  CheckCircleIcon,
  MagnifyingGlassIcon,
  PlayIcon,
  StopIcon,
  EyeIcon,
  TrashIcon
} from '@heroicons/vue/24/outline'
import unifiedVpnApi from '@/services/unifiedVpnApi'

const { showToast } = useToast()

// State
const loading = ref(false)
const interfaces = ref([])
const stats = ref({})
const currentPage = ref(1)
const pageSize = ref(20)
const totalItems = ref(0)
const showCreateModal = ref(false)

// Filters
const filters = reactive({
  protocol: null,
  status: null,
  role: null,
  search: ''
})

// Computed
const totalPages = computed(() => Math.ceil(totalItems.value / pageSize.value))

// Methods
const getProtocolDisplayName = (protocol) => {
  return unifiedVpnApi.getProtocolDisplayName(protocol)
}

const fetchInterfaces = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }
    if (filters.protocol) params.protocol = filters.protocol
    if (filters.status) params.status = filters.status
    if (filters.role) params.role = filters.role
    if (filters.search) params.search = filters.search

    const response = await unifiedVpnApi.listInterfaces(params)
    interfaces.value = response.interfaces || []
    totalItems.value = response.total || 0
  } catch (error) {
    console.error('Failed to fetch interfaces:', error)
    showToast('Failed to load interfaces', 'error')
  } finally {
    loading.value = false
  }
}

const fetchStats = async () => {
  try {
    stats.value = await unifiedVpnApi.getInterfaceStats()
  } catch (error) {
    console.error('Failed to fetch stats:', error)
  }
}

const refreshData = () => {
  fetchInterfaces()
  fetchStats()
}

const startInterface = async (iface) => {
  try {
    await unifiedVpnApi.startInterface(iface.protocol, iface.id)
    showToast(`Starting ${iface.interface_name}...`, 'success')
    setTimeout(fetchInterfaces, 2000)
  } catch (error) {
    showToast(`Failed to start ${iface.interface_name}`, 'error')
  }
}

const stopInterface = async (iface) => {
  try {
    await unifiedVpnApi.stopInterface(iface.protocol, iface.id)
    showToast(`Stopping ${iface.interface_name}...`, 'success')
    setTimeout(fetchInterfaces, 2000)
  } catch (error) {
    showToast(`Failed to stop ${iface.interface_name}`, 'error')
  }
}

const restartInterface = async (iface) => {
  try {
    await unifiedVpnApi.restartInterface(iface.protocol, iface.id)
    showToast(`Restarting ${iface.interface_name}...`, 'success')
    setTimeout(fetchInterfaces, 3000)
  } catch (error) {
    showToast(`Failed to restart ${iface.interface_name}`, 'error')
  }
}

const confirmDelete = async (iface) => {
  if (!confirm(`Are you sure you want to delete ${iface.interface_name}?`)) return
  try {
    await unifiedVpnApi.deleteInterface(iface.protocol, iface.id)
    showToast(`Deleting ${iface.interface_name}...`, 'success')
    setTimeout(fetchInterfaces, 2000)
  } catch (error) {
    showToast(`Failed to delete ${iface.interface_name}`, 'error')
  }
}

// Watchers
watch([() => filters.protocol, () => filters.status, () => filters.role], () => {
  currentPage.value = 1
  fetchInterfaces()
})

watch(() => filters.search, () => {
  // Debounce search
  const timeout = setTimeout(() => {
    currentPage.value = 1
    fetchInterfaces()
  }, 300)
  return () => clearTimeout(timeout)
})

watch(currentPage, fetchInterfaces)

// Lifecycle
onMounted(() => {
  refreshData()
})
</script>
