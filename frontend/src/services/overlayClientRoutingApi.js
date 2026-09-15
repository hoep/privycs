import { apiRequest } from '../config/api'

/**
 * Overlay Client Routing API Service
 * Handles policy-based routing for overlay client peers through VPN exit nodes
 */

// ============================================================================
// EXIT SELECTION
// ============================================================================

/**
 * Select best VPN exit for a client peer based on policy
 * @param {number} clientPeerId - Client peer ID
 * @param {string} policy - Routing policy: manual, geo, lowest_latency, round_robin
 * @param {number} providerInterfaceId - Provider interface ID (overlay_providers)
 * @returns {Promise} Selected exit with details
 */
export const selectExit = async (clientPeerId, policy, providerInterfaceId, serverInterfaceId = null) => {
  return await apiRequest('/api/v1/overlay/routing/select-exit', {
    method: 'POST',
    data: {
      client_peer_id: clientPeerId,
      policy: policy,
      provider_interface_id: providerInterfaceId,
      server_interface_id: serverInterfaceId
    }
  })
}

/**
 * List all available VPN exits
 * @param {number} providerInterfaceId - Optional: filter by provider interface
 * @returns {Promise} List of available exits with latency and region info
 */
export const listAvailableExits = async (providerInterfaceId = null) => {
  const params = providerInterfaceId ? `?provider_interface_id=${providerInterfaceId}` : ''
  return await apiRequest(`/api/v1/overlay/routing/exits${params}`, {
    method: 'GET'
  })
}

/**
 * List available regions with exit counts
 * @param {number} providerInterfaceId - Optional: filter by provider interface
 * @returns {Promise} List of regions with exit counts
 */
export const listAvailableRegions = async (providerInterfaceId = null) => {
  const params = providerInterfaceId ? `?provider_interface_id=${providerInterfaceId}` : ''
  return await apiRequest(`/api/v1/overlay/routing/regions${params}`, {
    method: 'GET'
  })
}

// ============================================================================
// MANUAL EXIT ASSIGNMENT
// ============================================================================

/**
 * Set manual VPN exit for a peer
 * @param {number} peerId - Client peer ID
 * @param {number} exitPeerId - Exit peer ID to assign
 * @param {number} serverInterfaceId - Server interface ID
 * @returns {Promise} Assignment result
 */
export const setPeerExit = async (peerId, exitPeerId, serverInterfaceId) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/exit`, {
    method: 'PUT',
    data: {
      exit_peer_id: exitPeerId,
      server_interface_id: serverInterfaceId
    }
  })
}

/**
 * Get current exit assignment for a peer
 * @param {number} peerId - Client peer ID
 * @returns {Promise} Current exit assignment or null
 */
export const getPeerExit = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/exit`, {
    method: 'GET'
  })
}

/**
 * Get complete routing configuration for a peer
 * @param {number} peerId - Client peer ID
 * @returns {Promise} Routing configuration with policy, exit, and settings
 */
export const getPeerRouting = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/routing`, {
    method: 'GET'
  })
}

// ============================================================================
// ROUND ROBIN CONFIGURATION
// ============================================================================

/**
 * Configure round robin routing for a peer
 * @param {number} peerId - Client peer ID
 * @param {number} serverInterfaceId - Server interface ID
 * @param {string} region - Region code: europe, americas, asia, oceania, africa, all
 * @param {number} intervalSeconds - Rotation interval in seconds
 * @returns {Promise} Configuration result
 */
export const setRoundRobin = async (peerId, serverInterfaceId, region, intervalSeconds) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/round-robin`, {
    method: 'PUT',
    data: {
      server_interface_id: serverInterfaceId,
      region: region,
      interval_seconds: intervalSeconds
    }
  })
}

// ============================================================================
// BYPASS NETWORKS (SPLIT TUNNELING)
// ============================================================================

/**
 * List bypass networks for an interface
 * @param {number} interfaceId - Interface ID
 * @returns {Promise} List of bypass networks
 */
export const listBypassNetworks = async (interfaceId) => {
  return await apiRequest(`/api/v1/overlay/routing/interface/${interfaceId}/bypass-networks`, {
    method: 'GET'
  })
}

