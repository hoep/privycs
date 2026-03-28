<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Connectivity Header with Tabs -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <GlobeAltIcon class="w-6 h-6 text-white" />
            </div>
            <div>
              <h1 class="text-2xl font-semibold text-text">Connectivity</h1>
              <p class="text-sm text-text-secondary">Manage networks, routing templates, and agent assignments</p>
            </div>
          </div>
        </div>

        <!-- Tabs -->
        <div class="mt-6">
          <nav class="flex space-x-8">
            <router-link
              to="/connectivity/networks"
              :class="[
                $route.path === '/connectivity/networks'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Networks</span>
            </router-link>
            <router-link
              to="/connectivity/network-groups"
              :class="[
                $route.path === '/connectivity/network-groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <Square3Stack3DIcon class="h-4 w-4" />
              <span>Network Groups</span>
            </router-link>
            <router-link
              to="/connectivity/templates"
              :class="[
                $route.path === '/connectivity/templates'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <MapIcon class="h-4 w-4" />
              <span>Route Templates</span>
            </router-link>
            <router-link
              to="/connectivity/groups"
              :class="[
                $route.path === '/connectivity/groups'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ServerIcon class="h-4 w-4" />
              <span>Agent Groups</span>
            </router-link>
            <router-link
              to="/connectivity/assignments"
              :class="[
                $route.path === '/connectivity/assignments'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <ArrowsRightLeftIcon class="h-4 w-4" />
              <span>Assignments</span>
            </router-link>
            <router-link
              to="/connectivity/domain-routing"
              :class="[
                $route.path === '/connectivity/domain-routing'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <GlobeAltIcon class="h-4 w-4" />
              <span>Domain Routing</span>
            </router-link>
            <router-link
              to="/connectivity/services"
              :class="[
                $route.path === '/connectivity/services'
                  ? 'text-primary-600 dark:text-primary-400 font-semibold bg-primary-50 dark:bg-primary-900/20'
                  : 'text-text-secondary hover:text-text',
                'flex items-center space-x-2 whitespace-nowrap py-2 px-3 rounded-lg font-medium text-sm transition-colors'
              ]"
            >
              <CircleStackIcon class="h-4 w-4" />
              <span>Services</span>
            </router-link>
          </nav>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Services</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ dashboardStats.total_services }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <CircleStackIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">{{ dashboardStats.network_count }} networks</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy</p>
                <p class="mt-3 text-4xl font-bold text-success-600 tabular-nums leading-tight">{{ dashboardStats.healthy_count }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All checks passing</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unhealthy</p>
                <p class="mt-3 text-4xl font-bold text-error-600 tabular-nums leading-tight">{{ dashboardStats.unhealthy_count }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <ExclamationCircleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Health checks failing</p>
          </div>
          <div class="h-1 bg-error-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unknown</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ dashboardStats.unknown_count + dashboardStats.degraded_count }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-surface-tertiary rounded-lg">
                  <QuestionMarkCircleIcon class="h-7 w-7 text-text-tertiary" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">No check configured or degraded</p>
          </div>
          <div class="h-1 bg-surface-tertiary"></div>
        </div>
      </div>

      <!-- Filters & Table -->
      <div class="bg-surface rounded-xl shadow-sm border border-border">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between flex-wrap gap-4">
            <div class="flex items-center space-x-4">
              <!-- Network Filter Dropdown -->
              <Menu as="div" class="relative inline-block">
                <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  {{ filterNetwork ? networkLabel(filterNetwork) : 'All Networks' }}
                  <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                    <div class="py-1">
                      <MenuItem v-slot="{ active }">
                        <button
                          @click="filterNetwork = ''"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                        >
                          All Networks
                        </button>
                      </MenuItem>
                      <MenuItem v-for="net in networks" :key="net.id" v-slot="{ active }">
                        <button
                          @click="filterNetwork = net.id"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                        >
                          {{ net.name }}
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>

              <!-- Status Filter Dropdown -->
              <Menu as="div" class="relative inline-block">
                <MenuButton class="inline-flex w-full justify-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary">
                  {{ filterStatus ? statusLabel(filterStatus) : 'All Status' }}
                  <ChevronDownIcon class="-mr-1 size-5 text-text-tertiary" />
                </MenuButton>
                <transition
                  enter-active-class="transition ease-out duration-100"
                  enter-from-class="transform opacity-0 scale-95"
                  enter-to-class="transform opacity-100 scale-100"
                  leave-active-class="transition ease-in duration-75"
                  leave-from-class="transform opacity-100 scale-100"
                  leave-to-class="transform opacity-0 scale-95"
                >
                  <MenuItems class="absolute left-0 z-10 mt-2 w-56 origin-top-left divide-y divide-border rounded-md bg-surface border border-border shadow-lg focus:outline-none">
                    <div class="py-1">
                      <MenuItem v-slot="{ active }">
                        <button
                          @click="filterStatus = ''"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                        >
                          All Status
                        </button>
                      </MenuItem>
                      <MenuItem v-for="st in statusOptions" :key="st.value" v-slot="{ active }">
                        <button
                          @click="filterStatus = st.value"
                          :class="[active ? 'bg-surface-tertiary text-text' : 'text-text', 'flex items-center px-4 py-2 text-sm w-full text-left']"
                        >
                          {{ st.label }}
                        </button>
                      </MenuItem>
                    </div>
                  </MenuItems>
                </transition>
              </Menu>

              <!-- Search -->
              <div class="relative">
                <input
                  type="text"
                  v-model="searchQuery"
                  placeholder="Search services..."
                  class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
                />
                <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
                  <MagnifyingGlassIcon class="h-5 w-5 text-text-secondary" />
                </div>
              </div>
            </div>
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Add Service
            </button>
          </div>
        </div>

        <!-- Service Table -->
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-border">
            <thead class="bg-surface-secondary">
              <tr>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortByColumn('service_name')" class="group inline-flex">
                    Service
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'service_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'service_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortByColumn('network_name')" class="group inline-flex">
                    Network
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'network_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'network_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortByColumn('protocol')" class="group inline-flex">
                    Protocol
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'protocol' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'protocol' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortByColumn('port')" class="group inline-flex">
                    Port
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'port' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'port' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
                <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                  <button @click="sortByColumn('dns_name')" class="group inline-flex">
                    DNS Name
                    <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                      <ChevronDownIcon v-if="sortColumn === 'dns_name' && sortOrder === 'desc'" class="h-5 w-5" />
                      <ChevronUpIcon v-else-if="sortColumn === 'dns_name' && sortOrder === 'asc'" class="h-5 w-5" />
                      <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                    </span>
                  </button>
                </th>
              </tr>
            </thead>
            <tbody class="bg-surface divide-y divide-border">
              <tr v-if="loading" class="text-center">
                <td colspan="5" class="px-6 py-8 text-text-secondary">Loading services...</td>
              </tr>
              <tr v-else-if="paginatedServices.length === 0" class="text-center">
                <td colspan="5" class="px-6 py-8 text-text-secondary">No services found. Add one to get started.</td>
              </tr>
              <tr
                v-for="svc in paginatedServices"
                :key="svc.id"
                @click="openDetail(svc)"
                class="hover:bg-surface-hover transition-colors cursor-pointer"
              >
                <td class="px-6 py-4 whitespace-nowrap">
                  <div class="flex items-center">
                    <span class="relative flex-shrink-0 w-2.5 h-2.5">
                      <span
                        v-if="svc.health_status === 'healthy'"
                        class="animate-ping absolute inline-flex h-full w-full rounded-full bg-success-400 opacity-75"
                        style="animation-duration: 3s"
                      ></span>
                      <span :class="getHealthDotClass(svc.health_status)" class="relative inline-flex w-2.5 h-2.5 rounded-full"></span>
                    </span>
                    <div class="ml-3">
                      <div class="text-sm font-medium text-text">{{ svc.service_name }}</div>
                      <div class="text-text-secondary text-xs">{{ svc.description || svc.internal_ip }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">{{ svc.network_name || '--' }}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary uppercase">{{ svc.protocol }}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono">{{ svc.port }}</td>
                <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary font-mono truncate max-w-[250px]">{{ svc.dns_name }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="px-6 py-4 bg-surface-secondary border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              {{ sortedServices.length }} item(s)
            </span>
          </div>
        </div>

        <!-- Pagination -->
        <div v-if="totalPages > 1" class="px-6 py-3 border-t border-border flex items-center justify-between">
          <p class="text-sm text-text-secondary">
            Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, sortedServices.length) }} of {{ sortedServices.length }} services
          </p>
          <div class="flex items-center space-x-2">
            <button
              @click="currentPage = currentPage - 1"
              :disabled="currentPage === 1"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-border text-text-secondary hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              Previous
            </button>
            <span class="text-sm text-text-secondary">Page {{ currentPage }} of {{ totalPages }}</span>
            <button
              @click="currentPage = currentPage + 1"
              :disabled="currentPage === totalPages"
              class="px-3 py-1.5 text-sm font-medium rounded-md border border-border text-text-secondary hover:bg-surface-secondary disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              Next
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <CreateServiceModal
      :open="showCreateModal"
      @close="showCreateModal = false"
      @created="onServiceCreated"
    />
    <ServiceDetailModal
      :open="showDetailModal"
      :service="selectedService"
      @close="showDetailModal = false"
      @deleted="onServiceDeleted"
      @updated="onServiceUpdated"
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  GlobeAltIcon,
  Square3Stack3DIcon,
  MapIcon,
  ServerIcon,
  ArrowsRightLeftIcon,
  CircleStackIcon,
  CheckCircleIcon,
  ExclamationCircleIcon,
  QuestionMarkCircleIcon,
  PlusIcon,
  MagnifyingGlassIcon,
  ChevronUpIcon,
  ChevronDownIcon,
  ChevronUpDownIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket.js'
