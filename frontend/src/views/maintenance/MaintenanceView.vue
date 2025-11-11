<template>
  <div class="px-4 sm:px-6 lg:px-8 py-8">
    <!-- Page Header -->
    <div class="sm:flex sm:items-center">
      <div class="sm:flex-auto">
        <h1 class="text-base font-semibold leading-6 text-gray-900">System Maintenance</h1>
        <p class="mt-2 text-sm text-gray-700">
          Monitor worker health, check aggregation completeness, and trigger backfill operations
        </p>
      </div>
      <div class="mt-4 sm:ml-16 sm:mt-0 sm:flex-none">
        <button
          @click="refreshAll"
          :disabled="loading"
          type="button"
          class="block rounded-md bg-primary-600 px-3 py-2 text-center text-sm font-semibold text-white shadow-sm hover:bg-primary-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:opacity-50"
        >
          <span v-if="loading">Refreshing...</span>
          <span v-else>Refresh All</span>
        </button>
      </div>
    </div>

    <!-- Worker Status Section -->
    <div class="mt-8">
      <h2 class="text-sm font-medium text-gray-900 mb-4">Aggregation Worker Status</h2>

      <!-- Loading State -->
      <div v-if="loading && !workerStatus" class="mb-6 rounded-lg border-2 border-gray-200 bg-gray-50 p-4">
        <div class="animate-pulse flex items-center justify-between">
          <div class="flex items-center">
            <div class="h-10 w-10 rounded-full bg-gray-300"></div>
            <div class="ml-4">
              <div class="h-4 bg-gray-300 rounded w-48 mb-2"></div>
              <div class="h-3 bg-gray-300 rounded w-64"></div>
            </div>
          </div>
        </div>
      </div>

      <!-- Error State -->
      <div v-if="!loading && !workerStatus" class="mb-6 rounded-lg border-2 border-red-200 bg-red-50 p-4">
        <div class="flex items-center">
          <svg class="h-6 w-6 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <div class="ml-3">
            <p class="text-sm font-medium text-red-800">Failed to load worker status</p>
            <p class="text-xs text-red-700 mt-1">Check if the gateway service is running and try refreshing.</p>
          </div>
        </div>
      </div>

      <!-- Overall Health Card -->
      <div v-if="workerStatus" class="mb-6 rounded-lg border-2 p-4" :class="{
        'bg-green-50 border-green-200': workerStatus.overall_health === 'healthy',
        'bg-yellow-50 border-yellow-200': workerStatus.overall_health === 'degraded',
        'bg-red-50 border-red-200': workerStatus.overall_health === 'critical',
        'bg-gray-50 border-gray-200': workerStatus.overall_health === 'disabled'
      }">
        <div class="flex items-center justify-between">
          <div class="flex items-center">
            <div class="flex-shrink-0">
              <div class="h-10 w-10 rounded-full flex items-center justify-center" :class="{
                'bg-green-100': workerStatus.overall_health === 'healthy',
                'bg-yellow-100': workerStatus.overall_health === 'degraded',
                'bg-red-100': workerStatus.overall_health === 'critical',
                'bg-gray-100': workerStatus.overall_health === 'disabled'
              }">
                <svg v-if="workerStatus.overall_health === 'healthy'" class="h-6 w-6 text-green-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                </svg>
                <svg v-else-if="workerStatus.overall_health === 'degraded'" class="h-6 w-6 text-yellow-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                </svg>
                <svg v-else-if="workerStatus.overall_health === 'critical'" class="h-6 w-6 text-red-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
                <svg v-else class="h-6 w-6 text-gray-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 12H4" />
                </svg>
              </div>
            </div>
            <div class="ml-4">
              <h3 class="text-lg font-medium" :class="{
                'text-green-900': workerStatus.overall_health === 'healthy',
                'text-yellow-900': workerStatus.overall_health === 'degraded',
                'text-red-900': workerStatus.overall_health === 'critical',
                'text-gray-900': workerStatus.overall_health === 'disabled'
              }">
                Worker Status: <span class="capitalize">{{ workerStatus.overall_health }}</span>
              </h3>
              <p class="text-sm mt-1" :class="{
                'text-green-700': workerStatus.overall_health === 'healthy',
                'text-yellow-700': workerStatus.overall_health === 'degraded',
                'text-red-700': workerStatus.overall_health === 'critical',
                'text-gray-700': workerStatus.overall_health === 'disabled'
              }">
                {{ workerStatus.enabled ? 'Aggregation worker is running' : 'Aggregation worker is disabled' }}
              </p>
              <p v-if="workerStatus.recommended_action" class="text-sm mt-2 font-medium" :class="{
                'text-yellow-800': workerStatus.overall_health === 'degraded',
                'text-red-800': workerStatus.overall_health === 'critical'
              }">
                ⚠️ {{ workerStatus.recommended_action }}
              </p>
            </div>
          </div>
          <div class="text-right">
            <p class="text-xs text-gray-500">Last Checked</p>
            <p class="text-sm font-medium text-gray-900">{{ formatTimestamp(workerStatus.last_checked) }}</p>
          </div>
        </div>
      </div>

      <!-- Worker Configuration -->
      <div v-if="workerStatus" class="mb-6 bg-white shadow rounded-lg p-4">
        <h3 class="text-sm font-medium text-gray-900 mb-3">Configuration</h3>
        <dl class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-4">
          <div>
            <dt class="text-xs font-medium text-gray-500">Tier 1 Interval</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ workerStatus.configuration.timeseries_1min_interval_minutes }} min</dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-gray-500">Tier 2 Interval</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ workerStatus.configuration.one_min_5min_interval_minutes }} min</dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-gray-500">Tier 3 Interval</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ workerStatus.configuration.five_min_hourly_interval_minutes }} min</dd>
          </div>
          <div>
            <dt class="text-xs font-medium text-gray-500">Tier 4 Interval</dt>
            <dd class="mt-1 text-sm text-gray-900">{{ workerStatus.configuration.daily_interval_hours }} hours</dd>
          </div>
        </dl>
      </div>

      <!-- Tier Status Cards -->
      <div v-if="workerStatus && workerStatus.tier_statuses && workerStatus.tier_statuses.length > 0" class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div v-for="tier in workerStatus.tier_statuses" :key="tier.tier_name" class="bg-white overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <div class="h-8 w-8 rounded-full flex items-center justify-center" :class="{
                  'bg-green-100': tier.status === 'healthy',
                  'bg-yellow-100': tier.status === 'warning',
                  'bg-red-100': tier.status === 'critical',
                  'bg-gray-100': tier.status === 'unknown'
                }">
                  <span class="text-xs font-bold" :class="{
                    'text-green-600': tier.status === 'healthy',
                    'text-yellow-600': tier.status === 'warning',
                    'text-red-600': tier.status === 'critical',
                    'text-gray-600': tier.status === 'unknown'
                  }">
                    {{ tier.tier_name.split(':')[0] }}
                  </span>
                </div>
              </div>
              <div class="ml-3 w-0 flex-1">
                <dt class="text-xs font-medium text-gray-500 truncate">{{ tier.tier_name }}</dt>
                <dd class="text-sm font-semibold text-gray-900 capitalize mt-1">{{ tier.status }}</dd>
              </div>
            </div>
            <div class="mt-3 space-y-2">
              <div class="text-xs">
                <span class="text-gray-500">Last Run:</span>
                <span class="ml-1 font-medium text-gray-900">{{ tier.time_since_last_run }}</span>
              </div>
              <div class="text-xs">
                <span class="text-gray-500">Completeness:</span>
                <span class="ml-1 font-medium" :class="{
                  'text-green-600': tier.data_completeness_percent >= 95,
                  'text-yellow-600': tier.data_completeness_percent >= 80 && tier.data_completeness_percent < 95,
                  'text-red-600': tier.data_completeness_percent < 80
                }">
                  {{ tier.data_completeness_percent.toFixed(1) }}%
                </span>
              </div>
              <div v-if="tier.missing_data_points > 0" class="text-xs">
                <span class="text-gray-500">Missing:</span>
                <span class="ml-1 font-medium text-red-600">{{ tier.missing_data_points }} points</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Aggregation Completeness Section -->
    <div class="mt-12">
      <div class="sm:flex sm:items-center mb-4">
        <div class="sm:flex-auto">
          <h2 class="text-sm font-medium text-gray-900">Aggregation Completeness Analysis</h2>
          <p class="mt-1 text-xs text-gray-500">Gap detection and data integrity checks for all aggregation tables</p>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="loading && !completeness" class="bg-white shadow rounded-lg p-8">
        <div class="animate-pulse space-y-4">
          <div class="h-4 bg-gray-300 rounded w-3/4"></div>
          <div class="h-4 bg-gray-300 rounded w-1/2"></div>
          <div class="h-4 bg-gray-300 rounded w-5/6"></div>
        </div>
      </div>

      <!-- Error State -->
      <div v-if="!loading && !completeness" class="bg-white shadow rounded-lg p-8">
        <div class="flex items-center justify-center text-red-600">
          <svg class="h-6 w-6 mr-2" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <span class="text-sm font-medium">Failed to load completeness analysis</span>
        </div>
      </div>

      <div v-if="completeness && completeness.tables && completeness.tables.length > 0" class="bg-white shadow rounded-lg overflow-hidden">
        <table class="min-w-full divide-y divide-gray-300">
          <thead class="bg-gray-50">
            <tr>
              <th scope="col" class="py-3.5 pl-4 pr-3 text-left text-xs font-semibold text-gray-900 sm:pl-6">Table</th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900">Granularity</th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900">Completeness</th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900">Data Range</th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900">Gaps</th>
              <th scope="col" class="px-3 py-3.5 text-left text-xs font-semibold text-gray-900">Status</th>
              <th scope="col" class="relative py-3.5 pl-3 pr-4 sm:pr-6">
                <span class="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200 bg-white">
            <tr v-for="table in completeness.tables" :key="table.table_name" :class="{
              'bg-green-50': table.status === 'healthy',
              'bg-yellow-50': table.status === 'warning',
              'bg-red-50': table.status === 'critical'
            }">
              <td class="whitespace-nowrap py-4 pl-4 pr-3 text-xs font-medium text-gray-900 sm:pl-6">
                {{ table.table_name }}
              </td>
              <td class="whitespace-nowrap px-3 py-4 text-xs text-gray-700">{{ table.granularity }}</td>
              <td class="whitespace-nowrap px-3 py-4 text-xs">
                <div class="flex items-center">
                  <div class="w-16 bg-gray-200 rounded-full h-2 mr-2">
                    <div class="h-2 rounded-full" :class="{
                      'bg-green-600': table.completeness_percent >= 95,
                      'bg-yellow-600': table.completeness_percent >= 80 && table.completeness_percent < 95,
                      'bg-red-600': table.completeness_percent < 80
                    }" :style="{ width: table.completeness_percent + '%' }"></div>
                  </div>
                  <span class="font-medium" :class="{
                    'text-green-600': table.completeness_percent >= 95,
                    'text-yellow-600': table.completeness_percent >= 80 && table.completeness_percent < 95,
                    'text-red-600': table.completeness_percent < 80
                  }">
                    {{ table.completeness_percent.toFixed(1) }}%
                  </span>
                </div>
              </td>
              <td class="whitespace-nowrap px-3 py-4 text-xs text-gray-700">
                <div>{{ formatDate(table.first_data_point) }}</div>
                <div class="text-gray-500">to {{ formatDate(table.last_data_point) }}</div>
              </td>
              <td class="whitespace-nowrap px-3 py-4 text-xs">
                <span v-if="!table.gaps || table.gaps.length === 0" class="text-green-600 font-medium">No gaps</span>
                <button v-else @click="showGaps(table)" class="text-red-600 hover:text-red-900 font-medium">
                  {{ table.gaps.length }} gap(s)
                </button>
              </td>
              <td class="whitespace-nowrap px-3 py-4 text-xs">
                <span class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium" :class="{
                  'bg-green-100 text-green-700': table.status === 'healthy',
                  'bg-yellow-100 text-yellow-700': table.status === 'warning',
                  'bg-red-100 text-red-700': table.status === 'critical'
                }">
                  {{ table.status }}
                </span>
              </td>
              <td class="relative whitespace-nowrap py-4 pl-3 pr-4 text-right text-xs font-medium sm:pr-6">
                <button
                  @click="triggerBackfill(table.table_name)"
                  :disabled="backfillLoading"
                  class="text-primary-600 hover:text-primary-900 disabled:opacity-50"
                >
                  Backfill
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Gap Details Modal -->
    <div v-if="selectedTable" class="fixed inset-0 bg-gray-500 bg-opacity-75 flex items-center justify-center z-50" @click.self="selectedTable = null">
      <div class="bg-white rounded-lg shadow-xl max-w-2xl w-full mx-4 max-h-[80vh] overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-200">
          <h3 class="text-lg font-medium text-gray-900">Data Gaps: {{ selectedTable.table_name }}</h3>
        </div>
        <div class="px-6 py-4 overflow-y-auto max-h-[60vh]">
          <table class="min-w-full divide-y divide-gray-300">
            <thead class="bg-gray-50">
              <tr>
                <th class="px-3 py-2 text-left text-xs font-semibold text-gray-900">Start Time</th>
                <th class="px-3 py-2 text-left text-xs font-semibold text-gray-900">End Time</th>
                <th class="px-3 py-2 text-left text-xs font-semibold text-gray-900">Duration</th>
                <th class="px-3 py-2 text-left text-xs font-semibold text-gray-900">Missing Points</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
              <tr v-for="(gap, idx) in selectedTable.gaps" :key="idx">
                <td class="px-3 py-2 text-xs text-gray-700">{{ formatTimestamp(gap.start_time) }}</td>
                <td class="px-3 py-2 text-xs text-gray-700">{{ formatTimestamp(gap.end_time) }}</td>
                <td class="px-3 py-2 text-xs text-gray-700">{{ gap.duration }}</td>
                <td class="px-3 py-2 text-xs text-red-600 font-medium">{{ gap.missing_points }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="px-6 py-4 border-t border-gray-200 flex justify-end">
          <button
            @click="selectedTable = null"
            class="rounded-md bg-white px-3 py-2 text-sm font-semibold text-gray-900 shadow-sm ring-1 ring-inset ring-gray-300 hover:bg-gray-50"
          >
            Close
          </button>
        </div>
      </div>
    </div>

    <!-- Backfill Success/Error Toast -->
    <div v-if="backfillMessage" class="fixed bottom-4 right-4 z-50">
      <div class="rounded-md p-4 shadow-lg" :class="{
        'bg-green-50': backfillSuccess,
        'bg-red-50': !backfillSuccess
      }">
        <div class="flex">
          <div class="flex-shrink-0">
            <svg v-if="backfillSuccess" class="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd" />
            </svg>
            <svg v-else class="h-5 w-5 text-red-400" viewBox="0 0 20 20" fill="currentColor">
              <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd" />
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm font-medium" :class="{
              'text-green-800': backfillSuccess,
              'text-red-800': !backfillSuccess
            }">
              {{ backfillMessage }}
            </p>
          </div>
          <div class="ml-auto pl-3">
            <button @click="backfillMessage = ''" class="inline-flex rounded-md p-1.5 focus:outline-none" :class="{
              'text-green-500 hover:bg-green-100': backfillSuccess,
              'text-red-500 hover:bg-red-100': !backfillSuccess
            }">
              <span class="sr-only">Dismiss</span>
              <svg class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd" />
              </svg>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { getWorkerStatus, getAggregationCompleteness, triggerBackfill as apiTriggerBackfill } from '../../services/maintenanceApi'

