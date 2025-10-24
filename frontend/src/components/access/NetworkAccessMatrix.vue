<template>
  <div>
    <!-- Stats Overview Cards -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Grants -->
      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-green-500 to-green-600 text-white">
              <ShieldCheckIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Total</p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Grants</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
          </div>
        </div>
      </div>

      <!-- Active Grants -->
      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-blue-500 to-blue-600 text-white">
              <CheckCircleIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Active</p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Grants</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.active }}</p>
          </div>
        </div>
      </div>

      <!-- Expired/Expiring -->
      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-yellow-500 to-yellow-600 text-white">
              <ClockIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Expiring</p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Soon</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.expiring }}</p>
          </div>
        </div>
      </div>

      <!-- Networks -->
      <div class="group bg-white/80 dark:bg-gray-800/80 backdrop-blur-sm rounded-2xl shadow-xl border border-white/20 dark:border-gray-700/20 p-3 hover:shadow-2xl hover:scale-105 transition-all duration-300">
        <div class="flex items-start justify-between">
          <div class="flex items-center space-x-3">
            <div class="p-2 rounded-lg transition-all duration-300 group-hover:scale-110 bg-gradient-to-br from-indigo-500 to-indigo-600 text-white">
              <GlobeAltIcon class="h-5 w-5" />
            </div>
            <div>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Protected</p>
              <p class="text-sm font-medium text-gray-600 dark:text-gray-300 leading-tight">Networks</p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-2xl font-bold text-gray-900 dark:text-white">{{ stats.networks }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Bar with Grant Access Button -->
    <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
      <div class="flex items-center space-x-2 flex-wrap gap-2">
        <!-- Search -->
        <div class="relative">
          <input
            type="text"
            v-model="filters.search"
            placeholder="Search users, networks..."
            class="block w-64 rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-green-600 sm:text-sm sm:leading-6 bg-surface dark:bg-gray-800 dark:text-white"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
          </div>
        </div>

        <!-- User Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ selectedUserName || 'All Users' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 max-h-64 overflow-y-auto">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.user_id = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    All Users
                  </button>
                </MenuItem>
                <MenuItem v-for="user in users" :key="user.id" v-slot="{ active }">
                  <button @click="filters.user_id = user.id" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UserIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    {{ user.email }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Network Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ selectedNetworkName || 'All Networks' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 max-h-64 overflow-y-auto">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.network_id = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    All Networks
                  </button>
                </MenuItem>
                <MenuItem v-for="network in networks" :key="network.id" v-slot="{ active }">
                  <button @click="filters.network_id = network.id" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <GlobeAltIcon :class="[active ? 'text-gray-900 dark:text-white' : 'text-gray-500 dark:text-gray-400', 'mr-3 size-5']" aria-hidden="true" />
                    {{ network.name }} ({{ network.cidr }})
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- Access Type Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
            {{ filters.access_type ? formatAccessType(filters.access_type) : 'All Access Types' }}
            <ChevronDownIcon class="-mr-1 size-5 text-gray-500" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.access_type = null" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    All Access Types
                  </button>
                </MenuItem>
                <MenuItem v-for="type in accessTypes" :key="type" v-slot="{ active }">
                  <button @click="filters.access_type = type" :class="[active ? 'bg-gray-100 dark:bg-gray-700 text-gray-900 dark:text-white' : 'text-gray-700 dark:text-gray-300', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    {{ formatAccessType(type) }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>
      </div>

      <!-- Grant Access Button -->
      <button
        @click="openGrantModal"
        class="inline-flex items-center gap-x-1.5 rounded-md bg-green-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-green-600"
      >
        <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
        Grant Access
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-green-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading access grants...</p>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <p class="text-sm text-red-600 dark:text-red-400">{{ error }}</p>
          <button
            @click="fetchData"
            class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-green-600 hover:bg-green-700"
          >
            Retry
          </button>
        </div>
      </div>
    </div>

    <!-- Access Grants Table -->
    <div v-else-if="filteredGrants.length === 0" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No access grants</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by granting network access to users.</p>
          <div class="mt-6">
            <button
              @click="openGrantModal"
              class="inline-flex items-center rounded-md bg-green-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-green-500"
            >
              <PlusIcon class="-ml-0.5 mr-1.5 h-5 w-5" />
              Grant Access
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Table View -->
    <div v-else class="mt-8 flow-root">
      <div class="-mx-4 -my-2 overflow-x-auto sm:-mx-6 lg:-mx-8">
        <div class="inline-block min-w-full py-2 align-middle sm:px-6 lg:px-8">
          <div class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 sm:rounded-lg">
            <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
              <thead class="bg-gray-50 dark:bg-gray-800">
                <tr>
                  <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-xs font-semibold text-gray-900 dark:text-white sm:pl-6">User</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Network</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Access Type</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Status</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Expires</th>
                  <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                    <span class="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-gray-700 bg-white dark:bg-gray-900">
                <tr v-for="grant in filteredGrants" :key="grant.id" class="hover:bg-gray-50 dark:hover:bg-gray-800">
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                    <div class="flex items-center">
                      <div class="flex-shrink-0 h-8 w-8 bg-gray-200 dark:bg-gray-700 rounded-full flex items-center justify-center">
                        <UserIcon class="h-4 w-4 text-gray-600 dark:text-gray-300" />
                      </div>
                      <div class="ml-3">
                        <div class="font-medium text-gray-900 dark:text-white">{{ grant.user?.email || 'Unknown' }}</div>
                        <div class="text-gray-500 dark:text-gray-400">{{ grant.user?.name || '-' }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <div class="font-medium text-gray-900 dark:text-white">{{ grant.network?.name || 'Unknown' }}</div>
                    <div class="text-gray-500 dark:text-gray-400">{{ grant.network?.cidr || '-' }}</div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium',
                      getAccessTypeBadgeClass(grant.access_type)
                    ]">
                      {{ formatAccessType(grant.access_type) }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium',
                      grant.is_active ? 'bg-green-50 text-green-700 ring-1 ring-inset ring-green-600/20 dark:bg-green-500/10 dark:text-green-400 dark:ring-green-500/20' : 'bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-500/10 dark:text-gray-400 dark:ring-gray-500/20'
                    ]">
                      {{ grant.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
                    {{ grant.expires_at ? formatDate(grant.expires_at) : 'Never' }}
                  </td>
                  <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
                    <button
                      @click="revokeAccess(grant)"
                      class="text-red-600 hover:text-red-900 dark:text-red-400 dark:hover:text-red-300"
                    >
                      Revoke
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  ShieldCheckIcon,
  CheckCircleIcon,
  ClockIcon,
  GlobeAltIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  PlusIcon,
  UsersIcon,
  UserIcon
} from '@heroicons/vue/24/outline'

// Mock data - replace with real API calls
const loading = ref(false)
const error = ref(null)
const grants = ref([])
const users = ref([])
const networks = ref([])

const filters = ref({
  search: '',
  user_id: null,
  network_id: null,
  access_type: null
})

const stats = computed(() => ({
  total: grants.value.length,
  active: grants.value.filter(g => g.is_active).length,
  expiring: grants.value.filter(g => g.expires_at && new Date(g.expires_at) < new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)).length,
  networks: new Set(grants.value.map(g => g.network_id)).size
}))

const accessTypes = ['full', 'ssh_only', 'web_only', 'rdp_only', 'custom']

const selectedUserName = computed(() => {
  const user = users.value.find(u => u.id === filters.value.user_id)
  return user ? user.email : null
})

const selectedNetworkName = computed(() => {
  const network = networks.value.find(n => n.id === filters.value.network_id)
  return network ? network.name : null
})

const filteredGrants = computed(() => {
  return grants.value.filter(grant => {
    if (filters.value.user_id && grant.user_id !== filters.value.user_id) return false
    if (filters.value.network_id && grant.network_id !== filters.value.network_id) return false
    if (filters.value.access_type && grant.access_type !== filters.value.access_type) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      const userEmail = grant.user?.email?.toLowerCase() || ''
      const networkName = grant.network?.name?.toLowerCase() || ''
      if (!userEmail.includes(search) && !networkName.includes(search)) return false
    }
    return true
  })
})

