<template>
  <div class="min-h-screen">
    <!-- Header Section -->
    <div class="pt-2">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="phead">
          <div>
            <span class="k">[ WEB ACCESS ]</span>
            <h1>Web Access</h1>
            <p class="sub">Browser-based access to internal resources without VPN client</p>
          </div>
          <button
            @click="openAddDialog"
            class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
          >
            <PlusIcon class="h-5 w-5 mr-2" />
            Add Resource
          </button>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Overview Cards -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Resources</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.total }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <ComputerDesktopIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">All configured resources</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently enabled</p>
          </div>
          <div class="h-1 bg-info-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy</p>
                <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ stats.healthy }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <HeartIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Passing health checks</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unhealthy</p>
                <p class="mt-3 text-4xl font-bold text-error-600 dark:text-error-400 tabular-nums leading-tight">{{ stats.unhealthy }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-error-100 dark:bg-error-900/30 rounded-lg">
                  <ExclamationTriangleIcon class="h-7 w-7 text-error-600 dark:text-error-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Failing health checks</p>
          </div>
          <div class="h-1 bg-error-500"></div>
        </div>
      </div>

      <!-- Filter Bar -->
      <div class="flex items-center space-x-4 mb-6">
        <div class="flex-1">
          <input
            v-model="searchQuery"
            type="text"
            placeholder="Search resources..."
            class="w-full max-w-md px-4 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500"
          />
        </div>
        <AppListbox
          v-model="statusFilter"
          :options="[
            { value: '', label: 'All Status' },
            { value: 'active', label: 'Active' },
            { value: 'inactive', label: 'Inactive' },
            { value: 'healthy', label: 'Healthy' },
            { value: 'unhealthy', label: 'Unhealthy' },
          ]"
          placeholder="All Status"
          button-class="min-w-[10rem]"
        />
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>

      <!-- Resources Table -->
      <div v-else-if="filteredResources.length > 0">
        <div class="card overflow-hidden">
          <!-- Table Card Header -->
          <div class="p-6 border-b border-border">
            <div class="flex items-center justify-between">
              <div>
                <h3 class="text-lg font-semibold text-text">Resources</h3>
                <p class="mt-1 text-sm text-text-secondary">{{ filteredResources.length }} resource(s)</p>
              </div>
              <div v-if="totalPages > 1" class="flex items-center space-x-1">
                <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage === 1"
                  class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
                  <ChevronLeftIcon class="h-5 w-5" />
                </button>
                <span class="text-sm text-text-secondary px-2">{{ currentPage }} / {{ totalPages }}</span>
                <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage === totalPages"
                  class="p-1 rounded text-text-secondary hover:text-text hover:bg-surface-tertiary disabled:opacity-30 disabled:cursor-not-allowed transition-colors">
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
                    <button @click="toggleSort('name')" class="group inline-flex">
                      Name
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortField === 'name' && !sortAsc" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortField === 'name' && sortAsc" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="toggleSort('subdomain')" class="group inline-flex">
                      URL
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortField === 'subdomain' && !sortAsc" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortField === 'subdomain' && sortAsc" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Target</th>
                  <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                    <button @click="toggleSort('created_at')" class="group inline-flex">
                      Created
                      <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                        <ChevronDownIcon v-if="sortField === 'created_at' && !sortAsc" class="h-5 w-5" />
                        <ChevronUpIcon v-else-if="sortField === 'created_at' && sortAsc" class="h-5 w-5" />
                        <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                      </span>
                    </button>
                  </th>
                  <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
                </tr>
              </thead>
              <tbody class="bg-surface divide-y divide-border">
                <tr v-for="resource in paginatedResources" :key="resource.id" class="hover:bg-surface-hover transition-colors">
                  <td class="px-6 py-4 whitespace-nowrap">
                    <div class="flex items-center">
                      <span class="relative flex-shrink-0 w-2.5 h-2.5">
                        <span
                          v-if="resource.health_status === 'healthy'"
                          class="animate-ping absolute inline-flex h-full w-full rounded-full bg-success-400 opacity-75"
                          style="animation-duration: 3s"
                        ></span>
                        <span :class="getHealthDotClass(resource.health_status)" class="relative inline-flex w-2.5 h-2.5 rounded-full"></span>
                      </span>
                      <div class="ml-3 cursor-pointer" @click="openEditDialog(resource)">
                        <div class="text-sm font-medium text-text hover:text-[var(--teal)] hover:text-[var(--teal)] transition-colors">{{ resource.name }}</div>
                        <div v-if="resource.description" class="text-xs text-text-secondary mt-0.5">{{ resource.description }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap">
                    <a
                      :href="`https://${resource.subdomain}.${resource.base_domain}`"
                      target="_blank"
                      class="text-sm text-primary-600 hover:text-[var(--teal)] dark:text-primary-400 font-medium"
                    >
                      {{ resource.subdomain }}.{{ resource.base_domain }}
                    </a>
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    {{ resource.target_protocol }}://{{ resource.target_host }}:{{ resource.target_port }}
                  </td>
                  <!-- Health column removed - dot is now in Name column -->
                  <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                    {{ formatDate(resource.created_at) }}
                  </td>
                  <td class="px-6 py-4 whitespace-nowrap text-right">
                    <div class="flex items-center justify-end space-x-1">
                      <AppTooltip text="Edit">
                      <button @click="openEditDialog(resource)" class="p-1.5 rounded-md text-primary-600 hover:text-[var(--teal)] hover:bg-[rgba(0,205,171,0.08)] dark:text-primary-400 hover:bg-[rgba(0,205,171,0.12)] transition-colors">
                        <PencilIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Open in browser">
                      <a :href="`https://${resource.subdomain}.${resource.base_domain}`" target="_blank" class="p-1.5 rounded-md text-text-secondary hover:text-text hover:bg-surface-tertiary transition-colors">
                        <ArrowTopRightOnSquareIcon class="h-4 w-4" />
                      </a>
                      </AppTooltip>
                      <AppTooltip text="Health check">
                      <button @click="handleHealthCheck(resource)" class="p-1.5 rounded-md text-text-secondary hover:text-text hover:bg-surface-tertiary transition-colors">
                        <HeartIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                      <AppTooltip text="Delete">
                      <button @click="confirmDelete(resource)" class="p-1.5 rounded-md text-error-600 hover:text-error-700 hover:bg-error-50 dark:text-error-400 dark:hover:bg-error-900/20 transition-colors">
                        <TrashIcon class="h-4 w-4" />
                      </button>
                      </AppTooltip>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="px-6 py-4 border-t border-border flex items-center justify-between">
            <p class="text-sm text-text-secondary">
              Showing {{ (currentPage - 1) * pageSize + 1 }} to {{ Math.min(currentPage * pageSize, filteredResources.length) }} of {{ filteredResources.length }} resource(s)
            </p>
            <div v-if="totalPages > 1" class="flex items-center space-x-2">
              <button @click="currentPage = Math.max(1, currentPage - 1)" :disabled="currentPage <= 1"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Previous</button>
              <button @click="currentPage = Math.min(totalPages, currentPage + 1)" :disabled="currentPage >= totalPages"
                class="px-3 py-1 text-sm font-medium rounded-md bg-surface border border-border text-text hover:bg-surface-tertiary disabled:opacity-50 disabled:cursor-not-allowed">Next</button>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="card p-12 text-center">
        <ComputerDesktopIcon class="mx-auto h-12 w-12 text-text-secondary" />
        <h3 class="mt-2 text-sm font-semibold text-text">No resources configured</h3>
        <p class="mt-1 text-sm text-text-secondary">Add a resource to enable browser-based access to internal services.</p>
        <button @click="openAddDialog" class="mt-4 inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors">
          <PlusIcon class="h-5 w-5 mr-2" />
          Add Resource
        </button>
      </div>
    </div>

    <!-- Add/Edit Resource Dialog (tabbed NPM-style editor) -->
    <WebAccessResourceDialog
      :show="showResourceDialog"
      :resource="editingResource"
      :domains="domains"
      :saving="saving"
      :health-checking="dialogHealthChecking"
      @close="showResourceDialog = false"
      @save="handleSaveFromDialog"
      @delete="confirmDeleteFromDialog"
      @health-check="handleHealthCheckInDialog"
    />

    <!-- Delete Confirmation -->
    <TransitionRoot :show="showDeleteConfirm" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirm = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-md transform overflow-hidden rounded-xl bg-surface p-6 shadow-xl transition-all">
                <DialogTitle class="text-lg font-semibold text-text mb-2">Delete Resource</DialogTitle>
                <p class="text-sm text-text-secondary">
                  Are you sure you want to delete <strong>{{ resourceToDelete?.name }}</strong>?
                  Browser access to this resource will be immediately disabled.
                </p>
                <div class="mt-6 flex justify-end space-x-3">
                  <button @click="showDeleteConfirm = false" class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text transition-colors">
                    Cancel
                  </button>
                  <button
                    @click="handleDeleteResource"
                    class="px-4 py-2 bg-error-600 hover:bg-error-700 text-white text-sm font-medium rounded-lg transition-colors"
                  >
                    Delete
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  ComputerDesktopIcon,
  PlusIcon,
  CheckCircleIcon,
  HeartIcon,
  ExclamationTriangleIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  ChevronUpDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  PencilIcon,
  ArrowTopRightOnSquareIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'
import {
  getResources, createResource, updateResource, deleteResource, getStats,
  getDomains, triggerHealthCheck, getHealthHistory as fetchHealthHistory
} from '@/services/webAccessApi'
import type { WebAccessResource, WebAccessDomain, WebAccessStats } from '@/services/webAccessApi'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import WebAccessResourceDialog from '@/components/web-access/WebAccessResourceDialog.vue'

// State
const resources = ref<WebAccessResource[]>([])
const domains = ref<WebAccessDomain[]>([])
const stats = ref<WebAccessStats>({ total: 0, active: 0, healthy: 0, unhealthy: 0 })
const loading = ref(true)
const saving = ref(false)
const searchQuery = ref('')
const statusFilter = ref('')
const sortField = ref('created_at')
const sortAsc = ref(false)
const currentPage = ref(1)
const pageSize = 20

// Dialogs
const showResourceDialog = ref(false)
const showDeleteConfirm = ref(false)
const dialogHealthChecking = ref(false)
const healthHistory = ref<any[]>([])
const editingResource = ref<WebAccessResource | null>(null)
const resourceToDelete = ref<WebAccessResource | null>(null)

// Computed

const filteredResources = computed(() => {
  let result = [...resources.value]

  // Search filter
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    result = result.filter(r =>
      r.name.toLowerCase().includes(q) ||
      r.subdomain.toLowerCase().includes(q) ||
      r.target_host.toLowerCase().includes(q)
    )
  }

  // Status filter
  if (statusFilter.value === 'active') result = result.filter(r => r.is_active)
  else if (statusFilter.value === 'inactive') result = result.filter(r => !r.is_active)
  else if (statusFilter.value === 'healthy') result = result.filter(r => r.health_status === 'healthy')
  else if (statusFilter.value === 'unhealthy') result = result.filter(r => r.health_status === 'unhealthy')

  // Sort
  result.sort((a, b) => {
    const aVal = (a as any)[sortField.value] || ''
    const bVal = (b as any)[sortField.value] || ''
    const cmp = aVal < bVal ? -1 : aVal > bVal ? 1 : 0
    return sortAsc.value ? cmp : -cmp
  })

  return result
})

