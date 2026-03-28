<template>
  <div class="card p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-text mb-2">Configuration Drift History</h2>
      <p class="text-text-secondary">
        Complete audit trail of all configuration drifts including resolved items
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
      <p class="mt-4 text-text-secondary">Loading drift history...</p>
    </div>

    <!-- No History State -->
    <div v-else-if="driftHistory.length === 0" class="text-center py-12">
      <ClockIcon class="mx-auto h-16 w-16 text-text-tertiary" />
      <h3 class="mt-4 text-xl font-medium text-text">No Drift History</h3>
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
        <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-4 border border-primary-200 dark:border-primary-800">
          <div class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ resolvedCount }}</div>
          <div class="text-sm text-success-700 dark:text-success-300">Resolved</div>
        </div>
        <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-4 border border-primary-200 dark:border-primary-800">
          <div class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ activeCount }}</div>
          <div class="text-sm text-warning-700 dark:text-warning-300">Active</div>
        </div>
        <div class="bg-primary-50 dark:bg-primary-900/20 rounded-lg p-4 border border-primary-200 dark:border-primary-800">
          <div class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ autoResolvedCount }}</div>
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
              class="rounded border-border text-primary-600 focus:ring-primary-500"
            />
            <span class="text-sm text-text-secondary">Show Resolved</span>
          </label>
          <label class="flex items-center space-x-2">
            <input
              type="checkbox"
              v-model="showActive"
              class="rounded border-border text-primary-600 focus:ring-primary-500"
            />
            <span class="text-sm text-text-secondary">Show Active</span>
          </label>
        </div>
        <button
          @click="refreshHistory"
          class="inline-flex items-center px-4 py-2 border border-border rounded-md shadow-sm text-sm font-medium text-text-secondary bg-surface hover:bg-surface-hover transition-colors"
        >
          <ArrowPathIcon class="h-5 w-5 mr-2" />
          Refresh
        </button>
      </div>

      <!-- History Table -->
      <div class="overflow-x-auto border border-border rounded-lg">
        <table class="min-w-full divide-y divide-border">
          <thead class="bg-surface-secondary">
            <tr>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Status
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Type
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Resource
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Path
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Detected
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Resolved
              </th>
              <th scope="col" class="px-4 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Resolution
              </th>
              <th scope="col" class="px-4 py-3 text-right text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-surface-primary divide-y divide-border">
            <tr
              v-for="drift in filteredDriftHistory"
              :key="drift.id"
              class="hover:bg-surface-hover transition-colors"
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
              <td class="px-4 py-3 text-sm text-text whitespace-nowrap">
                {{ drift.resource_type }}
              </td>

              <!-- Resource Path -->
              <td class="px-4 py-3 text-sm text-text-secondary max-w-xs truncate">
                {{ drift.resource_path }}
              </td>

              <!-- Detected At -->
              <td class="px-4 py-3 text-sm text-text-secondary whitespace-nowrap">
                {{ formatDate(drift.detected_at) }}
              </td>

              <!-- Resolved At -->
              <td class="px-4 py-3 text-sm text-text-secondary whitespace-nowrap">
                {{ drift.resolved_at ? formatDate(drift.resolved_at) : '-' }}
              </td>

              <!-- Resolution -->
              <td class="px-4 py-3 text-sm text-text-secondary whitespace-nowrap">
                <span v-if="drift.resolution" :class="getResolutionClass(drift.resolution)">
                  {{ formatResolution(drift.resolution) }}
                </span>
                <span v-else class="text-text-tertiary">-</span>
              </td>

              <!-- Actions -->
              <td class="px-4 py-3 text-right text-sm font-medium whitespace-nowrap">
                <button
                  @click="viewDriftDetails(drift)"
                  class="text-primary-600 dark:text-primary-400 hover:text-info-800 dark:hover:text-info-300 mr-3"
                >
                  View
                </button>
              </td>
            </tr>
          </tbody>
        </table>
        <div class="px-6 py-4 bg-surface-secondary border-t border-border">
          <div class="flex items-center justify-between">
            <span class="text-sm text-text-secondary">
              {{ filteredDriftHistory.length }} item(s)
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Drift Details Modal -->
    <div v-if="selectedDrift" class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50" @click.self="selectedDrift = null">
      <div class="bg-surface rounded-xl shadow-xl max-w-4xl w-full mx-4 max-h-[90vh] overflow-y-auto">
        <div class="p-6">
          <!-- Modal Header -->
          <div class="flex items-center justify-between mb-6">
            <h3 class="text-xl font-bold text-text">Drift Details</h3>
            <button
              @click="selectedDrift = null"
              class="text-text-tertiary hover:text-text-secondary"
            >
              <XMarkIcon class="h-6 w-6" />
            </button>
          </div>

          <!-- Drift Metadata -->
          <div class="grid grid-cols-2 gap-4 mb-6">
            <div>
              <div class="text-sm font-medium text-text-tertiary mb-1">Status</div>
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
              <div class="text-sm font-medium text-text-tertiary mb-1">Drift Type</div>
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
              <div class="text-sm font-medium text-text-tertiary mb-1">Resource Type</div>
              <div class="text-sm text-text">{{ selectedDrift.resource_type }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-text-tertiary mb-1">Resource Path</div>
              <div class="text-sm text-text">{{ selectedDrift.resource_path }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-text-tertiary mb-1">Detected At</div>
              <div class="text-sm text-text">{{ formatDate(selectedDrift.detected_at) }}</div>
            </div>
            <div>
              <div class="text-sm font-medium text-text-tertiary mb-1">Resolved At</div>
              <div class="text-sm text-text">{{ selectedDrift.resolved_at ? formatDate(selectedDrift.resolved_at) : '-' }}</div>
            </div>
            <div v-if="selectedDrift.resolution" class="col-span-2">
              <div class="text-sm font-medium text-text-tertiary mb-1">Resolution</div>
              <div class="text-sm text-text">{{ formatResolution(selectedDrift.resolution) }}</div>
            </div>
          </div>

          <!-- Expected vs Actual Values -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Expected Value -->
            <div>
              <div class="text-sm font-semibold text-text-secondary uppercase mb-2">Expected Value</div>
              <div v-if="selectedDrift.expected_value === null" class="text-sm text-text-tertiary italic p-4 bg-surface-secondary rounded border border-border">
                (none - rule should not exist)
              </div>
              <pre v-else class="text-xs p-4 bg-surface-secondary rounded border border-border overflow-x-auto">{{ formatJSON(selectedDrift.expected_value) }}</pre>
            </div>

            <!-- Actual Value -->
            <div>
              <div class="text-sm font-semibold text-text-secondary uppercase mb-2">Actual Value</div>
              <div v-if="selectedDrift.actual_value === null" class="text-sm text-text-tertiary italic p-4 bg-surface-secondary rounded border border-border">
                (none - rule does not exist)
              </div>
              <pre v-else class="text-xs p-4 bg-surface-secondary rounded border border-border overflow-x-auto">{{ formatJSON(selectedDrift.actual_value) }}</pre>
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
    'auto_resolved': 'text-primary-600 dark:text-primary-400',
    'reverted': 'text-primary-600 dark:text-primary-400',
    'accepted_update_desired': 'text-primary-600 dark:text-primary-400',
    'ignored': 'text-text-tertiary',
    'manual': 'text-primary-600 dark:text-primary-400'
  }
  return classMap[resolution] || 'text-text-tertiary'
}

// Load drift history on mount
onMounted(() => {
  loadDriftHistory()
})
</script>
