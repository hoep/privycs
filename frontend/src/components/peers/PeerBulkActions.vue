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
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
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
              <DialogPanel
                class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6"
              >
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                      Delete {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Are you sure you want to delete these {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}? This action cannot be undone.
                      </p>
                      <!-- Progress Indicator -->
                      <div v-if="processing" class="mt-4 space-y-2">
                        <div class="flex items-center justify-between text-xs">
                          <span class="text-text-secondary">Processing...</span>
                          <span class="font-medium text-text">
                            {{ bulkProgress.processed }} / {{ bulkProgress.total }}
                          </span>
                        </div>
                        <div class="w-full bg-surface-secondary rounded-full h-2">
                          <div
                            class="bg-primary-600 h-2 rounded-full transition-all duration-300"
                            :style="{ width: `${(bulkProgress.processed / bulkProgress.total) * 100}%` }"
                          ></div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-4 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    @click="executeBulkDelete"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-error-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-error-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                    :disabled="processing"
                  >
                    {{ processing ? 'Deleting...' : 'Delete' }}
                  </button>
                  <button
                    @click="showDeleteConfirmation = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:mt-0 sm:w-auto"
                    :disabled="processing"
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
          <div class="fixed inset-0 bg-black/50 transition-opacity" />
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
              <DialogPanel
                class="modal relative transform overflow-hidden px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md sm:p-6"
              >
                <div>
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                    <ClockIcon class="h-6 w-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:mt-5">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-text">
                      Update Persistent Keep-Alive
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-text-secondary">
                        Set the persistent keep-alive interval for {{ selectedPeers.length }} selected peer{{ selectedPeers.length !== 1 ? 's' : '' }}.
                      </p>
                    </div>
                    <div class="mt-4">
                      <label for="keepalive-value" class="block text-sm font-medium text-text text-left mb-1">
                        Keep-Alive Interval (seconds)
                      </label>
                      <input
                        id="keepalive-value"
                        v-model.number="keepAliveValue"
                        type="number"
                        min="0"
                        max="65535"
                        placeholder="25"
                        class="block w-full rounded-md border-0 py-2 px-3 text-text shadow-sm ring-1 ring-inset ring-border placeholder:text-text-tertiary focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6 bg-surface"
                      />
                      <p class="mt-1 text-xs text-text-tertiary text-left">
                        Set to 0 to disable. Recommended: 25 seconds for NAT traversal.
                      </p>
                    </div>
                  </div>
                </div>
                <!-- Progress Indicator -->
                <div v-if="processing" class="mt-4 space-y-2">
                  <div class="flex items-center justify-between text-xs">
                    <span class="text-text-secondary">Updating peers...</span>
                    <span class="font-medium text-text">
                      {{ bulkProgress.processed }} / {{ bulkProgress.total }}
                    </span>
                  </div>
                  <div class="w-full bg-surface-secondary rounded-full h-2">
                    <div
                      class="bg-primary-600 h-2 rounded-full transition-all duration-300"
                      :style="{ width: `${(bulkProgress.processed / bulkProgress.total) * 100}%` }"
                    ></div>
                  </div>
                </div>
                <div class="mt-5 sm:mt-6 sm:flex sm:flex-row-reverse gap-3">
                  <button
                    @click="executeKeepAliveUpdate"
                    type="button"
                    class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500 sm:w-auto disabled:opacity-50 disabled:cursor-not-allowed"
                    :disabled="processing"
                  >
                    {{ processing ? 'Updating...' : 'Update' }}
                  </button>
                  <button
                    @click="showKeepAliveModal = false"
                    type="button"
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-surface px-3 py-2 text-sm font-semibold text-text shadow-sm ring-1 ring-inset ring-border hover:bg-surface-secondary sm:mt-0 sm:w-auto"
                    :disabled="processing"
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
                <CheckCircleIcon v-if="bulkResults.success_count > 0" class="h-6 w-6 text-success-400" />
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
import axios from 'axios'
import { buildApiUrl } from '@/config/api'
import { useToast } from '@/composables/useToast'
import { useMassDeleteStore } from '@/stores/massDelete'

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
    const token = localStorage.getItem('auth-token')
    const apiUrl = buildApiUrl(`/api/v1/vpn/interfaces/${props.interfaceId}/peers/bulk`)
    const response = await axios.post(
      apiUrl,
      requestData,
      {
        headers: {
          'Authorization': `Bearer ${token}`,
          'Content-Type': 'application/json'
        }
      }
    )

    // Store results
    bulkResults.value = response.data

    // Close confirmation modal
    showDeleteConfirmation.value = false

    // Show results toast
    showResults.value = true
    setTimeout(() => {
      showResults.value = false
    }, 5000)

    // Emit completion event
    emit('bulk-operation-complete', response.data)

    // Clear selection
    clearSelection()

  } catch (error) {
    console.error('Bulk delete failed:', error)
    showToast(`Bulk delete failed: ${error.response?.data?.message || error.message}`, 'error')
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

    const token = localStorage.getItem('auth-token')
    let configs = ''
    let exportedCount = 0

    for (const peer of props.selectedPeers) {
      try {
        const apiUrl = buildApiUrl(`/api/v1/wireguard/peers/${peer.id}/client-config`)
        const response = await axios.get(apiUrl, {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        })

        if (response.data?.config) {
          const peerLabel = peer.peer_name || `Peer ${peer.id}`
          configs += `# --- ${peerLabel} ---\n${response.data.config}\n\n`
          exportedCount++
        }
      } catch (err) {
        console.error(`Failed to export config for peer ${peer.id}:`, err)
      }

      bulkProgress.value.processed++
    }

    if (configs) {
      const blob = new Blob([configs], { type: 'text/plain' })
      const url = URL.createObjectURL(blob)
      const anchor = document.createElement('a')
      anchor.href = url
      anchor.download = `peers-export-${exportedCount}.conf`
      anchor.click()
      URL.revokeObjectURL(url)
      showToast(`Exported configurations for ${exportedCount} peer${exportedCount !== 1 ? 's' : ''}`, 'success')
    } else {
      showToast('No configurations available for the selected peers. Private keys may not be stored.', 'warning')
    }
  } catch (err) {
    console.error('Export failed:', err)
    showToast('Configuration export failed', 'error')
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

    const token = localStorage.getItem('auth-token')
    let totalSuccess = 0
    let totalFailed = 0

    for (const [interfaceId, peerList] of Object.entries(peersByInterface)) {
      try {
        const apiUrl = buildApiUrl(`/api/v1/vpn/interfaces/${interfaceId}/peers/bulk`)
        const response = await axios.post(
          apiUrl,
          { type: 'update', peers: peerList },
          {
            headers: {
              'Authorization': `Bearer ${token}`,
              'Content-Type': 'application/json'
            }
          }
        )
        totalSuccess += response.data?.success_count || peerList.length
        totalFailed += response.data?.failure_count || 0
      } catch (err) {
        console.error(`Bulk keep-alive update failed for interface ${interfaceId}:`, err)
        totalFailed += peerList.length
      }
      bulkProgress.value.processed += peerList.length
    }

    showKeepAliveModal.value = false

    if (totalSuccess > 0) {
      showToast(`Updated keep-alive to ${keepAliveValue.value}s for ${totalSuccess} peer${totalSuccess !== 1 ? 's' : ''}`, 'success')
    }
    if (totalFailed > 0) {
      showToast(`Failed to update ${totalFailed} peer${totalFailed !== 1 ? 's' : ''}`, 'error')
    }

    emit('bulk-operation-complete', { success_count: totalSuccess, failure_count: totalFailed })
    clearSelection()
  } catch (err) {
    console.error('Keep-alive update failed:', err)
    showToast(`Keep-alive update failed: ${err.message}`, 'error')
  } finally {
    processing.value = false
  }
}
</script>

<style scoped>
/* Additional styles if needed */
</style>
