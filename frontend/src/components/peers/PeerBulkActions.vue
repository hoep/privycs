<template>
  <div class="bulk-actions-container">
    <!-- Bulk Actions Bar (shown when peers are selected) -->
    <Transition
      enter-active-class="transition ease-out duration-200"
      enter-from-class="opacity-0 translate-y-1"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition ease-in duration-150"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 translate-y-1"
    >
      <div
        v-if="selectedPeers.length > 0"
        class="fixed bottom-6 left-1/2 transform -translate-x-1/2 z-50"
      >
        <div
          class="card rounded-lg shadow-2xl px-6 py-4 flex items-center space-x-4 max-w-4xl"
        >
          <!-- Selection Info -->
          <div class="flex items-center space-x-3">
            <div class="flex items-center justify-center w-10 h-10 rounded-full bg-primary-100 dark:bg-primary-900/30">
              <CheckCircleIcon class="w-6 h-6 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <p class="text-sm font-semibold text-text">
                {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }} selected
              </p>
              <p class="text-xs text-text-secondary">
                Choose an action below
              </p>
            </div>
          </div>

          <!-- Divider -->
          <div class="h-12 w-px bg-border"></div>

          <!-- Action Buttons -->
          <div class="flex items-center space-x-2">
            <!-- Delete Button -->
            <button
              @click="confirmBulkDelete"
              type="button"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-error-600 transition-colors"
              :disabled="processing"
            >
              <TrashIcon class="h-4 w-4" />
              Delete
            </button>

            <!-- More Actions Menu -->
            <Menu as="div" class="relative">
              <MenuButton
                class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary transition-colors"
                :disabled="processing"
              >
                More Actions
                <ChevronDownIcon class="h-4 w-4 text-text-tertiary" />
              </MenuButton>
              <Transition
                enter-active-class="transition ease-out duration-100"
                enter-from-class="transform opacity-0 scale-95"
                enter-to-class="transform opacity-100 scale-100"
                leave-active-class="transition ease-in duration-75"
                leave-from-class="transform opacity-100 scale-100"
                leave-to-class="transform opacity-0 scale-95"
              >
                <MenuItems
                  class="absolute right-0 bottom-full mb-2 w-56 origin-bottom-right rounded-md bg-surface shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
                >
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="exportSelectedConfigs"
                        :class="[
                          active ? 'bg-surface-secondary' : '',
                          'group flex items-center w-full px-4 py-2 text-sm text-text'
                        ]"
                      >
                        <ArrowDownTrayIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Export Configurations
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="updateKeepAlive"
                        :class="[
                          active ? 'bg-surface-secondary' : '',
                          'group flex items-center w-full px-4 py-2 text-sm text-text'
                        ]"
                      >
                        <ClockIcon class="mr-3 h-5 w-5 text-text-secondary" />
                        Update Keep-Alive
                      </button>
                    </MenuItem>
                  </div>
                </MenuItems>
              </Transition>
            </Menu>

            <!-- Clear Selection -->
            <button
              @click="clearSelection"
              type="button"
              class="inline-flex items-center gap-x-1.5 rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary transition-colors"
            >
              <XMarkIcon class="h-4 w-4" />
              Clear
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Delete Confirmation Modal -->
    <TransitionRoot as="template" :show="showDeleteConfirmation">
      <Dialog as="div" class="relative z-50" @close="showDeleteConfirmation = false">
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
                <div class="dlg-head">
                  <span class="gi">
                    <ExclamationTriangleIcon class="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> DELETE PEERS <span class="br">]</span></span>
                    <DialogTitle as="h2">
                      Delete {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}
                    </DialogTitle>
                    <p class="sub">This action cannot be undone.</p>
                  </div>
                  <button
                    type="button"
                    class="x"
                    aria-label="Close"
                    @click="showDeleteConfirmation = false"
                  >
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <div class="dlg-body">
                  <p style="font-size:14px;color:var(--fg-2);line-height:1.5;margin:0">
                    Are you sure you want to delete these {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}? This action cannot be undone.
                  </p>
                  <!-- Progress Indicator -->
                  <div v-if="processing" class="mt-4 space-y-2">
                    <div class="flex items-center justify-between txt-xs">
                      <span class="text-text-secondary">Processing...</span>
                      <span class="font-medium text-text">
                        {{ bulkProgress.processed }} / {{ bulkProgress.total }}
                      </span>
                    </div>
                    <div class="w-full bg-surface-secondary rounded-full h-2">
                      <div
                        class="h-2 rounded-full transition-all duration-300"
                        style="background:var(--teal)"
                        :style="{ width: `${(bulkProgress.processed / bulkProgress.total) * 100}%` }"
                      ></div>
                    </div>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      @click="showDeleteConfirmation = false"
                      type="button"
                      class="btn btn-ghost"
                      :disabled="processing"
                    >
                      Cancel
                    </button>
                    <button
                      @click="executeBulkDelete"
                      type="button"
                      class="btn btn-primary"
                      :disabled="processing"
                    >
                      {{ processing ? 'Deleting...' : 'Delete' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Keep-Alive Update Modal -->
    <TransitionRoot as="template" :show="showKeepAliveModal">
      <Dialog as="div" class="relative z-50" @close="showKeepAliveModal = false">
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
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi">
                    <ClockIcon class="h-5 w-5" aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> KEEP-ALIVE <span class="br">]</span></span>
                    <DialogTitle as="h2">
                      Update Persistent Keep-Alive
                    </DialogTitle>
                    <p class="sub">
                      Set the persistent keep-alive interval for {{ selectedPeers.length }} selected peer{{ selectedPeers.length !== 1 ? 's' : '' }}.
                    </p>
                  </div>
                  <button
                    type="button"
                    class="x"
                    aria-label="Close"
                    @click="showKeepAliveModal = false"
                  >
                    <XMarkIcon class="h-5 w-5" />
                  </button>
                </div>

                <div class="dlg-body">
                  <div>
                    <label for="keepalive-value" class="flabel">
                      Keep-Alive Interval (seconds)
                    </label>
                    <NumberInput
                      v-model="keepAliveValue"
                      :min="0"
                      :max="65535"
                      placeholder="25"
                    />
                    <p class="fhint">
                      Set to 0 to disable. Recommended: 25 seconds for NAT traversal.
                    </p>
                  </div>
                  <!-- Progress Indicator -->
                  <div v-if="processing" class="mt-4 space-y-2">
                    <div class="flex items-center justify-between txt-xs">
                      <span class="text-text-secondary">Updating peers...</span>
                      <span class="font-medium text-text">
                        {{ bulkProgress.processed }} / {{ bulkProgress.total }}
                      </span>
                    </div>
                    <div class="w-full bg-surface-secondary rounded-full h-2">
                      <div
                        class="h-2 rounded-full transition-all duration-300"
                        style="background:var(--teal)"
                        :style="{ width: `${(bulkProgress.processed / bulkProgress.total) * 100}%` }"
                      ></div>
                    </div>
                  </div>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button
                      @click="showKeepAliveModal = false"
                      type="button"
                      class="btn btn-ghost"
                      :disabled="processing"
                    >
                      Cancel
                    </button>
                    <button
                      @click="executeKeepAliveUpdate"
                      type="button"
                      class="btn btn-primary"
                      :disabled="processing"
                    >
                      {{ processing ? 'Updating...' : 'Update' }}
                    </button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <!-- Results Summary Toast -->
    <TransitionRoot
      :show="showResults"
      as="template"
      enter="transform ease-out duration-300 transition"
      enter-from="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-2"
      enter-to="translate-y-0 opacity-100 sm:translate-x-0"
      leave="transition ease-in duration-100"
      leave-from="opacity-100"
      leave-to="opacity-0"
    >
      <div class="fixed bottom-6 right-6 z-50 w-96">
        <div class="card shadow-lg rounded-lg ring-1 ring-black ring-opacity-5 overflow-hidden">
          <div class="p-4">
            <div class="flex items-start">
              <div class="flex-shrink-0">
                <CheckCircleIcon v-if="bulkResults.failure_count === 0" class="h-6 w-6 text-success-400" />
                <XCircleIcon v-else class="h-6 w-6 text-error-400" />
              </div>
              <div class="ml-3 flex-1">
                <p class="text-sm font-medium text-text">
                  Bulk Operation Complete
                </p>
                <div class="mt-2 text-sm text-text-secondary space-y-1">
                  <p>Success: {{ bulkResults.success_count }} / {{ bulkResults.total_count }}</p>
                  <p v-if="bulkResults.failure_count > 0" class="text-primary-600 dark:text-primary-400">
                    Failed: {{ bulkResults.failure_count }}
                  </p>
                  <p v-for="f in failures" :key="f.peer_id" class="text-xs">
                    {{ f.peer_name || `Peer ${f.peer_id}` }}: {{ f.error }}
                  </p>
                  <p class="text-xs">Duration: {{ bulkResults.duration_ms }}ms</p>
                </div>
              </div>
              <div class="ml-4 flex-shrink-0 flex">
                <button
                  @click="showResults = false"
                  class="rounded-md inline-flex text-text-tertiary hover:text-text focus:outline-none"
                >
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </TransitionRoot>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed } from 'vue'
import { Menu, MenuButton, MenuItem, MenuItems, Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue'
import {
  CheckCircleIcon,
  TrashIcon,
  ChevronDownIcon,
  XMarkIcon,
  ExclamationTriangleIcon,
  ArrowDownTrayIcon,
  ClockIcon,
  XCircleIcon
} from '@heroicons/vue/24/outline'
import NumberInput from '@/components/ui/NumberInput.vue'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'
import { useMassDeleteStore } from '@/stores/massDelete'
import { downloadConfig, peerConfigText } from '@/utils/wireguardConfigGenerator'

const { showToast } = useToast()
const massDeleteStore = useMassDeleteStore()

const props = defineProps({
  selectedPeers: {
    type: Array,
    default: () => []
  },
  interfaceId: {
    type: Number,
    required: true
  }
})

const emit = defineEmits(['clear-selection', 'bulk-operation-complete'])

// State
const processing = ref(false)
const showDeleteConfirmation = ref(false)
const showKeepAliveModal = ref(false)
const keepAliveValue = ref(25)
const showResults = ref(false)
const bulkProgress = ref({
  total: 0,
  processed: 0
})
const bulkResults = ref({
  total_count: 0,
  success_count: 0,
  failure_count: 0,
  duration_ms: 0
})

const failures = computed(() => (bulkResults.value.results || []).filter(r => !r.success))

const showSummary = (response) => {
  bulkResults.value = response
  showResults.value = true
  // Failures stay until they are closed: they name what is left to do.
  if (!response.failure_count) {
    setTimeout(() => {
      showResults.value = false
    }, 5000)
  }
}

// Methods
const clearSelection = () => {
  emit('clear-selection')
}

const confirmBulkDelete = () => {
  showDeleteConfirmation.value = true
}

const executeBulkDelete = async () => {
  try {
    processing.value = true
    bulkProgress.value = {
      total: props.selectedPeers.length,
      processed: 0
    }

    // Start global mass delete indicator (shows in header on all pages)
    massDeleteStore.startOperation(props.selectedPeers.length, 'peers')

    // Build bulk operation request
    const requestData = {
      type: 'remove',
      peers: props.selectedPeers.map(peer => ({
        id: peer.id
      }))
    }

    // Execute bulk delete
    const response = await apiRequest(`/api/v1/vpn/interfaces/${props.interfaceId}/peers/bulk`, {
      method: 'POST',
      data: requestData
    })

    if (response.failure_count) massDeleteStore.reset()
    else massDeleteStore.setProgress(props.selectedPeers.length)

    // Close confirmation modal
    showDeleteConfirmation.value = false
    showSummary(response)

    // Emit completion event
    emit('bulk-operation-complete', response)

    // Clear selection
    clearSelection()

  } catch (error) {
    console.error('Bulk delete failed:', error)
    showToast(tr('Bulk delete failed: {0}', [error.message]), 'error')
    // Reset global indicator on error
    massDeleteStore.reset()
  } finally {
    processing.value = false
  }
}

const exportSelectedConfigs = async () => {
  if (props.selectedPeers.length === 0) return

  try {
    processing.value = true
    bulkProgress.value = {
      total: props.selectedPeers.length,
      processed: 0
    }

    let exportedCount = 0
    const names = new Set()

    for (const peer of props.selectedPeers) {
      try {
        const response = await apiRequest(`/api/v1/wireguard/peers/${peer.id}/client-config`)

        if (response?.config?.peer_private_key) {
          // One file per peer: a client imports one tunnel per file.
          let name = (peer.peer_name || `peer-${peer.id}`).replace(/[^\w.-]+/g, '_')
          if (names.has(name)) name += `-${peer.id}`
          names.add(name)
          downloadConfig(peerConfigText(response.config, 'windows'), `${name}.conf`)
          exportedCount++
        }
      } catch (err) {
        console.error(`Failed to export config for peer ${peer.id}:`, err)
      }

      bulkProgress.value.processed++
    }

    const missing = props.selectedPeers.length - exportedCount
    if (exportedCount) {
      showToast(tr('Exported configurations for {0} peer{1}', [exportedCount, exportedCount !== 1 ? 's' : '']), 'success')
    }
    if (missing) {
      showToast(tr('No configuration for {0} peer{1}: the private key is not stored', [missing, missing !== 1 ? 's' : '']), 'warning')
    }
  } catch (err) {
    console.error('Export failed:', err)
    showToast(tr('Configuration export failed'), 'error')
  } finally {
    processing.value = false
  }
}

const updateKeepAlive = () => {
  keepAliveValue.value = 25
  showKeepAliveModal.value = true
}

const executeKeepAliveUpdate = async () => {
  if (props.selectedPeers.length === 0) return

  try {
    processing.value = true
    bulkProgress.value = {
      total: props.selectedPeers.length,
      processed: 0
    }

    // Group peers by interface_id for the bulk API
    const peersByInterface = {}
    for (const peer of props.selectedPeers) {
      const ifId = peer.interface_id || props.interfaceId
      if (!peersByInterface[ifId]) peersByInterface[ifId] = []
      peersByInterface[ifId].push({
        id: peer.id,
        persistent_keepalive: keepAliveValue.value
      })
    }

    const total = { total_count: 0, success_count: 0, failure_count: 0, duration_ms: 0, results: [] }

    for (const [interfaceId, peerList] of Object.entries(peersByInterface)) {
      total.total_count += peerList.length
      try {
        const response = await apiRequest(`/api/v1/vpn/interfaces/${interfaceId}/peers/bulk`, {
          method: 'POST',
          data: { type: 'update', peers: peerList }
        })
        total.success_count += response.success_count
        total.failure_count += response.failure_count
        total.duration_ms += response.duration_ms
        total.results.push(...(response.results || []))
      } catch (err) {
        console.error(`Bulk keep-alive update failed for interface ${interfaceId}:`, err)
        total.failure_count += peerList.length
        total.results.push(...peerList.map(p => ({ peer_id: p.id, success: false, error: err.message })))
      }
      bulkProgress.value.processed += peerList.length
    }

    showKeepAliveModal.value = false
    showSummary(total)

    emit('bulk-operation-complete', total)
    clearSelection()
  } catch (err) {
    console.error('Keep-alive update failed:', err)
    showToast(tr('Keep-alive update failed: {0}', [err.message]), 'error')
  } finally {
    processing.value = false
  }
}
</script>

<style scoped>
/* Additional styles if needed */
</style>
