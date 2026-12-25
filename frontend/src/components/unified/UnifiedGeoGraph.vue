<template>
  <div class="mappanel" :class="{ 'is-dark': isDarkMode }" ref="containerRef">
    <!-- Header: mono kicker + title + legend -->
    <div class="mh">
      <div>
        <span class="k">[ GEOGRAPHIC DISTRIBUTION ]</span>
        <h2>{{ title || 'World Overview' }}</h2>
        <p v-if="subtitle" class="sub">{{ subtitle }}</p>
      </div>
      <div class="legend">
        <!-- Provider section (shown when provider map has entries) -->
        <template v-if="providerColorEntries.length > 0">
          <i v-for="entry in providerColorEntries" :key="entry.name" :style="{ color: entry.color }">
            <span class="sw"></span> {{ entry.name }}
          </i>
        </template>
      </div>
    </div>

    <div style="position:relative">
      <!-- Loading State -->
      <div v-if="loading" class="geo-state">
        <div class="geo-spin"></div>
        <p>Loading geo-location data...</p>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="geo-state">
        <svg class="geo-err" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p>{{ error }}</p>
      </div>

      <!-- Chart -->
      <div v-show="!loading && !error" ref="chartRef" class="geo-chart"></div>
      <span class="maphud bl">PROJ · GEO · ECHARTS</span>
      <!-- Health legend — bottom-centered over the map, same baseline as the hud label -->
      <div class="maphud health-legend-bc">
        <span class="hl-item" :style="{ color: statusColors.healthy }"><span class="hl-sw"></span>Healthy</span>
        <span class="hl-sep"></span>
        <span class="hl-item" :style="{ color: statusColors.unhealthy }"><span class="hl-sw"></span>Degraded</span>
        <span class="hl-sep"></span>
        <span class="hl-item" :style="{ color: statusColors.inactive }"><span class="hl-sw"></span>Offline</span>
      </div>
    </div>

    <!-- Multi-exit selection menu — rendered as a fixed overlay, positioned at
         the click coordinates so it follows the cursor regardless of page scroll. -->
    <Teleport to="body">
      <div
        v-if="exitMenu.visible"
        class="geo-exit-menu-backdrop"
        @click.self="closeExitMenu"
        @keydown="onMenuKeydown"
      >
        <div
          class="geo-exit-menu"
          :style="{ left: exitMenu.x + 'px', top: exitMenu.y + 'px' }"
          role="menu"
          aria-label="Select exit point"
        >
          <!-- Header -->
          <div class="gem-header">
            <span class="gem-title">{{ exitMenu.exits.length }} Exits at Location</span>
            <button
              type="button"
              class="gem-close"
              aria-label="Close menu"
              @click="closeExitMenu"
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
                <path d="M18 6L6 18M6 6l12 12"/>
              </svg>
            </button>
          </div>
          <!-- Exit list -->
          <div class="gem-list">
            <button
              v-for="exit in exitMenu.exits"
              :key="exit.id"
              type="button"
              class="gem-item"
              role="menuitem"
              @click="selectMenuExit(exit)"
            >
              <!-- Provider hue dot -->
              <span
                class="gem-dot"
                :style="{ background: getMenuExitHue(exit) }"
              ></span>
              <!-- Exit name -->
              <span class="gem-name">{{ exit.exit_name || exit.peer_name || exit.interface_name || 'Unknown' }}</span>
              <!-- Health indicator -->
              <span
                class="gem-health"
                :style="{ background: getMenuExitHealthColor(exit) }"
                :title="exit.is_connected ? exit.health_status : 'Offline'"
              ></span>
              <!-- Latency (if available and connected) -->
              <span v-if="exit.latency_ms && exit.is_connected" class="gem-lat">
                {{ exit.latency_ms }}ms
              </span>
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'
import * as openvpnOverlayApi from '@/services/openvpnOverlayApi'
import { useChartTheme } from '@/composables/useChartTheme'

const { themeColors, semanticColors } = useChartTheme()

const props = defineProps({
  mode: {
    type: String,
    default: 'exits',
    validator: (value) => ['exits', 'connections'].includes(value)
  },
  // When non-null, the map is driven from this list (filter-aware path).
  // Each item is a unified exit object from /api/v1/vpn/exits with fields:
  // id, protocol, exit_name, interface_name, provider_name, country_code,
  // city, endpoint (host:port), health_status, is_connected,
  // latency_ms, updated_at
  exits: {
    type: Array,
    default: null
  },
  // Legacy props — kept for backward compatibility when exits=null (self-fetch path)
  protocol: {
    type: String,
    default: 'all',
    validator: (value) => ['all', 'wireguard', 'openvpn'].includes(value)
  },
  healthStatus: {
    type: String,
    default: null,
    validator: (value) => [null, 'healthy', 'unhealthy'].includes(value)
  },
  title: { type: String, default: '' },
  subtitle: { type: String, default: '' },
  searchTerm: { type: String, default: '' }
})

const emit = defineEmits(['exit-click', 'interface-click'])

// ---------------------------------------------------------------------------
// Provider color palette
// 8 hues that deliberately avoid the semantic green (#10b981) and red (#ef4444)
// so health encoding never collides with provider fill.
// ---------------------------------------------------------------------------
const PROVIDER_PALETTE = [
  '#3b82f6', // blue
  '#a855f7', // violet
  '#f59e0b', // amber
  '#06b6d4', // cyan
  '#ec4899', // pink
  '#84cc16', // lime
  '#f97316', // orange
  '#14b8a6'  // teal
]

// Deterministic provider → hue map built from unique interface_name values
// (falls back to provider_name if interface_name is absent).
// Rebuilt whenever the exits prop changes.
const providerColorMap = computed(() => {
  const map = new Map()
  if (!props.exits) return map

  // Provider hues come from the user's theme palette (Settings -> color palette),
  // falling back to the static palette only if the theme palette is unavailable.
  const palette = (themeColors.value && themeColors.value.length) ? themeColors.value : PROVIDER_PALETTE

  const keys = [...new Set(
    props.exits.map(e => e.interface_name || e.provider_name || 'unknown')
  )].sort()

  keys.forEach((key, i) => {
    map.set(key, palette[i % palette.length])
  })
  return map
})

// Legend entries for the provider section (top legend row)
const providerColorEntries = computed(() => {
  const entries = []
  providerColorMap.value.forEach((color, name) => {
    entries.push({ name, color })
  })
  return entries
})

