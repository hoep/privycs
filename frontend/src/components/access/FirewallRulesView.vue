<template>
  <div>
    <!-- Stats Overview -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Rules -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Rules</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.total || 0 }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                <FireIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">All firewall rules</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-warning-500 to-warning-600"></div>
      </div>

      <!-- Active Rules -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Active Rules</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.active }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Currently active rules</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- Protected Users -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Protected Users</p>
              <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white tabular-nums leading-tight">{{ stats.users }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <UsersIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Users with firewall rules</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- Last Sync -->
      <div class="relative overflow-hidden bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Last Sync</p>
              <p class="mt-3 text-2xl font-bold text-gray-900 dark:text-white">{{ stats.lastSync || 'Never' }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <ArrowPathIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400 truncate">Firewall rules synced</p>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="mt-8 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
      <div class="flex items-center space-x-2 flex-wrap gap-2">
        <!-- Search -->
        <div class="relative">
          <input
            type="text"
            v-model="filters.search"
            placeholder="Search rules, users..."
            class="block w-64 rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-warning-600 sm:text-sm sm:leading-6 bg-surface dark:bg-gray-800 dark:text-white"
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
      </div>

      <!-- Sync All Button -->
      <button
        @click="syncAllFirewalls"
        :disabled="syncing"
        class="inline-flex items-center gap-x-1.5 rounded-md bg-warning-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-warning-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-warning-600 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <ArrowPathIcon :class="['h-5 w-5', syncing && 'animate-spin']" aria-hidden="true" />
        {{ syncing ? 'Syncing...' : 'Sync All' }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-warning-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading firewall rules...</p>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
          <button
            @click="fetchData"
            class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-warning-600 hover:bg-warning-700"
          >
            Retry
          </button>
        </div>
      </div>
    </div>

    <!-- No Rules State -->
    <div v-else-if="filteredRules.length === 0" class="mt-8 pb-12">
      <div class="shadow ring-1 ring-border ring-opacity-5 rounded-lg overflow-hidden">
        <div class="px-4 py-12 text-center bg-surface">
          <FireIcon class="mx-auto h-12 w-12 text-gray-400" />
          <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No firewall rules</h3>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Firewall rules are generated automatically from network access grants.</p>
        </div>
      </div>
    </div>

    <!-- Rules Table -->
    <div v-else class="mt-8 flow-root">
      <div class="-mx-4 -my-2 overflow-x-auto sm:-mx-6 lg:-mx-8">
        <div class="inline-block min-w-full py-2 align-middle sm:px-6 lg:px-8">
          <div class="overflow-hidden shadow ring-1 ring-black ring-opacity-5 sm:rounded-lg">
            <table class="min-w-full divide-y divide-gray-300 dark:divide-gray-700">
              <thead class="bg-gray-50 dark:bg-gray-800">
                <tr>
                  <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-xs font-semibold text-gray-900 dark:text-white sm:pl-6">User</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Chain</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Rule</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Status</th>
                  <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900 dark:text-white">Last Sync</th>
                  <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                    <span class="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-200 dark:divide-gray-700 bg-white dark:bg-gray-900">
                <tr v-for="rule in filteredRules" :key="rule.id" class="hover:bg-gray-50 dark:hover:bg-gray-800">
                  <td class="whitespace-nowrap py-4 pl-4 pr-3 text-sm sm:pl-6">
                    <div class="flex items-center">
                      <div class="flex-shrink-0 h-8 w-8 bg-gray-200 dark:bg-gray-700 rounded-full flex items-center justify-center">
                        <UserIcon class="h-4 w-4 text-gray-600 dark:text-gray-300" />
                      </div>
                      <div class="ml-3">
                        <div class="font-medium text-gray-900 dark:text-white">{{ rule.user?.email || 'System' }}</div>
                        <div class="text-gray-500 dark:text-gray-400">{{ rule.vpn_ip || '-' }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-900 dark:text-white font-mono">
                    {{ rule.chain }}
                  </td>
                  <td class="px-3 py-4 text-sm text-gray-500 dark:text-gray-400 font-mono max-w-md truncate">
                    {{ rule.rule }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span :class="[
                      'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium',
                      rule.is_active ? 'bg-success-50 text-success-700 ring-1 ring-inset ring-success-600/20 dark:bg-success-500/10 dark:text-success-400 dark:ring-success-500/20' : 'bg-gray-50 text-gray-700 ring-1 ring-inset ring-gray-600/20 dark:bg-gray-500/10 dark:text-gray-400 dark:ring-gray-500/20'
                    ]">
                      {{ rule.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-500 dark:text-gray-400">
                    {{ rule.last_sync ? formatDate(rule.last_sync) : 'Never' }}
                  </td>
                  <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-sm font-medium sm:pr-6">
                    <button
                      @click="syncUserRules(rule.user_id)"
                      class="text-warning-600 hover:text-warning-900 dark:text-warning-400 dark:hover:text-warning-300"
                    >
                      Sync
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
  FireIcon,
  CheckCircleIcon,
  UsersIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ArrowPathIcon,
  UserIcon
} from '@heroicons/vue/24/outline'

const loading = ref(false)
const syncing = ref(false)
const error = ref(null)
const rules = ref([])
const users = ref([])

const filters = ref({
  search: '',
  user_id: null
})

const stats = computed(() => ({
  total: rules.value.length,
  active: rules.value.filter(r => r.is_active).length,
  users: new Set(rules.value.map(r => r.user_id)).size,
  lastSync: rules.value.length > 0 ? formatDate(rules.value[0].last_sync) : null
}))

const selectedUserName = computed(() => {
  const user = users.value.find(u => u.id === filters.value.user_id)
  return user ? user.email : null
})

const filteredRules = computed(() => {
  return rules.value.filter(rule => {
    if (filters.value.user_id && rule.user_id !== filters.value.user_id) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      const userEmail = rule.user?.email?.toLowerCase() || ''
      const ruleText = rule.rule?.toLowerCase() || ''
      const chain = rule.chain?.toLowerCase() || ''
      if (!userEmail.includes(search) && !ruleText.includes(search) && !chain.includes(search)) return false
    }
    return true
  })
})

const formatDate = (dateString: string) => {
  if (!dateString) return 'Never'
  const date = new Date(dateString)
  return date.toLocaleDateString() + ' ' + date.toLocaleTimeString()
}

const fetchData = async () => {
  loading.value = true
  error.value = null
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    const [rulesRes, usersRes] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/firewall/rules')),
      apiRequest(buildApiUrl('/api/v1/users'))
    ])

    const [rulesData, usersData] = await Promise.all([
      rulesRes.json(),
      usersRes.json()
    ])

    rules.value = rulesData.rules || []
    users.value = usersData.users || []
  } catch (err: any) {
    error.value = err.message || 'Failed to load firewall rules'
  } finally {
    loading.value = false
  }
}

const syncAllFirewalls = async () => {
  syncing.value = true
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    await apiRequest(buildApiUrl('/api/v1/firewall/sync-all'), {
      method: 'POST'
    })
    await fetchData()
  } catch (err: any) {
    error.value = err.message || 'Failed to sync firewalls'
  } finally {
    syncing.value = false
  }
}

const syncUserRules = async (userId: string) => {
  try {
    const { apiRequest, buildApiUrl } = await import('@/config/api')
    await apiRequest(buildApiUrl(`/api/v1/firewall/sync/${userId}`), {
      method: 'POST'
    })
    await fetchData()
  } catch (err: any) {
    error.value = err.message || 'Failed to sync user rules'
  }
}

onMounted(() => {
  fetchData()
})
</script>
