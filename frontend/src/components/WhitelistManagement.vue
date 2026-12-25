<template>
  <div class="space-y-6">
    <!-- Header with Actions -->
    <div class="card">
      <div class="p-6 border-b border-border">
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-lg font-semibold text-text">IP Whitelist</h3>
            <p class="mt-1 text-sm text-text-secondary">Manage whitelisted IP addresses and CIDR subnets for CrowdSec</p>
          </div>
          <div class="flex items-center space-x-3">
            <button
              @click="openAddModal"
              class="btn btn-primary btn-sm"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Add Entry
            </button>

            <!-- Export/Import Menu -->
            <Menu as="div" class="relative">
              <MenuButton class="inline-flex items-center px-4 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors">
                <ArrowsRightLeftIcon class="h-5 w-5 mr-2" />
                Import / Export
              </MenuButton>
              <transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems class="absolute right-0 z-10 mt-2 w-56 origin-top-right rounded-lg bg-surface border border-border shadow-lg">
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="exportWhitelist"
                        :class="[active ? 'bg-surface-hover' : '', 'group flex w-full items-center gap-3 px-4 py-2.5 text-sm text-text']"
                      >
                        <ArrowDownTrayIcon class="h-4 w-4 text-text-secondary" />
                        Export Whitelist (JSON)
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="triggerImport"
                        :class="[active ? 'bg-surface-hover' : '', 'group flex w-full items-center gap-3 px-4 py-2.5 text-sm text-text']"
                      >
                        <ArrowUpTrayIcon class="h-4 w-4 text-text-secondary" />
                        Import Whitelist (JSON)
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </transition>
            </Menu>

            <input
              ref="fileInput"
              type="file"
              accept=".json"
              class="hidden"
              @change="importWhitelist"
            />

            <button
              @click="refreshData"
              :disabled="loading"
              class="inline-flex items-center px-4 py-2 bg-surface border border-border text-text text-sm font-medium rounded-lg hover:bg-surface-tertiary transition-colors"
            >
              <ArrowPathIcon :class="['h-5 w-5 mr-2', loading && 'animate-spin']" />
              Refresh
            </button>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-if="sortedEntries.length === 0" class="empty2">
        <div class="ei"><ShieldCheckIcon /></div>
        <h3>No whitelist entries</h3>
        <p>All whitelist entries will appear here once added.</p>
      </div>

      <!-- Table -->
      <template v-else>
        <div class="overflow-x-auto">
          <table class="tbl">
            <thead>
              <tr>
                <th v-if="showAgentColumn">
                  <button @click="sortBy('agent_id')" class="sorthead">
                    Agent
                    <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="sorticon" />
                    <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="sorticon" />
                    <ChevronUpDownIcon v-else class="sorticon sortable" />
                  </button>
                </th>
                <th>
                  <button @click="sortBy('cidr_notation')" class="sorthead">
                    IP / CIDR
                    <ChevronDownIcon v-if="sortColumn === 'cidr_notation' && sortOrder === 'desc'" class="sorticon" />
                    <ChevronUpIcon v-else-if="sortColumn === 'cidr_notation' && sortOrder === 'asc'" class="sorticon" />
                    <ChevronUpDownIcon v-else class="sorticon sortable" />
                  </button>
                </th>
                <th>
                  <button @click="sortBy('whitelist_type')" class="sorthead">
                    Type
                    <ChevronDownIcon v-if="sortColumn === 'whitelist_type' && sortOrder === 'desc'" class="sorticon" />
                    <ChevronUpIcon v-else-if="sortColumn === 'whitelist_type' && sortOrder === 'asc'" class="sorticon" />
                    <ChevronUpDownIcon v-else class="sorticon sortable" />
                  </button>
                </th>
                <th>
                  <button @click="sortBy('reason')" class="sorthead">
                    Reason
                    <ChevronDownIcon v-if="sortColumn === 'reason' && sortOrder === 'desc'" class="sorticon" />
                    <ChevronUpIcon v-else-if="sortColumn === 'reason' && sortOrder === 'asc'" class="sorticon" />
                    <ChevronUpDownIcon v-else class="sorticon sortable" />
                  </button>
                </th>
                <th style="text-align:right">Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in sortedEntries" :key="entry.id + '-' + entry.agent_id">
                <td v-if="showAgentColumn">
                  <div class="subj">
                    <span class="si"><ServerIcon /></span>
                    <div><b>{{ entry.agent_id }}</b></div>
                  </div>
                </td>
                <td>
                  <span class="ip">{{ entry.cidr_notation }}</span>
                </td>
                <td>
                  <span class="pill" :class="entry.whitelist_type === 'ip' ? 'wl-ip' : 'wl-cidr'">
                    {{ entry.whitelist_type === 'ip' ? 'Single IP' : 'CIDR Subnet' }}
                  </span>
                </td>
                <td>
                  {{ entry.reason || '—' }}
                  <AppTooltip v-if="isAutomatic(entry)" text="Kept up to date by the gateway, so your own sites and clients are never banned">
                    <span class="pill">Automatic</span>
                  </AppTooltip>
                </td>
                <td style="text-align:right">
                  <div class="rowact" style="justify-content:flex-end">
                    <AppTooltip text="Edit entry">
                      <button @click="openEditModal(entry)">
                        <PencilIcon />
                      </button>
                    </AppTooltip>
                    <AppTooltip text="Delete entry">
                      <button class="danger" @click="openDeleteModal(entry)">
                        <TrashIcon />
                      </button>
                    </AppTooltip>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="tbl-tools" style="border-top:1px solid var(--line);border-bottom:0">
          <span class="ip">{{ sortedEntries.length }} {{ sortedEntries.length === 1 ? 'entry' : 'entries' }}</span>
        </div>
      </template>
    </div>

    <!-- Add/Edit Modal -->
    <TransitionRoot :show="showEntryModal" as="template">
      <Dialog as="div" class="relative z-50" @close="closeEntryModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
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
              <DialogPanel class="dlg dlg--sm">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <ShieldCheckIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> CROWDSEC · WHITELIST <span class="br">]</span></span>
                    <DialogTitle as="h3">
                      {{ isEditMode ? 'Edit Whitelist Entry' : 'Add Whitelist Entry' }}
                    </DialogTitle>
                    <p class="sub">
                      {{ isEditMode ? 'Update whitelist entry details.' : 'Whitelist an IP address or CIDR subnet to allow traffic through CrowdSec.' }}
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeEntryModal">
                    <XMarkIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <form @submit.prevent="saveEntry">
                  <div class="dlg-body">
                    <div class="space-y-5">
                      <!-- Agent Selector (only for add mode) -->
                      <div v-if="!isEditMode">
                        <label class="flabel">Target Agent <span class="req">*</span></label>
                        <AppListbox
                          v-model="formData.agent_id"
                          :options="agentOptions"
                          placeholder="Select an agent"
                        />
                      </div>

                      <!-- IP Address or CIDR Input -->
                      <div>
                        <label for="cidr" class="flabel">IP Address or CIDR Subnet <span class="req">*</span></label>
                        <input
                          id="cidr"
                          v-model="formData.cidr_notation"
                          type="text"
                          required
                          @input="validateCIDRInput"
                          :disabled="isEditMode"
                          placeholder="e.g., 192.168.1.100 or 192.168.1.0/24"
                          :class="['inp', 'mono', validationError ? 'inp-err' : '']"
                        />
                        <p v-if="validationError" class="fhint fhint-err">
                          {{ validationError }}
                        </p>
                        <p v-else-if="formData.cidr_notation && !validationError" class="fhint">
                          <span class="teal">Valid {{ cidrValidationStatus === 'cidr' ? 'CIDR subnet' : 'IP address' }}</span>
                        </p>
                        <p class="fhint">
                          Enter a single IP (e.g., 192.168.1.100) or CIDR subnet (e.g., 192.168.1.0/24)
                        </p>
                      </div>

                      <!-- Reason Textarea -->
                      <div>
                        <label for="reason" class="flabel">Reason <span class="opt">(Optional)</span></label>
                        <textarea
                          id="reason"
                          v-model="formData.reason"
                          rows="3"
                          placeholder="e.g., Trusted internal network, office IP range..."
                          class="inp"
                        ></textarea>
                      </div>
                    </div>
                  </div>

                  <!-- ================= FOOTER ================= -->
                  <div class="dlg-foot dlg-foot--end">
                    <div class="foot-btns">
                      <button
                        type="button"
                        @click="closeEntryModal"
                        class="btn btn-ghost"
                      >
                        Cancel
                      </button>
                      <button
                        type="submit"
                        :disabled="saving"
                        :class="['btn', 'btn-primary', saving ? 'btn-disabled' : '']"
                      >
                        <span v-if="!saving" class="flex items-center">
                          <ShieldCheckIcon class="h-5 w-5 mr-2" />
                          {{ isEditMode ? 'Update Entry' : 'Add Entry' }}
                        </span>
                        <span v-else class="flex items-center">
                          <svg class="animate-spin h-5 w-5 mr-2" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                          </svg>
                          {{ isEditMode ? 'Updating...' : 'Adding...' }}
                        </span>
                      </button>
                    </div>
                  </div>
                </form>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot :show="showDeleteModal" as="template">
      <Dialog as="div" class="relative z-50" @close="showDeleteModal = false">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay backdrop-blur-sm transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild>
              <DialogPanel class="dlg dlg--sm">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> CROWDSEC · WHITELIST <span class="br">]</span></span>
                    <DialogTitle as="h3">
                      Delete Whitelist Entry
                    </DialogTitle>
                    <p class="sub">
                      Are you sure you want to delete the whitelist entry for
                      <span class="font-semibold" style="color:var(--fg)">{{ entryToDelete?.cidr_notation }}</span>
                      on agent
                      <span class="font-semibold" style="color:var(--fg)">{{ entryToDelete?.agent_id }}</span>?
                      <template v-if="isAutomatic(entryToDelete)">
                        The gateway added this entry itself and adds it again as long as the address is in use.
                      </template>
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showDeleteModal = false">
                    <XMarkIcon class="h-5 w-5" aria-hidden="true" />
                  </button>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      @click="showDeleteModal = false; entryToDelete = null"
                      :disabled="deleting"
                      class="btn btn-ghost"
                    >
                      Cancel
                    </button>
                    <button
                      @click="confirmDelete"
                      :disabled="deleting"
                      class="btn btn-danger"
                    >
                      {{ deleting ? 'Deleting...' : 'Delete' }}
                    </button>
                  </div>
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
import { originalMessage, tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild, Menu, MenuButton, MenuItem, MenuItems } from '@headlessui/vue'
import {
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowPathIcon,
  ArrowDownTrayIcon,
  ArrowUpTrayIcon,
  ArrowsRightLeftIcon,
  ShieldCheckIcon,
  ServerIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  ChevronDownIcon,
  ChevronUpIcon
} from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon } from '@heroicons/vue/20/solid'
import {
  getWhitelistEntries,
  addWhitelistEntry,
  updateWhitelistEntry,
  deleteWhitelistEntry,
  syncWhitelist,
  validateIPOrCIDR
} from '../services/whitelistApi'
import { useToast } from '../composables/useToast'
import { apiErrorText } from '@/utils/apiErrorText'
import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppListbox from '@/components/ui/AppListbox.vue'

