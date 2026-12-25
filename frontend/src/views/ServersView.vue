<template>
  <div class="min-h-screen">
    <!-- Page header (Console .phead) -->
    <div>
      <div class="phead">
        <div>
          <span class="k">[ SITE MANAGEMENT ]</span>
          <h1>Site Management</h1>
          <p class="sub">Manage your VPN sites and their configurations</p>
        </div>
        <div class="phact" style="align-items:center">
          <!-- Bulk Binary Update -->
          <button
            v-if="hasOutdatedAgents"
            @click="triggerBulkUpdate"
            class="btn btn-primary text-sm"
          >
            <ArrowPathIcon class="w-3.5 h-3.5" />
            <span>Update All Agents</span>
          </button>
          <!-- Mass Delete Indicator -->
          <MassDeleteIndicator />
          <span class="pill on"><span class="pdot"></span>Live</span>
        </div>
      </div>

      <!-- Tabs (Console .tabs) -->
      <nav class="tabs">
        <button
          v-for="tab in siteTabs"
          :key="tab.id"
          @click="activeTab = tab.id"
          class="tab"
          :class="{ active: activeTab === tab.id }"
        >
          <component :is="tab.icon" style="width:15px;height:15px;display:inline-block;vertical-align:-3px;margin-right:6px" />{{ tab.name }}
        </button>
      </nav>
    </div>

    <div>
      <!-- Overview Tab -->
      <div v-if="activeTab === 'overview'">
      <!-- KPI hero strip (Console .dx-kpis) -->
      <div class="dx-kpis">
        <!-- Site Health -->
        <div class="dx-kpi cursor-pointer" @click="activeTab = 'health'">
          <div class="top">
            <span class="lab"><span class="gi"><ServerIcon /></span> Site Health</span>
            <span class="chip" :class="degradedServers > 0 ? 'warn' : 'up'">{{ degradedServers > 0 ? 'degraded' : 'healthy' }}</span>
          </div>
          <div class="row">
            <div class="dx-ring">
              <svg viewBox="0 0 62 62">
                <circle class="t" cx="31" cy="31" r="26" />
                <circle class="p" :class="{ amber: degradedServers > 0 }" cx="31" cy="31" r="26"
                  stroke-dasharray="163"
                  :stroke-dashoffset="163 - 163 * (servers.length ? healthyServers / servers.length : 0)" />
              </svg>
              <span class="c teal">{{ servers.length ? Math.round(healthyServers / servers.length * 100) : 0 }}%</span>
            </div>
            <div>
              <div class="big">{{ healthyServers }}<small>/{{ servers.length }}</small></div>
              <div class="sub"><b>{{ degradedServers }}</b> degraded &middot; <b>{{ connectedServers }}</b> connected</div>
            </div>
          </div>
          <div v-if="healthRankingData.length > 0" class="sub" style="margin-top:13px;display:flex;gap:16px;flex-wrap:wrap">
            <span><BoltIcon style="width:12px;height:12px;display:inline;vertical-align:-1px;color:var(--ok-fg)" /> {{ healthMetricsAvg.latency !== null ? healthMetricsAvg.latency.toFixed(1) + 'ms' : '--' }}</span>
            <span>CPU {{ healthMetricsAvg.cpu !== null ? healthMetricsAvg.cpu.toFixed(0) + '%' : '--' }}</span>
            <span>Mem {{ healthMetricsAvg.memory !== null ? healthMetricsAvg.memory.toFixed(0) + '%' : '--' }}</span>
          </div>
        </div>

        <!-- VPN Tunnels -->
        <div class="dx-kpi">
          <div class="top">
            <span class="lab"><span class="gi"><SignalIcon /></span> VPN Tunnels</span>
            <span class="chip up">{{ interfacesRunning }}/{{ vpnEndpoints }}</span>
          </div>
          <div class="big" style="margin-top:2px;cursor:pointer" @click="router.push('/vpn/unified/interfaces')">{{ interfacesRunning }}<small>/{{ vpnEndpoints }}</small></div>
          <div v-if="vpnBreakdown.total > 0" class="dx-protos">
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/wireguard/interfaces')"><span class="pm"><ProtocolLogo protocol="wireguard" size="sm" /></span><b>{{ vpnBreakdown.wireguard }}</b></span>
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/openvpn/interfaces')"><span class="pm"><ProtocolLogo protocol="openvpn" size="sm" /></span><b>{{ vpnBreakdown.openvpn }}</b></span>
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/ipsec/interfaces')"><span class="pm"><ProtocolLogo protocol="ipsec" size="sm" /></span><b>{{ vpnBreakdown.ipsec }}</b></span>
          </div>
          <div class="sub" style="margin-top:12px;display:flex;justify-content:space-between;gap:12px">
            <span class="cursor-pointer" @click="router.push('/vpn/wireguard/peers/clients')">peers <b>{{ (vpnProviderStats.users || 0) + (openvpnProviderStats.clients || 0) }}/{{ (vpnProviderStats.totalUsers || 0) + (openvpnProviderStats.totalClients || 0) }}</b></span>
            <span class="cursor-pointer" @click="router.push('/vpn/wireguard/peers/exitpoints')">exits <b>{{ (vpnProviderStats.connected || 0) + (openvpnProviderStats.connected || 0) + (ipsecProviderStats.connected || 0) }}/{{ (vpnProviderStats.total || 0) + (openvpnProviderStats.total || 0) + (ipsecProviderStats.total || 0) }}</b></span>
          </div>
        </div>

        <!-- Connected Clients -->
        <div class="dx-kpi">
          <div class="top">
            <span class="lab"><span class="gi"><UsersIcon /></span> Connected Clients</span>
            <span class="chip up">live</span>
          </div>
          <div style="display:flex;align-items:center;justify-content:space-between;gap:10px;margin-top:2px">
            <div style="display:flex;align-items:baseline;gap:8px;min-width:0">
              <div class="big">{{ connectedClients }}</div>
              <span v-if="connectedDelta !== 0" :style="{ fontFamily: 'var(--mono)', fontSize: '12.5px', fontWeight: 600, color: connectedDelta > 0 ? 'var(--ok-fg)' : 'var(--danger-fg)' }">{{ connectedDelta > 0 ? '+' : '' }}{{ connectedDelta }}</span>
            </div>
            <div class="seg" style="flex:none">
              <button :class="connectedRange === '1h' ? 'on' : ''" @click="connectedRange = '1h'">1H</button>
              <button :class="connectedRange === '1d' ? 'on' : ''" @click="connectedRange = '1d'">1D</button>
              <button :class="connectedRange === '1w' ? 'on' : ''" @click="connectedRange = '1w'">1W</button>
              <button :class="connectedRange === '1mo' ? 'on' : ''" @click="connectedRange = '1mo'">1M</button>
            </div>
          </div>
          <div style="margin-top:8px;height:64px"><ConnectedClientsChart :range="connectedRange" @delta="connectedDelta = $event" :connected-clients="connectedClients" :is-dark="isDarkMode" :auto-refresh="true" :refresh-interval="5000" /></div>
        </div>

        <!-- Bandwidth -->
        <div class="dx-kpi">
          <div class="top">
            <span class="lab"><span class="gi"><ChartBarIcon /></span> Bandwidth</span>
            <span class="chip tl">live</span>
          </div>
          <div class="big" style="margin-top:2px">{{ totalBandwidth }}</div>
          <div style="margin-top:8px;height:64px;overflow:hidden"><BandwidthEChart height-class="h-full" :upload-bytes="bandwidthData.uploadBytes" :download-bytes="bandwidthData.downloadBytes" :max-bandwidth="bandwidthData.maxBandwidth" :is-dark="isDarkMode" :auto-refresh="false" :upload-history="bandwidthHistory.upload" :download-history="bandwidthHistory.download" /></div>
        </div>
      </div>

      <!-- Quick Actions (Console .qa-grid) -->
      <div class="phead" style="margin-top:8px;margin-bottom:14px">
        <div><span class="k">[ QUICK ACTIONS ]</span><h1 style="font-size:18px">Common tasks</h1></div>
      </div>
      <div class="qa-grid" style="grid-template-columns:repeat(5,1fr)">
        <router-link to="/sites/enrollment" class="qa">
          <span class="ic"><PlusIcon /></span>
          <div><div class="t">Deploy Site</div><div class="d">Enroll new VPN site</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link :to="servers.length > 0 ? `/sites/${servers[0].id}/config` : '/sites/overview'" class="qa">
          <span class="ic"><Cog6ToothIcon /></span>
          <div><div class="t">Site Settings</div><div class="d">Configure sites</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link to="/analytics/network" class="qa">
          <span class="ic"><ChartBarIcon /></span>
          <div><div class="t">View Analytics</div><div class="d">Performance metrics</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link :to="servers.length > 0 ? `/sites/${servers[0].id}/logs` : '/sites/overview'" class="qa">
          <span class="ic"><DocumentIcon /></span>
          <div><div class="t">Server Logs</div><div class="d">View agent logs</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link to="/sites/site-health" class="qa">
          <span class="ic"><ShieldCheckIcon /></span>
          <div><div class="t">Site Health</div><div class="d">Health overview</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
      </div>

      <!-- Active Sites (Console .dx-site) -->
      <div class="phead" style="margin-bottom:14px">
        <div><span class="k">[ ACTIVE SITES ]</span><h1 style="font-size:18px">{{ connectedServers }} of {{ servers.length }} {{ servers.length === 1 ? 'agent' : 'agents' }} online</h1></div>
      </div>
      <div v-if="servers.length === 0" class="empty">
        <div class="ic"><ServerIcon /></div>
        <h3>No active agents</h3>
        <p>Start by deploying your first VPN site agent.</p>
        <button class="btn btn-primary" @click="activeTab = 'enrollment'"><PlusIcon style="width:16px;height:16px" /> Deploy Site</button>
      </div>
      <div v-else class="dx-sites">
        <div v-for="server in servers" :key="server.id" class="dx-site">
          <div class="dx-site-h" @click="navigateToServer(server.id)" style="cursor:pointer">
            <div class="dx-site-id">
              <div class="dx-site-ic">
                <component :is="server.is_system_agent ? ServerIcon : GlobeAltIcon" />
                <span class="live" :class="{ off: server.status !== 'online' }"></span>
              </div>
              <div class="dx-site-meta">
                <div class="dx-site-name">
                  <b>{{ server.name }}</b>
                  <span v-if="typeof getDiskUsagePercent(server) === 'number' && getDiskUsagePercent(server) > 90" :title="`Disk usage critical: ${getDiskUsagePercent(server)}%`"><ExclamationTriangleIcon style="width:16px;height:16px;color:var(--danger-fg)" /></span>
                  <span class="dx-tagpill" :class="server.is_system_agent ? 'local' : 'remote'">{{ server.is_system_agent ? 'Local' : 'Remote' }}</span>
                  <span class="dx-tagpill" :class="server.status === 'online' ? 'online' : 'offline'">{{ server.status }}</span>
                  <button v-if="isAgentOutdated(server) && !updatingAgents[server.id]" type="button" class="dx-tagpill" style="color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3);cursor:pointer;display:inline-flex;align-items:center;gap:4px" title="Click to update this agent" @click.stop="triggerAgentUpdate(server.id)"><ArrowPathIcon style="width:12px;height:12px" /> update</button>
                  <span v-else-if="updatingAgents[server.id]" class="dx-tagpill" style="color:var(--warn-fg);background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.3);display:inline-flex;align-items:center;gap:4px"><ArrowPathIcon style="width:12px;height:12px" class="animate-spin" /> {{ updatingAgents[server.id] }}</span>
                </div>
                <div class="dx-site-loc">
                  Location: {{ server.location }}
                  <template v-if="server.health"><span class="sep">&middot;</span> <span class="svc">&#9679; {{ server.health.healthy_services }}/{{ server.health.total_services }} services</span> <span class="sep">&middot;</span> {{ Math.round(server.health.health_percentage) }}%</template>
                  <template v-if="server.version"><span class="sep">&middot;</span> v{{ server.version }}<template v-if="server.build_number"> (Build #{{ server.build_number }})</template></template>
                </div>
              </div>
            </div>
            <div class="dx-site-stats">
              <div class="dx-st"><div class="v teal">{{ server.clients }}</div><div class="l">Clients</div></div>
              <div class="dx-st"><div class="v">{{ server.interfaces }}</div><div class="l">Interfaces</div></div>
              <div class="dx-st"><div class="v" style="font-size:16px">{{ server.traffic_formatted }}</div><div class="l">Traffic</div></div>
              <div class="dx-site-act" @click.stop>
                <router-link :to="`/sites/${server.id}/config`" class="cfg" title="Configure Agent"><Cog6ToothIcon /></router-link>
                <span class="hd" :title="`Disk usage: ${getDiskUsagePercent(server)}%`">HD {{ getDiskUsagePercent(server) }}%</span>
              </div>
            </div>
          </div>
          <div v-if="server.status === 'online'" class="dx-charts">
            <div class="dx-mini">
              <div class="mh"><span class="mt">CPU / Memory</span><span class="leg"><i style="color:rgb(var(--color-primary-500))">CPU</i><i style="color:var(--warn-fg)">MEM</i></span></div>
              <div class="mc" style="height:140px"><AgentSystemMiniChart :agent-id="server.id" :auto-refresh="true" :refresh-interval="10000" /></div>
            </div>
            <div class="dx-mini">
              <div class="mh"><span class="mt">Bandwidth</span><span class="leg"><i style="color:var(--warn-fg)">TX</i><i style="color:rgb(var(--color-primary-500))">RX</i></span></div>
              <div class="mc" style="height:140px;overflow:hidden"><BandwidthEChart height-class="h-full" :agent-id="server.id" :auto-refresh="true" :refresh-interval="10000" :data-limit="20" /></div>
            </div>
            <div class="dx-mini">
              <div class="mh"><span class="mt">Latency</span><span class="leg"><i style="color:rgb(var(--color-primary-500))">ms</i></span></div>
              <div class="mc" style="height:140px"><SitesLatencyMiniChart :data="agentLatencyData[server.id] || []" height="140px" /></div>
            </div>
            <div class="dx-mini">
              <div class="mh"><span class="mt">Connected Clients</span><span class="leg"><i style="color:rgb(var(--color-proto-wireguard))">WG</i><i style="color:rgb(var(--color-proto-openvpn))">OVPN</i><i style="color:rgb(var(--color-proto-ipsec))">IPSec</i></span></div>
              <div class="mc" style="height:140px"><AgentClientsStackedMiniChart :agent-id="server.id" :auto-refresh="true" :refresh-interval="15000" :y-max="sharedClientsYMax" @peak="(value) => onClientsPeak(server.id, value)" /></div>
            </div>
          </div>
        </div>
      </div>
      </div>

      <!-- Health Tab -->
      <div v-if="activeTab === 'health'">
        <SiteHealth />
      </div>

      <!-- Enrollment Tab -->
      <div v-if="activeTab === 'enrollment'">
        <AgentEnrollment />
      </div>
    </div>

  </div>

</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  ServerIcon,
  GlobeAltIcon,
  ChartBarIcon,
  PlusIcon,
  Cog6ToothIcon,
  DocumentIcon,
  SignalIcon,
  HeartIcon,
  UsersIcon,
  QuestionMarkCircleIcon,
  BoltIcon,
  CpuChipIcon,
  CircleStackIcon,
  KeyIcon,
  ArrowPathIcon,
  ShieldCheckIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'
import { useAgentMetrics } from '@/composables/useAgentMetrics'
import { useRealtimeMetrics } from '@/composables/useRealtimeMetrics'
import { useWebSocket } from '@/composables/useWebSocket'
import { apiRequest } from '@/config/api.js'
import { apiErrorText } from '@/utils/apiErrorText'
import { useToast } from '@/composables/useToast'
import ConnectedClientsChart from '@/components/charts/ConnectedClientsChart.vue'

const router = useRouter()
import BandwidthEChart from '@/components/charts/BandwidthEChart.vue'
import SiteHealth from './servers/SiteHealth.vue'
import AgentEnrollment from './servers/AgentEnrollment.vue'
import SitesLatencyMiniChart from '@/components/charts/SitesLatencyMiniChart.vue'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { usePersistedRef } from '@/composables/usePersistedRef'
import AgentClientsStackedMiniChart from '@/components/charts/AgentClientsStackedMiniChart.vue'
import AgentSystemMiniChart from '@/components/charts/AgentSystemMiniChart.vue'
import { useChartTheme } from '@/composables/useChartTheme'

// Every agent's connected-clients chart is drawn on ONE shared y scale, set by the
// busiest site. Left to themselves the charts each auto-scale to their own data, so
// a site with 3 clients gets bars as tall as a site with 40 -- and they sit side by
// side, which reads as a comparison. Each chart reports its tallest stacked bar; the
// largest of those becomes every chart's upper bound.
const { showToast } = useToast()
const clientsPeaks = ref<Record<string, number>>({})

const onClientsPeak = (agentId: string, value: number) => {
  if (clientsPeaks.value[agentId] === value) return
  clientsPeaks.value = { ...clientsPeaks.value, [agentId]: value }
}

const sharedClientsYMax = computed(() => {
  const peaks = Object.values(clientsPeaks.value).filter((v) => Number.isFinite(v))
  const highest = peaks.length ? Math.max(...peaks) : 0
  // A floor of 1 keeps an all-zero fleet from collapsing to a zero-height axis, on
  // which every bar would render as a full-height block.
  return Math.max(1, highest)
})

const { themeColors: chartAccentColors } = useChartTheme()

// Tab management
const route = useRoute()
// Path-to-tab mapping for /sites child routes
const sitePathToTab: Record<string, string> = { 'overview': 'overview', 'site-health': 'health', 'enrollment': 'enrollment' }
const siteTabToPath: Record<string, string> = { 'overview': 'overview', 'health': 'site-health', 'enrollment': 'enrollment' }
const getTabFromPath = () => {
  const segment = route.path.split('/').filter(Boolean).pop() || ''
  return sitePathToTab[segment] || 'overview'
}
const activeTab = ref(getTabFromPath())
// Time-range filter for the Connected Clients KPI card (lives beside the count).
const connectedRange = usePersistedRef('privycs:sites-connected-range', '1d')
// Delta (latest vs previous data point) emitted by the chart, shown as +N/-N.
const connectedDelta = ref(0)

watch(activeTab, (newTab) => {
  const pathSegment = siteTabToPath[newTab] || newTab
  const targetPath = `/sites/${pathSegment}`
  if (route.path !== targetPath) router.replace(targetPath)
})
watch(() => route.path, () => {
  const tab = getTabFromPath()
  if (tab !== activeTab.value) activeTab.value = tab
})

const siteTabs = computed(() => [
  { id: 'overview', name: tr('Overview'), icon: ServerIcon },
  { id: 'health', name: tr('Health'), icon: HeartIcon },
  { id: 'enrollment', name: tr('Enrollment'), icon: KeyIcon }
])

// Disk usage from health ranking API (includes disk_usage_percent per agent)
function getDiskUsagePercent(server) {
  const ranking = healthRankingData.value.find(a => a.agent_id === server.id)
  if (ranking && ranking.disk_usage_percent != null && ranking.disk_usage_percent > 0) {
    return Math.round(ranking.disk_usage_percent)
  }
  return '--'
}

function getDiskUsageClass(server) {
  const pct = getDiskUsagePercent(server)
  if (pct === '--') return 'bg-surface-tertiary text-text-tertiary'
  if (pct >= 90) return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300'
  if (pct >= 75) return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300'
  return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
}

const navigateToServer = (serverId: string) => {
  router.push(`/sites/${serverId}`)
}

// Initialize agent metrics from database for VPN data
const {
  summary: agentSummary,
  aggregatedVpn,
  isLoading: agentLoading,
  error: agentError,
  hasData: hasAgentData
} = useAgentMetrics({
  autoRefresh: true,
  refreshInterval: 5000,
  enableAgentSummary: true,
  enableVpnAggregated: true,
  enableAgentStatus: false
})

// Gateway system metrics via WebSocket - used for real-time bandwidth updates
const {
  performanceMetrics,
  rawMetrics,
  isConnected: gatewayConnected,
  connect: connectGateway
} = useRealtimeMetrics()

// Real server data from API
// One agent as this view consumes it.
//
// `ref([])` alone infers `never[]` -- an array that can hold nothing -- so every
// `server.id` in the template was a type error. That single untyped declaration was
// responsible for ~100 of this file's TypeScript errors, all of them phantoms.
//
// The fields the template actually reads are named, so an API rename now breaks the
// build instead of silently rendering undefined. The index signature covers the rest
// of the payload, which this view passes through without reading.
interface AgentSummary {
  id: string
  name?: string
  hostname?: string
  location?: string
  status?: string
  health?: string
  version?: string
  build_number?: string | number
  connected?: boolean
  authenticated?: boolean
  is_system_agent?: boolean
  clients?: number
  connected_clients?: number
  interfaces?: number
  users?: number
  vpn_endpoints?: number
  bandwidth_mbps?: number
  traffic_formatted?: string
  deployment_mode?: string
  [key: string]: any
}

const servers = ref<AgentSummary[]>([])

// Health ranking data from API
// Same trap as `servers` above: an untyped ref([]) infers never[], and every field
// access on it becomes a type error. Name what the template reads.
interface SiteHealthEntry {
  agent_id: string
  cpu_usage_percent?: number
  memory_usage_percent?: number
  disk_usage_percent?: number
  latency_ms?: number
  health_percentage?: number
  [key: string]: any
}

const healthRankingData = ref<SiteHealthEntry[]>([])
const healthRankingLoading = ref(false)

// Latency history for mini chart in Sites card
// Latency data points, fed straight into the chart -- the view does not read
// individual fields, so the payload shape stays with the API.
const sitesLatencyHistory = ref<Record<string, any>[]>([])

// Per-agent latency history for individual agent charts
const agentLatencyData = ref<Record<string, any[]>>({})

// Transform per-agent latency data into series format for the Sites Health card mini chart
const sitesAgentSeries = computed(() => {
  const entries = Object.entries(agentLatencyData.value)
  if (entries.length <= 1) return [] // Only show per-agent lines when there are 2+ agents
  return entries
    .filter(([_, data]) => data && data.length > 0)
    .map(([agentId, data]) => ({
      name: agentId,
      data: data
    }))
})

// Binary update state
const gatewayVersion = ref('')
const gatewayBuild = ref('')
const updatingAgents = ref<Record<string, string>>({}) // agentId -> state

const outdatedAgentIds = ref<Set<string>>(new Set())

const hasOutdatedAgents = computed(() => {
  return servers.value.some(s => s.status === 'online' && outdatedAgentIds.value.has(s.id))
})

const isAgentOutdated = (server: any) => {
  if (server.status !== 'online') return false
  return outdatedAgentIds.value.has(server.id)
}

const loadBinaryUpdateStatus = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/agents/binary-update/status')
    gatewayVersion.value = data.gateway_version || ''
    gatewayBuild.value = data.gateway_build || ''
    // Sync outdated and in-progress states from server
    const serverStates: Record<string, string> = {}
    const outdated = new Set<string>()
    if (data.agents) {
      for (const agent of data.agents) {
        if (agent.update_available) {
          outdated.add(agent.agent_id)
        }
        if (agent.update_state && agent.update_state !== 'complete' && agent.update_state !== 'completed_no_health_check' && agent.update_state !== 'failed') {
          serverStates[agent.agent_id] = agent.update_state
        }
        // Sync version/build into server cards so display updates after agent binary update
        const server = servers.value.find((s: any) => s.id === agent.agent_id)
        if (server && agent.agent_version) {
          server.version = agent.agent_version
          server.build_number = agent.agent_build || server.build_number
        }
      }
    }
    outdatedAgentIds.value = outdated
    updatingAgents.value = serverStates
  } catch (error) {
    console.warn('Failed to load binary update status:', error)
  }
}

