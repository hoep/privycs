<template>
  <div>
    <!-- Toolbar -->
    <div class="an-tools">
      <!-- Agent selector — driven by props, emits upward -->
      <Menu as="div" class="relative">
        <MenuButton class="an-sel">
          {{ selectedAgent || 'Select Agent' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-56 overflow-auto rounded-xl bg-[var(--card)] py-1 text-sm shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-[var(--line)]">
            <MenuItem v-for="agent in sortedAgents" :key="agent.id" v-slot="{ active }">
              <button
                @click="$emit('agent-changed', agent.id)"
                :class="[active ? 'bg-[var(--surface-2)]' : '', selectedAgent === agent.id ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']">
                {{ agent.id }}
              </button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <!-- Interface selector -->
      <Menu v-if="interfaces.length > 0" as="div" class="relative">
        <MenuButton class="an-sel">
          {{ selectedInterface || 'All Interfaces' }}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4"><path d="M6 9l6 6 6-6"/></svg>
        </MenuButton>
        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
          <MenuItems class="absolute z-10 mt-1 max-h-60 w-48 overflow-auto rounded-xl bg-[var(--card)] py-1 text-sm shadow-lg ring-1 ring-black ring-opacity-5 focus:outline-none border border-[var(--line)]">
            <MenuItem v-slot="{ active }">
              <button @click="selectedInterface = null" :class="[active ? 'bg-[var(--surface-2)]' : '', !selectedInterface ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']">All Interfaces</button>
            </MenuItem>
            <MenuItem v-for="iface in interfaces" :key="iface" v-slot="{ active }">
              <button @click="selectedInterface = iface" :class="[active ? 'bg-[var(--surface-2)]' : '', selectedInterface === iface ? 'text-[var(--teal)] font-medium' : 'text-[var(--fg-2)]', 'px-3 py-2 w-full text-left text-xs font-mono']">{{ iface }}</button>
            </MenuItem>
          </MenuItems>
        </transition>
      </Menu>

      <div class="an-spacer"></div>

      <!-- Time segments -->
      <div class="timeseg">
        <button
          v-for="range in timeRanges"
          :key="range.value"
          :class="{ on: timeRange === range.value }"
          @click="timeRange = range.value">
          {{ range.label }}
        </button>
      </div>

      <!-- Refresh -->
      <button class="iconbtn" @click="loadData()" :disabled="loading" aria-label="Refresh">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12a9 9 0 0 1 15-6.7L21 8M21 3v5h-5"/></svg>
      </button>

      <!-- Data source badge: reflects adaptive table selection (raw vs aggregated) -->
      <span class="an-agg" :class="{ raw: isRawData }">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M4 19V5M4 19h16M8 15v-4M12 15V8M16 15v-2"/></svg>
        {{ isRawData ? 'Raw Data' : 'Aggregated Data' }}
      </span>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="flex justify-center py-12">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-[var(--teal)]"></div>
    </div>

    <template v-else-if="chartData.length > 0">
      <!-- KPI cards -->
      <div class="dx-kpis">
        <!-- IP Frag Fails -->
        <div class="dx-kpi">
          <div class="top">
            <span class="l">IP Frag Fails</span>
            <span class="mk">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l9 16H3z"/><path d="M12 10v4M12 17h.01"/></svg>
            </span>
          </div>
          <div class="v">{{ formatNumber(latestStats.ipFragFails) }}</div>
          <div class="d">Packets dropped (DF bit set)</div>
        </div>

        <!-- IP Frag Creates -->
        <div class="dx-kpi">
          <div class="top">
            <span class="l">IP Frag Creates</span>
            <span class="mk">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="4" y="4" width="7" height="7"/><rect x="13" y="4" width="7" height="7"/><rect x="4" y="13" width="7" height="7"/></svg>
            </span>
          </div>
          <div class="v">{{ formatNumber(latestStats.ipFragCreates) }}</div>
          <div class="d">Fragments created</div>
        </div>

        <!-- TX Dropped — warning accent -->
        <div class="dx-kpi" style="--acc:linear-gradient(90deg,var(--warn-fg),transparent)">
          <div class="top">
            <span class="l">TX Dropped</span>
            <span class="mk" style="background:rgba(245,158,11,.12);color:var(--warn-fg)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 5v9M8 11l4 4 4-4M5 19h14"/></svg>
            </span>
          </div>
          <div class="v" style="color:var(--warn-fg)">{{ formatNumber(latestStats.txDropped) }}</div>
          <div class="d">Across all interfaces</div>
        </div>

        <!-- TX Errors -->
        <div class="dx-kpi">
          <div class="top">
            <span class="l">TX Errors</span>
            <span class="mk">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M9 9l6 6M15 9l-6 6"/></svg>
            </span>
          </div>
          <div class="v">{{ formatNumber(latestStats.txErrors) }}</div>
          <div class="d">Across all interfaces</div>
        </div>
      </div>

      <!-- Chart cards — all full-width -->
      <div class="ch-grid">
        <!-- IP Fragmentation Over Time -->
        <div class="ch-card full">
          <div class="chh"><h3>IP Fragmentation Over Time</h3></div>
          <v-chart
            class="echart tall"
            :key="'frag-' + selectedInterface"
            :option="fragChartOption"
            :theme="currentTheme"
            :autoresize="true" />
        </div>

        <!-- TX Dropped Per Interface -->
        <div class="ch-card full">
          <div class="chh"><h3>TX Dropped Per Interface{{ selectedInterface ? ': ' + selectedInterface : '' }}</h3></div>
          <v-chart
            class="echart"
            :key="'txd-' + selectedInterface"
            :option="txDroppedChartOption"
            :theme="currentTheme"
            :autoresize="true" />
        </div>

        <!-- TX Errors Per Interface -->
        <div class="ch-card full">
          <div class="chh"><h3>TX Errors Per Interface{{ selectedInterface ? ': ' + selectedInterface : '' }}</h3></div>
          <v-chart
            class="echart"
            :key="'txe-' + selectedInterface"
            :option="txErrorsChartOption"
            :theme="currentTheme"
            :autoresize="true" />
        </div>
      </div>
    </template>

    <!-- Empty state -->
    <div v-else class="ch-card" style="padding:48px;text-align:center">
      <svg style="width:48px;height:48px;color:var(--fg-4);margin:0 auto 12px" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M12 3l9 16H3z"/><path d="M12 10v4M12 17h.01"/></svg>
      <p style="font-size:14px;font-weight:600;color:var(--fg);margin:0 0 4px">No fragmentation data</p>
      <p style="font-size:13px;color:var(--fg-3);margin:0">Data will appear after the first metrics collection cycle</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import { ExclamationTriangleIcon, ArrowPathIcon, ChevronDownIcon, CheckIcon } from '@heroicons/vue/24/outline'
import { Menu, MenuButton, MenuItems, MenuItem } from '@headlessui/vue'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import { TitleComponent, TooltipComponent, LegendComponent, GridComponent } from 'echarts/components'
import { useChartTheme } from '@/composables/useChartTheme'
import { apiRequest } from '@/config/api'
import AppTooltip from '@/components/ui/AppTooltip.vue'

use([CanvasRenderer, LineChart, BarChart, TitleComponent, TooltipComponent, LegendComponent, GridComponent])

const props = defineProps({
  // Changes when the page is refreshed.
  refreshToken: { type: Number, default: 0 },
  agentId: { type: String, default: null },
  agents: { type: Array, default: () => [] },
  selectedAgent: { type: String, default: null }
})

const emit = defineEmits(['agent-changed'])

const sortedAgents = computed(() =>
  [...(props.agents ?? [])].sort((a, b) =>
    String(a.id).localeCompare(String(b.id), undefined, { sensitivity: 'base', numeric: true })
  )
)

const { currentTheme, themeColors, tooltipColors } = useChartTheme()

const timeRanges = [
  { value: '1h', label: '1H' },
  { value: '1d', label: '1D' },
  { value: '1w', label: '1W' },
  { value: '1m', label: '1M' }
]

const timeRange = usePersistedRef('privycs:analytics-fragmentation-range', '1d')
const loading = ref(true)
const chartData = ref([])
const dataPoints = ref(0)
const dataSource = ref('')
const selectedInterface = ref(null)
const adaptiveMetadata = ref(null)
const isRawData = computed(() => {
  const t = adaptiveMetadata.value?.table_type
  return t === 'raw' || t === '1min'
})

async function loadData() {
  if (!props.agentId) return
  loading.value = true
  try {
    const params = { time_range: timeRange.value, agent_id: props.agentId }
    const response = await apiRequest('/api/v1/analytics/fragmentation', { params })
    chartData.value = response.data || []
    dataPoints.value = response.data_points || 0
    dataSource.value = response.table || ''

    // Build adaptive metadata for badge
    if (response.table) {
      adaptiveMetadata.value = {
        table_name: response.table,
        table_type: response.table.includes('hourly') ? 'hourly' : response.table.includes('5min') ? '5min' : 'raw',
        granularity: response.table.includes('hourly') ? '1 hour' : response.table.includes('5min') ? '5 minutes' : '1 minute',
        rows_returned: response.data_points || 0,
        reason: `${(response.data_points || 0).toLocaleString()} data points`
      }
    }
  } catch (e) {
    console.error('Failed to load fragmentation data:', e)
    chartData.value = []
  } finally {
    loading.value = false
  }
}

// Latest stats (last data point per interface, summed) - respects interface filter
const latestStats = computed(() => {
  if (chartData.value.length === 0) return { ipFragFails: 0, ipFragCreates: 0, txDropped: 0, txErrors: 0 }
  // Filter by selected interface if any
  let data = chartData.value
  if (selectedInterface.value) {
    data = data.filter(d => d.interface_name === selectedInterface.value)
  }
  if (data.length === 0) return { ipFragFails: 0, ipFragCreates: 0, txDropped: 0, txErrors: 0 }
  // Get latest timestamp
  const sorted = [...data].sort((a, b) => new Date(b.time) - new Date(a.time))
  const latestTime = sorted[0]?.time
  const latest = sorted.filter(d => d.time === latestTime)
  return {
    ipFragFails: latest[0]?.ip_frag_fails || 0,
    ipFragCreates: latest[0]?.ip_frag_creates || 0,
    txDropped: latest.reduce((sum, d) => sum + (d.tx_dropped || 0), 0),
    txErrors: latest.reduce((sum, d) => sum + (d.tx_errors || 0), 0)
  }
})

// Get unique interface names
const interfaces = computed(() => {
  const names = new Set(chartData.value.map(d => d.interface_name).filter(n => n && n !== '_global'))
  return [...names].sort()
})

// Filtered interfaces for chart display
const filteredInterfaces = computed(() => {
  if (selectedInterface.value) {
    return interfaces.value.filter(i => i === selectedInterface.value)
  }
  return interfaces.value
})

// Group data by interface for per-interface charts
function getSeriesForInterface(iface, field) {
  return chartData.value
    .filter(d => d.interface_name === iface)
    .map(d => [new Date(d.time).getTime(), d[field] || 0])
}

// Chart: IP Fragmentation (respects interface filter, falls back to first interface)
const fragChartOption = computed(() => {
  const globalIface = selectedInterface.value || interfaces.value[0] || '_global'
  const failsData = getSeriesForInterface(globalIface, 'ip_frag_fails')
  const createsData = getSeriesForInterface(globalIface, 'ip_frag_creates')

  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: ['Frag Fails', 'Frag Creates'], textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: [
      { name: 'Frag Fails', type: 'line', data: failsData, smooth: true, symbolSize: 4, lineStyle: { width: 2, color: themeColors.value[3] }, itemStyle: { color: themeColors.value[3] }, areaStyle: { color: themeColors.value[3], opacity: 0.1 } },
      { name: 'Frag Creates', type: 'line', data: createsData, smooth: true, symbolSize: 4, lineStyle: { width: 2, color: themeColors.value[0] }, itemStyle: { color: themeColors.value[0] } }
    ]
  }
})

// Chart: TX Dropped per interface
const txDroppedChartOption = computed(() => {
  const colors = themeColors.value
  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: filteredInterfaces.value, textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', name: 'TX Dropped', nameTextStyle: { color: tooltipColors.value.axisLabelColor }, axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: filteredInterfaces.value.map((iface, idx) => ({
      name: iface,
      type: 'line',
      data: getSeriesForInterface(iface, 'tx_dropped'),
      smooth: true,
      symbolSize: 4,
      lineStyle: { width: 2, color: colors[idx % colors.length] },
      itemStyle: { color: colors[idx % colors.length] }
    }))
  }
})