// Country code to coordinates mapping
const countryCoordinates = {
  US: [-95.7, 37.1], GB: [-1.5, 53.0], DE: [10.4, 51.2], FR: [2.2, 46.2],
  NL: [5.3, 52.1], CH: [8.2, 46.8], SE: [15.0, 62.0], NO: [8.5, 61.0],
  CA: [-106.3, 56.1], AU: [133.8, -25.3], JP: [138.3, 36.2], SG: [103.8, 1.4],
  HK: [114.2, 22.3], BR: [-51.9, -14.2], MX: [-102.6, 23.6], IN: [78.9, 20.6],
  KR: [127.8, 35.9], ES: [-3.7, 40.5], IT: [12.6, 41.9], PL: [19.1, 51.9],
  AT: [14.6, 47.5], BE: [4.5, 50.5], FI: [25.7, 61.9], DK: [9.5, 56.3],
  IE: [-8.2, 53.4], PT: [-8.2, 39.4], CZ: [15.5, 49.8], RO: [25.0, 46.0],
  UA: [31.2, 48.4], RU: [105.3, 61.5], ZA: [22.9, -30.6], NZ: [174.9, -40.9],
  TW: [121.0, 23.7], AE: [54.4, 23.4], IL: [34.9, 31.0], TR: [35.2, 39.0],
  HU: [19.5, 47.2], GR: [22.0, 39.1], AR: [-63.6, -38.4], CL: [-71.5, -35.7], CO: [-74.3, 4.6]
}

// Interface colors - computed from theme (matching PeersGeoGraph)
const interfaceColors = computed(() => ({
  server: themeColors.value?.[0] || '#3b82f6',
  routing: themeColors.value?.[1] || '#8b5cf6',
  overlay: semanticColors.value?.success || '#10b981',
  overlay_providers: semanticColors.value?.warning || '#f59e0b',
  overlay_clients: semanticColors.value?.success || '#10b981',
  unknown: '#6b7280'
}))

// Status colors — healthy=green, degraded=amber, inactive=red
const statusColors = computed(() => ({
  healthy: semanticColors.value?.success || '#10b981',
  degraded: semanticColors.value?.warning || '#eab308',
  unhealthy: semanticColors.value?.warning || '#eab308',
  inactive: semanticColors.value?.error || '#ef4444'
}))

// Helper: derive health border color from a single exit node
const getHealthBorderColor = (exit) => {
  if (!exit.is_connected) return statusColors.value.inactive
  if (exit.health_status === 'healthy') return statusColors.value.healthy
  if (exit.health_status === 'degraded' || exit.health_status === 'unhealthy') return statusColors.value.degraded
  return statusColors.value.healthy
}

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)
const cachedData = ref(null)

// Multi-exit selection menu state — shown when a map location holds > 1 exit
const exitMenu = ref({ visible: false, x: 0, y: 0, exits: [] })

let chart = null
let resizeObserver = null

const isDarkMode = ref(false)
const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Get exit point fill color (now = provider hue, not health color)
const getExitFill = (exit, opacity = 'DD') => {
  const key = exit.interface_name || exit.provider_name || 'unknown'
  const hue = providerColorMap.value.get(key) || PROVIDER_PALETTE[0]
  return hue + opacity
}

