import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import sslConfigAPI from './sslConfigApi'

// sslConfigApi.js imports { buildApiUrl, apiRequest } from '@/config/api.js'
// (with the .js extension) -- mock that exact specifier.
vi.mock('@/config/api.js', () => ({
  apiRequest: vi.fn(),
  buildApiUrl: vi.fn((p) => `https://gw.test${p}`)
}))

import { apiRequest, buildApiUrl } from '@/config/api.js'

const BASE = '/api/v1/ssl'

describe('sslConfigApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('configuration management', () => {
    it('getConfiguration GETs config for a domain', async () => {
      apiRequest.mockResolvedValue({ id: 1 })
      const res = await sslConfigAPI.getConfiguration('example.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config/example.com`, { method: 'GET' })
      expect(res).toEqual({ id: 1 })
    })

    it('getConfiguration defaults the domain to the served host (never a hardcoded domain)', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.getConfiguration()
      // Default is window.location.hostname (the FQDN the cert is provisioned for);
      // under jsdom that is 'localhost'. The old hardcoded 'privycs.com' default is gone.
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config/localhost`, { method: 'GET' })
    })

    it('getConfiguration returns null on 404', async () => {
      apiRequest.mockRejectedValue({ status: 404 })
      const res = await sslConfigAPI.getConfiguration('x.com')
      expect(res).toBeNull()
    })

    it('getConfiguration rethrows non-404 errors', async () => {
      apiRequest.mockRejectedValue({ status: 500, message: 'oops' })
      await expect(sslConfigAPI.getConfiguration('x.com')).rejects.toEqual({ status: 500, message: 'oops' })
    })

    it('saveConfiguration POSTs config', async () => {
      apiRequest.mockResolvedValue({ ok: true })
      const config = { domain: 'x.com', provider: 'cloudflare' }
      await sslConfigAPI.saveConfiguration(config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config`, { method: 'POST', data: config })
    })

    it('saveConfiguration wraps errors with a friendly message', async () => {
      apiRequest.mockRejectedValue(new Error('boom'))
      await expect(sslConfigAPI.saveConfiguration({})).rejects.toThrow(
        'Failed to save SSL configuration: boom'
      )
    })

    it('updateConfiguration PUTs config for a domain', async () => {
      apiRequest.mockResolvedValue({})
      const config = { provider: 'route53' }
      await sslConfigAPI.updateConfiguration('x.com', config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config/x.com`, { method: 'PUT', data: config })
    })

    it('testConfiguration POSTs to the test endpoint', async () => {
      apiRequest.mockResolvedValue({})
      const config = { provider: 'manual' }
      await sslConfigAPI.testConfiguration(config)
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/config/test`, { method: 'POST', data: config })
    })
  })

  describe('certificate management', () => {
    it('getCertificateStatus returns null on 404', async () => {
      apiRequest.mockRejectedValue({ status: 404 })
      const res = await sslConfigAPI.getCertificateStatus('x.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/certificate/x.com/status`, { method: 'GET' })
      expect(res).toBeNull()
    })

    it('generateCertificate POSTs default force/dryRun flags merged with options', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.generateCertificate('x.com', { force: true, email: 'a@b.com' })
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/certificate/x.com/generate`, {
        method: 'POST',
        data: { force: true, dryRun: false, email: 'a@b.com' }
      })
    })

    it('renewCertificate POSTs default flags', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.renewCertificate('x.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/certificate/x.com/renew`, {
        method: 'POST',
        data: { force: false, dryRun: false }
      })
    })

    it('deployCertificate applies deployment defaults', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.deployCertificate('x.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/certificate/x.com/deploy`, {
        method: 'POST',
        data: {
          targetServices: ['gateway', 'agent'],
          hotReload: true,
          createBackup: true
        }
      })
    })

    it('deployCertificate honours explicit overrides', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.deployCertificate('x.com', {
        targetServices: ['gateway'],
        hotReload: false,
        createBackup: false
      })
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/certificate/x.com/deploy`, {
        method: 'POST',
        data: { targetServices: ['gateway'], hotReload: false, createBackup: false }
      })
    })
  })

  describe('exportCertificate (blob via fetch)', () => {
    let originalFetch
    beforeEach(() => {
      originalFetch = global.fetch
      window.localStorage.setItem('auth-token', 'jwt-token')
    })
    afterEach(() => {
      global.fetch = originalFetch
      window.localStorage.removeItem('auth-token')
    })

    it('fetches the built export URL with bearer token and returns a blob', async () => {
      const blob = new Blob(['cert'])
      global.fetch = vi.fn().mockResolvedValue({ ok: true, blob: vi.fn().mockResolvedValue(blob) })
      const res = await sslConfigAPI.exportCertificate('x.com', 'p12')
      expect(buildApiUrl).toHaveBeenCalledWith(`${BASE}/certificate/x.com/export?format=p12`)
      expect(global.fetch).toHaveBeenCalledWith(
        `https://gw.test${BASE}/certificate/x.com/export?format=p12`,
        expect.objectContaining({ method: 'GET', headers: { Authorization: 'Bearer jwt-token' } })
      )
      expect(res).toBe(blob)
    })

    it('throws a friendly error on non-ok response', async () => {
      global.fetch = vi.fn().mockResolvedValue({ ok: false, status: 500, statusText: 'Server Error' })
      await expect(sslConfigAPI.exportCertificate('x.com')).rejects.toThrow('Certificate export failed')
    })
  })

  describe('services, logs, health', () => {
    it('getServiceStatus GETs service status', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.getServiceStatus('x.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/services/x.com/status`, { method: 'GET' })
    })

    it('reloadServices POSTs services with default forceRestart', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.reloadServices(['gateway'])
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/services/reload`, {
        method: 'POST',
        data: { services: ['gateway'], forceRestart: false }
      })
    })

    it('getDeploymentLogs forwards pagination/filter params', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.getDeploymentLogs('x.com', { limit: 10, level: 'error', operation: 'renewal' })
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/logs/x.com`, {
        method: 'GET',
        params: {
          limit: 10,
          offset: 0,
          level: 'error',
          operation: 'renewal',
          startDate: undefined,
          endDate: undefined
        }
      })
    })

    it('clearDeploymentLogs DELETEs with olderThan', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.clearDeploymentLogs('x.com', '2026-01-01')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/logs/x.com`, {
        method: 'DELETE',
        data: { olderThan: '2026-01-01' }
      })
    })

    it('runHealthCheck POSTs to the check endpoint', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.runHealthCheck('x.com')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/health/x.com/check`, { method: 'POST' })
    })

    it('getHealthMetrics passes the timeRange param', async () => {
      apiRequest.mockResolvedValue({})
      await sslConfigAPI.getHealthMetrics('x.com', '7d')
      expect(apiRequest).toHaveBeenCalledWith(`${BASE}/health/x.com/metrics`, {
        method: 'GET',
        params: { timeRange: '7d' }
      })
    })
  })

  describe('pure utility methods', () => {
    it('validateDomain accepts valid domains and rejects invalid ones', () => {
      expect(sslConfigAPI.validateDomain('example.com')).toBe(true)
      expect(sslConfigAPI.validateDomain('sub.example.co.uk')).toBe(true)
      expect(sslConfigAPI.validateDomain('-bad.com')).toBe(false)
      expect(sslConfigAPI.validateDomain('not a domain')).toBe(false)
    })

    it('validateEmail accepts valid and rejects invalid', () => {
      expect(sslConfigAPI.validateEmail('a@b.com')).toBe(true)
      expect(sslConfigAPI.validateEmail('bad-email')).toBe(false)
    })

    it('getCertificateStatusColor maps statuses with gray fallback', () => {
      expect(sslConfigAPI.getCertificateStatusColor('valid')).toBe('green')
      expect(sslConfigAPI.getCertificateStatusColor('invalid')).toBe('red')
      expect(sslConfigAPI.getCertificateStatusColor('mystery')).toBe('gray')
    })

    it('formatCertificateExpiry handles all branches', () => {
      expect(sslConfigAPI.formatCertificateExpiry(null)).toBe('Unknown')
      expect(sslConfigAPI.formatCertificateExpiry(undefined)).toBe('Unknown')
      expect(sslConfigAPI.formatCertificateExpiry(-3)).toBe('Expired 3 days ago')
      expect(sslConfigAPI.formatCertificateExpiry(0)).toBe('Expires today')
      expect(sslConfigAPI.formatCertificateExpiry(1)).toBe('Expires tomorrow')
      expect(sslConfigAPI.formatCertificateExpiry(10)).toBe('Expires in 10 days')
    })

    it('getDNSProviderTemplate returns provider config with manual fallback', () => {
      expect(sslConfigAPI.getDNSProviderTemplate('cloudflare').fields).toEqual(['cloudflare_token'])
      expect(sslConfigAPI.getDNSProviderTemplate('route53').fields).toContain('aws_region')
      const fallback = sslConfigAPI.getDNSProviderTemplate('unknown')
      expect(fallback.fields).toEqual([])
      expect(fallback.helpUrl).toBeNull()
    })
  })
})
