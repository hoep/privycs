<template>
  <div>
    <!-- Loading -->
    <div v-if="loading" class="pnl" style="margin:0">
      <div class="pnl-b" style="text-align:center;padding:48px 24px">
        <div style="width:40px;height:40px;border-radius:50%;border:3px solid var(--line);border-top-color:var(--teal);margin:0 auto;animation:cfgSpin 1s linear infinite"></div>
        <p style="margin-top:14px;font-family:var(--mono);font-size:12px;color:var(--fg-4)">Loading metrics…</p>
      </div>
    </div>

    <template v-else>
      <!-- Live metrics: System Performance + Network Traffic -->
      <div class="row2" style="margin-bottom:16px">
        <div class="pnl" style="margin:0">
          <div class="pnl-h">
            <span class="pi"><CpuChipIcon /></span>
            <div class="pt"><b>System Performance</b><span>live · 5s interval</span></div>
          </div>
          <div class="pnl-b">
            <div style="display:flex;gap:24px;align-items:baseline">
              <div><div class="ov-big" style="color:var(--teal)">{{ formatNumber(cpuHistory[cpuHistory.length - 1] || 0) }}%</div><div class="ov-cap">CPU</div></div>
              <div><div class="ov-big" style="color:#f5b942">{{ formatNumber(memoryHistory[memoryHistory.length - 1] || 0) }}%</div><div class="ov-cap">Memory</div></div>
            </div>
            <AgentSysChart :cpu="cpuHistory" :memory="memoryHistory" height="120px" style="margin-top:14px" />
          </div>
        </div>

        <div class="pnl" style="margin:0">
          <div class="pnl-h">
            <span class="pi"><ArrowDownTrayIcon /></span>
            <div class="pt"><b>Network Traffic</b><span>RX / TX</span></div>
          </div>
          <div class="pnl-b">
            <div style="display:flex;gap:24px;align-items:baseline">
              <div><div class="ov-big" style="color:var(--teal)">{{ formatBytesPerSec(rxHistory[rxHistory.length - 1] || 0) }}</div><div class="ov-cap">RX</div></div>
              <div><div class="ov-big" style="color:#f5b942">{{ formatBytesPerSec(txHistory[txHistory.length - 1] || 0) }}</div><div class="ov-cap">TX</div></div>
            </div>
            <AgentTrafficChart :rx="rxHistory" :tx="txHistory" height="120px" style="margin-top:14px" />
          </div>
        </div>
      </div>

      <!-- System Information -->
      <div class="pnl" style="margin:0">
        <div class="pnl-h">
          <span class="pi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="4" y="4" width="16" height="16" rx="2"/><path d="M9 9h6v6H9z"/></svg></span>
          <div class="pt"><b>System Information</b><span>Server configuration and status</span></div>
        </div>
        <div class="pnl-b">
          <div class="iginfo">
            <div>
              <div class="ig-h">Agent Details</div>
              <div class="ig-row"><div class="ig-k">Agent ID</div><div class="ig-v">{{ serverId }}</div></div>
              <div class="ig-row"><div class="ig-k">Hostname</div><div class="ig-v">{{ serverData.agent_hostname || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">Status</div><div class="ig-v" style="color:var(--ok-fg);text-transform:capitalize">● {{ serverData.status || 'Unknown' }}</div></div>
            </div>
            <div>
              <div class="ig-h">Hardware &amp; Software</div>
              <div class="ig-row"><div class="ig-k">Operating System</div><div class="ig-v">{{ systemMetrics.os_name || 'N/A' }}<template v-if="systemMetrics.os_version && !(systemMetrics.os_name || '').includes(systemMetrics.os_version)"> {{ systemMetrics.os_version }}</template></div></div>
              <div class="ig-row"><div class="ig-k">Kernel</div><div class="ig-v">{{ systemMetrics.kernel_version || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">Architecture</div><div class="ig-v">{{ systemMetrics.architecture || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">CPU</div><div class="ig-v">{{ systemMetrics.cpu_model || 'N/A' }}<template v-if="systemMetrics.cpu_cores || systemMetrics.cpu_threads"> · {{ systemMetrics.cpu_cores || 0 }}c / {{ systemMetrics.cpu_threads || 0 }}t</template></div></div>
            </div>
            <div>
              <div class="ig-h">Network</div>
              <div class="ig-row"><div class="ig-k">Public IPv4</div><div class="ig-v">{{ serverData.public_ipv4 || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">Public IPv6</div><div class="ig-v">{{ serverData.public_ipv6 || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">FQDN</div><div class="ig-v">{{ serverData.public_fqdn || 'N/A' }}</div></div>
              <div class="ig-row"><div class="ig-k">Primary Interface</div><div class="ig-v">{{ systemMetrics.primary_interface || 'N/A' }}</div></div>
            </div>
            <div>
              <div class="ig-h">System Resources</div>
              <div class="ig-row"><div class="ig-k">Uptime</div><div class="ig-v">{{ formatUptime(systemMetrics.uptime_seconds) }}</div></div>
              <div class="ig-row"><div class="ig-k">Load Average</div><div class="ig-v">{{ formatNumber(systemMetrics.load_avg_1m) }} / {{ formatNumber(systemMetrics.load_avg_5m) }} / {{ formatNumber(systemMetrics.load_avg_15m) }}</div></div>
              <div class="ig-row"><div class="ig-k">Processes</div><div class="ig-v">{{ systemMetrics.processes || '0' }} running</div></div>
              <div v-if="systemMetrics.root_disk_total_gb" class="ig-row"><div class="ig-k">Root Disk</div><div class="ig-v">{{ formatNumber(systemMetrics.root_disk_usage_gb) }} / {{ formatNumber(systemMetrics.root_disk_total_gb) }} GB</div></div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>


<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import {
  CpuChipIcon,
  ArrowDownTrayIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useTheme } from '@/composables/useTheme'
import AgentSysChart from '@/components/charts/AgentSysChart.vue'
import AgentTrafficChart from '@/components/charts/AgentTrafficChart.vue'

const props = defineProps<{
  serverId: string
  serverData: any
}>()

const { isDark } = useTheme()
const loading = ref(true)

// History arrays for charts (last 150 values for 5min window at 2s interval)
const cpuHistory = ref<number[]>([])
const memoryHistory = ref<number[]>([])
const rxHistory = ref<number[]>([])
const txHistory = ref<number[]>([])

// System metrics for display
const systemMetrics = ref({
  uptime_seconds: 0,
  load_avg_1m: 0,
  load_avg_5m: 0,
  load_avg_15m: 0,
  processes: 0,
  os_name: '',
  os_version: '',
  kernel_version: '',
  architecture: '',
  cpu_model: '',
  cpu_cores: 0,
  cpu_threads: 0,
  primary_interface: '',
  root_disk_usage_gb: 0,
  root_disk_total_gb: 0,
  disk_usage_percent: 0
})

// RX history as negative values for chart display (below zero line)
const rxHistoryNegative = computed(() => rxHistory.value.map(v => -v))

const locale = 'en-US'
const MAX_HISTORY = 150 // 5min window at 2s interval (agent metrics_collection_interval: "2s")

const formatNumber = (num: number): string => {
  return num.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  })
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const value = bytes / Math.pow(k, i)
  return value.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  }) + ' ' + sizes[i]
}

const formatBytesPerSec = (bytes: number): string => {
  if (bytes === 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const value = bytes / Math.pow(k, i)
  return value.toLocaleString(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1
  }) + ' ' + sizes[i]
}

const formatUptime = (seconds: number): string => {
  if (!seconds) return 'N/A'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)

  if (days > 0) {
    return `${days}d ${hours}h ${minutes}m`
  } else if (hours > 0) {
    return `${hours}h ${minutes}m`
  } else {
    return `${minutes}m`
  }
}

// Load system metrics history from database (CPU, Memory - last 150 values for 5min window)
const loadSystemMetrics = async () => {
  try {
    // Use agent-specific system metrics endpoint (data comes from system_metrics_timeseries)
    // Agent collects every 2s, so 150 datapoints = 300s = 5min window
    const result = await apiRequest(`/api/v1/agents/${props.serverId}/system/history?limit=150`)
    if (result && result.success && result.data && result.data.length > 0) {
      // Data is already in chronological order from API
      cpuHistory.value = result.data.map(d => d.cpu_usage_percent || 0)
      memoryHistory.value = result.data.map(d => d.memory_used_percent || 0)

      // Get latest values for system info display
      const latest = result.data[result.data.length - 1]
      systemMetrics.value = {
        uptime_seconds: latest.system_uptime_seconds || 0,
        load_avg_1m: latest.system_load_avg_1m || 0,
        load_avg_5m: latest.system_load_avg_5m || 0,
        load_avg_15m: latest.system_load_avg_15m || 0,
        processes: latest.system_processes || 0,
        os_name: latest.os_name || '',
        os_version: latest.os_version || '',
        kernel_version: latest.kernel_version || '',
        architecture: latest.architecture || '',
        cpu_model: latest.cpu_model || '',
        cpu_cores: latest.cpu_cores || 0,
        cpu_threads: latest.cpu_threads || 0,
        primary_interface: latest.primary_interface || '',
        root_disk_usage_gb: latest.root_disk_usage_gb || 0,
        root_disk_total_gb: latest.root_disk_total_gb || 0,
        disk_usage_percent: latest.disk_usage_percent || 0
      }
    }
  } catch (error) {
    console.error('Failed to load system metrics:', error)
  }
}

// Load network bandwidth history from database (last 50 data points)
const loadBandwidth = async () => {
  try {
    // Use agent-specific network metrics endpoint
    // Limit to 50 data points for a cleaner visualization
    const result = await apiRequest(`/api/v1/agents/${props.serverId}/network/history?limit=50`)
    if (result.success && result.data && result.data.length > 0) {
      // Data is already in chronological order (oldest first) from API
      rxHistory.value = result.data.map(d => d.rx_bytes_per_sec || 0)
      txHistory.value = result.data.map(d => d.tx_bytes_per_sec || 0)
    }
  } catch (error) {
    console.error('Failed to load bandwidth:', error)
  }
}

// Unified metrics loading function
const loadAllMetrics = async (showLoading = false) => {
  if (showLoading) {
    loading.value = true
  }
  await Promise.all([
    loadSystemMetrics(),
    loadBandwidth()
  ])
  loading.value = false
}

let metricsInterval: number | null = null

onMounted(() => {
  // Initial load with loading spinner
  loadAllMetrics(true)
  // Refresh all metrics every 5 seconds without spinner
  metricsInterval = window.setInterval(() => loadAllMetrics(false), 5000)
})

onUnmounted(() => {
  if (metricsInterval) {
    clearInterval(metricsInterval)
  }
})
</script>
