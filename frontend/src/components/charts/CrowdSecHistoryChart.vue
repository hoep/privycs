<template>
  <div class="crowdsec-history-chart">
    <div ref="chartRef" class="w-full" :style="{ height: chartHeight }"></div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'

const props = defineProps({
  historyData: {
    type: Array,
    default: () => []
  },
  metricField: {
    type: String,
    default: 'active_bans'
  },
  chartHeight: {
    type: String,
    default: '300px'
  },
  isDark: {
    type: Boolean,
    default: false
  },
  title: {
    type: String,
    default: ''
  },
  color: {
    type: String,
    default: '#9333ea' // purple
  }
})

const chartRef = ref(null)
let chartInstance = null

// Process history data for chart
const processedData = computed(() => {
  if (!props.historyData || props.historyData.length === 0) {
    return { times: [], values: [] }
  }

  const sorted = [...props.historyData].sort((a, b) =>
    new Date(a.time) - new Date(b.time)
  )

  return {
    times: sorted.map(d => {
      const date = new Date(d.time)
      return date.toLocaleTimeString('de-DE', {
        hour: '2-digit',
        minute: '2-digit'
      })
    }),
    values: sorted.map(d => d[props.metricField] || 0)
  }
})

// Calculate statistics
const stats = computed(() => {
  const values = processedData.value.values
  if (values.length === 0) return { current: 0, avg: 0, peak: 0, min: 0 }

  const sum = values.reduce((acc, val) => acc + val, 0)
  return {
    current: values[values.length - 1] || 0,
    avg: Math.round(sum / values.length),
    peak: Math.max(...values),
    min: Math.min(...values)
  }
})

// ECharts option configuration
const chartOption = computed(() => ({
  grid: {
    left: 60,
    right: 30,
    top: 40,
    bottom: 40
  },
  xAxis: {
    type: 'category',
    data: processedData.value.times,
    boundaryGap: false,
    axisLine: {
      lineStyle: {
        color: props.isDark ? '#4b5563' : '#d1d5db'
      }
    },
    axisLabel: {
      color: props.isDark ? '#9ca3af' : '#6b7280',
      fontSize: 11,
      rotate: 45
    },
    splitLine: {
      show: false
    }
  },
  yAxis: {
    type: 'value',
    axisLine: {
      show: true,
      lineStyle: {
        color: props.isDark ? '#4b5563' : '#d1d5db'
      }
    },
    axisLabel: {
      color: props.isDark ? '#9ca3af' : '#6b7280',
      fontSize: 11
    },
    splitLine: {
      lineStyle: {
        color: props.isDark ? '#374151' : '#e5e7eb',
        type: 'dashed'
      }
    }
  },
  tooltip: {
    trigger: 'axis',
    backgroundColor: props.isDark ? 'rgba(30, 41, 59, 0.95)' : 'rgba(255, 255, 255, 0.95)',
    borderColor: props.isDark ? '#475569' : '#e5e7eb',
    borderWidth: 1,
    textStyle: {
      color: props.isDark ? '#f1f5f9' : '#1f2937',
      fontSize: 12
    },
    formatter: (params) => {
      if (!params || params.length === 0) return ''
      const param = params[0]
      return `
        <div style="font-weight: 600; margin-bottom: 4px;">${param.name}</div>
        <div style="display: flex; align-items: center; gap: 6px;">
          <span style="display: inline-block; width: 10px; height: 10px; border-radius: 50%; background: ${props.color};"></span>
          <span>${props.title}: <strong>${param.value}</strong></span>
        </div>
      `
    }
  },
  series: [
    {
      name: props.title,
      type: 'line',
      smooth: true,
      symbol: 'circle',
      symbolSize: 6,
      data: processedData.value.values,
      lineStyle: {
        width: 3,
        color: props.color
      },
      itemStyle: {
        color: props.color
      },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: props.color + '40' },
          { offset: 1, color: props.color + '10' }
        ])
      }
    }
  ]
}))

// Initialize chart
const initChart = async () => {
  await nextTick()
  if (!chartRef.value) return

  // Dispose existing instance
  if (chartInstance) {
    chartInstance.dispose()
  }

  chartInstance = echarts.init(chartRef.value, props.isDark ? 'dark' : 'light')
  chartInstance.setOption(chartOption.value)
}

// Handle resize
const handleResize = () => {
  if (chartInstance) {
    chartInstance.resize()
  }
}

// Watch for data changes
watch(() => props.historyData, () => {
  if (chartInstance) {
    chartInstance.setOption(chartOption.value)
  }
}, { deep: true })

// Watch for theme changes
watch(() => props.isDark, () => {
  initChart()
})

// Lifecycle
onMounted(() => {
  initChart()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.dispose()
  }
  window.removeEventListener('resize', handleResize)
})

// Expose stats for parent component
defineExpose({ stats })
</script>

<style scoped>
.crowdsec-history-chart {
  width: 100%;
}
</style>
