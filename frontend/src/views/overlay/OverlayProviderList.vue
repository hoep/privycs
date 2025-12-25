<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Modern Clean Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-secondary-600 rounded-lg flex items-center justify-center">
                <GlobeAltIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-gray-900 dark:text-white">
                  Overlay Providers
                </h1>
                <p class="text-sm text-gray-600 dark:text-gray-400">
                  Manage multi-hop VPN providers for overlay routing
                </p>
              </div>
            </div>
          </div>
          <div class="flex items-center space-x-3">
            <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
              <div class="w-2 h-2 bg-success-500 rounded-full animate-pulse"></div>
              <span>Live</span>
            </div>
            <button
              @click="showImportModal = true"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowUpTrayIcon class="-ml-0.5 h-5 w-5" />
              Import Provider
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <!-- Total Providers -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Total Providers</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <GlobeAltIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">All imported providers</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
        </div>

        <!-- Active Providers -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Active</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Currently active</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
        </div>

        <!-- Healthy Providers -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Healthy</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.healthy }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <HeartIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Passing health checks</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
        </div>

        <!-- Countries -->
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase">Countries</p>
                <p class="mt-3 text-4xl font-bold text-gray-900 dark:text-white">{{ stats.countries }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                  <MapIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">Unique countries</p>
          </div>
          <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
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
              placeholder="Search providers..."
              class="block w-full rounded-md border-0 py-1.5 pl-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-800 dark:text-white dark:ring-gray-600"
            />
            <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
              <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
            </div>
          </div>

          <!-- Country Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.country !== 'all' ? filters.country : 'All Countries' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.country = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <MapIcon class="mr-3 h-5 w-5 text-gray-400" />
                      All Countries
                    </button>
                  </MenuItem>
                  <MenuItem v-for="country in availableCountries" :key="country" v-slot="{ active }">
                    <button @click="filters.country = country" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <span class="mr-3 text-lg">{{ getCountryFlag(country) }}</span>
                      {{ country }}
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>

          <!-- Status Filter -->
          <Menu as="div" class="relative inline-block">
            <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700">
              {{ filters.status !== 'all' ? filters.status.charAt(0).toUpperCase() + filters.status.slice(1) : 'All Status' }}
              <ChevronDownIcon class="-mr-1 h-5 w-5 text-gray-500" />
            </MenuButton>
            <transition enter-active-class="transition ease-out duration-100" enter-from-class="transform opacity-0 scale-95" enter-to-class="transform scale-100" leave-active-class="transition ease-in duration-75" leave-from-class="transform scale-100" leave-to-class="transform opacity-0 scale-95">
              <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right divide-y divide-gray-200 dark:divide-gray-700 rounded-md bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700">
                <div class="py-1">
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'all'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <CheckCircleIcon class="mr-3 h-5 w-5 text-gray-400" />
                      All Status
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'active'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <CheckCircleIcon class="mr-3 h-5 w-5 text-success-500" />
                      Active
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'inactive'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <XCircleIcon class="mr-3 h-5 w-5 text-gray-500" />
                      Inactive
                    </button>
                  </MenuItem>
                  <MenuItem v-slot="{ active }">
                    <button @click="filters.status = 'error'" :class="[active ? 'bg-gray-100 dark:bg-gray-700' : '', 'flex items-center px-4 py-2 text-sm w-full text-left text-gray-700 dark:text-gray-300']">
                      <ExclamationCircleIcon class="mr-3 h-5 w-5 text-error-500" />
                      Error
                    </button>
                  </MenuItem>
                </div>
              </MenuItems>
            </transition>
          </Menu>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-gray-200 dark:ring-gray-700 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-white dark:bg-gray-800">
            <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
            <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading providers...</p>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="mt-8 pb-12">
        <div class="shadow ring-1 ring-gray-200 dark:ring-gray-700 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-white dark:bg-gray-800">
            <p class="text-sm text-error-600 dark:text-error-400">{{ error }}</p>
            <button
              @click="loadProviders"
              class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
            >
              <ArrowPathIcon class="h-4 w-4" />
              Retry
            </button>
          </div>
        </div>
      </div>

      <!-- Table View -->
      <div v-else-if="filteredProviders.length > 0" class="mt-8 pb-12">
        <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700">
          <div class="p-6 border-b border-gray-200 dark:border-gray-700">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-gray-900 dark:text-white">Providers</h3>
                <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ filteredProviders.length }} provider(s) total</p>
              </div>
            </div>
          </div>
          <div class="overflow-x-auto">
            <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
              <thead class="bg-gray-50 dark:bg-gray-900/50">
                <tr>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Provider
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Country
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Endpoint
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Latency
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Health
                  </th>
                  <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Status
                  </th>
                  <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase">
                    Actions
                  </th>
                </tr>
              </thead>
              <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
                <tr
                  v-for="provider in filteredProviders"
                  :key="provider.id"
                  class="hover:bg-gray-50 dark:hover:bg-gray-700/50"
                >
                  <td class="whitespace-nowrap py-4 pl-6 pr-3 text-sm">
                    <div class="flex items-center gap-2">
                      <GlobeAltIcon class="h-5 w-5 text-secondary-600 dark:text-secondary-400" />
                      <span class="font-medium text-gray-900 dark:text-white">{{ provider.peer_name || provider.endpoint || 'Provider ' + provider.id }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-700 dark:text-gray-300">
                    <div class="flex items-center gap-2">
                      <span class="text-lg">{{ getCountryFlag(provider.country_code) }}</span>
                      <span>{{ provider.country_code }}</span>
                    </div>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-700 dark:text-gray-300">
                    {{ provider.endpoint }}
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm text-gray-700 dark:text-gray-300">
                    <span v-if="provider.latency_ms" class="inline-flex items-center gap-x-1.5">
                      <span :class="getLatencyColor(provider.latency_ms)">{{ provider.latency_ms }}ms</span>
                    </span>
                    <span v-else class="text-gray-400">N/A</span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span v-if="provider.last_health_check" class="inline-flex items-center gap-x-1.5">
                      <div class="flex-none rounded-full p-1" :class="getHealthColor(provider.health_status)">
                        <div class="h-1.5 w-1.5 rounded-full bg-current"></div>
                      </div>
                      <span class="text-xs text-gray-500 dark:text-gray-400">
                        {{ formatTimestamp(provider.last_health_check) }}
                      </span>
                    </span>
                    <span v-else class="text-gray-400">Never</span>
                  </td>
                  <td class="whitespace-nowrap px-3 py-4 text-sm">
                    <span class="inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset" :class="getStatusBadgeClass(provider.status)">
                      {{ provider.status }}
                    </span>
                  </td>
                  <td class="whitespace-nowrap py-4 pl-3 pr-6 text-right text-sm">
                    <div class="flex items-center justify-end gap-2">
                      <button
                        @click="openLinkModal(provider)"
                        class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-2 py-1 text-xs font-semibold text-white hover:bg-primary-500 dark:bg-primary-500 dark:hover:bg-primary-600"
                        title="Link to Interface"
                      >
                        <LinkIcon class="h-3 w-3" />
                        Link
                      </button>
                      <button
                        @click="activateProvider(provider)"
                        :disabled="provider.status === 'active'"
                        class="inline-flex items-center gap-x-1.5 rounded-md bg-success-600 px-2 py-1 text-xs font-semibold text-white hover:bg-success-500 disabled:opacity-50 disabled:cursor-not-allowed"
                        title="Activate Provider"
                      >
                        <PlayIcon class="h-3 w-3" />
                      </button>
                      <button
                        @click="healthCheckProvider(provider)"
                        class="inline-flex items-center gap-x-1.5 rounded-md bg-info-600 px-2 py-1 text-xs font-semibold text-white hover:bg-info-500"
                        title="Health Check"
                      >
                        <HeartIcon class="h-3 w-3" />
                      </button>
                      <button
                        @click="confirmDelete(provider)"
                        class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-2 py-1 text-xs font-semibold text-white hover:bg-error-500"
                        title="Delete Provider"
                      >
                        <TrashIcon class="h-3 w-3" />
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="mt-8 pb-12">
        <div class="shadow ring-1 ring-gray-200 dark:ring-gray-700 rounded-lg overflow-hidden">
          <div class="px-4 py-12 text-center bg-white dark:bg-gray-800">
            <GlobeAltIcon class="mx-auto h-12 w-12 text-gray-400" />
            <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No providers</h3>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Get started by importing a VPN provider configuration.</p>
            <div class="mt-6">
              <button
                @click="showImportModal = true"
                class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
              >
                <ArrowUpTrayIcon class="h-4 w-4" />
                Import Provider
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Import Provider Modal -->
    <ImportProviderModal
      :show="showImportModal"
      @close="showImportModal = false"
      @imported="handleProviderImported"
    />

    <!-- Link Provider to Interface Modal -->
    <LinkProviderModal
      v-if="showLinkModal && selectedProvider"
      :show="showLinkModal"
      :provider="selectedProvider"
      @close="showLinkModal = false"
      @linked="handleProviderLinked"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  GlobeAltIcon,
  CheckCircleIcon,
  HeartIcon,
  MapIcon,
  MagnifyingGlassIcon,
  ChevronDownIcon,
  XCircleIcon,
  ExclamationCircleIcon,
  ArrowPathIcon,
  ArrowUpTrayIcon,
  PlayIcon,
  TrashIcon,
  LinkIcon
} from '@heroicons/vue/24/outline'
import overlayApi from '@/services/overlayApi'
import ImportProviderModal from '@/components/overlay/ImportProviderModal.vue'
import LinkProviderModal from '@/components/overlay/LinkProviderModal.vue'