/**
 * Add a bypass network (split tunneling)
 * @param {number} interfaceId - Interface ID
 * @param {string} network - CIDR notation (e.g., 10.0.0.0/8)
 * @param {string} description - Optional description
 * @param {number} priority - Priority (lower = higher priority)
 * @returns {Promise} Added network with ID
 */
export const addBypassNetwork = async (interfaceId, network, description = '', priority = 100) => {
  return await apiRequest(`/api/v1/overlay/routing/interface/${interfaceId}/bypass-networks`, {
    method: 'POST',
    data: {
      network: network,
      description: description,
      priority: priority
    }
  })
}

/**
 * Delete a bypass network
 * @param {number} networkId - Bypass network ID
 * @returns {Promise} Deletion result
 */
export const deleteBypassNetwork = async (networkId) => {
  return await apiRequest(`/api/v1/overlay/routing/bypass-networks/${networkId}`, {
    method: 'DELETE'
  })
}

// ============================================================================
// PEER-LEVEL BYPASS NETWORKS (server_networks field)
// For overlay_client peers: networks that bypass VPN exit routing
// ============================================================================

/**
 * List bypass networks for a specific peer
 * @param {number} peerId - Peer ID
 * @param {string} networkType - Optional: 'bypass' (default) or 'excluded'
 * @returns {Promise} List of peer bypass networks
 */
export const listPeerBypassNetworks = async (peerId, networkType = 'bypass') => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks?network_type=${networkType}`, {
    method: 'GET'
  })
}

/**
 * Add a bypass network for a specific peer
 * @param {number} peerId - Peer ID
 * @param {string} network - CIDR notation (e.g., 192.168.1.0/24)
 * @param {string} networkType - Optional: 'bypass' (default) or 'excluded'
 * @returns {Promise} Result
 */
export const addPeerBypassNetwork = async (peerId, network, networkType = 'bypass') => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks`, {
    method: 'POST',
    data: {
      network: network,
      network_type: networkType
    }
  })
}

/**
 * Add several bypass networks to a peer in ONE request.
 *
 * Prefer this over calling addPeerBypassNetwork in a loop. Each single-network
 * request makes the gateway push the peer's COMPLETE network set to the agent and
 * wait for it, so N sequential calls cost N round trips of growing size: adding a
 * client's 19 bypass networks that way took 28 seconds, while the peer row itself
 * was written in under one. The batch endpoint stores the whole set and pushes once.
 *
 * Unlike the single-network call, an invalid CIDR rejects the whole request and
 * stores nothing, so a typo is reported instead of silently dropped.
 *
 * @param {number} peerId - Peer ID
 * @param {string[]} networks - CIDRs, e.g. ['10.0.0.0/8', '192.168.1.0/24']
 * @param {string} networkType - Optional: 'bypass' (default) or 'excluded'
 * @returns {Promise} Result with stored[] and, on partial failure, failed{}
 */
export const addPeerBypassNetworksBatch = async (peerId, networks, networkType = 'bypass') => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks/batch`, {
    method: 'POST',
    data: {
      networks: networks,
      network_type: networkType
    }
  })
}

/**
 * Add several excluded networks to a peer in ONE request.
 * @param {number} peerId - Peer ID
 * @param {string[]} networks - CIDRs
 * @returns {Promise} Result
 */
export const addPeerExcludedNetworksBatch = async (peerId, networks) => {
  return await addPeerBypassNetworksBatch(peerId, networks, 'excluded')
}

/**
 * Set a peer's bypass networks to EXACTLY this list, in ONE request.
 *
 * Use this wherever a form holds the desired set (the edit modals). Expressing an
 * edit as a delete per removal plus a post per addition costs one agent push per
 * difference, because every single-network call pushes the peer's complete set and
 * waits. The replace endpoint diffs server-side and pushes once.
 *
 * An empty array clears the peer's bypass networks.
 *
 * @param {number} peerId - Peer ID
 * @param {string[]} networks - the desired set of CIDRs
 * @param {string} networkType - Optional: 'bypass' (default) or 'excluded'
 * @returns {Promise} Result with added[], removed[] and, on partial failure, failed{}
 */
export const replacePeerBypassNetworks = async (peerId, networks, networkType = 'bypass') => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks`, {
    method: 'PUT',
    data: {
      networks: networks,
      network_type: networkType
    }
  })
}

