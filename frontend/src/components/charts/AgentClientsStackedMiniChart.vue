<template>
  <div class="agent-clients-stacked-mini-chart">
    <div v-if="isLoading" class="h-full flex items-center justify-center">
      <div class="text-text-tertiary text-xs">Loading...</div>
    </div>
    <div v-else-if="chartData.length === 0" class="h-full flex items-center justify-center text-text-tertiary">
      <div class="text-xs">No client data</div>
    </div>
    <v-chart
      v-else
      :option="chartOption"
      :theme="currentTheme"
      :autoresize="true"
      class="w-full h-full"
    />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { apiRequest } from '@/config/api.js'
import { useChartTheme } from '@/composables/useChartTheme'

// Register ECharts components
use([CanvasRenderer, BarChart, GridComponent, TooltipComponent])

const { currentTheme, tooltipColors } = useChartTheme()

const props = defineProps({
  agentId: {
    type: String,
    required: true
  },
  autoRefresh: {
    type: Boolean,
    default: true
  },
  refreshInterval: {
    type: Number,
    default: 15000
  }
})

// Official protocol brand colors (matching logo colors in unified interfaces table)
const COLORS = {
  wireguard: '#88171A',  // WireGuard brand red
  openvpn: '#EA7E20',    // OpenVPN brand orange
  ipsec: '#3B82F6'       // strongSwan/IPSec blue (text-info-500)
}

const isLoading = ref(true)
const chartData = ref([])
let refreshTimer = null

const fetchData = async () => {
  try {
    const response = await apiRequest(`/api/v1/agents/${props.agentId}/clients/history`)
    chartData.value = response.data || []
  } catch (err) {
    console.warn('Failed to fetch client history:', err)
  } finally {
    isLoading.value = false
  }
}

// Expose latest data point for parent to render legend
const latestPoint = computed(() => {
  if (chartData.value.length === 0) return null
  return chartData.value[chartData.value.length - 1]
})

defineExpose({ latestPoint, COLORS })

const chartOption = computed(() => {
  // Downsample to ~5-minute spacing (raw history is ~2 min) -- keep the last
  // point per 5-min bucket, then the most recent ~20 buckets, so bars stay wide
  // and readable like the top Connected Clients bar chart.
  const bucketMs = 5 * 60 * 1000
  const buckets = new Map()
  for (const p of chartData.value) {
    if (!p?.timestamp) continue
    buckets.set(Math.floor(new Date(p.timestamp).getTime() / bucketMs), p)
  }
  const data = Array.from(buckets.values()).slice(-20)

  return {
    grid: {
      left: 0,
      right: 0,
      top: 0,
      bottom: 0,
      containLabel: false
    },
    animation: true,
    animationDuration: 300,
    xAxis: {
      type: 'category',
      show: false,
      data: data.map((_, i) => i)
    },
    yAxis: {
      type: 'value',
      show: false,
      // Start at a sensible baseline (not 0) so small differences between bars
      // are visible -- same zoom logic as the top Connected Clients chart.
      min: (value) => Math.max(0, Math.floor(value.min - (value.max - value.min) * 0.6) - 1)
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      borderWidth: 1,
      padding: [6, 10],
      textStyle: {
        color: tooltipColors.value.textColor,
        fontSize: 11
      },
      appendToBody: true,
      extraCssText: 'z-index: 9999 !important;',
      formatter: (params) => {
        if (!params || params.length === 0) return ''
        const idx = params[0]?.dataIndex
        const point = data[idx]
        if (!point) return ''

        const time = new Date(point.timestamp).toLocaleTimeString('de-DE', {
          hour: '2-digit', minute: '2-digit'
        })

        let html = `<div style="font-size:10px;opacity:0.7;margin-bottom:4px;">${time}</div>`
        params.forEach(p => {
          if (p.value > 0) {
            html += `<div style="display:flex;align-items:center;gap:6px;margin-top:2px;">
              <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${p.color};"></span>
              <span style="font-size:11px;">${p.seriesName}: <b>${p.value}</b></span>
            </div>`
          }
        })
        return html
      }
    },
    series: [
      {
        name: 'WireGuard',
        type: 'bar',
        stack: 'clients',
        data: data.map(p => p.wireguard_clients || 0),
        barWidth: '70%',
        itemStyle: {
          color: COLORS.wireguard,
          borderRadius: [2, 2, 0, 0]
        }
      },
      {
        name: 'OpenVPN',
        type: 'bar',
        stack: 'clients',
        data: data.map(p => p.openvpn_clients || 0),
        barWidth: '70%',
        itemStyle: {
          color: COLORS.openvpn,
          borderRadius: [2, 2, 0, 0]
        }
      },
      {
        name: 'IPSec',
        type: 'bar',
        stack: 'clients',
        data: data.map(p => p.ipsec_clients || 0),
        barWidth: '70%',
        itemStyle: {
          color: COLORS.ipsec,
          borderRadius: [2, 2, 0, 0]
        }
      }
    ]
  }
})

onMounted(async () => {
  await nextTick()
  await fetchData()
  if (props.autoRefresh) {
    refreshTimer = setInterval(fetchData, props.refreshInterval)
  }
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
})
</script>

<style scoped>
.agent-clients-stacked-mini-chart {
  width: 100%;
  height: 100%;
  min-height: 80px;
}
</style>