const props = defineProps({
  agents: {
    type: Array,
    required: true
  },
  agentFilter: {
    type: String,
    default: null
  },
  showAgentColumn: {
    type: Boolean,
    default: true
  }
})

const { addToast } = useToast()

const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

const agentOptions = computed(() =>
  sortedAgents.value.map((agent) => ({ value: agent.id, label: agent.id }))
)

// State
const allEntries = ref([])
const loading = ref(false)
const showEntryModal = ref(false)
const showDeleteModal = ref(false)
const isEditMode = ref(false)
const saving = ref(false)
const deleting = ref(false)
const entryToDelete = ref(null)
const validationError = ref('')
const cidrValidationStatus = ref(null) // 'valid', 'invalid', or null

// Sorting
const sortColumn = ref('created_at')
const sortOrder = ref('desc')

const formData = ref({
  agent_id: '',
  cidr_notation: '',
  reason: '',
  whitelist_type: 'cidr'
})

// Lifecycle
onMounted(async () => {
  await loadAllEntries()
})

// Computed
const sortedEntries = computed(() => {
  const entries = [...allEntries.value]

  if (!sortColumn.value) return entries

  return entries.sort((a, b) => {
    let aVal = a[sortColumn.value]
    let bVal = b[sortColumn.value]

    // Handle null/undefined values
    if (aVal === null || aVal === undefined) aVal = ''
    if (bVal === null || bVal === undefined) bVal = ''

    // String comparison
    if (typeof aVal === 'string') {
      aVal = aVal.toLowerCase()
      bVal = bVal.toLowerCase()
    }

    if (sortOrder.value === 'asc') {
      return aVal > bVal ? 1 : aVal < bVal ? -1 : 0
    } else {
      return aVal < bVal ? 1 : aVal > bVal ? -1 : 0
    }
  })
})

