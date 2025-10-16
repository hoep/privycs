import { describe, it, expect, vi, beforeEach } from 'vitest'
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

// Mock apiRequest
vi.mock('@/config/api.js', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api.js'

describe('suricataApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getSuricataStatus', () => {
    it('should fetch Suricata status for an agent', async () => {
      const mockResponse = {
        status: 'success',
        data: {
          installed: true,
          service_running: true,
          version: '7.0.0',
          packets_per_second: 1000
        }
      }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getSuricataStatus('agent-123')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/suricata/status', {
        method: 'GET',
        params: { agent_id: 'agent-123' }
      })
      expect(result).toEqual(mockResponse)
    })

    it('should handle errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))

      await expect(getSuricataStatus('agent-123')).rejects.toThrow('Network error')
    })
  })

  describe('installSuricata', () => {
    it('should install Suricata with valid configuration', async () => {
      const config = {
        interface: 'eth0',
        home_net: '10.8.0.0/24',
        mode: 'ids'
      }
      const mockResponse = {
        status: 'success',
        data: { session_id: 'session-123' }
      }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await installSuricata('agent-123', config)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/suricata/install', {
        method: 'POST',
        body: JSON.stringify({ agent_id: 'agent-123', ...config })
      })
      expect(result).toEqual(mockResponse)
    })

    it('should throw error for invalid interface', async () => {
      const config = {
        interface: '',
        home_net: '10.8.0.0/24',
        mode: 'ids'
      }

      await expect(installSuricata('agent-123', config)).rejects.toThrow('Interface is required')
    })

    it('should throw error for invalid CIDR', async () => {
      const config = {
        interface: 'eth0',
        home_net: 'invalid-cidr',
        mode: 'ids'
      }

      await expect(installSuricata('agent-123', config)).rejects.toThrow('Invalid CIDR notation')
    })

    it('should throw error for invalid mode', async () => {
      const config = {
        interface: 'eth0',
        home_net: '10.8.0.0/24',
        mode: 'invalid'
      }

      await expect(installSuricata('agent-123', config)).rejects.toThrow('Mode must be either ids or ips')
    })
  })

  describe('controlSuricataService', () => {
    it('should start Suricata service', async () => {
      const mockResponse = { status: 'success' }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await controlSuricataService('agent-123', 'start')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/suricata/control', {
        method: 'POST',
        body: JSON.stringify({ agent_id: 'agent-123', action: 'start' })
      })
      expect(result).toEqual(mockResponse)
    })

    it('should throw error for invalid action', async () => {
      await expect(controlSuricataService('agent-123', 'invalid')).rejects.toThrow(
        'Action must be start, stop, or restart'
      )
    })
  })

  describe('getSuricataAlerts', () => {
    it('should fetch alerts with default filters', async () => {
      const mockResponse = {
        status: 'success',
        data: { alerts: [] }
      }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getSuricataAlerts('agent-123')

      expect(apiRequest).toHaveBeenCalled()
      expect(result).toEqual(mockResponse)
    })

    it('should apply severity filter', async () => {
      const mockResponse = {
        status: 'success',
        data: { alerts: [] }
      }
      apiRequest.mockResolvedValue(mockResponse)

      await getSuricataAlerts('agent-123', { severity: 'critical' })

      expect(apiRequest).toHaveBeenCalledWith(
        expect.stringContaining('severity=critical'),
        expect.any(Object)
      )
    })
  })

  describe('getSuricataStatistics', () => {
    it('should fetch statistics for time range', async () => {
      const mockResponse = {
        status: 'success',
        data: {
          total_alerts: 100,
          critical_alerts: 10,
          high_alerts: 20
        }
      }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getSuricataStatistics('agent-123', '24h')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/suricata/statistics', {
        method: 'GET',
        params: {
          agent_id: 'agent-123',
          time_range: '24h'
        }
      })
      expect(result).toEqual(mockResponse)
    })
  })

  describe('updateSuricataConfig', () => {
    it('should update configuration', async () => {
      const config = {
        auto_ban_enabled: true,
        auto_ban_critical: true,
        ban_duration_critical: '48h'
      }
      const mockResponse = { status: 'success' }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await updateSuricataConfig('agent-123', config)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/suricata/config', {
        method: 'PUT',
        body: JSON.stringify({ agent_id: 'agent-123', ...config })
      })
      expect(result).toEqual(mockResponse)
    })

    it('should validate ban duration format', async () => {
      const config = {
        ban_duration_critical: 'invalid'
      }

      await expect(updateSuricataConfig('agent-123', config)).rejects.toThrow(
        'ban_duration_critical must be valid duration'
      )
    })
  })

  describe('validateCIDR', () => {
    it('should validate correct CIDR notation', () => {
      expect(validateCIDR('10.8.0.0/24')).toBe(true)
      expect(validateCIDR('192.168.1.0/16')).toBe(true)
      expect(validateCIDR('172.16.0.0/12')).toBe(true)
    })

    it('should reject invalid CIDR notation', () => {
      expect(validateCIDR('10.8.0.0')).toBe(false)
      expect(validateCIDR('invalid')).toBe(false)
      expect(validateCIDR('10.8.0.0/33')).toBe(false)
    })
  })

  describe('validateDuration', () => {
    it('should validate correct duration format', () => {
      expect(validateDuration('24h')).toBe(true)
      expect(validateDuration('48h')).toBe(true)
      expect(validateDuration('1h')).toBe(true)
    })

    it('should reject invalid duration format', () => {
      expect(validateDuration('invalid')).toBe(false)
      expect(validateDuration('24')).toBe(false)
      expect(validateDuration('h24')).toBe(false)
    })
  })

  describe('formatSeverity', () => {
    it('should format severity with correct colors', () => {
      const critical = formatSeverity('critical')
      expect(critical.label).toBe('Critical')
      expect(critical.bgColor).toContain('red')

      const high = formatSeverity('high')
      expect(high.label).toBe('High')
      expect(high.bgColor).toContain('orange')

      const medium = formatSeverity('medium')
      expect(medium.label).toBe('Medium')
      expect(medium.bgColor).toContain('yellow')

      const low = formatSeverity('low')
      expect(low.label).toBe('Low')
      expect(low.bgColor).toContain('blue')
    })

    it('should handle unknown severity', () => {
      const unknown = formatSeverity('unknown')
      expect(unknown.label).toBe('Unknown')
    })
  })

  describe('formatCategory', () => {
    it('should format category with proper casing', () => {
      expect(formatCategory('Malware Command and Control Activity Detected')).toBe(
        'Malware Command and Control Activity Detected'
      )
      expect(formatCategory('malware')).toBe('Malware')
    })
  })

  describe('connectToInstallProgress', () => {
    it('should create WebSocket connection', () => {
      // Mock WebSocket
      global.WebSocket = vi.fn().mockImplementation(() => ({
        onopen: null,
        onmessage: null,
        onerror: null,
        onclose: null
      }))

      const ws = connectToInstallProgress('session-123')

      expect(global.WebSocket).toHaveBeenCalledWith(
        expect.stringContaining('session-123')
      )
    })
  })
})
