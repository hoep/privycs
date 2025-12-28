<template>
  <div class="space-y-6">
    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <!-- Total Templates -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">Total Templates</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ templates.length }}</p>
            </div>
            <div class="p-2 bg-info-100 dark:bg-info-900/30 rounded-lg">
              <DocumentDuplicateIcon class="h-6 w-6 text-info-600 dark:text-info-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-gradient-to-r from-info-500 to-info-600"></div>
      </div>

      <!-- System Templates -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">System Templates</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.system }}</p>
            </div>
            <div class="p-2 bg-success-100 dark:bg-success-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-success-600 dark:text-success-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-gradient-to-r from-success-500 to-success-600"></div>
      </div>

      <!-- User Templates -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-gray-500 dark:text-gray-400 uppercase tracking-wider">User Templates</p>
              <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">{{ stats.user }}</p>
            </div>
            <div class="p-2 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
              <UserGroupIcon class="h-6 w-6 text-secondary-600 dark:text-secondary-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-gradient-to-r from-secondary-500 to-secondary-600"></div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div class="flex items-center space-x-2">
        <!-- View Toggle -->
        <nav class="flex space-x-1" aria-label="View toggle">
          <button
            @click="viewMode = 'table'"
            :class="[
              viewMode === 'table'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Table View"
          >
            <TableCellsIcon class="h-5 w-5" />
          </button>
          <button
            @click="viewMode = 'cards'"
            :class="[
              viewMode === 'cards'
                ? 'bg-primary-100 dark:bg-primary-900/30 text-primary-700 dark:text-primary-400'
                : 'text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300',
              'rounded-md px-3 py-2 text-sm font-medium'
            ]"
            title="Card View"
          >
            <Squares2X2Icon class="h-5 w-5" />
          </button>
        </nav>

        <!-- Search -->
        <div class="relative">
          <input
            type="text"
            v-model="searchQuery"
            placeholder="Search templates..."
            class="block w-full rounded-md border-0 py-1.5 pl-10 text-gray-900 dark:text-white ring-1 ring-inset ring-gray-300 dark:ring-gray-600 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-white dark:bg-gray-800"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-gray-400" />
          </div>
        </div>
      </div>

      <!-- Create Button -->
      <button
        @click="openCreateModal"
        class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600"
      >
        <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
        Create Template
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading templates...</p>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredTemplates.length === 0" class="card py-12 text-center rounded-xl">
      <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-semibold text-gray-900 dark:text-white">No templates found</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
        {{ searchQuery ? 'Try a different search term' : 'Get started by creating a new template' }}
      </p>
      <div v-if="!searchQuery" class="mt-6">
        <button
          @click="openCreateModal"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
        >
          <PlusIcon class="h-5 w-5" />
          Create Template
        </button>
      </div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table'" class="card rounded-xl shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-surface-secondary">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Template Name
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Interface
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Tunnel Type
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Client Type
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Networks
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                DNS
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Type
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-for="template in filteredTemplates" :key="template.id" class="hover:bg-surface-secondary">
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div>
                    <div class="text-sm font-medium text-gray-900 dark:text-white">
                      {{ template.template_name }}
                    </div>
                    <div v-if="template.description" class="text-xs text-gray-500 dark:text-gray-400 truncate max-w-xs">
                      {{ template.description }}
                    </div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-white">
                {{ template.interface_name || 'N/A' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="[
                  template.tunnel_type === 'full'
                    ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
                    : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400',
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
                ]">
                  {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getClientTypeBadgeClass(template.client_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                  {{ formatClientType(template.client_type) }}
                </span>
              </td>
              <td class="px-6 py-4 text-sm text-gray-900 dark:text-white">
                <div v-if="template.tunnel_type === 'split'" class="space-y-1">
                  <div v-if="template.push_routes?.length" class="text-xs">
                    <span class="font-medium">Push:</span> {{ template.push_routes.length }}
                  </div>
                  <div v-if="template.iroute?.length" class="text-xs">
                    <span class="font-medium">iRoute:</span> {{ template.iroute.length }}
                  </div>
                </div>
                <span v-else class="text-xs text-gray-500 dark:text-gray-400">All traffic</span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-900 dark:text-white">
                {{ template.push_dns?.length || 0 }} servers
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="[
                  template.created_by === 'system'
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
                    : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400',
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium'
                ]">
                  {{ template.created_by === 'system' ? 'System' : 'User' }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end gap-2">
                  <button
                    @click="viewCCD(template)"
                    class="text-info-600 dark:text-info-400 hover:text-info-900 dark:hover:text-info-300"
                    title="View CCD Config"
                  >
                    <DocumentTextIcon class="h-5 w-5" />
                  </button>
                  <button
                    @click="openEditModal(template)"
                    class="text-primary-600 dark:text-primary-400 hover:text-primary-900 dark:hover:text-primary-300"
                    title="Edit template"
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  <button
                    v-if="template.created_by !== 'system'"
                    @click="confirmDelete(template)"
                    class="text-error-600 dark:text-error-400 hover:text-error-900 dark:hover:text-error-300"
                    title="Delete template"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards'" class="mt-8 pb-12">
      <ul role="list" class="grid grid-cols-1 gap-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
        <li
          v-for="template in filteredTemplates"
          :key="template.id"
          class="col-span-1 flex flex-col divide-y divide-border/20 card text-center hover:shadow-md transition-all"
        >
          <div class="flex flex-1 flex-col p-6">
            <!-- Icon -->
            <div class="mx-auto flex-shrink-0">
              <div class="flex h-20 w-20 items-center justify-center rounded-full bg-info-600">
                <DocumentDuplicateIcon class="h-10 w-10 text-white" />
              </div>
            </div>

            <!-- Template Name -->
            <h3 class="mt-6 text-sm font-semibold text-gray-900 dark:text-white">{{ template.template_name }}</h3>

            <dl class="mt-1 flex grow flex-col justify-between">
              <!-- Interface -->
              <dt class="sr-only">Interface</dt>
              <dd class="text-xs text-gray-600 dark:text-gray-400 flex items-center justify-center space-x-1">
                <span>{{ template.interface_name || 'N/A' }}</span>
              </dd>

              <!-- Description -->
              <dt v-if="template.description" class="sr-only">Description</dt>
              <dd v-if="template.description" class="mt-3 text-xs text-gray-600 dark:text-gray-400 line-clamp-2">
                {{ template.description }}
              </dd>

              <!-- Status Badges -->
              <dd class="mt-3 flex justify-center items-center gap-2 flex-wrap">
                <!-- Tunnel Type -->
                <span :class="[
                  template.tunnel_type === 'full'
                    ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20 dark:ring-info-400/30'
                    : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400 ring-secondary-600/20 dark:ring-secondary-400/30',
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset'
                ]">
                  {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                </span>
                <!-- Client Type -->
                <span :class="getClientTypeBadgeClass(template.client_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset">
                  {{ formatClientType(template.client_type) }}
                </span>
              </dd>

              <!-- Networks Info -->
              <dd class="mt-3 text-xs text-gray-600 dark:text-gray-400 space-y-1">
                <div class="flex items-center justify-center space-x-1">
                  <span class="font-medium">Networks:</span>
                  <span>{{ (template.push_routes?.length || 0) + (template.iroute?.length || 0) }}</span>
                </div>
                <div v-if="template.push_dns?.length" class="flex items-center justify-center space-x-1">
                  <span class="font-medium">DNS:</span>
                  <span>{{ template.push_dns.length }}</span>
                </div>
              </dd>

              <!-- Template Type -->
              <dd class="mt-3">
                <span :class="[
                  template.created_by === 'system'
                    ? 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400 ring-success-600/20 dark:ring-success-400/30'
                    : 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400 ring-gray-600/20 dark:ring-gray-400/30',
                  'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset'
                ]">
                  {{ template.created_by === 'system' ? 'System' : 'User' }}
                </span>
              </dd>
            </dl>
          </div>

          <!-- Card Actions -->
          <div>
            <div class="-mt-px flex divide-x divide-border/20">
              <!-- View CCD -->
              <div class="flex w-0 flex-1">
                <button
                  type="button"
                  @click="viewCCD(template)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 transition-colors"
                  title="View CCD Config"
                >
                  <DocumentTextIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </div>

              <!-- Edit Template -->
              <div class="flex w-0 flex-1">
                <button
                  type="button"
                  @click="openEditModal(template)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center border border-transparent py-4 text-primary-600 dark:text-primary-400 hover:bg-primary-50 dark:hover:bg-primary-900/20 transition-colors"
                  title="Edit Template"
                >
                  <PencilIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </div>

              <!-- Delete Template -->
              <div v-if="template.created_by !== 'system'" class="-ml-px flex w-0 flex-1">
                <button
                  type="button"
                  @click="confirmDelete(template)"
                  class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-error-600 dark:text-error-400 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors"
                  title="Delete Template"
                >
                  <TrashIcon class="h-5 w-5" aria-hidden="true" />
                </button>
              </div>
              <!-- Placeholder for System Templates (no delete) -->
              <div v-else class="-ml-px flex w-0 flex-1">
                <div class="relative inline-flex w-0 flex-1 items-center justify-center rounded-br-lg border border-transparent py-4 text-gray-400 dark:text-gray-600">
                  <ShieldCheckIcon class="h-5 w-5" aria-hidden="true" />
                </div>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>

    <!-- Template Modal -->
    <ClientTemplateModal
      :is-open="showModal"
      :template="selectedTemplate"
      @close="closeModal"
      @saved="handleTemplateSaved"
    />

    <!-- CCD Preview Modal -->
    <TransitionRoot as="template" :show="showCCDModal">
      <Dialog as="div" class="relative z-50" @close="showCCDModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-gray-500/75 dark:bg-gray-900/75 transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
                <div class="bg-white dark:bg-gray-800 px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
                  <div class="flex items-start">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-info-100 dark:bg-info-900/30 sm:mx-0 sm:h-10 sm:w-10">
                      <DocumentTextIcon class="h-6 w-6 text-info-600 dark:text-info-400" aria-hidden="true" />
                    </div>
                    <div class="ml-4 text-left flex-1">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-gray-900 dark:text-white">
                        CCD Configuration Preview
                      </DialogTitle>
                      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                        {{ selectedCCDTemplate?.template_name }}
                      </p>
                    </div>
                  </div>
                  <div class="mt-4">
                    <pre class="bg-gray-100 dark:bg-gray-900 rounded-lg p-4 text-sm font-mono text-gray-800 dark:text-gray-200 overflow-x-auto whitespace-pre-wrap">{{ ccdContent }}</pre>
                  </div>
                </div>
                <div class="bg-gray-50 dark:bg-gray-700/50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
                  <button
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:ml-3 sm:w-auto"
                    @click="copyCCD"
                  >
                    Copy to Clipboard
                  </button>
                  <button
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-800 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-700 sm:mt-0 sm:w-auto"
                    @click="showCCDModal = false"
                  >
                    Close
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

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import {
  DocumentDuplicateIcon,
  ShieldCheckIcon,
  UserGroupIcon,
  TableCellsIcon,
  Squares2X2Icon,
  MagnifyingGlassIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  DocumentTextIcon
} from '@heroicons/vue/24/outline'
import ClientTemplateModal from './ClientTemplateModal.vue'
import { listClientTemplates, deleteClientTemplate, generateCCDFromTemplate } from '../../services/openvpnClientTemplatesApi'
import { useToast } from '../../composables/useToast'

// Props
const props = defineProps({
  interfaces: {
    type: Array,
    default: () => []
  }
})

const toast = useToast()

// State
const templates = ref([])
const loading = ref(false)
const viewMode = ref('table')
const searchQuery = ref('')
const showModal = ref(false)
const selectedTemplate = ref(null)
const showCCDModal = ref(false)
const selectedCCDTemplate = ref(null)
const ccdContent = ref('')

// Computed
const stats = computed(() => ({
  system: templates.value.filter(t => t.created_by === 'system').length,
  user: templates.value.filter(t => t.created_by !== 'system').length
}))

const filteredTemplates = computed(() => {
  if (!searchQuery.value) return templates.value

  const query = searchQuery.value.toLowerCase()
  return templates.value.filter(t =>
    t.template_name?.toLowerCase().includes(query) ||
    t.description?.toLowerCase().includes(query) ||
    t.interface_name?.toLowerCase().includes(query) ||
    t.client_type?.toLowerCase().includes(query)
  )
})

// Helper functions
const formatClientType = (type) => {
  const types = {
    'standard': 'Standard',
    'site-to-site': 'Site-to-Site',
    'mobile': 'Mobile',
    'server': 'Server',
    'router': 'Router'
  }
  return types[type] || type || 'Standard'
}

const getClientTypeBadgeClass = (type) => {
  const classes = {
    'standard': 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-400 ring-gray-600/20',
    'site-to-site': 'bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-400 ring-purple-600/20',
    'mobile': 'bg-cyan-100 text-cyan-800 dark:bg-cyan-900/30 dark:text-cyan-400 ring-cyan-600/20',
    'server': 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-400 ring-orange-600/20',
    'router': 'bg-pink-100 text-pink-800 dark:bg-pink-900/30 dark:text-pink-400 ring-pink-600/20'
  }
  return classes[type] || classes['standard']
}

// Methods
const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await listClientTemplates()
    templates.value = response.data || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    toast.error('Failed to load templates')
  } finally {
    loading.value = false
  }
}

