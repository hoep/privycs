<template>
  <div class="space-y-6">
    <!-- KPI Strip -->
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
        <div class="d">All peer templates</div>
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

      <!-- Create Button Dropdown -->
      <Menu as="div" class="relative inline-block text-left ml-auto">
        <MenuButton class="btn btn-primary btn-sm">
          <PlusIcon class="h-4 w-4" aria-hidden="true" />
          Create Template
          <ChevronDownIcon class="h-4 w-4" aria-hidden="true" />
        </MenuButton>
        <transition
          enter-active-class="transition ease-out duration-100"
          enter-from-class="transform opacity-0 scale-95"
          enter-to-class="transform opacity-100 scale-100"
          leave-active-class="transition ease-in duration-75"
          leave-from-class="transform opacity-100 scale-100"
          leave-to-class="transform opacity-0 scale-95"
        >
          <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-md bg-surface border border-border shadow-lg focus:outline-none">
            <div class="py-1">
              <MenuItem v-slot="{ active }">
                <button
                  @click="openSimpleCreateModal"
                  :class="[
                    active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text',
                    'group flex items-center px-4 py-2 text-sm w-full text-left'
                  ]"
                >
                  <BoltIcon class="mr-3 h-5 w-5" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'" aria-hidden="true" />
                  Create Simple
                </button>
              </MenuItem>
              <MenuItem v-slot="{ active }">
                <button
                  @click="openCreateModal"
                  :class="[
                    active ? 'bg-[rgba(0,205,171,0.1)] text-[var(--teal)]' : 'text-text',
                    'group flex items-center px-4 py-2 text-sm w-full text-left'
                  ]"
                >
                  <PlusIcon class="mr-3 h-5 w-5" :class="active ? 'text-[var(--teal)]' : 'text-text-secondary'" aria-hidden="true" />
                  Create Extended
                </button>
              </MenuItem>
            </div>
          </MenuItems>
        </transition>
      </Menu>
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
          <button @click="openCreateModal" class="btn btn-primary btn-sm">
            <PlusIcon class="h-4 w-4" />
            Create Template
          </button>
        </div>
      </div>
    </div>

    <!-- Table View -->
    <div v-else-if="viewMode === 'table'" class="panel" style="margin-bottom:0">
      <div class="ph">
        <span class="hl"><span class="gi"><DocumentDuplicateIcon /></span> Peer Templates</span>
        <span style="font-size:11px;color:var(--fg-4);font-family:var(--mono)">{{ filteredTemplates.length }} total</span>
      </div>
      <div class="overflow-x-auto">
        <table class="tbl">
          <thead>
            <tr>
              <th>Template Name</th>
              <th>Interface</th>
              <th>Tunnel Type</th>
              <th>Networks</th>
              <th>Keepalive</th>
              <th>Type</th>
              <th style="text-align:right">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="template in filteredTemplates" :key="template.id">
              <td>
                <div class="text-sm font-medium text-text">
                  {{ template.template_name }}
                </div>
                <div v-if="template.description" class="text-xs text-text-secondary truncate max-w-xs">
                  {{ template.description }}
                </div>
              </td>
              <td class="ip">
                {{ template.interface_name || 'N/A' }}
              </td>
              <td>
                <span class="pill" :class="tunnelPillClass(template)">
                  {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
                </span>
              </td>
              <td>
                <div v-if="template.tunnel_type === 'split'" class="space-y-1">
                  <div v-if="template.server_networks?.length" class="text-xs text-text-secondary">
                    <span class="font-medium">Server:</span> {{ template.server_networks.length }}
                  </div>
                  <div v-if="template.peer_networks?.length" class="text-xs text-text-secondary">
                    <span class="font-medium">Peer:</span> {{ template.peer_networks.length }}
                  </div>
                </div>
                <span v-else class="text-xs text-text-secondary">All traffic (0.0.0.0/0)</span>
              </td>
              <td class="ip">
                {{ template.persistent_keepalive }}s
              </td>
              <td>
                <span class="pill" :class="template.created_by === 'system' ? 'on' : 'off'">
                  {{ template.created_by === 'system' ? 'System' : 'User' }}
                </span>
              </td>
              <td>
                <div class="if-acts">
                  <AppTooltip text="Edit template">
                    <button type="button" @click="openEditModal(template)">
                      <PencilIcon class="h-5 w-5" />
                    </button>
                  </AppTooltip>
                  <AppTooltip text="Delete template">
                    <button
                      v-if="template.created_by !== 'system'"
                      type="button"
                      class="del"
                      @click="confirmDelete(template)"
                    >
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
            <div class="if-ring" style="background:rgba(0,205,171,.1)">
              <DocumentDuplicateIcon style="color:var(--teal)" />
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
              <span class="pill" :class="tunnelPillClass(template)">
                {{ template.tunnel_type === 'full' ? 'Full Tunnel' : 'Split Tunnel' }}
              </span>
              <span class="pill" :class="template.created_by === 'system' ? 'on' : 'off'">
                {{ template.created_by === 'system' ? 'System' : 'User' }}
              </span>
            </div>

            <!-- Networks Info (for Split Tunnel) -->
            <div v-if="template.tunnel_type === 'split'" class="stat">
              <span>Networks:</span>
              <span class="c">{{ (template.server_networks?.length || 0) + (template.peer_networks?.length || 0) }}</span>
            </div>

            <!-- Keepalive -->
            <div class="stat">
              <span>Keepalive:</span>
              <span class="c">{{ template.persistent_keepalive }}s</span>
            </div>
          </div>

          <!-- Card Actions -->
          <div class="if-acts" style="margin-top:14px;width:100%;justify-content:center">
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
            <AppTooltip v-else text="System template (protected)">
              <button type="button" class="cursor-not-allowed opacity-50" disabled>
                <ShieldCheckIcon class="h-5 w-5" aria-hidden="true" />
              </button>
            </AppTooltip>
          </div>
        </div>
      </div>
    </div>

    <!-- Template Modal (Extended) -->
    <PeerTemplateModal
      :is-open="showModal"
      :template="selectedTemplate"
      @close="closeModal"
      @saved="handleTemplateSaved"
    />

    <!-- Simple Template Modal -->
    <AddSimpleTemplateModal
      :open="showSimpleModal"
      @close="showSimpleModal = false"
      @created="handleSimpleTemplateCreated"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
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
  ChevronDownIcon,
  BoltIcon
} from '@heroicons/vue/24/outline'
import PeerTemplateModal from './PeerTemplateModal.vue'
import AddSimpleTemplateModal from './AddSimpleTemplateModal.vue'
import { listPeerTemplates, deletePeerTemplate } from '../../services/peerTemplatesApi'
import { useToast } from '../../composables/useToast'
import { useDialog } from '../../composables/useDialog'
import AppTooltip from '@/components/ui/AppTooltip.vue'

