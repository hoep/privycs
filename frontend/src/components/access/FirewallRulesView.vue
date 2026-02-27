<template>
  <div>
    <!-- Stats Overview -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Total Rules -->
      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Rules</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total || 0 }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <FireIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Enforced iptables rules</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Active Rules -->
      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Rules</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Currently applied on agents</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Protected Users -->
      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Protected Users</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.users }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <UsersIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Users with firewall rules</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Last Sync -->
      <div class="relative overflow-hidden card rounded-xl shadow-sm hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Last Sync</p>
              <p class="mt-3 text-2xl font-bold text-text">{{ stats.lastSync || 'Never' }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <ArrowPathIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Firewall rules synced</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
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
            placeholder="Search rules, IPs, networks..."
            class="block w-64 rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
          </div>
        </div>

        <!-- Action Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
            {{ filters.action || 'All Actions' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-44 origin-top-right rounded-md bg-surface border border-border">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.action = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">All Actions</button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.action = 'ACCEPT'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">ACCEPT</button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.action = 'DROP'" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">DROP</button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <!-- User Filter -->
        <Menu as="div" class="relative inline-block">
          <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
            {{ selectedUserName || 'All Users' }}
            <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" aria-hidden="true" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute right-0 z-10 mt-2 w-64 origin-top-right rounded-md bg-surface border border-border max-h-64 overflow-y-auto">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.user_id = null" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UsersIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    All Users
                  </button>
                </MenuItem>
                <MenuItem v-for="user in uniqueUsers" :key="user.id" v-slot="{ active }">
                  <button @click="filters.user_id = user.id" :class="[active ? 'bg-surface-tertiary text-text' : 'text-text-secondary', 'flex items-center px-4 py-2 text-sm w-full text-left']">
                    <UserIcon :class="[active ? 'text-text' : 'text-text-secondary', 'mr-3 size-5']" aria-hidden="true" />
                    {{ user.name || user.email || user.id }}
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
        class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <ArrowPathIcon :class="['h-5 w-5', syncing && 'animate-spin']" aria-hidden="true" />
        {{ syncing ? 'Syncing...' : 'Sync All' }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="mt-8 pb-12">
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-4 py-12 text-center">
          <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
          <p class="mt-2 text-sm text-text-secondary">Loading firewall rules...</p>
        </div>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="mt-8 pb-12">
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-4 py-12 text-center">
          <p class="text-sm text-primary-600 dark:text-primary-400">{{ error }}</p>
          <button @click="fetchData" class="mt-4 inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700">Retry</button>
        </div>
      </div>
    </div>

    <!-- No Rules State -->
    <div v-else-if="filteredRules.length === 0" class="mt-8 pb-12">
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="px-4 py-12 text-center">
          <FireIcon class="mx-auto h-12 w-12 text-text-secondary" />
          <h3 class="mt-2 text-sm font-semibold text-text">No firewall rules</h3>
          <p class="mt-1 text-sm text-text-secondary">Firewall rules are generated automatically from network access grants. Click "Sync All" to generate.</p>
        </div>
      </div>
    </div>

    <!-- Rules Table -->
    <div v-else class="mt-8">
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Firewall Rules</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ filteredRules.length }} rule(s)</p>
            </div>
            <!-- Pagination Controls (top) -->
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('user')" class="group inline-flex">
                    User / Source
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'user' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'user' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('destination')" class="group inline-flex">
                    Destination
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'destination' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'destination' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('action')" class="group inline-flex">
                    Action
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'action' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'action' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  Protocol
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortBy('applied')" class="group inline-flex">
                    Applied
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'applied' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'applied' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="rule in paginatedRules" :key="rule.id || (rule.source_ip + rule.destination_cidr)" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <div class="flex-shrink-0 h-8 w-8 rounded-full flex items-center justify-center"
                         :class="rule.action === 'DROP' ? 'bg-red-100 dark:bg-red-900/30' : 'bg-green-100 dark:bg-green-900/30'">
                      <UserIcon class="h-4 w-4" :class="rule.action === 'DROP' ? 'text-red-600 dark:text-red-400' : 'text-green-600 dark:text-green-400'" />
                    </div>
                    <div class="ml-3">
                      <div class="text-sm font-medium text-text">{{ getUserName(rule.user_id) }}</div>
                      <div class="flex items-center gap-1.5 mt-0.5">
                        <!-- Protocol Logo -->
                        <svg v-if="rule.vpn_protocol === 'wireguard'" class="h-3.5 w-3.5 flex-shrink-0" viewBox="0 0 24 24" fill="#88171A">
                          <path d="M23.98 11.645S24.533 0 11.735 0C.418 0 .064 11.17.064 11.17S-1.6 24 11.997 24C25.04 24 23.98 11.645 23.98 11.645zM8.155 7.576c2.4-1.47 5.469-.571 6.618 1.638.218.419.246 1.063.108 1.503-.477 1.516-1.601 2.366-3.145 2.728.455-.39.817-.832.933-1.442a2.112 2.112 0 0 0-.364-1.677 2.14 2.14 0 0 0-2.465-.75c-.95.36-1.47 1.228-1.377 2.294.087.99.839 1.632 2.245 1.876-.21.111-.372.193-.53.281a5.113 5.113 0 0 0-1.644 1.43c-.143.192-.24.208-.458.075-2.827-1.729-3.009-6.067.078-7.956z"/>
                        </svg>
                        <svg v-else-if="rule.vpn_protocol === 'openvpn'" class="h-3.5 w-3.5 flex-shrink-0" viewBox="0 0 24 24" fill="#EA7E20">
                          <path d="M12 .357C5.385.357 0 5.69 0 12.254c0 4.36 2.358 8.153 5.896 10.204l.77-5.076a7.046 7.046 0 01-1.846-4.719c0-3.897 3.18-7.076 7.13-7.076 3.948 0 7.126 3.18 7.126 7.076 0 1.847-.717 3.488-1.846 4.77L18 22.51c3.59-2.05 6-5.899 6-10.258C24 5.69 18.615.357 12 .357zm-.05 8.157a3.786 3.786 0 00-3.796 3.795 3.738 3.738 0 002.461 3.54L9.13 23.643h5.64l-1.435-7.795c1.385-.564 2.41-1.898 2.41-3.54a3.786 3.786 0 00-3.795-3.794z"/>
                        </svg>
                        <StrongSwanIcon v-else-if="rule.vpn_protocol === 'ipsec'" class="h-3.5 w-3.5 flex-shrink-0 text-info-500" />
                        <span class="text-xs text-text-tertiary truncate max-w-[180px]">{{ rule.peer_name || rule.source_ip }}</span>
                      </div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="text-sm font-mono text-text">{{ rule.destination_cidr }}</div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span :class="[
                    'inline-flex items-center rounded-md px-2 py-1 text-xs font-bold',
                    rule.action === 'DROP'
                      ? 'bg-red-50 text-red-700 ring-1 ring-inset ring-red-600/20 dark:bg-red-500/10 dark:text-red-400 dark:ring-red-500/20'
                      : 'bg-green-50 text-green-700 ring-1 ring-inset ring-green-600/20 dark:bg-green-500/10 dark:text-green-400 dark:ring-green-500/20'
                  ]">
                    {{ rule.action }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  {{ rule.protocol || 'all' }}<span v-if="rule.destination_port > 0" class="text-text-tertiary">:{{ rule.destination_port }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                  {{ rule.applied_at ? formatDate(rule.applied_at) : 'Never' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Pagination Footer -->
        <div v-if="filteredRules.length > 0" class="px-6 py-4 bg-surface-secondary border-t border-border rounded-b-xl">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              Showing {{ ((currentPage - 1) * itemsPerPage) + 1 }} to {{ Math.min(currentPage * itemsPerPage, filteredRules.length) }} of {{ filteredRules.length }} rule(s)
            </span>
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button
                @click="currentPage = Math.max(1, currentPage - 1)"
                :disabled="currentPage === 1"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary">
                Page {{ currentPage }} of {{ totalPages }}
              </span>
              <button
                @click="currentPage = Math.min(totalPages, currentPage + 1)"
                :disabled="currentPage === totalPages"
                class="px-2 py-1 text-sm text-text-secondary hover:text-text disabled:opacity-50 disabled:cursor-not-allowed"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import {
  FireIcon,
  CheckCircleIcon,
  UsersIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ArrowPathIcon,
  UserIcon
} from '@heroicons/vue/24/outline'
import StrongSwanIcon from '@/components/icons/StrongSwanIcon.vue'

const loading = ref(false)
const syncing = ref(false)
const error = ref<string | null>(null)
const rules = ref<any[]>([])
const users = ref<any[]>([])

const filters = ref({
  search: '',
  user_id: null as string | null,
  action: null as string | null
})

// Sorting state (matches UsersView pattern)
const sortColumn = ref<string | null>(null)
const sortOrder = ref<'asc' | 'desc' | null>(null)

// Pagination state
const itemsPerPage = 20
const currentPage = ref(1)

const stats = computed(() => ({
  total: rules.value.length,
  active: rules.value.filter(r => r.is_applied).length,
  users: new Set(rules.value.map(r => r.user_id)).size,
  lastSync: rules.value.length > 0 && rules.value[0].applied_at ? formatDate(rules.value[0].applied_at) : null
}))

const uniqueUsers = computed(() => {
  const seen = new Set()
  return rules.value
    .filter(r => {
      if (seen.has(r.user_id)) return false
      seen.add(r.user_id)
      return true
    })
    .map(r => ({
      id: r.user_id,
      name: getUserName(r.user_id),
      email: users.value.find(u => u.id === r.user_id)?.email
    }))
})

const selectedUserName = computed(() => {
  if (!filters.value.user_id) return null
  return getUserName(filters.value.user_id)
})

const filteredRules = computed(() => {
  let result = rules.value.filter(rule => {
    if (filters.value.user_id && rule.user_id !== filters.value.user_id) return false
    if (filters.value.action && rule.action !== filters.value.action) return false
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      const src = rule.source_ip?.toLowerCase() || ''
      const dst = rule.destination_cidr?.toLowerCase() || ''
      const content = rule.rule_content?.toLowerCase() || ''
      const userName = getUserName(rule.user_id).toLowerCase()
      if (!src.includes(search) && !dst.includes(search) && !content.includes(search) && !userName.includes(search)) return false
    }
    return true
  })

  // Apply sorting
  if (sortColumn.value && sortOrder.value) {
    result = [...result].sort((a, b) => {
      let valA: string, valB: string
      switch (sortColumn.value) {
        case 'user':
          valA = getUserName(a.user_id).toLowerCase()
          valB = getUserName(b.user_id).toLowerCase()
          break
        case 'destination':
          valA = a.destination_cidr || ''
          valB = b.destination_cidr || ''
          break
        case 'action':
          valA = a.action || ''
          valB = b.action || ''
          break
        case 'applied':
          valA = a.applied_at || ''
          valB = b.applied_at || ''
          break
        default:
          return 0
      }
      const cmp = valA.localeCompare(valB)
      return sortOrder.value === 'desc' ? -cmp : cmp
    })
  }

  return result
})

const totalPages = computed(() => Math.ceil(filteredRules.value.length / itemsPerPage))

const paginatedRules = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return filteredRules.value.slice(start, end)
})

// Reset page to 1 when filters or sort change
watch([() => filters.value.search, () => filters.value.user_id, () => filters.value.action, sortColumn, sortOrder], () => {
  currentPage.value = 1
})

// Sort handler matching UsersView: asc -> desc -> clear
const sortBy = (column: string) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') {
      sortOrder.value = 'desc'
    } else if (sortOrder.value === 'desc') {
      sortColumn.value = null
      sortOrder.value = null
    }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const getUserName = (userId: string): string => {
  const user = users.value.find(u => u.id === userId)
  if (!user) return userId?.substring(0, 8) || 'Unknown'
  return `${user.first_name || ''} ${user.last_name || ''}`.trim() || user.email || userId
}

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
    const [rulesData, usersData] = await Promise.all([
      apiRequest(buildApiUrl('/api/v1/firewall/rules')),
      apiRequest(buildApiUrl('/api/v1/users'))
    ])

    rules.value = rulesData.data || rulesData.rules || []
    users.value = usersData.data || usersData.users || usersData || []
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
    await apiRequest(buildApiUrl('/api/v1/network-access/sync'), { method: 'POST' })
    await fetchData()
  } catch (err: any) {
    error.value = err.message || 'Failed to sync firewalls'
  } finally {
    syncing.value = false
  }
}

onMounted(() => {
  fetchData()
})
</script>