// ---------------------------------------------------------------------------
// PART 1: Build nodes/links from the passed exits prop (filter-aware path)
// ---------------------------------------------------------------------------
const buildFromPropExits = async (exitList) => {
  if (!exitList || exitList.length === 0) {
    return { nodes: [], links: [] }
  }

  // ------------------------------------------------------------------
  // Step A: Load agents so we can geolocate each interface HUB node by
  // the public IP of the agent that hosts the interface — NOT the first
  // exit's endpoint IP (which may be in a completely different country).
  // This mirrors the logic already used in fetchOpenVPNData() below.
  // ------------------------------------------------------------------
  const agentMap = new Map() // agent_id -> { ip, hostname }
  try {
    const agentsResponse = await apiRequest('/api/v1/admin/agents')
    const agents = agentsResponse.agents || []
    agents.forEach(agent => {
      const ip = agent.public_ipv4 || agent.public_ip || agent.agent_public_ip
      if (ip) agentMap.set(agent.agent_id, { ip, hostname: agent.agent_hostname || agent.hostname })
    })
  } catch (e) {
    console.warn('[UnifiedGeoGraph] buildFromPropExits: failed to load agents:', e)
  }

  // ------------------------------------------------------------------
  // Step B: Collect IPs for batch geolocation.
  // 1. Exit endpoint IPs (for peer node placement).
  // 2. Agent public IPs (one per unique interface_name, for hub placement).
  // All IPs go into a single batch call.
  // ------------------------------------------------------------------

  // Map: interface_name -> agent_id (from the first exit that has one)
  const ifaceAgentMap = new Map()
  // Map: interface_name -> first exit object (fallback for protocol/provider)
  const ifaceFirstExit = new Map()

  const exitsByIP = new Map()
  const allIPsToLookup = [] // exits + agent IPs combined

  exitList.forEach(exit => {
    const ifaceName = exit.interface_name || 'unknown'
    if (!ifaceFirstExit.has(ifaceName)) ifaceFirstExit.set(ifaceName, exit)
    if (exit.agent_id && !ifaceAgentMap.has(ifaceName)) {
      ifaceAgentMap.set(ifaceName, exit.agent_id)
    }

    const endpoint = exit.endpoint || ''
    const host = endpoint.split(':')[0]
    const isIP = host && /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(host)
    const isPublic = isIP && host !== '127.0.0.1' &&
      !host.startsWith('10.') && !host.startsWith('192.168.') && !host.startsWith('172.')
    if (isPublic) {
      allIPsToLookup.push(host)
      if (!exitsByIP.has(host)) exitsByIP.set(host, [])
      exitsByIP.get(host).push(exit)
    }
  })

  // Collect unique agent IPs for each interface's hosting agent
  const ifaceAgentIPMap = new Map() // interface_name -> agent public IP
  ifaceAgentMap.forEach((agentId, ifaceName) => {
    const agentInfo = agentMap.get(agentId)
    if (agentInfo?.ip) {
      ifaceAgentIPMap.set(ifaceName, agentInfo.ip)
      allIPsToLookup.push(agentInfo.ip)
    }
  })

  // ------------------------------------------------------------------
  // Step C: Single batch geolocation call for all IPs (exits + agents)
  // ------------------------------------------------------------------
  const geoByIP = new Map()
  if (allIPsToLookup.length > 0) {
    try {
      const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
        method: 'POST',
        data: { ips: [...new Set(allIPsToLookup)] }
      })
      if (geoResponse.success && geoResponse.results) {
        Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
          if (geoData.latitude && geoData.longitude) {
            geoByIP.set(ip, geoData)
          }
        })
      }
    } catch (e) {
      console.warn('[UnifiedGeoGraph] props.exits geolocation failed:', e)
    }
  }

  const nodes = []
  const links = []

  // ------------------------------------------------------------------
  // Step D: Create peer nodes from each exit (placed at exit endpoint IP)
  // ------------------------------------------------------------------
  exitList.forEach(exit => {
    const endpoint = exit.endpoint || ''
    const host = endpoint.split(':')[0]
    const isIP = host && /^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(host)
    const isPublic = isIP && host !== '127.0.0.1' &&
      !host.startsWith('10.') && !host.startsWith('192.168.') && !host.startsWith('172.')

    let coords = null
    let geoData = null

    if (isPublic && geoByIP.has(host)) {
      geoData = geoByIP.get(host)
      coords = [geoData.longitude, geoData.latitude]
    } else {
      // Fallback: country_code then provider_city hint then skip
      const cc = (exit.country_code || '').toUpperCase()
      if (cc && countryCoordinates[cc]) {
        coords = [...countryCoordinates[cc]]
        geoData = { country_code: cc, city: exit.provider_city || '' }
      }
    }

    if (!coords) return

    const nodeId = `prop-peer-${exit.id}`
    nodes.push({
      id: nodeId,
      type: 'peer',
      name: exit.exit_name || exit.peer_name || exit.interface_name || tr('Unknown'),
      protocol: exit.protocol || 'unknown',
      is_connected: exit.is_connected,
      health_status: exit.health_status,
      interface_name: exit.interface_name,
      provider_name: exit.provider_name,
      latency_ms: exit.latency_ms,
      value: coords,
      geoData,
      exit_data: exit,
      // store original exit for click passthrough
      _exit: exit
    })
  })

  // ------------------------------------------------------------------
  // Step E: Create interface hub nodes.
  // Hub coords = agent public IP geolocated position (correct server
  // location). Falls back to country_code of first exit if agent IP is
  // unavailable or ungeolocatable.
  // ------------------------------------------------------------------
  ifaceFirstExit.forEach((firstExit, ifaceName) => {
    const agentIP = ifaceAgentIPMap.get(ifaceName)
    let hubCoords = null
    let hubGeoData = null

    if (agentIP && geoByIP.has(agentIP)) {
      // Correct path: placed at the hosting agent's public IP location
      hubGeoData = geoByIP.get(agentIP)
      hubCoords = [hubGeoData.longitude, hubGeoData.latitude]
    } else {
      // Fallback: country_code of the first exit for this interface
      const cc = (firstExit.country_code || '').toUpperCase()
      if (cc && countryCoordinates[cc]) {
        hubCoords = [...countryCoordinates[cc]]
        hubGeoData = { country_code: cc, city: firstExit.provider_city || '' }
      }
    }

    if (!hubCoords) return

    const hubId = `prop-iface-${ifaceName}`
    nodes.push({
      id: hubId,
      type: 'interface',
      name: ifaceName,
      protocol: firstExit.protocol || 'unknown',
      interface_role: 'overlay_providers',
      value: hubCoords,
      geoData: hubGeoData,
      interface_name: ifaceName,
      provider_name: firstExit.provider_name
    })
    // Link all peer nodes from this interface to the hub
    nodes
      .filter(n => n.type === 'peer' && n.interface_name === ifaceName)
      .forEach(peerNode => {
        links.push({ source: hubId, target: peerNode.id })
      })
  })

  return { nodes, links }
}

// ---------------------------------------------------------------------------
// Self-fetch path (legacy, used when props.exits is null)
// ---------------------------------------------------------------------------

// Fetch WireGuard data - same approach as PeersGeoGraph
const fetchWireGuardData = async () => {
  try {
    const response = await apiRequest('/api/v1/peers/geo-graph', { method: 'GET' })
    if (!response?.nodes) return { nodes: [], links: [] }

    // Step 1: Collect ALL IPs for batch geolocation
    const ipsToLookup = []
    const nodesByIP = new Map()

    response.nodes.forEach(node => {
      if (node.ip && node.ip !== '127.0.0.1' && !node.ip.startsWith('10.') && !node.ip.startsWith('192.168.')) {
        ipsToLookup.push(node.ip)
        if (!nodesByIP.has(node.ip)) nodesByIP.set(node.ip, [])
        nodesByIP.get(node.ip).push(node)
      }
    })

    // Step 2: Batch geolocation lookup
    if (ipsToLookup.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(ipsToLookup)] }
        })
        if (geoResponse.success && geoResponse.results) {
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            const nodes = nodesByIP.get(ip)
            if (nodes && geoData.latitude && geoData.longitude) {
              nodes.forEach(node => {
                node.value = [geoData.longitude, geoData.latitude]
                node.geoData = geoData
              })
            }
          })
        }
      } catch (e) {
        console.warn('[UnifiedGeoGraph] WireGuard geolocation failed:', e)
      }
    }

    // Step 3: Filter for overlay_providers interfaces only
    const overlayInterfaceIds = new Set()
    response.nodes.forEach(node => {
      if (node.type === 'interface' && node.interface_role === 'overlay_providers') {
        overlayInterfaceIds.add(node.id)
      }
    })

    // Step 4: Get peer IDs connected to matching interfaces
    const matchingPeerIds = new Set()
    response.links?.forEach(link => {
      if (overlayInterfaceIds.has(link.source) || overlayInterfaceIds.has(link.target)) {
        matchingPeerIds.add(link.source)
        matchingPeerIds.add(link.target)
      }
    })

    // Step 5: Filter nodes
    const filteredNodes = response.nodes.filter(node => {
      if (node.type === 'interface') return overlayInterfaceIds.has(node.id)
      if (node.type === 'peer') return matchingPeerIds.has(node.id)
      return false
    }).map(node => ({
      ...node,
      protocol: 'wireguard'
    }))

    // Step 6: Filter links
    const filteredLinks = response.links?.filter(link =>
      matchingPeerIds.has(link.source) && matchingPeerIds.has(link.target)
    ) || []

    return { nodes: filteredNodes, links: filteredLinks }
  } catch (e) {
    console.error('[UnifiedGeoGraph] Failed to fetch WireGuard data:', e)
    return { nodes: [], links: [] }
  }
}

