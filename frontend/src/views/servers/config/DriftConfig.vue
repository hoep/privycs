<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6">
    <div class="mb-6">
      <h2 class="text-2xl font-bold text-gray-900 dark:text-white mb-2">Drift Detection</h2>
      <p class="text-gray-600 dark:text-gray-400">
        Monitor and manage configuration drift between desired and actual state
      </p>
    </div>

    <!-- Loading State -->
    <div v-if="isLoading" class="text-center py-12">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-info-600"></div>
      <p class="mt-4 text-text-secondary">Loading drift detection status...</p>
    </div>

    <!-- No Drift State -->
    <div v-else-if="driftItems.length === 0" class="text-center py-12">
      <CheckCircleIcon class="mx-auto h-16 w-16 text-success-500" />
      <h3 class="mt-4 text-xl font-medium text-gray-900 dark:text-white">No Configuration Drift Detected</h3>
      <p class="mt-2 text-text-secondary">
        Agent configuration is in sync with desired state
      </p>
      <p class="mt-4 text-sm text-gray-500 dark:text-gray-400">
        Last checked: {{ lastChecked || 'Never' }}
      </p>
      <button
        @click="refreshDriftItems"
        class="mt-6 inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 transition-colors"
      >
        <ArrowPathIcon class="h-5 w-5 mr-2" />
        Refresh
      </button>
    </div>

    <!-- Drift Items Display -->
    <div v-else class="space-y-4">
      <!-- Alert Header -->
      <div class="bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800 rounded-lg p-4">
        <div class="flex items-start space-x-3">
          <ExclamationTriangleIcon class="h-6 w-6 text-warning-600 dark:text-warning-400 mt-0.5 flex-shrink-0" />
          <div class="flex-1">
            <h3 class="text-sm font-semibold text-warning-900 dark:text-warning-200 mb-1">
              Configuration Drift Detected
            </h3>
            <p class="text-sm text-warning-800 dark:text-warning-300">
              {{ driftItems.length }} configuration drift item(s) detected. Review and resolve each item below.
            </p>
          </div>
          <button
            @click="refreshDriftItems"
            class="text-sm text-warning-600 dark:text-warning-400 hover:text-warning-700 dark:hover:text-warning-300 font-medium"
          >
            Refresh
          </button>
        </div>
      </div>

      <!-- Drift Items List -->
      <div class="space-y-3">
        <div
          v-for="drift in driftItems"
          :key="drift.id"
          class="p-4 bg-gray-50 dark:bg-gray-900 rounded-lg border border-gray-200 dark:border-gray-700"
        >
          <div class="flex items-start justify-between">
            <div class="flex-1">
              <!-- Drift Type Badge and Resource Type -->
              <div class="flex items-center space-x-2 mb-3">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-1 rounded text-xs font-semibold',
                    drift.drift_type === 'modified' ? 'bg-warning-100 text-warning-800 dark:bg-warning-900 dark:text-warning-200' :
                    drift.drift_type === 'added' ? 'bg-success-100 text-success-800 dark:bg-success-900 dark:text-success-200' :
                    'bg-error-100 text-error-800 dark:bg-error-900 dark:text-error-200'
                  ]"
                >
                  {{ drift.drift_type.toUpperCase() }}
                </span>
                <span class="text-sm font-medium text-gray-900 dark:text-white">
                  {{ drift.resource_type }}
                </span>
              </div>

              <!-- Resource Path -->
              <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">
                <span class="font-medium">Resource Path:</span> {{ drift.resource_path }}
              </p>

              <!-- Detected At -->
              <p class="text-xs text-gray-500 dark:text-gray-400 mb-4">
                <span class="font-medium">Detected:</span> {{ formatDate(drift.detected_at) }}
              </p>

              <!-- Expected vs Actual Values -->
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <!-- Expected Value -->
                <div>
                  <div class="flex items-center space-x-2 mb-2">
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase">Expected Value</span>
                  </div>
                  <div v-if="drift.expected_value === null" class="text-xs text-gray-500 dark:text-gray-400 italic">
                    (none - rule should not exist)
                  </div>
                  <pre v-else class="text-xs p-3 bg-white dark:bg-gray-800 rounded border border-gray-200 dark:border-gray-700 overflow-x-auto">{{ formatJSON(drift.expected_value) }}</pre>
                </div>

                <!-- Actual Value -->
                <div>
                  <div class="flex items-center space-x-2 mb-2">
                    <span class="text-xs font-semibold text-gray-700 dark:text-gray-300 uppercase">Actual Value</span>
                  </div>
                  <div v-if="drift.actual_value === null" class="text-xs text-gray-500 dark:text-gray-400 italic">
                    (none - rule does not exist)
                  </div>
                  <pre v-else class="text-xs p-3 bg-white dark:bg-gray-800 rounded border border-gray-200 dark:border-gray-700 overflow-x-auto">{{ formatJSON(drift.actual_value) }}</pre>
                </div>
              </div>
            </div>

            <!-- Action Buttons -->
            <div class="ml-4 flex flex-col space-y-2">
              <button
                @click="resolveDrift(drift.id, 'reverted')"
                :disabled="isResolving === drift.id"
                class="px-3 py-2 text-xs font-medium text-info-600 dark:text-info-400 hover:bg-info-50 dark:hover:bg-info-900/20 rounded-md transition-colors border border-info-200 dark:border-info-800 disabled:opacity-50 disabled:cursor-not-allowed"
                title="Revert to desired state"
              >
                {{ isResolving === drift.id ? 'Reverting...' : 'Revert' }}
              </button>
              <button
                @click="resolveDrift(drift.id, 'accepted_update_desired')"
                :disabled="isResolving === drift.id"
                class="px-3 py-2 text-xs font-medium text-success-600 dark:text-success-400 hover:bg-success-50 dark:hover:bg-success-900/20 rounded-md transition-colors border border-success-200 dark:border-success-800 disabled:opacity-50 disabled:cursor-not-allowed"
                title="Accept actual value and update desired state"
              >
                {{ isResolving === drift.id ? 'Accepting...' : 'Accept' }}
              </button>
              <button
                @click="resolveDrift(drift.id, 'ignored')"
                :disabled="isResolving === drift.id"
                class="px-3 py-2 text-xs font-medium text-gray-600 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-900/20 rounded-md transition-colors border border-gray-200 dark:border-gray-700 disabled:opacity-50 disabled:cursor-not-allowed"
                title="Ignore this drift"
              >
                {{ isResolving === drift.id ? 'Ignoring...' : 'Ignore' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { CheckCircleIcon, ExclamationTriangleIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useToast } from '@/composables/useToast'

const props = defineProps<{
  serverId: string
}>()

const { showToast } = useToast()

const driftItems = ref<any[]>([])
const isLoading = ref(true)
const isResolving = ref<number | null>(null)
const lastChecked = ref<string>('')

// Load drift items from API (only unresolved drifts)
const loadDriftItems = async () => {
  isLoading.value = true
  try {
    const response = await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift`)
    // Filter to show only active (unresolved) drifts
    driftItems.value = (response.drift_items || []).filter((item: any) => !item.resolved_at)
    lastChecked.value = new Date().toLocaleString()
  } catch (error: any) {
    console.error('Failed to load drift items:', error)
    showToast('Failed to load drift detection data: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isLoading.value = false
  }
}

// Refresh drift items
const refreshDriftItems = async () => {
  await loadDriftItems()
  showToast('Drift detection refreshed', 'info')
}

// Resolve drift item
const resolveDrift = async (driftId: number, resolution: string) => {
  isResolving.value = driftId
  try {
    await apiRequest(`/api/v1/admin/agent/${props.serverId}/drift/${driftId}/resolve`, {
      method: 'POST',
      data: {
        resolution,
        notes: `Resolved via UI: ${resolution}`
      }
    })

    const resolutionLabels: Record<string, string> = {
      'reverted': 'reverted to desired state',
      'accepted_update_desired': 'accepted and desired state updated',
      'ignored': 'ignored'
    }

    showToast(`Drift ${resolutionLabels[resolution] || 'resolved'}`, 'success')

    // Reload drift items after resolution
    await loadDriftItems()
  } catch (error: any) {
    console.error('Failed to resolve drift:', error)
    showToast('Failed to resolve drift: ' + (error.message || 'Unknown error'), 'error')
  } finally {
    isResolving.value = null
  }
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
  return date.toLocaleString()
}

// Load drift items on mount
onMounted(() => {
  loadDriftItems()
})
</script>
