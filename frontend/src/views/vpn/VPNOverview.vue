<template>
  <div class="min-h-screen">
    <!-- Page header (Console .phead) -->
    <div class="phead">
      <div>
        <span class="k">[ VPN MANAGEMENT ]</span>
        <h1>VPN Overview</h1>
        <p class="sub">Every protocol, every tunnel &mdash; one unified view.</p>
      </div>
      <div class="phact" style="align-items:center">
        <MassDeleteIndicator />
        <span class="pill on"><span class="pdot"></span>Live</span>
      </div>
    </div>

    <!-- KPI STRIP -->
    <div class="dx-kpis">
      <div class="dx-kpi">
        <div class="top"><span class="l">Connections</span><span class="ei"><UsersIcon /></span></div>
        <div class="big">{{ totalConnections }}</div>
        <div class="sub">Active peers + clients</div>
      </div>
      <div class="dx-kpi">
        <div class="top"><span class="l">Healthy Exit Points</span><span class="ei"><CheckCircleIcon /></span></div>
        <div class="big teal">{{ healthyExitPoints }}</div>
        <div class="bar"><i :style="{ width: healthyExitPercentage + '%' }"></i></div>
        <div class="brow"><span>{{ healthyExitPoints }}/{{ totalExitPoints }}</span><span>{{ healthyExitPercentage }}% healthy</span></div>
      </div>
      <div class="dx-kpi">
        <div class="top"><span class="l">Interfaces</span><span class="ei"><GlobeAltIcon /></span></div>
        <div class="big">{{ totalInterfaces }}</div>
        <div class="sub">WireGuard + AmneziaWG + OpenVPN + IPSec</div>
      </div>
      <div class="dx-kpi">
        <div class="top"><span class="l">Traffic</span><span class="ei"><ArrowsRightLeftIcon /></span></div>
        <div class="big">{{ totalTraffic }}</div>
        <div class="sub">Combined data transfer</div>
      </div>
    </div>

    <!-- PROTOCOL CARDS (AmneziaWG is its own protocol) -->
    <div class="vpn-protos">
      <div class="dx-proto">
        <div class="dx-proto-h">
          <div class="dx-proto-mk" style="background:rgba(136,23,26,.14)"><ProtocolLogo protocol="wireguard" /></div>
          <div class="dx-proto-id"><b>WireGuard</b><div class="d">Modern kernel-based VPN</div></div>
        </div>
        <div class="dx-proto-b">
          <div class="dx-pcell"><div class="v">{{ wireguardStats.interfaces }}</div><div class="l">Interfaces</div></div>
          <div class="dx-pcell"><div class="v">{{ wireguardStats.peers }}</div><div class="l">Peers</div></div>
        </div>
        <div class="dx-proto-f"><a class="dx-proto-btn" @click="router.push('/vpn/wireguard/interfaces')">Manage WireGuard</a></div>
      </div>

      <div class="dx-proto">
        <div class="dx-proto-h">
          <div class="dx-proto-mk" style="background:rgba(99,102,241,.14)"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="11.4" fill="#6366F1" /><text x="12" y="16.7" text-anchor="middle" font-size="13.5" font-weight="700" fill="#fff" font-family="Inter,sans-serif">A</text></svg></div>
          <div class="dx-proto-id"><b>AmneziaWG</b><div class="d">Obfuscated WireGuard</div></div>
        </div>
        <div class="dx-proto-b">
          <div class="dx-pcell"><div class="v">{{ amneziawgStats.interfaces }}</div><div class="l">Interfaces</div></div>
          <div class="dx-pcell"><div class="v">{{ amneziawgStats.peers }}</div><div class="l">Peers</div></div>
        </div>
        <div class="dx-proto-f"><a class="dx-proto-btn" @click="router.push('/vpn/wireguard/interfaces')">Manage AmneziaWG</a></div>
      </div>

      <div class="dx-proto">
        <div class="dx-proto-h">
          <div class="dx-proto-mk" style="background:rgba(234,126,32,.14)"><ProtocolLogo protocol="openvpn" /></div>
          <div class="dx-proto-id"><b>OpenVPN</b><div class="d">Enterprise SSL/TLS VPN</div></div>
        </div>
        <div class="dx-proto-b">
          <div class="dx-pcell"><div class="v">{{ openvpnStats.interfaces }}</div><div class="l">Interfaces</div></div>
          <div class="dx-pcell"><div class="v">{{ openvpnStats.clients }}</div><div class="l">Clients</div></div>
        </div>
        <div class="dx-proto-f"><a class="dx-proto-btn" @click="router.push('/vpn/openvpn/interfaces')">Manage OpenVPN</a></div>
      </div>

      <div class="dx-proto">
        <div class="dx-proto-h">
          <div class="dx-proto-mk" style="background:rgba(37,99,235,.14)"><ProtocolLogo protocol="ipsec" /></div>
          <div class="dx-proto-id"><b>IPSec/IKEv2</b><div class="d">strongSwan VPN</div></div>
        </div>
        <div class="dx-proto-b">
          <div class="dx-pcell"><div class="v">{{ ipsecStats.interfaces }}</div><div class="l">Interfaces</div></div>
          <div class="dx-pcell"><div class="v">{{ ipsecStats.connections }}</div><div class="l">Connections</div></div>
        </div>
        <div class="dx-proto-f"><a class="dx-proto-btn" @click="router.push('/vpn/ipsec/interfaces')">Manage IPSec</a></div>
      </div>
    </div>

    <!-- PROTOCOL MIX + QUICK LINKS -->
    <div class="vpn-2 b">
      <div class="panel">
        <div class="ph"><h3>Protocol Mix</h3><span class="more">{{ protocolMixTotal }} clients</span></div>
        <div class="pb">
          <div class="dx-donut">
            <div class="dx-ring">
              <svg class="dx-ring-svg" viewBox="0 0 140 140">
                <circle cx="70" cy="70" r="52" fill="none" stroke="var(--line-2)" stroke-width="16" />
                <circle
                  v-for="s in donutSegments"
                  :key="s.key"
                  cx="70" cy="70" r="52" fill="none"
                  :stroke="s.color"
                  :stroke-dasharray="s.dash"
                  :stroke-dashoffset="s.offset"
                  :style="{ strokeWidth: hoverKey === s.protoKey ? 20 : 16, opacity: hoverKey && hoverKey !== s.protoKey ? (s.shaded ? 0.12 : 0.3) : (s.shaded ? 0.32 : 1), transition: 'stroke-width .18s ease, opacity .18s ease', cursor: 'pointer' }"
                  @mouseenter="hoverKey = s.protoKey"
                  @mouseleave="hoverKey = null"
                />
              </svg>
              <div class="c">
                <b>{{ hoverSeg ? hoverSeg.value : protocolMixTotal }}</b>
                <span>{{ hoverSeg ? hoverSeg.name : 'clients' }}</span>
              </div>
            </div>
            <div class="dx-dleg">
              <div
                v-for="s in protocolMix"
                :key="s.key"
                class="dx-dl"
                :style="{ opacity: hoverKey && hoverKey !== s.key ? 0.4 : 1, transition: 'opacity .18s ease', cursor: 'pointer' }"
                @mouseenter="hoverKey = s.key"
                @mouseleave="hoverKey = null"
              >
                <span :style="{ width: '12px', height: '12px', borderRadius: '50%', flex: 'none', display: 'inline-block', background: s.color }"></span>
                <span class="nm">{{ s.name }}</span>
                <span class="cd"><i class="on">{{ s.connected }}</i> / {{ s.value }}</span>
                <span class="pct">{{ Math.round((s.value / (protocolMixTotal || 1)) * 100) }}%</span>
              </div>
              <div v-if="!protocolMix.length" class="sub" style="color:var(--fg-4)">No active clients</div>
              <div v-else class="dx-dhint"><span class="sw on"></span>connected<span class="sw off"></span>disconnected</div>
            </div>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="ph"><h3>Manage</h3><span class="more">go to &rarr;</span></div>
        <div class="pb">
          <div class="qa-grid" style="grid-template-columns:1fr 1fr;margin-bottom:0">
            <a class="qa" @click="router.push('/vpn/unified/interfaces')"><span class="ic"><GlobeAltIcon /></span><div><div class="t">All Interfaces</div><div class="d">Unified view</div></div></a>
            <a class="qa" @click="router.push('/vpn/unified/connections')"><span class="ic"><UsersIcon /></span><div><div class="t">All Connections</div><div class="d">Peers + Clients</div></div></a>
            <a class="qa" @click="router.push('/vpn/unified/exits')"><span class="ic"><ArrowsRightLeftIcon /></span><div><div class="t">Exit Points</div><div class="d">VPN exits</div></div></a>
            <a class="qa" @click="router.push('/vpn/active-shields')"><span class="ic"><ShieldCheckIcon /></span><div><div class="t">Active Shields</div><div class="d">Shielded clients</div></div></a>
          </div>
        </div>
      </div>
    </div>

    <!-- MOST ACTIVE CLIENTS + INTERFACES (real data, top by traffic) -->
    <div class="vpn-2">
      <div class="panel">
        <div class="ph"><h3>Most Active Clients</h3><span class="more">Today</span></div>
        <div class="pb">
          <div v-if="!mostActiveClients.length" class="sub" style="color:var(--fg-4);padding:10px 0">No client traffic today</div>
          <div v-for="c in mostActiveClients" :key="'c-' + c.name" class="dx-act">
            <span class="dx-pico">
              <svg v-if="c.proto === 'amneziawg'" viewBox="0 0 24 24"><circle cx="12" cy="12" r="11.4" fill="#6366F1" /><text x="12" y="16.7" text-anchor="middle" font-size="13.5" font-weight="700" fill="#fff" font-family="Inter,sans-serif">A</text></svg>
              <ProtocolLogo v-else :protocol="c.proto" size="md" />
            </span>
            <span class="nm">{{ c.name }}</span>
            <span class="tr">
              <span class="dn">&darr; {{ formatBytes(c.rx) }}</span>
              <span class="up">&uarr; {{ formatBytes(c.tx) }}</span>
            </span>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="ph"><h3>Most Active Interfaces</h3><span class="more">Today</span></div>
        <div class="pb">
          <div v-if="!mostActiveInterfaces.length" class="sub" style="color:var(--fg-4);padding:10px 0">No interface traffic today</div>
          <div v-for="i in mostActiveInterfaces" :key="'i-' + i.name" class="dx-act">
            <span class="dx-pico">
              <svg v-if="i.proto === 'amneziawg'" viewBox="0 0 24 24"><circle cx="12" cy="12" r="11.4" fill="#6366F1" /><text x="12" y="16.7" text-anchor="middle" font-size="13.5" font-weight="700" fill="#fff" font-family="Inter,sans-serif">A</text></svg>
              <ProtocolLogo v-else :protocol="i.proto" size="md" />
            </span>
            <span class="nm">{{ i.name }}</span>
            <span class="ct">{{ i.clients }} {{ i.clients === 1 ? 'client' : 'clients' }}</span>
            <span class="tr">
              <span class="dn">&darr; {{ formatBytes(i.rx) }}</span>
              <span class="up">&uarr; {{ formatBytes(i.tx) }}</span>
            </span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { GlobeAltIcon, UsersIcon, ShieldCheckIcon, CheckCircleIcon, ArrowsRightLeftIcon } from '@heroicons/vue/24/outline'