// Fetch OpenVPN data
const fetchOpenVPNData = async () => {
  try {
    const providersResponse = await openvpnOverlayApi.getProviders()
    const providers = providersResponse.providers || []

    if (providers.length === 0) return { nodes: [], links: [] }

    // Load agents for interface geolocation
    let agentMap = new Map()
    try {
      const agentsResponse = await apiRequest('/api/v1/admin/agents')
      const agents = agentsResponse.agents || []
      agents.forEach(agent => {
        const ip = agent.public_ipv4 || agent.public_ip || agent.agent_public_ip
        if (ip) agentMap.set(agent.agent_id, { ip, hostname: agent.agent_hostname || agent.hostname })
      })
    } catch (e) {
      console.warn('[UnifiedGeoGraph] Failed to load agents:', e)
    }

    const nodes = []
    const links = []

    // Collect provider IPs for batch geolocation
    const providerIPs = []
    const providersByIP = new Map()

    for (const provider of providers) {
      const agentInfo = agentMap.get(provider.agent_id)
      if (agentInfo?.ip && agentInfo.ip !== '127.0.0.1') {
        providerIPs.push(agentInfo.ip)
        if (!providersByIP.has(agentInfo.ip)) providersByIP.set(agentInfo.ip, [])
        providersByIP.get(agentInfo.ip).push({ ...provider, agent_ip: agentInfo.ip })
      }
    }

    // Batch geolocation for providers
    const providerGeoData = new Map()
    if (providerIPs.length > 0) {
      try {
        const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
          method: 'POST',
          data: { ips: [...new Set(providerIPs)] }
        })
        if (geoResponse.success && geoResponse.results) {
          Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
            if (geoData.latitude && geoData.longitude) {
              providerGeoData.set(ip, geoData)
            }
          })
        }
      } catch (e) {
        console.warn('[UnifiedGeoGraph] Provider geolocation failed:', e)
      }
    }

    // Create interface nodes for providers
    for (const provider of providers) {
      const agentInfo = agentMap.get(provider.agent_id)
      const geoData = agentInfo?.ip ? providerGeoData.get(agentInfo.ip) : null

      if (geoData) {
        nodes.push({
          id: `ovpn-interface-${provider.id}`,
          type: 'interface',
          name: provider.name,
          protocol: 'openvpn',
          interface_role: 'overlay_providers',
          value: [geoData.longitude, geoData.latitude],
          geoData: geoData,
          ip: agentInfo.ip,
          provider_id: provider.id,
          interface_name: provider.name,
          provider_name: provider.name
        })
      }
    }

    // Load exits for each provider
    for (const provider of providers) {
      try {
        const exitsResponse = await openvpnOverlayApi.getExits(provider.id)
        const exits = exitsResponse.exits || []

        const exitIPs = []
        const exitsByIP = new Map()

        exits.forEach(exit => {
          const ip = exit.server_ip || (/^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(exit.server_hostname) ? exit.server_hostname : null)
          if (ip && ip !== '127.0.0.1' && !ip.startsWith('10.') && !ip.startsWith('192.168.')) {
            exitIPs.push(ip)
            if (!exitsByIP.has(ip)) exitsByIP.set(ip, [])
            exitsByIP.get(ip).push({ ...exit, provider_id: provider.id, provider_name: provider.name, interface_name: provider.name })
          } else {
            const cc = exit.country_code?.toUpperCase()
            if (cc && countryCoordinates[cc]) {
              const coords = countryCoordinates[cc]
              nodes.push({
                id: `ovpn-peer-${exit.id}`,
                type: 'peer',
                name: exit.exit_name || exit.name || tr('Unknown'),
                protocol: 'openvpn',
                is_connected: exit.is_active !== false,
                health_status: exit.health_status || (exit.is_active ? 'healthy' : 'inactive'),
                value: [coords[0], coords[1]],
                geoData: { country_code: cc, latitude: coords[1], longitude: coords[0] },
                provider_id: provider.id,
                provider_name: provider.name,
                interface_name: provider.name,
                exit_id: exit.id,
                exit_data: exit
              })
              links.push({
                source: `ovpn-interface-${provider.id}`,
                target: `ovpn-peer-${exit.id}`
              })
            }
          }
        })

        if (exitIPs.length > 0) {
          try {
            const geoResponse = await apiRequest('/api/v1/geolocation/batch-lookup', {
              method: 'POST',
              data: { ips: [...new Set(exitIPs)] }
            })
            if (geoResponse.success && geoResponse.results) {
              Object.entries(geoResponse.results).forEach(([ip, geoData]) => {
                const exitsAtIP = exitsByIP.get(ip)
                if (exitsAtIP && geoData.latitude && geoData.longitude) {
                  exitsAtIP.forEach(exit => {
                    nodes.push({
                      id: `ovpn-peer-${exit.id}`,
                      type: 'peer',
                      name: exit.exit_name || exit.name || tr('Unknown'),
                      protocol: 'openvpn',
                      is_connected: exit.is_active !== false,
                      health_status: exit.health_status || (exit.is_active ? 'healthy' : 'inactive'),
                      value: [geoData.longitude, geoData.latitude],
                      geoData: geoData,
                      provider_id: exit.provider_id,
                      provider_name: exit.provider_name,
                      interface_name: exit.interface_name || exit.provider_name,
                      exit_id: exit.id,
                      exit_data: exit
                    })
                    links.push({
                      source: `ovpn-interface-${exit.provider_id}`,
                      target: `ovpn-peer-${exit.id}`
                    })
                  })
                }
              })
            }
          } catch (e) {
            console.warn('[UnifiedGeoGraph] Exit geolocation failed:', e)
          }
        }
      } catch (e) {
        console.warn(`[UnifiedGeoGraph] Failed to fetch exits for provider ${provider.id}:`, e)
      }
    }

    return { nodes, links }
  } catch (e) {
    console.error('[UnifiedGeoGraph] Failed to fetch OpenVPN data:', e)
    return { nodes: [], links: [] }
  }
}