const triggerAgentUpdate = async (agentId: string) => {
  try {
    updatingAgents.value[agentId] = 'pending'
    await apiRequest(`/api/v1/admin/agents/${agentId}/binary-update`, { method: 'POST' })
    // Poll status until complete/failed (every 3s, max 60 attempts = 3min)
    startUpdatePolling()
  } catch (error: any) {
    console.error('Failed to trigger agent update:', error)
    delete updatingAgents.value[agentId]
    showToast(tr('Update not started: {0}', [apiErrorText(error)]), 'error')
  }
}

let updatePollInterval: ReturnType<typeof setInterval> | null = null
const startUpdatePolling = () => {
  if (updatePollInterval) return
  let attempts = 0
  updatePollInterval = setInterval(async () => {
    attempts++
    await loadBinaryUpdateStatus()
    // Stop polling when no agents are updating or after 60 attempts
    const hasActive = Object.keys(updatingAgents.value).length > 0
    if (!hasActive || attempts >= 60) {
      clearInterval(updatePollInterval!)
      updatePollInterval = null
    }
  }, 3000)
}

const triggerBulkUpdate = async () => {
  try {
    const data = await apiRequest('/api/v1/admin/agents/binary-update', { method: 'POST' })
    if (data?.results) {
      for (const result of data.results) {
        if (result.status === 'triggered') {
          updatingAgents.value[result.agent_id] = 'pending'
        }
      }
    }
  } catch (error) {
    console.error('Failed to trigger bulk update:', error)
    showToast(tr('Updates not started: {0}', [apiErrorText(error)]), 'error')
  }
}