import { getInterfaceStats, listInterfaces, listConnections, getTopTalkers } from '@/services/unifiedVpnApi'
import { getIPSecInterfaces, getIPSecConnections } from '@/services/ipsecApi'
import { useHybridMetrics } from '@/composables/useHybridMetrics'
import { VPNProtocolBadge } from '@/components/vpn'
import MassDeleteIndicator from '@/components/ui/MassDeleteIndicator.vue'
import ProtocolLogo from '@/components/ui/ProtocolLogo.vue'
import { useRouter } from 'vue-router'

const router = useRouter()

// Use the same data source as Dashboard - includes network metrics for traffic
const { agentMetrics, metrics: currentMetrics } = useHybridMetrics()

// Loading state
const loading = ref(true)

// WireGuard stats
const wireguardStats = ref({
  interfaces: 0,
  peers: 0
})

// OpenVPN stats
const openvpnStats = ref({
  interfaces: 0,
  clients: 0
})

// IPSec stats
const ipsecStats = ref({
  interfaces: 0,
  connections: 0
})

// AmneziaWG stats (WireGuard interfaces with obfuscation_enabled = true).
// AmneziaWG is not a separate DB protocol -- it is obfuscated WireGuard -- but
// it is surfaced as its own protocol here (cards + Protocol Mix) per design.
const amneziawgStats = ref({
  interfaces: 0,
  peers: 0
})

