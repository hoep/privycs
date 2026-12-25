<template>
  <div class="min-h-screen">
    <!-- Page header (Console .phead) -->
    <div>
      <div>
        <div class="phead">
          <div>
            <span class="k">[ SERVER OVERVIEW ]</span>
            <h1>Enterprise VPN Dashboard</h1>
            <p class="sub">Real-time monitoring and management</p>
          </div>
          <div class="phact" style="align-items:center">
            <!-- Mass Delete Indicator -->
            <MassDeleteIndicator />
            <!-- Security badge -->
            <div
              v-if="securityBadgeCount > 0"
              class="pill err cursor-pointer"
              @click="router.push('/security/bans')"
              title="Bans in force, without the community lists"
            >
              <ShieldCheckIcon class="h-3.5 w-3.5" />
              <span class="tabular-nums">{{ formatSecurityCount(securityBadgeCount) }}</span>
            </div>
            <!-- Live indicator -->
            <span class="pill on"><span class="pdot"></span>Live</span>
            <!-- Refresh -->
            <button
              @click="refreshAllData"
              :disabled="isRefreshing"
              class="btn btn-outline text-sm disabled:opacity-50 disabled:cursor-not-allowed"
              :title="isRefreshing ? 'Refreshing...' : 'Refresh all data'"
            >
              <svg
                :class="['w-4 h-4', isRefreshing ? 'animate-spin' : '']"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path>
              </svg>
              <span>Refresh</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div>
      <!-- KPI hero strip (Console .dx-kpis) -->
      <div class="dx-kpis">
        <!-- Site Health -->
        <div class="dx-kpi cursor-pointer" @click="handleStatCardClick(stats[0], 0)">
          <div class="top">
            <span class="lab"><span class="gi"><ServerIcon /></span> Site Health</span>
            <span class="chip" :class="degradedServers > 0 ? 'warn' : 'up'">{{ degradedServers > 0 ? 'degraded' : 'healthy' }}</span>
          </div>
          <div class="row">
            <div class="dx-ring">
              <svg viewBox="0 0 62 62">
                <circle class="t" cx="31" cy="31" r="26" />
                <circle
                  class="p"
                  :class="{ amber: degradedServers > 0 }"
                  cx="31" cy="31" r="26"
                  stroke-dasharray="163"
                  :stroke-dashoffset="163 - 163 * (siteServers.length ? healthyServers / siteServers.length : 0)"
                />
              </svg>
              <span class="c teal">{{ siteServers.length ? Math.round(healthyServers / siteServers.length * 100) : 0 }}%</span>
            </div>
            <div>
              <div class="big">{{ healthyServers }}<small>/{{ siteServers.length }}</small></div>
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
            <span class="chip" :class="interfacesRunning < vpnEndpoints ? 'warn' : 'up'">{{ interfacesRunning }}/{{ vpnEndpoints }} up</span>
          </div>
          <div class="big" style="margin-top:2px;cursor:pointer" @click="router.push('/vpn/unified/interfaces')">{{ interfacesRunning }}<small>/{{ vpnEndpoints }}</small></div>
          <div v-if="vpnBreakdown && vpnBreakdown.total > 0" class="dx-protos">
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/wireguard/interfaces')"><span class="pm"><ProtocolLogo protocol="wireguard" size="sm" /></span><b>{{ vpnBreakdown.wireguard }}</b></span>
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/openvpn/interfaces')"><span class="pm"><ProtocolLogo protocol="openvpn" size="sm" /></span><b>{{ vpnBreakdown.openvpn }}</b></span>
            <span class="dx-pc cursor-pointer" @click="router.push('/vpn/ipsec/interfaces')"><span class="pm"><ProtocolLogo protocol="ipsec" size="sm" /></span><b>{{ vpnBreakdown.ipsec }}</b></span>
          </div>
          <div class="sub" style="margin-top:12px;display:flex;flex-direction:column;gap:7px">
            <!-- Peers per protocol: WireGuard users / OpenVPN clients / IPSec connections (connected/total) -->
            <div style="display:flex;align-items:center;gap:8px">
              <span style="font-size:10.5px;text-transform:uppercase;letter-spacing:.04em;color:var(--fg-4);min-width:30px">peers</span>
              <span class="dx-pc cursor-pointer" title="WireGuard peers (connected / total)" @click="router.push('/vpn/wireguard/peers/clients')"><span class="pm"><ProtocolLogo protocol="wireguard" size="sm" /></span><b>{{ vpnProviderStats?.users || 0 }}/{{ vpnProviderStats?.totalUsers || 0 }}</b></span>
              <span class="dx-pc cursor-pointer" title="OpenVPN clients (connected / total)" @click="router.push('/vpn/openvpn/clients')"><span class="pm"><ProtocolLogo protocol="openvpn" size="sm" /></span><b>{{ openvpnProviderStats?.clients || 0 }}/{{ openvpnProviderStats?.totalClients || 0 }}</b></span>
              <span class="dx-pc cursor-pointer" title="IPSec connections (connected / total)" @click="router.push('/vpn/ipsec/clients')"><span class="pm"><ProtocolLogo protocol="ipsec" size="sm" /></span><b>{{ ipsecProviderStats?.connections || 0 }}/{{ ipsecProviderStats?.totalConnections || 0 }}</b></span>
            </div>
            <!-- Exit points per protocol: connected (live) / total -->
            <div style="display:flex;align-items:center;gap:8px">
              <span style="font-size:10.5px;text-transform:uppercase;letter-spacing:.04em;color:var(--fg-4);min-width:30px">exits</span>
              <span class="dx-pc cursor-pointer" title="WireGuard exit points (connected / total)" @click="router.push('/vpn/unified/exits')"><span class="pm"><ProtocolLogo protocol="wireguard" size="sm" /></span><b>{{ vpnProviderStats?.connected || 0 }}/{{ vpnProviderStats?.total || 0 }}</b></span>
              <span class="dx-pc cursor-pointer" title="OpenVPN exit points (connected / total)" @click="router.push('/vpn/unified/exits')"><span class="pm"><ProtocolLogo protocol="openvpn" size="sm" /></span><b>{{ openvpnProviderStats?.connected || 0 }}/{{ openvpnProviderStats?.total || 0 }}</b></span>
              <span class="dx-pc cursor-pointer" title="IPSec exit points (connected / total)" @click="router.push('/vpn/unified/exits')"><span class="pm"><ProtocolLogo protocol="ipsec" size="sm" /></span><b>{{ ipsecProviderStats?.connected || 0 }}/{{ ipsecProviderStats?.total || 0 }}</b></span>
            </div>
          </div>
        </div>

        <!-- System Health -->
        <div class="dx-kpi">
          <div class="top">
            <span class="lab"><span class="gi"><CpuChipIcon /></span> System Health</span>
            <span class="chip" :class="(systemHealth?.score ?? 100) < 70 ? 'warn' : 'up'">{{ (systemHealth?.score ?? 100) < 70 ? 'degraded' : 'healthy' }}</span>
          </div>
          <div class="row">
            <div class="dx-ring">
              <svg viewBox="0 0 62 62">
                <circle class="t" cx="31" cy="31" r="26" />
                <circle
                  class="p"
                  :class="{ amber: (systemHealth?.score ?? 100) < 70, red: (systemHealth?.score ?? 100) < 40 }"
                  cx="31" cy="31" r="26"
                  stroke-dasharray="163"
                  :stroke-dashoffset="163 - 163 * ((systemHealth?.score ?? 0) / 100)"
                />
              </svg>
              <span class="c">{{ Math.round(systemHealth?.score ?? 0) }}%</span>
            </div>
            <div style="min-width:0;flex:1">
              <div v-if="stats[2].healthDetails" class="dx-checks">
                <div
                  v-for="d in stats[2].healthDetails"
                  :key="d.name"
                  class="dx-check"
                  style="padding:5px 0;font-size:12.5px"
                >
                  <span class="nm">{{ d.name }}</span>
                  <span
                    class="vv"
                    :class="{ ok: d.status === 'good', warn: d.status === 'warning' || d.status === 'critical', bad: d.status === 'error' }"
                  >{{ d.value }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Network -->
        <div class="dx-kpi">
          <div class="top">
            <span class="lab"><span class="gi"><ChartBarIcon /></span> Network</span>
            <span v-if="stats[3].change" class="chip" :class="stats[3].changeType === 'increase' ? 'up' : 'warn'">{{ stats[3].changeType === 'increase' ? '&uarr;' : '&darr;' }} {{ stats[3].change }}</span>
          </div>
          <!-- Cumulative network traffic (RX/TX total), big .dx-tile formatting.
               Live speed lives in the RealtimeMetrics Network card. -->
          <div class="dx-tiles" style="margin-top:10px">
            <div class="dx-tile">
              <div class="l"><ArrowDownIcon /> RX</div>
              <div class="v">{{ stats[3].splitData ? stats[3].splitData.rx : '0 B' }}</div>
            </div>
            <div class="dx-tile">
              <div class="l"><ArrowUpIcon /> TX</div>
              <div class="v">{{ stats[3].splitData ? stats[3].splitData.tx : '0 B' }}</div>
            </div>
          </div>
          <div v-if="stats[3].latencyProviders" class="dx-lat" style="margin-top:10px">
            <div v-for="provider in stats[3].latencyProviders" :key="provider.name" class="g" style="padding:6px 4px;display:flex;align-items:center;justify-content:center;gap:6px">
              <span style="display:inline-flex" :title="provider.name">
                <svg v-if="provider.icon === 'microsoft'" viewBox="0 0 24 24" style="width:15px;height:15px">
                  <path fill="#F25022" d="M0 0h11.5v11.5H0z" /><path fill="#7FBA00" d="M12.5 0H24v11.5h-11.5z" /><path fill="#00A4EF" d="M0 12.5h11.5V24H0z" /><path fill="#FFB900" d="M12.5 12.5H24V24h-11.5z" />
                </svg>
                <svg v-else-if="provider.icon === 'google'" viewBox="0 0 24 24" style="width:15px;height:15px">
                  <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" /><path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" /><path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" /><path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" />
                </svg>
                <svg v-else-if="provider.icon === 'cloudflare'" viewBox="0 0 24 24" style="width:15px;height:15px">
                  <path fill="#F48120" d="M21.69 14.7c.07-.33.1-.69.02-1.07a3.21 3.21 0 0 0-2.95-2.6h-.5l-.19-.02c-.06-.71-.34-1.39-.84-1.9a3.41 3.41 0 0 0-2.41-1c-1.26 0-2.37.69-2.96 1.73a4.8 4.8 0 0 0-3.8-1.9c-2.31 0-4.29 1.62-4.8 3.84C5.06 11.96 4 13.22 4 14.7c0 .11.01.22.02.33H21.67c.01-.11.02-.22.02-.33z" />
                </svg>
              </span>
              <span class="ms" style="font-size:11px">{{ provider.loading ? '...' : provider.latency.replace('ms', '') }}<small style="font-size:8px;color:var(--fg-4)"> ms</small></span>
            </div>
          </div>
        </div>
      </div>

      <!-- Real-time Metrics Panel -->
      <div class="mb-8">
        <RealtimeMetricsPanel />
      </div>

      <!-- Live funnels: traffic and attacks, side by side -->
      <div class="grid grid-cols-1 xl:grid-cols-2 gap-6 mb-8">
        <LiveTrafficFunnelCard />
        <LiveAttackFunnelCard />
      </div>

      <!-- Bandwidth + Certificates - 2/3 + 1/3 -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <div class="lg:col-span-2">
          <BandwidthTrendCard :key="refreshCount" />
        </div>
        <CertExpiryCard :key="refreshCount" />
      </div>

      <!-- Live Activity + Security Events - Side by Side -->
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
        <LiveActivityCard :key="refreshCount" />
        <SecurityEventsCard :key="refreshCount" />
      </div>

      <!-- Connected dashboards (which sessions receive live updates) +
           routing delivery (clients still owed their rules) -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mb-8">
        <ConnectedDashboardsCard />
        <RoutingIntentsCard />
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
        <router-link to="/users" class="qa">
          <span class="ic"><UserPlusIcon /></span>
          <div><div class="t">Add User</div><div class="d">Create user account</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link to="/security/audit" class="qa">
          <span class="ic"><ShieldCheckIcon /></span>
          <div><div class="t">Security Audit</div><div class="d">Review security status</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link to="/maintenance/backup" class="qa">
          <span class="ic"><ArchiveBoxIcon /></span>
          <div><div class="t">Backups</div><div class="d">Backup &amp; restore</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
        <router-link to="/settings/updates" class="qa">
          <span class="ic"><ArrowPathIcon /></span>
          <div><div class="t">Updates</div><div class="d">System &amp; agent updates</div></div>
          <svg class="arr" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px"><path d="M9 6l6 6-6 6" /></svg>
        </router-link>
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { showTime } from '@/utils/dateTime'
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '@/config/api.js'
import { useWebSocket } from '@/composables/useWebSocket'
import {
  ServerIcon,
  UserGroupIcon,
  GlobeAltIcon,
  ChartBarIcon,
  ArrowUpIcon,
  ArrowDownIcon,
  ExclamationTriangleIcon,
  XMarkIcon,
  PlusIcon,
  UserPlusIcon,
  ShieldCheckIcon,
  SignalIcon,
  ComputerDesktopIcon,
  UsersIcon,
  QuestionMarkCircleIcon,
  BoltIcon,
  CpuChipIcon,
  CircleStackIcon,
  BuildingOffice2Icon,
  ArchiveBoxIcon,
  ArrowPathIcon,
} from '@heroicons/vue/24/outline'

import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import RealtimeMetricsPanel from '@/components/dashboard/RealtimeMetricsPanel.vue'
import LiveActivityCard from '@/components/dashboard/LiveActivityCard.vue'
import LiveTrafficFunnelCard from '@/components/dashboard/LiveTrafficFunnelCard.vue'
import LiveAttackFunnelCard from '@/components/dashboard/LiveAttackFunnelCard.vue'
import BandwidthTrendCard from '@/components/dashboard/BandwidthTrendCard.vue'
import SecurityEventsCard from '@/components/dashboard/SecurityEventsCard.vue'
import CertExpiryCard from '@/components/dashboard/CertExpiryCard.vue'
import ConnectedDashboardsCard from '@/components/dashboard/ConnectedDashboardsCard.vue'
import RoutingIntentsCard from '@/components/dashboard/RoutingIntentsCard.vue'
import SystemHealthGauge from '@/components/charts/SystemHealthGauge.vue'
import SitesLatencyMiniChart from '@/components/charts/SitesLatencyMiniChart.vue'
import { useHybridMetrics } from '@/composables/useHybridMetrics'
import { useTheme } from '@/composables/useTheme'
import { API_ENDPOINTS, buildApiUrl, getAPIBaseURL } from '@/config/api'
import sslConfigAPI from '@/services/sslConfigApi'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import AppTooltip from '@/components/ui/AppTooltip.vue'

// Initialize hybrid metrics (Gateway WebSocket + Agent Database)
// This provides the best of both data sources:
// - Gateway WebSocket: Real-time system metrics (CPU, Memory, Network)
// - Agent Database: Aggregated VPN metrics (endpoints, clients, bandwidth)
// - Seamless fallback and intelligent data prioritization
const {
  metrics: currentMetrics,
  performanceMetrics,
  vpnMetrics, // Gateway VPN data (for interface info)
  isConnected,
  isConnecting, // Loading state for initial data fetch
  connect,
  dataSourceInfo, // Hybrid-specific: track data sources
  systemHealth,   // Combined health from both sources
  agentMetrics    // Direct access to agent metrics
} = useHybridMetrics()

// Theme
const { isDark } = useTheme()

// Router
const router = useRouter()

// Refresh functionality
const isRefreshing = ref(false)
// Changes with every refresh: the cards that load their own data start again.
const refreshCount = ref(0)

// Security badge count for header
const securityBadgeCount = ref(0)

function formatSecurityCount(count) {
  if (count >= 1000000) return (count / 1000000).toFixed(1) + 'M'
  if (count >= 1000) return (count / 1000).toFixed(1) + 'k'
  return String(count)
}

async function loadSecurityBadge() {
  try {
    // The lists of the CrowdSec community hold thousands of addresses that never
    // came near these sites.
    const resp = await apiRequest('/api/v1/admin/crowdsec/bans/summary')
    securityBadgeCount.value = Object.entries(resp?.summary?.by_origin || {})
      .filter(([origin]) => !['capi', 'lists', 'list'].includes(origin))
      .reduce((sum, [, count]) => sum + Number(count), 0)
  } catch { /* ignore */ }
}

// Get agentSummary from agentMetrics for the standalone VPN Status card
const agentSummary = computed(() => agentMetrics.value?.summary?.value)

// VPN Endpoints (total interfaces)
const vpnEndpoints = computed(() => {
  return agentSummary.value?.total_interfaces || 0
})

// Running interfaces
const interfacesRunning = computed(() => {
  return agentSummary.value?.running_endpoints ?? vpnEndpoints.value
})

// VPN breakdown for mini cards
const vpnBreakdown = computed(() => {
  if (!agentSummary.value) {
    return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
  }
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

// IPSec Provider Stats
const ipsecProviderStats = computed(() => {
  return {
    connections: agentSummary.value?.ipsec_connections_connected || 0,
    totalConnections: agentSummary.value?.ipsec_connections_total || 0,
    connected: agentSummary.value?.ipsec_exits_connected || 0,
    healthy: agentSummary.value?.ipsec_exits_healthy || 0,
    total: agentSummary.value?.ipsec_exits_total || 0
  }
})

// VPN Provider Peers Statistics (WireGuard overlay exit points)
const vpnProviderStats = computed(() => {
  return {
    users: agentSummary.value?.connected_users || 0,
    totalUsers: agentSummary.value?.total_users || 0,
    connected: agentSummary.value?.vpn_provider_peers_connected || 0,
    healthy: agentSummary.value?.vpn_provider_peers_healthy || 0,
    total: agentSummary.value?.vpn_provider_peers_total || 0
  }
})

// OpenVPN Provider Stats
const openvpnProviderStats = computed(() => {
  return {
    clients: agentSummary.value?.openvpn_clients_connected || 0,
    totalClients: agentSummary.value?.openvpn_clients_total || 0,
    connected: agentSummary.value?.openvpn_exits_connected || 0,
    healthy: agentSummary.value?.openvpn_exits_healthy || 0,
    total: agentSummary.value?.openvpn_exits_total || 0
  }
})

// Removed broken database API - using agentSummary for accurate counts

// Handle stat card clicks
const handleStatCardClick = (stat: any, index: number) => {
  // Active Sites card (index 0) -> navigate to /sites
  if (index === 0) {
    router.push('/sites')
  }
  // VPN Status card -> navigate to /interfaces
  else if (stat.name === tr('VPN Status')) {
    router.push('/interfaces')
  }
}

// Legacy fallback data - now using hybrid metrics for accurate VPN data
const staticVpnData = ref({ connected_peers: 0, total_peers: 0 })

// SSL Health Status
const sslHealth = ref('valid') // valid, expires_warning, expires_soon, invalid, no_certificate
const sslDaysRemaining = ref<number | null>(null) // Days until SSL certificate expires

// System Health Gauge values
const gaugeCpuUsage = computed(() => {
  return currentMetrics.value?.system?.cpu_usage || 0
})

const gaugeMemoryUsage = computed(() => {
  return currentMetrics.value?.system?.memory_usage || 0
})

const gaugeVpnHealth = computed(() => {
  // Calculate VPN health based on connected/total ratio and service status
  const agentSummary = agentMetrics.value?.summary?.value
  if (!agentSummary) return 0

  const connectedAgents = currentMetrics.value?.system?.connected_agents || 0
  const totalInterfaces = agentSummary.total_interfaces || 0
  const connectedPeers = agentSummary.connected_peers || 0
  const totalPeers = agentSummary.total_peers || 1

  // VPN health score:
  // - 50% based on agent connectivity
  // - 50% based on peer connectivity ratio
  let health = 0

  // Agent connectivity (50%)
  if (connectedAgents > 0) {
    health += 50
  }

  // Peer connectivity ratio (50%)
  if (totalPeers > 0) {
    const peerRatio = (connectedPeers / totalPeers) * 50
    health += peerRatio
  } else if (totalInterfaces > 0) {
    // If no peers but interfaces exist, give partial credit
    health += 25
  }

  return Math.round(health)
})

const gaugeSslHealth = computed(() => {
  // SSL health based on certificate validity and days until expiry
  // 100% = valid with 30+ days, scales down as expiry approaches
  const status = sslHealth.value
  if (status === 'valid') return 100
  if (status === 'expires_warning') return 70  // 7-30 days
  if (status === 'expires_soon') return 40     // < 7 days
  if (status === 'invalid') return 10
  if (status === 'no_certificate') return 0
  return 0
})

const gaugeMetricsFlow = computed(() => {
  // Metrics flow health based on seconds since last update
  const vpnAggregated = agentMetrics.value?.aggregatedVpn?.value
  if (!vpnAggregated?.metrics_flow) return 0

  let secondsSince = vpnAggregated.metrics_flow.seconds_since_update

  // If we have last_update_time, calculate locally for accuracy
  if (vpnAggregated.metrics_flow.last_update_time) {
    const lastUpdateTime = new Date(vpnAggregated.metrics_flow.last_update_time)
    const now = new Date()
    secondsSince = Math.floor((now - lastUpdateTime) / 1000)
  }

  // Health score: 100% at 0s, decreasing as delay increases
  if (secondsSince <= 5) return 100
  if (secondsSince <= 10) return 90
  if (secondsSince <= 20) return 80
  if (secondsSince <= 30) return 70
  if (secondsSince <= 60) return 50
  if (secondsSince <= 120) return 30
  return 10
})

// Reactive stats - connected to real metrics
const stats = ref([
  {
    name: tr('Sites'),
    value: computed(() => {
      // Sites shows healthy/total servers
      return `${healthyServers.value}/${siteServers.value.length}`
    }),
    change: null,
    changeType: 'increase',
    icon: ServerIcon
  },
  {
    name: tr('VPN Status'),
    // Show both VPN Endpoints and Connected Users (using agentSummary)
    vpnEndpoints: computed(() => {
      // Prioritize Agent database data for accurate endpoint count
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary?.total_interfaces !== undefined) {
        return agentSummary.total_interfaces
      }

      // Fallback to Gateway WebSocket data
      const gatewayVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
      return gatewayVpnInterfaces.length
    }),
    // Running/active interfaces count (for top-right display)
    interfacesRunning: computed(() => {
      // Use same data source as vpnEndpoints for consistency
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary?.total_interfaces !== undefined) {
        return agentSummary.running_endpoints ?? agentSummary.total_interfaces
      }
      // Fallback to Gateway WebSocket data
      const gatewayVpnInterfaces = vpnMetrics.value?.vpn_interfaces || vpnMetrics.value?.interfaces || []
      return gatewayVpnInterfaces.length
    }),
    connectedUsers: computed(() => {
      // Prioritize Agent database data for accurate peer count
      // CONSOLIDATED: WireGuard clients + OpenVPN clients + WireGuard exits + OpenVPN exits + IPSec connections
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wgClients = agentSummary.connected_users || 0
        const ovpnClients = agentSummary.openvpn_clients_connected || 0
        const wgExits = agentSummary.vpn_provider_peers_connected || 0
        const ovpnExits = agentSummary.openvpn_exits_connected || 0
        const ipsecConns = agentSummary.ipsec_connections_connected || 0
        return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConns
      }

      // Fallback to Gateway/performance metrics
      return performanceMetrics.value?.vpn?.connections || vpnMetrics.value?.connected_peers || 0
    }),
    // Total users/connections count
    totalUsers: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wgClients = agentSummary.total_users || 0
        const ovpnClients = agentSummary.openvpn_clients_total || 0
        const wgExits = agentSummary.vpn_provider_peers_total || 0
        const ovpnExits = agentSummary.openvpn_exits_total || 0
        const ipsecConnsTotal = agentSummary.ipsec_connections_total || 0
        return wgClients + ovpnClients + wgExits + ovpnExits + ipsecConnsTotal
      }
      return 0
    }),
    // VPN breakdown for mini cards (using agentSummary)
    vpnBreakdown: computed(() => {
      // Use Agent database data first - it has the proper protocol breakdown
      const agentSummary = agentMetrics.value?.summary?.value
      if (agentSummary) {
        const wireguardCount = agentSummary.wireguard_endpoints || 0
        const openvpnCount = agentSummary.openvpn_endpoints || 0
        const ipsecCount = agentSummary.ipsec_endpoints || 0
        const total = wireguardCount + openvpnCount + ipsecCount

        if (total > 0) {
          return {
            total: total,
            wireguard: wireguardCount,
            openvpn: openvpnCount,
            ipsec: ipsecCount
          }
        }
      }

      return { total: 0, wireguard: 0, openvpn: 0, ipsec: 0 }
    }),
    // VPN Provider Peers Statistics (overlay exit points)
    vpnProviderStats: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value

      // VPN Provider Peers (from overlay provider interfaces)
      const vpnProviderConnected = agentSummary?.vpn_provider_peers_connected || 0
      const vpnProviderHealthy = agentSummary?.vpn_provider_peers_healthy || 0
      const vpnProviderTotal = agentSummary?.vpn_provider_peers_total || 0

      // User peers (from overlay client interfaces)
      const connectedUsers = agentSummary?.connected_users || 0
      const totalUsers = agentSummary?.total_users || 0

      return {
        users: connectedUsers,
        totalUsers: totalUsers,
        connected: vpnProviderConnected,
        healthy: vpnProviderHealthy,
        total: vpnProviderTotal
      }
    }),
    // OpenVPN Provider Stats (separate from WireGuard)
    openvpnProviderStats: computed(() => {
      const agentSummary = agentMetrics.value?.summary?.value

      // OpenVPN clients
      const openvpnClientsConnected = agentSummary?.openvpn_clients_connected || 0
      const openvpnClientsTotal = agentSummary?.openvpn_clients_total || 0

      // OpenVPN overlay exit points
      const openvpnExitsConnected = agentSummary?.openvpn_exits_connected || 0
      const openvpnExitsHealthy = agentSummary?.openvpn_exits_healthy || 0
      const openvpnExitsTotal = agentSummary?.openvpn_exits_total || 0

      return {
        clients: openvpnClientsConnected,
        totalClients: openvpnClientsTotal,
        connected: openvpnExitsConnected,
        healthy: openvpnExitsHealthy,
        total: openvpnExitsTotal
      }
    }),
    change: null,
    changeType: 'increase',
    icon: UserGroupIcon
  },
  {
    name: tr('System Health'),
    value: computed(() => {
      // Use hybrid system health that combines Gateway + Agent data
      if (systemHealth.value?.score !== undefined) {
        return `${systemHealth.value.score}%`
      }

      // Fallback to basic Gateway metrics if hybrid unavailable
      if (currentMetrics.value?.system) {
        // Calculate health score based on CPU, Memory, and SSL status
        const cpu = currentMetrics.value.system.cpu_usage || 0
        const memory = currentMetrics.value.system.memory_usage || 0
        let healthScore = 100

        // Deduct points for high resource usage
        if (cpu > 90) healthScore -= 30
        else if (cpu > 75) healthScore -= 15
        else if (cpu > 60) healthScore -= 5

        if (memory > 95) healthScore -= 25
        else if (memory > 85) healthScore -= 10
        else if (memory > 75) healthScore -= 5

        // Deduct points for SSL certificate issues
        const sslStatus = sslHealth.value
        if (sslStatus === 'invalid' || sslStatus === 'no_certificate') {
          healthScore -= 25
        } else if (sslStatus === 'expires_soon') {
          healthScore -= 15
        } else if (sslStatus === 'expires_warning') {
          healthScore -= 5
        }

        return `${Math.max(0, healthScore)}%`
      }
      return '0%'
    }),
    progress: computed(() => {
      // Use hybrid system health progress
      if (systemHealth.value?.score !== undefined) {
        return systemHealth.value.score
      }

      // Fallback to basic Gateway metrics calculation
      if (currentMetrics.value?.system) {
        const cpu = currentMetrics.value.system.cpu_usage || 0
        const memory = currentMetrics.value.system.memory_usage || 0
        let healthScore = 100

        if (cpu > 90) healthScore -= 30
        else if (cpu > 75) healthScore -= 15
        else if (cpu > 60) healthScore -= 5

        if (memory > 95) healthScore -= 25
        else if (memory > 85) healthScore -= 10
        else if (memory > 75) healthScore -= 5

        return Math.max(0, healthScore)
      }
      return 0
    }),
    progressLabel: tr('System Status'),
    healthDetails: computed(() => {
      if (!currentMetrics.value?.system) {
        return [
          { name: tr('CPU Usage'), status: 'unknown', value: 'N/A' },
          { name: tr('Memory Usage'), status: 'unknown', value: 'N/A' },
          { name: tr('SSL Certificate'), status: 'unknown', value: 'N/A' },
          { name: tr('VPN Service'), status: 'unknown', value: 'N/A' },
          { name: tr('Metrics Flow'), status: 'unknown', value: 'N/A' }
        ]
      }

      const cpu = currentMetrics.value.system.cpu_usage || 0
      const memory = currentMetrics.value.system.memory_usage || 0

      // DEBUG: Log memory value in DashboardView Systems Health Card
      if (memory > 1000) {
        console.error('[BUG] DashboardView Systems Health Card - memory overflow:', {
          memory_value: memory,
          currentMetrics_system: currentMetrics.value?.system,
          memory_usage: currentMetrics.value?.system?.memory_usage,
          memory_total: currentMetrics.value?.system?.memory_total,
          full_metrics: currentMetrics.value
        })
      }

      const sslStatus = sslHealth.value

      const details = []

      // A running host never reports exactly 0% memory in use: both values at 0
      // means the first gateway sample has not arrived yet (missing fields are
      // coerced to 0 upstream). Show that as pending instead of a false 0.0%.
      const awaitingSample = cpu === 0 && memory === 0

      // CPU Health
      details.push({
        name: tr('CPU Usage'),
        status: awaitingSample ? 'unknown' : cpu <= 60 ? 'good' : cpu <= 75 ? 'warning' : cpu <= 90 ? 'critical' : 'error',
        value: awaitingSample ? '—' : `${cpu.toFixed(1)}%`
      })

      // Memory Health
      details.push({
        name: tr('Memory Usage'),
        status: awaitingSample ? 'unknown' : memory <= 75 ? 'good' : memory <= 85 ? 'warning' : memory <= 95 ? 'critical' : 'error',
        value: awaitingSample ? '—' : `${memory.toFixed(1)}%`
      })

      // SSL Health - show days remaining with color coding
      let sslStatusText = 'N/A'
      let sslHealthStatus = 'unknown'
      const days = sslDaysRemaining.value

      if (sslStatus === 'invalid') {
        sslStatusText = tr('Invalid')
        sslHealthStatus = 'error'
      } else if (sslStatus === 'no_certificate') {
        sslStatusText = tr('No Cert')
        sslHealthStatus = 'error'
      } else if (days !== null) {
        // Show days remaining with appropriate color
        sslStatusText = `${days}d`
        if (days < 5) {
          sslHealthStatus = 'error'      // Red: < 5 days
        } else if (days < 10) {
          sslHealthStatus = 'warning'    // Yellow: < 10 days
        } else {
          sslHealthStatus = 'good'       // Green: >= 10 days
        }
      }

      details.push({
        name: tr('SSL Certificate'),
        status: sslHealthStatus,
        value: sslStatusText
      })

      // VPN Service Health (based on active interfaces)
      const agentSummary = agentMetrics.value?.summary?.value
      const connectedAgents = currentMetrics.value.system.connected_agents || 0
      const totalInterfaces = agentSummary?.total_interfaces || 0

      let vpnStatus = 'good'
      let vpnValue = 'Active'

      if (connectedAgents === 0) {
        vpnStatus = 'critical'
        vpnValue = tr('Inactive')
      } else if (totalInterfaces === 0) {
        vpnStatus = 'warning'
        vpnValue = tr('Inactive')
      } else {
        vpnStatus = 'good'
        vpnValue = tr('Active')
      }

      details.push({
        name: tr('VPN Service'),
        status: vpnStatus,
        value: vpnValue
      })

      // Metrics Flow Health
      // FIX: Calculate seconds_since_update locally based on last_update_time
      // This prevents stale values when API requests fail or are delayed
      const vpnAggregated = agentMetrics.value?.aggregatedVpn?.value
      let metricsFlowStatus = 'unknown'
      let metricsFlowValue = 'N/A'

      if (vpnAggregated?.metrics_flow) {
        // Calculate real seconds since update based on last_update_time
        // This is more accurate than using the pre-calculated server value
        // which can become stale if API requests fail
        let secondsSince = vpnAggregated.metrics_flow.seconds_since_update

        // If we have last_update_time, calculate locally for accuracy
        if (vpnAggregated.metrics_flow.last_update_time) {
          const lastUpdateTime = new Date(vpnAggregated.metrics_flow.last_update_time)
          const now = new Date()
          secondsSince = Math.floor((now - lastUpdateTime) / 1000)
        }

        // Consider healthy if seconds_since is reasonable (under 30s)
        const isHealthy = secondsSince <= 30

        if (isHealthy && secondsSince <= 30) {
          metricsFlowStatus = 'good'
          metricsFlowValue = tr('{0}s ago', [secondsSince])
        } else if (secondsSince > 30 && secondsSince <= 120) {
          // Recently disconnected but may be recovering
          metricsFlowStatus = 'warning'
          metricsFlowValue = tr('{0}s ago', [secondsSince])
        } else {
          metricsFlowStatus = 'error'
          metricsFlowValue = tr('Disconnected')
        }
      } else if (isConnecting.value) {
        // Still loading initial data after restart
        metricsFlowStatus = 'warning'
        metricsFlowValue = 'Initializing...'
      } else if (!vpnAggregated) {
        // No data yet but not loading - waiting for first metrics
        metricsFlowStatus = 'warning'
        metricsFlowValue = tr('Waiting for data...')
      }

      details.push({
        name: tr('Metrics Flow'),
        status: metricsFlowStatus,
        value: metricsFlowValue
      })

      return details
    }),
    change: null,
    changeType: 'increase',
    icon: GlobeAltIcon
  },
  {
    name: tr('Network Stats'),
    change: null,
    changeType: 'increase',
    icon: GlobeAltIcon,
    splitData: computed(() => {
      if (currentMetrics.value?.network) {
        const formatBytes = (bytes) => {
          if (!bytes) return '0 B'
          if (bytes < 1024) return `${bytes} B`
          if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
          if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
          return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
        }
        return {
          rx: formatBytes(currentMetrics.value.network.bytes_received),
          tx: formatBytes(currentMetrics.value.network.bytes_sent)
        }
      }
      return { rx: '0 B', tx: '0 B' }
    }),
    latencyProviders: [
      { name: tr('Microsoft'), icon: 'microsoft', latency: '0ms', loading: true },
      { name: tr('Google'), icon: 'google', latency: '0ms', loading: true },
      { name: tr('Cloudflare'), icon: 'cloudflare', latency: '0ms', loading: true }
    ]
  }
])