const { showToast } = useToast()
const { showConfirm } = useDialog()

// State
const templates = ref([])
const loading = ref(false)
const viewMode = ref('table')
const searchQuery = ref('')
const showModal = ref(false)
const showSimpleModal = ref(false)
const selectedTemplate = ref(null)

// Computed
const stats = computed(() => ({
  system: templates.value.filter(t => t.created_by === 'system').length,
  user: templates.value.filter(t => t.created_by !== 'system').length
}))

// Map a template's tunnel type to a console-kit .pill variant
const tunnelPillClass = (template) => (template.tunnel_type === 'full' ? 'warn' : 'off')

const filteredTemplates = computed(() => {
  if (!searchQuery.value) return templates.value

  const query = searchQuery.value.toLowerCase()
  return templates.value.filter(t =>
    t.template_name?.toLowerCase().includes(query) ||
    t.description?.toLowerCase().includes(query) ||
    t.interface_name?.toLowerCase().includes(query)
  )
})

// Methods
const loadTemplates = async () => {
  loading.value = true
  try {
    const response = await listPeerTemplates()
    templates.value = response.data || []
  } catch (error) {
    console.error('Failed to load templates:', error)
    showToast(tr('Failed to load templates'), 'error')
  } finally {
    loading.value = false
  }
}

const openCreateModal = () => {
  selectedTemplate.value = null
  showModal.value = true
}

const openSimpleCreateModal = () => {
  showSimpleModal.value = true
}

const handleSimpleTemplateCreated = () => {
  showSimpleModal.value = false
  loadTemplates()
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
    title: tr('Delete Template'),
    message: tr('Are you sure you want to delete template "{0}"?', [template.template_name]),
    confirmText: tr('Delete'),
    cancelText: tr('Cancel'),
    danger: true
  })
  if (!confirmed) return

  try {
    await deletePeerTemplate(template.id)
    showToast(tr('Template deleted successfully'), 'success')
    loadTemplates()
  } catch (error) {
    console.error('Failed to delete template:', error)
    showToast(error.response?.data?.message || tr('Failed to delete template'), 'error')
  }
}

// Lifecycle
onMounted(() => {
  loadTemplates()
})
</script>