// Live connections + interfaces -- power Protocol Mix, Most Active Clients,
// and Most Active Interfaces (all from real data, no mocks).
const connectionsList = ref([])
const interfacesList = ref([])

// interface_name -> interface (for obfuscation + role lookups).
const interfaceMap = computed(() => {
  const m = {}
  for (const i of interfacesList.value) m[i.interface_name] = i
  return m
})
// Display protocol for a connection: obfuscated WireGuard -> AmneziaWG.
// The connection carries obfuscation_enabled directly; fall back to the
// interface map for safety.
const connObfuscated = (c) => c.obfuscation_enabled ?? interfaceMap.value[c.interface_name]?.obfuscation_enabled
const connProto = (c) => (c.protocol === 'wireguard' && connObfuscated(c) ? 'amneziawg' : c.protocol)
// Is this connection on an exit/overlay-provider interface (not a client)?
const isExitConn = (c) => {
  const role = c.interface_role || interfaceMap.value[c.interface_name]?.interface_role
  return role === 'overlay_providers' || role === 'overlay'
}
// All clients (connected + disconnected), exit points subtracted. Powers the donut.
const donutConnections = computed(() => connectionsList.value.filter(c => !isExitConn(c)))

// Per-protocol connected/disconnected client split (exits excluded).
const PROTO_META = [
  { key: 'wireguard', name: 'WireGuard', color: 'rgb(var(--color-proto-wireguard))' },
  { key: 'amneziawg', name: 'AmneziaWG', color: 'rgb(var(--color-proto-amneziawg))' },
  { key: 'openvpn', name: 'OpenVPN', color: 'rgb(var(--color-proto-openvpn))' },
  { key: 'ipsec', name: 'IPSec', color: 'rgb(var(--color-proto-ipsec))' }
]
const protocolBreakdown = computed(() => {
  const b = { wireguard: { c: 0, d: 0 }, amneziawg: { c: 0, d: 0 }, openvpn: { c: 0, d: 0 }, ipsec: { c: 0, d: 0 } }
  for (const conn of donutConnections.value) {
    const p = connProto(conn)
    if (!b[p]) continue
    if (conn.is_connected) b[p].c++; else b[p].d++
  }
  return b
})