// Latency monitoring - use same-origin for iOS CORS fix (v5.0)
const getLatencyApiUrl = () => {
  return '/api/v1/latency'
}

const updateLatencyData = async () => {
  try {
    const data = await apiRequest('/api/v1/latency')

      // New API structure: { results: [...], timestamp: ..., status: "success" }
      if (data.status === 'success' && data.results) {
        // Update latency providers in Network card (index 3)
        if (stats.value[3].latencyProviders) {
          stats.value[3].latencyProviders.forEach(provider => {
            // Map provider icon names to provider names from the API
            const providerMap = {
              'microsoft': 'microsoft',
              'google': 'google',
              'cloudflare': 'cloudflare'
            }
            const providerName = providerMap[provider.icon]
            const result = data.results.find(r => r.provider === providerName)

            if (result && result.success) {
              provider.latency = `${Math.round(result.latency_ms)}ms`
              provider.loading = false
            } else {
              provider.latency = result?.error ? tr('Timeout') : tr('Error')
              provider.loading = false
            }
          })
        }
      } else {
        // Handle no_data status or other errors
        if (stats.value[3].latencyProviders) {
          stats.value[3].latencyProviders.forEach(provider => {
            provider.latency = data.status === 'no_data' ? tr('Pending') : tr('Error')
            provider.loading = false
          })
        }
      }
  } catch (error) {
    console.error('Failed to fetch latency data:', error)
    // Set error state for all providers
    if (stats.value[3].latencyProviders) {
      stats.value[3].latencyProviders.forEach(provider => {
        provider.latency = tr('Error')
        provider.loading = false
      })
    }
  }
}

