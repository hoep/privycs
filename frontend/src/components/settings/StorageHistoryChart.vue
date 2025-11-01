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
        class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <ArrowPathIcon v-if="recording" class="animate-spin -ml-1 mr-2 h-4 w-4" />
        <CameraIcon v-else class="-ml-1 mr-2 h-5 w-5" />
        {{ recording ? 'Recording...' : 'Record Snapshot' }}
      </button>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="rounded-md bg-red-50 dark:bg-red-900/20 p-4">
      <div class="flex">
        <ExclamationTriangleIcon class="h-5 w-5 text-red-400" />
        <div class="ml-3">
          <p class="text-sm text-red-700 dark:text-red-400">{{ error }}</p>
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
      <div v-if="trend" class="bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4">
        <div class="flex">
          <ChartBarIcon class="h-5 w-5 text-blue-400" />
          <div class="ml-3 flex-1">
            <h4 class="text-sm font-medium text-blue-800 dark:text-blue-300">Growth Trend Analysis</h4>
            <div class="mt-2 text-sm text-blue-700 dark:text-blue-400 space-y-1">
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
          <canvas ref="chartCanvas"></canvas>
        </div>
      </div>

      <!-- Single Snapshot Message -->
      <div v-else-if="snapshots.length === 1" class="mt-6 bg-blue-50 dark:bg-blue-900/20 rounded-lg p-4">
        <div class="flex">
          <ChartBarIcon class="h-5 w-5 text-blue-400" />
          <div class="ml-3">
            <h4 class="text-sm font-medium text-blue-800 dark:text-blue-300">First Snapshot Recorded</h4>
            <p class="mt-1 text-sm text-blue-700 dark:text-blue-400">
              Record another snapshot tomorrow to see storage trends and growth projections.
              The system tracks one snapshot per day.
            </p>
          </div>
        </div>
      </div>

      <!-- Per-Table Breakdown -->
      <div v-if="currentSnapshot.per_table_sizes" class="mt-6">
        <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-4">Storage Breakdown by Table</h4>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div
            v-for="(tableData, tableName) in currentSnapshot.per_table_sizes"
            :key="tableName"
            class="bg-gray-50 dark:bg-gray-700 rounded-lg p-3"
          >
            <!-- Table Header with Name and Savings -->
            <div class="flex items-center justify-between mb-2">
              <span class="text-xs font-semibold text-gray-900 dark:text-white">{{ tableName }}</span>
              <div class="text-right">
                <div class="text-xs font-semibold" :class="tableData.savings_percent > 0 ? 'text-green-600 dark:text-green-400' : 'text-gray-500 dark:text-gray-400'">
                  {{ tableData.savings_percent.toFixed(2) }}% saved
                </div>
              </div>
            </div>

            <!-- Size Breakdown -->
            <div class="grid grid-cols-2 gap-2 mb-2 text-xs">
              <div>
                <div class="text-gray-500 dark:text-gray-400">Current:</div>
                <div class="font-semibold text-gray-900 dark:text-white">{{ formatSize(tableData.current_size_mb) }}</div>
              </div>
              <div>
                <div class="text-gray-500 dark:text-gray-400">Target:</div>
                <div class="font-semibold text-gray-900 dark:text-white">{{ formatSize(tableData.target_size_mb) }}</div>
              </div>
            </div>

            <!-- Detailed Breakdown -->
            <div class="space-y-1 text-xs mb-2">
              <div class="flex justify-between">
                <span class="text-gray-600 dark:text-gray-400">Raw Data (will be deleted):</span>
                <span class="font-medium text-red-600 dark:text-red-400">{{ formatSize(tableData.raw_size_mb) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-gray-600 dark:text-gray-400">1-Min Aggregates (kept):</span>
                <span class="font-medium text-green-600 dark:text-green-400">{{ formatSize(tableData.one_min_size_mb) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-gray-600 dark:text-gray-400">5-Min Aggregates (kept):</span>
                <span class="font-medium text-green-600 dark:text-green-400">{{ formatSize(tableData.five_min_size_mb) }}</span>
              </div>
            </div>

            <!-- Progress Bar showing Current vs Target -->
            <div class="w-full bg-gray-200 dark:bg-gray-600 rounded-full h-2 overflow-hidden">
              <div class="h-full flex">
                <!-- Raw data (red - will be deleted) -->
                <div
                  class="bg-red-500 dark:bg-red-600 h-full transition-all"
                  :style="{ width: `${(tableData.raw_size_mb / tableData.current_size_mb) * 100}%` }"
                  :title="`Raw: ${formatSize(tableData.raw_size_mb)}`"
                ></div>
                <!-- 1-min aggregates (green - kept) -->
                <div
                  class="bg-green-500 dark:bg-green-600 h-full transition-all"
                  :style="{ width: `${(tableData.one_min_size_mb / tableData.current_size_mb) * 100}%` }"
                  :title="`1-Min: ${formatSize(tableData.one_min_size_mb)}`"
                ></div>
                <!-- 5-min aggregates (blue - kept) -->
                <div
                  class="bg-blue-500 dark:bg-blue-600 h-full transition-all"
                  :style="{ width: `${(tableData.five_min_size_mb / tableData.current_size_mb) * 100}%` }"
                  :title="`5-Min: ${formatSize(tableData.five_min_size_mb)}`"
                ></div>
              </div>
            </div>

            <!-- Legend for Progress Bar -->
            <div class="flex justify-between mt-1.5 text-xs">
              <div class="flex items-center gap-2">
                <div class="flex items-center gap-1">
                  <div class="w-2 h-2 rounded bg-red-500"></div>
                  <span class="text-gray-600 dark:text-gray-400">Raw</span>
                </div>
                <div class="flex items-center gap-1">
                  <div class="w-2 h-2 rounded bg-green-500"></div>
                  <span class="text-gray-600 dark:text-gray-400">1-Min</span>
                </div>
                <div class="flex items-center gap-1">
                  <div class="w-2 h-2 rounded bg-blue-500"></div>
                  <span class="text-gray-600 dark:text-gray-400">5-Min</span>
                </div>
              </div>
              <div class="text-gray-600 dark:text-gray-400">
                Savings: <span class="font-semibold text-green-600 dark:text-green-400">{{ formatSize(tableData.savings_mb) }}</span>
              </div>
            </div>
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
          class="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
        >
          <CameraIcon class="-ml-1 mr-2 h-5 w-5" />
          Record First Snapshot
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed, watch, nextTick } from 'vue'
import { CameraIcon, ChartBarIcon, ExclamationTriangleIcon, ArrowPathIcon } from '@heroicons/vue/24/outline'
import { getStorageHistory, recordStorageSnapshot } from '../../services/dataRetentionApi'
import Chart from 'chart.js/auto'
import 'chartjs-adapter-date-fns'

const loading = ref(true)
const recording = ref(false)
const error = ref('')
const snapshots = ref([])
const trend = ref(null)
const chartCanvas = ref(null)
let chartInstance = null

const currentSnapshot = computed(() => {
  if (snapshots.value.length === 0) return null
  return snapshots.value[snapshots.value.length - 1]
})

async function loadStorageHistory() {
  loading.value = true
  error.value = ''

  try {
    const response = await getStorageHistory()
    snapshots.value = response.snapshots || []
    trend.value = response.trend || null
    // Chart rendering is handled by watch()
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

function renderChart() {
  if (!chartCanvas.value || snapshots.value.length < 2) {
    console.log('Chart render skipped - canvas:', !!chartCanvas.value, 'snapshots:', snapshots.value.length)
    return
  }

  console.log('Rendering chart with', snapshots.value.length, 'snapshots')

  // Destroy existing chart
  if (chartInstance) {
    chartInstance.destroy()
  }

  // Calculate dynamic label thinning based on data points
  // - Less than 24 points (1 day hourly): show all labels (unit: hour)
  // - 24-168 points (1-7 days hourly): show day labels, max 10 ticks
  // - 168-720 points (7-30 days hourly): show day labels, max 15 ticks
  // - More than 720 points (30+ days): show week labels, max 20 ticks
  const dataPoints = snapshots.value.length
  let timeUnit = 'day'
  let maxTicks = 10

  if (dataPoints < 24) {
    timeUnit = 'hour'
    maxTicks = Math.min(dataPoints, 12)
  } else if (dataPoints < 168) {
    timeUnit = 'day'
    maxTicks = 10
  } else if (dataPoints < 720) {
    timeUnit = 'day'
    maxTicks = 15
  } else {
    timeUnit = 'week'
    maxTicks = 20
  }

  console.log(`Chart config: ${dataPoints} points -> unit=${timeUnit}, maxTicks=${maxTicks}`)

  const ctx = chartCanvas.value.getContext('2d')

  chartInstance = new Chart(ctx, {
    type: 'line',
    data: {
      datasets: [
        {
          label: 'Raw Metrics',
          data: snapshots.value.map(s => ({
            x: new Date(s.recorded_at),
            y: s.raw_size_mb
          })),
          backgroundColor: 'rgba(239, 68, 68, 0.6)',
          borderColor: 'rgb(239, 68, 68)',
          borderWidth: 2,
          fill: true,
          tension: 0.4,
          pointRadius: 3,
          pointHoverRadius: 5
        },
        {
          label: '1-Min Aggregates',
          data: snapshots.value.map(s => ({
            x: new Date(s.recorded_at),
            y: s.one_min_size_mb
          })),
          backgroundColor: 'rgba(34, 197, 94, 0.6)',
          borderColor: 'rgb(34, 197, 94)',
          borderWidth: 2,
          fill: true,
          tension: 0.4,
          pointRadius: 3,
          pointHoverRadius: 5
        },
        {
          label: '5-Min Aggregates',
          data: snapshots.value.map(s => ({
            x: new Date(s.recorded_at),
            y: s.five_min_size_mb
          })),
          backgroundColor: 'rgba(59, 130, 246, 0.6)',
          borderColor: 'rgb(59, 130, 246)',
          borderWidth: 2,
          fill: true,
          tension: 0.4,
          pointRadius: 3,
          pointHoverRadius: 5
        },
        {
          label: 'Hourly Aggregates',
          data: snapshots.value.map(s => ({
            x: new Date(s.recorded_at),
            y: s.hourly_size_mb
          })),
          backgroundColor: 'rgba(168, 85, 247, 0.6)',
          borderColor: 'rgb(168, 85, 247)',
          borderWidth: 2,
          fill: true,
          tension: 0.4,
          pointRadius: 3,
          pointHoverRadius: 5
        },
        {
          label: 'Daily Aggregates',
          data: snapshots.value.map(s => ({
            x: new Date(s.recorded_at),
            y: s.daily_size_mb || 0
          })),
          backgroundColor: 'rgba(236, 72, 153, 0.6)',
          borderColor: 'rgb(236, 72, 153)',
          borderWidth: 2,
          fill: true,
          tension: 0.4,
          pointRadius: 3,
          pointHoverRadius: 5
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: {
        mode: 'index',
        intersect: false,
      },
      scales: {
        x: {
          type: 'time',
          stacked: true,
          time: {
            unit: timeUnit,
            displayFormats: {
              hour: 'dd.MM HH:mm',
              day: 'dd.MM',
              week: 'dd.MM'
            },
            tooltipFormat: 'dd.MM.yyyy HH:mm'
          },
          grid: {
            display: true,
            color: 'rgba(0, 0, 0, 0.05)'
          },
          ticks: {
            font: {
              size: 11
            },
            maxRotation: 45,
            minRotation: 0,
            autoSkip: true,
            maxTicksLimit: maxTicks,
            source: 'auto'
          }
        },
        y: {
          stacked: true,
          beginAtZero: true,
          grid: {
            color: 'rgba(0, 0, 0, 0.05)'
          },
          ticks: {
            font: {
              size: 11
            },
            callback: function(value) {
              const gb = value / 1024
              if (gb < 1) {
                return value.toFixed(0) + ' MB'
              } else if (gb < 10) {
                return gb.toFixed(1) + ' GB'
              } else {
                return gb.toFixed(0) + ' GB'
              }
            },
            maxTicksLimit: 8
          }
        }
      },
      plugins: {
        legend: {
          position: 'top',
          labels: {
            usePointStyle: true,
            pointStyle: 'rect',
            padding: 15,
            font: {
              size: 12
            }
          }
        },
        tooltip: {
          backgroundColor: 'rgba(0, 0, 0, 0.8)',
          padding: 12,
          titleFont: {
            size: 13
          },
          bodyFont: {
            size: 12
          },
          callbacks: {
            label: function(context) {
              let label = context.dataset.label || ''
              if (label) {
                label += ': '
              }
              if (context.parsed.y !== null) {
                label += formatSize(context.parsed.y)
              }
              return label
            },
            footer: function(tooltipItems) {
              let total = 0
              tooltipItems.forEach(item => {
                total += item.parsed.y
              })
              return 'Total: ' + formatSize(total)
            }
          }
        }
      }
    }
  })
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

watch(() => snapshots.value, async (newSnapshots) => {
  console.log('Snapshots changed:', newSnapshots.length)
  if (newSnapshots.length > 1) {
    // Wait for v-if to render the canvas
    await nextTick()
    await nextTick()
    renderChart()
  }
}, { deep: true })

onMounted(() => {
  loadStorageHistory()
})
</script>
