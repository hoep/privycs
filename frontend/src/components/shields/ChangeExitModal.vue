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
                <div class="flex items-center space-x-3">
                  <div class="flex-shrink-0 w-10 h-10 bg-gradient-to-br from-info-500 to-secondary-600 rounded-lg flex items-center justify-center">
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
              </div>

              <!-- Body -->
              <div class="bg-white dark:bg-gray-800 px-6 py-4">
                <!-- Current Connection Info -->
                <div v-if="connection" class="mb-6 p-4 bg-gray-50 dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700">
                  <div class="flex items-start space-x-3">
                    <div class="flex-shrink-0">
                      <div class="h-10 w-10 rounded-full bg-gradient-to-br from-info-500 to-secondary-600 flex items-center justify-center">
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
                        <span class="text-xs font-medium text-info-600 dark:text-info-400">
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
                    <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-info-600 dark:border-info-400"></div>
                    <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">Loading exit points...</p>
                  </div>

                  <!-- Exit Points List -->
                  <RadioGroup v-else v-model="selectedExitPoint">
                    <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
                      <RadioGroupOption
                        v-for="exitPoint in topExitPoints"
                        :key="exitPoint.namespace"
                        :value="exitPoint"
                        v-slot="{ checked, active }"
                      >
                        <div :class="[
                          exitPoint.id === connection?.exit_peer_id
                            ? 'border-success-500 dark:border-success-400 bg-success-50 dark:bg-success-900/20'
                            : checked
                              ? 'border-info-600 dark:border-info-400 bg-info-50 dark:bg-info-900/20'
                              : 'border-gray-300 dark:border-gray-600',
                          active ? 'ring-2 ring-info-600 dark:ring-info-400' : '',
                          exitPoint.id === connection?.exit_peer_id ? 'ring-2 ring-success-500 dark:ring-success-400' : '',
                          'relative flex flex-col cursor-pointer rounded-lg border p-2 focus:outline-none transition-colors hover:border-info-400 dark:hover:border-info-500'
                        ]">
                          <!-- Header: Exit Point Name with Status and Current Badge -->
                          <div class="text-center mb-2 flex items-center justify-center gap-1.5">
                            <!-- Online Status Dot -->
                            <span v-if="exitPoint.status === 'online'" class="flex-shrink-0 inline-block h-2 w-2 rounded-full bg-success-500"></span>

                            <!-- Current Badge -->
                            <span v-if="exitPoint.id === connection?.exit_peer_id" class="inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium bg-success-100 text-success-800 dark:bg-success-900/40 dark:text-success-300">
                              Current
                            </span>

                            <!-- Exit Point Name -->
                            <span :class="[
                              exitPoint.id === connection?.exit_peer_id
                                ? 'text-success-900 dark:text-success-100'
                                : checked
                                  ? 'text-info-900 dark:text-info-100'
                                  : 'text-gray-900 dark:text-white',
                              'text-xs font-semibold'
                            ]">
                              {{ exitPoint.peer_name }}
                            </span>
                          </div>

                          <!-- Content: Flag, Location, Latency in one line -->
                          <div class="flex items-center justify-between gap-2">
                            <!-- Left: Flag + Location -->
                            <div class="flex items-center gap-1.5 flex-1 min-w-0">
                              <!-- Country Flag -->
                              <FlagIcon
                                v-if="exitPoint.country_code"
                                :country-code="exitPoint.country_code"
                                size="sm"
                                :show-tooltip="false"
                              />
                              <div v-else class="h-4 w-4 rounded bg-gray-200 dark:bg-gray-700 flex items-center justify-center flex-shrink-0">
                                <GlobeAltIcon class="h-3 w-3 text-gray-500" />
                              </div>

                              <!-- Location -->
                              <span class="text-xs text-gray-600 dark:text-gray-400 truncate">
                                {{ normalizeCity(exitPoint.city) }}
                              </span>
                            </div>

                            <!-- Right: Latency Badge -->
                            <div v-if="exitPoint.avg_latency_ms" :class="[
                              'inline-flex items-center px-1.5 py-0.5 rounded text-xs font-medium flex-shrink-0',
                              getLatencyClass(exitPoint.avg_latency_ms)
                            ]">
                              {{ Math.round(exitPoint.avg_latency_ms) }}ms
                            </div>
                          </div>

                          <!-- Connected Peers Count (if any) -->
                          <div v-if="exitPoint.connected_peers !== undefined && exitPoint.connected_peers > 0" class="mt-1 text-xs text-gray-500 dark:text-gray-400 text-center">
                            {{ exitPoint.connected_peers }} peer{{ exitPoint.connected_peers !== 1 ? 's' : '' }}
                          </div>

                          <!-- Checkmark (smaller) -->
                          <div v-if="checked" class="absolute top-1 right-1 text-info-600 dark:text-info-400">
                            <CheckCircleIcon class="h-4 w-4" />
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
                <div v-if="selectedExitPoint" class="mt-4 p-3 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 rounded-lg">
                  <div class="flex">
                    <ExclamationTriangleIcon class="h-5 w-5 text-warning-600 dark:text-warning-400 flex-shrink-0" />
                    <div class="ml-3">
                      <p class="text-sm text-warning-700 dark:text-warning-300">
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
                      : 'bg-info-600 hover:bg-info-700 dark:bg-info-500 dark:hover:bg-info-600'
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
import { ref, watch, onMounted, computed } from 'vue'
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
import FlagIcon from '@/components/ui/FlagIcon.vue'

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