const providers = ref([])
const loading = ref(false)
const error = ref(null)
const showImportModal = ref(false)
const showLinkModal = ref(false)
const selectedProvider = ref(null)

const filters = ref({
  search: '',
  country: 'all',
  status: 'all'
})

const stats = computed(() => ({
  total: providers.value.length,
  active: providers.value.filter(p => p.is_connected === true).length,
  healthy: providers.value.filter(p => p.health_status === 'healthy').length,
  countries: new Set(providers.value.filter(p => p.country_code).map(p => p.country_code)).size
}))

const availableCountries = computed(() => {
  return [...new Set(providers.value.map(p => p.country_code))].sort()
})

const filteredProviders = computed(() => {
  return providers.value.filter(provider => {
    const searchTerm = filters.value.search?.toLowerCase() || ''
    const matchesSearch = !searchTerm ||
      (provider.peer_name || '').toLowerCase().includes(searchTerm) ||
      (provider.endpoint || '').toLowerCase().includes(searchTerm) ||
      (provider.country_code || '').toLowerCase().includes(searchTerm)

    const matchesCountry = filters.value.country === 'all' ||
      provider.country_code === filters.value.country

    // Status filter: 'all', 'connected', 'disconnected'
    const matchesStatus = filters.value.status === 'all' ||
      (filters.value.status === 'connected' && provider.is_connected === true) ||
      (filters.value.status === 'disconnected' && provider.is_connected === false)

    return matchesSearch && matchesCountry && matchesStatus
  })
})