const totalPages = computed(() => Math.ceil(filteredResources.value.length / pageSize) || 1)

const paginatedResources = computed(() => {
  const start = (currentPage.value - 1) * pageSize
  return filteredResources.value.slice(start, start + pageSize)
})

// Methods
const loadData = async () => {
  loading.value = true
  try {
    const [res, dom, st] = await Promise.all([
      getResources(),
      getDomains(),
      getStats()
    ])
    resources.value = res
    domains.value = dom
    stats.value = st
  } catch (error) {
    console.error('Failed to load web access data:', error)
  } finally {
    loading.value = false
  }
}

const openAddDialog = () => {
  editingResource.value = null
  healthHistory.value = []
  showResourceDialog.value = true
}

const openEditDialog = async (resource: WebAccessResource) => {
  editingResource.value = resource
  try {
    healthHistory.value = await fetchHealthHistory(resource.id, 20)
  } catch {
    healthHistory.value = []
  }
  showResourceDialog.value = true
}

// Receives the built payload from WebAccessResourceDialog
const handleSaveFromDialog = async (payload: Record<string, unknown>) => {
  saving.value = true
  try {
    if (editingResource.value) {
      await updateResource(editingResource.value.id, payload as any)
    } else {
      await createResource(payload as any)
    }
    showResourceDialog.value = false
    await loadData()
    window.dispatchEvent(new CustomEvent('web-access-changed'))
  } catch (error) {
    console.error('Failed to save resource:', error)
  } finally {
    saving.value = false
  }
}