// Main fetch function
const fetchData = async () => {
  try {
    loading.value = true
    error.value = null

    let allNodes, allLinks

    if (props.exits !== null) {
      // FILTER-AWARE PATH: driven from the parent's already-filtered list
      const result = await buildFromPropExits(props.exits)
      allNodes = result.nodes
      allLinks = result.links
    } else {
      // LEGACY SELF-FETCH PATH
      const results = await Promise.all([
        props.protocol !== 'openvpn' ? fetchWireGuardData() : Promise.resolve({ nodes: [], links: [] }),
        props.protocol !== 'wireguard' ? fetchOpenVPNData() : Promise.resolve({ nodes: [], links: [] })
      ])

      allNodes = [...results[0].nodes, ...results[1].nodes]
      allLinks = [...results[0].links, ...results[1].links]

      // Apply health status filter (legacy self-fetch only; prop path has no filters here)
      if (props.healthStatus) {
        const matchingPeerIds = new Set()
        allNodes.forEach(node => {
          if (node.type === 'peer') {
            if (props.healthStatus === 'healthy') {
              if (node.is_connected && (node.health_status === 'healthy' || !node.health_status)) {
                matchingPeerIds.add(node.id)
              }
            } else if (props.healthStatus === 'unhealthy') {
              if (!node.is_connected || node.health_status === 'unhealthy' || node.health_status === 'degraded') {
                matchingPeerIds.add(node.id)
              }
            }
          }
        })
        const matchingInterfaceIds = new Set()
        allLinks.forEach(link => {
          if (matchingPeerIds.has(link.source)) matchingInterfaceIds.add(link.target)
          if (matchingPeerIds.has(link.target)) matchingInterfaceIds.add(link.source)
        })
        allNodes = allNodes.filter(node => {
          if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
          if (node.type === 'peer') return matchingPeerIds.has(node.id)
          return false
        })
        allLinks = allLinks.filter(link =>
          (matchingPeerIds.has(link.source) || matchingInterfaceIds.has(link.source)) &&
          (matchingPeerIds.has(link.target) || matchingInterfaceIds.has(link.target))
        )
      }

      // Apply search filter (legacy self-fetch only)
      if (props.searchTerm && props.searchTerm.trim() !== '') {
        const searchLower = props.searchTerm.toLowerCase().trim()
        const matchingPeerIds = new Set()
        const matchingInterfaceIds = new Set()
        allNodes.forEach(node => {
          if (node.type === 'peer') {
            const name = (node.name || '').toLowerCase()
            const countryCode = (node.geoData?.country_code || '').toLowerCase()
            const providerName = (node.provider_name || '').toLowerCase()
            if (name.includes(searchLower) || countryCode.includes(searchLower) || providerName.includes(searchLower)) {
              matchingPeerIds.add(node.id)
            }
          } else if (node.type === 'interface') {
            const name = (node.name || '').toLowerCase()
            if (name.includes(searchLower)) matchingInterfaceIds.add(node.id)
          }
        })
        allLinks.forEach(link => {
          if (matchingPeerIds.has(link.source)) matchingInterfaceIds.add(link.target)
          if (matchingPeerIds.has(link.target)) matchingInterfaceIds.add(link.source)
        })
        allNodes = allNodes.filter(node => {
          if (node.type === 'interface') return matchingInterfaceIds.has(node.id)
          if (node.type === 'peer') return matchingPeerIds.has(node.id)
          return false
        })
        allLinks = allLinks.filter(link =>
          (matchingPeerIds.has(link.source) || matchingInterfaceIds.has(link.source)) &&
          (matchingPeerIds.has(link.target) || matchingInterfaceIds.has(link.target))
        )
      }
    }

    cachedData.value = { nodes: allNodes, links: allLinks }
    renderChart(allNodes, allLinks)
  } catch (e) {
    console.error('[UnifiedGeoGraph] fetchData failed:', e)
    error.value = tr('Failed to load exit points')
  } finally {
    loading.value = false
  }
}

