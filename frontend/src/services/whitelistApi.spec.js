import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getWhitelistEntries,
  addWhitelistEntry,
  updateWhitelistEntry,
  deleteWhitelistEntry,
  validateIPOrCIDR
} from './whitelistApi'

// whitelistApi.js imports apiRequest from '@/config/api'.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/admin'

describe('whitelistApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getWhitelistEntries', () => {
    it('should GET the crowdsec whitelist for an agent', async () => {
      const mockResponse = { entries: [] }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getWhitelistEntries('agent-123')

      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/agent/agent-123/crowdsec/whitelist`,
        { method: 'GET' }
      )
      expect(result).toEqual(mockResponse)
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))
      await expect(getWhitelistEntries('agent-123')).rejects.toThrow('Network error')
    })
  })

  describe('addWhitelistEntry', () => {
    it('should POST the entry as a JSON body', async () => {
      const entry = { cidr_notation: '10.0.0.0/24', whitelist_type: 'cidr', reason: 'office' }
      apiRequest.mockResolvedValue({ id: 1 })

      await addWhitelistEntry('agent-123', entry)

      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/agent/agent-123/crowdsec/whitelist`,
        { method: 'POST', body: JSON.stringify(entry) }
      )
    })
  })

  describe('updateWhitelistEntry', () => {
    it('should PUT the entry by id', async () => {
      const entry = { reason: 'updated' }
      apiRequest.mockResolvedValue({ updated: true })

      await updateWhitelistEntry('agent-123', 55, entry)

      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/agent/agent-123/crowdsec/whitelist/55`,
        { method: 'PUT', body: JSON.stringify(entry) }
      )
    })
  })

  describe('deleteWhitelistEntry', () => {
    it('should DELETE the entry by id', async () => {
      apiRequest.mockResolvedValue(undefined)

      await deleteWhitelistEntry('agent-123', 55)

      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/agent/agent-123/crowdsec/whitelist/55`,
        { method: 'DELETE' }
      )
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('403'))
      await expect(deleteWhitelistEntry('agent-123', 55)).rejects.toThrow('403')
    })
  })

  describe('validateIPOrCIDR', () => {
    it('should reject empty / non-string input', () => {
      expect(validateIPOrCIDR('')).toEqual({
        valid: false,
        type: null,
        message: 'Input cannot be empty'
      })
      expect(validateIPOrCIDR(null).valid).toBe(false)
      expect(validateIPOrCIDR(42).valid).toBe(false)
    })

    it('should accept a valid single IPv4 address as type "ip"', () => {
      const r = validateIPOrCIDR('192.168.1.1')
      expect(r.valid).toBe(true)
      expect(r.type).toBe('ip')
    })

    it('should accept a valid IPv6 address as type "ip"', () => {
      const r = validateIPOrCIDR('2001:db8::1')
      expect(r.valid).toBe(true)
      expect(r.type).toBe('ip')
    })

    it('should reject an out-of-range IPv4 octet', () => {
      const r = validateIPOrCIDR('256.0.0.1')
      expect(r.valid).toBe(false)
    })

    it('should accept valid CIDR notation as type "cidr"', () => {
      const r = validateIPOrCIDR('10.0.0.0/24')
      expect(r.valid).toBe(true)
      expect(r.type).toBe('cidr')
    })

    it('should reject CIDR with an out-of-range IPv4 prefix', () => {
      const r = validateIPOrCIDR('10.0.0.0/33')
      expect(r.valid).toBe(false)
    })

    it('should trim surrounding whitespace before validating', () => {
      const r = validateIPOrCIDR('  10.0.0.0/24  ')
      expect(r.valid).toBe(true)
      expect(r.type).toBe('cidr')
    })
  })
})