// Load real server data from API
const loadServersData = async () => {
  try {
    const [serverData, statusData] = await Promise.all([
      apiRequest('/api/servers'),
      apiRequest('/api/v1/agents/status').catch(() => ({ agents: [] }))
    ])

    // Build per-agent status lookup
    const agentStatusMap = {}
    if (statusData?.agents) {
      for (const agent of statusData.agents) {
        agentStatusMap[agent.agent_id] = agent
      }
    }

    servers.value = serverData.map((server: any) => {
      const agentStatus = agentStatusMap[server.id] || {}
      return {
        id: server.id,
        name: server.id,
        location: server.location,
        status: server.authenticated ? 'online' : 'offline',
        clients: agentStatus.connected_clients || 0,
        interfaces: agentStatus.vpn_endpoints || 0,
        bandwidth_mbps: agentStatus.bandwidth_mbps || 0,
        traffic_formatted: agentStatus.traffic_formatted || '0 B',
        health: server.health || null,
        is_system_agent: server.is_system_agent || false,
        deployment_mode: server.deployment_mode || '',
        hostname: server.hostname || '',
        version: server.version || '',
        build_number: server.build_number || ''
      }
    })
  } catch (error) {
    console.error('Failed to load servers data:', error)
  }
}

// VPN Endpoints computed properties (using agentSummary - accurate counts from agent metrics)
const vpnEndpoints = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  return agentSummary.value?.total_interfaces || 0
})