const confirmDeleteFromDialog = () => {
  if (editingResource.value) {
    showResourceDialog.value = false
    confirmDelete(editingResource.value)
  }
}

const confirmDelete = (resource: WebAccessResource) => {
  resourceToDelete.value = resource
  showDeleteConfirm.value = true
}

const handleDeleteResource = async () => {
  if (!resourceToDelete.value) return
  try {
    await deleteResource(resourceToDelete.value.id)
    showDeleteConfirm.value = false
    resourceToDelete.value = null
    await loadData()
    window.dispatchEvent(new CustomEvent('web-access-changed'))
  } catch (error) {
    console.error('Failed to delete resource:', error)
  }
}

const handleHealthCheckInDialog = async () => {
  if (!editingResource.value) return
  dialogHealthChecking.value = true
  try {
    const status = await triggerHealthCheck(editingResource.value.id)
    editingResource.value.health_status = status
    const idx = resources.value.findIndex(r => r.id === editingResource.value!.id)
    if (idx !== -1) resources.value[idx].health_status = status
  } catch (error) {
    console.error('Failed to trigger health check:', error)
  } finally {
    dialogHealthChecking.value = false
  }
}

const handleHealthCheck = async (resource: WebAccessResource) => {
  try {
    const status = await triggerHealthCheck(resource.id)
    const idx = resources.value.findIndex(r => r.id === resource.id)
    if (idx !== -1) {
      resources.value[idx].health_status = status
    }
  } catch (error) {
    console.error('Failed to trigger health check:', error)
  }
}

