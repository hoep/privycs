/**
 * SSL Configuration API Service
 * Handles all SSL certificate configuration, monitoring, and deployment operations
 */

import axios from 'axios'
import { buildApiUrl } from '@/config/api.js'

// Use dynamic HTTPS gateway URL from config
class SSLConfigAPI {
  constructor() {
    this.client = axios.create({
      baseURL: buildApiUrl('/api/v1/ssl'),
      timeout: 30000,
      headers: {
        'Content-Type': 'application/json'
      }
    })

    // Request interceptor for auth
    this.client.interceptors.request.use(
      config => {
        const token = localStorage.getItem('auth_token')
        if (token) {
          config.headers.Authorization = `Bearer ${token}`
        }
        return config
      },
      error => Promise.reject(error)
    )

    // Response interceptor for error handling
    this.client.interceptors.response.use(
      response => response,
      error => {
        console.error('SSL API Error:', error.response?.data || error.message)
        return Promise.reject(error)
      }
    )
  }

  // ========================================
  // Configuration Management
  // ========================================

  /**
   * Get SSL configuration
   */
  async getConfiguration(domain = 'privycs.com') {
    try {
      const response = await this.client.get(`/config/${domain}`)
      return response.data
    } catch (error) {
      if (error.response?.status === 404) {
        return null // No configuration found
      }
      throw error
    }
  }