// Refresh all dashboard data
const refreshAllData = async () => {
  if (isRefreshing.value) return

  isRefreshing.value = true

  try {
    refreshCount.value++
    await Promise.allSettled([
      updateLatencyData(),
      agentMetrics.value?.refresh?.(),
      loadDashboardStats(),
      loadServersData(),
      loadHealthRankingData(),
      loadSitesLatencyHistory(),
      loadSSLHealth(),
      loadSecurityBadge()
    ])

    // Reset network measurement for fresh calculation
    if (window.previousNetworkMeasurement) {
      delete window.previousNetworkMeasurement
    }

    // Trigger a fresh metrics update
    // The useRealtimeMetrics composable will automatically refresh WebSocket data

    // Small delay to show the refresh animation
    await new Promise(resolve => setTimeout(resolve, 500))

  } catch (error) {
    console.error('Failed to refresh dashboard data:', error)
  } finally {
    isRefreshing.value = false
  }
}

// Start latency monitoring on component mount
onMounted(() => {
  // Initial fetch of latency data
  updateLatencyData()

  // Update every 30 seconds (includes sites latency chart)
  const latencyInterval = setInterval(() => {
    updateLatencyData()
    loadSitesLatencyHistory()
  }, 30000)

  // Cleanup on unmount
  onUnmounted(() => {
    clearInterval(latencyInterval)
  })
})

