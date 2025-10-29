/**
 * Gateway API Service
 * Handles all communication with the Privycs Gateway
 * Uses unified authentication via apiRequest()
 */
import { apiRequest, buildWSUrl } from '@/config/api'

class GatewayService {
  /**
   * Make authenticated API request to gateway using unified apiRequest()
   */
  async makeRequest(endpoint, options = {}) {
    try {
      return await apiRequest(endpoint, options)
    } catch (error) {
      console.error(`Gateway API request failed: ${endpoint}`, error)
      throw error
    }
  }

  /**
   * Get gateway status and connected agents
   */
  async getStatus() {
    return await this.makeRequest('/status')
  }

  /**
   * Get metrics from database via gateway
   */
  async getMetrics(agentId = '', limit = 100) {
    const params = new URLSearchParams()
    if (agentId) params.append('agent_id', agentId)
    if (limit) params.append('limit', limit.toString())

    return await this.makeRequest(`/metrics?${params}`)
  }

  /**
   * Send command to specific agent via gateway
   */
  async sendCommand(agentId, command) {
    return await this.makeRequest('/command', {
      method: 'POST',
      body: JSON.stringify({
        agent_id: agentId,
        command: command
      })
    })
  }

  /**
   * Get connected agents list
   */
  async getAgents() {
    return await this.makeRequest('/agents')
  }

  /**
   * Get dashboard statistics
   */
  async getDashboardStats() {
    return await this.makeRequest('/dashboard/stats')
  }

  /**
   * Get server list (same as agents for now)
   */
  async getServers() {
    return await this.makeRequest('/servers')
  }

  /**
   * Get network interfaces
   */
  async getInterfaces() {
    return await this.makeRequest('/interfaces')
  }

  /**
   * Health check endpoint
   */
  async healthCheck() {
    return await this.makeRequest('/health')
  }

  /**
   * Create WebSocket connection to gateway
   * Token will be sent in first message after connection opens
   */
  createWebSocket(endpoint = '/metrics') {
    const wsUrl = buildWSUrl(endpoint)

    try {
      const ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        // Send authentication token as first message
        const token = localStorage.getItem('auth-token')
        if (token) {
          ws.send(JSON.stringify({
            type: 'auth',
            token: token
          }))
        }
      }

      ws.onerror = (error) => {
        console.error('Gateway WebSocket error:', error)
      }

      return ws
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error)
      throw error
    }
  }

  /**
   * Get WebSocket URL for metrics
   */
  getMetricsWebSocketURL() {
    return buildWSUrl('/ws/metrics')
  }
}

export default new GatewayService()
