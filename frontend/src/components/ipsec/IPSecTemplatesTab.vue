<template>
  <div class="space-y-6">
    <!-- Stats Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <!-- Total Templates -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Templates</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ templates.length }}</p>
            </div>
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <DocumentDuplicateIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- By Type -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Template Types</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ uniqueTypes }}</p>
            </div>
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>

      <!-- Interfaces -->
      <div class="card relative overflow-hidden rounded-xl shadow-sm">
        <div class="p-6 h-[120px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Linked Interfaces</p>
              <p class="mt-2 text-3xl font-bold text-text">{{ linkedInterfaces }}</p>
            </div>
            <div class="p-2 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
              <GlobeAltIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
            </div>
          </div>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
      <div class="flex items-center space-x-2">
        <!-- Search -->
        <div class="relative">
          <input
            type="text"
            v-model="searchQuery"
            placeholder="Search templates..."
            class="block w-full rounded-md border-0 py-1.5 pl-10 text-text ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
          />
          <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3">
            <MagnifyingGlassIcon class="h-5 w-5 text-text-tertiary" />
          </div>
        </div>
      </div>

      <!-- Create Buttons -->
      <div class="flex items-center gap-2">
        <button
          @click="openSimpleCreateModal"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text ring-1 ring-inset ring-border hover:bg-surface-tertiary"
        >
          <BoltIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
          Quick Create
        </button>
        <button
          @click="openCreateModal"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
        >
          <PlusIcon class="-ml-0.5 h-5 w-5" aria-hidden="true" />
          Create Template
        </button>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-2 text-sm text-text-secondary">Loading templates...</p>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredTemplates.length === 0" class="card py-12 text-center rounded-xl">
      <DocumentDuplicateIcon class="mx-auto h-12 w-12 text-text-tertiary" />
      <h3 class="mt-2 text-sm font-semibold text-text">No templates found</h3>
      <p class="mt-1 text-sm text-text-secondary">
        {{ searchQuery ? 'Try a different search term' : 'Get started by creating a new IPSec connection template' }}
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
    <div v-else class="card rounded-xl shadow-sm overflow-hidden">
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Template Name
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Interface
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Type
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Auth Method
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                IKE / ESP
              </th>
              <th scope="col" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                Mode
              </th>
              <th scope="col" class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-for="template in filteredTemplates" :key="template.id" class="hover:bg-surface-secondary">
              <td class="px-6 py-4 whitespace-nowrap">
                <div>
                  <div class="text-sm font-medium text-text">
                    {{ template.template_name }}
                  </div>
                  <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">
                    {{ template.description }}
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                {{ template.interface_name || 'Global' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getTypeBadgeClass(template.template_type)" class="inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium">
                  {{ formatType(template.template_type) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                {{ formatAuth(template.auth_method) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text-secondary">
                <div class="text-xs">
                  <div v-if="template.ike_proposals?.length">IKE: {{ template.ike_proposals[0] }}</div>
                  <div v-if="template.esp_proposals?.length">ESP: {{ template.esp_proposals[0] }}</div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-text">
                {{ template.mode || 'tunnel' }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <div class="flex items-center justify-end gap-2">
                  <AppTooltip text="Edit template">
                  <button
                    @click="openEditModal(template)"
                    class="text-primary-600 dark:text-primary-400 hover:text-primary-900 dark:hover:text-primary-300"
                   
                  >
                    <PencilIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                  <AppTooltip text="Delete template">
                  <button
                    @click="confirmDelete(template)"
                    class="text-primary-600 dark:text-primary-400 hover:text-error-900 dark:hover:text-error-300"
                   
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                  </AppTooltip>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="px-6 py-4 border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              {{ filteredTemplates.length }} item(s)
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Full Template Modal -->
    <IPSecTemplateModal
      v-if="showModal"
      :show="showModal"
      :template="selectedTemplate"
      :interfaces="interfaces"
      @close="closeModal"
      @saved="onTemplateSaved"
    />

    <!-- Simple Template Modal -->
    <AddSimpleIPSecTemplateModal
      v-if="showSimpleModal"
      :show="showSimpleModal"
      :interfaces="interfaces"
      @close="showSimpleModal = false"
      @saved="onTemplateSaved"
    />

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Delete template"
      :message="`Delete template &quot;${deleteTarget?.template_name || ''}&quot;?`"
      confirm-text="Delete"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import {
  DocumentDuplicateIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  MagnifyingGlassIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  BoltIcon
} from '@heroicons/vue/24/outline'
import IPSecTemplateModal from './IPSecTemplateModal.vue'
import AddSimpleIPSecTemplateModal from './AddSimpleIPSecTemplateModal.vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { listIPSecTemplates, deleteIPSecTemplate } from '@/services/ipsecTemplatesApi'
import { useToast } from '@/composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
const searchQuery = ref('')
const showModal = ref(false)
const showSimpleModal = ref(false)
const selectedTemplate = ref(null)

// Computed
const uniqueTypes = computed(() => {
  const types = new Set(templates.value.map(t => t.template_type))
  return types.size
})

const linkedInterfaces = computed(() => {
  const interfaces = new Set(templates.value.filter(t => t.interface_id).map(t => t.interface_id))
  return interfaces.size
})

const filteredTemplates = computed(() => {
  if (!searchQuery.value) return templates.value

  const query = searchQuery.value.toLowerCase()
  return templates.value.filter(t =>
    t.template_name?.toLowerCase().includes(query) ||
    t.description?.toLowerCase().includes(query) ||
    t.interface_name?.toLowerCase().includes(query) ||
    t.template_type?.toLowerCase().includes(query) ||
    t.auth_method?.toLowerCase().includes(query)
  )
})

// Helpers
const formatType = (type) => {
  const types = {
    'site-to-site': 'Site-to-Site',
    'roadwarrior': 'Road Warrior',
    'hub-spoke': 'Hub & Spoke',
    'mesh': 'Mesh',
    'custom': 'Custom'
  }
  return types[type] || type || 'Custom'
}

const formatAuth = (method) => {
  const methods = {
    'psk': 'PSK',
    'pubkey': 'Certificate',
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return methods[method] || method || 'N/A'
}

const getTypeBadgeClass = (type) => {
  switch (type) {
    case 'site-to-site':
      return 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
    case 'roadwarrior':
      return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
    case 'hub-spoke':
      return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
    case 'mesh':
      return 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400'
    default:
      return 'bg-surface-secondary text-text-secondary'
  }
}

// Methods
async function loadTemplates() {
  loading.value = true
  try {
    const response = await listIPSecTemplates()
    templates.value = response.templates || []
  } catch (error) {
    console.error('Failed to load IPSec templates:', error)
    toast.error('Failed to load templates')
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  selectedTemplate.value = null
  showModal.value = true
}

function openSimpleCreateModal() {
  showSimpleModal.value = true
}

function openEditModal(template) {
  selectedTemplate.value = template
  showModal.value = true
}

function closeModal() {
  showModal.value = false
  selectedTemplate.value = null
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const deleteConfirmOpen = ref(false)
const deleteTarget = ref(null)
function confirmDelete(template) {
  deleteTarget.value = template
  deleteConfirmOpen.value = true
}
async function executeDelete() {
  deleteConfirmOpen.value = false
  const t = deleteTarget.value
  if (!t) return
  try {
    await deleteIPSecTemplate(t.id)
    toast.success(`Template "${t.template_name}" deleted`)
    await loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    toast.error(`Failed to delete template: ${error.message}`)
  } finally {
    deleteTarget.value = null
  }
}

function onTemplateSaved() {
  showModal.value = false
  showSimpleModal.value = false
  selectedTemplate.value = null
  loadTemplates()
}

onMounted(() => {
  loadTemplates()
})
</script>