// Running/active interfaces count (for top-right display like Dashboard)
const interfacesRunning = computed(() => {
  // All configured interfaces are considered running
  // In future, filter by status if interface status tracking is added
  return vpnEndpoints.value
})

const connectedClients = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) return 0
  // CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
  const wgClients = agentSummary.value?.connected_users || 0
  const ovpnClients = agentSummary.value?.openvpn_clients_connected || 0
  const wgExits = agentSummary.value?.vpn_provider_peers_connected || 0
  const ovpnExits = agentSummary.value?.openvpn_exits_connected || 0
  const ipsecConns = agentSummary.value?.ipsec_connections_connected || 0
  return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConns
})

const vpnBreakdown = computed(() => {
  // Keep previous value during loading to prevent flickering
  if (!hasAgentData.value && !agentSummary.value) {
    return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
  }

  // Use actual interface breakdown from agent summary
  const wireguardCount = agentSummary.value?.wireguard_endpoints || 0
  const openvpnCount = agentSummary.value?.openvpn_endpoints || 0
  const ipsecCount = agentSummary.value?.ipsec_endpoints || 0

  return {
    total: wireguardCount + openvpnCount + ipsecCount,
    wireguard: wireguardCount,
    openvpn: openvpnCount,
    ipsec: ipsecCount
  }
})

