<template>
  <TransitionRoot :show="open" as="template">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-gray-900/75 dark:bg-black/80 transition-opacity" />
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
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-white dark:bg-gray-800 text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
              <!-- Header -->
              <div class="bg-white dark:bg-gray-800 px-6 py-4 border-b border-gray-200 dark:border-gray-700">
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <div class="flex-shrink-0 w-10 h-10 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-lg flex items-center justify-center">
                      <ArrowPathRoundedSquareIcon class="w-6 h-6 text-white" />
                    </div>
                    <div>
                      <DialogTitle as="h3" class="text-lg font-semibold text-gray-900 dark:text-white">
                        Change Exit Point
                      </DialogTitle>
                      <p class="text-sm text-gray-500 dark:text-gray-400">
                        Select a new VPN exit point for this peer
                      </p>
                    </div>
                  </div>
                  <button
                    @click="$emit('close')"
                    class="text-gray-400 hover:text-gray-500 dark:hover:text-gray-300"
                  >
                    <XMarkIcon class="h-6 w-6" />
                  </button>
                </div>
              </div>

              <!-- Body -->
              <div class="bg-white dark:bg-gray-800 px-6 py-4">
                <!-- Current Connection Info -->
                <div v-if="connection" class="mb-6 p-4 bg-gray-50 dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700">
                  <div class="flex items-start space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-10 w-10 rounded-full bg-gradient-to-br from-blue-500 to-indigo-600 flex items-center justify-center">
                        <span class="text-sm font-medium text-white">
                          {{ getInitials(connection.peer_name) }}
                        </span>
                      </div>
                    </div>
                    <div class="flex-1 min-w-0">
                      <p class="text-sm font-medium text-gray-900 dark:text-white">
                        {{ connection.peer_name }}
                      </p>
                      <div class="mt-1 flex items-center space-x-2 text-xs text-gray-500 dark:text-gray-400">
                        <MapPinIcon class="h-4 w-4" />
                        <span>{{ connection.client_city }}, {{ connection.client_country_code }}</span>
                      </div>
                      <div class="mt-1 flex items-center space-x-2">
                        <span class="text-xs text-gray-500 dark:text-gray-400">Current Exit:</span>
                        <span class="text-xs font-medium text-blue-600 dark:text-blue-400">
                          {{ connection.exit_peer_name }}
                        </span>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- Exit Point Selection -->
                <div class="space-y-3">
                  <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
                    Select New Exit Point
                  </label>

                  <!-- Loading State -->
                  <div v-if="loadingExitPoints" class="text-center py-8">
                    <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 dark:border-blue-400"></div>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading exit points...</p>
                  </div>

                  <!-- Exit Points List -->
                  <RadioGroup v-else v-model="selectedExitPoint">
                    <div class="space-y-2">
                      <RadioGroupOption
                        v-for="exitPoint in availableExitPoints"
                        :key="exitPoint.namespace"
                        :value="exitPoint"
                        v-slot="{ checked, active }"
                      >
                        <div :class="[
                          checked ? 'border-blue-600 dark:border-blue-400 bg-blue-50 dark:bg-blue-900/20' : 'border-gray-300 dark:border-gray-600',
                          active ? 'ring-2 ring-blue-600 dark:ring-blue-400' : '',
                          'relative flex cursor-pointer rounded-lg border p-4 focus:outline-none transition-colors'
                        ]">
                          <div class="flex flex-1">
                            <div class="flex items-center">
                              <div class="text-sm">
                                <RadioGroupLabel as="div" class="flex items-center space-x-2">
                                  <GlobeAltIcon class="h-5 w-5 text-blue-500 dark:text-blue-400" />
                                  <span :class="[
                                    checked ? 'text-blue-900 dark:text-blue-100 font-semibold' : 'text-gray-900 dark:text-white font-medium'
                                  ]">
                                    {{ exitPoint.name }}
                                  </span>
                                </RadioGroupLabel>
                                <RadioGroupDescription as="div" class="mt-1 flex items-center space-x-4 text-xs">
                                  <span class="text-gray-500 dark:text-gray-400">
                                    {{ exitPoint.city }}, {{ exitPoint.country }}
                                  </span>
                                  <span v-if="exitPoint.latency" :class="[
                                    'inline-flex items-center px-2 py-0.5 rounded-full font-medium',
                                    getLatencyClass(exitPoint.latency)
                                  ]">
                                    {{ exitPoint.latency }}ms
                                  </span>
                                </RadioGroupDescription>
                              </div>
                            </div>
                          </div>
                          <div v-if="checked" class="flex-shrink-0 flex items-center text-blue-600 dark:text-blue-400">
                            <CheckCircleIcon class="h-6 w-6" />
                          </div>
                        </div>
                      </RadioGroupOption>
                    </div>
                  </RadioGroup>

                  <!-- No Exit Points Available -->
                  <div v-if="!loadingExitPoints && availableExitPoints.length === 0" class="text-center py-8">
                    <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">No exit points available</p>
                  </div>
                </div>

                <!-- Warning Message -->
                <div v-if="selectedExitPoint" class="mt-4 p-3 bg-yellow-50 dark:bg-yellow-900/20 border border-yellow-200 dark:border-yellow-800 rounded-lg">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-yellow-600 dark:text-yellow-400 flex-shrink-0" />
                    <div class="ml-3">
                      <p class="text-sm text-yellow-700 dark:text-yellow-300">
                        Changing the exit point will briefly interrupt the peer's connection while routes are updated.
                      </p>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Footer -->
              <div class="bg-gray-50 dark:bg-gray-900 px-6 py-4 flex items-center justify-end space-x-3 border-t border-gray-200 dark:border-gray-700">
                <button
                  type="button"
                  @click="$emit('close')"
                  class="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400 transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="button"
                  @click="handleConfirm"
                  :disabled="!selectedExitPoint || submitting"
                  :class="[
                    'px-4 py-2 text-sm font-medium text-white rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 dark:focus:ring-blue-400 transition-colors',
                    !selectedExitPoint || submitting
                      ? 'bg-gray-400 dark:bg-gray-600 cursor-not-allowed'
                      : 'bg-blue-600 hover:bg-blue-700 dark:bg-blue-500 dark:hover:bg-blue-600'
                  ]"
                >
                  <span v-if="submitting" class="flex items-center">
                    <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
                      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Applying...
                  </span>
                  <span v-else>Change Exit Point</span>
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import {
  Dialog,
  DialogPanel,
  DialogTitle,
  RadioGroup,
  RadioGroupLabel,
  RadioGroupDescription,
  RadioGroupOption,
  TransitionRoot,
  TransitionChild
} from '@headlessui/vue'
import {
  ArrowPathRoundedSquareIcon,
  XMarkIcon,
  GlobeAltIcon,
  MapPinIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { getExitPoints, changeExitPoint } from '@/services/shieldApi'
import { useToast } from '@/composables/useToast'

const props = defineProps({
  open: {
    type: Boolean,
    required: true
  },
  connection: {
    type: Object,
    default: null
  }
})

const emit = defineEmits(['close', 'confirm'])

const { addToast } = useToast()
const selectedExitPoint = ref(null)
const loadingExitPoints = ref(false)
const submitting = ref(false)
const availableExitPoints = ref([])
const errorMessage = ref(null)

async function loadExitPoints() {
  loadingExitPoints.value = true
  errorMessage.value = null

  try {
    const response = await getExitPoints()

    // Filter out current exit point
    availableExitPoints.value = (response.exit_points || []).filter(
      ep => ep.peer_id !== props.connection?.exit_peer_id
    )
  } catch (error) {
    console.error('Failed to load exit points:', error)
    errorMessage.value = error.message || 'Failed to load exit points'
    addToast('Failed to load exit points', 'error')
  } finally {
    loadingExitPoints.value = false
  }
}

function getInitials(peerName) {
  if (!peerName) return '??'
  const parts = peerName.split('-')
  if (parts.length >= 2) {
    return parts[0].substring(0, 2).toUpperCase()
  }
  return peerName.substring(0, 2).toUpperCase()
}

function getLatencyClass(latency) {
  if (latency < 50) return 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
  if (latency < 100) return 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400'
  if (latency < 200) return 'bg-orange-100 text-orange-800 dark:bg-orange-900/30 dark:text-orange-400'
  return 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
}

async function handleConfirm() {
  if (!selectedExitPoint.value || !props.connection) return

  submitting.value = true
  errorMessage.value = null

  try {
    // Call API to change exit point
    await changeExitPoint(props.connection.peer_id, selectedExitPoint.value.peer_id)

    addToast('Exit point change initiated successfully', 'success')

    emit('confirm', {
      connection: props.connection,
      newExitPoint: selectedExitPoint.value
    })

    selectedExitPoint.value = null
  } catch (error) {
    console.error('Failed to change exit point:', error)
    errorMessage.value = error.message || 'Failed to change exit point'
    addToast(errorMessage.value, 'error')
  } finally {
    submitting.value = false
  }
}

// Watch for modal open/close
watch(() => props.open, (isOpen) => {
  if (isOpen) {
    loadExitPoints()
  } else {
    selectedExitPoint.value = null
    errorMessage.value = null
  }
})

// Load exit points on mount if modal is already open
onMounted(() => {
  if (props.open) {
    loadExitPoints()
  }
})
</script>