const openCreateModal = () => {
  selectedTemplate.value = null
  showModal.value = true
}

const openEditModal = (template) => {
  selectedTemplate.value = template
  showModal.value = true
}

const closeModal = () => {
  showModal.value = false
  selectedTemplate.value = null
}

const handleTemplateSaved = () => {
  loadTemplates()
  closeModal()
}

const confirmDelete = async (template) => {
  if (!confirm(`Are you sure you want to delete template "${template.template_name}"?`)) {
    return
  }

  try {
    await deleteClientTemplate(template.id)
    toast.success('Template deleted successfully')
    loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    toast.error(error.response?.data?.message || 'Failed to delete template')
  }
}

const viewCCD = async (template) => {
  selectedCCDTemplate.value = template
  try {
    const response = await generateCCDFromTemplate(template.id)
    ccdContent.value = response.ccd_config || '# No configuration generated'
    showCCDModal.value = true
  } catch (error) {
    console.error('Failed to generate CCD:', error)
    toast.error('Failed to generate CCD configuration')
  }
}

const copyCCD = async () => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(ccdContent.value)
    } else {
      // Fallback for HTTP
      const textArea = document.createElement('textarea')
      textArea.value = ccdContent.value
      textArea.style.position = 'fixed'
      textArea.style.left = '-9999px'
      document.body.appendChild(textArea)
      textArea.select()
      document.execCommand('copy')
      document.body.removeChild(textArea)
    }
    toast.success('CCD configuration copied to clipboard')
    showCCDModal.value = false
  } catch (error) {
    console.error('Failed to copy:', error)
    toast.error('Failed to copy to clipboard')
  }
}

// Lifecycle
onMounted(() => {
  loadTemplates()
})
</script>
