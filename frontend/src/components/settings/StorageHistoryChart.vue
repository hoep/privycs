<template>
  <div class="scard">
    <div class="scard-h">
      <span class="ci"><ChartBarIcon class="h-5 w-5" /></span>
      <div>
        <b>Storage History</b>
        <div class="sub">Track storage usage over time and monitor growth trends</div>
      </div>
      <button
        @click="recordSnapshot"
        :disabled="recording"
        class="btn btn-primary btn-sm"
        style="margin-left:auto"
      >
        <ArrowPathIcon v-if="recording" class="animate-spin -ml-1 mr-2 h-4 w-4" />
        <CameraIcon v-else class="-ml-1 mr-2 h-5 w-5" />
        {{ recording ? 'Recording...' : 'Record Snapshot' }}
      </button>
    </div>

    <div class="scard-b">
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="chrome-note danger">
        <ExclamationTriangleIcon class="h-5 w-5" style="color:var(--danger-fg);flex:none" />
        <p class="txt" style="margin:0">{{ error }}</p>
      </div>

      <!-- Current Storage Overview -->
      <div v-else-if="currentSnapshot" class="space-y-6">
        <div class="stiles" style="grid-template-columns:repeat(auto-fit,minmax(150px,1fr));margin-bottom:0">
          <div class="stile">
            <div class="l">Total Storage</div>
            <div class="v sm">{{ formatSize(currentSnapshot.total_size_mb) }}</div>
          </div>
          <div class="stile">
            <div class="l">Raw Metrics</div>
            <div class="v sm">{{ formatSize(currentSnapshot.raw_size_mb) }}</div>
          </div>
          <div class="stile">
            <div class="l">1-Min Aggregates</div>
            <div class="v sm">{{ formatSize(currentSnapshot.one_min_size_mb) }}</div>
          </div>
          <div class="stile">
            <div class="l">5-Min Aggregates</div>
            <div class="v sm">{{ formatSize(currentSnapshot.five_min_size_mb) }}</div>
          </div>
          <div class="stile">
            <div class="l">Hourly Aggregates</div>
            <div class="v sm">{{ formatSize(currentSnapshot.hourly_size_mb) }}</div>
          </div>
          <div class="stile">
            <div class="l">Daily Aggregates</div>
            <div class="v sm">{{ formatSize(currentSnapshot.daily_size_mb || 0) }}</div>
          </div>
        </div>

        <!-- Trend Analysis -->
        <div v-if="trend" class="chrome-note">
          <ChartBarIcon class="h-5 w-5" style="color:var(--teal);flex:none" />
          <div class="flex-1">
            <div class="ttl">Growth Trend Analysis</div>
            <div class="mt-2 txt space-y-1">
              <p style="margin:0">Growth Rate: <span class="font-semibold" style="color:var(--fg)">{{ trend.growth_rate_mb_per_day.toFixed(2) }} MB/day</span></p>
              <p style="margin:0">7-Day Projection: <span class="font-semibold" style="color:var(--fg)">{{ formatSize(trend.projected_size_7days_mb) }}</span></p>
              <p style="margin:0">30-Day Projection: <span class="font-semibold" style="color:var(--fg)">{{ formatSize(trend.projected_size_30days_mb) }}</span></p>
              <p class="fh" style="margin:4px 0 0">Based on {{ trend.days_analyzed }} days of data</p>
            </div>
          </div>
        </div>

        <!-- Storage History Chart -->
        <div v-if="snapshots.length > 1">
          <div class="ttl mb-4">Storage Trend (Last 30 Days)</div>
          <div class="h-64">
            <v-chart :option="chartOption" :theme="currentTheme" autoresize />
          </div>
        </div>

        <!-- Single Snapshot Message -->
        <div v-else-if="snapshots.length === 1" class="chrome-note">
          <ChartBarIcon class="h-5 w-5" style="color:var(--teal);flex:none" />
          <div>
            <div class="ttl">First Snapshot Recorded</div>
            <p class="mt-1 txt" style="margin:4px 0 0">
              Record another snapshot tomorrow to see storage trends and growth projections.
              The system tracks one snapshot per day.
            </p>
          </div>
        </div>

        <!-- Last Updated -->
        <div class="fh" style="margin:0">
          Last updated: {{ formatDate(currentSnapshot.recorded_at) }}
        </div>
      </div>

      <!-- No Data State -->
      <div v-else class="text-center py-12">
        <ChartBarIcon class="mx-auto h-12 w-12" style="color:var(--fg-4)" />
        <div class="ttl mt-2">No storage data</div>
        <p class="mt-1 txt">Record your first snapshot to start tracking</p>
        <div class="mt-6">
          <button
            @click="recordSnapshot"
            type="button"
            class="btn btn-primary btn-sm"
          >
            <CameraIcon class="-ml-1 mr-2 h-5 w-5" />
            Record First Snapshot
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDateTime, showDayMonth } from '@/utils/dateTime'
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
        const date = showDateTime(params[0].value[0])
        const separatorColor = isDark.value ? '#4b5563' : '#e5e7eb'
        let result = `<strong>${date}</strong><br/>`
        let total = 0
        params.forEach(param => {
          const value = param.value[1]
          total += value
          result += `${param.marker} ${param.seriesName}: <strong>${formatSize(value)}</strong><br/>`
        })
        result += `<hr style="margin: 4px 0; border-color: ${separatorColor}"/>${tr('Total:')} <strong>${formatSize(total)}</strong>`
        return result
      }
    },
    legend: {
      top: '0',
      left: 'center',
      data: [tr('Raw Metrics'), tr('1-Min Aggregates'), tr('5-Min Aggregates'), tr('Hourly Aggregates'), tr('Daily Aggregates')],
      textStyle: {
        color: isDark.value ? '#f3f4f6' : '#1f2937'
      }
    },
    xAxis: {
      type: 'time',
      axisLabel: {
        formatter: function(value) {
          const date = new Date(value)
          return showDayMonth(date)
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
        name: tr('Raw Metrics'),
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
        name: tr('1-Min Aggregates'),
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
        name: tr('5-Min Aggregates'),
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
        name: tr('Hourly Aggregates'),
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
        name: tr('Daily Aggregates'),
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
    error.value = err.message || tr('Failed to load storage history')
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
    error.value = err.message || tr('Failed to record snapshot')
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
  return showDateTime(dateString)
}

onMounted(() => {
  loadStorageHistory()
})
</script>

<style scoped>
.chrome-note {
  display: flex;
  gap: 12px;
  padding: 14px 16px;
  border: 1px solid var(--line-teal, var(--line));
  border-radius: 12px;
  background: var(--surface-2);
}
.chrome-note.danger {
  align-items: center;
  border-color: var(--line);
}
</style>
