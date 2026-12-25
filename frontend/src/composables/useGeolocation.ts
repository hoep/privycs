import { tr } from '@/i18n'
import { ref, computed } from 'vue'
import { apiRequest } from '@/config/api'

interface GeolocationData {
  ip: string
  country: string
  country_code: string
  city: string
  latitude: number
  longitude: number
  asn?: string
  organization?: string
}

interface GeolocationStatus {
  installed: boolean
  version: string
  last_update: string
  file_size: number
}

// Global state for geolocation availability
const geolocationAvailable = ref<boolean>(false)
const geolocationStatus = ref<GeolocationStatus | null>(null)
const isCheckingStatus = ref<boolean>(false)

// Cache for IP lookups
const lookupCache = new Map<string, GeolocationData>()

export function useGeolocation() {
  /**
   * Check if geolocation database is installed and available
   */
  const checkGeolocationStatus = async (): Promise<boolean> => {
    if (isCheckingStatus.value) {
      return geolocationAvailable.value
    }

    isCheckingStatus.value = true
    try {
      const response = await apiRequest('/api/v1/admin/geolocation/status', {
        method: 'GET'
      })

      if (response.success && response.status) {
        geolocationStatus.value = response.status
        geolocationAvailable.value = response.status.installed
        return response.status.installed
      }

      geolocationAvailable.value = false
      return false
    } catch (error) {
      console.error('[Geolocation] Failed to check status:', error)
      geolocationAvailable.value = false
      return false
    } finally {
      isCheckingStatus.value = false
    }
  }

  /**
   * Lookup geolocation for a single IP address
   */
  const lookupIP = async (ip: string): Promise<GeolocationData | null> => {
    if (!ip) return null

    // Check cache first
    if (lookupCache.has(ip)) {
      return lookupCache.get(ip)!
    }

    // Check if geolocation is available
    if (!geolocationAvailable.value) {
      await checkGeolocationStatus()
      if (!geolocationAvailable.value) {
        return null
      }
    }

    try {
      const response = await apiRequest(`/api/v1/geolocation/lookup?ip=${encodeURIComponent(ip)}`, {
        method: 'GET'
      })

      if (response.success && response.data) {
        const data: GeolocationData = response.data
        // Cache the result
        lookupCache.set(ip, data)
        return data
      }

      return null
    } catch (error) {
      console.error(`[Geolocation] Failed to lookup IP ${ip}:`, error)
      return null
    }
  }

  /**
   * Batch lookup geolocation for multiple IPs
   */
  const batchLookupIPs = async (ips: string[]): Promise<Map<string, GeolocationData>> => {
    const results = new Map<string, GeolocationData>()

    if (!ips || ips.length === 0) {
      return results
    }

    // Filter out cached IPs
    const uncachedIPs = ips.filter(ip => !lookupCache.has(ip))

    // Add cached results
    ips.forEach(ip => {
      if (lookupCache.has(ip)) {
        results.set(ip, lookupCache.get(ip)!)
      }
    })

    // If all IPs are cached, return immediately
    if (uncachedIPs.length === 0) {
      return results
    }

    // Check if geolocation is available
    if (!geolocationAvailable.value) {
      await checkGeolocationStatus()
      if (!geolocationAvailable.value) {
        return results
      }
    }

    try {
      const response = await apiRequest('/api/v1/geolocation/batch-lookup', {
        method: 'POST',
        body: JSON.stringify({ ips: uncachedIPs })
      })

      if (response.success && response.results) {
        Object.entries(response.results).forEach(([ip, data]) => {
          const geoData = data as GeolocationData
          // Cache the result
          lookupCache.set(ip, geoData)
          results.set(ip, geoData)
        })
      }
    } catch (error) {
      console.error('[Geolocation] Batch lookup failed:', error)
    }

    return results
  }

  /**
   * Get country flag emoji from country code
   */
  const getCountryFlag = (countryCode: string | undefined): string => {
    if (!countryCode || countryCode === 'XX' || countryCode.length !== 2) {
      return '🏳️' // White flag for unknown
    }

    // Convert country code to flag emoji
    // Each character is offset by 127397 from its uppercase ASCII value
    const codePoints = countryCode
      .toUpperCase()
      .split('')
      .map(char => 127397 + char.charCodeAt(0))

    const flag = String.fromCodePoint(...codePoints)
    return flag
  }

  /**
   * Get country name with flag
   */
  const getCountryWithFlag = (geoData: GeolocationData | null): string => {
    if (!geoData) {
      return tr('🏳️ Unknown')
    }

    const flag = getCountryFlag(geoData.country_code)
    return `${flag} ${geoData.country}`
  }

  /**
   * Clear lookup cache
   */
  const clearCache = () => {
    lookupCache.clear()
  }

  return {
    // State
    geolocationAvailable: computed(() => geolocationAvailable.value),
    geolocationStatus: computed(() => geolocationStatus.value),
    isCheckingStatus: computed(() => isCheckingStatus.value),

    // Methods
    checkGeolocationStatus,
    lookupIP,
    batchLookupIPs,
    getCountryFlag,
    getCountryWithFlag,
    clearCache
  }
}
