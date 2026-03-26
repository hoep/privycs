<template>
  <div class="w-full" :style="{ height: height }">
    <v-chart v-if="history.length > 1" :option="chartOption" :autoresize="true" style="width:100%;height:100%" />
  </div>
</template>

<script setup>
import { ref, computed, watch, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent } from 'echarts/components'
import VChart from 'vue-echarts'

use([CanvasRenderer, LineChart, GridComponent])

const props = defineProps({
  value: { type: Number, default: 0 },
  color: { type: String, default: '' },
  height: { type: String, default: '32px' },
  maxPoints: { type: Number, default: 30 },
})

const history = ref([])
let pushInterval = null

// Push new value every 5 seconds
function pushValue() {
  const v = typeof props.value === 'number' && !isNaN(props.value) ? props.value : 0
  history.value = [...history.value.slice(-(props.maxPoints - 1)), v]
}

// Initial push + interval
pushValue()
pushInterval = setInterval(pushValue, 5000)

// Also push immediately when value changes significantly
watch(() => props.value, (newVal, oldVal) => {
  if (Math.abs((newVal || 0) - (oldVal || 0)) > 1) {
    pushValue()
  }
})

onUnmounted(() => {
  if (pushInterval) clearInterval(pushInterval)
})

// Use theme-aware color or fallback
const lineColor = computed(() => {
  return props.color || 'var(--color-primary-500, #6366f1)'
})

const chartOption = computed(() => ({
  grid: { top: 2, right: 2, bottom: 2, left: 2 },
  xAxis: { show: false, type: 'category', data: history.value.map((_, i) => i) },
  yAxis: { show: false, type: 'value', min: 0, max: (v) => Math.max(v.max, 10) },
  series: [{
    type: 'line',
    data: history.value,
    smooth: true,
    showSymbol: false,
    lineStyle: { width: 1.5, color: lineColor.value },
    areaStyle: {
      color: {
        type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
        colorStops: [
          { offset: 0, color: lineColor.value.startsWith('var') ? 'rgba(99,102,241,0.3)' : lineColor.value + '4D' },
          { offset: 1, color: lineColor.value.startsWith('var') ? 'rgba(99,102,241,0.03)' : lineColor.value + '08' }
        ]
      }
    }
  }],
  animation: false,
}))
</script>
