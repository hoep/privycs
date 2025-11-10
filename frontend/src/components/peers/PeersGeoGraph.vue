<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm border border-gray-200 dark:border-gray-700 p-6" ref="containerRef">
    <!-- Loading State -->
    <div v-if="loading" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-blue-600"></div>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">Loading geo-location data...</p>
      </div>
    </div>

    <!-- Error State -->
    <div v-else-if="error" class="flex items-center justify-center" style="height: 70vh; min-height: 500px;">
      <div class="text-center">
        <svg class="mx-auto h-12 w-12 text-red-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
        </svg>
        <p class="mt-4 text-sm text-gray-600 dark:text-gray-400">{{ error }}</p>
      </div>
    </div>

    <!-- Chart -->
    <div v-show="!loading && !error" ref="chartRef" class="w-full" style="height: 70vh; min-height: 500px;"></div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { apiRequest } from '@/config/api'

const containerRef = ref(null)
const chartRef = ref(null)
const loading = ref(true)
const error = ref(null)

let chart = null
let resizeObserver = null

// Dark mode detection
const isDarkMode = ref(false)

// Check dark mode
const updateDarkMode = () => {
  isDarkMode.value = document.documentElement.classList.contains('dark')
}

// Interface type colors
const interfaceColors = {
  server: '#3b82f6',    // blue-500
  routing: '#8b5cf6',   // purple-500
  overlay: '#10b981',   // green-500
  unknown: '#6b7280'    // gray-500
}

const fetchGeoData = async () => {
  try {
    loading.value = true
    error.value = null

    const response = await apiRequest('/api/v1/peers/geo-graph', {
      method: 'GET'
    })

    if (!response || !response.nodes) {
      throw new Error('Invalid response format')
    }

    console.log('[PeersGeoGraph] API Response:', {
      totalNodes: response.nodes.length,
      agents: response.nodes.filter(n => n.type === 'agent').length,
      interfaces: response.nodes.filter(n => n.type === 'interface').length,
      peers: response.nodes.filter(n => n.type === 'peer').length,
      peerEndpoints: response.nodes.filter(n => n.type === 'peer').map(n => ({
        id: n.id,
        name: n.name,
        endpoint: n.endpoint,
        hasEndpoint: !!n.endpoint
      })),
      interfaceDetails: response.nodes.filter(n => n.type === 'interface').map(n => ({
        id: n.id,
        name: n.name,
        ip: n.ip,
        type: n.interface_type,
        role: n.interface_role
      }))
    })

    await enrichNodesWithGeolocation(response)
    console.log('[PeersGeoGraph] After geolocation:', {
      nodesWithGeo: response.nodes.filter(n => n.value && n.value.length >= 2).length,
      interfacesWithGeo: response.nodes.filter(n => n.type === 'interface' && n.value && n.value.length >= 2).length
    })
    renderChart(response)
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to fetch geo data:', err)
    error.value = 'Failed to load geo-location data'
  } finally {
    loading.value = false
  }
}

const enrichNodesWithGeolocation = async (graphData) => {
  // Collect all IPs that need geolocation
  const ipsToLookup = []
  const nodesByIP = new Map()

  graphData.nodes.forEach(node => {
    if (node.ip && node.ip !== '127.0.0.1') {
      ipsToLookup.push(node.ip)
      if (!nodesByIP.has(node.ip)) {
        nodesByIP.set(node.ip, [])
      }
      nodesByIP.get(node.ip).push(node)
    }
  })

  if (ipsToLookup.length === 0) return

  // Batch lookup geolocation data
  try {
    const response = await apiRequest('/api/v1/geolocation/batch-lookup', {
      method: 'POST',
      body: JSON.stringify({ ips: ipsToLookup })
    })

    if (response.success && response.results) {
      // Assign geo coordinates to nodes
      Object.entries(response.results).forEach(([ip, geoData]) => {
        const nodes = nodesByIP.get(ip)
        if (nodes) {
          nodes.forEach(node => {
            node.value = [geoData.longitude, geoData.latitude]
            node.geoData = geoData
          })
        }
      })
    }
  } catch (err) {
    console.warn('[PeersGeoGraph] Geolocation lookup failed:', err)
  }

  // Note: Nodes without geolocation (no IP/not connected) will be filtered out during rendering
}

