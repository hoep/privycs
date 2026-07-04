/**
 * Web Worker for Background Alert Loading
 *
 * This worker loads Suricata and CrowdSec alerts in the background without blocking the UI.
 * It fetches data via HTTP, parses JSON, and sends results back to the main thread.
 *
 * Performance: Runs in separate thread, UI remains responsive during data loading.
 */

// Worker message handler
self.onmessage = async function(e) {
  const { type, payload } = e.data

  try {
    switch (type) {
      case 'LOAD_SURICATA_ALERTS':
        await loadSuricataAlerts(payload)
        break

      case 'LOAD_CROWDSEC_ALERTS':
        await loadCrowdSecAlerts(payload)
        break

      case 'LOAD_CROWDSEC_DECISIONS':
        await loadCrowdSecDecisions(payload)
        break

      default:
        self.postMessage({
          type: 'ERROR',
          error: `Unknown message type: ${type}`
        })
    }
  } catch (error) {
    self.postMessage({
      type: 'ERROR',
      error: error.message,
      stack: error.stack
    })
  }
}

/**
 * Load Suricata alerts for an agent
 */
async function loadSuricataAlerts({ agentId, apiUrl, limit = 0, timeRange = '1d' }) {
  try {
    self.postMessage({
      type: 'LOADING',
      message: `Loading Suricata alerts for ${agentId}...`
    })

    const url = `${apiUrl}/api/v1/admin/suricata/alerts?agent_id=${agentId}&limit=${limit}&time_range=${timeRange}`
    const response = await fetch(url, {
      credentials: 'include', // send the httpOnly auth-token cookie (workers share the origin cookie jar)
      headers: {
        'Accept': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }

    const data = await response.json()

    if (data.status === 'success' && data.data?.alerts) {
      self.postMessage({
        type: 'SURICATA_ALERTS_LOADED',
        agentId,
        alerts: data.data.alerts,
        count: data.data.count || data.data.alerts.length
      })
    } else {
      throw new Error('Invalid response format')
    }
  } catch (error) {
    self.postMessage({
      type: 'SURICATA_ALERTS_ERROR',
      agentId,
      error: error.message
    })
  }
}

/**
 * Load CrowdSec alerts for an agent
 */
async function loadCrowdSecAlerts({ agentId, apiUrl, limit = 0 }) {
  try {
    self.postMessage({
      type: 'LOADING',
      message: `Loading CrowdSec alerts for ${agentId}...`
    })

    // Reduce limit to 500 to avoid HTTP/2 frame size errors
    const effectiveLimit = limit > 500 ? 500 : limit
    const url = `${apiUrl}/api/v1/admin/agent/${agentId}/crowdsec/alerts${effectiveLimit > 0 ? `?limit=${effectiveLimit}` : '?limit=500'}`

    const response = await fetch(url, {
      credentials: 'include', // send the httpOnly auth-token cookie (workers share the origin cookie jar)
      headers: {
        'Accept': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }

    const data = await response.json()

    if (data.success && data.alerts) {
      self.postMessage({
        type: 'CROWDSEC_ALERTS_LOADED',
        agentId,
        alerts: data.alerts,
        count: data.alerts.length
      })
    } else {
      throw new Error('Invalid response format')
    }
  } catch (error) {
    // Silently fail for "Failed to fetch" errors (HTTP/2 protocol errors, CORS, network issues)
    // to prevent console spam and infinite retry loops
    if (error.message === 'Failed to fetch' || error.message.includes('HTTP2')) {
      self.postMessage({
        type: 'CROWDSEC_ALERTS_ERROR',
        agentId,
        error: 'CrowdSec endpoint temporarily unavailable',
        silent: true
      })
      return
    }

    self.postMessage({
      type: 'CROWDSEC_ALERTS_ERROR',
      agentId,
      error: error.message
    })
  }
}

/**
 * Load CrowdSec decisions for an agent
 */
async function loadCrowdSecDecisions({ agentId, apiUrl, limit = 0 }) {
  try {
    self.postMessage({
      type: 'LOADING',
      message: `Loading CrowdSec decisions for ${agentId}...`
    })

    const url = `${apiUrl}/api/v1/admin/agent/${agentId}/crowdsec/decisions`
    const response = await fetch(url, {
      credentials: 'include', // send the httpOnly auth-token cookie (workers share the origin cookie jar)
      headers: {
        'Accept': 'application/json'
      }
    })

    if (!response.ok) {
      throw new Error(`HTTP ${response.status}: ${response.statusText}`)
    }

    const data = await response.json()

    if (data.success && data.decisions) {
      self.postMessage({
        type: 'CROWDSEC_DECISIONS_LOADED',
        agentId,
        decisions: data.decisions,
        count: data.total_count || data.decisions.length
      })
    } else {
      throw new Error('Invalid response format')
    }
  } catch (error) {
    self.postMessage({
      type: 'CROWDSEC_DECISIONS_ERROR',
      agentId,
      error: error.message
    })
  }
}

// Signal that worker is ready
self.postMessage({ type: 'READY' })