export default {
  name: 'MaintenanceView',
  setup() {
    const loading = ref(false)
    const workerStatus = ref(null)
    const completeness = ref(null)
    const selectedTable = ref(null)
    const backfillLoading = ref(false)
    const backfillMessage = ref('')
    const backfillSuccess = ref(false)

    const loadWorkerStatus = async () => {
      try {
        workerStatus.value = await getWorkerStatus()
      } catch (error) {
        console.error('Failed to load worker status:', error)
      }
    }

    const loadCompleteness = async () => {
      try {
        completeness.value = await getAggregationCompleteness()
      } catch (error) {
        console.error('Failed to load completeness:', error)
      }
    }

    const refreshAll = async () => {
      loading.value = true
      await Promise.all([loadWorkerStatus(), loadCompleteness()])
      loading.value = false
    }

    const showGaps = (table) => {
      selectedTable.value = table
    }

    const triggerBackfill = async (tableName) => {
      if (!confirm(`Are you sure you want to trigger backfill for ${tableName}? This may take several minutes.`)) {
        return
      }

      backfillLoading.value = true
      try {
        const result = await apiTriggerBackfill(tableName)
        backfillSuccess.value = result.success
        backfillMessage.value = result.message

        // Refresh completeness after backfill
        if (result.success) {
          setTimeout(() => {
            loadCompleteness()
          }, 2000)
        }
      } catch (error) {
        backfillSuccess.value = false
        backfillMessage.value = error.message || 'Backfill operation failed'
      } finally {
        backfillLoading.value = false
        // Auto-hide message after 5 seconds
        setTimeout(() => {
          backfillMessage.value = ''
        }, 5000)
      }
    }

    const formatTimestamp = (timestamp) => {
      if (!timestamp) return 'N/A'
      const date = new Date(timestamp)
      return date.toLocaleString('de-DE', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      })
    }

    const formatDate = (timestamp) => {
      if (!timestamp) return 'N/A'
      const date = new Date(timestamp)
      return date.toLocaleDateString('de-DE', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
      })
    }

    onMounted(() => {
      refreshAll()
    })

    return {
      loading,
      workerStatus,
      completeness,
      selectedTable,
      backfillLoading,
      backfillMessage,
      backfillSuccess,
      refreshAll,
      showGaps,
      triggerBackfill,
      formatTimestamp,
      formatDate
    }
  }
}
</script>