// Update stats and server list based on real metrics
watch(currentMetrics, (newMetrics) => {
  if (newMetrics?.system) {
    // Update system health
    const healthScore = calculateHealthScore(newMetrics.system)
    // No need to manually update stats - computed properties handle this automatically

    // Update server list with real-time data
    updateServerListFromMetrics(newMetrics)

    // Byte formatting function - define at scope accessible to all network metric calculations
    const formatBytes = (bytes) => {
      if (bytes < 1024) return `${bytes} B`
      if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
      if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
      return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
    }

    // Feed the combined network throughput trend the RealtimeMetrics panel consumes.
    // (The KPI Network card shows cumulative traffic only; live speed lives there.)
    if (newMetrics.system.network?.total_rx_bytes && newMetrics.system.network?.total_tx_bytes) {
      const currentTotalBytes = newMetrics.system.network.total_rx_bytes + newMetrics.system.network.total_tx_bytes
      const currentTime = new Date()

      if (!window.previousNetworkMeasurement) {
        window.previousNetworkMeasurement = { totalBytes: currentTotalBytes, timestamp: currentTime }
      } else {
        const byteDelta = currentTotalBytes - window.previousNetworkMeasurement.totalBytes
        const timeDelta = (currentTime - window.previousNetworkMeasurement.timestamp) / 1000 // seconds
        if (timeDelta > 0 && byteDelta >= 0) {
          const bytesPerSecond = byteDelta / timeDelta
          window.networkTrendData = { currentThroughput: bytesPerSecond, previousThroughput: window.lastThroughput }
          window.lastThroughput = bytesPerSecond
        }
        window.previousNetworkMeasurement = { totalBytes: currentTotalBytes, timestamp: currentTime }
      }
    }

    // Connected users are handled by computed properties in stats array
  }
}, { deep: true })

