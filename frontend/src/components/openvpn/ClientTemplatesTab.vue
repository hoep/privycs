<template>
  <div class="space-y-6">
    <!-- KPI Strip -->
    <div class="if-kpis" style="grid-template-columns:repeat(4,1fr)">
      <!-- Total Templates -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Total Templates</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <DocumentDuplicateIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ templates.length }}</div>
        <div class="d">All client templates</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- System Templates -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">System Templates</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <ShieldCheckIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ stats.system }}</div>
        <div class="d">Built-in defaults</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- User Templates -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">User Templates</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <UserGroupIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ stats.user }}</div>
        <div class="d">Custom templates</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Interfaces with Templates -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Interfaces</span>
          <div class="mk" style="background:rgba(234,126,32,.14)">
            <ProtocolLogo protocol="openvpn" size="md" />
          </div>
        </div>
        <div class="v">{{ stats.interfaces }}</div>
        <div class="d">With templates</div>
        <div class="accent" style="background:linear-gradient(90deg,#EA7E20,transparent)"></div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="if-tools">
      <!-- View Toggle -->
      <div class="if-vtog">
        <AppTooltip text="Table View">
          <button
            @click="viewMode = 'table'"
            :class="viewMode === 'table' ? 'on' : ''"
          >
            <TableCellsIcon />
          </button>
        </AppTooltip>
        <AppTooltip text="Card View">
          <button
            @click="viewMode = 'cards'"
            :class="viewMode === 'cards' ? 'on' : ''"
          >
            <Squares2X2Icon />
          </button>
        </AppTooltip>
      </div>

      <!-- Search -->
      <div class="if-search">
        <MagnifyingGlassIcon />
        <input
          type="text"
          v-model="searchQuery"
          placeholder="Search templates..."
        />
      </div>

      <!-- Create Button -->
      <button
        @click="openCreateModal"
        class="btn btn-primary btn-sm"
        style="margin-left:auto"
      >
        <PlusIcon class="h-4 w-4" aria-hidden="true" />
        Create Template
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="py-12 text-center">
      <div class="inline-block h-8 w-8 animate-spin rounded-full border-4 border-solid border-primary-600 border-r-transparent"></div>
      <p class="mt-2 text-sm text-text-secondary">Loading templates...</p>
    </div>

    <!-- Empty State -->
    <div v-else-if="filteredTemplates.length === 0" class="panel">
      <div class="empty">
        <div class="ic"><DocumentDuplicateIcon /></div>
        <h3>No templates found</h3>
        <p>
          {{ searchQuery ? 'Try a different search term' : 'Get started by creating a new template' }}
        </p>
        <div v-if="!searchQuery">
          <button
            @click="openCreateModal"
            class="btn btn-primary btn-sm"
          >
            <PlusIcon class="h-4 w-4" />
            Create Template
          </button>
        </div>
      </div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table'" class="if-table panel" style="margin:0">
      <div class="ph">
        <span class="hl"><span class="gi"><DocumentDuplicateIcon /></span> Client Templates</span>
        <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredTemplates.length }} total</span>
      </div>
      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>Template Name</th>
              <th>Interface</th>
              <th>Tunnel Type</th>
              <th>Client Type</th>
              <th>Networks</th>
              <th>DNS</th>
              <th>Type</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="template in filteredTemplates" :key="template.id">
              <td>
                <div class="if-nmeta">
                  <b>{{ template.template_name }}</b>
                  <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">
                    {{ template.description }}
                  </div>
                </div>
              </td>
              <td class="ip">
                {{ template.interface_name || 'N/A' }}
              </td>
              <td>
                <span class="pill" :class="template.tunnel_type === 'full' ? 'tl' : 'off'">
                  {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                </span>
              </td>
              <td>
                <span class="pill" :class="clientTypePillClass(template.client_type)">
                  {{ formatClientType(template.client_type) }}
                </span>
              </td>
              <td>
                <div v-if="template.tunnel_type === 'split'" class="space-y-1">
                  <div v-if="template.push_routes?.length" class="text-xs">
                    <span class="font-medium">Push:</span> {{ template.push_routes.length }}
                  </div>
                  <div v-if="template.iroute?.length" class="text-xs">
                    <span class="font-medium">iRoute:</span> {{ template.iroute.length }}
                  </div>
                </div>
                <span v-else class="text-xs text-text-secondary">All traffic</span>
              </td>
              <td class="ip">
                {{ template.push_dns?.length || 0 }} servers
              </td>
              <td>
                <span class="pill" :class="template.created_by === 'system' ? 'on' : 'off'">
                  {{ template.created_by === 'system' ? 'System' : 'User' }}
                </span>
              </td>
              <td>
                <div class="if-acts">
                  <AppTooltip text="View CCD Config">
                    <button @click="viewCCD(template)">
                      <DocumentTextIcon class="h-5 w-5" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Edit template">
                    <button @click="openEditModal(template)">
                      <PencilIcon class="h-5 w-5" />
                    </button>
                  </AppTooltip>
                  <button
                    v-if="template.created_by !== 'system'"
                    class="del"
                    @click="confirmDelete(template)"
                    title="Delete template"
                  >
                    <TrashIcon class="h-5 w-5" />
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="flex items-center justify-between" style="padding:14px 18px;border-top:1px solid var(--line)">
          <span style="font-size:12px;color:var(--fg-3);font-family:var(--mono)">
            {{ filteredTemplates.length }} item(s)
          </span>
        </div>
      </div>
    </div>

    <!-- Card View -->
    <div v-else-if="viewMode === 'cards'">
      <div class="if-cards">
        <div
          v-for="template in filteredTemplates"
          :key="template.id"
          class="if-card"
        >
          <div class="flex flex-1 flex-col w-full items-center">
            <!-- Protocol roundel -->
            <div class="if-ring" style="background:rgba(234,126,32,.14)">
              <ProtocolLogo protocol="openvpn" size="lg" />
            </div>

            <!-- Template Name -->
            <div class="nm">{{ template.template_name }}</div>

            <!-- Interface -->
            <div class="agent">
              <span>{{ template.interface_name || 'N/A' }}</span>
            </div>

            <!-- Description -->
            <div v-if="template.description" class="mt-3 text-xs text-text-secondary line-clamp-2 text-center">
              {{ template.description }}
            </div>

            <!-- Status Badges -->
            <div class="mt-3 flex justify-center items-center gap-2 flex-wrap">
              <span class="pill" :class="template.tunnel_type === 'full' ? 'tl' : 'off'">
                {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
              </span>
              <span class="pill" :class="clientTypePillClass(template.client_type)">
                {{ formatClientType(template.client_type) }}
              </span>
            </div>

            <!-- Networks Info -->
            <div class="stat">
              <span class="c">
                Networks: {{ (template.push_routes?.length || 0) + (template.iroute?.length || 0) }}
              </span>
              <span v-if="template.push_dns?.length" class="c">
                DNS: {{ template.push_dns.length }}
              </span>
            </div>

            <!-- Template Type -->
            <div class="mt-3">
              <span class="pill" :class="template.created_by === 'system' ? 'on' : 'off'">
                {{ template.created_by === 'system' ? 'System' : 'User' }}
              </span>
            </div>
          </div>

          <!-- Card Actions -->
          <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
            <AppTooltip text="View CCD Config">
              <button type="button" @click="viewCCD(template)">
                <DocumentTextIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <AppTooltip text="Edit Template">
              <button type="button" @click="openEditModal(template)">
                <PencilIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <AppTooltip v-if="template.created_by !== 'system'" text="Delete Template">
              <button type="button" class="del" @click="confirmDelete(template)">
                <TrashIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <button v-else type="button" disabled style="cursor:default" title="System template">
              <ShieldCheckIcon class="h-5 w-5" aria-hidden="true" />
            </button>
          </div>
        </div>
      </div>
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
          <div class="fixed inset-0 bg-overlay transition-opacity" />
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
              <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
                <div class="bg-surface px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
                  <div class="flex items-start">
                    <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                      <DocumentTextIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                    </div>
                    <div class="ml-4 text-left flex-1">
                      <DialogTitle as="h3" class="text-lg font-semibold leading-6 text-text">
                        CCD Configuration Preview
                      </DialogTitle>
                      <p class="mt-1 text-sm text-text-secondary">
                        {{ selectedCCDTemplate?.template_name }}
                      </p>
                    </div>
                  </div>
                  <div class="mt-4">
                    <pre class="bg-surface-secondary rounded-lg p-4 text-sm font-mono text-text overflow-x-auto whitespace-pre-wrap">{{ ccdContent }}</pre>
                  </div>
                </div>
                <div class="bg-surface-tertiary px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6 gap-3">
                  <button
                    type="button"
                    class="btn btn-primary btn-sm w-full sm:w-auto"
                    @click="copyCCD"
                  >
                    Copy to Clipboard
                  </button>
                  <button
                    type="button"
                    class="btn btn-ghost btn-sm mt-3 w-full sm:mt-0 sm:w-auto"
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
import { useDialog } from '../../composables/useDialog'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

// Props
const props = defineProps({
  interfaces: {
    type: Array,
    default: () => []
  }
})

const { showToast } = useToast()
const { showConfirm } = useDialog()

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
  user: templates.value.filter(t => t.created_by !== 'system').length,
  interfaces: new Set(
    templates.value
      .map(t => t.interface_name)
      .filter(Boolean)
  ).size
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
    'standard': 'bg-surface-secondary text-text-secondary dark:bg-surface-tertiary dark:text-text-tertiary ring-border',
    'site-to-site': 'bg-proto-ipsec-100 text-proto-ipsec-800-900/30-400 ring-proto-ipsec-600/20',
    'mobile': 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400 ring-info-600/20',
    'server': 'bg-proto-openvpn-100 text-proto-openvpn-800-900/30-400 ring-proto-openvpn-600/20',
    'router': 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400 ring-error-600/20'
  }
  return classes[type] || classes['standard']
}

// Console-kit .pill modifier for client-type badges
const clientTypePillClass = (type) => {
  const classes = {
    'standard': 'off',
    'site-to-site': 'tl',
    'mobile': 'tl',
    'server': 'warn',
    'router': 'err'
  }
  return classes[type] || 'off'
}

// Methods
const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await listClientTemplates()
    templates.value = response.data || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    showToast('Failed to load templates', 'error')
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
  const confirmed = await showConfirm({
    title: 'Delete Template',
    message: `Are you sure you want to delete template "${template.template_name}"?`,
    confirmText: 'Delete',
    cancelText: 'Cancel',
    danger: true
  })
  if (!confirmed) return

  try {
    await deleteClientTemplate(template.id)
    showToast('Template deleted successfully', 'success')
    loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast(error.response?.data?.message || 'Failed to delete template', 'error')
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
    showToast('Failed to generate CCD configuration', 'error')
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
    showToast('CCD configuration copied to clipboard', 'success')
    showCCDModal.value = false
  } catch (error) {
    console.error('Failed to copy:', error)
    showToast('Failed to copy to clipboard', 'error')
  }
}

// Lifecycle
onMounted(() => {
  loadTemplates()
})
</script>
