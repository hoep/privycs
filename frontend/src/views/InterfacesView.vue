<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Header -->
    <div class="bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="md:flex md:items-center md:justify-between">
          <div class="min-w-0 flex-1">
            <h1 class="text-2xl font-bold leading-7 text-gray-900 dark:text-white sm:truncate sm:text-3xl sm:tracking-tight">
              Network Interfaces
            </h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Manage WireGuard VPN interfaces and peer configurations
            </p>
          </div>
          <div class="mt-4 flex md:ml-4 md:mt-0">
            <button
              type="button"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
            >
              <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
              Create Interface
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Stats Cards -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-8">
      <dl class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <!-- Total Interfaces -->
        <div class="relative overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-12 pt-5 shadow sm:px-6 sm:pt-6">
          <dt>
            <div class="absolute rounded-md bg-primary-500 p-3">
              <GlobeAltIcon class="h-6 w-6 text-white" aria-hidden="true" />
            </div>
            <p class="ml-16 truncate text-sm font-medium text-gray-500 dark:text-gray-400">Total Interfaces</p>
          </dt>
          <dd class="ml-16 flex items-baseline pb-6 sm:pb-7">
            <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.total }}</p>
          </dd>
        </div>

        <!-- Active Interfaces -->
        <div class="relative overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-12 pt-5 shadow sm:px-6 sm:pt-6">
          <dt>
            <div class="absolute rounded-md bg-green-500 p-3">
              <CheckCircleIcon class="h-6 w-6 text-white" aria-hidden="true" />
            </div>
            <p class="ml-16 truncate text-sm font-medium text-gray-500 dark:text-gray-400">Active</p>
          </dt>
          <dd class="ml-16 flex items-baseline pb-6 sm:pb-7">
            <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.active }}</p>
          </dd>
        </div>

        <!-- Total Peers -->
        <div class="relative overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-12 pt-5 shadow sm:px-6 sm:pt-6">
          <dt>
            <div class="absolute rounded-md bg-blue-500 p-3">
              <UsersIcon class="h-6 w-6 text-white" aria-hidden="true" />
            </div>
            <p class="ml-16 truncate text-sm font-medium text-gray-500 dark:text-gray-400">Total Peers</p>
          </dt>
          <dd class="ml-16 flex items-baseline pb-6 sm:pb-7">
            <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.totalPeers }}</p>
          </dd>
        </div>

        <!-- Connected Peers -->
        <div class="relative overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-12 pt-5 shadow sm:px-6 sm:pt-6">
          <dt>
            <div class="absolute rounded-md bg-indigo-500 p-3">
              <SignalIcon class="h-6 w-6 text-white" aria-hidden="true" />
            </div>
            <p class="ml-16 truncate text-sm font-medium text-gray-500 dark:text-gray-400">Connected</p>
          </dt>
          <dd class="ml-16 flex items-baseline pb-6 sm:pb-7">
            <p class="text-2xl font-semibold text-gray-900 dark:text-white">{{ stats.connectedPeers }}</p>
          </dd>
        </div>
      </dl>
    </div>

    <!-- Filter Bar -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-8">
      <div class="bg-white dark:bg-gray-800 shadow sm:rounded-lg">
        <div class="px-4 py-5 sm:p-6">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-4">
            <!-- Agent Filter -->
            <div>
              <label for="agent-filter" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">Agent</label>
              <select
                id="agent-filter"
                v-model="filters.agent"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 dark:text-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6"
              >
                <option value="all">All Agents</option>
                <option v-for="agent in availableAgents" :key="agent" :value="agent">
                  {{ agent }}
                </option>
              </select>
            </div>

            <!-- Type Filter -->
            <div>
              <label for="type-filter" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">Type</label>
              <select
                id="type-filter"
                v-model="filters.type"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 dark:text-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6"
              >
                <option value="all">All Types</option>
                <option value="server">Server</option>
                <option value="client">Client</option>
                <option value="routing">Routing</option>
              </select>
            </div>

            <!-- Status Filter -->
            <div>
              <label for="status-filter" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">Status</label>
              <select
                id="status-filter"
                v-model="filters.status"
                class="mt-2 block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 dark:text-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6"
              >
                <option value="all">All Status</option>
                <option value="active">Active</option>
                <option value="inactive">Inactive</option>
              </select>
            </div>

            <!-- Search -->
            <div>
              <label for="search" class="block text-sm font-medium leading-6 text-gray-900 dark:text-white">Search</label>
              <div class="relative mt-2 rounded-md shadow-sm">
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                  <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" aria-hidden="true" />
                </div>
                <input
                  type="text"
                  v-model="filters.search"
                  class="block w-full rounded-md border-0 py-1.5 pl-10 text-gray-900 dark:text-white dark:bg-gray-700 ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6"
                  placeholder="Search interfaces..."
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Interfaces Table -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 mt-8 pb-12">
      <div class="bg-white dark:bg-gray-800 shadow sm:rounded-lg">
        <div class="px-4 py-5 sm:px-6 border-b border-gray-200 dark:border-gray-700">
          <h3 class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
            Interfaces
            <span class="ml-2 text-sm font-normal text-gray-500 dark:text-gray-400">
              ({{ filteredInterfaces.length }} of {{ interfaces.length }})
            </span>
          </h3>
        </div>

        <!-- Loading State -->
        <div v-if="loading" class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading interfaces...</p>
        </div>

        <!-- Error State -->
        <div v-else-if="error" class="px-4 py-12 text-center">
          <p class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
          <button
            @click="loadInterfaces"
            class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
          >
            <ArrowPathIcon class="h-4 w-4" />
            Retry
          </button>
        </div>

        <!-- Table -->
        <div v-else-if="filteredInterfaces.length > 0" class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
            <thead class="bg-gray-50 dark:bg-gray-900">
              <tr>
                <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-gray-900 dark:text-white sm:pl-6">
                  Agent
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Interface
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Type
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Port
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Address
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Peers
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-gray-900 dark:text-white">
                  Status
                </th>
                <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                  <span class="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200 dark:divide-gray-700 bg-white dark:bg-gray-800">
              <tr
                v-for="iface in filteredInterfaces"
                :key="iface.id"
                class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors"
              >
                <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-gray-900 dark:text-white sm:pl-6">
                  {{ iface.agent_id }}
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                  <div class="flex items-center gap-2">
                    <GlobeAltIcon class="h-5 w-5 text-gray-400" />
                    <span class="font-medium">{{ iface.interface_name }}</span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                  <span
                    :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                      iface.interface_type === 'server'
                        ? 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/20 dark:text-blue-400 dark:ring-blue-400/30'
                        : iface.interface_type === 'client'
                        ? 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-900/20 dark:text-green-400 dark:ring-green-400/30'
                        : 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/20 dark:text-purple-400 dark:ring-purple-400/30'
                    ]"
                  >
                    {{ iface.interface_type }}
                  </span>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                  {{ iface.listen_port || 'N/A' }}
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                  <div class="max-w-xs truncate" :title="iface.address.join(', ')">
                    {{ iface.address[0] || 'N/A' }}
                    <span v-if="iface.address.length > 1" class="text-gray-400">
                      +{{ iface.address.length - 1 }}
                    </span>
                  </div>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-300">
                  <span class="inline-flex items-center gap-x-1.5">
                    <span class="font-medium text-gray-900 dark:text-white">{{ iface.connected_peers }}</span>
                    <span class="text-gray-400">/</span>
                    <span>{{ iface.peer_count }}</span>
                  </span>
                </td>
                <td class="whitespace-nowrap px-3 py-4 text-sm">
                  <span
                    :class="[
                      'inline-flex items-center gap-x-1.5 rounded-md px-2 py-1 text-xs font-medium',
                      iface.status === 'active'
                        ? 'bg-green-50 text-green-700 dark:bg-green-900/20 dark:text-green-400'
                        : 'bg-gray-50 text-gray-600 dark:bg-gray-900/20 dark:text-gray-400'
                    ]"
                  >
                    <span
                      :class="[
                        'h-1.5 w-1.5 rounded-full',
                        iface.status === 'active' ? 'bg-green-500' : 'bg-gray-400'
                      ]"
                    ></span>
                    {{ iface.status }}
                  </span>
                </td>
                <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
                  <button
                    type="button"
                    class="text-primary-600 hover:text-primary-900 dark:text-primary-400 dark:hover:text-primary-300"
                  >
                    View
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Empty State -->
        <div v-else class="px-4 py-12 text-center">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No interfaces found</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ filters.agent !== 'all' || filters.type !== 'all' || filters.status !== 'all' || filters.search
              ? 'Try adjusting your filters'
              : 'Get started by creating a new interface' }}
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UsersIcon,
  SignalIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon
} from '@heroicons/vue/24/outline'