// VPN Provider Peers Statistics (overlay exit points) - same as Dashboard
const vpnProviderStats = computed(() => {
  // VPN Provider Peers (from overlay provider interfaces)
  const vpnProviderConnected = agentSummary.value?.vpn_provider_peers_connected || 0
  const vpnProviderHealthy = agentSummary.value?.vpn_provider_peers_healthy || 0
  const vpnProviderTotal = agentSummary.value?.vpn_provider_peers_total || 0

  // User peers (from overlay client interfaces)
  const connectedUsers = agentSummary.value?.connected_users || 0
  const totalUsers = agentSummary.value?.total_users || 0

  return {
    users: connectedUsers,
    totalUsers: totalUsers,
    connected: vpnProviderConnected,
    healthy: vpnProviderHealthy,
    total: vpnProviderTotal
  }
})

// OpenVPN Provider Stats (separate from WireGuard) - same as Dashboard
const openvpnProviderStats = computed(() => {
  // OpenVPN clients
  const openvpnClientsConnected = agentSummary.value?.openvpn_clients_connected || 0
  const openvpnClientsTotal = agentSummary.value?.openvpn_clients_total || 0

  // OpenVPN overlay exit points
  const openvpnExitsConnected = agentSummary.value?.openvpn_exits_connected || 0
  const openvpnExitsHealthy = agentSummary.value?.openvpn_exits_healthy || 0
  const openvpnExitsTotal = agentSummary.value?.openvpn_exits_total || 0

  return {
    clients: openvpnClientsConnected,
    totalClients: openvpnClientsTotal,
    connected: openvpnExitsConnected,
    healthy: openvpnExitsHealthy,
    total: openvpnExitsTotal
  }
})

