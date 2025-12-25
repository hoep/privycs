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
          class="bg-white dark:bg-gray-800 rounded-lg shadow-2xl border border-gray-200 dark:border-gray-700 px-6 py-4 flex items-center space-x-4 max-w-4xl"
        >
          <!-- Selection Info -->
          <div class="flex items-center space-x-3">
            <div class="flex items-center justify-center w-10 h-10 rounded-full bg-primary-100 dark:bg-primary-900/30">
              <CheckCircleIcon class="w-6 h-6 text-primary-600 dark:text-primary-400" />
            </div>
            <div>
              <p class="text-sm font-semibold text-gray-900 dark:text-white">
                {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }} selected
              </p>
              <p class="text-xs text-gray-500 dark:text-gray-400">
                Choose an action below
              </p>
            </div>
          </div>

          <!-- Divider -->
          <div class="h-12 w-px bg-gray-200 dark:bg-gray-700"></div>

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
                class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
                :disabled="processing"
              >
                More Actions
                <ChevronDownIcon class="h-4 w-4 text-gray-400" />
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
                  class="absolute right-0 bottom-full mb-2 w-56 origin-bottom-right rounded-md bg-white dark:bg-gray-800 shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none"
                >
                  <div class="py-1">
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="exportSelectedConfigs"
                        :class="[
                          active ? 'bg-gray-100 dark:bg-gray-700' : '',
                          'group flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300'
                        ]"
                      >
                        <ArrowDownTrayIcon class="mr-3 h-5 w-5 text-gray-400 dark:text-gray-500" />
                        Export Configurations
                      </button>
                    </MenuItem>
                    <MenuItem v-slot="{ active }">
                      <button
                        @click="updateKeepAlive"
                        :class="[
                          active ? 'bg-gray-100 dark:bg-gray-700' : '',
                          'group flex items-center w-full px-4 py-2 text-sm text-gray-700 dark:text-gray-300'
                        ]"
                      >
                        <ClockIcon class="mr-3 h-5 w-5 text-gray-400 dark:text-gray-500" />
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
              class="inline-flex items-center gap-x-1.5 rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-700 dark:text-gray-300 shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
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
          <div class="fixed inset-0 bg-gray-500 bg-opacity-75 dark:bg-gray-900 dark:bg-opacity-75 transition-opacity" />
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
                class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 px-4 pb-4 pt-5 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6"
              >
                <div class="sm:flex sm:items-start">
                  <div class="mx-auto flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-error-100 dark:bg-error-900/30 sm:mx-0 sm:h-10 sm:w-10">
                    <ExclamationTriangleIcon class="h-6 w-6 text-error-600 dark:text-error-400" aria-hidden="true" />
                  </div>
                  <div class="mt-3 text-center sm:ml-4 sm:mt-0 sm:text-left">
                    <DialogTitle as="h3" class="text-base font-semibold leading-6 text-gray-900 dark:text-white">
                      Delete {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}
                    </DialogTitle>
                    <div class="mt-2">
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Are you sure you want to delete these {{ selectedPeers.length }} peer{{ selectedPeers.length !== 1 ? 's' : '' }}? This action cannot be undone.
                      </p>
                      <!-- Progress Indicator -->
                      <div v-if="processing" class="mt-4 space-y-2">
                        <div class="flex items-center justify-between text-xs">
                          <span class="text-gray-600 dark:text-gray-400">Processing...</span>
                          <span class="font-medium text-gray-900 dark:text-white">
                            {{ bulkProgress.processed }} / {{ bulkProgress.total }}
                          </span>
                        </div>
                        <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                          <div
                            class="bg-primary-600 dark:bg-primary-500 h-2 rounded-full transition-all duration-300"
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
                    class="mt-3 inline-flex w-full justify-center rounded-md bg-white dark:bg-gray-700 px-3 py-2 text-sm font-semibold text-gray-900 dark:text-white shadow-sm ring-1 ring-inset ring-gray-300 dark:ring-gray-600 hover:bg-gray-50 dark:hover:bg-gray-600 sm:mt-0 sm:w-auto"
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
        <div class="bg-white dark:bg-gray-800 shadow-lg rounded-lg ring-1 ring-black ring-opacity-5 overflow-hidden">
          <div class="p-4">
            <div class="flex items-start">
              <div class="flex-shrink-0">
                <CheckCircleIcon v-if="bulkResults.success_count > 0" class="h-6 w-6 text-success-400" />
                <XCircleIcon v-else class="h-6 w-6 text-error-400" />
              </div>
              <div class="ml-3 flex-1">
                <p class="text-sm font-medium text-gray-900 dark:text-white">
                  Bulk Operation Complete
                </p>
                <div class="mt-2 text-sm text-gray-500 dark:text-gray-400 space-y-1">
                  <p>Success: {{ bulkResults.success_count }} / {{ bulkResults.total_count }}</p>
                  <p v-if="bulkResults.failure_count > 0" class="text-error-600 dark:text-error-400">
                    Failed: {{ bulkResults.failure_count }}
                  </p>
                  <p class="text-xs">Duration: {{ bulkResults.duration_ms }}ms</p>
                </div>
              </div>
              <div class="ml-4 flex-shrink-0 flex">
                <button
                  @click="showResults = false"
                  class="rounded-md inline-flex text-gray-400 hover:text-gray-500 dark:hover:text-gray-300 focus:outline-none"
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
    alert(`Bulk delete failed: ${error.response?.data?.message || error.message}`)
  } finally {
    processing.value = false
  }
}

const exportSelectedConfigs = () => {
  // TODO: Implement configuration export for selected peers
  alert('Configuration export feature coming soon!')
}

const updateKeepAlive = () => {
  // TODO: Implement bulk keep-alive update
  alert('Bulk keep-alive update feature coming soon!')
}
</script>

<style scoped>
/* Additional styles if needed */
</style>
