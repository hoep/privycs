<template>
  <div class="space-y-6">
    <!-- KPI STRIP -->
    <div class="if-kpis">
      <!-- Total Templates -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Total Templates</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <DocumentDuplicateIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ templates.length }}</div>
        <div class="d">All IPSec templates</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Template Types -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Template Types</span>
          <div class="mk" style="background:rgba(0,205,171,.1)">
            <ShieldCheckIcon style="width:20px;height:20px;color:var(--teal)" />
          </div>
        </div>
        <div class="v">{{ uniqueTypes }}</div>
        <div class="d">Distinct template types</div>
        <div class="accent" style="background:linear-gradient(90deg,var(--teal),transparent)"></div>
      </div>

      <!-- Linked Interfaces -->
      <div class="if-kpi">
        <div class="top">
          <span class="l">Linked Interfaces</span>
          <div class="mk" style="background:rgba(37,99,235,.14)">
            <GlobeAltIcon style="width:20px;height:20px;color:#2563EB" />
          </div>
        </div>
        <div class="v">{{ linkedInterfaces }}</div>
        <div class="d">Interfaces with templates</div>
        <div class="accent" style="background:linear-gradient(90deg,#2563EB,transparent)"></div>
      </div>
    </div>

    <!-- TOOLBAR -->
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

      <!-- Create Buttons -->
      <button @click="openSimpleCreateModal" type="button" class="btn btn-ghost btn-sm">
        <BoltIcon class="h-4 w-4" aria-hidden="true" />
        Quick Create
      </button>
      <button @click="openCreateModal" type="button" class="btn btn-primary btn-sm">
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
          {{ searchQuery ? 'Try a different search term' : 'Get started by creating a new IPSec connection template' }}
        </p>
        <div v-if="!searchQuery">
          <button @click="openCreateModal" type="button" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Create Template
          </button>
        </div>
      </div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table'" class="panel" style="margin-bottom:0">
      <div class="ph">
        <span class="hl"><span class="gi"><DocumentDuplicateIcon /></span> Templates</span>
        <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredTemplates.length }} total</span>
      </div>
      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>Template Name</th>
              <th>Interface</th>
              <th>Type</th>
              <th>Auth Method</th>
              <th>IKE / ESP</th>
              <th>Mode</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="template in filteredTemplates" :key="template.id">
              <td>
                <div>
                  <div class="text-sm font-medium text-text">
                    {{ template.template_name }}
                  </div>
                  <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">
                    {{ template.description }}
                  </div>
                </div>
              </td>
              <td>
                <span style="display:inline-flex;align-items:center;gap:8px">
                  <ProtocolLogo protocol="ipsec" size="sm" />
                  {{ template.interface_name || 'Global' }}
                </span>
              </td>
              <td>
                <span class="pill" :class="typePillClass(template.template_type)">
                  {{ formatType(template.template_type) }}
                </span>
              </td>
              <td>
                {{ formatAuth(template.auth_method) }}
              </td>
              <td class="ip">
                <div v-if="template.ike_proposals?.length">IKE: {{ template.ike_proposals[0] }}</div>
                <div v-if="template.esp_proposals?.length">ESP: {{ template.esp_proposals[0] }}</div>
              </td>
              <td>
                {{ template.mode || 'tunnel' }}
              </td>
              <td>
                <div class="if-acts">
                  <AppTooltip text="Edit template">
                    <button type="button" @click="openEditModal(template)">
                      <PencilIcon class="h-5 w-5" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Delete template">
                    <button type="button" class="del" @click="confirmDelete(template)">
                      <TrashIcon class="h-5 w-5" />
                    </button>
                  </AppTooltip>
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
            <!-- Icon roundel -->
            <div class="if-ring" style="background:rgba(37,99,235,.14)">
              <DocumentDuplicateIcon style="color:#2563EB" />
            </div>

            <!-- Template Name -->
            <div class="nm">{{ template.template_name }}</div>

            <!-- Interface -->
            <div class="agent">
              <ProtocolLogo protocol="ipsec" size="sm" />
              <span>{{ template.interface_name || 'Global' }}</span>
            </div>

            <!-- Description -->
            <div v-if="template.description" class="mt-3 text-xs text-text-secondary line-clamp-2 text-center">
              {{ template.description }}
            </div>

            <!-- Status Badges -->
            <div class="mt-3 flex justify-center items-center gap-2 flex-wrap">
              <span class="pill" :class="typePillClass(template.template_type)">
                {{ formatType(template.template_type) }}
              </span>
              <span class="pill off">
                {{ formatAuth(template.auth_method) }}
              </span>
            </div>

            <!-- IKE / ESP -->
            <div v-if="template.ike_proposals?.length" class="stat">
              <span>IKE:</span>
              <span class="c">{{ template.ike_proposals[0] }}</span>
            </div>
            <div v-if="template.esp_proposals?.length" class="stat">
              <span>ESP:</span>
              <span class="c">{{ template.esp_proposals[0] }}</span>
            </div>

            <!-- Mode -->
            <div class="stat">
              <span>Mode:</span>
              <span class="c">{{ template.mode || 'tunnel' }}</span>
            </div>
          </div>

          <!-- Card Actions -->
          <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
            <AppTooltip text="Edit template">
              <button type="button" @click="openEditModal(template)">
                <PencilIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
            <AppTooltip text="Delete template">
              <button type="button" class="del" @click="confirmDelete(template)">
                <TrashIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
          </div>
        </div>
      </div>
    </div>

    <!-- Full Template Modal -->
    <IPSecTemplateModal
      v-if="showModal"
      :open="showModal"
      :template="selectedTemplate"
      :interfaces="interfaces"
      @close="closeModal"
      @saved="onTemplateSaved"
    />

    <!-- Simple Template Modal -->
    <AddSimpleIPSecTemplateModal
      v-if="showSimpleModal"
      :open="showSimpleModal"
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
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import {
  DocumentDuplicateIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  TableCellsIcon,
  Squares2X2Icon,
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
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'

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
    'site-to-site': tr('Site-to-Site'),
    'roadwarrior': tr('Road Warrior'),
    'hub-spoke': tr('Hub & Spoke'),
    'mesh': tr('Mesh'),
    'custom': tr('Custom')
  }
  return types[type] || type || tr('Custom')
}

const formatAuth = (method) => {
  const methods = {
    'psk': 'PSK',
    'pubkey': tr('Certificate'),
    'eap-mschapv2': 'EAP-MSCHAPv2',
    'eap-tls': 'EAP-TLS',
    'eap-radius': 'EAP-RADIUS'
  }
  return methods[method] || method || 'N/A'
}

const typePillClass = (type) => {
  switch (type) {
    case 'roadwarrior':
      return 'on'
    case 'hub-spoke':
      return 'warn'
    default:
      return 'off'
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
    toast.error(tr('Failed to load templates'))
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
    toast.success(tr('Template "{0}" deleted', [t.template_name]))
    await loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    toast.error(tr('Failed to delete template: {0}', [error.message]))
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