// IPSec Provider Stats
const ipsecProviderStats = computed(() => ({
  connections: agentSummary.value?.ipsec_connections_connected || 0,
  totalConnections: agentSummary.value?.ipsec_connections_total || 0,
  connected: agentSummary.value?.ipsec_exits_connected || 0,
  healthy: agentSummary.value?.ipsec_exits_healthy || 0,
  total: agentSummary.value?.ipsec_exits_total || 0
}))

// Health breakdown computed properties
// Only online sites count: the last stored health row of a site that has
// been offline for days still said 100%.
const healthyServers = computed(() => {
  return servers.value.filter(server =>
    server.status === 'online' && server.health && server.health.health_percentage === 100
  ).length
})

const degradedServers = computed(() => {
  return servers.value.filter(server =>
    server.status === 'online' && server.health && server.health.health_percentage < 100
  ).length
})

const connectedServers = computed(() => {
  return servers.value.filter(server => server.status === 'online').length
})

// Health metrics averages from health ranking data
const healthMetricsAvg = computed(() => {
  if (!healthRankingData.value || healthRankingData.value.length === 0) {
    return { latency: null, cpu: null, memory: null }
  }

  const data = healthRankingData.value
  const validLatency = data.filter(a => a.latency_ms !== null && a.latency_ms !== undefined)
  const validCpu = data.filter(a => a.cpu_usage_percent !== null && a.cpu_usage_percent !== undefined)
  const validMemory = data.filter(a => a.memory_usage_percent !== null && a.memory_usage_percent !== undefined)

  return {
    latency: validLatency.length > 0
      ? validLatency.reduce((sum, a) => sum + a.latency_ms, 0) / validLatency.length
      : null,
    cpu: validCpu.length > 0
      ? validCpu.reduce((sum, a) => sum + a.cpu_usage_percent, 0) / validCpu.length
      : null,
    memory: validMemory.length > 0
      ? validMemory.reduce((sum, a) => sum + a.memory_usage_percent, 0) / validMemory.length
      : null
  }
})

