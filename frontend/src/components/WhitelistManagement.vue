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
              class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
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

      <!-- Table -->
      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-border text-sm">
          <thead class="bg-surface-secondary/50">
            <tr>
              <th v-if="showAgentColumn" class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('agent_id')" class="group inline-flex">
                  Agent
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'agent_id' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'agent_id' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('cidr_notation')" class="group inline-flex">
                  IP / CIDR
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'cidr_notation' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'cidr_notation' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('whitelist_type')" class="group inline-flex">
                  Type
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'whitelist_type' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'whitelist_type' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-text-secondary uppercase tracking-wider">
                <button @click="sortBy('reason')" class="group inline-flex">
                  Reason
                  <span class="ml-2 flex-none rounded text-text-tertiary group-hover:text-text-secondary">
                    <ChevronDownIcon v-if="sortColumn === 'reason' && sortOrder === 'desc'" class="h-5 w-5" />
                    <ChevronUpIcon v-else-if="sortColumn === 'reason' && sortOrder === 'asc'" class="h-5 w-5" />
                    <ChevronUpDownIcon v-else class="h-5 w-5 invisible group-hover:visible" />
                  </span>
                </button>
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface divide-y divide-border">
            <tr v-if="sortedEntries.length === 0">
              <td :colspan="showAgentColumn ? 5 : 4" class="px-6 py-12 text-center">
                <ShieldCheckIcon class="mx-auto h-12 w-12 text-text-tertiary" />
                <p class="mt-2 text-sm text-text-secondary">No whitelist entries</p>
                <p class="text-xs text-text-tertiary">All whitelist entries will appear here</p>
              </td>
            </tr>
            <tr v-for="entry in sortedEntries" :key="entry.id + '-' + entry.agent_id" class="hover:bg-surface-secondary/50">
              <td v-if="showAgentColumn" class="px-6 py-4 whitespace-nowrap">
                <div class="flex items-center">
                  <div class="flex-shrink-0 h-8 w-8 bg-primary-100 dark:bg-primary-900/30 rounded-lg flex items-center justify-center">
                    <ServerIcon class="h-5 w-5 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="ml-3">
                    <div class="text-sm font-medium text-text">{{ entry.agent_id }}</div>
                  </div>
                </div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <code class="text-sm font-mono text-text">{{ entry.cidr_notation }}</code>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getTypeClass(entry.whitelist_type)" class="px-2 py-1 text-xs font-medium rounded-full">
                  {{ entry.whitelist_type === 'ip' ? 'Single IP' : 'CIDR Subnet' }}
                </span>
              </td>
              <td class="px-6 py-4">
                <div class="text-sm text-text">{{ entry.reason || '—' }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <AppTooltip text="Edit entry">
                <button
                  @click="openEditModal(entry)"
                  class="inline-flex items-center p-2 text-primary-600 hover:text-[var(--teal)] dark:text-primary-400 hover:text-[var(--teal)] hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] rounded-lg transition-colors mr-2"
                 
                >
                  <PencilIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
                <AppTooltip text="Delete entry">
                <button
                  @click="openDeleteModal(entry)"
                  class="inline-flex items-center p-2 text-error-600 hover:text-error-700 dark:text-error-400 dark:hover:text-error-300 hover:bg-error-50 dark:hover:bg-error-900/20 rounded-lg transition-colors"
                 
                >
                  <TrashIcon class="h-4 w-4" />
                </button>
                </AppTooltip>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="sortedEntries.length > 0" class="px-6 py-4 border-t border-border">
        <div class="flex items-center justify-between">
          <span class="text-sm text-text-secondary">
            Showing {{ sortedEntries.length }} whitelist {{ sortedEntries.length === 1 ? 'entry' : 'entries' }}
          </span>
        </div>
      </div>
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="absolute right-0 top-0 pr-4 pt-4">
                  <button
                    type="button"
                    @click="closeEntryModal"
                    class="rounded-md bg-surface text-text-secondary hover:text-text focus:outline-none focus:ring-2 focus:ring-primary-500 focus:ring-offset-2"
                  >
                    <span class="sr-only">Close</span>
                    <XMarkIcon class="h-6 w-6" aria-hidden="true" />
                  </button>
                </div>

                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ShieldCheckIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-xl font-semibold leading-6 text-text">
                      {{ isEditMode ? 'Edit Whitelist Entry' : 'Add Whitelist Entry' }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        {{ isEditMode ? 'Update whitelist entry details.' : 'Whitelist an IP address or CIDR subnet to allow traffic through CrowdSec.' }}
                      </p>
                    </div>
                  </div>
                </div>

                <form @submit.prevent="saveEntry" class="mt-6 space-y-5">
                  <!-- Agent Selector (only for add mode) -->
                  <div v-if="!isEditMode">
                    <label for="agent" class="block text-sm font-medium leading-6 text-text">
                      Target Agent <span class="text-error-500">*</span>
                    </label>
                    <Menu as="div" class="relative mt-2">
                      <MenuButton class="relative w-full cursor-pointer rounded-lg bg-surface py-2.5 pl-4 pr-10 text-left text-text shadow-sm ring-1 ring-inset ring-border focus:outline-none focus:ring-2 focus:ring-success-600 dark:focus:ring-primary-500 sm:text-sm sm:leading-6 hover:ring-border transition-all">
                        <span class="flex items-center">
                          <ServerIcon class="h-5 w-5 flex-shrink-0 text-text-secondary" aria-hidden="true" />
                          <span class="ml-3 block truncate">{{ formData.agent_id || 'Select an agent' }}</span>
                        </span>
                        <span class="pointer-events-none absolute inset-y-0 right-0 ml-3 flex items-center pr-3">
                          <ChevronDownIcon class="h-5 w-5 text-text-tertiary" aria-hidden="true" />
                        </span>
                      </MenuButton>

                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform opacity-100 scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform opacity-100 scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-surface py-1 text-base shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none sm:text-sm">
                          <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
                            <button
                              @click="formData.agent_id = agent.id"
                              type="button"
                              :class="[
                                active ? 'bg-primary-600 text-white' : 'text-text',
                                'relative cursor-pointer select-none py-2.5 pl-3 pr-9 w-full text-left transition-colors'
                              ]"
                            >
                              <div class="flex items-center">
                                <ServerIcon :class="[active ? 'text-white' : 'text-text-secondary', 'h-5 w-5 flex-shrink-0']" aria-hidden="true" />
                                <span :class="[formData.agent_id === agent.id ? 'font-semibold' : 'font-normal', 'ml-3 block truncate']">
                                  {{ agent.id }}
                                </span>
                              </div>

                              <span
                                v-if="formData.agent_id === agent.id"
                                :class="[
                                  active ? 'text-white' : 'text-success-600',
                                  'absolute inset-y-0 right-0 flex items-center pr-4'
                                ]"
                              >
                                <CheckIcon class="h-5 w-5" aria-hidden="true" />
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- IP Address or CIDR Input -->
                  <div>
                    <label for="cidr" class="block text-sm font-medium leading-6 text-text">
                      IP Address or CIDR Subnet <span class="text-error-500">*</span>
                    </label>
                    <div class="mt-2 space-y-2">
                      <input
                        id="cidr"
                        v-model="formData.cidr_notation"
                        type="text"
                        required
                        @input="validateCIDRInput"
                        :disabled="isEditMode"
                        placeholder="e.g., 192.168.1.100 or 192.168.1.0/24"
                        :class="[
                          'block w-full rounded-lg border-0 px-4 py-2.5 text-text shadow-sm ring-1 ring-inset focus:ring-2 focus:ring-inset sm:text-sm sm:leading-6 transition-all disabled:opacity-50 disabled:cursor-not-allowed',
                          validationError
                            ? 'bg-primary-50 dark:bg-primary-900/20 ring-error-300 dark:ring-error-600 focus:ring-error-600 dark:focus:ring-error-500'
                            : 'bg-surface ring-border placeholder:text-text-secondary focus:ring-success-600 dark:focus:ring-primary-500'
                        ]"
                      />
                      <p v-if="validationError" class="text-sm text-primary-600 dark:text-primary-400">
                        {{ validationError }}
                      </p>
                      <p v-else-if="formData.cidr_notation && !validationError" class="text-sm text-primary-600 dark:text-primary-400">
                        Valid {{ cidrValidationStatus === 'cidr' ? 'CIDR subnet' : 'IP address' }}
                      </p>
                      <p class="text-xs text-text-secondary">
                        Enter a single IP (e.g., 192.168.1.100) or CIDR subnet (e.g., 192.168.1.0/24)
                      </p>
                    </div>
                  </div>

                  <!-- Reason Textarea -->
                  <div>
                    <label for="reason" class="block text-sm font-medium leading-6 text-text">
                      Reason (Optional)
                    </label>
                    <div class="mt-2">
                      <textarea
                        id="reason"
                        v-model="formData.reason"
                        rows="3"
                        placeholder="e.g., Trusted internal network, office IP range..."
                        class="block w-full rounded-lg border-0 px-4 py-2.5 text-text bg-surface shadow-sm ring-1 ring-inset ring-border placeholder:text-text-secondary focus:ring-2 focus:ring-inset focus:ring-success-600 dark:focus:ring-primary-500 sm:text-sm sm:leading-6 transition-all"
                      ></textarea>
                    </div>
                  </div>

                  <!-- Action Buttons -->
                  <div class="mt-6 flex flex-col-reverse sm:flex-row sm:justify-end gap-3">
                    <button
                      type="button"
                      @click="closeEntryModal"
                      class="inline-flex w-full justify-center rounded-lg bg-surface px-4 py-2.5 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary sm:w-auto transition-all"
                    >
                      Cancel
                    </button>
                    <button
                      type="submit"
                      :disabled="saving"
                      class="inline-flex w-full justify-center rounded-lg bg-success-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-success-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed transition-all"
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
              <DialogPanel class="relative transform overflow-hidden rounded-xl bg-surface px-4 pb-4 pt-5 text-left shadow-2xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left flex-1">
                    <DialogTitle as="h3" class="text-xl font-semibold leading-6 text-text">
                      Delete Whitelist Entry
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Are you sure you want to delete the whitelist entry for
                        <span class="font-semibold text-text">{{ entryToDelete?.cidr_notation }}</span>
                        on agent
                        <span class="font-semibold text-text">{{ entryToDelete?.agent_id }}</span>?
                        This action cannot be undone.
                      </p>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    @click="confirmDelete"
                    :disabled="deleting"
                    class="inline-flex w-full justify-center rounded-lg bg-error-600 px-4 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-error-500 disabled:opacity-50 sm:w-auto"
                  >
                    {{ deleting ? 'Deleting...' : 'Delete' }}
                  </button>
                  <button
                    @click="showDeleteModal = false; entryToDelete = null"
                    :disabled="deleting"
                    class="mt-3 inline-flex w-full justify-center rounded-lg bg-surface px-4 py-2.5 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-tertiary disabled:opacity-50 sm:mt-0 sm:w-auto"
                  >
                    Cancel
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
  ChevronUpIcon,
  CheckIcon
} from '@heroicons/vue/24/outline'
import { ChevronUpDownIcon } from '@heroicons/vue/20/solid'
import {
  getWhitelistEntries,
  addWhitelistEntry,
  updateWhitelistEntry,
  deleteWhitelistEntry,
  validateIPOrCIDR
} from '../services/whitelistApi'
import { useToast } from '../composables/useToast'
import AppTooltip from '@/components/ui/AppTooltip.vue'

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
        addToast('Error', 'Failed to load whitelist data', 'error')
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
    addToast('Error', 'Failed to load whitelist data', 'error')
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
    validationError.value = 'Please select a target agent'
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
      addToast('Success', 'Whitelist entry updated', 'success')
    } else {
      await addWhitelistEntry(agentId, payload)
      addToast('Success', 'Whitelist entry added', 'success')
    }

    closeEntryModal()
    await loadAllEntries()
  } catch (error) {
    console.error('Failed to save entry:', error)
    addToast('Error', error.message, 'error')
  } finally {
    saving.value = false
  }
}