// ---------------------------------------------------------------------------
// Render chart
// ---------------------------------------------------------------------------
const renderChart = async (nodes, links) => {
  if (!chartRef.value) return
  updateDarkMode()

  // Load world map
  if (!echarts.getMap('world')) {
    try {
      const response = await fetch('/world.json')
      const worldJson = await response.json()
      echarts.registerMap('world', worldJson)
    } catch (e) {
      console.error('[UnifiedGeoGraph] Failed to load world map:', e)
      error.value = tr('Failed to load world map')
      return
    }
  }

  if (!chart) {
    chart = echarts.init(chartRef.value)
    chart.resize()
  } else {
    chart.resize()
  }

  // Create node lookup
  const nodeById = new Map()
  nodes.forEach(node => {
    if (node.value && node.value.length >= 2) {
      nodeById.set(node.id, node)
    }
  })

  // Group by location
  const interfacesByLocation = new Map()
  const peersByLocation = new Map()
  let minLon = Infinity, maxLon = -Infinity, minLat = Infinity, maxLat = -Infinity

  nodes.forEach(node => {
    if (!node.value || node.value.length < 2) return

    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

    if (node.type === 'interface') {
      if (!interfacesByLocation.has(locationKey)) {
        interfacesByLocation.set(locationKey, { lon: node.value[0], lat: node.value[1], interfaces: [] })
      }
      interfacesByLocation.get(locationKey).interfaces.push(node)
    } else if (node.type === 'peer') {
      if (!peersByLocation.has(locationKey)) {
        peersByLocation.set(locationKey, { lon: node.value[0], lat: node.value[1], peers: [] })
      }
      peersByLocation.get(locationKey).peers.push(node)
    }
  })

  if (minLon === Infinity) { minLon = -180; maxLon = 180; minLat = -60; maxLat = 80 }

  const lonPadding = (maxLon - minLon) * 0.3 || 30
  const latPadding = (maxLat - minLat) * 0.3 || 20
  const centerLon = (minLon + maxLon) / 2
  const centerLat = (minLat + maxLat) / 2
  const maxRange = Math.max(maxLon - minLon + lonPadding * 2, (maxLat - minLat + latPadding * 2) * 2)
  const zoom = Math.max(1, Math.min(12, (360 / maxRange) * 1.5))

  // Interface scatter data (hubs — effectScatter ripple, provider hue fill)
  const interfaceData = []
  interfacesByLocation.forEach(location => {
    const interfaces = location.interfaces
    const primary = interfaces[0]
    const ifaceName = primary.interface_name || primary.name || 'unknown'
    const hue = providerColorMap.value.get(ifaceName) ||
      interfaceColors.value[primary.interface_role] ||
      interfaceColors.value.unknown

    interfaceData.push({
      name: interfaces.length > 1 ? tr('{0} Interfaces', [interfaces.length]) : primary.name,
      value: [location.lon, location.lat, interfaces.length],
      interfaces: interfaces,
      node: primary,
      itemStyle: {
        color: hue + 'DD',
        shadowBlur: 8,
        shadowColor: hue + '66'
      }
    })
  })

  // Peer (exit point) scatter data
  // Fill = provider hue; border = health color
  const peerData = []
  peersByLocation.forEach(location => {
    const peers = location.peers
    const primary = peers[0]
    const connectedPeers = peers.filter(p => p.is_connected)
    const rep = connectedPeers.length > 0 ? connectedPeers[0] : primary

    const fillColor = getExitFill(rep)
    const healthBorder = getHealthBorderColor(rep)

    peerData.push({
      name: peers.length > 1 ? tr('{0} Exit Points', [peers.length]) : primary.name,
      value: [location.lon, location.lat, peers.length],
      peers: peers,
      node: primary,
      itemStyle: {
        color: fillColor,
        borderColor: healthBorder,
        borderWidth: 4,
        shadowBlur: 6,
        shadowColor: fillColor.slice(0, 7) + '40'
      }
    })
  })

  // ---------------------------------------------------------------------------
  // Connection lines: 1px, provider hue, opacity 0.2 at rest
  // Merged list (no connected/disconnected split) — hover raises opacity
  // ---------------------------------------------------------------------------

  // Build a lookup: peerNodeId -> interface_name (for per-exit line coloring)
  const peerIfaceMap = new Map()
  nodes.forEach(n => {
    if (n.type === 'peer') {
      peerIfaceMap.set(n.id, n.interface_name || n.provider_name || 'unknown')
    }
  })

  const allLines = []
  links.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)
    if (!sourceNode || !targetNode || !sourceNode.value || !targetNode.value) return

    const peer = sourceNode.type === 'peer' ? sourceNode : targetNode
    const ifaceName = peer.interface_name || peer.provider_name || 'unknown'
    const hue = providerColorMap.value.get(ifaceName) || PROVIDER_PALETTE[0]

    allLines.push({
      coords: [
        [sourceNode.value[0], sourceNode.value[1]],
        [targetNode.value[0], targetNode.value[1]]
      ],
      lineStyle: {
        color: hue,
        width: 1,
        curveness: 0.2,
        opacity: 0.2
      },
      // Store for hover lookup
      _ifaceName: ifaceName,
      _hue: hue
    })
  })

  const option = {
    tooltip: {
      trigger: 'item',
      confine: true,
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0,
      formatter: (params) => {
        const dark = isDarkMode.value
        const bg = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const text = dark ? '#F9FAFB' : '#111827'
        const sec = dark ? '#9CA3AF' : '#6B7280'
        const cardBg = dark ? 'rgba(31, 41, 55, 0.6)' : 'rgba(249, 250, 251, 0.8)'

        // Interface tooltip
        if (params.data.interfaces && params.data.interfaces.length > 0) {
          const interfaces = params.data.interfaces
          const count = interfaces.length

          let html = `<div style="padding:12px;max-width:340px;background:${bg};border-radius:8px;box-shadow:0 10px 25px -5px rgba(0,0,0,0.3);">
            <div style="font-weight:600;font-size:14px;margin-bottom:10px;color:${text};">
              ${tr('{0} Provider Interface{1}', [count, count > 1 ? 's' : ''])}
            </div>`

          interfaces.slice(0, 5).forEach(iface => {
            const ifaceName = iface.interface_name || iface.name || 'unknown'
            const hue = providerColorMap.value.get(ifaceName) ||
              interfaceColors.value[iface.interface_role] ||
              interfaceColors.value.unknown
            html += `<div style="margin-bottom:8px;padding:8px;background:${cardBg};border-radius:6px;border-left:3px solid ${hue};">
              <div style="font-weight:600;font-size:13px;color:${text};">${iface.name}</div>
              <div style="font-size:11px;color:${sec};">${iface.protocol.toUpperCase()} - ${iface.interface_role || 'interface'}</div>
              ${iface.geoData ? `<div style="font-size:10px;color:${sec};">${iface.geoData.city || ''} ${iface.geoData.country_code || ''}</div>` : ''}
            </div>`
          })

          if (count > 5) html += `<div style="color:${sec};font-size:10px;">+${count - 5} ${tr('more')}</div>`
          html += `</div>`
          return html
        }

        // Peer (exit point) tooltip
        if (params.data.peers && params.data.peers.length > 0) {
          const peers = params.data.peers
          const count = peers.length

          let html = `<div style="padding:12px;max-width:340px;background:${bg};border-radius:8px;box-shadow:0 10px 25px -5px rgba(0,0,0,0.3);">
            <div style="font-weight:600;font-size:14px;margin-bottom:10px;color:${text};">
              ${tr('{0} Exit Point{1}', [count, count > 1 ? 's' : ''])}
            </div>`

          peers.slice(0, 5).forEach(peer => {
            const ifaceName = peer.interface_name || peer.provider_name || 'unknown'
            const providerHue = providerColorMap.value.get(ifaceName) || PROVIDER_PALETTE[0]
            const healthColor = getHealthBorderColor(peer)
            // Prefer exit_name from the original exit object, then the node name
            const displayName = (peer._exit && peer._exit.exit_name) || peer.exit_name || peer.name || tr('Unknown')

            let status = 'Healthy'
            if (!peer.is_connected) status = tr('Offline')
            else if (peer.health_status === 'unhealthy' || peer.health_status === 'degraded') status = tr('Degraded')

            html += `<div style="margin-bottom:8px;padding:8px;background:${cardBg};border-radius:6px;border-left:3px solid ${healthColor};">
              <div style="font-weight:600;font-size:13px;color:${text};display:flex;align-items:center;gap:6px;">
                <span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${providerHue};flex-shrink:0"></span>
                ${displayName}
              </div>
              <div style="font-size:11px;color:${sec};">${peer.protocol ? peer.protocol.toUpperCase() : ''} · <span style="color:${providerHue};font-weight:500">${ifaceName}</span></div>
              <div style="font-size:11px;color:${sec};">${tr('Status:')} <span style="color:${healthColor};font-weight:500;">${status}</span></div>
              ${peer.latency_ms ? `<div style="font-size:10px;color:${sec};">${tr('Latency:')} ${peer.latency_ms} ms</div>` : ''}
            </div>`
          })

          if (count > 5) html += `<div style="color:${sec};font-size:10px;">+${count - 5} ${tr('more')}</div>`
          html += `<div style="color:${sec};font-size:10px;margin-top:6px;">${tr('Click to edit')}</div></div>`
          return html
        }

        return ''
      }
    },
    backgroundColor: 'transparent',
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      scaleLimit: { min: 1, max: 15 },
      itemStyle: {
        areaColor: isDarkMode.value ? '#2b3a47' : '#c2cfcb',
        borderColor: isDarkMode.value ? 'rgba(255,255,255,.06)' : 'rgba(12,44,42,.18)',
        borderWidth: 1
      },
      emphasis: {
        itemStyle: { areaColor: isDarkMode.value ? '#33454f' : '#b3c2bd' },
        label: { show: false }
      },
      label: { show: false },
      regions: [{ name: tr('Antarctica'), itemStyle: { opacity: 0 }, emphasis: { itemStyle: { opacity: 0 } } }],
      silent: false
    },
    series: [
      // All connection lines — 1px, provider hue, 0.2 opacity at rest
      {
        name: tr('Lines'),
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: { show: false },
        lineStyle: { opacity: 0.2 },
        data: allLines
      },
      // Interface hubs — ripple effectScatter, provider hue fill
      {
        name: tr('Interfaces'),
        type: 'effectScatter',
        coordinateSystem: 'geo',
        rippleEffect: { brushType: 'stroke', scale: 4 },
        data: interfaceData,
        symbolSize: (val) => {
          const count = val[2] || 1
          return Math.min(18 + (count - 1) * 8, 50)
        },
        zlevel: 3
      },
      // Exit markers — scatter (not effectScatter) so per-item borderColor works cleanly
      // Fill = provider hue, border = health color
      {
        name: tr('Peers'),
        type: 'scatter',
        coordinateSystem: 'geo',
        data: peerData,
        symbolSize: (val, params) => {
          const peers = params.data.peers || []
          const connectedCount = peers.filter(p => p.is_connected).length
          const baseSize = connectedCount > 0 ? 14 : 8
          const additionalSize = Math.min(peers.length * 3, 26)
          return baseSize + additionalSize
        },
        emphasis: {
          itemStyle: {
            borderWidth: 5,
            shadowBlur: 12
          },
          scale: 1.3
        },
        zlevel: 4
      }
    ]
  }

  chart.setOption(option, { notMerge: true })

  setTimeout(() => {
    chart?.resize()
  }, 100)

  // ---------------------------------------------------------------------------
  // Hover: raise the hovered exit's line(s) to opacity 0.8 temporarily
  // Uses mergeOption to update just the Lines series data
  // ---------------------------------------------------------------------------
  chart.off('mouseover')
  chart.off('mouseout')

  chart.on('mouseover', (params) => {
    if (params.seriesName !== tr('Peers')) return
    const hoveredPeers = params.data?.peers || (params.data?.node ? [params.data.node] : [])
    if (hoveredPeers.length === 0) return

    const hoveredIfaceNames = new Set(
      hoveredPeers.map(p => p.interface_name || p.provider_name || 'unknown')
    )

    const updatedLines = allLines.map(line => ({
      ...line,
      lineStyle: {
        ...line.lineStyle,
        opacity: hoveredIfaceNames.has(line._ifaceName) ? 0.8 : 0.1
      }
    }))

    chart.setOption({
      series: [{ name: tr('Lines'), data: updatedLines }]
    })
  })

  chart.on('mouseout', (params) => {
    if (params.seriesName !== tr('Peers')) return

    const restoredLines = allLines.map(line => ({
      ...line,
      lineStyle: { ...line.lineStyle, opacity: 0.2 }
    }))

    chart.setOption({
      series: [{ name: tr('Lines'), data: restoredLines }]
    })
  })

  // Click handler — emit exit data for edit modal, or show selection menu for multi-exit locations
  chart.off('click')
  chart.on('click', (params) => {
    if (params.seriesName === tr('Peers')) {
      if (params.data.peers && params.data.peers.length > 0) {
        const peers = params.data.peers
        if (peers.length === 1) {
          // Single exit at this location — emit directly, keeping previous behaviour
          const exitObj = peers[0]._exit || peers[0].exit_data || peers[0]
          emit('exit-click', exitObj)
        } else {
          // Multiple exits at the same location — show selection menu
          const rawExits = peers.map(p => p._exit || p.exit_data || p)
          // Position near the click; use native event coords so the menu
          // appears under the cursor regardless of chart scroll/pan.
          const clientX = params.event?.event?.clientX ?? 0
          const clientY = params.event?.event?.clientY ?? 0
          // Offset slightly so the cursor doesn't sit over the first item
          exitMenu.value = { visible: true, x: clientX + 8, y: clientY + 8, exits: rawExits }
        }
      } else if (params.data.node) {
        const exitObj = params.data.node._exit || params.data.node.exit_data || params.data.node
        emit('exit-click', exitObj)
      }
    } else if (params.seriesName === tr('Interfaces')) {
      if (params.data.interfaces && params.data.interfaces.length > 0) {
        emit('interface-click', params.data.interfaces[0], params.data.interfaces)
      } else if (params.data.node) {
        emit('interface-click', params.data.node)
      }
    }
  })
}

