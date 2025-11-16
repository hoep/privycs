<template>
  <div>
    <v-chart
      ref="chartRef"
      class="chart"
      :option="chartOption"
      :theme="isDarkMode ? 'dark' : 'light'"
      autoresize
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent
} from 'echarts/components'
import VChart from 'vue-echarts'

// Register ECharts components
use([
  CanvasRenderer,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent
])

const props = defineProps({
  data: {
    type: Array,
    required: true
  }
})

const chartRef = ref(null)

// Dark mode detection
const isDarkMode = ref(document.documentElement.classList.contains('dark'))
let darkModeObserver = null

// Calculate handshake age in seconds
const calculateHandshakeAge = (timestamp) => {
  if (!timestamp) return null
  const now = new Date()
  const handshake = new Date(timestamp)
  return Math.floor((now - handshake) / 1000)
}

// Categorize handshake ages into buckets
const handshakeBuckets = computed(() => {
  const buckets = {
    '0-30s': { label: '0-30s', count: 0, min: 0, max: 30 },
    '30s-1m': { label: '30s-1m', count: 0, min: 30, max: 60 },
    '1m-5m': { label: '1-5m', count: 0, min: 60, max: 300 },
    '5m-15m': { label: '5-15m', count: 0, min: 300, max: 900 },
    '15m-1h': { label: '15m-1h', count: 0, min: 900, max: 3600 },
    '1h-6h': { label: '1-6h', count: 0, min: 3600, max: 21600 },
    '6h-24h': { label: '6-24h', count: 0, min: 21600, max: 86400 },
    '24h+': { label: '24h+', count: 0, min: 86400, max: Infinity }
  }

  props.data.forEach(peer => {
    const age = calculateHandshakeAge(peer.last_handshake)
    if (age === null) return

    for (const bucket of Object.values(buckets)) {
      if (age >= bucket.min && age < bucket.max) {
        bucket.count++
        break
      }
    }
  })

  return Object.values(buckets)
})

// Extract bucket labels and counts
const bucketLabels = computed(() => handshakeBuckets.value.map(b => b.label))
const bucketCounts = computed(() => handshakeBuckets.value.map(b => b.count))

// Calculate max count for y-axis
const maxCount = computed(() => {
  const max = Math.max(...bucketCounts.value, 1)
  return Math.ceil(max * 1.1) // Add 10% padding
})

// Chart colors based on theme
const getColors = () => {
  if (isDarkMode.value) {
    return {
      barColor: '#60a5fa',  // blue-400
      barGradientStart: '#60a5fa',  // blue-400
      barGradientEnd: '#3b82f6',  // blue-500
      text: '#e5e7eb',  // gray-200
      grid: 'rgba(75, 85, 99, 0.3)'  // gray-600/30
    }
  } else {
    return {
      barColor: '#3b82f6',  // blue-600
      barGradientStart: '#60a5fa',  // blue-400
      barGradientEnd: '#2563eb',  // blue-700
      text: '#1f2937',  // gray-900
      grid: 'rgba(0, 0, 0, 0.1)'
    }
  }
}

// ECharts option
const chartOption = computed(() => {
  const colors = getColors()

  return {
    backgroundColor: 'transparent',
    grid: {
      left: '10%',
      right: '10%',
      bottom: '15%',
      top: '10%',
      containLabel: true
    },
    tooltip: {
      trigger: 'axis',
      confine: true,
      backgroundColor: isDarkMode.value ? 'rgba(31, 41, 55, 0.95)' : 'rgba(255, 255, 255, 0.95)',
      borderColor: isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)',
      borderWidth: 1,
      padding: 12,
      textStyle: {
        color: isDarkMode.value ? '#e5e7eb' : '#1f2937',
        fontSize: 13,
        fontFamily: 'Inter, system-ui, -apple-system, sans-serif'
      },
      axisPointer: {
        type: 'shadow',
        shadowStyle: {
          color: isDarkMode.value ? 'rgba(96, 165, 250, 0.1)' : 'rgba(59, 130, 246, 0.1)'
        }
      },
      formatter: (params) => {
        const bucket = params[0]
        const bucketLabel = bucket.axisValue
        const count = bucket.value
        const percentage = props.data.length > 0
          ? ((count / props.data.length) * 100).toFixed(1)
          : 0

        return `<div style="margin-bottom: 8px; font-weight: 600; color: ${isDarkMode.value ? '#f3f4f6' : '#111827'}; font-size: 13px; border-bottom: 1px solid ${isDarkMode.value ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'}; padding-bottom: 6px;">${bucketLabel}</div>
        <div style="margin-top: 6px;">
          <span style="color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
            Peers: <span style="font-weight: 600; color: ${isDarkMode.value ? '#f9fafb' : '#111827'};">${count}</span>
          </span>
        </div>
        <div style="margin-top: 6px;">
          <span style="color: ${isDarkMode.value ? '#d1d5db' : '#4b5563'}; font-size: 12px;">
            Percentage: <span style="font-weight: 600; color: ${isDarkMode.value ? '#f9fafb' : '#111827'};">${percentage}%</span>
          </span>
        </div>`
      }
    },
    xAxis: {
      type: 'category',
      data: bucketLabels.value,
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      },
      axisLabel: {
        color: colors.text,
        fontSize: 11,
        interval: 0,
        rotate: 0
      },
      splitLine: {
        show: false
      }
    },
    yAxis: {
      type: 'value',
      name: 'Peers',
      nameTextStyle: {
        color: colors.text,
        fontSize: 12
      },
      max: maxCount.value,
      axisLine: {
        lineStyle: {
          color: colors.grid
        }
      },
      axisLabel: {
        color: colors.text,
        fontSize: 11,
        formatter: '{value}'
      },
      splitLine: {
        lineStyle: {
          color: colors.grid
        }
      }
    },
    series: [
      {
        name: 'Peers',
        type: 'bar',
        data: bucketCounts.value,
        itemStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              {
                offset: 0,
                color: colors.barGradientStart
              },
              {
                offset: 1,
                color: colors.barGradientEnd
              }
            ]
          },
          borderRadius: [4, 4, 0, 0]
        },
        emphasis: {
          itemStyle: {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                {
                  offset: 0,
                  color: colors.barGradientStart
                },
                {
                  offset: 1,
                  color: colors.barColor
                }
              ]
            }
          }
        },
        barWidth: '60%',
        label: {
          show: true,
          position: 'top',
          color: colors.text,
          fontSize: 11,
          formatter: (params) => params.value > 0 ? params.value : ''
        }
      }
    ]
  }
})

// Watch for theme changes
watch(isDarkMode, () => {
  // Chart will automatically re-render with new theme
})

// Setup dark mode observer
onMounted(() => {
  darkModeObserver = new MutationObserver(() => {
    isDarkMode.value = document.documentElement.classList.contains('dark')
  })

  darkModeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class']
  })
})

onUnmounted(() => {
  if (darkModeObserver) {
    darkModeObserver.disconnect()
  }
})
</script>

<style scoped>
.chart {
  height: 320px;
  width: 100%;
}
</style>