// Update server list with hybrid metrics (Agent + Gateway data)
const updateServerListFromMetrics = (newMetrics: any) => {
  if (recentServers.value.length === 0 || !newMetrics.system) {
    return
  }

  // Update existing server with hybrid data (Agent VPN data + Gateway system data)
  const server = recentServers.value.find(s => s.is_system_agent || s.id === 'system-agent')
  if (server) {
    server.status = 'online' // If we're getting metrics, server is online

    // Use Agent data for VPN connections (more accurate)
    // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
    const agentSummary = agentMetrics.value?.summary?.value
    const wgClients = agentSummary?.connected_users || 0
    const ovpnClients = agentSummary?.openvpn_clients_connected || 0
    const wgExits = agentSummary?.vpn_provider_peers_connected || 0
    const ovpnExits = agentSummary?.openvpn_exits_connected || 0
    server.users = wgClients + ovpnClients + wgExits + ovpnExits || performanceMetrics.value?.vpn?.connections || 0

    // Use Gateway data for system load (real-time)
    server.load = Math.round(newMetrics.system.cpu_usage || 0)
    server.lastSeen = new Date().toISOString()
  }
}

// Calculate system health score
const calculateHealthScore = (systemData: any) => {

  let score = 100

  // CPU impact
  if (systemData.cpu?.usage > 90) score -= 30
  else if (systemData.cpu?.usage > 75) score -= 15
  else if (systemData.cpu?.usage > 60) score -= 5

  // Memory impact
  if (systemData.memory?.used_percent > 95) score -= 25
  else if (systemData.memory?.used_percent > 85) score -= 10
  else if (systemData.memory?.used_percent > 75) score -= 5

  // VPN impact
  if (systemData.vpn?.active_connections === 0) score -= 10
  else if (systemData.vpn?.performance?.packet_loss_percent > 5) score -= 15
  else if (systemData.vpn?.performance?.latency_ms > 100) score -= 10

  return Math.max(0, Math.min(100, Math.round(score)))
}