// Most active today -- sourced from the unified top-talkers endpoint, which
// ranks clients/interfaces by bytes transferred since local midnight across
// WireGuard, AmneziaWG, OpenVPN and IPSec (not the cumulative lifetime counters).
const topClients = ref([])
const topInterfaces = ref([])
const mostActiveClients = computed(() =>
  topClients.value.map(c => ({ name: c.name || 'unknown', proto: c.protocol, rx: c.rx_bytes || 0, tx: c.tx_bytes || 0 }))
)
const mostActiveInterfaces = computed(() =>
  topInterfaces.value.map(i => ({ name: i.interface, proto: i.protocol, rx: i.rx_bytes || 0, tx: i.tx_bytes || 0, clients: i.clients || 0 }))
)

// Get agentSummary from agentMetrics (same as Dashboard)
const agentSummary = computed(() => agentMetrics.value?.summary?.value)

// Healthy Exit Points - uses same data as Dashboard VPN Status card
const healthyExitPoints = computed(() => {
  const wgHealthy = agentSummary.value?.vpn_provider_peers_healthy || 0
  const ovpnHealthy = agentSummary.value?.openvpn_exits_healthy || 0
  return wgHealthy + ovpnHealthy
})

const totalExitPoints = computed(() => {
  const wgTotal = agentSummary.value?.vpn_provider_peers_total || 0
  const ovpnTotal = agentSummary.value?.openvpn_exits_total || 0
  return wgTotal + ovpnTotal
})

const healthyExitPercentage = computed(() => {
  if (totalExitPoints.value === 0) return 0
  return Math.round((healthyExitPoints.value / totalExitPoints.value) * 100)
})

// Total connections
const totalConnections = computed(() => wireguardStats.value.peers + amneziawgStats.value.peers + openvpnStats.value.clients + ipsecStats.value.connections)
const totalInterfaces = computed(() => wireguardStats.value.interfaces + amneziawgStats.value.interfaces + openvpnStats.value.interfaces + ipsecStats.value.interfaces)

// Protocol Mix donut legend -- per protocol, total clients with connected/
// disconnected split (exit points excluded), AmneziaWG separate from WireGuard.
const protocolMix = computed(() => PROTO_META
  .map(m => {
    const b = protocolBreakdown.value[m.key]
    return { ...m, value: b.c + b.d, connected: b.c, disconnected: b.d }
  })
  .filter(i => i.value > 0))
const protocolMixTotal = computed(() => protocolMix.value.reduce((s, i) => s + i.value, 0))

// Donut hover: which protocol is highlighted (center label follows it).
const hoverKey = ref(null)
const hoverSeg = computed(() => protocolMix.value.find(s => s.key === hoverKey.value) || null)