// Interface data
interface WireGuardInterface {
  id: number
  agent_id: string
  interface_name: string
  interface_type: string
  listen_port: number | null
  public_key: string
  address: string[]
  dns: string[]
  mtu: number
  status: string
  peer_count: number
  connected_peers: number
  created_at: string
  updated_at: string
}

const interfaces = ref<WireGuardInterface[]>([])
const loading = ref(false)
const error = ref('')

// Filters
const filters = ref({
  agent: 'all',
  type: 'all',
  status: 'all',
  search: ''
})

// Computed: Available agents for filter
const availableAgents = computed(() => {
  const agents = new Set(interfaces.value.map(i => i.agent_id))
  return Array.from(agents).sort()
})

// Computed: Filtered interfaces
const filteredInterfaces = computed(() => {
  return interfaces.value.filter(iface => {
    // Agent filter
    if (filters.value.agent !== 'all' && iface.agent_id !== filters.value.agent) {
      return false
    }

    // Type filter
    if (filters.value.type !== 'all' && iface.interface_type !== filters.value.type) {
      return false
    }

    // Status filter
    if (filters.value.status !== 'all' && iface.status !== filters.value.status) {
      return false
    }

    // Search filter
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      return (
        iface.interface_name.toLowerCase().includes(search) ||
        iface.agent_id.toLowerCase().includes(search) ||
        iface.address.some(addr => addr.toLowerCase().includes(search))
      )
    }

    return true
  })
})

// Computed: Statistics
const stats = computed(() => {
  return {
    total: interfaces.value.length,
    active: interfaces.value.filter(i => i.status === 'active').length,
    totalPeers: interfaces.value.reduce((sum, i) => sum + i.peer_count, 0),
    connectedPeers: interfaces.value.reduce((sum, i) => sum + i.connected_peers, 0)
  }
})

// Load interfaces from API
const loadInterfaces = async () => {
  loading.value = true
  error.value = ''

  try {
    const data = await apiRequest('/api/v1/interfaces')
    interfaces.value = data
  } catch (err: any) {
    error.value = err.message || 'Failed to load interfaces'
    console.error('Failed to load interfaces:', err)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadInterfaces()
})
</script>