const toggleSort = (field: string) => {
  if (sortField.value === field) {
    sortAsc.value = !sortAsc.value
  } else {
    sortField.value = field
    sortAsc.value = true
  }
  currentPage.value = 1
}

const getHealthDotClass = (status: string) => {
  switch (status) {
    case 'healthy': return 'bg-success-500'
    case 'unhealthy': return 'bg-error-500'
    default: return 'bg-text-tertiary'
  }
}

const healthBadgeClass = (status: string) => {
  switch (status) {
    case 'healthy': return 'bg-success-50 text-success-700 dark:bg-success-900/30 dark:text-success-400'
    case 'unhealthy': return 'bg-error-50 text-error-700 dark:bg-error-900/30 dark:text-error-400'
    default: return 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-secondary'
  }
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric', month: 'short', day: 'numeric'
  })
}

const formatDateTime = (dateStr: string) => {
  return new Date(dateStr).toLocaleString('de-DE', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit'
  })
}

// Debounced search reload
let searchTimeout: number | undefined
watch(searchQuery, () => {
  currentPage.value = 1
  clearTimeout(searchTimeout)
  searchTimeout = window.setTimeout(() => loadData(), 300)
})

watch(statusFilter, () => {
  currentPage.value = 1
  loadData()
})

onMounted(loadData)
</script>
