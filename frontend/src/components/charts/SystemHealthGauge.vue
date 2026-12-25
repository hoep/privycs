<template>
  <div ref="chartRef" class="w-full h-full"></div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { useChartTheme } from '@/composables/useChartTheme'

// Use chart theme for dynamic semantic colors
const { semanticColors, tooltipColors } = useChartTheme()

// Props
const props = defineProps({
  cpuUsage: {
    type: Number,
    default: 0
  },
  memoryUsage: {
    type: Number,
    default: 0
  },
  vpnHealth: {
    type: Number,
    default: 0
  },
  sslHealth: {
    type: Number,
    default: 0
  },
  metricsFlow: {
    type: Number,
    default: 0
  },
  isDark: {
    type: Boolean,
    default: false
  }
})

// State
const chartRef = ref(null)
let chartInstance = null

// Color scheme based on value thresholds - uses theme semantic colors
const getColor = (value, type) => {
  // Get semantic colors from theme (success = green, warning = amber, error = red)
  const success = semanticColors.value?.success || '#10B981'
  const warning = semanticColors.value?.warning || '#F59E0B'
  const error = semanticColors.value?.error || '#EF4444'

  // For CPU and Memory: lower is better (green), higher is worse (red)
  // For VPN, SSL, Metrics: higher is better
  if (type === 'cpu' || type === 'memory') {
    // CPU/Memory: lower is better
    if (value <= 60) return success
    if (value <= 80) return warning
    return error
  } else {
    // VPN, SSL, Metrics: higher is better
    if (value >= 80) return success
    if (value >= 50) return warning
    return error
  }
}

// Gauge data configuration - 5 metrics stacked vertically in center
const gaugeData = computed(() => [
  {
    value: Math.round(props.cpuUsage),
    name: tr('CPU'),
    title: {
      offsetCenter: ['0%', '-45%']
    },
    detail: {
      valueAnimation: true,
      offsetCenter: ['0%', '-35%']
    },
    itemStyle: {
      color: getColor(props.cpuUsage, 'cpu')
    }
  },
  {
    value: Math.round(props.memoryUsage),
    name: tr('Memory'),
    title: {
      offsetCenter: ['0%', '-22%']
    },
    detail: {
      valueAnimation: true,
      offsetCenter: ['0%', '-12%']
    },
    itemStyle: {
      color: getColor(props.memoryUsage, 'memory')
    }
  },
  {
    value: Math.round(props.sslHealth),
    name: tr('SSL'),
    title: {
      offsetCenter: ['0%', '1%']
    },
    detail: {
      valueAnimation: true,
      offsetCenter: ['0%', '11%']
    },
    itemStyle: {
      color: getColor(props.sslHealth, 'ssl')
    }
  },
  {
    value: Math.round(props.vpnHealth),
    name: tr('VPN'),
    title: {
      offsetCenter: ['0%', '24%']
    },
    detail: {
      valueAnimation: true,
      offsetCenter: ['0%', '34%']
    },
    itemStyle: {
      color: getColor(props.vpnHealth, 'vpn')
    }
  },
  {
    value: Math.round(props.metricsFlow),
    name: tr('Metrics'),
    title: {
      offsetCenter: ['0%', '47%']
    },
    detail: {
      valueAnimation: true,
      offsetCenter: ['0%', '57%']
    },
    itemStyle: {
      color: getColor(props.metricsFlow, 'metrics')
    }
  }
])

// ECharts option configuration - 5 concentric rings
const chartOption = computed(() => ({
  grid: {
    left: 0,
    right: 0,
    top: 0,
    bottom: 0
  },
  series: [
    {
      type: 'gauge',
      startAngle: 90,
      endAngle: -270,
      center: ['50%', '50%'],
      radius: '98%',
      pointer: {
        show: false
      },
      progress: {
        show: true,
        overlap: false,
        roundCap: true,
        clip: false,
        itemStyle: {
          borderWidth: 1,
          borderColor: tooltipColors.value.axisLineColor
        }
      },
      axisLine: {
        lineStyle: {
          width: 35,
          color: [[1, tooltipColors.value.splitLineColor]]
        }
      },
      splitLine: {
        show: false
      },
      axisTick: {
        show: false
      },
      axisLabel: {
        show: false
      },
      data: gaugeData.value,
      title: {
        fontSize: 10,
        fontWeight: 500,
        color: tooltipColors.value.axisLabelColor
      },
      detail: {
        width: 36,
        height: 12,
        fontSize: 11,
        fontWeight: 600,
        color: 'inherit',
        borderColor: 'inherit',
        borderRadius: 16,
        borderWidth: 1,
        formatter: '{value}%'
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

  // Initialize new instance
  chartInstance = echarts.init(chartRef.value, null, {
    renderer: 'canvas'
  })

  // Set initial options
  chartInstance.setOption(chartOption.value)
}

// Update chart on data changes or theme changes
watch(
  () => [props.cpuUsage, props.memoryUsage, props.vpnHealth, props.isDark, semanticColors.value],
  () => {
    if (chartInstance) {
      chartInstance.setOption(chartOption.value, { notMerge: true })
    }
  },
  { deep: true }
)

// Handle resize
const handleResize = () => {
  if (chartInstance) {
    chartInstance.resize()
  }
}

// Lifecycle
onMounted(() => {
  initChart()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (chartInstance) {
    chartInstance.dispose()
    chartInstance = null
  }
})
</script>

<style scoped>
/* Ensure chart container fills available space */
</style>