// Chart: TX Errors per interface
const txErrorsChartOption = computed(() => {
  const colors = themeColors.value
  return {
    tooltip: {
      trigger: 'axis',
      backgroundColor: tooltipColors.value.backgroundColor,
      borderColor: tooltipColors.value.borderColor,
      textStyle: { color: tooltipColors.value.textColor },
      formatter: (params) => {
        if (!params?.length) return ''
        const date = new Date(params[0].value[0])
        let r = date.toLocaleString('de-DE', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) + '<br/>'
        params.forEach(p => { r += p.marker + ' ' + p.seriesName + ': ' + formatNumber(p.value[1]) + '<br/>' })
        return r
      }
    },
    legend: { data: filteredInterfaces.value, textStyle: { color: tooltipColors.value.axisLabelColor } },
    xAxis: { type: 'time', axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatTimeAxis } },
    yAxis: { type: 'value', name: 'TX Errors', nameTextStyle: { color: tooltipColors.value.axisLabelColor }, axisLabel: { color: tooltipColors.value.axisLabelColor, formatter: formatNumber } },
    series: filteredInterfaces.value.map((iface, idx) => ({
      name: iface,
      type: 'line',
      data: getSeriesForInterface(iface, 'tx_errors'),
      smooth: true,
      symbolSize: 4,
      lineStyle: { width: 2, color: colors[idx % colors.length] },
      itemStyle: { color: colors[idx % colors.length] }
    }))
  }
})