// Load health ranking data
const loadHealthRankingData = async () => {
  try {
    healthRankingLoading.value = true
    const response = await apiRequest('/api/v1/sites/health/ranking/all')
    healthRankingData.value = response?.agents || []
  } catch (error) {
    console.error('Failed to load health ranking data:', error)
    healthRankingData.value = []
  } finally {
    healthRankingLoading.value = false
  }
}

// Load latency data for Sites card mini chart
const loadSitesLatencyHistory = async () => {
  try {
    const response = await apiRequest('/api/v1/sites/latency/summary')
    if (response?.data_points && response.data_points.length > 0) {
      sitesLatencyHistory.value = response.data_points
    }
  } catch (error) {
    console.warn('Failed to load latency summary:', error)
  }
}

// Load per-agent latency data for individual agent charts
const loadAgentLatencyData = async () => {
  const onlineServers = servers.value.filter(s => s.status === 'online')
  await Promise.all(onlineServers.map(async (server) => {
    try {
      const response = await apiRequest(`/api/v1/sites/latency/summary?agent_id=${server.id}`)
      if (response?.data_points && response.data_points.length > 0) {
        agentLatencyData.value[server.id] = response.data_points
      }
    } catch {
      // Silently skip agents with no latency data
    }
  }))
}

// Format bandwidth using same function as chart
// Bandwidth can never be negative, so we always use absolute value
const formatBandwidth = (bytes) => {
  if (!bytes || bytes <= 0) return '0 B/s'

  const units = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const factor = 1024
  let size = Math.abs(bytes)
  let unitIndex = 0

  while (size >= factor && unitIndex < units.length - 1) {
    size /= factor
    unitIndex++
  }

  const formatted = size.toFixed(size < 10 ? 1 : 0)
  return `${formatted} ${units[unitIndex]}`
}

// Dark mode detection
const isDarkMode = computed(() => {
  return document.documentElement.classList.contains('dark')
})

// Validate bandwidth rate - must be positive and reasonable (max 1 Gbps = 125 MB/s)
const MAX_REASONABLE_BANDWIDTH = 1 * 1024 * 1024 * 1024 / 8 // 1 Gbps in bytes/s (~125 MB/s)
const validateBandwidthRate = (rate: number, label = '') => {
  if (!rate || rate < 0 || !Number.isFinite(rate)) return 0
  if (rate > MAX_REASONABLE_BANDWIDTH) {
    console.warn(`[Bandwidth] Unrealistic rate detected${label ? ' for ' + label : ''}: ${(rate / 1024 / 1024).toFixed(1)} MB/s - clamping to max`)
    return MAX_REASONABLE_BANDWIDTH
  }
  return rate
}

// Bandwidth history for chart (WebSocket-based, no polling)
const BANDWIDTH_HISTORY_SIZE = 50
const bandwidthHistory = ref({
  upload: [] as number[],
  download: [] as number[],
  initialized: false
})

// Current bandwidth values from WebSocket
const bandwidthState = ref({
  uploadBytes: 0,
  downloadBytes: 0,
  lastUpdate: null as Date | null
})

// Previous byte counters for rate calculation (WebSocket sends absolute values)
const prevByteCounts = ref({
  tx: 0,
  rx: 0
})

// Load initial bandwidth history from DB (once on mount)
const loadInitialBandwidthHistory = async () => {
  try {
    const result = await apiRequest(`/api/v1/agents/bandwidth/history?limit=${BANDWIDTH_HISTORY_SIZE}`)
    if (result.data && result.data.length > 0) {
      const sorted = [...result.data].sort((a: any, b: any) =>
        new Date(a.time || a.timestamp).getTime() - new Date(b.time || b.timestamp).getTime()
      )
      bandwidthHistory.value.upload = sorted.map((d: any) => validateBandwidthRate(d.tx_bytes_per_sec))
      bandwidthHistory.value.download = sorted.map((d: any) => validateBandwidthRate(d.rx_bytes_per_sec))

      const latest = sorted[sorted.length - 1]
      bandwidthState.value.uploadBytes = validateBandwidthRate(latest.tx_bytes_per_sec)
      bandwidthState.value.downloadBytes = validateBandwidthRate(latest.rx_bytes_per_sec)
      bandwidthState.value.lastUpdate = new Date(latest.time || latest.timestamp)
    }
    bandwidthHistory.value.initialized = true
  } catch (error) {
    console.error('Failed to load initial bandwidth history:', error)
    bandwidthHistory.value.initialized = true
  }
}

