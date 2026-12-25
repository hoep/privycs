<template>
  <div class="bg-surface rounded-xl shadow-sm border border-border">
    <!-- Header -->
    <div class="px-6 py-4 border-b border-border">
      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-3">
          <div class="p-2 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
            <GlobeAltIcon class="h-5 w-5 text-warning-600 dark:text-warning-400" />
          </div>
          <div>
            <h3 class="text-lg font-semibold text-text">Assigned Exits</h3>
            <p class="text-sm text-text-secondary">
              {{ assignments.length }} exit{{ assignments.length !== 1 ? 's' : '' }} assigned to this provider interface
            </p>
          </div>
        </div>
        <button
          @click="showAssignModal = true"
          class="inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
        >
          <PlusIcon class="-ml-0.5 h-4 w-4" />
          Assign Exit
        </button>
      </div>
    </div>

    <!-- Assignment List -->
    <div class="divide-y divide-border">
      <div v-if="loading" class="p-8 text-center">
        <div class="animate-spin h-8 w-8 border-4 border-primary-500 border-t-transparent rounded-full mx-auto"></div>
        <p class="mt-2 text-sm text-text-secondary">Loading assignments...</p>
      </div>

      <div v-else-if="assignments.length === 0" class="p-8 text-center">
        <GlobeAltIcon class="h-12 w-12 text-text-tertiary mx-auto mb-3" />
        <h4 class="text-sm font-medium text-text">No exits assigned</h4>
        <p class="text-sm text-text-secondary mt-1">
          Assign WireGuard or OpenVPN exits to route traffic through external providers.
        </p>
        <button
          @click="showAssignModal = true"
          class="mt-4 inline-flex items-center gap-x-1.5 rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
        >
          <PlusIcon class="-ml-0.5 h-4 w-4" />
          Assign First Exit
        </button>
      </div>

      <div
        v-else
        v-for="assignment in assignments"
        :key="assignment.id"
        class="px-6 py-4 hover:bg-surface-secondary transition-colors"
      >
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <!-- VPN Type Icon -->
            <div
              :class="[
                'p-2 rounded-lg',
                assignment.exit_vpn_type === 'wireguard'
                  ? 'bg-primary-100 dark:bg-primary-900/30'
                  : 'bg-success-100 dark:bg-success-900/30'
              ]"
            >
              <component
                :is="assignment.exit_vpn_type === 'wireguard' ? ShieldCheckIcon : GlobeAltIcon"
                :class="[
                  'h-5 w-5',
                  assignment.exit_vpn_type === 'wireguard'
                    ? 'text-primary-600 dark:text-primary-400'
                    : 'text-success-600 dark:text-success-400'
                ]"
              />
            </div>

            <!-- Exit Info -->
            <div>
              <div class="flex items-center space-x-2">
                <span class="font-medium text-text">{{ assignment.exit_name || 'Unknown Exit' }}</span>
                <span
                  :class="[
                    'inline-flex items-center rounded-md px-2 py-1 text-xs font-medium ring-1 ring-inset',
                    assignment.exit_vpn_type === 'wireguard'
                      ? 'bg-primary-50 text-primary-700 ring-primary-600/20 dark:bg-primary-900/20 dark:text-primary-400 dark:ring-primary-400/30'
                      : 'bg-success-50 text-success-700 ring-success-600/20 dark:bg-success-900/20 dark:text-success-400 dark:ring-success-400/30'
                  ]"
                >
                  {{ assignment.exit_vpn_type === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}
                </span>
              </div>
              <div class="flex items-center space-x-4 mt-1 text-sm text-text-secondary">
                <span v-if="assignment.country_code" class="flex items-center space-x-1">
                  <MapPinIcon class="h-4 w-4" />
                  <span>{{ assignment.country_code }}</span>
                </span>
                <span v-if="assignment.endpoint" class="flex items-center space-x-1">
                  <ServerIcon class="h-4 w-4" />
                  <span>{{ assignment.endpoint }}</span>
                </span>
                <span v-if="assignment.latency_ms" class="flex items-center space-x-1">
                  <ClockIcon class="h-4 w-4" />
                  <span>{{ assignment.latency_ms }}ms</span>
                </span>
              </div>
            </div>
          </div>

          <div class="flex items-center space-x-4">
            <!-- Health Status -->
            <span
              :class="[
                'inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium',
                getHealthClass(assignment.health_status)
              ]"
            >
              {{ assignment.health_status || 'unknown' }}
            </span>

            <!-- Priority/Weight -->
            <div class="text-right text-sm">
              <div class="text-text-secondary">Priority: {{ assignment.priority }}</div>
              <div class="text-text-tertiary text-xs">Weight: {{ assignment.weight }}</div>
            </div>

            <!-- Actions -->
            <div class="flex items-center space-x-2">
              <button
                @click="toggleEnabled(assignment)"
                :class="[
                  'p-1.5 rounded-lg transition-colors',
                  assignment.enabled
                    ? 'text-success-600 hover:bg-success-100 dark:hover:bg-success-900/30'
                    : 'text-text-tertiary hover:bg-surface-tertiary'
                ]"
                :title="assignment.enabled ? 'Disable' : 'Enable'"
              >
                <component :is="assignment.enabled ? EyeIcon : EyeSlashIcon" class="h-4 w-4" />
              </button>
              <AppTooltip text="Remove assignment">
              <button
                @click="confirmDelete(assignment)"
                class="p-1.5 rounded-lg text-error-600 hover:bg-error-100 dark:hover:bg-error-900/30 transition-colors"
               
              >
                <TrashIcon class="h-4 w-4" />
              </button>
              </AppTooltip>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Assign Exit Modal -->
    <TransitionRoot as="template" :show="showAssignModal">
      <Dialog as="div" class="relative z-50" @close="showAssignModal = false">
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
              <DialogPanel class="dlg dlg--md">
                <!-- ================= HEADER ================= -->
                <div class="dlg-head">
                  <span class="gi">
                    <GlobeAltIcon class="h-5 w-5" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> ASSIGN EXITS <span class="br">]</span></span>
                    <DialogTitle as="h2">
                      Assign Exit to Provider Interface
                    </DialogTitle>
                    <p class="sub">
                      Select exits to assign to this provider interface. Supports cross-protocol assignment.
                    </p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="showAssignModal = false">
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <!-- ================= BODY ================= -->
                <div class="dlg-body">
                  <!-- Filter -->
                  <div class="flex items-center space-x-4 mb-4">
                    <div class="flex-1">
                      <input
                        v-model="exitFilter"
                        type="text"
                        placeholder="Search exits..."
                        class="inp"
                      />
                    </div>

                    <!-- VPN Type Filter Dropdown -->
                    <Menu as="div" class="relative inline-block">
                      <MenuButton class="sel selbtn">
                        <span class="truncate">{{ vpnTypeFilterLabel }}</span>
                        <ChevronDownIcon class="selchev" aria-hidden="true" />
                      </MenuButton>
                      <transition
                        enter-active-class="transition ease-out duration-100"
                        enter-from-class="transform opacity-0 scale-95"
                        enter-to-class="transform scale-100"
                        leave-active-class="transition ease-in duration-75"
                        leave-from-class="transform scale-100"
                        leave-to-class="transform opacity-0 scale-95"
                      >
                        <MenuItems class="seldrop" style="right:0;left:auto;width:11rem">
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="vpnTypeFilter = 'all'"
                              :class="['selopt', active ? 'selopt-active' : '', vpnTypeFilter === 'all' ? 'selopt-sel' : '']"
                            >
                              <span class="flex items-center gap-2">
                                <Squares2X2Icon class="h-4 w-4" aria-hidden="true" />
                                All Types
                              </span>
                            </button>
                          </MenuItem>
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="vpnTypeFilter = 'wireguard'"
                              :class="['selopt', active ? 'selopt-active' : '', vpnTypeFilter === 'wireguard' ? 'selopt-sel' : '']"
                            >
                              <span class="flex items-center gap-2">
                                <ShieldCheckIcon class="h-4 w-4" aria-hidden="true" />
                                WireGuard
                              </span>
                            </button>
                          </MenuItem>
                          <MenuItem v-slot="{ active }">
                            <button
                              type="button"
                              @click="vpnTypeFilter = 'openvpn'"
                              :class="['selopt', active ? 'selopt-active' : '', vpnTypeFilter === 'openvpn' ? 'selopt-sel' : '']"
                            >
                              <span class="flex items-center gap-2">
                                <GlobeAltIcon class="h-4 w-4" aria-hidden="true" />
                                OpenVPN
                              </span>
                            </button>
                          </MenuItem>
                        </MenuItems>
                      </transition>
                    </Menu>
                  </div>

                  <!-- Available Exits List -->
                  <div class="opt-col">
                    <div
                      v-for="exit in filteredAvailableExits"
                      :key="`${exit.exit_vpn_type}-${exit.exit_id}`"
                      @click="toggleExitSelection(exit)"
                      :class="['ocard', isExitSelected(exit) ? 'sel' : '']"
                      style="padding-left:16px"
                    >
                      <div class="flex items-center justify-between">
                        <div class="flex items-center space-x-3">
                          <AppCheckbox
                            :model-value="isExitSelected(exit)"
                            @update:model-value="toggleExitSelection(exit)"
                            @click.stop
                          />
                          <div
                            :class="[
                              'p-1.5 rounded-lg',
                              exit.exit_vpn_type === 'wireguard'
                                ? 'bg-primary-100 dark:bg-primary-900/30'
                                : 'bg-success-100 dark:bg-success-900/30'
                            ]"
                          >
                            <component
                              :is="exit.exit_vpn_type === 'wireguard' ? ShieldCheckIcon : GlobeAltIcon"
                              :class="[
                                'h-4 w-4',
                                exit.exit_vpn_type === 'wireguard'
                                  ? 'text-primary-600 dark:text-primary-400'
                                  : 'text-success-600 dark:text-success-400'
                              ]"
                            />
                          </div>
                          <div>
                            <h4>{{ exit.exit_name }}</h4>
                            <p class="flex items-center space-x-2 mt-0.5">
                              <span>{{ exit.exit_vpn_type === 'wireguard' ? 'WireGuard' : 'OpenVPN' }}</span>
                              <span v-if="exit.country_code">{{ exit.country_code }}</span>
                              <span v-if="exit.latency_ms">{{ exit.latency_ms }}ms</span>
                            </p>
                          </div>
                        </div>
                        <span
                          :class="[
                            'inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium',
                            getHealthClass(exit.health_status)
                          ]"
                        >
                          {{ exit.health_status || 'unknown' }}
                        </span>
                      </div>
                    </div>

                    <div v-if="filteredAvailableExits.length === 0" class="text-center py-8">
                      <p class="fhint">No available exits found</p>
                    </div>
                  </div>
                </div>

                <!-- ================= FOOTER ================= -->
                <div class="dlg-foot dlg-foot--end">
                  <span class="foot-hint">
                    {{ selectedExits.length }} exit{{ selectedExits.length !== 1 ? 's' : '' }} selected
                  </span>
                  <div class="foot-btns">
                    <button
                      type="button"
                      class="btn btn-ghost"
                      @click="showAssignModal = false"
                    >
                      Cancel
                    </button>
                    <button
                      type="button"
                      class="btn btn-primary"
                      :disabled="selectedExits.length === 0 || assigning"
                      :class="selectedExits.length === 0 || assigning ? 'btn-disabled' : ''"
                      @click="assignSelectedExits"
                    >
                      {{ assigning ? 'Assigning...' : 'Assign Selected' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <ConfirmationModal
      :is-open="deleteConfirmOpen"
      title="Remove exit"
      :message="`Remove exit &quot;${deleteTarget?.exit_name || ''}&quot; from this provider interface?`"
      confirm-text="Remove"
      variant="danger"
      @confirm="executeDelete"
      @cancel="deleteConfirmOpen = false"
    />
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch } from 'vue'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  TransitionRoot,
  TransitionChild,
  Menu,
  MenuButton,
  MenuItems,
  MenuItem
} from '@headlessui/vue'
import {
  GlobeAltIcon,
  ShieldCheckIcon,
  PlusIcon,
  TrashIcon,
  EyeIcon,
  EyeSlashIcon,
  MapPinIcon,
  ServerIcon,
  ClockIcon,
  ChevronDownIcon,
  Squares2X2Icon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import {
  getExitAssignments,
  createExitAssignment,
  updateExitAssignment,
  deleteExitAssignment,
  getAvailableExits
} from '@/services/exitAssignmentApi'

import AppTooltip from '@/components/ui/AppTooltip.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
const props = defineProps({
  interfaceId: {
    type: Number,
    required: true
  },
  vpnType: {
    type: String,
    required: true,
    validator: (v) => ['wireguard', 'openvpn'].includes(v)
  },
  agentId: {
    type: String,
    default: ''
  },
  overlayProviderInterfaceId: {
    type: Number,
    default: null
  }
})

const emit = defineEmits(['updated'])

// State
const loading = ref(true)
const assignments = ref([])
const availableExits = ref([])
const showAssignModal = ref(false)
const exitFilter = ref('')
const vpnTypeFilter = ref('all')
const selectedExits = ref([])
const assigning = ref(false)

// Computed
const vpnTypeFilterLabel = computed(() => {
  switch (vpnTypeFilter.value) {
    case 'wireguard':
      return tr('WireGuard')
    case 'openvpn':
      return tr('OpenVPN')
    default:
      return tr('All Types')
  }
})

const filteredAvailableExits = computed(() => {
  let filtered = availableExits.value


  // Filter out already assigned exits
  const assignedIds = new Set(assignments.value.map(a => `${a.exit_vpn_type}-${a.exit_id}`))
  filtered = filtered.filter(e => !assignedIds.has(`${e.exit_vpn_type}-${e.exit_id}`))

  // Filter out exits from the primary overlay provider (already implicitly available)
  if (props.overlayProviderInterfaceId) {
    filtered = filtered.filter(e => e.interface_id !== props.overlayProviderInterfaceId)
  }

  // Filter by VPN type
  if (vpnTypeFilter.value !== 'all') {
    filtered = filtered.filter(e => e.exit_vpn_type === vpnTypeFilter.value)
  }

  // Filter by search
  if (exitFilter.value) {
    const search = exitFilter.value.toLowerCase()
    filtered = filtered.filter(e =>
      e.exit_name?.toLowerCase().includes(search) ||
      e.country_code?.toLowerCase().includes(search) ||
      e.endpoint?.toLowerCase().includes(search)
    )
  }

  return [...filtered].sort((a, b) =>
    String(a.exit_name || '').localeCompare(String(b.exit_name || ''), undefined, { sensitivity: 'base', numeric: true })
  )
})

// Methods
const loadAssignments = async () => {
  loading.value = true
  try {
    const response = await getExitAssignments(props.interfaceId, props.vpnType)
    assignments.value = response.assignments || []
  } catch (error) {
    console.error('Failed to load assignments:', error)
  } finally {
    loading.value = false
  }
}

const loadAvailableExits = async () => {
  try {
    const response = await getAvailableExits('all', props.agentId)
    availableExits.value = response.exits || []
  } catch (error) {
    console.error('[ExitAssignmentPanel] Failed to load available exits:', error)
  }
}

const isExitSelected = (exit) => {
  return selectedExits.value.some(
    s => s.exit_id === exit.exit_id && s.exit_vpn_type === exit.exit_vpn_type
  )
}

const toggleExitSelection = (exit) => {
  const idx = selectedExits.value.findIndex(
    s => s.exit_id === exit.exit_id && s.exit_vpn_type === exit.exit_vpn_type
  )
  if (idx >= 0) {
    selectedExits.value.splice(idx, 1)
  } else {
    selectedExits.value.push(exit)
  }
}

const assignSelectedExits = async () => {
  assigning.value = true
  try {
    for (const exit of selectedExits.value) {
      await createExitAssignment({
        interface_id: props.interfaceId,
        interface_vpn_type: props.vpnType,
        exit_id: exit.exit_id,
        exit_vpn_type: exit.exit_vpn_type,
        priority: 100,
        weight: 100,
        enabled: true
      })
    }
    showAssignModal.value = false
    selectedExits.value = []
    await loadAssignments()
    emit('updated')
  } catch (error) {
    console.error('Failed to assign exits:', error)
  } finally {
    assigning.value = false
  }
}

const toggleEnabled = async (assignment) => {
  try {
    await updateExitAssignment(assignment.id, { enabled: !assignment.enabled })
    assignment.enabled = !assignment.enabled
    emit('updated')
  } catch (error) {
    console.error('Failed to toggle assignment:', error)
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const deleteConfirmOpen = ref(false)
const deleteTarget = ref(null)
const confirmDelete = (assignment) => {
  deleteTarget.value = assignment
  deleteConfirmOpen.value = true
}
const executeDelete = async () => {
  deleteConfirmOpen.value = false
  const a = deleteTarget.value
  if (!a) return
  try {
    await deleteExitAssignment(a.id)
    await loadAssignments()
    emit('updated')
  } catch (error) {
    console.error('Failed to delete assignment:', error)
  } finally {
    deleteTarget.value = null
  }
}

const getHealthClass = (status) => {
  switch (status?.toLowerCase()) {
    case 'healthy':
      return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
    case 'degraded':
      return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400'
    case 'unhealthy':
      return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-400'
    default:
      return 'bg-surface-secondary text-text-secondary'
  }
}

// Lifecycle
onMounted(() => {
  loadAssignments()
  loadAvailableExits()
})

watch(() => [props.interfaceId, props.vpnType], () => {
  loadAssignments()
})

watch(showAssignModal, (val) => {
  if (val) {
    loadAvailableExits()
    selectedExits.value = []
  }
})
</script>
