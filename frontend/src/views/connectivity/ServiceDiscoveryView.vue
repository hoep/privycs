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
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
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

        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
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

        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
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

        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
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
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between flex-wrap gap-4">
            <div class="flex items-center space-x-4">
              <select
                v-model="filterNetwork"
                class="px-3 py-2 bg-surface border border-border rounded-lg text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="">All Networks</option>
                <option v-for="net in networks" :key="net.id" :value="net.id">{{ net.name }}</option>
              </select>
              <select
                v-model="filterStatus"
                class="px-3 py-2 bg-surface border border-border rounded-lg text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option value="">All Status</option>
                <option value="healthy">Healthy</option>
                <option value="unhealthy">Unhealthy</option>
                <option value="degraded">Degraded</option>
                <option value="unknown">Unknown</option>
              </select>
              <input
                v-model="searchQuery"
                type="text"
                placeholder="Search services..."
                class="px-3 py-2 bg-surface border border-border rounded-lg text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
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
          <table class="w-full">
            <thead>
              <tr class="border-b border-border">
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider w-8">St</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Service</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Network</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Proto</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Port</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">DNS Name</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-if="loading" class="text-center">
                <td colspan="6" class="px-6 py-8 text-text-secondary">Loading services...</td>
              </tr>
              <tr v-else-if="filteredServices.length === 0" class="text-center">
                <td colspan="6" class="px-6 py-8 text-text-secondary">No services found. Add one to get started.</td>
              </tr>
              <tr
                v-for="svc in filteredServices"
                :key="svc.id"
                @click="openDetail(svc)"
                class="hover:bg-surface-secondary transition-colors cursor-pointer"
              >
                <td class="px-6 py-4">
                  <span :class="getHealthDotClass(svc.health_status)" class="inline-block w-2.5 h-2.5 rounded-full"></span>
                </td>
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text">{{ svc.service_name }}</div>
                  <div v-if="svc.health_last_error && svc.health_status !== 'healthy'" class="text-xs text-text-tertiary mt-0.5 truncate max-w-[200px]">
                    {{ svc.health_last_error }}
                  </div>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary">{{ svc.network_name || '--' }}</td>
                <td class="px-6 py-4 text-sm text-text-secondary uppercase">{{ svc.protocol }}</td>
                <td class="px-6 py-4 text-sm text-text-secondary font-mono">{{ svc.port }}</td>
                <td class="px-6 py-4 text-sm text-text-secondary font-mono truncate max-w-[250px]">{{ svc.dns_name }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Footer -->
        <div v-if="filteredServices.length > 0" class="px-6 py-3 border-t border-border text-xs text-text-secondary">
          Showing {{ filteredServices.length }} of {{ services.length }} services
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
    />
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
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
  PlusIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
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

const getHealthDotClass = (status) => {
  switch (status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    case 'degraded': return 'bg-warning-500'
    default: return 'bg-text-tertiary'
  }
}

onMounted(loadServices)
</script>