const loadProviders = async () => {
  loading.value = true
  error.value = null
  try {
    const response = await overlayApi.getProviders()
    providers.value = response.providers || []
  } catch (err) {
    error.value = err.message || 'Failed to load providers'
  } finally {
    loading.value = false
  }
}

const activateProvider = async (provider) => {
  try {
    await overlayApi.activateProvider(provider.id)
    await loadProviders()
  } catch (err) {
    error.value = err.message || 'Failed to activate provider'
  }
}

const healthCheckProvider = async (provider) => {
  try {
    await overlayApi.healthCheckProvider(provider.id)
    await loadProviders()
  } catch (err) {
    error.value = err.message || 'Failed to perform health check'
  }
}

const confirmDelete = async (provider) => {
  const displayName = provider.peer_name || provider.endpoint || `Provider ${provider.id}`
  if (!confirm(`Are you sure you want to delete provider "${displayName}"?`)) {
    return
  }

  try {
    await overlayApi.deleteProvider(provider.id)
    await loadProviders()
  } catch (err) {
    error.value = err.message || 'Failed to delete provider'
  }
}

const handleProviderImported = () => {
  showImportModal.value = false
  loadProviders()
}

const openLinkModal = (provider) => {
  selectedProvider.value = provider
  showLinkModal.value = true
}

const handleProviderLinked = () => {
  showLinkModal.value = false
  selectedProvider.value = null
  loadProviders()
}

const getCountryFlag = (countryCode) => {
  if (!countryCode || countryCode.length !== 2) return '🌐'
  const codePoints = countryCode
    .toUpperCase()
    .split('')
    .map(char => 127397 + char.charCodeAt(0))
  return String.fromCodePoint(...codePoints)
}

const getLatencyColor = (latency) => {
  if (latency < 50) return 'text-success-600 dark:text-success-400'
  if (latency < 100) return 'text-warning-600 dark:text-warning-400'
  return 'text-error-600 dark:text-error-400'
}

const getHealthColor = (healthStatus) => {
  if (healthStatus === 'healthy') return 'text-success-400 bg-success-400/10'
  if (healthStatus === 'degraded') return 'text-warning-400 bg-warning-400/10'
  return 'text-error-400 bg-error-400/10'
}

const getStatusBadgeClass = (status) => {
  const classes = {
    active: 'text-success-700 bg-success-50 ring-success-600/20 dark:text-success-400 dark:bg-success-400/10',
    inactive: 'text-gray-700 bg-gray-50 ring-gray-600/20 dark:text-gray-400 dark:bg-gray-400/10',
    error: 'text-error-700 bg-error-50 ring-error-600/20 dark:text-error-400 dark:bg-error-400/10'
  }
  return classes[status] || classes.inactive
}

const formatTimestamp = (timestamp) => {
  const date = new Date(timestamp)
  const now = new Date()
  const diff = Math.floor((now - date) / 1000)

  if (diff < 60) return `${diff}s ago`
  if (diff < 3600) return `${Math.floor(diff / 60)}m ago`
  if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`
  return `${Math.floor(diff / 86400)}d ago`
}

onMounted(() => {
  loadProviders()
})
</script>