/**
 * Set a peer's excluded networks to EXACTLY this list, in ONE request.
 * @param {number} peerId - Peer ID
 * @param {string[]} networks - the desired set of CIDRs
 * @returns {Promise} Result
 */
export const replacePeerExcludedNetworks = async (peerId, networks) => {
  return await replacePeerBypassNetworks(peerId, networks, 'excluded')
}

/**
 * Delete a bypass network from a peer
 * @param {number} peerId - Peer ID
 * @param {string} network - CIDR to remove (e.g., 192.168.1.0/24)
 * @param {string} networkType - Optional: 'bypass' (default) or 'excluded'
 * @returns {Promise} Deletion result
 */
export const deletePeerBypassNetwork = async (peerId, network, networkType = 'bypass') => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/bypass-networks`, {
    method: 'DELETE',
    data: {
      network: network,
      network_type: networkType
    }
  })
}

// ============================================================================
// EXCLUDED NETWORKS (CLIENT-SIDE LOCAL ROUTING)
// Routes traffic via the client's original local default gateway (net_gateway)
// ============================================================================

/**
 * List excluded networks for a specific peer (client-side local routing)
 * @param {number} peerId - Peer ID
 * @returns {Promise} List of excluded networks
 */
export const listPeerExcludedNetworks = async (peerId) => {
  return await listPeerBypassNetworks(peerId, 'excluded')
}

/**
 * Add an excluded network for a peer (client-side local routing via net_gateway)
 * @param {number} peerId - Peer ID
 * @param {string} network - CIDR notation (e.g., 192.168.0.0/16)
 * @returns {Promise} Result
 */
export const addPeerExcludedNetwork = async (peerId, network) => {
  return await addPeerBypassNetwork(peerId, network, 'excluded')
}

/**
 * Delete an excluded network from a peer
 * @param {number} peerId - Peer ID
 * @param {string} network - CIDR to remove
 * @returns {Promise} Deletion result
 */
export const deletePeerExcludedNetwork = async (peerId, network) => {
  return await deletePeerBypassNetwork(peerId, network, 'excluded')
}

// ============================================================================
// CLIENT GEO INFO
// ============================================================================

/**
 * Get geo info for a peer's client
 * @param {number} peerId - Peer ID
 * @returns {Promise} Geo info (country, city, coordinates, RTT)
 */
export const getPeerGeoInfo = async (peerId) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/geo`, {
    method: 'GET'
  })
}

/**
 * Update geo info for a peer (triggers GeoIP lookup)
 * @param {number} peerId - Peer ID
 * @param {string} clientIP - Client's public IP address
 * @returns {Promise} Updated geo info
 */
export const updatePeerGeoInfo = async (peerId, clientIP) => {
  return await apiRequest(`/api/v1/overlay/routing/peer/${peerId}/geo`, {
    method: 'PUT',
    data: {
      client_ip: clientIP
    }
  })
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

/**
 * Get routing policy display name
 * @param {string} policy - Policy code
 * @returns {string} Display name
 */
export const getRoutingPolicyName = (policy) => {
  const names = {
    manual: 'Manual',
    geo: 'Geographic',
    lowest_latency: 'Lowest Latency',
    round_robin: 'Round Robin'
  }
  return names[policy] || policy
}

/**
 * Get region display name
 * @param {string} region - Region code
 * @returns {string} Display name
 */
export const getRegionName = (region) => {
  const names = {
    europe: 'Europe',
    americas: 'Americas',
    asia: 'Asia',
    oceania: 'Oceania',
    africa: 'Africa',
    all: 'All Regions'
  }
  return names[region] || region
}

export default {
  selectExit,
  listAvailableExits,
  listAvailableRegions,
  setPeerExit,
  getPeerExit,
  getPeerRouting,
  setRoundRobin,
  listBypassNetworks,
  addBypassNetwork,
  deleteBypassNetwork,
  listPeerBypassNetworks,
  addPeerBypassNetwork,
  deletePeerBypassNetwork,
  listPeerExcludedNetworks,
  addPeerExcludedNetwork,
  addPeerBypassNetworksBatch,
  addPeerExcludedNetworksBatch,
  replacePeerBypassNetworks,
  replacePeerExcludedNetworks,
  deletePeerExcludedNetwork,
  getPeerGeoInfo,
  updatePeerGeoInfo,
  getRoutingPolicyName,
  getRegionName
}