  /**
   * Save SSL configuration
   */
  async saveConfiguration(config) {
    try {
      const response = await this.client.post('/config', config)
      return response.data
    } catch (error) {
      throw new Error(`Failed to save SSL configuration: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Update SSL configuration
   */
  async updateConfiguration(domain, config) {
    try {
      const response = await this.client.put(`/config/${domain}`, config)
      return response.data
    } catch (error) {
      throw new Error(`Failed to update SSL configuration: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Test DNS configuration
   */
  async testConfiguration(config) {
    try {
      const response = await this.client.post('/config/test', config)
      return response.data
    } catch (error) {
      throw new Error(`DNS configuration test failed: ${error.response?.data?.message || error.message}`)
    }
  }

  // ========================================
  // Certificate Management
  // ========================================

  /**
   * Get certificate status
   */
  async getCertificateStatus(domain = 'privycs.com') {
    try {
      const response = await this.client.get(`/certificate/${domain}/status`)
      return response.data
    } catch (error) {
      if (error.response?.status === 404) {
        return null // No certificate found
      }
      throw error
    }
  }

  /**
   * Generate new certificate
   */
  async generateCertificate(domain, options = {}) {
    try {
      const response = await this.client.post(`/certificate/${domain}/generate`, {
        force: options.force || false,
        dryRun: options.dryRun || false,
        ...options
      })
      return response.data
    } catch (error) {
      throw new Error(`Certificate generation failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Renew certificate
   */
  async renewCertificate(domain, options = {}) {
    try {
      const response = await this.client.post(`/certificate/${domain}/renew`, {
        force: options.force || false,
        dryRun: options.dryRun || false,
        ...options
      })
      return response.data
    } catch (error) {
      throw new Error(`Certificate renewal failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Deploy certificate to services
   */
  async deployCertificate(domain, options = {}) {
    try {
      const response = await this.client.post(`/certificate/${domain}/deploy`, {
        targetServices: options.targetServices || ['gateway', 'agent'],
        hotReload: options.hotReload !== false,
        createBackup: options.createBackup !== false,
        ...options
      })
      return response.data
    } catch (error) {
      throw new Error(`Certificate deployment failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Export certificate files
   */
  async exportCertificate(domain, format = 'pem') {
    try {
      const response = await this.client.get(`/certificate/${domain}/export`, {
        params: { format },
        responseType: 'blob'
      })
      return response.data
    } catch (error) {
      throw new Error(`Certificate export failed: ${error.response?.data?.message || error.message}`)
    }
  }

  // ========================================
  // Service Management
  // ========================================

  /**
   * Get service deployment status
   */
  async getServiceStatus(domain = 'privycs.com') {
    try {
      const response = await this.client.get(`/services/${domain}/status`)
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Reload certificates in services
   */
  async reloadServices(services = [], options = {}) {
    try {
      const response = await this.client.post('/services/reload', {
        services,
        forceRestart: options.forceRestart || false,
        ...options
      })
      return response.data
    } catch (error) {
      throw new Error(`Service reload failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Get available services for deployment
   */
  async getAvailableServices() {
    try {
      const response = await this.client.get('/services/available')
      return response.data
    } catch (error) {
      throw error
    }
  }

  // ========================================
  // Deployment Logs
  // ========================================

  /**
   * Get deployment logs
   */
  async getDeploymentLogs(domain = 'privycs.com', options = {}) {
    try {
      const response = await this.client.get(`/logs/${domain}`, {
        params: {
          limit: options.limit || 100,
          offset: options.offset || 0,
          level: options.level, // info, warning, error, critical
          operation: options.operation, // generation, renewal, deployment, test
          startDate: options.startDate,
          endDate: options.endDate
        }
      })
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Clear deployment logs
   */
  async clearDeploymentLogs(domain = 'privycs.com', olderThan = null) {
    try {
      const response = await this.client.delete(`/logs/${domain}`, {
        data: { olderThan }
      })
      return response.data
    } catch (error) {
      throw new Error(`Failed to clear logs: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Stream deployment logs in real-time
   */
  streamDeploymentLogs(domain = 'privycs.com', onMessage, onError) {
    const eventSource = new EventSource(buildApiUrl(`/api/v1/ssl/logs/${domain}/stream`))
    
    eventSource.onmessage = function(event) {
      try {
        const logEntry = JSON.parse(event.data)
        onMessage(logEntry)
      } catch (error) {
        console.error('Failed to parse log entry:', error)
      }
    }
    
    eventSource.onerror = function(event) {
      console.error('SSL log stream error:', event)
      if (onError) onError(event)
    }
    
    return eventSource
  }

  // ========================================
  // Health & Monitoring
  // ========================================

  /**
   * Get SSL health dashboard data
   */
  async getHealthDashboard() {
    try {
      const response = await this.client.get('/health/dashboard')
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Get SSL health metrics
   */
  async getHealthMetrics(domain = 'privycs.com', timeRange = '24h') {
    try {
      const response = await this.client.get(`/health/${domain}/metrics`, {
        params: { timeRange }
      })
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Run health check
   */
  async runHealthCheck(domain = 'privycs.com') {
    try {
      const response = await this.client.post(`/health/${domain}/check`)
      return response.data
    } catch (error) {
      throw new Error(`Health check failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Get SSL events
   */
  async getEvents(domain = 'privycs.com', options = {}) {
    try {
      const response = await this.client.get(`/events/${domain}`, {
        params: {
          limit: options.limit || 50,
          offset: options.offset || 0,
          eventType: options.eventType,
          eventLevel: options.eventLevel,
          startDate: options.startDate,
          endDate: options.endDate
        }
      })
      return response.data
    } catch (error) {
      throw error
    }
  }

  // ========================================
  // Integration with Certificate Manager gRPC
  // ========================================

  /**
   * Get certificate manager status
   */
  async getCertManagerStatus() {
    try {
      const response = await this.client.get('/cert-manager/status')
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Get registered services from certificate manager
   */
  async getRegisteredServices() {
    try {
      const response = await this.client.get('/cert-manager/services')
      return response.data
    } catch (error) {
      throw error
    }
  }

  /**
   * Register service with certificate manager
   */
  async registerService(serviceConfig) {
    try {
      const response = await this.client.post('/cert-manager/services/register', serviceConfig)
      return response.data
    } catch (error) {
      throw new Error(`Service registration failed: ${error.response?.data?.message || error.message}`)
    }
  }

  /**
   * Unregister service from certificate manager
   */
  async unregisterService(serviceId) {
    try {
      const response = await this.client.delete(`/cert-manager/services/${serviceId}`)
      return response.data
    } catch (error) {
      throw new Error(`Service unregistration failed: ${error.response?.data?.message || error.message}`)
    }
  }

  // ========================================
  // Utility Methods
  // ========================================

  /**
   * Validate domain name
   */
  validateDomain(domain) {
    const domainRegex = /^[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9](?:\.[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9])*$/
    return domainRegex.test(domain)
  }

  /**
   * Validate email address
   */
  validateEmail(email) {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
    return emailRegex.test(email)
  }

  /**
   * Get certificate status color for UI
   */
  getCertificateStatusColor(status) {
    const colors = {
      'valid': 'green',
      'expires_warning': 'yellow', 
      'expires_soon': 'orange',
      'invalid': 'red',
      'no_certificate': 'gray'
    }
    return colors[status] || 'gray'
  }

  /**
   * Format certificate expiry for display
   */
  formatCertificateExpiry(daysUntilExpiry) {
    if (daysUntilExpiry === null || daysUntilExpiry === undefined) {
      return 'Unknown'
    }
    
    if (daysUntilExpiry < 0) {
      return `Expired ${Math.abs(daysUntilExpiry)} days ago`
    } else if (daysUntilExpiry === 0) {
      return 'Expires today'
    } else if (daysUntilExpiry === 1) {
      return 'Expires tomorrow'
    } else {
      return `Expires in ${daysUntilExpiry} days`
    }
  }

  /**
   * Get DNS provider configuration template
   */
  getDNSProviderTemplate(provider) {
    const templates = {
      cloudflare: {
        fields: ['cloudflare_token'],
        helpUrl: 'https://dash.cloudflare.com/profile/api-tokens',
        description: 'Create API token with Zone:Read, DNS:Edit permissions'
      },
      route53: {
        fields: ['aws_access_key_id', 'aws_secret_access_key', 'aws_region'],
        helpUrl: 'https://console.aws.amazon.com/iam/home#/security_credentials',
        description: 'Create IAM user with Route53 permissions'
      },
      digitalocean: {
        fields: ['digitalocean_token'],
        helpUrl: 'https://cloud.digitalocean.com/account/api/tokens',
        description: 'Generate API token with read/write permissions'
      },
      manual: {
        fields: [],
        helpUrl: null,
        description: 'Manual DNS record management'
      }
    }
    return templates[provider] || templates.manual
  }
}

// Create singleton instance
const sslConfigAPI = new SSLConfigAPI()

export default sslConfigAPI
export { sslConfigAPI }