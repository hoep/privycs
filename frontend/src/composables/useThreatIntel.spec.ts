import { describe, it, expect, vi, beforeEach } from 'vitest'

// apiRequest is mocked so the composable's network methods resolve from a stub.
const apiRequest = vi.fn()
vi.mock('@/config/api', () => ({ apiRequest: (...args: unknown[]) => apiRequest(...args) }))

import { useThreatIntel } from './useThreatIntel'

const freshResult = (ip: string, extra: Record<string, unknown> = {}) => ({
  ip,
  risk_score: 10,
  risk_level: 'low',
  threat_summary: '',
  queried_at: new Date().toISOString(),
  cached: false,
  abuseipdb_queried: false,
  greynoise_queried: false,
  otx_queried: false,
  ...extra,
})

describe('useThreatIntel pure helpers', () => {
  const ti = useThreatIntel()

  it('getRiskLevelClass returns distinct classes per level', () => {
    expect(ti.getRiskLevelClass('critical')).toContain('bg-error-100')
    expect(ti.getRiskLevelClass('high')).toContain('bg-warning-100')
    expect(ti.getRiskLevelClass('low')).toContain('bg-success-100')
    expect(ti.getRiskLevelClass('unknown')).toContain('bg-secondary-100')
  })

  it('getRiskLevelIcon maps each level to an icon name', () => {
    expect(ti.getRiskLevelIcon('critical')).toBe('ExclamationTriangleIcon')
    expect(ti.getRiskLevelIcon('high')).toBe('ExclamationCircleIcon')
    expect(ti.getRiskLevelIcon('low')).toBe('CheckCircleIcon')
    expect(ti.getRiskLevelIcon('???')).toBe('QuestionMarkCircleIcon')
  })

  it('formatRiskScore rounds to a whole percent', () => {
    expect(ti.formatRiskScore(72.4)).toBe('72%')
    expect(ti.formatRiskScore(72.6)).toBe('73%')
  })

  it('getRiskLevelLabel produces human labels', () => {
    expect(ti.getRiskLevelLabel('critical')).toBe('Critical Risk')
    expect(ti.getRiskLevelLabel('low')).toBe('Low Risk')
    expect(ti.getRiskLevelLabel('xyz')).toBe('Unknown')
  })
})

describe('useThreatIntel status/settings', () => {
  beforeEach(() => {
    apiRequest.mockReset()
  })

  it('checkThreatIntelStatus stores status and reports configured', async () => {
    apiRequest.mockResolvedValueOnce({
      success: true,
      status: { configured: true, enabled_services: ['abuseipdb', 'otx'], cache_size: 0, rate_limits: {} },
    })
    const ti = useThreatIntel()
    const configured = await ti.checkThreatIntelStatus()
    expect(configured).toBe(true)
    expect(ti.threatIntelConfigured.value).toBe(true)
    expect(ti.getEnabledServicesCount.value).toBe(2)
  })

  it('checkThreatIntelStatus returns false on a thrown error', async () => {
    apiRequest.mockRejectedValueOnce(new Error('boom'))
    const ti = useThreatIntel()
    const configured = await ti.checkThreatIntelStatus()
    expect(configured).toBe(false)
    expect(ti.threatIntelConfigured.value).toBe(false)
  })

  it('getSettings stores settings and drives hasAnyServiceConfigured', async () => {
    apiRequest.mockResolvedValueOnce({
      success: true,
      settings: {
        abuseipdb_enabled: true,
        abuseipdb_configured: true,
        greynoise_enabled: false,
        greynoise_configured: false,
        otx_enabled: false,
        otx_configured: false,
        cache_ttl_hours: 24,
      },
    })
    const ti = useThreatIntel()
    const settings = await ti.getSettings()
    expect(settings?.cache_ttl_hours).toBe(24)
    expect(ti.hasAnyServiceConfigured.value).toBe(true)
  })
})

describe('useThreatIntel lookup + cache', () => {
  beforeEach(() => {
    apiRequest.mockReset()
    // Clear the module-level client cache between tests.
    useThreatIntel().clearClientCache()
  })

  it('lookupIP returns null for a falsy IP without calling the API', async () => {
    const ti = useThreatIntel()
    const result = await ti.lookupIP('')
    expect(result).toBeNull()
    expect(apiRequest).not.toHaveBeenCalled()
  })

  it('lookupIP fetches, caches, and serves a second call from cache', async () => {
    apiRequest.mockResolvedValueOnce({ success: true, data: freshResult('1.2.3.4') })
    const ti = useThreatIntel()

    const first = await ti.lookupIP('1.2.3.4')
    expect(first?.ip).toBe('1.2.3.4')
    expect(apiRequest).toHaveBeenCalledTimes(1)

    // Second call hits the client cache (no new request).
    const second = await ti.lookupIP('1.2.3.4')
    expect(second?.ip).toBe('1.2.3.4')
    expect(apiRequest).toHaveBeenCalledTimes(1)

    // getCachedResult returns the same cached entry.
    expect(ti.getCachedResult('1.2.3.4')?.ip).toBe('1.2.3.4')
  })

  it('lookupIP passes the failure on and asks again next time', async () => {
    apiRequest.mockRejectedValueOnce(new Error('net down'))
    const ti = useThreatIntel()
    await expect(ti.lookupIP('9.9.9.9')).rejects.toThrow('net down')
    const answer = { ip: '9.9.9.9', queried_at: new Date().toISOString() }
    apiRequest.mockResolvedValueOnce({ success: true, data: { ...answer, service_errors: { otx: 'timeout' } } })
    expect((await ti.lookupIP('9.9.9.9'))?.service_errors).toEqual({ otx: 'timeout' })
    // incomplete, so it is not kept
    apiRequest.mockResolvedValueOnce({ success: true, data: answer })
    expect((await ti.lookupIP('9.9.9.9'))?.service_errors).toBeUndefined()
  })

  it('batchLookupIPs returns empty for no input and de-duplicates IPs', async () => {
    const ti = useThreatIntel()
    expect((await ti.batchLookupIPs([])).size).toBe(0)

    apiRequest.mockResolvedValueOnce({
      success: true,
      results: { '5.5.5.5': freshResult('5.5.5.5') },
    })
    const map = await ti.batchLookupIPs(['5.5.5.5', '5.5.5.5'])
    expect(map.get('5.5.5.5')?.ip).toBe('5.5.5.5')
    // One batch request despite the duplicate.
    expect(apiRequest).toHaveBeenCalledTimes(1)
  })

  it('preloadBanListIPs filters out private and localhost addresses', async () => {
    const ti = useThreatIntel()
    apiRequest.mockResolvedValueOnce({
      success: true,
      results: { '8.8.8.8': freshResult('8.8.8.8', { cached: true }) },
    })
    const stats = await ti.preloadBanListIPs([
      { ip_address: '10.0.0.1' }, // private -> skipped
      { ip_address: '192.168.1.1' }, // private -> skipped
      { ip_address: '127.0.0.1' }, // localhost -> skipped
      { ip_address: '8.8.8.8' }, // public -> looked up
    ])
    expect(stats.loaded).toBe(1)
    expect(stats.fromCache).toBe(1)
    // Only one public IP made it into the batch request.
    expect(apiRequest).toHaveBeenCalledTimes(1)
  })

  it('preloadBanListIPs returns zeros when nothing is public', async () => {
    const ti = useThreatIntel()
    const stats = await ti.preloadBanListIPs([{ ip_address: '10.0.0.5' }])
    expect(stats).toEqual({ loaded: 0, fromCache: 0, fromApi: 0 })
    expect(apiRequest).not.toHaveBeenCalled()
  })
})