// Real-time network activity from metrics
const networkActivity = ref([])


const updateNetworkActivityFallback = () => {
  if (currentMetrics.value?.system) {
    const newActivity = []
    const timestamp = showTime(new Date())

    // Add activity based on real metrics

    if (currentMetrics.value.system.vpn?.active_connections > 0) {
      newActivity.push({
        id: Date.now(),
        type: 'connection',
        message: tr('{0} active VPN connections', [currentMetrics.value.system.vpn.active_connections]),
        time: timestamp
      })
    }

    if (currentMetrics.value.system.cpu?.usage > 80) {
      newActivity.push({
        id: Date.now() + 1,
        type: 'alert',
        message: tr('High CPU usage: {0}%', [currentMetrics.value.system.cpu.usage.toFixed(1)]),
        time: timestamp
      })
    }

    if (currentMetrics.value.system.memory?.used_percent > 90) {
      newActivity.push({
        id: Date.now() + 2,
        type: 'alert',
        message: tr('High memory usage: {0}%', [currentMetrics.value.system.memory.used_percent.toFixed(1)]),
        time: timestamp
      })
    }

    networkActivity.value = newActivity.slice(0, 3) // Keep only last 3
  }
}

// VPN data is now handled by hybrid metrics (Agent DB + Gateway WebSocket)
// No need for separate fallback loading

