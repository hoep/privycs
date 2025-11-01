/**
 * Composable for Background Alert Loading with Web Worker
 *
 * Provides a Vue composable interface for loading alerts in the background
 * without blocking the main UI thread.
 */

import { ref, onUnmounted } from 'vue'
import AlertWorker from '../workers/alertLoader.worker.js?worker'

export function useAlertLoader() {
  const worker = ref(null)
  const isLoading = ref(false)
  const loadingMessage = ref('')
  const suricataAlerts = ref([])
  const crowdsecAlerts = ref([])
  const crowdsecDecisions = ref([])
  const errors = ref([])

  /**
   * Initialize the Web Worker
   */
  const initWorker = () => {
    if (worker.value) return

    worker.value = new AlertWorker()

    worker.value.onmessage = (e) => {
      const { type, ...data } = e.data

      switch (type) {
        case 'READY':
          console.log('[AlertLoader] Worker ready')
          break

        case 'LOADING':
          isLoading.value = true
          loadingMessage.value = data.message
          break

        case 'SURICATA_ALERTS_LOADED':
          console.log(`[AlertLoader] Suricata alerts loaded: ${data.count} for ${data.agentId}`)

          // Add agent_id to each alert
          const alertsWithAgent = data.alerts.map(alert => ({
            ...alert,
            agent_id: data.agentId
          }))

          suricataAlerts.value = [...suricataAlerts.value, ...alertsWithAgent]
          break

        case 'SURICATA_ALERTS_ERROR':
          console.error(`[AlertLoader] Suricata error for ${data.agentId}:`, data.error)
          errors.value.push({ type: 'suricata', agentId: data.agentId, error: data.error })
          break

        case 'CROWDSEC_ALERTS_LOADED':
          console.log(`[AlertLoader] CrowdSec alerts loaded: ${data.count} for ${data.agentId}`)
          crowdsecAlerts.value = [...crowdsecAlerts.value, ...data.alerts]
          break

        case 'CROWDSEC_ALERTS_ERROR':
          console.error(`[AlertLoader] CrowdSec alerts error for ${data.agentId}:`, data.error)
          errors.value.push({ type: 'crowdsec_alerts', agentId: data.agentId, error: data.error })
          break

        case 'CROWDSEC_DECISIONS_LOADED':
          console.log(`[AlertLoader] CrowdSec decisions loaded: ${data.count} for ${data.agentId}`)
          crowdsecDecisions.value = [...crowdsecDecisions.value, ...data.decisions]
          break

        case 'CROWDSEC_DECISIONS_ERROR':
          console.error(`[AlertLoader] CrowdSec decisions error for ${data.agentId}:`, data.error)
          errors.value.push({ type: 'crowdsec_decisions', agentId: data.agentId, error: data.error })
          break

        case 'ERROR':
          console.error('[AlertLoader] Worker error:', data.error)
          errors.value.push({ type: 'worker', error: data.error })
          isLoading.value = false
          break

        default:
          console.warn('[AlertLoader] Unknown message type:', type)
      }
    }

    worker.value.onerror = (error) => {
      console.error('[AlertLoader] Worker error:', error)
      errors.value.push({ type: 'worker', error: error.message })
      isLoading.value = false
    }
  }

  /**
   * Load Suricata alerts for multiple agents in parallel
   */
  const loadSuricataAlertsForAgents = async (agents, token, apiUrl, limit = 0, timeRange = '1d') => {
    initWorker()
    isLoading.value = true
    suricataAlerts.value = [] // Reset
    errors.value = []

    agents.forEach(agent => {
      worker.value.postMessage({
        type: 'LOAD_SURICATA_ALERTS',
        payload: {
          agentId: agent.id,
          token,
          apiUrl,
          limit,
          timeRange
        }
      })
    })

    // Wait for all alerts to load (with timeout)
    return new Promise((resolve) => {
      let loadedCount = 0
      const totalAgents = agents.length

      const checkComplete = setInterval(() => {
        const currentAlerts = suricataAlerts.value.length
        const currentErrors = errors.value.filter(e => e.type === 'suricata').length

        if (currentAlerts > 0 || currentErrors >= totalAgents) {
          loadedCount++

          if (loadedCount >= totalAgents || currentErrors >= totalAgents) {
            clearInterval(checkComplete)
            isLoading.value = false
            resolve(suricataAlerts.value)
          }
        }
      }, 100)

      // Timeout after 30 seconds
      setTimeout(() => {
        clearInterval(checkComplete)
        isLoading.value = false
        resolve(suricataAlerts.value)
      }, 30000)
    })
  }

  /**
   * Load CrowdSec alerts for multiple agents in parallel
   */
  const loadCrowdSecAlertsForAgents = async (agents, token, apiUrl, limit = 0) => {
    initWorker()
    isLoading.value = true
    crowdsecAlerts.value = []
    errors.value = []

    agents.forEach(agent => {
      worker.value.postMessage({
        type: 'LOAD_CROWDSEC_ALERTS',
        payload: {
          agentId: agent.id,
          token,
          apiUrl,
          limit
        }
      })
    })
  }

  /**
   * Load CrowdSec decisions for multiple agents in parallel
   */
  const loadCrowdSecDecisionsForAgents = async (agents, token, apiUrl) => {
    initWorker()
    isLoading.value = true
    crowdsecDecisions.value = []
    errors.value = []

    agents.forEach(agent => {
      worker.value.postMessage({
        type: 'LOAD_CROWDSEC_DECISIONS',
        payload: {
          agentId: agent.id,
          token,
          apiUrl
        }
      })
    })
  }

  /**
   * Terminate the worker
   */
  const terminateWorker = () => {
    if (worker.value) {
      worker.value.terminate()
      worker.value = null
    }
  }

  // Cleanup on unmount
  onUnmounted(() => {
    terminateWorker()
  })

  return {
    // State
    isLoading,
    loadingMessage,
    suricataAlerts,
    crowdsecAlerts,
    crowdsecDecisions,
    errors,

    // Methods
    initWorker,
    loadSuricataAlertsForAgents,
    loadCrowdSecAlertsForAgents,
    loadCrowdSecDecisionsForAgents,
    terminateWorker
  }
}
