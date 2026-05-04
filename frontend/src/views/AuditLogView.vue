<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Modern Clean Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ClipboardDocumentListIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">Audit Log</h1>
                <p class="text-sm text-text-secondary">Authentication events, user actions, and security incidents</p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-2">
            <button @click="exportCSV" class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors">
              <ArrowDownTrayIcon class="h-3.5 w-3.5 mr-1.5" />
              Export CSV
            </button>
            <button @click="loadData" :disabled="loading"
              class="inline-flex items-center px-3 py-1.5 bg-surface border border-border rounded-lg text-xs font-medium text-text hover:bg-surface-tertiary transition-colors">
              <ArrowPathIcon :class="['h-3.5 w-3.5 mr-1.5', loading && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>

      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-6">
      <!-- Stats Cards (matching /users pattern) -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8" v-if="stats">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Events</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ClipboardDocumentListIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">In selected time range</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Successful</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.success_count || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Authenticated actions</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Failed</p>
                <p class="mt-3 text-4xl font-bold text-danger-600 dark:text-danger-400 tabular-nums leading-tight">{{ stats.failure_count || 0 }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-danger-100 dark:bg-danger-900/30 rounded-lg">
                  <ExclamationTriangleIcon class="h-7 w-7 text-danger-600 dark:text-danger-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Failed authentications</p>
          </div>
          <div class="h-1 bg-danger-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Event Types</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ Object.keys(stats.by_event_type || {}).length }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <TagIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Distinct action categories</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>
      </div>

      <!-- Filters (above table card) -->
      <div class="flex flex-wrap items-center gap-3 mb-4">
        <div class="relative flex-1 min-w-[200px] max-w-sm">
          <MagnifyingGlassIcon class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-text-tertiary" />
          <input v-model="filters.search" @input="debouncedLoad" type="text" placeholder="Search email, IP, action..."
            class="w-full rounded-lg border-0 py-2 pl-9 pr-3 text-sm text-text ring-1 ring-inset ring-border bg-surface focus:ring-2 focus:ring-primary-600" />
        </div>

        <Menu as="div" class="relative">
          <MenuButton class="inline-flex items-center gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
            {{ filters.event_type ? filters.event_type : 'All Events' }}
            <ChevronDownIcon class="h-4 w-4 text-text-tertiary" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute z-10 mt-2 w-48 rounded-lg bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.event_type = ''; loadData()" :class="[active ? 'bg-surface-hover' : '', 'flex items-center px-4 py-2.5 text-sm w-full text-left text-text']">All Events</button>
                </MenuItem>
                <MenuItem v-for="et in eventTypes" :key="et" v-slot="{ active }">
                  <button @click="filters.event_type = et; loadData()" :class="[active ? 'bg-surface-hover' : '', 'flex items-center px-4 py-2.5 text-sm w-full text-left text-text']">
                    <span class="w-2 h-2 rounded-full mr-2" :class="eventTypeColor(et)" />
                    {{ et }}
                  </button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <Menu as="div" class="relative">
          <MenuButton class="inline-flex items-center gap-x-1.5 rounded-lg bg-surface px-3 py-2 text-sm font-medium text-text ring-1 ring-inset ring-border hover:bg-surface-hover transition-colors">
            {{ filters.success === '' ? 'All Status' : filters.success === 'true' ? 'Success' : 'Failed' }}
            <ChevronDownIcon class="h-4 w-4 text-text-tertiary" />
          </MenuButton>
          <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
            <MenuItems class="absolute z-10 mt-2 w-36 rounded-lg bg-surface border border-border shadow-lg">
              <div class="py-1">
                <MenuItem v-slot="{ active }">
                  <button @click="filters.success = ''; loadData()" :class="[active ? 'bg-surface-hover' : '', 'px-4 py-2.5 text-sm w-full text-left text-text']">All Status</button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.success = 'true'; loadData()" :class="[active ? 'bg-surface-hover' : '', 'px-4 py-2.5 text-sm w-full text-left text-text']">Success</button>
                </MenuItem>
                <MenuItem v-slot="{ active }">
                  <button @click="filters.success = 'false'; loadData()" :class="[active ? 'bg-surface-hover' : '', 'px-4 py-2.5 text-sm w-full text-left text-text']">Failed</button>
                </MenuItem>
              </div>
            </MenuItems>
          </transition>
        </Menu>

        <div class="flex items-center space-x-1 border border-border rounded-lg p-0.5 bg-surface">
          <button
            v-for="tr in timeRanges"
            :key="tr.value"
            @click="filters.range = tr.value; applyDateRange()"
            :class="[
              filters.range === tr.value
                ? 'bg-primary-600 text-white font-semibold'
                : 'text-text hover:bg-surface-tertiary',
              'px-2.5 py-1.5 text-xs rounded-md transition-all'
            ]"
          >
            {{ tr.label }}
          </button>
        </div>
      </div>

      <!-- Events Table -->
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <!-- Card Header (matching /users) -->
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Audit Events</h3>
              <p class="mt-1 text-sm text-text-secondary">{{ total }} event(s) total</p>
            </div>
            <!-- Pagination Controls (matching /users/devices) -->
            <div v-if="totalPages > 1" class="flex items-center space-x-1">
              <button
                @click="prevPage"
                :disabled="filters.offset === 0"
                class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
              >
                <ChevronLeftIcon class="h-5 w-5" />
              </button>
              <span class="text-sm text-text-secondary px-2">
                {{ filters.offset + 1 }}-{{ Math.min(filters.offset + filters.limit, total) }} of {{ total }}
              </span>
              <button
                @click="nextPage"
                :disabled="filters.offset + filters.limit >= total"
                class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
              >
                <ChevronRightIcon class="h-5 w-5" />
              </button>
            </div>
          </div>
        </div>

        <div v-if="loading" class="flex items-center justify-center py-16">
          <div class="animate-spin w-8 h-8 border-2 border-primary-600 border-t-transparent rounded-full" />
        </div>

        <div v-else class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('created_at')" class="group inline-flex">
                    Time
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="filters.sort_by === 'created_at' && filters.sort_order === 'DESC'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="filters.sort_by === 'created_at' && filters.sort_order === 'ASC'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('email')" class="group inline-flex">
                    User
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="filters.sort_by === 'email' && filters.sort_order === 'DESC'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="filters.sort_by === 'email' && filters.sort_order === 'ASC'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('event_type')" class="group inline-flex">
                    Event
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="filters.sort_by === 'event_type' && filters.sort_order === 'DESC'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="filters.sort_by === 'event_type' && filters.sort_order === 'ASC'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">IP Address</th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="toggleSort('success')" class="group inline-flex">
                    Status
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="filters.sort_by === 'success' && filters.sort_order === 'DESC'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="filters.sort_by === 'success' && filters.sort_order === 'ASC'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Error</th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-for="event in events" :key="event.id" class="hover:bg-surface-hover transition-colors">
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ formatTime(event.created_at) }}</td>
                <td class="px-6 py-4 whitespace-nowrap max-w-[14rem]">
                  <span
                    class="block text-sm font-medium text-text truncate"
                    :title="event.email || event.user_id || '-'"
                  >{{ formatUserDisplay(event) }}</span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center gap-1.5 text-sm text-text">
                    <span class="w-2 h-2 rounded-full flex-shrink-0" :class="eventTypeColor(event.event_type)" />
                    {{ event.event_type || event.action }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">
                  {{ ['127.0.0.1/32', '127.0.0.1', '::1'].includes(event.ip_address) ? 'system' : (event.ip_address || '-') }}
                </td>
                <td class="px-6 py-4 whitespace-nowrap">
                  <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="event.success ? 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400' : 'bg-danger-100 text-danger-700 dark:bg-danger-900/30 dark:text-danger-400'">
                    {{ event.success ? 'Success' : 'Failed' }}
                  </span>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-danger-600 dark:text-danger-400 truncate max-w-[200px]">
                  {{ event.error_message || '' }}
                </td>
              </tr>
              <tr v-if="events.length === 0 && !loading">
                <td colspan="6" class="px-6 py-12 text-center text-sm text-text-secondary">No audit events found</td>
              </tr>
            </tbody>
          </table>
        </div>

      </div>
    </div>

    <!-- Detail Modal -->
    <TransitionRoot :show="!!selectedEvent" as="template">
      <Dialog @close="selectedEvent = null" class="relative z-50">
        <div class="fixed inset-0 bg-overlay" />
        <div class="fixed inset-0 flex items-center justify-center p-4">
          <DialogPanel class="w-full max-w-lg bg-surface rounded-xl border border-border shadow-xl p-6">
            <DialogTitle class="text-lg font-semibold text-text mb-4">Event Details</DialogTitle>
            <div v-if="selectedEvent" class="space-y-3 text-sm">
              <div class="grid grid-cols-2 gap-3">
                <div><span class="text-text-tertiary">Event:</span> <span class="text-text font-medium ml-1">{{ selectedEvent.event_type }}</span></div>
                <div><span class="text-text-tertiary">Status:</span> <span class="ml-1 font-medium" :class="selectedEvent.success ? 'text-success-600' : 'text-danger-600'">{{ selectedEvent.success ? 'Success' : 'Failed' }}</span></div>
                <div><span class="text-text-tertiary">User:</span> <span class="text-text ml-1">{{ selectedEvent.email || '-' }}</span></div>
                <div><span class="text-text-tertiary">IP:</span> <span class="text-text font-mono ml-1">{{ selectedEvent.ip_address || '-' }}</span></div>
                <div class="col-span-2"><span class="text-text-tertiary">Time:</span> <span class="text-text ml-1">{{ new Date(selectedEvent.created_at).toLocaleString() }}</span></div>
              </div>
              <div v-if="selectedEvent.error_message" class="bg-danger-50 dark:bg-danger-900/20 border border-danger-200 dark:border-danger-800 rounded-lg p-3">
                <p class="text-xs font-medium text-danger-700 dark:text-danger-300">{{ selectedEvent.error_message }}</p>
              </div>
              <div v-if="selectedEvent.user_agent" class="text-xs text-text-tertiary truncate">{{ selectedEvent.user_agent }}</div>
              <div v-if="selectedEvent.metadata" class="bg-surface-secondary rounded-lg p-3">
                <p class="text-xs font-medium text-text-secondary mb-1">Metadata</p>
                <pre class="text-xs font-mono text-text-secondary overflow-x-auto">{{ JSON.stringify(selectedEvent.metadata, null, 2) }}</pre>
              </div>
            </div>
            <div class="mt-6 flex justify-end">
              <button @click="selectedEvent = null" class="px-4 py-2 text-sm font-medium text-text-secondary border border-border rounded-lg hover:bg-surface-hover">Close</button>
            </div>
          </DialogPanel>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, TransitionRoot, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ClipboardDocumentListIcon, ArrowPathIcon, ArrowDownTrayIcon, MagnifyingGlassIcon, ChevronDownIcon, ChevronUpIcon, ChevronUpDownIcon, ChevronLeftIcon, ChevronRightIcon, CheckCircleIcon, ExclamationTriangleIcon, TagIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

const loading = ref(true)
const events = ref([])
const total = ref(0)
const stats = ref(null)
const selectedEvent = ref(null)
const eventTypes = ref(['login', 'logout', 'failed_login', 'user_updated'])

const timeRanges = [
  { label: '1H', value: '1h' },
  { label: '24H', value: '24h' },
  { label: '7D', value: '7d' },
  { label: '30D', value: '30d' },
  { label: '90D', value: '90d' },
  { label: 'ALL', value: 'all' },
]

const filters = reactive({
  search: '',
  event_type: '',
  success: '',
  range: '7d',
  sort_by: 'created_at',
  sort_order: 'DESC',
  limit: 20,
  offset: 0,
})

const totalPages = computed(() => Math.ceil(total.value / filters.limit))

let searchTimeout = null
function debouncedLoad() {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => { filters.offset = 0; loadData() }, 300)
}

