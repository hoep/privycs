<template>
  <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
    <div class="flex items-center justify-between mb-6">
      <div>
        <h3 class="text-lg font-medium text-gray-900 dark:text-white">Storage History</h3>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          Track storage usage over time and monitor growth trends
        </p>
      </div>
      <button
        @click="recordSnapshot"
        :disabled="recording"
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <ArrowPathIcon v-if="recording" class="animate-spin -ml-1 mr-2 h-4 w-4" />
        <CameraIcon v-else class="-ml-1 mr-2 h-5 w-5" />
        {{ recording ? 'Recording...' : 'Record Snapshot' }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-info-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-4">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-error-400" />
        <div class="ml-3">
          <p class="text-sm text-error-700 dark:text-error-400">{{ error }}</p>
        </div>
      </div>
    </div>

    <!-- Current Storage Overview -->
    <div v-else-if="currentSnapshot" class="space-y-6">
      <div class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Total Storage</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.total_size_mb) }}
          </dd>
        </div>
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Raw Metrics</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.raw_size_mb) }}
          </dd>
        </div>
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">1-Min Aggregates</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.one_min_size_mb) }}
          </dd>
        </div>
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">5-Min Aggregates</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.five_min_size_mb) }}
          </dd>
        </div>
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Hourly Aggregates</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.hourly_size_mb) }}
          </dd>
        </div>
        <div class="bg-gray-50 dark:bg-gray-700 overflow-hidden rounded-lg px-4 py-5">
          <dt class="text-sm font-medium text-gray-500 dark:text-gray-400 truncate">Daily Aggregates</dt>
          <dd class="mt-1 text-2xl font-semibold text-gray-900 dark:text-white">
            {{ formatSize(currentSnapshot.daily_size_mb || 0) }}
          </dd>
        </div>
      </div>

      <!-- Trend Analysis -->
      <div v-if="trend" class="bg-info-50 dark:bg-info-900/20 rounded-lg p-4">
        <div class="flex">
          <ChartBarIcon class="h-5 w-5 text-info-400" />
          <div class="ml-3 flex-1">
            <h4 class="text-sm font-medium text-info-800 dark:text-info-300">Growth Trend Analysis</h4>
            <div class="mt-2 text-sm text-info-700 dark:text-info-400 space-y-1">
              <p>Growth Rate: <span class="font-semibold">{{ trend.growth_rate_mb_per_day.toFixed(2) }} MB/day</span></p>
              <p>7-Day Projection: <span class="font-semibold">{{ formatSize(trend.projected_size_7days_mb) }}</span></p>
              <p>30-Day Projection: <span class="font-semibold">{{ formatSize(trend.projected_size_30days_mb) }}</span></p>
              <p class="text-xs">Based on {{ trend.days_analyzed }} days of data</p>
            </div>
          </div>
        </div>
      </div>

      <!-- Storage History Chart -->
      <div v-if="snapshots.length > 1" class="mt-6">
        <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-4">Storage Trend (Last 30 Days)</h4>
        <div class="h-64">
          <v-chart :option="chartOption" :theme="currentTheme" autoresize />
        </div>
      </div>

      <!-- Single Snapshot Message -->
      <div v-else-if="snapshots.length === 1" class="mt-6 bg-info-50 dark:bg-info-900/20 rounded-lg p-4">
        <div class="flex">
          <ChartBarIcon class="h-5 w-5 text-info-400" />
          <div class="ml-3">
            <h4 class="text-sm font-medium text-info-800 dark:text-info-300">First Snapshot Recorded</h4>
            <p class="mt-1 text-sm text-info-700 dark:text-info-400">
              Record another snapshot tomorrow to see storage trends and growth projections.
              The system tracks one snapshot per day.
            </p>
          </div>
        </div>
      </div>

      <!-- Last Updated -->
      <div class="mt-4 text-xs text-gray-500 dark:text-gray-400">
        Last updated: {{ formatDate(currentSnapshot.recorded_at) }}
      </div>
    </div>

    <!-- No Data State -->
    <div v-else class="text-center py-12">
      <ChartBarIcon class="mx-auto h-12 w-12 text-gray-400" />
      <h3 class="mt-2 text-sm font-medium text-gray-900 dark:text-white">No storage data</h3>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">Record your first snapshot to start tracking</p>
      <div class="mt-6">
        <button
          @click="recordSnapshot"
          type="button"
          class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-info-600 hover:bg-info-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-info-500"
        >
          <CameraIcon class="-ml-1 mr-2 h-5 w-5" />
          Record First Snapshot
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { CameraIcon, ChartBarIcon, ExclamationTriangleIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { getStorageHistory, recordStorageSnapshot } from '../../services/dataRetentionApi'
import { use } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent, DataZoomComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import VChart from 'vue-echarts'
import { useChartTheme } from '@/composables/useChartTheme'

use([LineChart, GridComponent, TooltipComponent, LegendComponent, DataZoomComponent, CanvasRenderer])

const { currentTheme, isDarkMode: isDark, themeColors } = useChartTheme()

const loading = ref(true)
const recording = ref(false)
const error = ref('')
const snapshots = ref([])
const trend = ref(null)

const currentSnapshot = computed(() => {
  if (snapshots.value.length === 0) return null
  return snapshots.value[snapshots.value.length - 1]
})

const chartOption = computed(() => {
  if (snapshots.value.length < 2) {
    return {}
  }

  const timestamps = snapshots.value.map(s => new Date(s.recorded_at).getTime())

  return {
    grid: {
      left: '60',
      right: '20',
      bottom: '60',
      top: '40',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross'
      },
      backgroundColor: isDark.value ? '#1f2937' : '#ffffff',
      borderColor: isDark.value ? '#374151' : '#e5e7eb',
      borderWidth: 1,
      textStyle: {
        color: isDark.value ? '#f3f4f6' : '#1f2937'
      },
      formatter: function(params) {
        const date = new Date(params[0].value[0]).toLocaleString('de-DE')
        const separatorColor = isDark.value ? '#4b5563' : '#e5e7eb'
        let result = `<strong>${date}</strong><br/>`
        let total = 0
        params.forEach(param => {
          const value = param.value[1]
          total += value
          result += `${param.marker} ${param.seriesName}: <strong>${formatSize(value)}</strong><br/>`
        })
        result += `<hr style="margin: 4px 0; border-color: ${separatorColor}"/>Total: <strong>${formatSize(total)}</strong>`
        return result
      }
    },
    legend: {
      top: '0',
      left: 'center',
      data: ['Raw Metrics', '1-Min Aggregates', '5-Min Aggregates', 'Hourly Aggregates', 'Daily Aggregates'],
      textStyle: {
        color: isDark.value ? '#f3f4f6' : '#1f2937'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        formatter: function(value) {
          const date = new Date(value)
          return date.toLocaleDateString('de-DE', { day: '2-digit', month: '2-digit' })
        },
        rotate: 0,
        color: isDark.value ? '#9ca3af' : '#6b7280'
      },
      axisLine: {
        lineStyle: {
          color: isDark.value ? '#4b5563' : '#d1d5db'
        }
      }
    },
    yAxis: {
      type: 'value',
      axisLabel: {
        formatter: function(value) {
          return formatSize(value)
        },
        color: isDark.value ? '#9ca3af' : '#6b7280'
      },
      axisLine: {
        lineStyle: {
          color: isDark.value ? '#4b5563' : '#d1d5db'
        }
      },
      splitLine: {
        lineStyle: {
          color: isDark.value ? '#374151' : '#e5e7eb'
        }
      }
    },
    series: [
      {
        name: 'Raw Metrics',
        type: 'line',
        stack: 'total',
        areaStyle: {
          color: themeColors.value[0] + '99' // 60% opacity
        },
        lineStyle: {
          color: themeColors.value[0],
          width: 2
        },
        itemStyle: {
          color: themeColors.value[0]
        },
        smooth: true,
        data: snapshots.value.map(s => [new Date(s.recorded_at).getTime(), s.raw_size_mb])
      },
      {
        name: '1-Min Aggregates',
        type: 'line',
        stack: 'total',
        areaStyle: {
          color: themeColors.value[1] + '99' // 60% opacity
        },
        lineStyle: {
          color: themeColors.value[1],
          width: 2
        },
        itemStyle: {
          color: themeColors.value[1]
        },
        smooth: true,
        data: snapshots.value.map(s => [new Date(s.recorded_at).getTime(), s.one_min_size_mb])
      },
      {
        name: '5-Min Aggregates',
        type: 'line',
        stack: 'total',
        areaStyle: {
          color: themeColors.value[2] + '99' // 60% opacity
        },
        lineStyle: {
          color: themeColors.value[2],
          width: 2
        },
        itemStyle: {
          color: themeColors.value[2]
        },
        smooth: true,
        data: snapshots.value.map(s => [new Date(s.recorded_at).getTime(), s.five_min_size_mb])
      },
      {
        name: 'Hourly Aggregates',
        type: 'line',
        stack: 'total',
        areaStyle: {
          color: themeColors.value[3] + '99' // 60% opacity
        },
        lineStyle: {
          color: themeColors.value[3],
          width: 2
        },
        itemStyle: {
          color: themeColors.value[3]
        },
        smooth: true,
        data: snapshots.value.map(s => [new Date(s.recorded_at).getTime(), s.hourly_size_mb])
      },
      {
        name: 'Daily Aggregates',
        type: 'line',
        stack: 'total',
        areaStyle: {
          color: themeColors.value[4] + '99' // 60% opacity
        },
        lineStyle: {
          color: themeColors.value[4],
          width: 2
        },
        itemStyle: {
          color: themeColors.value[4]
        },
        smooth: true,
        data: snapshots.value.map(s => [new Date(s.recorded_at).getTime(), s.daily_size_mb || 0])
      }
    ]
  }
})

async function loadStorageHistory() {
  loading.value = true
  error.value = ''

  try {
    const response = await getStorageHistory()
    snapshots.value = response.snapshots || []
    trend.value = response.trend || null
  } catch (err) {
    console.error('Failed to load storage history:', err)
    error.value = err.message || 'Failed to load storage history'
  } finally {
    loading.value = false
  }
}

async function recordSnapshot() {
  recording.value = true
  error.value = ''

  try {
    await recordStorageSnapshot()
    await loadStorageHistory()
  } catch (err) {
    console.error('Failed to record snapshot:', err)
    error.value = err.message || 'Failed to record snapshot'
  } finally {
    recording.value = false
  }
}

function formatSize(mb) {
  if (mb < 1) {
    return `${(mb * 1024).toFixed(2)} KB`
  } else if (mb < 1024) {
    return `${mb.toFixed(2)} MB`
  } else {
    return `${(mb / 1024).toFixed(2)} GB`
  }
}

function formatDate(dateString) {
  return new Date(dateString).toLocaleString()
}

onMounted(() => {
  loadStorageHistory()
})
</script>