// Methods
function sortBy(column) {
  if (sortColumn.value === column) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortColumn.value = column
    sortOrder.value = 'asc'
  }
}

// Written by the gateway itself (own addresses, tunnel peers, VPN clients).
function isAutomatic(entry) {
  return entry?.created_by === 'system'
}

async function loadAllEntries() {
  loading.value = true
  allEntries.value = []

  try {
    // If agentFilter is set, only load for that specific agent
    if (props.agentFilter) {
      try {
        const response = await getWhitelistEntries(props.agentFilter)
        if (response.entries && Array.isArray(response.entries)) {
          allEntries.value = response.entries
        }
      } catch (error) {
        console.error(`Failed to load whitelist for agent ${props.agentFilter}:`, error)
        addToast(tr('Error'), tr('Failed to load whitelist data'), 'error')
      }
    } else {
      // Load entries for all agents
      for (const agent of props.agents) {
        try {
          const response = await getWhitelistEntries(agent.id)
          if (response.entries && Array.isArray(response.entries)) {
            allEntries.value.push(...response.entries)
          }
        } catch (error) {
          console.error(`Failed to load whitelist for agent ${agent.id}:`, error)
        }
      }
    }
  } catch (error) {
    console.error('Failed to load whitelist data:', error)
    addToast(tr('Error'), tr('Failed to load whitelist data'), 'error')
  } finally {
    loading.value = false
  }
}