import CreateServiceModal from '@/components/services/CreateServiceModal.vue'
import ServiceDetailModal from '@/components/services/ServiceDetailModal.vue'

const loading = ref(true)
const services = ref([])
const networks = ref([])
const dashboardStats = reactive({
  total_services: 0,
  healthy_count: 0,
  unhealthy_count: 0,
  degraded_count: 0,
  unknown_count: 0,
  network_count: 0
})

const filterNetwork = ref('')
const filterStatus = ref('')
const searchQuery = ref('')
const showCreateModal = ref(false)
const showDetailModal = ref(false)
const selectedService = ref(null)

// Sorting
const sortColumn = ref(null)
const sortOrder = ref(null)

const sortByColumn = (column) => {
  if (sortColumn.value === column) {
    if (sortOrder.value === 'asc') sortOrder.value = 'desc'
    else { sortColumn.value = null; sortOrder.value = null }
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

const statusOptions = [
  { value: 'healthy', label: 'Healthy' },
  { value: 'unhealthy', label: 'Unhealthy' },
  { value: 'degraded', label: 'Degraded' },
  { value: 'unknown', label: 'Unknown' }
]

const networkLabel = (id) => {
  const net = networks.value.find(n => n.id === id)
  return net ? net.name : 'Unknown'
}

const statusLabel = (value) => {
  const st = statusOptions.find(s => s.value === value)
  return st ? st.label : value
}

const filteredServices = computed(() => {
  let result = services.value
  if (filterNetwork.value) {
    result = result.filter(s => s.network_id === filterNetwork.value)
  }
  if (filterStatus.value) {
    result = result.filter(s => s.health_status === filterStatus.value)
  }
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(s =>
      s.service_name.toLowerCase().includes(q) ||
      (s.dns_name && s.dns_name.toLowerCase().includes(q)) ||
      (s.description && s.description.toLowerCase().includes(q))
    )
  }
  return result
})

const sortedServices = computed(() => {
  if (!sortColumn.value || !sortOrder.value) return filteredServices.value
  const col = sortColumn.value
  const order = sortOrder.value === 'asc' ? 1 : -1
  return [...filteredServices.value].sort((a, b) => {
    if (col === 'port') {
      return (a.port - b.port) * order
    }
    const aVal = (a[col] || '').toString().toLowerCase()
    const bVal = (b[col] || '').toString().toLowerCase()
    return aVal.localeCompare(bVal) * order
  })
})

// Pagination
const currentPage = ref(1)
const pageSize = 20
const totalPages = computed(() => Math.ceil(sortedServices.value.length / pageSize))
const paginatedServices = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return sortedServices.value.slice(start, start + pageSize)
})

