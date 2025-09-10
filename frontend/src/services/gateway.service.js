/**
 * Gateway API Service
 * Handles all communication with the Privycs Gateway
 * Replaces direct agent communication
 */
class GatewayService {
  constructor() {
    // Connect to Gateway on port 443 with HTTPS
    const host = window.location.hostname || 'localhost'
    this.baseURL = `https://${host}:8443/api`
    this.wsURL = `wss://${host}:8443/ws`
  }

  /**
   * Make authenticated API request to gateway
   */
  async makeRequest(endpoint, options = {}) {
    const url = `${this.baseURL}${endpoint}`
    
    const config = {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers
      },
      ...options
    }

    // Add JWT token if available
    const token = localStorage.getItem('privycs_access_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }

    try {
      const response = await fetch(url, config)
      
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`)
      }

      const contentType = response.headers.get('content-type')
      if (contentType && contentType.includes('application/json')) {
        return await response.json()
      }
      
      return await response.text()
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
   */
  createWebSocket(endpoint = '/metrics') {
    const wsUrl = `${this.wsURL}${endpoint}`
    
    try {
      const ws = new WebSocket(wsUrl)
      
      ws.onopen = () => {
        console.log(`WebSocket connected to gateway: ${wsUrl}`)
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
    return `${this.wsURL}/metrics`
  }
}

export default new GatewayService()