async function refreshData() {
  await loadAllEntries()
}

// Modal Operations
function openAddModal() {
  isEditMode.value = false
  formData.value = {
    agent_id: props.agentFilter || '',
    cidr_notation: '',
    reason: '',
    whitelist_type: 'cidr'
  }
  validationError.value = ''
  cidrValidationStatus.value = null
  showEntryModal.value = true
}

function openEditModal(entry) {
  isEditMode.value = true
  formData.value = {
    id: entry.id,
    agent_id: entry.agent_id,
    cidr_notation: entry.cidr_notation,
    reason: entry.reason || '',
    whitelist_type: entry.whitelist_type
  }
  validationError.value = ''
  cidrValidationStatus.value = null
  showEntryModal.value = true
}

function closeEntryModal() {
  showEntryModal.value = false
  formData.value = {
    agent_id: '',
    cidr_notation: '',
    reason: '',
    whitelist_type: 'cidr'
  }
  validationError.value = ''
  cidrValidationStatus.value = null
}

// Real-time CIDR validation
function validateCIDRInput() {
  const input = formData.value.cidr_notation.trim()

  // Don't validate empty input
  if (!input) {
    cidrValidationStatus.value = null
    validationError.value = ''
    return
  }

  // Validate IP or CIDR
  const validation = validateIPOrCIDR(input)
  if (validation.valid) {
    cidrValidationStatus.value = validation.type
    validationError.value = ''
  } else {
    cidrValidationStatus.value = 'invalid'
    validationError.value = validation.message
  }
}

function openDeleteModal(entry) {
  entryToDelete.value = entry
  showDeleteModal.value = true
}