// Load real dashboard stats
const loadDashboardStats = async () => {
  try {
    const data = await apiRequest('/api/dashboard/stats')

    // Update stats with real data from API
    if (data.totalServers !== undefined) {
      // Computed properties handle server count automatically
      // Progress computed automatically
    }
    if (data.activeUsers !== undefined) {
      // Computed properties handle user count automatically
      // Progress computed automatically
    }
    if (data.systemUptime) {
      // Parse uptime and update if needed
    }
    if (data.totalTraffic) {
      // Computed properties handle traffic data automatically
    }

  } catch (error) {
    console.warn('Failed to load dashboard stats from API, using metrics:', error)
  }
}

// Load real agent data as servers from Gateway
const recentServers = ref([])

// Health ranking data for Site Health card
const healthRankingData = ref([])
const healthRankingLoading = ref(false)

// Latency history for mini chart in Sites card
const sitesLatencyHistory = ref([])

// Per-agent latency history for individual agent lines in Sites card mini chart
const dashboardAgentLatencyData = ref<Record<string, any[]>>({})

// Transform per-agent latency data into series format for the mini chart
const dashboardAgentSeries = computed(() => {
  const entries = Object.entries(dashboardAgentLatencyData.value)
  if (entries.length <= 1) return [] // Only show per-agent lines when there are 2+ agents
  return entries
    .filter(([_, data]) => data && data.length > 0)
    .map(([agentId, data]) => ({
      name: agentId,
      data: data
    }))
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

// Real deployed sites only -- exclude the gateway's own "system agent" (privycs-system),
// which /api/agents returns for host metrics but is not a site. This keeps the Site
// Health count consistent with /sites (which lists only real agents). recentServers is
// left intact because the system-metrics path (below) still needs the system agent.
const siteServers = computed(() => {
  return recentServers.value.filter(server =>
    !server.is_system_agent && server.id !== 'privycs-system' && server.id !== 'system-agent')
})

// Healthy/Degraded server counts (sites only)
const healthyServers = computed(() => {
  return siteServers.value.filter(server => server.status === 'online').length
})

const degradedServers = computed(() => {
  return siteServers.value.filter(server => server.status !== 'online').length
})

const connectedServers = computed(() => {
  return siteServers.value.filter(server => server.status === 'online').length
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

// Load per-agent latency data for Sites card multi-agent mini chart
const loadDashboardAgentLatencyData = async () => {
  const onlineServers = recentServers.value.filter(s => s.status === 'online')
  await Promise.all(onlineServers.map(async (server) => {
    try {
      const response = await apiRequest(`/api/v1/sites/latency/summary?agent_id=${server.id}`)
      if (response?.data_points && response.data_points.length > 0) {
        dashboardAgentLatencyData.value[server.id] = response.data_points
      }
    } catch {
      // Silently skip agents with no latency data
    }
  }))
}

// Load SSL health status
const loadSSLHealth = async () => {
  try {
    const certificateStatus = await sslConfigAPI.getCertificateStatus()
    if (certificateStatus) {
      sslDaysRemaining.value = certificateStatus.daysUntilExpiry
      if (!certificateStatus.isValid) {
        sslHealth.value = 'invalid'
      } else if (certificateStatus.daysUntilExpiry <= 7) {
        sslHealth.value = 'expires_soon'
      } else if (certificateStatus.daysUntilExpiry <= 30) {
        sslHealth.value = 'expires_warning'
      } else {
        sslHealth.value = 'valid'
      }
    } else {
      sslHealth.value = 'no_certificate'
      sslDaysRemaining.value = null
    }
  } catch (error) {
    console.warn('SSL health check failed:', error)
    sslHealth.value = 'no_certificate'
    sslDaysRemaining.value = null
  }
}

const loadServersData = async () => {
  try {
    const data = await apiRequest('/api/agents')

    // Transform agent data to server format using hybrid metrics
    if (Array.isArray(data) && data.length > 0) {
      recentServers.value = data.map((agent: any) => {
        // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
        const agentSummary = agentMetrics.value?.summary?.value
        const wgClients = agentSummary?.connected_users || 0
        const ovpnClients = agentSummary?.openvpn_clients_connected || 0
        const wgExits = agentSummary?.vpn_provider_peers_connected || 0
        const ovpnExits = agentSummary?.openvpn_exits_connected || 0
        const vpnConnections = wgClients + ovpnClients + wgExits + ovpnExits

        return {
          id: agent.id,
          name: agent.id,
          location: agent.location || tr('Unknown Location'),
          status: agent.authenticated ? 'online' : 'offline',
          users: vpnConnections,
          load: Math.round(currentMetrics.value?.system?.cpu_usage || 0),
          lastSeen: agent.last_heartbeat,
          connectedAt: agent.connected_at
        }
      })
    } else {
      console.warn('No agents returned from Gateway API')
    }

  } catch (error) {
    console.warn('Failed to load agents data from API:', error)
    // Only fallback if no servers were already loaded from API
    if (recentServers.value.length === 0 && currentMetrics.value?.system) {
      // CONSOLIDATED: WG clients + OVPN clients + WG exits + OVPN exits
      const agentSummary = agentMetrics.value?.summary?.value
      const wgClients = agentSummary?.connected_users || 0
      const ovpnClients = agentSummary?.openvpn_clients_connected || 0
      const wgExits = agentSummary?.vpn_provider_peers_connected || 0
      const ovpnExits = agentSummary?.openvpn_exits_connected || 0
      const vpnConnections = wgClients + ovpnClients + wgExits + ovpnExits

      recentServers.value = [{
        id: 'system-agent',
        name: tr('System Agent'),
        location: tr('Local'),
        status: 'online',
        users: vpnConnections,
        load: Math.round(currentMetrics.value.system.cpu_usage || 0),
        lastSeen: new Date().toISOString()
      }]
    }
  }
}

// Live agent connect/disconnect updates via WebSocket
const { on: onWsMessage } = useWebSocket()
let unsubServerCount: (() => void) | null = null
const timers: ReturnType<typeof setInterval>[] = []

onMounted(() => {
  // Load real data from API Gateway (WebSocket managed globally by App.vue)
  loadDashboardStats()
  loadServersData()
  loadHealthRankingData() // Load health ranking for Site Health card
  loadSitesLatencyHistory() // Load latency summary for mini chart

  // Load SSL health status
  loadSSLHealth()

  // Load security badge count
  loadSecurityBadge()
  timers.push(setInterval(loadSecurityBadge, 60000))

  // Load per-agent latency data once servers are available
  watch(() => recentServers.value.length, (len) => {
    if (len > 0) loadDashboardAgentLatencyData()
  }, { immediate: true })

  // Refresh latency chart data every 30 seconds
  timers.push(setInterval(() => {
    loadSitesLatencyHistory()
    loadDashboardAgentLatencyData()
  }, 30000))

  // Update server list every 30 seconds with hybrid data
  timers.push(setInterval(() => {
    if (currentMetrics.value?.system) {
      updateServerListFromMetrics(currentMetrics.value)
    }
  }, 30000))

  // Initialize network activity with system data
  updateNetworkActivityFallback()
  timers.push(setInterval(updateNetworkActivityFallback, 30000))

  // Listen for agent connect/disconnect events to update site cards live
  unsubServerCount = onWsMessage('server_count_update', (data: any) => {
    const connectedIds = new Set(data.connected_ids || [])
    const agentVersions = data.agent_versions || {}
    // Update each server's status and version in-place for instant UI reactivity
    for (const server of recentServers.value) {
      server.status = connectedIds.has(server.id) ? 'online' : 'offline'
      if (agentVersions[server.id]) {
        server.version = agentVersions[server.id].version
        server.build_number = agentVersions[server.id].build_number
      }
    }
    // Refresh health ranking since connection state affects health
    loadHealthRankingData()
  })
})

onUnmounted(() => {
  timers.forEach(clearInterval)
  if (unsubServerCount) {
    unsubServerCount()
  }
})
</script>

<style scoped>
/* Custom animations and effects */
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.stat-card {
  animation: fadeIn 0.6s ease-out;
}

/* Glassmorphism effects */
.backdrop-blur-sm {
  backdrop-filter: blur(8px);
}

/* Custom gradient borders */
.border-gradient {
  background: linear-gradient(135deg, rgba(255,255,255,0.2), rgba(255,255,255,0.05));
  border: 1px solid rgba(255,255,255,0.1);
}

/* Progress bar animations */
.progress-bar {
  transition: width 0.7s cubic-bezier(0.4, 0, 0.2, 1);
}
</style>
