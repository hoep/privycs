<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">Configuration Drift History</h2>
      <p class="text-gray-600 dark:text-gray-400">
        Complete audit trail of all configuration drifts including resolved items
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-info-600"></div>
      <p class="mt-4 text-text-secondary">Loading drift history...</p>
    </div>

    <!-- No History State -->
    <div v-else-if="driftHistory.length === 0" class="text-center py-12">
      <ClockIcon class="mx-auto h-16 w-16 text-gray-400" />
      <h3 class="mt-4 text-xl font-medium text-gray-900 dark:text-white">No Drift History</h3>
      <p class="mt-2 text-text-secondary">
        No configuration drifts have been detected yet
      </p>
    </div>

    <!-- Drift History Table -->
    <div v-else class="space-y-4">
      <!-- Summary Stats -->
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-4 border border-primary-200 dark:border-primary-800">
          <div class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ driftHistory.length }}</div>
          <div class="text-sm text-primary-700 dark:text-primary-300">Total Drifts</div>
        </div>
        <div class="bg-success-50 dark:bg-success-900/20 rounded-lg p-4 border border-success-200 dark:border-success-800">
          <div class="text-2xl font-bold text-success-600 dark:text-success-400">{{ resolvedCount }}</div>
          <div class="text-sm text-success-700 dark:text-success-300">Resolved</div>
        </div>
        <div class="bg-warning-50 dark:bg-warning-900/20 rounded-lg p-4 border border-warning-200 dark:border-warning-800">
          <div class="text-2xl font-bold text-warning-600 dark:text-warning-400">{{ activeCount }}</div>
          <div class="text-sm text-warning-700 dark:text-warning-300">Active</div>
        </div>
        <div class="bg-secondary-50 dark:bg-secondary-900/20 rounded-lg p-4 border border-secondary-200 dark:border-secondary-800">
          <div class="text-2xl font-bold text-secondary-600 dark:text-secondary-400">{{ autoResolvedCount }}</div>
          <div class="text-sm text-secondary-700 dark:text-secondary-300">Auto-Resolved</div>
        </div>
      </div>

      <!-- Filter Controls -->
      <div class="flex items-center justify-between mb-4">
        <div class="flex items-center space-x-4">
          <label class="flex items-center space-x-2">
            <input
              type="checkbox"
              v-model="showResolved"
              class="rounded border-gray-300 text-info-600 focus:ring-info-500"
            />
            <span class="text-sm text-gray-700 dark:text-gray-300">Show Resolved</span>
          </label>
          <label class="flex items-center space-x-2">
            <input
              type="checkbox"
              v-model="showActive"
              class="rounded border-gray-300 text-info-600 focus:ring-info-500"
            />
            <span class="text-sm text-gray-700 dark:text-gray-300">Show Active</span>
          </label>
        </div>
        <button
          @click="refreshHistory"
          class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
        >
          <ArrowPathIcon class="h-5 w-5 mr-2" />
          Refresh
        </button>
      </div>

      <!-- History Table -->
      <div class="overflow-x-auto border border-gray-200 dark:border-gray-700 rounded-lg">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900">
            <tr>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Status
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Type
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Resource
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Path
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Detected
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Resolved
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Resolution
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr
              v-for="drift in filteredDriftHistory"
              :key="drift.id"
              class="hover:bg-gray-50 dark:hover:bg-gray-900 transition-colors"
            >
              <!-- Status Badge -->
              <td class="px-4 py-3 whitespace-nowrap">
                <span
                  :class="[
                    'inline-flex items-center px-2 py-1 rounded text-xs font-semibold',
                    drift.resolved_at
                      ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
                      : 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
                  ]"
                >
                  {{ drift.resolved_at ? 'Resolved' : 'Active' }}
                </span>
              </td>

              <!-- Drift Type -->
              <td class="px-4 py-3 whitespace-nowrap">
                <span
                  :class="[
                    'inline-flex items-center px-2 py-1 rounded text-xs font-semibold',
                    drift.drift_type === 'modified' ? 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200' :
                    drift.drift_type === 'added' ? 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200' :
                    'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
                  ]"
                >
                  {{ drift.drift_type }}
                </span>
              </td>

              <!-- Resource Type -->
              <td class="px-4 py-3 text-sm text-gray-900 dark:text-white whitespace-nowrap">
                {{ drift.resource_type }}
              </td>

              <!-- Resource Path -->
              <td class="px-4 py-3 text-sm text-gray-600 dark:text-gray-400 max-w-xs truncate">
                {{ drift.resource_path }}
              </td>

              <!-- Detected At -->
              <td class="px-4 py-3 text-sm text-gray-600 dark:text-gray-400 whitespace-nowrap">
                {{ formatDate(drift.detected_at) }}
              </td>

              <!-- Resolved At -->
              <td class="px-4 py-3 text-sm text-gray-600 dark:text-gray-400 whitespace-nowrap">
                {{ drift.resolved_at ? formatDate(drift.resolved_at) : '-' }}
              </td>

              <!-- Resolution -->
              <td class="px-4 py-3 text-sm text-gray-600 dark:text-gray-400 whitespace-nowrap">
                <span v-if="drift.resolution" :class="getResolutionClass(drift.resolution)">
                  {{ formatResolution(drift.resolution) }}
                </span>
                <span v-else class="text-gray-400 dark:text-gray-500">-</span>
              </td>

              <!-- Actions -->
              <td class="px-4 py-3 text-right text-sm font-medium whitespace-nowrap">
                <button
                  @click="viewDriftDetails(drift)"
                  class="text-info-600 dark:text-info-400 hover:text-info-800 dark:hover:text-info-300 mr-3"
                >
                  View
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Drift Details Modal -->
    <div v-if="selectedDrift" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50" @click.self="selectedDrift = null">
      <div class="bg-white dark:bg-gray-800 rounded-xl shadow-xl max-w-4xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="p-6">
          <!-- Modal Header -->
          <div class="flex items-center justify-between mb-6">
            <h3 class="text-xl font-bold text-gray-900 dark:text-white">Drift Details</h3>
            <button
              @click="selectedDrift = null"
              class="text-gray-400 hover:text-gray-500 dark:hover:text-gray-300"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <!-- Drift Metadata -->
          <div class="grid grid-cols-2 gap-4 mb-6">
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Status</div>
              <span
                :class="[
                  'inline-flex items-center px-2.5 py-1 rounded text-sm font-semibold',
                  selectedDrift.resolved_at
                    ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200'
                    : 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200'
                ]"
              >
                {{ selectedDrift.resolved_at ? 'Resolved' : 'Active' }}
              </span>
            </div>
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Drift Type</div>
              <span
                :class="[
                  'inline-flex items-center px-2.5 py-1 rounded text-sm font-semibold',
                  selectedDrift.drift_type === 'modified' ? 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200' :
                  selectedDrift.drift_type === 'added' ? 'bg-primary-100 text-primary-800 dark:bg-primary-900 dark:text-primary-200' :
                  'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
                ]"
              >
                {{ selectedDrift.drift_type }}
              </span>
            </div>
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Resource Type</div>
              <div class="text-sm text-gray-900 dark:text-white">{{ selectedDrift.resource_type }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Resource Path</div>
              <div class="text-sm text-gray-900 dark:text-white">{{ selectedDrift.resource_path }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Detected At</div>
              <div class="text-sm text-gray-900 dark:text-white">{{ formatDate(selectedDrift.detected_at) }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Resolved At</div>
              <div class="text-sm text-gray-900 dark:text-white">{{ selectedDrift.resolved_at ? formatDate(selectedDrift.resolved_at) : '-' }}</div>
            </div>
            <div v-if="selectedDrift.resolution" class="col-span-2">
              <div class="text-sm font-medium text-gray-500 dark:text-gray-400 mb-1">Resolution</div>
              <div class="text-sm text-gray-900 dark:text-white">{{ formatResolution(selectedDrift.resolution) }}</div>
            </div>
          </div>

          <!-- Expected vs Actual Values -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Expected Value -->
            <div>
              <div class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase mb-2">Expected Value</div>
              <div v-if="selectedDrift.expected_value === null" class="text-sm text-gray-500 dark:text-gray-400 italic p-4 bg-gray-50 dark:bg-gray-900 rounded border border-gray-200 dark:border-gray-700">
                (none - rule should not exist)
              </div>
              <pre v-else class="text-xs p-4 bg-gray-50 dark:bg-gray-900 rounded border border-gray-200 dark:border-gray-700 overflow-x-auto">{{ formatJSON(selectedDrift.expected_value) }}</pre>
            </div>

            <!-- Actual Value -->
            <div>
              <div class="text-sm font-semibold text-gray-700 dark:text-gray-300 uppercase mb-2">Actual Value</div>
              <div v-if="selectedDrift.actual_value === null" class="text-sm text-gray-500 dark:text-gray-400 italic p-4 bg-gray-50 dark:bg-gray-900 rounded border border-gray-200 dark:border-gray-700">
                (none - rule does not exist)
              </div>
              <pre v-else class="text-xs p-4 bg-gray-50 dark:bg-gray-900 rounded border border-gray-200 dark:border-gray-700 overflow-x-auto">{{ formatJSON(selectedDrift.actual_value) }}</pre>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ClockIcon, ArrowPathIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const driftHistory = ref<any[]>([])
const isLoading = ref(true)
const selectedDrift = ref<any | null>(null)
const showResolved = ref(true)
const showActive = ref(true)

// Computed statistics
const resolvedCount = computed(() => driftHistory.value.filter(d => d.resolved_at).length)
const activeCount = computed(() => driftHistory.value.filter(d => !d.resolved_at).length)
const autoResolvedCount = computed(() => driftHistory.value.filter(d => d.resolution === 'auto_resolved').length)

// Filtered drift history based on checkboxes
const filteredDriftHistory = computed(() => {
  return driftHistory.value.filter(drift => {
    if (drift.resolved_at && !showResolved.value) return false
    if (!drift.resolved_at && !showActive.value) return false
    return true
  })
})

// Load complete drift history from API
const loadDriftHistory = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift?include_resolved=true`)
    // Show ALL drifts (both resolved and active)
    driftHistory.value = response.drift_items || []
  } catch (error: any) {
    console.error('Failed to load drift history:', error)
    showToast('Failed to load drift history: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isLoading.value = false
  }
}

// Refresh history
const refreshHistory = async () => {
  await loadDriftHistory()
  showToast('Drift history refreshed', 'info')
}

// View drift details
const viewDriftDetails = (drift: any) => {
  selectedDrift.value = drift
}

// Format JSON for display
const formatJSON = (value: any): string => {
  if (value === null || value === undefined) {
    return '(none)'
  }
  if (typeof value === 'string') {
    return value
  }
  return JSON.stringify(value, null, 2)
}

// Format date for display
const formatDate = (dateString: string): string => {
  if (!dateString) return 'Unknown'
  const date = new Date(dateString)
  return date.toLocaleString('de-DE', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

// Format resolution type
const formatResolution = (resolution: string): string => {
  const resolutionMap: Record<string, string> = {
    'auto_resolved': 'Auto-Resolved',
    'reverted': 'Reverted to Desired',
    'accepted_update_desired': 'Accepted & Updated',
    'ignored': 'Ignored',
    'manual': 'Manual Resolution'
  }
  return resolutionMap[resolution] || resolution
}

// Get resolution badge class
const getResolutionClass = (resolution: string): string => {
  const classMap: Record<string, string> = {
    'auto_resolved': 'text-secondary-600 dark:text-secondary-400',
    'reverted': 'text-primary-600 dark:text-primary-400',
    'accepted_update_desired': 'text-success-600 dark:text-success-400',
    'ignored': 'text-gray-600 dark:text-gray-400',
    'manual': 'text-primary-600 dark:text-primary-400'
  }
  return classMap[resolution] || 'text-gray-600 dark:text-gray-400'
}

// Load drift history on mount
onMounted(() => {
  loadDriftHistory()
})
</script>
