<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-proto-ipsec-600 rounded-lg flex items-center justify-center">
                <LockClosedIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">
                  IPSec Connections
                </h1>
                <p class="text-sm text-text-secondary">
                  Active Child Security Associations (ESP tunnels)
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-text-secondary">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button
              @click="fetchConnections"
              :disabled="loading"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50"
            >
              <ArrowPathIcon class="h-5 w-5" :class="{ 'animate-spin': loading }" />
              Refresh
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Connections -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Child SAs</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 rounded-lg">
                  <LockClosedIcon class="h-7 w-7 text-proto-ipsec-600 dark:text-proto-ipsec-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All ESP tunnels</p>
          </div>
          <div class="h-1 bg-proto-ipsec-500"></div>
        </div>

        <!-- Installed -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Installed</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.installed }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Active tunnels</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <!-- Data In -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data In</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(stats.bytesIn) }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <ArrowDownIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Received bytes</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>

        <!-- Data Out -->
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Data Out</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ formatBytes(stats.bytesOut) }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <ArrowUpIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Sent bytes</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>
      </div>

      <!-- Filters -->
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- View Toggle -->
          <nav class="flex space-x-1" aria-label="View toggle">
            <AppTooltip text="Table View">
            <button
              @click="viewMode = 'table'"
              :class="[
                viewMode === 'table'
                  ? 'bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 text-proto-ipsec-700 dark:text-proto-ipsec-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
             
            >
              <TableCellsIcon class="h-5 w-5" />
            </button>
            </AppTooltip>
            <AppTooltip text="Card View">
            <button
              @click="viewMode = 'cards'"
              :class="[
                viewMode === 'cards'
                  ? 'bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 text-proto-ipsec-700 dark:text-proto-ipsec-400'
                  : 'text-text-secondary hover:text-text',
                'rounded-md px-3 py-2 text-sm font-medium'
              ]"
             
            >
              <Squares2X2Icon class="h-5 w-5" />
            </button>
            </AppTooltip>
          </nav>

          <!-- Search -->
          <div class="relative">
            <MagnifyingGlassIcon class="pointer-events-none absolute left-3 top-1/2 h-5 w-5 -translate-y-1/2 text-text-tertiary" />
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search connections..."
              class="block w-64 rounded-lg border-0 py-2 pl-10 pr-3 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-proto-ipsec-600 sm:text-sm sm:leading-6 bg-background"
            />
          </div>

          <!-- Interface Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ filters.interface !== 'all' ? filters.interface : 'All Interfaces' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.interface = 'all'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      All Interfaces
                    </button>
                  </MenuItem>
                  <MenuItem v-for="iface in availableInterfaces" :key="iface" v-slot="{ active }">
                    <button @click="filters.interface = iface" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      {{ iface }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- State Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
              {{ getStateLabel(filters.state) }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-text-secondary" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.state = 'all'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      All States
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.state = 'installed'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Installed
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.state = 'rekeying'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Rekeying
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.state = 'deleting'" :class="[active ? 'bg-surface-tertiary' : '', 'text-text flex items-center px-4 py-2 text-sm w-full text-left']">
                      Deleting
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Table View -->
      <div v-if="viewMode === 'table'" class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Child Security Associations</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ filteredConnections.length }} connection{{ filteredConnections.length !== 1 ? 's' : '' }} total</p>
            </div>
          </div>
        </div>

        <div v-if="loading" class="p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-proto-ipsec-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading connections...</p>
        </div>

        <div v-else-if="filteredConnections.length === 0" class="p-12 text-center">
          <LockClosedIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No connections</h3>
          <p class="mt-1 text-sm text-text-secondary">No active IPSec child SAs found.</p>
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Connection</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Interface</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Mode</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Traffic Selectors</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Data</th>
                <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">State</th>
                <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="conn in filteredConnections" :key="conn.id" class="hover:bg-surface-secondary transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <LockClosedIcon class="h-5 w-5 text-proto-ipsec-500 mr-2" />
                    <div>
                      <p class="text-sm font-medium text-text">{{ conn.name }}</p>
                      <p class="text-xs text-text-secondary">SPI: {{ conn.spi_in?.slice(0, 8) }}...</p>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="text-sm text-text">{{ conn.interface_name }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center rounded-md bg-surface-tertiary dark:bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary dark:text-text-tertiary">
                    {{ conn.mode || 'tunnel' }}
                  </span>
                </td>
                <td class="px-6 py-4">
                  <div class="text-xs text-text-secondary">
                    <p><span class="font-medium">L:</span> {{ formatTrafficSelectors(conn.local_ts) }}</p>
                    <p><span class="font-medium">R:</span> {{ formatTrafficSelectors(conn.remote_ts) }}</p>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-xs">
                    <p class="text-info-600 dark:text-info-400">
                      <ArrowDownIcon class="h-3 w-3 inline mr-1" />
                      {{ formatBytes(conn.bytes_in) }}
                    </p>
                    <p class="text-success-600 dark:text-success-400">
                      <ArrowUpIcon class="h-3 w-3 inline mr-1" />
                      {{ formatBytes(conn.bytes_out) }}
                    </p>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="getStateBadgeClass(conn.state)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                    <span class="mr-1.5 h-1.5 w-1.5 rounded-full" :class="getStateDotClass(conn.state)"></span>
                    {{ conn.state || 'installed' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                  <div class="flex items-center justify-end space-x-2">
                    <router-link
                      :to="`/vpn/ipsec/connections/${conn.id}`"
                      class="text-proto-ipsec-600 hover:text-proto-ipsec-900 dark:text-proto-ipsec-400 dark:hover:text-proto-ipsec-300"
                      title="View Details"
                    >
                      <EyeIcon class="h-5 w-5" />
                    </router-link>
                    <AppTooltip text="Terminate">
                    <button
                      @click="terminateConnection(conn)"
                      class="text-danger-600 hover:text-danger-900 dark:text-danger-400 dark:hover:text-danger-300"
                     
                    >
                      <XMarkIcon class="h-5 w-5" />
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
                {{ filteredConnections.length }} item(s)
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Card View -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <div v-if="loading" class="col-span-full p-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-proto-ipsec-600 border-r-transparent"></div>
          <p class="mt-4 text-sm text-text-secondary">Loading connections...</p>
        </div>

        <div v-else-if="filteredConnections.length === 0" class="col-span-full p-12 text-center">
          <LockClosedIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-medium text-text">No connections</h3>
          <p class="mt-1 text-sm text-text-secondary">No active IPSec child SAs found.</p>
        </div>

        <div
          v-else
          v-for="conn in filteredConnections"
          :key="conn.id"
          class="card hover:shadow-lg transition-shadow"
        >
          <div class="p-6">
            <div class="flex items-start justify-between mb-4">
              <div class="flex items-center">
                <div class="w-10 h-10 bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 rounded-lg flex items-center justify-center">
                  <LockClosedIcon class="w-6 h-6 text-proto-ipsec-600 dark:text-proto-ipsec-400" />
                </div>
                <div class="ml-3">
                  <h3 class="text-lg font-semibold text-text">{{ conn.name }}</h3>
                  <p class="text-sm text-text-secondary">{{ conn.interface_name }}</p>
                </div>
              </div>
              <span :class="getStateBadgeClass(conn.state)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                <span class="mr-1.5 h-1.5 w-1.5 rounded-full" :class="getStateDotClass(conn.state)"></span>
                {{ conn.state || 'installed' }}
              </span>
            </div>

            <div class="space-y-3">
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">Mode</span>
                <span class="inline-flex items-center rounded-md bg-surface-tertiary dark:bg-surface-tertiary px-2 py-1 text-xs font-medium text-text-secondary dark:text-text-tertiary">
                  {{ conn.mode || 'tunnel' }}
                </span>
              </div>
              <div class="flex justify-between text-sm">
                <span class="text-text-secondary">Protocol</span>
                <span class="text-text">{{ conn.protocol || 'ESP' }}</span>
              </div>
              <div class="grid grid-cols-2 gap-2 text-sm">
                <div class="bg-info-50 dark:bg-info-900/20 rounded-lg p-2">
                  <p class="text-xs text-info-600 dark:text-info-400 flex items-center">
                    <ArrowDownIcon class="h-3 w-3 mr-1" />
                    Received
                  </p>
                  <p class="text-sm font-semibold text-info-700 dark:text-info-300">{{ formatBytes(conn.bytes_in) }}</p>
                </div>
                <div class="bg-success-50 dark:bg-success-900/20 rounded-lg p-2">
                  <p class="text-xs text-success-600 dark:text-success-400 flex items-center">
                    <ArrowUpIcon class="h-3 w-3 mr-1" />
                    Sent
                  </p>
                  <p class="text-sm font-semibold text-success-700 dark:text-success-300">{{ formatBytes(conn.bytes_out) }}</p>
                </div>
              </div>
            </div>

            <div class="mt-6 flex items-center justify-end border-t border-border pt-4 space-x-2">
              <router-link
                :to="`/vpn/ipsec/connections/${conn.id}`"
                class="inline-flex items-center rounded-md bg-proto-ipsec-100 dark:bg-proto-ipsec-900/30 px-2.5 py-1.5 text-xs font-medium text-proto-ipsec-700 dark:text-proto-ipsec-400 hover:bg-proto-ipsec-200"
              >
                <EyeIcon class="h-4 w-4 mr-1" />
                Details
              </router-link>
              <button
                @click="terminateConnection(conn)"
                class="inline-flex items-center rounded-md bg-danger-100 dark:bg-danger-900/30 px-2.5 py-1.5 text-xs font-medium text-danger-700 dark:text-danger-400 hover:bg-danger-200"
              >
                <XMarkIcon class="h-4 w-4 mr-1" />
                Terminate
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <ConfirmationModal
      :is-open="terminateConfirmOpen"
      title="Terminate connection"
      :message="`Terminate connection &quot;${terminateTarget?.name || ''}&quot;?`"
      confirm-text="Terminate"
      variant="danger"
      @confirm="executeTerminate"
      @cancel="terminateConfirmOpen = false"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useToast } from '@/composables/useToast'
import {
  LockClosedIcon,
  ArrowPathIcon,
  CheckCircleIcon,
  ArrowDownIcon,
  ArrowUpIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  TableCellsIcon,
  Squares2X2Icon,
  EyeIcon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { getIPSecConnections, terminateIPSecConnection } from '@/services/ipsecApi'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const toast = useToast()

// State
const loading = ref(false)
const connections = ref([])
const viewMode = ref('table')

// Filters
const filters = ref({
  search: '',
  interface: 'all',
  state: 'all'
})

// Stats
const stats = computed(() => {
  const total = connections.value.length
  const installed = connections.value.filter(c => c.state === 'installed' || !c.state).length
  const bytesIn = connections.value.reduce((sum, c) => sum + (c.bytes_in || 0), 0)
  const bytesOut = connections.value.reduce((sum, c) => sum + (c.bytes_out || 0), 0)

  return { total, installed, bytesIn, bytesOut }
})

// Available interfaces for filter
const availableInterfaces = computed(() => {
  const interfaces = new Set(connections.value.map(c => c.interface_name))
  return Array.from(interfaces).sort()
})

// Filtered connections
const filteredConnections = computed(() => {
  let result = [...connections.value]

  // Search filter
  if (filters.value.search) {
    const search = filters.value.search.toLowerCase()
    result = result.filter(c =>
      c.name?.toLowerCase().includes(search) ||
      c.interface_name?.toLowerCase().includes(search) ||
      c.spi_in?.toLowerCase().includes(search) ||
      c.spi_out?.toLowerCase().includes(search)
    )
  }

  // Interface filter
  if (filters.value.interface !== 'all') {
    result = result.filter(c => c.interface_name === filters.value.interface)
  }

  // State filter
  if (filters.value.state !== 'all') {
    result = result.filter(c => (c.state || 'installed') === filters.value.state)
  }

  return result
})

// Methods
async function fetchConnections() {
  loading.value = true
  try {
    const response = await getIPSecConnections()
    connections.value = response.connections || []
  } catch (error) {
    console.error('Failed to fetch connections:', error)
    toast.error('Failed to load IPSec connections')
  } finally {
    loading.value = false
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const terminateConfirmOpen = ref(false)
const terminateTarget = ref(null)
function terminateConnection(conn) {
  terminateTarget.value = conn
  terminateConfirmOpen.value = true
}
async function executeTerminate() {
  terminateConfirmOpen.value = false
  const c = terminateTarget.value
  if (!c) return
  try {
    await terminateIPSecConnection(c.id)
    toast.success(`Connection ${c.name} terminated`)
    fetchConnections()
  } catch (error) {
    console.error('Failed to terminate connection:', error)
    toast.error(`Failed to terminate connection: ${error.message}`)
  } finally {
    terminateTarget.value = null
  }
}

// Helper functions
function getStateLabel(state) {
  const labels = {
    all: 'All States',
    installed: 'Installed',
    rekeying: 'Rekeying',
    deleting: 'Deleting'
  }
  return labels[state] || state
}

function getStateBadgeClass(state) {
  const classes = {
    installed: 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400',
    rekeying: 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400',
    deleting: 'bg-danger-100 text-danger-800 dark:bg-danger-900/30 dark:text-danger-400'
  }
  return classes[state] || classes.installed
}

function getStateDotClass(state) {
  const classes = {
    installed: 'bg-success-500',
    rekeying: 'bg-warning-500 animate-pulse',
    deleting: 'bg-danger-500'
  }
  return classes[state] || classes.installed
}

function formatTrafficSelectors(ts) {
  if (!ts || ts.length === 0) return '0.0.0.0/0'
  if (Array.isArray(ts)) return ts.join(', ')
  return ts
}

function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${units[i]}`
}

// Lifecycle
let refreshInterval
onMounted(() => {
  fetchConnections()
  refreshInterval = setInterval(fetchConnections, 30000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>