// Donut arcs -- two arcs per protocol: connected (solid) + disconnected (shaded).
// Both arcs carry the protocol key so hover highlights the whole protocol.
const donutSegments = computed(() => {
  const C = 2 * Math.PI * 52
  const total = protocolMixTotal.value || 1
  let acc = 0
  const segs = []
  const arc = (protoKey, color, count, shaded) => {
    if (count <= 0) return
    const len = (count / total) * C
    segs.push({
      key: `${protoKey}-${shaded ? 'd' : 'c'}`,
      protoKey, color, shaded,
      dash: `${len.toFixed(2)} ${(C - len).toFixed(2)}`,
      offset: (-acc).toFixed(2)
    })
    acc += len
  }
  for (const m of protocolMix.value) {
    arc(m.key, m.color, m.connected, false)   // connected -> solid
    arc(m.key, m.color, m.disconnected, true)  // disconnected -> shaded
  }
  return segs
})

// Format bytes helper (same as Dashboard)
const formatBytes = (bytes) => {
  if (!bytes || bytes === 0) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(1)} GB`
}

// Total traffic - uses same data source as Dashboard Network Stats card
const totalTraffic = computed(() => {
  // Use currentMetrics.network (same as Dashboard)
  if (currentMetrics.value?.network) {
    const rx = currentMetrics.value.network.bytes_received || 0
    const tx = currentMetrics.value.network.bytes_sent || 0
    return formatBytes(rx + tx)
  }
  // Fallback to system.network (also same as Dashboard)
  if (currentMetrics.value?.system?.network) {
    const rx = currentMetrics.value.system.network.total_rx_bytes || 0
    const tx = currentMetrics.value.system.network.total_tx_bytes || 0
    return formatBytes(rx + tx)
  }
  return '0 B'
})

// Load stats
const loadStats = async () => {
  loading.value = true
  try {
    const stats = await getInterfaceStats()
    if (stats) {
      wireguardStats.value.interfaces = stats.wireguard_count || 0
      openvpnStats.value.interfaces = stats.openvpn_count || 0
    }
  } catch (error) {
    console.warn('Stats endpoint not available:', error)
  }

  try {
    const interfacesResponse = await listInterfaces({ page_size: 100 })
    const interfaces = interfacesResponse?.interfaces || []
    interfacesList.value = interfaces

    let wgPeers = 0, wgIfaces = 0
    let awgPeers = 0, awgIfaces = 0
    let ovpnClients = 0, ovpnIfaces = 0

    interfaces.forEach(iface => {
      if (iface.protocol === 'wireguard') {
        // Obfuscated WireGuard == AmneziaWG -> count it as its own protocol.
        if (iface.obfuscation_enabled) {
          awgIfaces++; awgPeers += iface.connection_count || 0
        } else {
          wgIfaces++; wgPeers += iface.connection_count || 0
        }
      } else if (iface.protocol === 'openvpn') {
        ovpnIfaces++; ovpnClients += iface.connection_count || 0
      }
    })

    wireguardStats.value.interfaces = wgIfaces
    wireguardStats.value.peers = wgPeers
    amneziawgStats.value.interfaces = awgIfaces
    amneziawgStats.value.peers = awgPeers
    openvpnStats.value.interfaces = ovpnIfaces
    openvpnStats.value.clients = ovpnClients
  } catch (error) {
    console.error('Failed to load VPN interfaces:', error)
  }

  // Load IPSec stats
  try {
    const ipsecInterfacesResponse = await getIPSecInterfaces()
    ipsecStats.value.interfaces = ipsecInterfacesResponse?.interfaces?.length || 0
  } catch (error) {
    console.warn('Failed to load IPSec interfaces:', error)
  }

  try {
    const ipsecConnectionsResponse = await getIPSecConnections()
    ipsecStats.value.connections = ipsecConnectionsResponse?.connections?.length || 0
  } catch (error) {
    console.warn('Failed to load IPSec connections:', error)
  }

  // Live connections across all protocols -- power Protocol Mix (clients only)
  // and the Most Active panels. Real data, no mocks.
  try {
    const connResp = await listConnections({ page_size: 1000 })
    connectionsList.value = connResp?.connections || []
  } catch (error) {
    console.warn('Failed to load VPN connections:', error)
  }

  // Today's most active clients + interfaces (all protocols, since midnight).
  try {
    const tt = await getTopTalkers(6)
    topClients.value = tt?.clients || []
    topInterfaces.value = tt?.interfaces || []
  } catch (error) {
    console.warn('Failed to load top talkers:', error)
  }

  loading.value = false
}

onMounted(() => {
  loadStats()
})
</script>