// CRUD Operations
async function saveEntry() {
  validationError.value = ''

  // Validate CIDR
  const validation = validateIPOrCIDR(formData.value.cidr_notation)
  if (!validation.valid) {
    validationError.value = validation.message
    return
  }

  // Validate agent selection for add mode
  if (!isEditMode.value && !formData.value.agent_id) {
    validationError.value = tr('Please select a target agent')
    return
  }

  saving.value = true
  try {
    const payload = {
      cidr_notation: formData.value.cidr_notation.trim(),
      whitelist_type: validation.type,
      reason: formData.value.reason.trim() || null
    }

    const agentId = isEditMode.value ? formData.value.agent_id : formData.value.agent_id

    if (isEditMode.value) {
      await updateWhitelistEntry(agentId, formData.value.id, payload)
      addToast(tr('Success'), tr('Whitelist entry updated'), 'success')
    } else {
      await addWhitelistEntry(agentId, payload)
      addToast(tr('Success'), tr('Whitelist entry added'), 'success')
    }

    closeEntryModal()
    await loadAllEntries()
  } catch (error) {
    console.error('Failed to save entry:', error)
    addToast(tr('Error'), apiErrorText(error), 'error')
    // Stored without the site having taken it over: a second try would add it again.
    if (/NOT applied/.test(originalMessage(error))) closeEntryModal()
    await loadAllEntries()
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  if (!entryToDelete.value) return

  deleting.value = true
  try {
    await deleteWhitelistEntry(entryToDelete.value.agent_id, entryToDelete.value.id)
    addToast(tr('Success'), tr('Whitelist entry deleted'), 'success')
    showDeleteModal.value = false
    entryToDelete.value = null
    await loadAllEntries()
  } catch (error) {
    console.error('Failed to delete entry:', error)
    addToast(tr('Error'), apiErrorText(error), 'error')
    await loadAllEntries()
    if (!allEntries.value.some(entry => entry.id === entryToDelete.value?.id)) {
      showDeleteModal.value = false
      entryToDelete.value = null
    }
  } finally {
    deleting.value = false
  }
}

// Export/Import
const fileInput = ref(null)

function triggerImport() {
  fileInput.value?.click()
}

function exportWhitelist() {
  const exportData = {
    version: '1.0',
    exported_at: new Date().toISOString(),
    agent_id: props.agentFilter || 'all',
    entries: sortedEntries.value.map(e => ({
      cidr_notation: e.cidr_notation,
      whitelist_type: e.whitelist_type,
      reason: e.reason || '',
      is_active: e.is_active,
    }))
  }
  const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `whitelist-${props.agentFilter || 'all'}-${new Date().toISOString().slice(0, 10)}.json`
  a.click()
  URL.revokeObjectURL(url)
  addToast(tr('Exported'), tr('{0} whitelist entries exported', [exportData.entries.length]), 'success')
}

async function importWhitelist(event) {
  const file = event.target.files?.[0]
  if (!file) return

  try {
    const text = await file.text()
    const data = JSON.parse(text)

    if (!data.entries || !Array.isArray(data.entries)) {
      addToast(tr('Import failed'), tr('Invalid whitelist JSON format (missing entries array)'), 'error')
      return
    }

    const agentId = props.agentFilter
    if (!agentId) {
      addToast(tr('Import failed'), tr('No agent selected for import'), 'error')
      return
    }

    let imported = 0
    let skipped = 0
    const failed = []
    const existingCIDRs = new Set(allEntries.value.map(e => e.cidr_notation))

    for (const entry of data.entries) {
      const cidr = typeof entry?.cidr_notation === 'string' ? entry.cidr_notation.trim() : ''
      if (!validateIPOrCIDR(cidr).valid) {
        failed.push(cidr || tr('(entry without address)'))
        continue
      }
      if (existingCIDRs.has(cidr)) {
        skipped++
        continue
      }
      try {
        await addWhitelistEntry(agentId, {
          cidr_notation: cidr,
          reason: entry.reason || `Imported from ${file.name}`,
          defer_sync: true,
        })
        imported++
        existingCIDRs.add(cidr)
      } catch (e) {
        console.error(`Failed to import ${cidr}:`, e)
        failed.push(cidr)
      }
    }

    const summary = [tr('{0} imported', [imported]), tr('{0} already there', [skipped])]
    let applied = true
    if (imported > 0) {
      try {
        await syncWhitelist(agentId)
      } catch (e) {
        console.error('Failed to apply the imported whitelist:', e)
        applied = false
        summary.push(tr('not yet active: the site did not take the whitelist over'))
      }
    }
    if (failed.length > 0) {
      const more = failed.length > 5 ? tr(' and {0} more', [failed.length - 5]) : ''
      summary.push(`${tr('{0} failed', [failed.length])}: ${failed.slice(0, 5).join(', ')}${more}`)
    }
    const incomplete = failed.length > 0 || !applied
    addToast(incomplete ? tr('Import incomplete') : tr('Import complete'), summary.join(', '), incomplete ? 'warning' : 'success')
    await refreshData()
  } catch (e) {
    addToast(tr('Import failed'), tr('Invalid JSON file: {0}', [e.message]), 'error')
  } finally {
    // Reset file input
    if (fileInput.value) fileInput.value.value = ''
  }
}

// Helpers
function formatTimestamp(timestamp) {
  if (!timestamp) return '—'
  return showDateTime(timestamp)
}

function getTypeClass(type) {
  return type === 'ip'
    ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
    : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400'
}
</script>

<style scoped>
/* Sortable column headers (matches console table sort affordance) */
.sorthead{display:inline-flex;align-items:center;gap:6px;font-family:var(--mono);font-size:10.5px;letter-spacing:.06em;text-transform:uppercase;color:var(--fg-4);font-weight:500;background:transparent;border:0;cursor:pointer;padding:0}
.sorthead:hover{color:var(--fg-2)}
.sorticon{width:14px;height:14px;color:var(--fg-4)}
.sorticon.sortable{visibility:hidden}
.sorthead:hover .sorticon.sortable{visibility:visible}

/* Agent subject cell */
.subj{display:flex;align-items:center;gap:12px}
.subj .si{width:32px;height:32px;border-radius:9px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.subj .si svg{width:17px;height:17px}
.subj b{font-size:13.5px;font-weight:600;color:var(--fg);display:block}

/* Whitelist type pills (token-tinted) */
.pill.wl-ip{color:rgb(var(--color-info-500));background:rgba(59,130,246,.12);border:1px solid rgba(59,130,246,.28)}
.pill.wl-cidr{color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal)}

/* Destructive row-action button */
.rowact button.danger:hover{border-color:rgba(238,66,61,.4);color:var(--danger-fg)}
</style>