function formatNumber(val) {
  if (val >= 1000000) return (val / 1000000).toFixed(1) + 'M'
  if (val >= 1000) return (val / 1000).toFixed(1) + 'k'
  return String(val)
}

function formatTimeAxis(value) {
  const d = new Date(value)
  if (timeRange.value === '1h') return d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  if (timeRange.value === '1d') return d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
  return d.toLocaleDateString('de-DE', { month: '2-digit', day: '2-digit' })
}

// When agentId prop changes, reset interface filter and reload
watch(() => props.agentId, () => {
  selectedInterface.value = null
  loadData()
})
watch(timeRange, loadData)
watch(() => props.refreshToken, loadData)
onMounted(async () => {
  await loadData()
})
</script>

<style scoped>
/* ===== CANONICAL ANALYTICS TAB CSS (scoped) — paste verbatim into each tab's <style scoped> =====
   Design tokens (--card, --surface-2, --line, --line-2, --line-teal, --fg*, --teal, --mono)
   auto-flip for light mode at :root level, so NO `body.light{...}` overrides are needed. */

/* --- toolbar (.an-tools) --- */
.an-tools{display:flex;align-items:center;gap:12px;margin-bottom:22px;flex-wrap:wrap}
.an-sel{display:inline-flex;align-items:center;gap:9px;font-family:var(--mono);font-size:13px;color:var(--fg-2);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 15px;cursor:pointer}
.an-sel:hover{border-color:var(--line-teal)}
.an-sel svg{width:13px;height:13px;color:var(--fg-4)}
.an-search{position:relative;min-width:180px}
.an-search svg{position:absolute;left:12px;top:50%;transform:translateY(-50%);width:14px;height:14px;color:var(--fg-4)}
.an-search input{width:100%;font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:11px;padding:10px 12px 10px 34px;outline:none}
.an-spacer{flex:1}
.timeseg{display:flex;border:1px solid var(--line-2);border-radius:11px;overflow:hidden}
.timeseg button{font-family:var(--mono);font-size:12.5px;font-weight:600;color:var(--fg-3);background:transparent;border:0;padding:9px 14px;cursor:pointer;transition:.18s}
.timeseg button.on{background:var(--teal);color:#04231d}
.an-agg{display:inline-flex;align-items:center;gap:8px;font-size:12.5px;font-weight:600;color:var(--teal);background:rgba(0,205,171,.1);border:1px solid var(--line-teal);border-radius:11px;padding:9px 14px}
.an-agg svg{width:14px;height:14px}
.an-agg.raw{color:#3B82F6;background:rgba(59,130,246,.1);border-color:rgba(59,130,246,.34)}
.iconbtn{width:38px;height:38px;border-radius:10px;border:1px solid var(--line-2);background:transparent;color:var(--fg-3);cursor:pointer;display:flex;align-items:center;justify-content:center}
.iconbtn:hover{border-color:var(--line-teal);color:var(--teal)}
.iconbtn svg{width:16px;height:16px}

/* --- KPI cards (.dx-kpis / .dx-kpi) --- */
.dx-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:18px}
.dx-kpi{position:relative;border:1px solid var(--line);border-radius:18px;background:var(--card);padding:20px 20px 22px;overflow:hidden;transition:.3s}
.dx-kpi:hover{border-color:var(--line-teal);transform:translateY(-2px);box-shadow:0 18px 40px -22px rgba(0,205,171,.4)}
.dx-kpi::after{content:"";position:absolute;left:0;right:0;bottom:0;height:3px;background:var(--acc,linear-gradient(90deg,var(--teal),transparent))}
.dx-kpi .top{display:flex;align-items:flex-start;justify-content:space-between}
.dx-kpi .l{font-family:var(--mono);font-size:11px;letter-spacing:.07em;text-transform:uppercase;color:var(--fg-3)}
.dx-kpi .mk{width:34px;height:34px;border-radius:10px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.dx-kpi .mk svg{width:18px;height:18px}
.dx-kpi .v{font-size:34px;font-weight:700;letter-spacing:-.03em;line-height:1;margin:16px 0 6px}
.dx-kpi .d{font-size:11.5px;color:var(--fg-4)}
.kpi2{grid-template-columns:1fr 1fr}
.kpi2 .v{font-size:40px}

/* --- chart cards (.ch-grid / .ch-card / .echart) --- */
.ch-grid{display:grid;grid-template-columns:1fr 1fr;gap:18px;margin-bottom:18px}
.ch-card{border:1px solid var(--line);border-radius:18px;background:var(--card);overflow:hidden}
.ch-card.full{grid-column:1 / -1}
.ch-card .chh{padding:18px 22px 0}
.ch-card .chh h3{font-size:16px;font-weight:700;margin:0}
.ch-card .chh p{font-size:12px;color:var(--fg-3);margin:5px 0 0}
.echart{width:100%;height:280px;padding:8px 10px 14px}
.echart.tall{height:340px}

@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}.ch-grid{grid-template-columns:1fr}}
@media(max-width:680px){.dx-kpis{grid-template-columns:1fr}}
</style>