async function confirmDelete() {
  if (!entryToDelete.value) return

  deleting.value = true
  try {
    await deleteWhitelistEntry(entryToDelete.value.agent_id, entryToDelete.value.id)
    addToast('Success', 'Whitelist entry deleted', 'success')
    showDeleteModal.value = false
    entryToDelete.value = null
    await loadAllEntries()
  } catch (error) {
    console.error('Failed to delete entry:', error)
    addToast('Error', error.message, 'error')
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
  addToast('Exported', `${exportData.entries.length} whitelist entries exported`, 'success')
}

async function importWhitelist(event) {
  const file = event.target.files?.[0]
  if (!file) return

  try {
    const text = await file.text()
    const data = JSON.parse(text)

    if (!data.entries || !Array.isArray(data.entries)) {
      addToast('Import failed', 'Invalid whitelist JSON format (missing entries array)', 'error')
      return
    }

    const agentId = props.agentFilter
    if (!agentId) {
      addToast('Import failed', 'No agent selected for import', 'error')
      return
    }

    let imported = 0
    let skipped = 0
    const existingCIDRs = new Set(allEntries.value.map(e => e.cidr_notation))

    for (const entry of data.entries) {
      if (!entry.cidr_notation) continue
      if (existingCIDRs.has(entry.cidr_notation)) {
        skipped++
        continue
      }
      try {
        await addWhitelistEntry(agentId, {
          cidr_notation: entry.cidr_notation,
          reason: entry.reason || `Imported from ${file.name}`,
        })
        imported++
        existingCIDRs.add(entry.cidr_notation)
      } catch (e) {
        console.error(`Failed to import ${entry.cidr_notation}:`, e)
      }
    }

    addToast('Import complete', `${imported} entries imported, ${skipped} skipped (duplicates)`, 'success')
    await refreshData()
  } catch (e) {
    addToast('Import failed', `Invalid JSON file: ${e.message}`, 'error')
  } finally {
    // Reset file input
    if (fileInput.value) fileInput.value.value = ''
  }
}

// Helpers
function formatTimestamp(timestamp) {
  if (!timestamp) return '—'
  return new Date(timestamp).toLocaleString()
}

function getTypeClass(type) {
  return type === 'ip'
    ? 'bg-info-100 text-info-800 dark:bg-info-900/30 dark:text-info-400'
    : 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400'
}
</script>
