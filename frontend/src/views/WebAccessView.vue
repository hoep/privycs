<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header Section -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-3">
              <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
                <ComputerDesktopIcon class="w-6 h-6 text-white" />
              </div>
              <div>
                <h1 class="text-2xl font-semibold text-text">Web Access</h1>
                <p class="text-sm text-text-secondary">Browser-based access to internal resources without VPN client</p>
              </div>
            </div>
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
                <div class="p-2.5 bg-blue-100 dark:bg-blue-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-blue-600 dark:text-blue-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Currently enabled</p>
          </div>
          <div class="h-1 bg-blue-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Healthy</p>
                <p class="mt-3 text-4xl font-bold text-green-600 dark:text-green-400 tabular-nums leading-tight">{{ stats.healthy }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-green-100 dark:bg-green-900/30 rounded-lg">
                  <HeartIcon class="h-7 w-7 text-green-600 dark:text-green-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Passing health checks</p>
          </div>
          <div class="h-1 bg-green-500"></div>
        </div>

        <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
          <div class="p-6 h-[150px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Unhealthy</p>
                <p class="mt-3 text-4xl font-bold text-red-600 dark:text-red-400 tabular-nums leading-tight">{{ stats.unhealthy }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-red-100 dark:bg-red-900/30 rounded-lg">
                  <ExclamationTriangleIcon class="h-7 w-7 text-red-600 dark:text-red-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Failing health checks</p>
          </div>
          <div class="h-1 bg-red-500"></div>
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
        <select
          v-model="statusFilter"
          class="px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500"
        >
          <option value="">All Status</option>
          <option value="active">Active</option>
          <option value="inactive">Inactive</option>
          <option value="healthy">Healthy</option>
          <option value="unhealthy">Unhealthy</option>
        </select>
      </div>

      <!-- Loading State -->
      <div v-if="loading" class="flex justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>

      <!-- Resources Table -->
      <div v-else-if="filteredResources.length > 0" class="card overflow-hidden">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th @click="toggleSort('name')" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text">
                Name
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">URL</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Target</th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">Health</th>
              <th @click="toggleSort('created_at')" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider cursor-pointer hover:text-text">
                Created
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-border">
            <tr v-for="resource in filteredResources" :key="resource.id" class="hover:bg-surface-hover transition-colors">
              <td class="px-6 py-4">
                <div>
                  <div class="text-sm font-medium text-text">{{ resource.name }}</div>
                  <div v-if="resource.description" class="text-xs text-text-secondary mt-0.5">{{ resource.description }}</div>
                </div>
              </td>
              <td class="px-6 py-4">
                <a
                  :href="`https://${resource.subdomain}.${resource.base_domain}`"
                  target="_blank"
                  class="text-sm text-primary-600 hover:text-primary-700 dark:text-primary-400 font-medium"
                >
                  {{ resource.subdomain }}.{{ resource.base_domain }}
                </a>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary">
                {{ resource.target_protocol }}://{{ resource.target_host }}:{{ resource.target_port }}
              </td>
              <td class="px-6 py-4">
                <span :class="healthBadgeClass(resource.health_status)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ resource.health_status }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-text-secondary">
                {{ formatDate(resource.created_at) }}
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end space-x-2">
                  <button @click="openEditDialog(resource)" class="text-sm text-primary-600 hover:text-primary-700 dark:text-primary-400 font-medium">
                    Edit
                  </button>
                  <a
                    :href="`https://${resource.subdomain}.${resource.base_domain}`"
                    target="_blank"
                    class="text-sm text-text-secondary hover:text-text font-medium"
                  >
                    Open
                  </a>
                  <button @click="handleHealthCheck(resource)" class="text-sm text-text-secondary hover:text-text font-medium">
                    Check
                  </button>
                  <button @click="confirmDelete(resource)" class="text-sm text-red-600 hover:text-red-700 dark:text-red-400 font-medium">
                    Delete
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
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

    <!-- Add/Edit Resource Dialog -->
    <TransitionRoot :show="showResourceDialog" as="template">
      <Dialog as="div" class="relative z-50" @close="showResourceDialog = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
        </TransitionChild>
        <div class="fixed inset-0 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild
              enter="ease-out duration-300" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
              leave="ease-in duration-200" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95"
            >
              <DialogPanel class="w-full max-w-lg transform overflow-hidden rounded-xl bg-surface p-6 shadow-xl transition-all">
                <DialogTitle class="text-lg font-semibold text-text mb-4">
                  {{ editingResource ? 'Edit Resource' : 'Add Resource' }}
                </DialogTitle>
                <div class="space-y-4">
                  <!-- Name -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Name</label>
                    <input v-model="resourceForm.name" type="text" placeholder="Grafana Dashboard"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                  </div>

                  <!-- Subdomain + Domain -->
                  <div class="grid grid-cols-2 gap-3">
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Subdomain</label>
                      <input v-model="resourceForm.subdomain" type="text" placeholder="grafana"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Domain</label>
                      <select v-model="resourceForm.domain_id"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500">
                        <option v-for="d in domains" :key="d.id" :value="d.id">{{ d.base_domain }}</option>
                      </select>
                    </div>
                  </div>

                  <!-- URL Preview -->
                  <div v-if="resourceForm.subdomain && selectedDomain" class="px-3 py-2 bg-surface-secondary rounded-lg">
                    <p class="text-xs text-text-secondary">URL Preview</p>
                    <p class="text-sm font-medium text-primary-600 dark:text-primary-400">
                      https://{{ resourceForm.subdomain }}.{{ selectedDomain.base_domain }}
                    </p>
                  </div>

                  <!-- Target -->
                  <div class="grid grid-cols-3 gap-3">
                    <div class="col-span-1">
                      <label class="block text-sm font-medium text-text mb-1">Protocol</label>
                      <select v-model="resourceForm.target_protocol"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500">
                        <option value="http">HTTP</option>
                        <option value="https">HTTPS</option>
                      </select>
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Target Host</label>
                      <input v-model="resourceForm.target_host" type="text" placeholder="10.100.10.50"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                    </div>
                    <div>
                      <label class="block text-sm font-medium text-text mb-1">Port</label>
                      <input v-model.number="resourceForm.target_port" type="number" placeholder="80"
                        class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                    </div>
                  </div>

                  <!-- Description -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Description</label>
                    <input v-model="resourceForm.description" type="text" placeholder="Internal monitoring dashboard"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                  </div>

                  <!-- Health Check Path -->
                  <div>
                    <label class="block text-sm font-medium text-text mb-1">Health Check Path</label>
                    <input v-model="resourceForm.health_check_path" type="text" placeholder="/"
                      class="w-full px-3 py-2 border border-border rounded-lg bg-surface text-text text-sm focus:ring-2 focus:ring-primary-500 focus:border-primary-500" />
                  </div>

                  <!-- Toggles -->
                  <div class="flex items-center space-x-6">
                    <label class="flex items-center space-x-2">
                      <input v-model="resourceForm.is_active" type="checkbox" class="h-4 w-4 text-primary-600 border-border rounded focus:ring-primary-500" />
                      <span class="text-sm text-text">Active</span>
                    </label>
                    <label class="flex items-center space-x-2">
                      <input v-model="resourceForm.require_mfa" type="checkbox" class="h-4 w-4 text-primary-600 border-border rounded focus:ring-primary-500" />
                      <span class="text-sm text-text">Require MFA</span>
                    </label>
                    <label class="flex items-center space-x-2">
                      <input v-model="resourceForm.preserve_host" type="checkbox" class="h-4 w-4 text-primary-600 border-border rounded focus:ring-primary-500" />
                      <span class="text-sm text-text">Preserve Host</span>
                    </label>
                  </div>
                </div>

                <div class="mt-6 flex justify-end space-x-3">
                  <button @click="showResourceDialog = false" class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text transition-colors">
                    Cancel
                  </button>
                  <button
                    @click="handleSaveResource"
                    :disabled="!isResourceFormValid || saving"
                    class="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors disabled:opacity-50"
                  >
                    {{ saving ? 'Saving...' : (editingResource ? 'Update' : 'Create') }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation -->
    <TransitionRoot :show="showDeleteConfirm" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirm = false">
        <TransitionChild
          enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-black/30 backdrop-blur-sm" />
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
                    class="px-4 py-2 bg-red-600 hover:bg-red-700 text-white text-sm font-medium rounded-lg transition-colors"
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
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import {
  getResources, createResource, updateResource, deleteResource, getStats,
  getDomains, triggerHealthCheck
} from '@/services/webAccessApi'
import type { WebAccessResource, WebAccessDomain, WebAccessStats } from '@/services/webAccessApi'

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

// Dialogs
const showResourceDialog = ref(false)
const showDeleteConfirm = ref(false)
const editingResource = ref<WebAccessResource | null>(null)
const resourceToDelete = ref<WebAccessResource | null>(null)

const defaultForm = {
  name: '',
  subdomain: '',
  domain_id: 0,
  target_host: '',
  target_port: 80,
  target_protocol: 'http',
  description: '',
  health_check_path: '/',
  is_active: true,
  require_mfa: false,
  preserve_host: false,
  allowed_user_ids: [] as string[],
  allowed_group_ids: [] as number[],
  custom_headers: {} as Record<string, string>
}

const resourceForm = ref({ ...defaultForm })

// Computed
const selectedDomain = computed(() => domains.value.find(d => d.id === resourceForm.value.domain_id))

const isResourceFormValid = computed(() =>
  resourceForm.value.name &&
  resourceForm.value.subdomain &&
  resourceForm.value.domain_id > 0 &&
  resourceForm.value.target_host
)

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
  resourceForm.value = { ...defaultForm }
  if (domains.value.length > 0) {
    resourceForm.value.domain_id = domains.value[0].id
  }
  showResourceDialog.value = true
}

const openEditDialog = (resource: WebAccessResource) => {
  editingResource.value = resource
  resourceForm.value = {
    name: resource.name,
    subdomain: resource.subdomain,
    domain_id: resource.domain_id,
    target_host: resource.target_host,
    target_port: resource.target_port,
    target_protocol: resource.target_protocol,
    description: resource.description,
    health_check_path: resource.health_check_path,
    is_active: resource.is_active,
    require_mfa: resource.require_mfa,
    preserve_host: resource.preserve_host,
    allowed_user_ids: resource.allowed_user_ids || [],
    allowed_group_ids: resource.allowed_group_ids || [],
    custom_headers: resource.custom_headers || {}
  }
  showResourceDialog.value = true
}

const handleSaveResource = async () => {
  saving.value = true
  try {
    if (editingResource.value) {
      await updateResource(editingResource.value.id, resourceForm.value)
    } else {
      await createResource(resourceForm.value)
    }
    showResourceDialog.value = false
    await loadData()
  } catch (error) {
    console.error('Failed to save resource:', error)
  } finally {
    saving.value = false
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
  } catch (error) {
    console.error('Failed to delete resource:', error)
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
}

const healthBadgeClass = (status: string) => {
  switch (status) {
    case 'healthy': return 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
    case 'unhealthy': return 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
    default: return 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-400'
  }
}

const formatDate = (dateStr: string) => {
  return new Date(dateStr).toLocaleDateString('en-US', {
    year: 'numeric', month: 'short', day: 'numeric'
  })
}

// Debounced search reload
let searchTimeout: number | undefined
watch(searchQuery, () => {
  clearTimeout(searchTimeout)
  searchTimeout = window.setTimeout(() => loadData(), 300)
})

watch(statusFilter, loadData)

onMounted(loadData)
</script>