const formatAccessType = (type: string) => {
  const types = {
    'full': 'Full Access',
    'ssh_only': 'SSH Only',
    'web_only': 'Web Only',
    'rdp_only': 'RDP Only',
    'custom': 'Custom'
  }
  return types[type] || type
}

const getAccessTypeBadgeClass = (type: string) => {
  const classes = {
    'full': 'bg-purple-50 text-purple-700 ring-1 ring-inset ring-purple-600/20 dark:bg-purple-500/10 dark:text-purple-400 dark:ring-purple-500/20',
    'ssh_only': 'bg-blue-50 text-blue-700 ring-1 ring-inset ring-blue-600/20 dark:bg-blue-500/10 dark:text-blue-400 dark:ring-blue-500/20',
    'web_only': 'bg-green-50 text-green-700 ring-1 ring-inset ring-green-600/20 dark:bg-green-500/10 dark:text-green-400 dark:ring-green-500/20',
    'rdp_only': 'bg-orange-50 text-orange-700 ring-1 ring-inset ring-orange-600/20 dark:bg-orange-500/10 dark:text-orange-400 dark:ring-orange-500/20',
    'custom': 'bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-500/10 dark:text-gray-400 dark:ring-gray-500/20'
  }
  return classes[type] || classes['custom']
}

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString() + ' ' + date.toLocaleTimeString()
}

const fetchData = async () => {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [grantsRes, usersRes, networksRes] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/network-access')),
      apiRequest(buildApiUrl('/api/v1/users')),
      apiRequest(buildApiUrl('/api/v1/networks'))
    ])

    const [grantsData, usersData, networksData] = await Promise.all([
      grantsRes.json(),
      usersRes.json(),
      networksRes.json()
    ])

    grants.value = grantsData.access_grants || []
    users.value = usersData.users || []
    networks.value = networksData.networks || []
  } catch (err: any) {
    error.value = err.message || 'Failed to load access grants'
  } finally {
    loading.value = false
  }
}

const openGrantModal = () => {
  // TODO: Implement grant access modal
  console.log('Open grant access modal')
}

const revokeAccess = async (grant: any) => {
  if (confirm(`Revoke access for ${grant.user?.email} to ${grant.network?.name}?`)) {
    try {
      const { apiRequest, buildApiUrl } = await import('@/config/api')
      await apiRequest(buildApiUrl(`/api/v1/users/${grant.user_id}/network-access/${grant.id}`), {
        method: 'DELETE'
      })
      await fetchData()
    } catch (err: any) {
      error.value = err.message || 'Failed to revoke access'
    }
  }
}

onMounted(() => {
  fetchData()
})
</script>
