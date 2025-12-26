import { ref, computed } from 'vue'
import { apiRequest } from '@/config/api'

// ============================================================================
// Type Definitions
// ============================================================================

export interface AbuseIPDBResult {
  is_public: boolean
  ip_version: number
  is_whitelisted: boolean
  abuse_confidence_score: number
  country_code: string
  country_name: string
  isp: string
  domain: string
  total_reports: number
  num_distinct_users: number
  last_reported_at: string
}

export interface GreyNoiseResult {
  ip: string
  noise: boolean
  riot: boolean
  classification: string // 'malicious' | 'benign' | 'unknown'
  name: string
  link: string
  last_seen: string
  message: string
}

export interface OTXResult {
  pulse_count: number
  reputation: number
  indicator: string
  type: string
  type_title: string
  asn: string
  city: string
  country_code: string
  country_name: string
  latitude: number
  longitude: number
  malware_families: string[]
  threat_types: string[]
}

export interface ThreatIntelResult {
  ip: string
  risk_score: number
  risk_level: 'critical' | 'high' | 'medium' | 'low'
  threat_summary: string
  queried_at: string
  cached: boolean
  cache_expires_at?: string
  abuseipdb_queried: boolean
  abuseipdb?: AbuseIPDBResult
  greynoise_queried: boolean
  greynoise?: GreyNoiseResult
  otx_queried: boolean
  otx?: OTXResult
}

export interface ThreatIntelSettings {
  abuseipdb_enabled: boolean
  abuseipdb_configured: boolean
  greynoise_enabled: boolean
  greynoise_configured: boolean
  otx_enabled: boolean
  otx_configured: boolean
  cache_ttl_hours: number
}

export interface ThreatIntelStatus {
  configured: boolean
  enabled_services: string[]
  cache_size: number
  rate_limits: Record<string, {
    requests_remaining: number
    reset_at: string
  }>
}

export interface ThreatIntelSettingsUpdate {
  abuseipdb_api_key?: string
  abuseipdb_enabled?: boolean
  greynoise_api_key?: string
  greynoise_enabled?: boolean
  otx_api_key?: string
  otx_enabled?: boolean
  cache_ttl_hours?: number
}

// ============================================================================
// Global State
// ============================================================================

const threatIntelConfigured = ref<boolean>(false)
const threatIntelSettings = ref<ThreatIntelSettings | null>(null)
const threatIntelStatus = ref<ThreatIntelStatus | null>(null)
const isCheckingStatus = ref<boolean>(false)
const isLoadingSettings = ref<boolean>(false)

// Client-side lookup cache (supplements server-side cache)
const lookupCache = new Map<string, ThreatIntelResult>()
const pendingLookups = new Map<string, Promise<ThreatIntelResult | null>>()

// ============================================================================
// Composable Export
// ============================================================================