const renderChart = (graphData) => {
  if (!chartRef.value) return

  // Initialize chart if not exists
  if (!chart) {
    chart = echarts.init(chartRef.value)
  }

  // Prepare scatter data grouped by type
  const interfaceData = []
  const peerData = []
  const connectionLines = []

  // Track bounding box for intelligent zoom
  let minLon = Infinity, maxLon = -Infinity
  let minLat = Infinity, maxLat = -Infinity

  // Create node lookup by ID
  const nodeById = new Map()
  graphData.nodes.forEach(node => {
    if (node.value && node.value.length >= 2) {
      nodeById.set(node.id, node)
    }
  })

  // Group peers and interfaces by location (rounded to avoid floating point differences)
  const peersByLocation = new Map()
  const interfacesByLocation = new Map()

  graphData.nodes.forEach(node => {
    // Skip nodes without geolocation
    if (!node.value || node.value.length < 2) return

    // Update bounding box
    minLon = Math.min(minLon, node.value[0])
    maxLon = Math.max(maxLon, node.value[0])
    minLat = Math.min(minLat, node.value[1])
    maxLat = Math.max(maxLat, node.value[1])

    // Skip agents - only show interfaces and peers
    if (node.type === 'interface') {
      // Group interfaces by location (round to 6 decimals to handle small differences)
      const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

      if (!interfacesByLocation.has(locationKey)) {
        interfacesByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          interfaces: []
        })
      }
      interfacesByLocation.get(locationKey).interfaces.push(node)
    } else if (node.type === 'peer') {
      // Group peers by location (round to 6 decimals to handle small differences)
      const locationKey = `${node.value[0].toFixed(6)},${node.value[1].toFixed(6)}`

      if (!peersByLocation.has(locationKey)) {
        peersByLocation.set(locationKey, {
          longitude: node.value[0],
          latitude: node.value[1],
          peers: []
        })
      }
      peersByLocation.get(locationKey).peers.push(node)
    }
  })

  // Create interface data points with grouped interfaces
  interfacesByLocation.forEach((location) => {
    const interfaces = location.interfaces
    const interfaceCount = interfaces.length

    // Primary interface (for display name)
    const primaryInterface = interfaces[0]

    const point = {
      name: interfaceCount > 1 ? `${interfaceCount} Interfaces` : primaryInterface.name,
      value: [location.longitude, location.latitude, interfaceCount],
      interfaces: interfaces, // Store all interfaces for this location
      node: primaryInterface // For backward compatibility
    }
    interfaceData.push(point)
  })

  // Create peer data points with grouped peers
  peersByLocation.forEach((location) => {
    const peers = location.peers
    const peerCount = peers.length

    // Primary peer (for display name)
    const primaryPeer = peers[0]

    // Debug: check endpoint values
    console.log('[PeersGeoGraph] Grouped location:', {
      peerCount,
      peers: peers.map(p => ({ name: p.name, endpoint: p.endpoint, hasEndpoint: !!p.endpoint }))
    })

    const point = {
      name: peerCount > 1 ? `${peerCount} Peers` : primaryPeer.name,
      value: [location.longitude, location.latitude, peerCount],
      peers: peers, // Store all peers for this location
      node: primaryPeer // For backward compatibility
    }
    peerData.push(point)
  })

  // Build connection lines from interfaces to peers
  graphData.links.forEach(link => {
    const sourceNode = nodeById.get(link.source)
    const targetNode = nodeById.get(link.target)

    if (sourceNode && targetNode && sourceNode.value && targetNode.value) {
      // Draw lines from interface to peer
      if (sourceNode.type === 'interface' && targetNode.type === 'peer') {
        // Get interface color for the line
        const role = sourceNode.interface_role || sourceNode.interface_type || 'unknown'
        const baseColor = interfaceColors[role] || interfaceColors.unknown

        connectionLines.push({
          coords: [
            [sourceNode.value[0], sourceNode.value[1]],
            [targetNode.value[0], targetNode.value[1]]
          ],
          lineStyle: {
            color: targetNode.is_connected ? baseColor + '80' : 'rgba(156, 163, 175, 0.3)',
            width: targetNode.is_connected ? 5 : 2.5,
            curveness: 0.2
          }
        })
      }
    }
  })

  // Calculate intelligent zoom and center
  const centerLon = (minLon + maxLon) / 2
  const centerLat = (minLat + maxLat) / 2
  const lonRange = maxLon - minLon
  const latRange = maxLat - minLat

  // Calculate zoom level (higher zoom for smaller area)
  // Add 20% padding around data points
  const padding = 1.2
  const effectiveRange = Math.max(lonRange, latRange) * padding
  const baseZoom = effectiveRange > 0 ? 180 / effectiveRange : 5
  const zoom = Math.min(Math.max(baseZoom, 2), 20) // Clamp between 2 and 20

  const option = {
    title: {
      text: 'VPN Peers Global Network',
      subtext: 'Geographic distribution of agents, interfaces, and peers',
      left: 'center',
      top: 20,
      textStyle: {
        color: isDarkMode.value ? '#F9FAFB' : '#111827',
        fontSize: 20,
        fontWeight: 'bold'
      },
      subtextStyle: {
        color: isDarkMode.value ? '#9CA3AF' : '#6B7280',
        fontSize: 12
      }
    },
    tooltip: {
      trigger: 'item',
      confine: true,
      formatter: (params) => {
        // Check dark mode dynamically at render time
        const dark = document.documentElement.classList.contains('dark')
        const bgColor = dark ? 'rgba(17, 24, 39, 0.98)' : 'rgba(255, 255, 255, 0.98)'
        const borderColor = dark ? 'rgba(75, 85, 99, 0.8)' : 'rgba(229, 231, 235, 0.8)'
        const textColor = dark ? '#F9FAFB' : '#111827'
        const secondaryText = dark ? '#9CA3AF' : '#6B7280'
        const dividerColor = dark ? 'rgba(75, 85, 99, 0.5)' : 'rgba(229, 231, 235, 0.8)'
        const cardBg = dark ? 'rgba(31, 41, 55, 0.6)' : 'rgba(249, 250, 251, 0.8)'

        // Check if this is a grouped interface location
        if (params.data.interfaces && params.data.interfaces.length > 0) {
          const interfaces = params.data.interfaces
          const firstInterface = interfaces[0]
          const interfaceCount = interfaces.length

          // SVG Icons
          const mapPinIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
          const globeIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
          const buildingIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
          const cogIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor}; display: flex; align-items: center; gap: 6px;">
              ${mapPinIcon}
              <span>${interfaceCount} Interface${interfaceCount > 1 ? 's' : ''} at this Location</span>
            </div>`

          // Show location info from first interface
          if (firstInterface.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                ${globeIcon}
                <span>${firstInterface.geoData.city}, ${firstInterface.geoData.country}</span>
              </div>`
            if (firstInterface.geoData.organization) {
              html += `<div style="font-size: 11px; color: ${secondaryText}; display: flex; align-items: flex-start; gap: 6px;">
                ${buildingIcon}
                <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${firstInterface.geoData.organization}</span>
              </div>`
            }
            html += `</div>`
          }

          // List all interfaces
          html += `<div style="margin-top: 10px; max-height: 300px; overflow-y: auto;">`
          interfaces.forEach((iface, idx) => {
            const role = iface.interface_role || iface.interface_type || 'unknown'
            const roleColor = interfaceColors[role] || interfaceColors.unknown

            html += `<div style="margin-bottom: 8px; padding: 10px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${roleColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                <span>${iface.name}</span>
              </div>
              <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 2px; display: flex; align-items: center; gap: 4px;">
                ${cogIcon}
                <span>Role: <span style="font-weight: 500; color: ${textColor};">${role}</span></span>
              </div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Check if this is a grouped peer location
        if (params.data.peers && params.data.peers.length > 0) {
          const peers = params.data.peers
          const firstPeer = peers[0]
          const peerCount = peers.length

          // SVG Icons
          const mapPinIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
          const globeIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
          const buildingIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
          const signalIcon = `<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.14 0M1.394 9.393c5.857-5.857 15.355-5.857 21.213 0"/></svg>`

          let html = `<div style="padding: 12px; max-width: 340px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
            <div style="font-weight: 600; font-size: 14px; margin-bottom: 10px; padding-bottom: 8px; border-bottom: 1px solid ${dividerColor}; color: ${textColor}; display: flex; align-items: center; gap: 6px;">
              ${mapPinIcon}
              <span>${peerCount} Peer${peerCount > 1 ? 's' : ''} at this Location</span>
            </div>`

          // Show location info from first peer
          if (firstPeer.geoData) {
            html += `<div style="margin-bottom: 10px; padding: 8px; background: ${cardBg}; border-radius: 6px;">
              <div style="font-size: 12px; color: ${textColor}; font-weight: 500; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                ${globeIcon}
                <span>${firstPeer.geoData.city}, ${firstPeer.geoData.country}</span>
              </div>`
            if (firstPeer.geoData.organization) {
              html += `<div style="font-size: 11px; color: ${secondaryText}; display: flex; align-items: flex-start; gap: 6px;">
                ${buildingIcon}
                <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${firstPeer.geoData.organization}</span>
              </div>`
            }
            html += `</div>`
          }

          // List all peers
          html += `<div style="margin-top: 10px; max-height: 300px; overflow-y: auto;">`
          peers.forEach((peer, idx) => {
            const statusColor = peer.is_connected ? '#10b981' : '#ef4444'
            const statusIcon = peer.is_connected ? '●' : '○'
            const statusText = peer.is_connected ? 'Connected' : 'Disconnected'

            html += `<div style="margin-bottom: 8px; padding: 10px; background: ${cardBg}; border-radius: 6px; border-left: 3px solid ${statusColor};">
              <div style="font-weight: 600; font-size: 13px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 6px;">
                <span style="color: ${statusColor}; font-size: 10px;">${statusIcon}</span>
                <span>${peer.name}</span>
              </div>
              <div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 2px;">
                <span style="display: inline-block; padding: 2px 6px; background: ${dark ? 'rgba(75, 85, 99, 0.4)' : 'rgba(229, 231, 235, 0.6)'}; border-radius: 3px; margin-right: 4px; font-weight: 500;">
                  ${peer.peer_type || 'client'}
                </span>
                <span style="color: ${statusColor}; font-weight: 500;">${statusText}</span>
              </div>
              <div style="font-size: 10px; color: ${secondaryText}; font-family: monospace; display: flex; align-items: flex-start; gap: 4px;">
                ${signalIcon}
                <span style="word-break: break-all; word-wrap: break-word; overflow-wrap: anywhere; flex: 1; max-width: 100%;">${peer.endpoint || 'No endpoint'}</span>
              </div>
            </div>`
          })
          html += `</div></div>`
          return html
        }

        // Single node tooltip (agent/interface/single peer)
        const node = params.data.node
        if (!node) return params.name

        // SVG Icons
        const signalIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.111 16.404a5.5 5.5 0 017.778 0M12 20h.01m-7.08-7.071c3.904-3.905 10.236-3.905 14.14 0M1.394 9.393c5.857-5.857 15.355-15.857 21.213 0"/></svg>`
        const globeIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3.055 11H5a2 2 0 012 2v1a2 2 0 002 2 2 2 0 012 2v2.945M8 3.935V5.5A2.5 2.5 0 0010.5 8h.5a2 2 0 012 2 2 2 0 104 0 2 2 0 012-2h1.064M15 20.488V18a2 2 0 012-2h3.064M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>`
        const buildingIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4"/></svg>`
        const cogIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>`
        const plugIcon = `<svg style="width: 14px; height: 14px; display: inline-block; vertical-align: middle;" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/></svg>`

        let html = `<div style="padding: 12px; min-width: 220px; background: ${bgColor}; border: 1px solid ${borderColor}; border-radius: 8px; box-shadow: 0 10px 25px -5px rgba(0, 0, 0, 0.3);">
          <div style="font-weight: 600; font-size: 14px; margin-bottom: 8px; color: ${textColor}; border-bottom: 1px solid ${dividerColor}; padding-bottom: 6px;">
            ${node.name}
          </div>
          <div style="margin-bottom: 6px;">
            <span style="display: inline-block; padding: 3px 8px; background: ${dark ? 'rgba(59, 130, 246, 0.2)' : 'rgba(59, 130, 246, 0.1)'}; color: ${dark ? '#93c5fd' : '#2563eb'}; border-radius: 4px; font-size: 11px; font-weight: 500;">
              ${node.type.toUpperCase()}
            </span>
          </div>`

        if (node.ip) {
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; font-family: monospace; display: flex; align-items: center; gap: 4px;">
            ${signalIcon}
            <span>${node.ip}</span>
          </div>`
        }

        if (node.geoData) {
          html += `<div style="font-size: 11px; color: ${textColor}; margin-bottom: 4px; display: flex; align-items: center; gap: 4px;">
            ${globeIcon}
            <span>${node.geoData.city}, ${node.geoData.country}</span>
          </div>`
          if (node.geoData.organization) {
            html += `<div style="font-size: 11px; color: ${secondaryText}; margin-bottom: 4px; display: flex; align-items: flex-start; gap: 4px;">
              ${buildingIcon}
              <span style="word-break: break-word; word-wrap: break-word; overflow-wrap: break-word; flex: 1; max-width: 100%;">${node.geoData.organization}</span>
            </div>`
          }
        }

        if (node.type === 'peer' && node.is_connected !== undefined) {
          const status = node.is_connected ? 'Connected' : 'Disconnected'
          const color = node.is_connected ? '#10b981' : '#ef4444'
          const icon = node.is_connected ? '●' : '○'
          html += `<div style="margin-top: 8px; padding: 6px; background: ${cardBg}; border-radius: 4px; border-left: 3px solid ${color};">
            <span style="color: ${color}; font-size: 12px; font-weight: 600;">
              ${icon} ${status}
            </span>
          </div>`
        }

        if (node.type === 'interface') {
          const role = node.interface_role || node.interface_type || 'unknown'
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px; display: flex; align-items: center; gap: 4px;">
            ${cogIcon}
            <span>Role: <span style="font-weight: 500; color: ${textColor};">${role}</span></span>
          </div>`
        }

        if (node.type === 'peer' && node.peer_type) {
          html += `<div style="font-size: 11px; color: ${secondaryText}; margin-top: 4px; display: flex; align-items: center; gap: 4px;">
            ${plugIcon}
            <span>Type: <span style="font-weight: 500; color: ${textColor};">${node.peer_type}</span></span>
          </div>`
        }

        html += `</div>`
        return html
      },
      backgroundColor: 'transparent',
      borderWidth: 0,
      padding: 0
    },
    legend: {
      show: false
    },
    backgroundColor: 'transparent',
    geo: {
      map: 'world',
      roam: true,
      zoom: zoom,
      center: [centerLon, centerLat],
      itemStyle: {
        areaColor: isDarkMode.value ? '#4B5563' : '#F3F4F6',
        borderColor: isDarkMode.value ? '#6B7280' : '#D1D5DB'
      },
      emphasis: {
        itemStyle: {
          areaColor: isDarkMode.value ? '#6B7280' : '#E5E7EB'
        },
        label: {
          show: false
        }
      },
      label: {
        show: false
      },
      silent: false
    },
    series: [
      // Interfaces (blue/purple/green based on role)
      {
        name: 'Interfaces',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: interfaceData,
        symbolSize: (params) => {
          // Size based on number of interfaces at location
          if (!params || !params.data || !params.data.value) return 18
          const count = params.data.value[2] || 1
          return Math.min(18 + (count - 1) * 8, 50) // Base 18, +8 per additional interface, max 50
        },
        itemStyle: {
          color: (params) => {
            if (!params || !params.data || !params.data.node) return interfaceColors.unknown + 'DD'
            const node = params.data.node
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            // Add transparency like Security Map
            return baseColor + 'DD' // ~87% opacity
          },
          shadowBlur: 8,
          shadowColor: (params) => {
            const node = params.data.node
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + '66' // ~40% opacity for shadow
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              const node = params.data.node
              const role = node.interface_role || node.interface_type || 'unknown'
              return interfaceColors[role] || interfaceColors.unknown
            },
            shadowBlur: 16
          }
        }
      },
      // Peers (colored by their interface)
      {
        name: 'Peers',
        type: 'scatter',
        coordinateSystem: 'geo',
        data: peerData,
        symbolSize: (val, params) => {
          // If this is a grouped location with multiple peers
          if (params.data.peers && params.data.peers.length > 0) {
            const peerCount = params.data.peers.length
            const connectedCount = params.data.peers.filter(p => p.is_connected).length

            // Base size + additional size per peer (max 40)
            const baseSize = connectedCount > 0 ? 14 : 8
            const additionalSize = Math.min(peerCount * 3, 26)
            return baseSize + additionalSize
          }

          // Single peer (backward compatibility)
          const node = params.data.node
          return node && node.is_connected ? 14 : 8
        },
        itemStyle: {
          color: (params) => {
            // Grouped peers
            if (params.data.peers && params.data.peers.length > 0) {
              const peers = params.data.peers
              const connectedPeers = peers.filter(p => p.is_connected)

              if (connectedPeers.length === 0) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.4)' : 'rgba(156, 163, 175, 0.4)'
              }

              // Use color from first connected peer's interface
              const firstConnected = connectedPeers[0]
              const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
              const baseColor = interfaceColors[role] || interfaceColors.unknown
              return baseColor + 'DD' // ~87% opacity
            }

            // Single peer
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.4)' : 'rgba(156, 163, 175, 0.4)'
            }
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + 'DD'
          },
          shadowBlur: 6,
          shadowColor: (params) => {
            // Grouped peers
            if (params.data.peers && params.data.peers.length > 0) {
              const peers = params.data.peers
              const connectedPeers = peers.filter(p => p.is_connected)

              if (connectedPeers.length === 0) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.2)' : 'rgba(156, 163, 175, 0.2)'
              }

              const firstConnected = connectedPeers[0]
              const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
              const baseColor = interfaceColors[role] || interfaceColors.unknown
              return baseColor + '40' // ~25% opacity
            }

            // Single peer
            const node = params.data.node
            if (!node.is_connected) {
              return isDarkMode.value ? 'rgba(107, 114, 128, 0.2)' : 'rgba(156, 163, 175, 0.2)'
            }
            const role = node.interface_role || node.interface_type || 'unknown'
            const baseColor = interfaceColors[role] || interfaceColors.unknown
            return baseColor + '40'
          }
        },
        emphasis: {
          itemStyle: {
            color: (params) => {
              // Grouped peers
              if (params.data.peers && params.data.peers.length > 0) {
                const peers = params.data.peers
                const connectedPeers = peers.filter(p => p.is_connected)

                if (connectedPeers.length === 0) {
                  return isDarkMode.value ? 'rgba(107, 114, 128, 0.6)' : 'rgba(156, 163, 175, 0.6)'
                }

                const firstConnected = connectedPeers[0]
                const role = firstConnected.interface_role || firstConnected.interface_type || 'unknown'
                return interfaceColors[role] || interfaceColors.unknown
              }

              // Single peer
              const node = params.data.node
              if (!node.is_connected) {
                return isDarkMode.value ? 'rgba(107, 114, 128, 0.6)' : 'rgba(156, 163, 175, 0.6)'
              }
              const role = node.interface_role || node.interface_type || 'unknown'
              return interfaceColors[role] || interfaceColors.unknown
            },
            shadowBlur: 12
          }
        }
      },
      // Connection lines from peers to interfaces (curved, no animation)
      {
        name: 'Connections',
        type: 'lines',
        coordinateSystem: 'geo',
        zlevel: 1,
        effect: {
          show: false // No animation
        },
        lineStyle: {
          opacity: 0.6
        },
        data: connectionLines
      }
    ]
  }

  chart.setOption(option)
}

onMounted(async () => {
  // Update dark mode status
  updateDarkMode()

  // Load world map GeoJSON data (same as GeoMap.vue in SecurityView)
  try {
    const response = await fetch('/world.json')
    if (!response.ok) {
      throw new Error(`Failed to fetch world map: ${response.status}`)
    }
    const worldJson = await response.json()
    echarts.registerMap('world', worldJson)
    console.log('[PeersGeoGraph] World map successfully registered')
  } catch (err) {
    console.error('[PeersGeoGraph] Failed to load world map:', err)
    error.value = 'Failed to load world map data'
    loading.value = false
    return
  }

  await fetchGeoData()

  // Setup resize observer
  if (containerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      if (chart) {
        chart.resize()
      }
    })
    resizeObserver.observe(containerRef.value)
  }

  // Window resize handler
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  if (chart) {
    chart.dispose()
    chart = null
  }
  if (resizeObserver) {
    resizeObserver.disconnect()
  }
  window.removeEventListener('resize', handleResize)
})

const handleResize = () => {
  if (chart) {
    chart.resize()
  }
}

// Watch for theme changes
watch(() => document.documentElement.classList.contains('dark'), (newValue) => {
  updateDarkMode()
  if (chart) {
    fetchGeoData() // Reload with new theme colors
  }
}, { immediate: false })
</script>
