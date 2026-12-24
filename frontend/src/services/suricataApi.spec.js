// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  getSuricataStatus,
  installSuricata,
  controlSuricataService,
  getSuricataAlerts,
  getSuricataStatistics,
  updateSuricataConfig,
  reloadSuricataRules,
  connectToInstallProgress,
  validateCIDR,
  validateDuration,
  formatSeverity,
  formatCategory
} from './suricataApi'

// Mock apiRequest. The path here MUST match the import path used by
// suricataApi.js -- it uses '@/config/api' (no '.js' extension) so
// the mock factory targets the same module specifier.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

// Endpoints all live under /api/v1/admin/suricata (per API_BASE in
// suricataApi.js). Tests assert the admin-prefixed URL.
const API_BASE = '/api/v1/admin/suricata'

describe('suricataApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getSuricataStatus', () => {
    it('should fetch Suricata status for an agent', async () => {
      const mockResponse = { status: 'success', data: { installed: true } }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getSuricataStatus('agent-123')

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/status`, {
        method: 'GET',
        params: { agent_id: 'agent-123' }
      })
      expect(result).toEqual(mockResponse)
    })

    it('should throw when agentId is missing', async () => {
      await expect(getSuricataStatus()).rejects.toThrow('Agent ID is required')
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))
      await expect(getSuricataStatus('agent-123')).rejects.toThrow('Network error')
    })
  })

  describe('installSuricata', () => {
    it('should install Suricata with valid configuration', async () => {
      const config = { interface: 'eth0', home_net: '10.8.0.0/24', mode: 'ids' }
      const mockResponse = { status: 'success', data: { session_id: 'session-123' } }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await installSuricata('agent-123', config)

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/install`, {
        method: 'POST',
        data: {
          agent_id: 'agent-123',
          interface: 'eth0',
          home_net: '10.8.0.0/24',
          mode: 'ids'
        }
      })
      expect(result).toEqual(mockResponse)
    })

    it('should default mode to ids when omitted', async () => {
      apiRequest.mockResolvedValue({ status: 'success' })

      await installSuricata('agent-123', { interface: 'eth0', home_net: '10.8.0.0/24' })

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/install`,
        expect.objectContaining({ data: expect.objectContaining({ mode: 'ids' }) })
      )
    })

    it('should throw error for missing interface', async () => {
      await expect(
        installSuricata('agent-123', { interface: '', home_net: '10.8.0.0/24', mode: 'ids' })
      ).rejects.toThrow('Interface is required')
    })

    it('should throw error for missing home_net', async () => {
      await expect(
        installSuricata('agent-123', { interface: 'eth0' })
      ).rejects.toThrow('Home network CIDR is required')
    })

    it('should throw error for invalid CIDR', async () => {
      await expect(
        installSuricata('agent-123', { interface: 'eth0', home_net: 'invalid-cidr', mode: 'ids' })
      ).rejects.toThrow('Invalid CIDR format for home_net')
    })

    it('should throw error for invalid mode', async () => {
      await expect(
        installSuricata('agent-123', { interface: 'eth0', home_net: '10.8.0.0/24', mode: 'invalid' })
      ).rejects.toThrow('Mode must be "ids" or "ips"')
    })
  })

  describe('controlSuricataService', () => {
    it.each([['start'], ['stop'], ['restart']])(
      'should POST to /%s with agent_id in body',
      async (action) => {
        apiRequest.mockResolvedValue({ status: 'success' })

        await controlSuricataService('agent-123', action)

        expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/${action}`, {
          method: 'POST',
          data: { agent_id: 'agent-123' }
        })
      }
    )

    it('should throw error for invalid action', async () => {
      await expect(controlSuricataService('agent-123', 'invalid')).rejects.toThrow(
        'Action must be "start", "stop", or "restart"'
      )
    })

    it('should throw when agentId is missing', async () => {
      await expect(controlSuricataService('', 'start')).rejects.toThrow('Agent ID is required')
    })
  })

  describe('getSuricataAlerts', () => {
    it('should fetch alerts with default pagination', async () => {
      apiRequest.mockResolvedValue({ status: 'success', data: { alerts: [] } })

      await getSuricataAlerts('agent-123')

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/alerts`, {
        method: 'GET',
        params: { agent_id: 'agent-123', limit: 100, offset: 0 }
      })
    })

    it('should pass severity / category / time_range / pagination filters', async () => {
      apiRequest.mockResolvedValue({ status: 'success', data: { alerts: [] } })

      await getSuricataAlerts('agent-123', {
        severity: 'critical',
        category: 'malware',
        time_range: '24h',
        limit: 50,
        offset: 100
      })

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/alerts`, {
        method: 'GET',
        params: {
          agent_id: 'agent-123',
          severity: 'critical',
          category: 'malware',
          time_range: '24h',
          limit: 50,
          offset: 100
        }
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(getSuricataAlerts()).rejects.toThrow('Agent ID is required')
    })
  })

  describe('getSuricataStatistics', () => {
    it('should fetch statistics for time range', async () => {
      apiRequest.mockResolvedValue({ status: 'success', data: { total_alerts: 100 } })

      await getSuricataStatistics('agent-123', '24h')

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/statistics`, {
        method: 'GET',
        params: { agent_id: 'agent-123', time_range: '24h' }
      })
    })

    it('should default time range to 24h', async () => {
      apiRequest.mockResolvedValue({ status: 'success' })

      await getSuricataStatistics('agent-123')

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/statistics`,
        expect.objectContaining({ params: expect.objectContaining({ time_range: '24h' }) })
      )
    })

    it('should reject invalid time ranges', async () => {
      await expect(getSuricataStatistics('agent-123', 'forever')).rejects.toThrow('Invalid time range')
    })
  })

  describe('updateSuricataConfig', () => {
    it('should POST configuration with agent_id', async () => {
      apiRequest.mockResolvedValue({ status: 'success' })
      const config = {
        auto_ban_enabled: true,
        auto_ban_critical: true,
        ban_duration_critical: '48h'
      }

      await updateSuricataConfig('agent-123', config)

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/config`, {
        method: 'POST',
        data: { agent_id: 'agent-123', ...config }
      })
    })

    it.each([
      'ban_duration_critical',
      'ban_duration_high',
      'ban_duration_medium',
      'ban_duration_low'
    ])('should validate %s format', async (field) => {
      await expect(updateSuricataConfig('agent-123', { [field]: 'invalid' })).rejects.toThrow(
        'invalid is not a duration'
      )
    })

    it('sends days as hours, which is what the gateway understands', async () => {
      apiRequest.mockResolvedValue({ status: 'success' })
      const config = { ban_duration_high: '7d', ban_duration_low: '30m' }
      await updateSuricataConfig('agent-123', config)
      expect(apiRequest.mock.calls[0][1].data).toEqual({ agent_id: 'agent-123', ban_duration_high: '168h', ban_duration_low: '30m' })
      expect(config.ban_duration_high).toBe('7d')
    })
  })

  describe('reloadSuricataRules', () => {
    it('should POST to /reload-rules with agent_id', async () => {
      apiRequest.mockResolvedValue({ status: 'success' })

      await reloadSuricataRules('agent-123')

      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/reload-rules`, {
        method: 'POST',
        data: { agent_id: 'agent-123' }
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(reloadSuricataRules()).rejects.toThrow('Agent ID is required')
    })
  })

  describe('validateCIDR', () => {
    it('should accept valid CIDRs', () => {
      expect(validateCIDR('10.8.0.0/24')).toBe(true)
      expect(validateCIDR('192.168.1.0/16')).toBe(true)
      expect(validateCIDR('172.16.0.0/12')).toBe(true)
      expect(validateCIDR('0.0.0.0/0')).toBe(true)
      expect(validateCIDR('2001:db8::/32, 10.0.0.0/8')).toBe(true)
    })

    it('should reject malformed CIDRs', () => {
      expect(validateCIDR('10.8.0.0')).toBe(false)        // missing /
      expect(validateCIDR('invalid')).toBe(false)
      expect(validateCIDR('10.8.0.0/33')).toBe(false)     // mask > 32
      expect(validateCIDR('256.0.0.0/24')).toBe(false)    // octet > 255
      expect(validateCIDR('')).toBe(false)
      expect(validateCIDR(null)).toBe(false)
    })

    it('should accept comma/semicolon/newline-separated CIDR lists', () => {
      expect(validateCIDR('10.0.0.0/24,192.168.0.0/16')).toBe(true)
      expect(validateCIDR('10.0.0.0/24;192.168.0.0/16')).toBe(true)
      expect(validateCIDR('10.0.0.0/24\n192.168.0.0/16')).toBe(true)
    })

    it('should reject a list where any element is invalid', () => {
      expect(validateCIDR('10.0.0.0/24,bogus')).toBe(false)
    })
  })

  describe('validateDuration', () => {
    it('should accept valid duration formats', () => {
      expect(validateDuration('24h')).toBe(true)
      expect(validateDuration('48h')).toBe(true)
      expect(validateDuration('1h')).toBe(true)
      expect(validateDuration('30m')).toBe(true)
      expect(validateDuration('60s')).toBe(true)
      expect(validateDuration('7d')).toBe(true)
    })

    it('should reject invalid duration formats', () => {
      expect(validateDuration('invalid')).toBe(false)
      expect(validateDuration('24')).toBe(false)          // missing unit
      expect(validateDuration('h24')).toBe(false)         // wrong order
      expect(validateDuration('')).toBe(false)
      expect(validateDuration(null)).toBe(false)
    })
  })

  describe('formatSeverity', () => {
    it('should return theme-token shape for known severities', () => {
      const critical = formatSeverity('critical')
      expect(critical.label).toBe('Critical')
      expect(critical.bgColor).toBe('bg-error-100')
      expect(critical.textColor).toBe('text-error-800')

      const high = formatSeverity('high')
      expect(high.label).toBe('High')
      expect(high.bgColor).toBe('bg-warning-100')

      const medium = formatSeverity('medium')
      expect(medium.label).toBe('Medium')
      expect(medium.bgColor).toBe('bg-warning-100')

      const low = formatSeverity('low')
      expect(low.label).toBe('Low')
      expect(low.bgColor).toBe('bg-info-100')
    })

    // REGRESSION GUARD: unknown severities fall back to "medium" not
    // "Unknown" -- changing this would surprise the badge UI.
    it('should fall back to the medium entry for unknown severities', () => {
      const unknown = formatSeverity('unknown')
      expect(unknown.label).toBe('Medium')
      expect(unknown.bgColor).toBe('bg-warning-100')
    })
  })

  describe('formatCategory', () => {
    it('should convert kebab-case categories to Title Case', () => {
      expect(formatCategory('web-application-attack')).toBe('Web Application Attack')
      expect(formatCategory('malware')).toBe('Malware')
    })

    it('should return "Unknown" for empty input', () => {
      expect(formatCategory('')).toBe('Unknown')
      expect(formatCategory(null)).toBe('Unknown')
      expect(formatCategory(undefined)).toBe('Unknown')
    })
  })

  describe('connectToInstallProgress', () => {
    let originalWebSocket

    beforeEach(() => {
      originalWebSocket = global.WebSocket
      // Must be a regular function (not arrow) so `new WebSocket(url)`
      // works as a constructor in the SUT.
      global.WebSocket = vi.fn(function MockWebSocket () {
        this.onopen = null
        this.onmessage = null
        this.onerror = null
        this.onclose = null
      })
      // jsdom-environment has window.localStorage; explicit set is safe.
      window.localStorage.setItem('auth-token', 'jwt-test-token')
    })

    afterEach(() => {
      global.WebSocket = originalWebSocket
      window.localStorage.removeItem('auth-token')
    })

    it('should open a WebSocket whose URL contains the session id and NO token', () => {
      connectToInstallProgress('session-123')

      expect(global.WebSocket).toHaveBeenCalledTimes(1)
      const wsUrl = global.WebSocket.mock.calls[0][0]
      expect(wsUrl).toContain('session-123')
      // Auth is the httpOnly cookie sent on the handshake; the JWT must NOT be in the URL.
      expect(wsUrl).not.toContain('token=')
      // Either ws: or wss: depending on test env protocol.
      expect(wsUrl).toMatch(/^wss?:\/\//)
    })

    it('should throw when sessionId is missing', () => {
      expect(() => connectToInstallProgress()).toThrow('Session ID is required')
    })

    it('should open the WebSocket even with no localStorage token (cookie-based auth)', () => {
      window.localStorage.removeItem('auth-token')
      expect(() => connectToInstallProgress('session-123')).not.toThrow()
      expect(global.WebSocket).toHaveBeenCalledTimes(1)
      expect(global.WebSocket.mock.calls[0][0]).not.toContain('token=')
    })
  })
})