export function useThreatIntel() {
  /**
   * Check if threat intel services are configured and available
   */
  const checkThreatIntelStatus = async (): Promise<boolean> => {
    if (isCheckingStatus.value) {
      return threatIntelConfigured.value
    }

    isCheckingStatus.value = true
    try {
      const response = await apiRequest('/api/v1/admin/threat-intel/status', {
        method: 'GET'
      })

      if (response.success && response.status) {
        threatIntelStatus.value = response.status
        threatIntelConfigured.value = response.status.configured
        return response.status.configured
      }

      threatIntelConfigured.value = false
      return false
    } catch (error) {
      console.error('[ThreatIntel] Failed to check status:', error)
      threatIntelConfigured.value = false
      return false
    } finally {
      isCheckingStatus.value = false
    }
  }

  /**
   * Get current threat intel settings
   */
  const getSettings = async (): Promise<ThreatIntelSettings | null> => {
    if (isLoadingSettings.value) {
      return threatIntelSettings.value
    }

    isLoadingSettings.value = true
    try {
      const response = await apiRequest('/api/v1/admin/threat-intel/settings', {
        method: 'GET'
      })

      if (response.success && response.settings) {
        threatIntelSettings.value = response.settings
        return response.settings
      }

      return null
    } catch (error) {
      console.error('[ThreatIntel] Failed to get settings:', error)
      return null
    } finally {
      isLoadingSettings.value = false
    }
  }

  /**
   * Update threat intel settings (API keys and enabled states)
   */
  const updateSettings = async (settings: ThreatIntelSettingsUpdate): Promise<boolean> => {
    try {
      const response = await apiRequest('/api/v1/admin/threat-intel/settings', {
        method: 'PUT',
        body: JSON.stringify(settings)
      })

      if (response.success && response.settings) {
        threatIntelSettings.value = response.settings
        // Re-check status after settings update
        await checkThreatIntelStatus()
        return true
      }

      return false
    } catch (error) {
      console.error('[ThreatIntel] Failed to update settings:', error)
      return false
    }
  }

  /**
   * Lookup threat intelligence for a single IP address
   * Uses client-side cache and deduplicates concurrent requests
   */
  const lookupIP = async (ip: string, skipCache: boolean = false): Promise<ThreatIntelResult | null> => {
    if (!ip) return null

    // Check client-side cache first (unless skipping)
    if (!skipCache && lookupCache.has(ip)) {
      const cached = lookupCache.get(ip)!
      // Check if cache is still valid (5 minutes client-side)
      const cacheAge = Date.now() - new Date(cached.queried_at).getTime()
      if (cacheAge < 5 * 60 * 1000) {
        return cached
      }
      lookupCache.delete(ip)
    }

    // Check for pending lookup (deduplication)
    if (pendingLookups.has(ip)) {
      return pendingLookups.get(ip)!
    }

    // Create the lookup promise
    const lookupPromise = (async (): Promise<ThreatIntelResult | null> => {
      try {
        const response = await apiRequest(`/api/v1/admin/threat-intel/lookup?ip=${encodeURIComponent(ip)}`, {
          method: 'GET'
        })

        if (response.success && response.data) {
          const result: ThreatIntelResult = response.data
          // Cache the result client-side
          lookupCache.set(ip, result)
          return result
        }

        // Handle "not configured" response
        if (response.is_configured === false) {
          threatIntelConfigured.value = false
        }

        return null
      } catch (error) {
        console.error(`[ThreatIntel] Failed to lookup IP ${ip}:`, error)
        return null
      } finally {
        pendingLookups.delete(ip)
      }
    })()

    pendingLookups.set(ip, lookupPromise)
    return lookupPromise
  }

  /**
   * Batch lookup threat intelligence for multiple IPs
   * Uses efficient bulk API with parallelized backend lookups
   */
  const batchLookupIPs = async (ips: string[]): Promise<Map<string, ThreatIntelResult>> => {
    const results = new Map<string, ThreatIntelResult>()

    if (!ips || ips.length === 0) {
      return results
    }

    // Filter out cached IPs and deduplicate
    const uniqueIPs = [...new Set(ips)]
    const uncachedIPs = uniqueIPs.filter(ip => {
      if (lookupCache.has(ip)) {
        const cached = lookupCache.get(ip)!
        const cacheAge = Date.now() - new Date(cached.queried_at).getTime()
        if (cacheAge < 5 * 60 * 1000) {
          results.set(ip, cached)
          return false
        }
        lookupCache.delete(ip)
      }
      return true
    })

    // If all IPs are cached, return immediately
    if (uncachedIPs.length === 0) {
      return results
    }

    // Batch lookup (30 IPs per request for reasonable response times)
    // Backend supports 100, but external API calls take time
    const batchSize = 30
    for (let i = 0; i < uncachedIPs.length; i += batchSize) {
      const batch = uncachedIPs.slice(i, i + batchSize)

      try {
        const response = await apiRequest('/api/v1/admin/threat-intel/batch-lookup', {
          method: 'POST',
          body: JSON.stringify({ ips: batch })
        })

        if (response.success && response.results) {
          Object.entries(response.results).forEach(([ip, data]) => {
            const tiResult = data as ThreatIntelResult
            lookupCache.set(ip, tiResult)
            results.set(ip, tiResult)
          })
        }

        // Log statistics
        if (response.from_cache !== undefined || response.from_api !== undefined) {
          console.log(`[ThreatIntel] Bulk lookup: ${response.from_cache || 0} from cache, ${response.from_api || 0} from API, ${response.skipped || 0} skipped`)
        }
      } catch (error) {
        console.error('[ThreatIntel] Batch lookup failed:', error)
      }
    }

    return results
  }

  /**
   * Preload threat intel for a list of ban decisions
   * Extracts IPs and fetches all in one bulk request
   */
  const preloadBanListIPs = async (decisions: Array<{ ip_address?: string; cidr_range?: string }>): Promise<{
    loaded: number
    fromCache: number
    fromApi: number
  }> => {
    // Extract unique public IPs from decisions
    const ips = decisions
      .map(d => d.ip_address || d.cidr_range?.split('/')[0])
      .filter((ip): ip is string => {
        if (!ip) return false
        // Skip private IPs
        if (ip.startsWith('10.') || ip.startsWith('192.168.') || ip.startsWith('172.')) return false
        // Skip localhost
        if (ip === '127.0.0.1' || ip === '::1') return false
        return true
      })

    if (ips.length === 0) {
      return { loaded: 0, fromCache: 0, fromApi: 0 }
    }

    console.log(`[ThreatIntel] Preloading ${ips.length} ban list IPs...`)

    const results = await batchLookupIPs(ips)

    // Count cached vs fresh
    let fromCache = 0
    let fromApi = 0
    results.forEach(result => {
      if (result.cached) {
        fromCache++
      } else {
        fromApi++
      }
    })

    console.log(`[ThreatIntel] Preload complete: ${results.size} loaded (${fromCache} cached, ${fromApi} fresh)`)

    return {
      loaded: results.size,
      fromCache,
      fromApi
    }
  }

  /**
   * Get cached result for an IP (for instant display after preload)
   */
  const getCachedResult = (ip: string): ThreatIntelResult | null => {
    if (lookupCache.has(ip)) {
      const cached = lookupCache.get(ip)!
      const cacheAge = Date.now() - new Date(cached.queried_at).getTime()
      if (cacheAge < 5 * 60 * 1000) {
        return cached
      }
    }
    return null
  }

  /**
   * Test threat intel API connectivity
   */
  const testConnection = async (): Promise<{
    success: boolean
    test_ip: string
    risk_score?: number
    risk_level?: string
    service_results?: Record<string, { success: boolean; data?: unknown }>
    error?: string
  }> => {
    try {
      const response = await apiRequest('/api/v1/admin/threat-intel/test', {
        method: 'POST'
      })

      return response
    } catch (error) {
      console.error('[ThreatIntel] Connection test failed:', error)
      return {
        success: false,
        test_ip: '8.8.8.8',
        error: String(error)
      }
    }
  }

  /**
   * Clear server-side threat intel cache
   */
  const clearServerCache = async (): Promise<boolean> => {
    try {
      const response = await apiRequest('/api/v1/admin/threat-intel/cache', {
        method: 'DELETE'
      })

      if (response.success) {
        // Also clear client-side cache
        lookupCache.clear()
        return true
      }

      return false
    } catch (error) {
      console.error('[ThreatIntel] Failed to clear cache:', error)
      return false
    }
  }

  /**
   * Clear client-side lookup cache only
   */
  const clearClientCache = () => {
    lookupCache.clear()
  }

  // ============================================================================
  // Risk Level Helpers
  // ============================================================================

  /**
   * Get CSS class for risk level badge styling
   */
  const getRiskLevelClass = (riskLevel: string): string => {
    switch (riskLevel) {
      case 'critical':
        return 'bg-error-100 text-error-800 dark:bg-error-900/30 dark:text-error-400'
      case 'high':
        return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
      case 'medium':
        return 'bg-warning-100 text-warning-800 dark:bg-warning-900/30 dark:text-warning-400'
      case 'low':
        return 'bg-success-100 text-success-800 dark:bg-success-900/30 dark:text-success-400'
      default:
        return 'bg-secondary-100 text-secondary-800 dark:bg-secondary-900/30 dark:text-secondary-400'
    }
  }

  /**
   * Get icon name for risk level
   */
  const getRiskLevelIcon = (riskLevel: string): string => {
    switch (riskLevel) {
      case 'critical':
        return 'ExclamationTriangleIcon'
      case 'high':
        return 'ExclamationCircleIcon'
      case 'medium':
        return 'InformationCircleIcon'
      case 'low':
        return 'CheckCircleIcon'
      default:
        return 'QuestionMarkCircleIcon'
    }
  }

  /**
   * Format risk score as percentage string
   */
  const formatRiskScore = (score: number): string => {
    return `${Math.round(score)}%`
  }

  /**
   * Get human-readable risk level label
   */
  const getRiskLevelLabel = (riskLevel: string): string => {
    switch (riskLevel) {
      case 'critical':
        return 'Critical Risk'
      case 'high':
        return 'High Risk'
      case 'medium':
        return 'Medium Risk'
      case 'low':
        return 'Low Risk'
      default:
        return 'Unknown'
    }
  }

  // ============================================================================
  // Service Status Helpers
  // ============================================================================

  /**
   * Get number of enabled services
   */
  const getEnabledServicesCount = computed((): number => {
    if (!threatIntelStatus.value) return 0
    return threatIntelStatus.value.enabled_services?.length || 0
  })

  /**
   * Check if at least one service is configured
   */
  const hasAnyServiceConfigured = computed((): boolean => {
    if (!threatIntelSettings.value) return false
    return (
      threatIntelSettings.value.abuseipdb_configured ||
      threatIntelSettings.value.greynoise_configured ||
      threatIntelSettings.value.otx_configured
    )
  })

  // ============================================================================
  // Return Public API
  // ============================================================================

  return {
    // State
    threatIntelConfigured: computed(() => threatIntelConfigured.value),
    threatIntelSettings: computed(() => threatIntelSettings.value),
    threatIntelStatus: computed(() => threatIntelStatus.value),
    isCheckingStatus: computed(() => isCheckingStatus.value),
    isLoadingSettings: computed(() => isLoadingSettings.value),

    // Computed
    getEnabledServicesCount,
    hasAnyServiceConfigured,

    // API Methods
    checkThreatIntelStatus,
    getSettings,
    updateSettings,
    lookupIP,
    batchLookupIPs,
    preloadBanListIPs,
    getCachedResult,
    testConnection,
    clearServerCache,
    clearClientCache,

    // Helper Methods
    getRiskLevelClass,
    getRiskLevelIcon,
    formatRiskScore,
    getRiskLevelLabel
  }
}