// City name normalization map (German to English)
const cityNormalizationMap = {
  'Wien': 'Vienna',
  'Muenchen': 'Munich',
  'München': 'Munich',
  'Koeln': 'Cologne',
  'Köln': 'Cologne',
  'Nuernberg': 'Nuremberg',
  'Nürnberg': 'Nuremberg'
}

// Normalize city names to English
function normalizeCity(city) {
  if (!city) return ''
  return cityNormalizationMap[city] || city
}

// Compute top exit points based on country logic
const topExitPoints = computed(() => {
  if (!availableExitPoints.value || availableExitPoints.value.length === 0) {
    return []
  }

  // Get current exit point's country
  const currentExitPoint = availableExitPoints.value.find(ep => ep.id === props.connection?.exit_peer_id)
  const currentCountry = currentExitPoint?.country_code

  // Sort all exit points by latency
  const sortedByLatency = [...availableExitPoints.value].sort((a, b) => {
    const latencyA = a.avg_latency_ms || 999999
    const latencyB = b.avg_latency_ms || 999999
    return latencyA - latencyB
  })

  if (!currentCountry) {
    // No current country, just show top 6 by latency
    return sortedByLatency.slice(0, 6)
  }

  // Filter by current country
  const sameCountryExitPoints = sortedByLatency.filter(ep => ep.country_code === currentCountry)

  if (sameCountryExitPoints.length >= 6) {
    // If 6 or more in same country, show all from that country
    return sameCountryExitPoints
  } else {
    // If less than 6 in same country, add best latency from other countries
    const otherCountryExitPoints = sortedByLatency.filter(ep => ep.country_code !== currentCountry)
    const needed = 6 - sameCountryExitPoints.length
    const combined = [...sameCountryExitPoints, ...otherCountryExitPoints.slice(0, needed)]

    // Sort combined list: current exit point first, then by latency
    return combined.sort((a, b) => {
      if (a.id === props.connection?.exit_peer_id) return -1
      if (b.id === props.connection?.exit_peer_id) return 1

      const latencyA = a.avg_latency_ms || 999999
      const latencyB = b.avg_latency_ms || 999999
      return latencyA - latencyB
    })
  }
})

async function loadExitPoints() {
  loadingExitPoints.value = true
  errorMessage.value = null

  try {
    // Pass peer_id to get exit points filtered by routing policy
    const response = await getExitPoints(props.connection?.peer_id)

    // Keep all exit points (including current one for visual reference)
    availableExitPoints.value = response.exit_points || []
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
  if (latency < 50) return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
  if (latency < 100) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  if (latency < 200) return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
  return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
}

async function handleConfirm() {
  if (!selectedExitPoint.value || !props.connection) return

  submitting.value = true
  errorMessage.value = null

  try {
    // Call API to change exit point
    await changeExitPoint(props.connection.peer_id, selectedExitPoint.value.id)

    addToast('Exit point changed successfully', 'success')

    emit('confirm', {
      connection: props.connection,
      newExitPoint: selectedExitPoint.value
    })

    selectedExitPoint.value = null

    // Close modal after successful change
    emit('close')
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