function applyDateRange() {
  filters.offset = 0
  loadData()
}

function toggleSort(col) {
  if (filters.sort_by === col) {
    filters.sort_order = filters.sort_order === 'DESC' ? 'ASC' : 'DESC'
  } else {
    filters.sort_by = col
    filters.sort_order = 'DESC'
  }
  loadData()
}

function prevPage() {
  filters.offset = Math.max(0, filters.offset - filters.limit)
  loadData()
}
function nextPage() {
  filters.offset += filters.limit
  loadData()
}

// Compress a user identifier so the audit-log User column stays inside its
// header width even with long emails. Emails get a head…@domain pattern;
// non-emails just get a hard cap. The full value is exposed via a title
// attribute on the cell so hovering reveals the original string.
function formatUserDisplay(event) {
  const raw = event.email || event.user_id || '-'
  if (raw === '-' || raw.length <= 24) return raw
  const at = raw.indexOf('@')
  if (at > 0) {
    const local = raw.slice(0, at)
    const domain = raw.slice(at)
    const localBudget = Math.max(1, 24 - domain.length - 1)
    if (local.length > localBudget) {
      return local.slice(0, localBudget) + '…' + domain
    }
    return raw
  }
  return raw.slice(0, 23) + '…'
}

function formatTime(t) {
  if (!t) return '-'
  const d = new Date(t)
  const now = new Date()
  const diff = (now - d) / 1000
  if (diff < 60) return 'just now'
  if (diff < 3600) return Math.floor(diff / 60) + 'm ago'
  if (diff < 86400) return Math.floor(diff / 3600) + 'h ago'
  return d.toLocaleDateString() + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function eventTypeColor(type) {
  switch (type) {
    case 'login': return 'bg-success-500'
    case 'logout': return 'bg-info-500'
    case 'failed_login': return 'bg-danger-500'
    case 'user_updated': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
}

function getDateParams() {
  const now = new Date()
  let start = ''
  switch (filters.range) {
    case '24h': start = new Date(now - 24 * 60 * 60 * 1000).toISOString(); break
    case '7d': start = new Date(now - 7 * 24 * 60 * 60 * 1000).toISOString(); break
    case '30d': start = new Date(now - 30 * 24 * 60 * 60 * 1000).toISOString(); break
    case '90d': start = new Date(now - 90 * 24 * 60 * 60 * 1000).toISOString(); break
    default: start = ''
  }
  return start
}

async function loadData() {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.set('limit', filters.limit)
    params.set('offset', filters.offset)
    params.set('sort_by', filters.sort_by)
    params.set('sort_order', filters.sort_order)
    if (filters.search) params.set('search', filters.search)
    if (filters.event_type) params.set('event_type', filters.event_type)
    if (filters.success) params.set('success', filters.success)
    const startDate = getDateParams()
    if (startDate) params.set('start', startDate)

    // Build stats params (same filters but without pagination)
    const statsParams = new URLSearchParams()
    if (filters.search) statsParams.set('search', filters.search)
    if (filters.event_type) statsParams.set('event_type', filters.event_type)
    if (filters.success) statsParams.set('success', filters.success)
    if (startDate) statsParams.set('start', startDate)
    statsParams.set('hours', filters.range === 'all' ? '87600' : filters.range === '90d' ? '2160' : filters.range === '30d' ? '720' : filters.range === '7d' ? '168' : filters.range === '1h' ? '1' : '24')

    const [eventsData, statsData] = await Promise.all([
      apiRequest(`/api/v1/audit/log?${params}`),
      apiRequest(`/api/v1/audit/stats?${statsParams}`)
    ])

    events.value = eventsData.events || []
    total.value = eventsData.total || 0
    stats.value = statsData

    // Update event types from unfiltered stats (so dropdown always shows all types)
    if (statsData.by_event_type) {
      const types = Object.keys(statsData.by_event_type).sort()
      if (types.length > 0) eventTypes.value = types
    }
  } catch (e) {
    console.error('Failed to load audit log:', e)
  } finally {
    loading.value = false
  }
}

function exportCSV() {
  const token = localStorage.getItem('auth-token')
  const start = getDateParams()
  let url = '/api/v1/audit/export'
  if (start) url += '?start=' + start
  window.open(url, '_blank')
}

onMounted(loadData)
</script>