const loadServices = async () => {
  try {
    loading.value = true
    const [servicesResp, statsResp, networksResp] = await Promise.all([
      apiRequest('/api/v1/services'),
      apiRequest('/api/v1/services/dashboard'),
      apiRequest('/api/v1/networks').catch(() => ({ networks: [] }))
    ])

    services.value = servicesResp.services || []
    networks.value = networksResp.networks || networksResp || []

    if (statsResp) {
      dashboardStats.total_services = statsResp.total_services || 0
      dashboardStats.healthy_count = statsResp.healthy_count || 0
      dashboardStats.unhealthy_count = statsResp.unhealthy_count || 0
      dashboardStats.degraded_count = statsResp.degraded_count || 0
      dashboardStats.unknown_count = statsResp.unknown_count || 0
      dashboardStats.network_count = statsResp.network_count || 0
    }
  } catch (err) {
    console.error('Failed to load services:', err)
  } finally {
    loading.value = false
  }
}

const openDetail = async (svc) => {
  try {
    const detail = await apiRequest(`/api/v1/services/${svc.id}`)
    selectedService.value = detail
    showDetailModal.value = true
  } catch (err) {
    console.error('Failed to load service detail:', err)
  }
}

const onServiceCreated = () => {
  loadServices()
}

const onServiceDeleted = () => {
  showDetailModal.value = false
  loadServices()
}

