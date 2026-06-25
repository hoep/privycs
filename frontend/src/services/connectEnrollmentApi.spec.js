import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getEnrollmentTokens,
  createEnrollmentToken,
  revokeEnrollmentToken,
  deleteEnrollmentToken
} from './connectEnrollmentApi'

// connectEnrollmentApi.js imports apiRequest from '../config/api'. The mock
// specifier must match that exact relative path so the SUT receives the stub.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('connectEnrollmentApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('getEnrollmentTokens', () => {
    it('should GET the enrollment-tokens collection without a query when no interfaceId', async () => {
      const mockResponse = [{ id: 1 }]
      apiRequest.mockResolvedValue(mockResponse)

      const result = await getEnrollmentTokens()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/connect/enrollment-tokens', {
        method: 'GET'
      })
      expect(result).toEqual(mockResponse)
    })

    it('should append interface_id query param when provided', async () => {
      apiRequest.mockResolvedValue([])

      await getEnrollmentTokens(42)

      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/connect/enrollment-tokens?interface_id=42',
        { method: 'GET' }
      )
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('Network error'))
      await expect(getEnrollmentTokens()).rejects.toThrow('Network error')
    })
  })

  describe('createEnrollmentToken', () => {
    it('should POST the token config as a JSON body', async () => {
      const data = { label: 'phone', interface_id: 3, tunnel_type: 'full' }
      const mockResponse = { id: 9, token: 'plain-token' }
      apiRequest.mockResolvedValue(mockResponse)

      const result = await createEnrollmentToken(data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/connect/enrollment-tokens', {
        method: 'POST',
        body: JSON.stringify(data)
      })
      expect(result).toEqual(mockResponse)
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('400 Bad Request'))
      await expect(createEnrollmentToken({ label: 'x' })).rejects.toThrow('400 Bad Request')
    })
  })

  describe('revokeEnrollmentToken', () => {
    it('should DELETE the token by id (soft revoke, no permanent flag)', async () => {
      apiRequest.mockResolvedValue(undefined)

      await revokeEnrollmentToken(7)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/connect/enrollment-tokens/7', {
        method: 'DELETE'
      })
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('404'))
      await expect(revokeEnrollmentToken(7)).rejects.toThrow('404')
    })
  })

  describe('deleteEnrollmentToken', () => {
    it('should DELETE with permanent=true query param', async () => {
      apiRequest.mockResolvedValue(undefined)

      await deleteEnrollmentToken(5)

      expect(apiRequest).toHaveBeenCalledWith(
        '/api/v1/connect/enrollment-tokens/5?permanent=true',
        { method: 'DELETE' }
      )
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('500'))
      await expect(deleteEnrollmentToken(5)).rejects.toThrow('500')
    })
  })
})
