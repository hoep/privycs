/**
 * SSL Configuration API Service
 * Handles all SSL certificate configuration, monitoring, and deployment operations
 *
 * UNIFIED AUTHENTICATION: Uses apiRequest() from @/config/api.js for consistent auth handling
 */

import { tr } from '@/i18n'
import { buildApiUrl, apiRequest } from '@/config/api.js'
import { apiErrorText } from '@/utils/apiErrorText'

// Default SSL domain: the host the dashboard is served on (the FQDN the Let's Encrypt
// certificate is actually provisioned for) -- never a hardcoded domain. Only falls back
// to the runtime-config domain / localhost when window is unavailable.
function defaultSSLDomain() {
  if (typeof window !== 'undefined' && window.location && window.location.hostname) {
    return window.location.hostname
  }
  const cfg = (typeof window !== 'undefined' && window.PRIVYCS_CONFIG) || {}
  return cfg.system_config?.production_domain || cfg.system_config?.domain || 'localhost'
}

// SSL Configuration API Service
class SSLConfigAPI {
  constructor() {
    // Base path for SSL endpoints
    this.basePath = '/api/v1/ssl'
  }

  // ========================================
  // Configuration Management
  // ========================================

  /**
   * Get SSL configuration
   */
  async getConfiguration(domain = defaultSSLDomain()) {
    try {
      const response = await apiRequest(`${this.basePath}/config/${domain}`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      if (error.status === 404) {
        return null // No configuration found
      }
      throw error
    }
  }

  /**
   * Get the most-recent active SSL configuration, domain-agnostic.
   * Used on page load to DISCOVER the configured domain (the install seeds the
   * row under the real FQDN, which the client cannot guess) without falling back
   * to a hardcoded domain. Returns the raw default-config payload ({ config: {...} })
   * or null when nothing is configured yet.
   */
  async getDefaultConfiguration() {
    try {
      return await apiRequest(`${this.basePath}/config`, { method: 'GET' })
    } catch (error) {
      if (error.status === 404) {
        return null
      }
      throw error
    }
  }

  /**
   * Save SSL configuration
   */
  async saveConfiguration(config) {
    try {
      const response = await apiRequest(`${this.basePath}/config`, {
        method: 'POST',
        data: config
      })
      return response
    } catch (error) {
      throw new Error(tr('Failed to save SSL configuration: {0}', [apiErrorText(error)]))
    }
  }

  /**
   * Update SSL configuration
   */
  async updateConfiguration(domain, config) {
    try {
      const response = await apiRequest(`${this.basePath}/config/${domain}`, {
        method: 'PUT',
        data: config
      })
      return response
    } catch (error) {
      throw new Error(tr('Failed to update SSL configuration: {0}', [error.message]))
    }
  }

  /**
   * Test DNS configuration
   */
  async testConfiguration(config) {
    try {
      const response = await apiRequest(`${this.basePath}/config/test`, {
        method: 'POST',
        data: config
      })
      return response
    } catch (error) {
      throw new Error(tr('DNS configuration test failed: {0}', [apiErrorText(error)]))
    }
  }

  // ========================================
  // Certificate Management
  // ========================================

  /**
   * Get certificate status
   */
  async getCertificateStatus(domain = defaultSSLDomain()) {
    try {
      const response = await apiRequest(`${this.basePath}/certificate/${domain}/status`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      if (error.status === 404) {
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
      const response = await apiRequest(`${this.basePath}/certificate/${domain}/generate`, {
        method: 'POST',
        data: {
          force: options.force || false,
          dryRun: options.dryRun || false,
          ...options
        }
      })
      return response
    } catch (error) {
      throw Object.assign(new Error(apiErrorText(error)), { output: error.output })
    }
  }

  /**
   * Renew certificate
   */
  async renewCertificate(domain, options = {}) {
    try {
      const response = await apiRequest(`${this.basePath}/certificate/${domain}/renew`, {
        method: 'POST',
        data: {
          force: options.force || false,
          dryRun: options.dryRun || false,
          ...options
        }
      })
      return response
    } catch (error) {
      throw new Error(tr('Certificate renewal failed: {0}', [error.message]))
    }
  }

  /**
   * Deploy certificate to services
   */
  async deployCertificate(domain, options = {}) {
    try {
      const response = await apiRequest(`${this.basePath}/certificate/${domain}/deploy`, {
        method: 'POST',
        data: {
          targetServices: options.targetServices || ['gateway', 'agent'],
          hotReload: options.hotReload !== false,
          createBackup: options.createBackup !== false,
          ...options
        }
      })
      return response
    } catch (error) {
      throw new Error(tr('Certificate deployment failed: {0}', [error.message]))
    }
  }

  /**
   * Export certificate files
   * Note: Returns blob data for file download
   */
  async exportCertificate(domain, format = 'pem') {
    try {
      // Blob response: apiRequest returns a Blob directly (responseType: 'blob') and
      // authenticates via the httpOnly auth-token cookie (credentials: 'include').
      return await apiRequest(`${this.basePath}/certificate/${domain}/export?format=${format}`, {
        method: 'GET',
        responseType: 'blob'
      })
    } catch (error) {
      throw new Error(tr('Certificate export failed: {0}', [error.message]))
    }
  }

  // ========================================
  // Service Management
  // ========================================

  /**
   * Get service deployment status
   */
  async getServiceStatus(domain = defaultSSLDomain()) {
    try {
      const response = await apiRequest(`${this.basePath}/services/${domain}/status`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Reload certificates in services
   */
  async reloadServices(services = [], options = {}) {
    try {
      const response = await apiRequest(`${this.basePath}/services/reload`, {
        method: 'POST',
        data: {
          services,
          forceRestart: options.forceRestart || false,
          ...options
        }
      })
      return response
    } catch (error) {
      throw new Error(tr('Service reload failed: {0}', [error.message]))
    }
  }

  /**
   * Get available services for deployment
   */
  async getAvailableServices() {
    try {
      const response = await apiRequest(`${this.basePath}/services/available`, {
        method: 'GET'
      })
      return response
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
  async getDeploymentLogs(domain = defaultSSLDomain(), options = {}) {
    try {
      const response = await apiRequest(`${this.basePath}/logs/${domain}`, {
        method: 'GET',
        params: {
          limit: options.limit || 100,
          offset: options.offset || 0,
          level: options.level, // info, warning, error, critical
          operation: options.operation, // generation, renewal, deployment, test
          startDate: options.startDate,
          endDate: options.endDate
        }
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Clear deployment logs
   */
  async clearDeploymentLogs(domain = defaultSSLDomain(), olderThan = null) {
    try {
      const response = await apiRequest(`${this.basePath}/logs/${domain}`, {
        method: 'DELETE',
        data: { olderThan }
      })
      return response
    } catch (error) {
      throw new Error(tr('Failed to clear logs: {0}', [error.message]))
    }
  }

  /**
   * Stream deployment logs in real-time.
   * Auth is the httpOnly auth-token cookie: the endpoint is behind RequireAdmin and
   * EventSource sends the cookie automatically (withCredentials) on the same-origin
   * request. No token in the URL, so the JWT is not leaked into logs / history.
   */
  streamDeploymentLogs(domain = defaultSSLDomain(), onMessage, onError) {
    const url = buildApiUrl(`${this.basePath}/logs/${domain}/stream`)

    const eventSource = new EventSource(url, { withCredentials: true })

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
      const response = await apiRequest(`${this.basePath}/health/dashboard`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Get SSL health metrics
   */
  async getHealthMetrics(domain = defaultSSLDomain(), timeRange = '24h') {
    try {
      const response = await apiRequest(`${this.basePath}/health/${domain}/metrics`, {
        method: 'GET',
        params: { timeRange }
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Run health check
   */
  async runHealthCheck(domain = defaultSSLDomain()) {
    try {
      const response = await apiRequest(`${this.basePath}/health/${domain}/check`, {
        method: 'POST'
      })
      return response
    } catch (error) {
      throw new Error(tr('Health check failed: {0}', [error.message]))
    }
  }

  /**
   * Get SSL events
   */
  async getEvents(domain = defaultSSLDomain(), options = {}) {
    try {
      const response = await apiRequest(`${this.basePath}/events/${domain}`, {
        method: 'GET',
        params: {
          limit: options.limit || 50,
          offset: options.offset || 0,
          eventType: options.eventType,
          eventLevel: options.eventLevel,
          startDate: options.startDate,
          endDate: options.endDate
        }
      })
      return response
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
      const response = await apiRequest(`${this.basePath}/cert-manager/status`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Get registered services from certificate manager
   */
  async getRegisteredServices() {
    try {
      const response = await apiRequest(`${this.basePath}/cert-manager/services`, {
        method: 'GET'
      })
      return response
    } catch (error) {
      throw error
    }
  }

  /**
   * Register service with certificate manager
   */
  async registerService(serviceConfig) {
    try {
      const response = await apiRequest(`${this.basePath}/cert-manager/services/register`, {
        method: 'POST',
        data: serviceConfig
      })
      return response
    } catch (error) {
      throw new Error(tr('Service registration failed: {0}', [error.message]))
    }
  }

  /**
   * Unregister service from certificate manager
   */
  async unregisterService(serviceId) {
    try {
      const response = await apiRequest(`${this.basePath}/cert-manager/services/${serviceId}`, {
        method: 'DELETE'
      })
      return response
    } catch (error) {
      throw new Error(tr('Service unregistration failed: {0}', [error.message]))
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
      return tr('Unknown')
    }

    if (daysUntilExpiry < 0) {
      return tr('Expired {0} days ago', [Math.abs(daysUntilExpiry)])
    } else if (daysUntilExpiry === 0) {
      return tr('Expires today')
    } else if (daysUntilExpiry === 1) {
      return tr('Expires tomorrow')
    } else {
      return tr('Expires in {0} days', [daysUntilExpiry])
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
        description: tr('Create API token with Zone:Read, DNS:Edit permissions')
      },
      route53: {
        fields: ['aws_access_key_id', 'aws_secret_access_key', 'aws_region'],
        helpUrl: 'https://console.aws.amazon.com/iam/home#/security_credentials',
        description: tr('Create IAM user with Route53 permissions')
      },
      digitalocean: {
        fields: ['digitalocean_token'],
        helpUrl: 'https://cloud.digitalocean.com/account/api/tokens',
        description: tr('Generate API token with read/write permissions')
      },
      manual: {
        fields: [],
        helpUrl: null,
        description: tr('Manual DNS record management')
      }
    }
    return templates[provider] || templates.manual
  }
}

// Create singleton instance
const sslConfigAPI = new SSLConfigAPI()

export default sslConfigAPI
export { sslConfigAPI }