// ---------------------------------------------------------------------------
// Exit selection menu helpers
// ---------------------------------------------------------------------------
const closeExitMenu = () => {
  exitMenu.value = { visible: false, x: 0, y: 0, exits: [] }
}

const selectMenuExit = (exit) => {
  closeExitMenu()
  emit('exit-click', exit)
}

// Close on Escape key
const onMenuKeydown = (e) => {
  if (e.key === 'Escape') closeExitMenu()
}

// Helper: derive provider hue for a raw exit object in the selection menu
const getMenuExitHue = (exit) => {
  const key = exit.interface_name || exit.provider_name || 'unknown'
  return providerColorMap.value.get(key) || PROVIDER_PALETTE[0]
}

// Helper: derive health indicator colour for a raw exit object
const getMenuExitHealthColor = (exit) => {
  if (!exit.is_connected) return statusColors.value.inactive
  if (exit.health_status === 'healthy') return statusColors.value.healthy
  if (exit.health_status === 'degraded' || exit.health_status === 'unhealthy') return statusColors.value.degraded
  return statusColors.value.healthy
}

// ---------------------------------------------------------------------------
// Watchers
// ---------------------------------------------------------------------------
// Primary watcher: re-render whenever the passed exits list changes
watch(() => props.exits, fetchData, { deep: true })

