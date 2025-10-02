<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-indigo-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Network Interfaces
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage WireGuard VPN interfaces and peer configurations
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-green-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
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

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Enhanced Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-1">
        <!-- Total Interfaces -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-indigo-500 to-indigo-600 text-white">
                <GlobeAltIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Total
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Interfaces
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.total }}
              </p>
            </div>
          </div>
        </div>

        <!-- Active Interfaces -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-green-500 to-green-600 text-white">
                <CheckCircleIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Active
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Interfaces
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.active }}
              </p>
            </div>
          </div>
        </div>

        <!-- Total Peers -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
                <UsersIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Total
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Peers
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.totalPeers }}
              </p>
            </div>
          </div>
        </div>

        <!-- Connected Peers -->
        <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
          <div class="flex items-start justify-between">
            <div class="flex items-center space-x-3">
              <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-purple-500 to-purple-600 text-white">
                <SignalIcon class="h-5 w-5" />
              </div>
              <div>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Connected
                </p>
                <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">
                  Peers
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-2xl font-bold text-gray-900 dark:text-white">
                {{ stats.connectedPeers }}
              </p>
            </div>
          </div>
        </div>
      </div>

      <!-- Filter Bar -->
      <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div class="flex items-center space-x-2 flex-wrap gap-2">
          <!-- Search -->
          <div class="relative">
            <input
              type="text"
              v-model="filters.search"
              placeholder="Search interfaces..."
              class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface dark:bg-gray-800 dark:text-white"
            />
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
              <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
            </div>
          </div>

          <!-- Agent Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white/10 px-3 py-2 text-sm font-semibold text-white inset-ring-1 inset-ring-white/5 hover:bg-white/20">
              {{ filters.agent !== 'all' ? filters.agent : 'All Agents' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-white/10 rounded-md bg-gray-800 outline-1 -outline-offset-1 outline-white/10">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.agent = 'all'" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      All Agents
                    </button>
                  </MenuItem>
                  <MenuItem v-for="agent in availableAgents" :key="agent" v-slot="{ active }">
                    <button @click="filters.agent = agent" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <ServerIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      {{ agent }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Type Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white/10 px-3 py-2 text-sm font-semibold text-white inset-ring-1 inset-ring-white/5 hover:bg-white/20">
              {{ filters.type !== 'all' ? interfaceTypes.find(t => t.value === filters.type)?.label || filters.type : 'All Types' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-white/10 rounded-md bg-gray-800 outline-1 -outline-offset-1 outline-white/10">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.type = 'all'" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <GlobeAltIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      All Types
                    </button>
                  </MenuItem>
                  <MenuItem v-for="type in interfaceTypes" :key="type.value" v-slot="{ active }">
                    <button @click="filters.type = type.value" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <component :is="type.icon" :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      {{ type.label }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white/10 px-3 py-2 text-sm font-semibold text-white inset-ring-1 inset-ring-white/5 hover:bg-white/20">
              {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-white/10 rounded-md bg-gray-800 outline-1 -outline-offset-1 outline-white/10">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <CheckCircleIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-white/5 text-white outline-hidden' : 'text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                      <XCircleIcon :class="[active ? 'text-white' : 'text-gray-500', 'mr-3 size-5']" aria-hidden="true" />
                      Inactive
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Interfaces Table -->
      <div class="mt-8 pb-12">
        <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
          <!-- Loading State -->
          <div v-if="loading" class="px-4 py-12 text-center bg-surface">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading interfaces...</p>
          </div>

          <!-- Error State -->
          <div v-else-if="error" class="px-4 py-12 text-center bg-surface">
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
            <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-sm font-semibold text-text sm:pl-6">
                  <button @click="sortBy('agent_id')" class="group inline-flex">
                    Agent
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">
                  <button @click="sortBy('interface_name')" class="group inline-flex">
                    Interface
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="sortColumn === 'interface_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">
                  <button @click="sortBy('interface_type')" class="group inline-flex">
                    Type
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="sortColumn === 'interface_type' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'interface_type' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Port</th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">Address</th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">
                  <button @click="sortBy('peer_count')" class="group inline-flex">
                    Peers
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="sortColumn === 'peer_count' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'peer_count' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="px-3 py-3.5 text-left text-sm font-semibold text-text">
                  <button @click="sortBy('status')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-text-secondary group-hover:visible group-focus:visible">
                      <ChevronDownIcon v-if="sortColumn === 'status' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'status' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5" />
                    </span>
                  </button>
                </th>
                <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                  <span class="sr-only">Actions</span>
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border bg-surface">
                <tr
                  v-for="iface in sortedInterfaces"
                  :key="iface.id"
                  class="hover:bg-surface-secondary"
                >
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm font-medium text-text sm:pl-6">
                    {{ iface.agent_id }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <div class="flex items-center gap-2">
                      <GlobeAltIcon class="h-5 w-5 text-text-secondary" />
                      <span class="font-medium">{{ iface.interface_name }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span
                      :class="[
                        'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                        interfaceTypes.find(t => t.value === iface.interface_type)?.color === 'blue'
                          ? 'bg-blue-50 text-blue-700 ring-blue-600/20 dark:bg-blue-900/20 dark:text-blue-400 dark:ring-blue-400/30'
                          : interfaceTypes.find(t => t.value === iface.interface_type)?.color === 'green'
                          ? 'bg-green-50 text-green-700 ring-green-600/20 dark:bg-green-900/20 dark:text-green-400 dark:ring-green-400/30'
                          : interfaceTypes.find(t => t.value === iface.interface_type)?.color === 'purple'
                          ? 'bg-purple-50 text-purple-700 ring-purple-600/20 dark:bg-purple-900/20 dark:text-purple-400 dark:ring-purple-400/30'
                          : 'bg-gray-50 text-gray-700 ring-gray-600/20 dark:bg-gray-900/20 dark:text-gray-400 dark:ring-gray-400/30'
                      ]"
                    >
                      {{ interfaceTypes.find(t => t.value === iface.interface_type)?.label || iface.interface_type }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    {{ iface.listen_port || 'N/A' }}
                  </td>
                  <td class="px-3 py-4 text-sm text-text">
                    <div class="flex flex-col gap-0.5">
                      <div>{{ iface.address[0] || 'N/A' }}</div>
                      <div v-if="iface.address.length > 1" class="text-xs text-text-secondary">
                        {{ iface.address.slice(1).join(', ') }}
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-text">
                    <span class="inline-flex items-center gap-x-1.5">
                      <span class="font-medium text-text">{{ iface.connected_peers }}</span>
                      <span class="text-text-secondary">/</span>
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
          <div v-else class="px-4 py-12 text-center bg-surface">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-text-secondary" />
            <h3 class="mt-2 text-sm font-semibold text-text">No interfaces found</h3>
            <p class="mt-1 text-sm text-text-secondary">
              {{ filters.agent !== 'all' || filters.type !== 'all' || filters.status !== 'all' || filters.search
                ? 'Try adjusting your filters'
                : 'Get started by creating a new interface' }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  UsersIcon,
  SignalIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ArrowPathIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ServerIcon,
  ComputerDesktopIcon,
  XCircleIcon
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

// Interface type configuration (can be modified later)
const interfaceTypes = [
  { value: 'server', label: 'Server', icon: ServerIcon, color: 'blue' },
  { value: 'client', label: 'Client', icon: ComputerDesktopIcon, color: 'green' },
  { value: 'routing', label: 'Routing', icon: ArrowPathIcon, color: 'purple' }
]

const interfaces = ref<WireGuardInterface[]>([])
const loading = ref(false)
const error = ref('')

// Sorting
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)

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

// Computed: Sorted and filtered interfaces
const sortedInterfaces = computed(() => {
  let sorted = [...filteredInterfaces.value]

  if (sortColumn.value && sortOrder.value) {
    sorted.sort((a: any, b: any) => {
      const aVal = a[sortColumn.value!]
      const bVal = b[sortColumn.value!]

      if (aVal === null || aVal === undefined) return 1
      if (bVal === null || bVal === undefined) return -1

      if (typeof aVal === 'string' && typeof bVal === 'string') {
        return sortOrder.value === 'asc'
          ? aVal.localeCompare(bVal)
          : bVal.localeCompare(aVal)
      }

      if (typeof aVal === 'number' && typeof bVal === 'number') {
        return sortOrder.value === 'asc' ? aVal - bVal : bVal - aVal
      }

      return 0
    })
  }

  return sorted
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

// Sort function
const sortBy = (column: string) => {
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
