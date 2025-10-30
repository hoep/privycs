<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Page Header -->
    <div class="bg-white dark:bg-gray-800 shadow">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div class="md:flex md:items-center md:justify-between">
          <div class="flex-1 min-w-0">
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
              Data Retention Management
            </h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              Configure retention policies, monitor storage, and manage data lifecycle
            </p>
          </div>
          <div class="mt-4 flex md:mt-0 md:ml-4 space-x-3">
            <button
              @click="refreshData"
              :disabled="loading"
              class="inline-flex items-center px-4 py-2 border border-gray-300 dark:border-gray-600 rounded-md shadow-sm text-sm font-medium text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50"
            >
              <ArrowPathIcon class="h-5 w-5 mr-2" :class="{ 'animate-spin': loading }" />
              Refresh
            </button>
            <button
              @click="showAggregateModal = true"
              class="inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              <PlayIcon class="h-5 w-5 mr-2" />
              Trigger Aggregation
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Storage Overview Cards -->
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4 mb-8">
        <!-- Current Size Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <CircleStackIcon class="h-6 w-6 text-gray-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Current Size
                  </dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ formatBytes(storageStatus?.current_size_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Target Size Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ChartBarIcon class="h-6 w-6 text-blue-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Target Size
                  </dt>
                  <dd class="text-lg font-semibold text-gray-900 dark:text-white">
                    {{ formatBytes(storageStatus?.target_size_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Storage Saved Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <ArrowTrendingDownIcon class="h-6 w-6 text-green-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Storage Saved
                  </dt>
                  <dd class="text-lg font-semibold text-green-600 dark:text-green-400">
                    {{ formatBytes(storageStatus?.saved_bytes || 0) }}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <!-- Savings Percent Card -->
        <div class="bg-white dark:bg-gray-800 overflow-hidden shadow rounded-lg">
          <div class="p-5">
            <div class="flex items-center">
              <div class="flex-shrink-0">
                <SparklesIcon class="h-6 w-6 text-purple-400" />
              </div>
              <div class="ml-5 w-0 flex-1">
                <dl>
                  <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">
                    Savings
                  </dt>
                  <dd class="text-lg font-semibold text-purple-600 dark:text-purple-400">
                    {{ (storageStatus?.savings_percent || 0).toFixed(1) }}%
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Two Column Layout -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Left Column: Configuration (2/3 width) -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Active Configuration Card -->
          <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
            <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">
                Active Retention Policy
              </h3>
            </div>
            <div class="px-6 py-5">
              <div v-if="activeConfig" class="space-y-4">
                <!-- Preset Badge -->
                <div class="flex items-center justify-between">
                  <div class="flex items-center space-x-3">
                    <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium"
                          :class="getPresetClass(activeConfig.preset)">
                      {{ getPresetLabel(activeConfig.preset) }}
                    </span>
                    <span v-if="activeConfig.enabled" class="inline-flex items-center px-2 py-1 rounded text-xs font-medium bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200">
                      Active
                    </span>
                  </div>
                  <button
                    @click="showConfigModal = true"
                    class="text-sm text-blue-600 dark:text-blue-400 hover:text-blue-500 font-medium"
                  >
                    Change Policy
                  </button>
                </div>

                <!-- Retention Details -->
                <div class="grid grid-cols-2 gap-4">
                  <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                    <div class="text-sm text-gray-500 dark:text-gray-400">Raw Data</div>
                    <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                      {{ activeConfig.raw_retention_hours }}h
                    </div>
                  </div>
                  <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                    <div class="text-sm text-gray-500 dark:text-gray-400">1-Minute</div>
                    <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                      {{ activeConfig.one_min_retention_days }}d
                    </div>
                  </div>
                  <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                    <div class="text-sm text-gray-500 dark:text-gray-400">5-Minute</div>
                    <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                      {{ activeConfig.five_min_retention_days }}d
                    </div>
                  </div>
                  <div class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                    <div class="text-sm text-gray-500 dark:text-gray-400">Hourly</div>
                    <div class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
                      {{ activeConfig.hourly_retention_days }}d
                    </div>
                  </div>
                </div>

                <!-- Configuration Metadata -->
                <div class="text-xs text-gray-500 dark:text-gray-400 space-y-1">
                  <div>Updated: {{ formatDate(activeConfig.updated_at) }}</div>
                  <div v-if="activeConfig.updated_by">By: {{ activeConfig.updated_by }}</div>
                  <div v-if="activeConfig.change_reason">Reason: {{ activeConfig.change_reason }}</div>
                </div>
              </div>
              <div v-else class="text-center py-8">
                <ExclamationTriangleIcon class="mx-auto h-12 w-12 text-gray-400" />
                <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">
                  No active retention policy configured
                </p>
                <button
                  @click="showConfigModal = true"
                  class="mt-4 inline-flex items-center px-4 py-2 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-blue-600 hover:bg-blue-700"
                >
                  Configure Policy
                </button>
              </div>
            </div>
          </div>

          <!-- Per-Table Storage Breakdown -->
          <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
            <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">
                Storage Breakdown by Table
              </h3>
            </div>
            <div class="px-6 py-5">
              <div v-if="storageStatus?.per_table_breakdown?.length" class="space-y-4">
                <div v-for="table in storageStatus.per_table_breakdown" :key="table.table_name"
                     class="border border-gray-200 dark:border-gray-700 rounded-lg p-4">
                  <div class="flex items-center justify-between mb-2">
                    <h4 class="text-sm font-medium text-gray-900 dark:text-white">
                      {{ table.table_name }}
                    </h4>
                    <span class="text-xs font-medium text-green-600 dark:text-green-400">
                      {{ table.savings_percent.toFixed(1) }}% saved
                    </span>
                  </div>
                  <div class="flex items-center justify-between text-sm">
                    <span class="text-gray-500 dark:text-gray-400">Current:</span>
                    <span class="font-medium text-gray-900 dark:text-white">
                      {{ table.current_size_mb }} MB
                    </span>
                  </div>
                  <div class="flex items-center justify-between text-sm mt-1">
                    <span class="text-gray-500 dark:text-gray-400">Target:</span>
                    <span class="font-medium text-gray-900 dark:text-white">
                      {{ table.estimated_size_mb }} MB
                    </span>
                  </div>
                  <!-- Progress Bar -->
                  <div class="mt-2 w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                    <div class="bg-green-500 h-2 rounded-full transition-all duration-500"
                         :style="{ width: `${table.savings_percent}%` }"></div>
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-sm text-gray-500 dark:text-gray-400">
                No storage data available
              </div>
            </div>
          </div>
        </div>

        <!-- Right Column: Job History (1/3 width) -->
        <div class="space-y-6">
          <!-- Recent Jobs Card -->
          <div class="bg-white dark:bg-gray-800 shadow rounded-lg">
            <div class="px-6 py-5 border-b border-gray-200 dark:border-gray-700">
              <h3 class="text-lg font-medium text-gray-900 dark:text-white">
                Recent Jobs
              </h3>
            </div>
            <div class="px-6 py-5">
              <div v-if="jobHistory?.length" class="space-y-3">
                <div v-for="job in jobHistory.slice(0, 10)" :key="job.id"
                     class="border border-gray-200 dark:border-gray-700 rounded-lg p-3">
                  <div class="flex items-center justify-between mb-2">
                    <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                      {{ job.job_type }}
                    </span>
                    <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
                          :class="getStatusClass(job.status)">
                      {{ job.status }}
                    </span>
                  </div>
                  <div class="text-sm text-gray-900 dark:text-white mb-1">
                    {{ job.job_name }}
                  </div>
                  <div class="flex items-center justify-between text-xs text-gray-500 dark:text-gray-400">
                    <span>{{ formatDate(job.start_time) }}</span>
                    <span v-if="job.metrics?.duration_ms">
                      {{ formatDuration(job.metrics.duration_ms) }}
                    </span>
                  </div>
                  <div v-if="job.metrics?.rows_processed" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                    Processed: {{ job.metrics.rows_processed.toLocaleString() }} rows
                  </div>
                </div>
              </div>
              <div v-else class="text-center py-8 text-sm text-gray-500 dark:text-gray-400">
                No job history available
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Configuration Modal -->
    <RetentionConfigModal
      v-if="showConfigModal"
      :current-config="activeConfig"
      :presets="presets"
      @close="showConfigModal = false"
      @applied="handleConfigApplied"
    />

    <!-- Aggregation Trigger Modal -->
    <AggregationModal
      v-if="showAggregateModal"
      @close="showAggregateModal = false"
      @triggered="handleAggregationTriggered"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import {
  CircleStackIcon,
  ChartBarIcon,
  ArrowTrendingDownIcon,
  SparklesIcon,
  ArrowPathIcon,
  PlayIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import {
  getStorageStatus,
  getActiveConfig,
  getPresets,
  getJobHistory,
  formatBytes,
  formatDuration,
  getPresetInfo
} from '../../services/dataRetentionApi'
import RetentionConfigModal from '../../components/settings/RetentionConfigModal.vue'
import AggregationModal from '../../components/settings/AggregationModal.vue'

const loading = ref(false)
const storageStatus = ref(null)
const activeConfig = ref(null)
const presets = ref([])
const jobHistory = ref([])
const showConfigModal = ref(false)
const showAggregateModal = ref(false)

onMounted(() => {
  refreshData()
})

async function refreshData() {
  loading.value = true
  try {
    const [storage, config, presetsData, jobs] = await Promise.all([
      getStorageStatus(),
      getActiveConfig(),
      getPresets(),
      getJobHistory({ limit: 20 })
    ])

    storageStatus.value = storage
    activeConfig.value = config
    presets.value = presetsData
    jobHistory.value = jobs
  } catch (error) {
    console.error('Failed to refresh data retention dashboard:', error)
  } finally {
    loading.value = false
  }
}

function getPresetLabel(preset) {
  return getPresetInfo(preset).label
}

function getPresetClass(preset) {
  const info = getPresetInfo(preset)
  const colorMap = {
    blue: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
    green: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    yellow: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
    purple: 'bg-purple-100 text-purple-800 dark:bg-purple-900 dark:text-purple-200',
    gray: 'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200'
  }
  return colorMap[info.color] || colorMap.gray
}

function getStatusClass(status) {
  const statusMap = {
    running: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
    succeeded: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    failed: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
    cancelled: 'bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200'
  }
  return statusMap[status] || statusMap.running
}

function formatDate(dateString) {
  if (!dateString) return 'N/A'
  const date = new Date(dateString)
  return date.toLocaleString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

function handleConfigApplied() {
  showConfigModal.value = false
  refreshData()
}

function handleAggregationTriggered() {
  showAggregateModal.value = false
  setTimeout(() => refreshData(), 1000) // Refresh after 1s to show new job
}
</script>