// Legacy watchers for self-fetch path (only trigger when exits prop is null)
watch(() => props.protocol, () => { if (props.exits === null) fetchData() })
watch(() => props.healthStatus, () => { if (props.exits === null) fetchData() })
watch(() => props.searchTerm, () => {
  if (props.exits === null && cachedData.value) fetchData()
})
watch(isDarkMode, () => {
  if (cachedData.value) {
    renderChart(cachedData.value.nodes, cachedData.value.links)
  }
})

// Lifecycle
onMounted(async () => {
  updateDarkMode()
  const observer = new MutationObserver(updateDarkMode)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })

  if (chartRef.value) {
    resizeObserver = new ResizeObserver(() => chart?.resize())
    resizeObserver.observe(chartRef.value)
  }

  await fetchData()
  window.addEventListener('resize', () => chart?.resize())
})

onUnmounted(() => {
  window.removeEventListener('resize', () => chart?.resize())
  resizeObserver?.disconnect()
  chart?.dispose()
})
</script>

<style scoped>
/* Geo distribution "map panel" — console design pack. Light surface by
   default, flips to the dark ink panel under .dark (the app theme class). */
.mappanel {
  position: relative;
  border: 1px solid var(--line);
  border-radius: 18px;
  background: #eef3f2;
  overflow: hidden;
  min-height: 70vh;
}
.mappanel.is-dark { background: #0c1418; }

.mh {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 20px;
  padding: 22px 26px;
  position: relative;
  z-index: 3;
}
.mh::after { content: ""; position: absolute; left: 0; right: 0; bottom: 0; height: 1px; background: var(--line); }
.mh .k { font-family: var(--mono); font-size: 11px; letter-spacing: .16em; text-transform: uppercase; color: var(--teal); display: block; margin-bottom: 7px; }
.mh h2 { font-size: 19px; font-weight: 700; letter-spacing: -.01em; margin: 0; color: var(--fg); }
.mh .sub { font-size: 13px; color: var(--fg-2); margin: 6px 0 0; }

.legend { display: flex; gap: 14px; align-items: center; flex-wrap: wrap; }
.legend i { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; color: var(--fg-2); font-style: normal; }
.legend i .sw { width: 11px; height: 11px; border-radius: 50%; background: currentColor; box-shadow: 0 0 8px currentColor; }
/* Thin vertical rule separating the two legend sections */
.lsep { display: inline-block; width: 1px; height: 18px; background: var(--line); margin: 0 6px; flex-shrink: 0; }

.geo-chart { width: 100%; height: 70vh; min-height: 500px; }

.maphud {
  position: absolute;
  font-family: var(--mono);
  font-size: 10px;
  letter-spacing: .1em;
  color: var(--fg-4);
  z-index: 2;
  pointer-events: none;
}
.maphud.bl { left: 18px; bottom: 14px; }
.maphud.health-legend-bc {
  left: 50%;
  bottom: 14px;
  transform: translateX(-50%);
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-family: var(--mono);
  font-size: 11px;
  letter-spacing: .06em;
  white-space: nowrap;
}
.hl-item { display: inline-flex; align-items: center; gap: 5px; }
.hl-sw { display: inline-block; width: 9px; height: 9px; border-radius: 50%; background: currentColor; box-shadow: 0 0 6px currentColor; flex-shrink: 0; }
.hl-sep { display: inline-block; width: 1px; height: 12px; background: var(--line); flex-shrink: 0; }

.geo-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  height: 70vh;
  min-height: 500px;
  text-align: center;
}
.geo-state p { font-size: 13px; color: var(--fg-3); margin: 0; }
.geo-spin { width: 44px; height: 44px; border-radius: 50%; border: 3px solid var(--line-2); border-top-color: var(--teal); animation: geospin 0.8s linear infinite; }
@keyframes geospin { to { transform: rotate(360deg); } }
.geo-err { width: 44px; height: 44px; color: var(--danger-fg); }
</style>

<!-- Non-scoped block required because the menu is Teleported to <body> -->
<style>
/* Full-screen transparent backdrop so outside-click dismisses the menu */
.geo-exit-menu-backdrop {
  position: fixed;
  inset: 0;
  z-index: 9999;
}

/* The menu card itself */
.geo-exit-menu {
  position: fixed;
  z-index: 10000;
  min-width: 220px;
  max-width: 320px;
  /* --surface is not a real token (was transparent on the teleported menu). --card is
     defined on :root, so it resolves even though this menu is teleported to <body>. */
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 8px;
  box-shadow: 0 10px 30px -5px rgba(0, 0, 0, 0.25);
  overflow: hidden;
}

/* Header row */
.gem-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px 9px;
  border-bottom: 1px solid var(--border);
}
.gem-title {
  font-size: 12px;
  font-weight: 600;
  font-family: var(--mono);
  letter-spacing: 0.05em;
  color: var(--fg-2);
  text-transform: uppercase;
}
.gem-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 4px;
  color: var(--fg-3);
  background: transparent;
  border: none;
  cursor: pointer;
  transition: background 0.12s, color 0.12s;
}
.gem-close:hover { background: var(--surface-2); color: var(--fg); }

/* Scrollable list */
.gem-list {
  max-height: 320px;
  overflow-y: auto;
  padding: 4px 0;
}

/* Individual exit row */
.gem-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 12px;
  background: transparent;
  border: none;
  cursor: pointer;
  text-align: left;
  transition: background 0.1s;
}
.gem-item:hover { background: var(--surface-secondary); }
.gem-item:focus-visible {
  outline: 2px solid var(--teal);
  outline-offset: -2px;
}

/* Provider hue dot */
.gem-dot {
  flex-shrink: 0;
  width: 9px;
  height: 9px;
  border-radius: 50%;
}

/* Exit name */
.gem-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  font-weight: 500;
  color: var(--fg);
}

/* Health status dot */
.gem-health {
  flex-shrink: 0;
  width: 7px;
  height: 7px;
  border-radius: 50%;
}

/* Latency label */
.gem-lat {
  flex-shrink: 0;
  font-size: 11px;
  font-family: var(--mono);
  color: var(--fg-3);
}
</style>