const onServiceUpdated = () => {
  showDetailModal.value = false
  loadServices()
}

const getHealthDotClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    case 'degraded': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
}

// WebSocket real-time health updates
const { connect, on } = useWebSocket()
let unsubscribe = null

const handleHealthUpdate = (data) => {
  if (!data || !data.results) return
  let statsChanged = false

  for (const result of data.results) {
    const svc = services.value.find(s => s.id === result.service_id)
    if (svc) {
      const oldStatus = svc.health_status
      // Determine effective status (matches backend logic)
      if (result.status === 'healthy') {
        svc.health_status = 'healthy'
        svc.health_consecutive_failures = 0
      } else {
        const failures = (svc.health_consecutive_failures || 0) + 1
        svc.health_consecutive_failures = failures
        svc.health_status = failures >= 3 ? 'unhealthy' : 'degraded'
      }
      svc.health_last_checked_at = result.checked_at
      svc.health_last_error = result.error || ''

      if (oldStatus !== svc.health_status) {
        statsChanged = true
      }
    }
  }

  // Recalculate dashboard stats from current service data
  if (statsChanged) {
    let healthy = 0, unhealthy = 0, degraded = 0, unknown = 0
    for (const s of services.value) {
      switch (s.health_status) {
        case 'healthy': healthy++; break
        case 'unhealthy': unhealthy++; break
        case 'degraded': degraded++; break
        default: unknown++; break
      }
    }
    dashboardStats.healthy_count = healthy
    dashboardStats.unhealthy_count = unhealthy
    dashboardStats.degraded_count = degraded
    dashboardStats.unknown_count = unknown
  }
}

onMounted(() => {
  loadServices()
  connect()
  unsubscribe = on('service_health_update', handleHealthUpdate)
})

onUnmounted(() => {
  if (unsubscribe) unsubscribe()
})
</script>