// Watch WebSocket metrics and update bandwidth history
watch(rawMetrics, (newMetrics: any) => {
  if (!newMetrics?.data || !bandwidthHistory.value.initialized) return

  const data = newMetrics.data
  const txBytes = data.network_bytes_sent || 0
  const rxBytes = data.network_bytes_received || 0

  if (txBytes === 0 && rxBytes === 0) return

  const now = Date.now()
  const hasPreviousData = bandwidthState.value.lastUpdate && prevByteCounts.value.tx > 0

  if (hasPreviousData) {
    const timeDiff = (now - bandwidthState.value.lastUpdate!.getTime()) / 1000

    if (timeDiff >= 1 && timeDiff < 15) {
      const txDelta = txBytes - prevByteCounts.value.tx
      const rxDelta = rxBytes - prevByteCounts.value.rx

      const txCounterReset = txBytes < prevByteCounts.value.tx * 0.5
      const rxCounterReset = rxBytes < prevByteCounts.value.rx * 0.5

      if (!txCounterReset && !rxCounterReset && txDelta >= 0 && rxDelta >= 0) {
        const txRate = validateBandwidthRate(txDelta / timeDiff, 'TX')
        const rxRate = validateBandwidthRate(rxDelta / timeDiff, 'RX')

        bandwidthHistory.value.upload = [...bandwidthHistory.value.upload.slice(-(BANDWIDTH_HISTORY_SIZE - 1)), txRate]
        bandwidthHistory.value.download = [...bandwidthHistory.value.download.slice(-(BANDWIDTH_HISTORY_SIZE - 1)), rxRate]
        bandwidthState.value.uploadBytes = txRate
        bandwidthState.value.downloadBytes = rxRate
      }
    }
  }

  prevByteCounts.value.tx = txBytes
  prevByteCounts.value.rx = rxBytes
  bandwidthState.value.lastUpdate = new Date(now)
}, { deep: true })

// Bandwidth data for dual-ring chart display
const bandwidthData = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  const totalUsage = uploadBytes + downloadBytes
  const dynamicMax = Math.max(totalUsage * 3, 10 * 1024)

  return {
    uploadBytes,
    downloadBytes,
    maxBandwidth: dynamicMax
  }
})

// Total bandwidth computed from same real-time data as chart
const totalBandwidth = computed(() => {
  const uploadBytes = bandwidthState.value.uploadBytes
  const downloadBytes = bandwidthState.value.downloadBytes
  return formatBandwidth(uploadBytes + downloadBytes)
})

// Auto-refresh latency data every 5 minutes
let latencyInterval = null

// Live agent connect/disconnect updates via WebSocket
const { on } = useWebSocket()
let unsubServerCount: (() => void) | null = null
let unsubBinaryUpdate: (() => void) | null = null

onMounted(() => {
  loadServersData()
  loadHealthRankingData() // Load health ranking for metrics summary
  loadSitesLatencyHistory() // Load latency summary for mini chart
  loadBinaryUpdateStatus() // Load gateway version for agent update checks
  loadInitialBandwidthHistory() // Load initial 50 values, then WebSocket takes over
  // Load per-agent latency data once servers are available
  watch(() => servers.value.length, (len) => {
    if (len > 0) loadAgentLatencyData()
  }, { immediate: true })
  // Note: useAgentMetrics automatically starts fetching data on mount
  // Note: useRealtimeMetrics automatically connects WebSocket on mount

  // Refresh latency chart data every 30 seconds
  latencyInterval = setInterval(() => {
    loadSitesLatencyHistory()
    loadAgentLatencyData()
  }, 30000)

  // Listen for agent connect/disconnect events to update site badges live
  unsubServerCount = on('server_count_update', (data: any) => {
    const connectedIds = new Set(data.connected_ids || [])
    const agentVersions = data.agent_versions || {}
    // Update each server's status and version in-place for instant reactivity
    for (const server of servers.value) {
      server.status = connectedIds.has(server.id) ? 'online' : 'offline'
      // Update version/build from broadcast if available
      if (agentVersions[server.id]) {
        server.version = agentVersions[server.id].version
        server.build_number = agentVersions[server.id].build_number
      }
    }
    // Refresh health and update status (version may have changed after update)
    loadHealthRankingData()
    loadBinaryUpdateStatus()
  })

  // Live agent binary-update progress via WebSocket. The gateway broadcasts every
  // stage the agent reports (downloading/verifying/replacing/restarting + %), so
  // the badge tracks it in real time instead of relying on polling, which missed
  // fast transitions and the restart window (the "not reliable" symptom).
  unsubBinaryUpdate = on('agent_binary_update_status', (data: any) => {
    if (!data || !data.agent_id) return
    const state = String(data.state || '')
    if (state === 'completed' || state === 'complete') {
      updatingAgents.value[data.agent_id] = 'done'
      setTimeout(() => { delete updatingAgents.value[data.agent_id] }, 3000)
      loadServersData() // pick up the new version after the update finishes
    } else if (state === 'failed') {
      updatingAgents.value[data.agent_id] = 'failed'
      setTimeout(() => { delete updatingAgents.value[data.agent_id] }, 6000)
    } else {
      const pct = typeof data.progress === 'number' && data.progress > 0 && data.progress < 100
        ? ` ${data.progress}%` : ''
      updatingAgents.value[data.agent_id] = state + pct
    }
  })
})

onUnmounted(() => {
  if (latencyInterval) {
    clearInterval(latencyInterval)
  }
  if (updatePollInterval) {
    clearInterval(updatePollInterval)
    updatePollInterval = null
  }
  if (unsubServerCount) {
    unsubServerCount()
  }
  if (unsubBinaryUpdate) {
    unsubBinaryUpdate()
  }
})
</script>
