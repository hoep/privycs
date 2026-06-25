import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listSyncSources,
  createSyncSource,
  updateSyncSource,
  deleteSyncSource,
  syncSourceNow,
  getSyncedRecords
} from './dnsSyncApi'

// dnsSyncApi.js imports apiRequest from '../config/api'.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('dnsSyncApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('listSyncSources', () => {
    it('should GET the sync-sources collection for an agent', async () => {
      const mockResponse = [{ id: 1, type: 'adguard', url: 'http://ag' }]
      apiRequest.mockResolvedValue(mockResponse)

      const result = await listSyncSources('agent-1')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-1/dns/sync-sources', {
        method: 'GET'
      })
      expect(result).toEqual(mockResponse)
    })

    it('should throw when agentId is missing', async () => {
      await expect(listSyncSources()).rejects.toThrow('agentId is required')
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('boom'))
      await expect(listSyncSources('agent-1')).rejects.toThrow('boom')
    })
  })

  describe('createSyncSource', () => {
    it('should POST the source payload to the collection endpoint', async () => {
      const data = { type: 'pihole', url: 'http://ph', priority: 5, enabled: true }
      apiRequest.mockResolvedValue({ id: 9, ...data })

      await createSyncSource('agent-2', data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-2/dns/sync-sources', {
        method: 'POST',
        data
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(createSyncSource(null, { type: 'adguard' })).rejects.toThrow('agentId is required')
    })
  })

  describe('updateSyncSource', () => {
    it('should PUT to the per-source endpoint', async () => {
      const data = { url: 'http://new', enabled: false }
      apiRequest.mockResolvedValue({ id: 7, ...data })

      await updateSyncSource('agent-3', 7, data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-3/dns/sync-sources/7', {
        method: 'PUT',
        data
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(updateSyncSource('', 7, {})).rejects.toThrow('agentId is required')
    })

    it('should throw when sourceId is missing', async () => {
      await expect(updateSyncSource('agent-3', null, {})).rejects.toThrow('sourceId is required')
    })
  })

  describe('deleteSyncSource', () => {
    it('should DELETE the per-source endpoint', async () => {
      apiRequest.mockResolvedValue(null)

      await deleteSyncSource('agent-4', 12)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-4/dns/sync-sources/12', {
        method: 'DELETE'
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(deleteSyncSource(undefined, 12)).rejects.toThrow('agentId is required')
    })

    it('should throw when sourceId is missing', async () => {
      await expect(deleteSyncSource('agent-4')).rejects.toThrow('sourceId is required')
    })
  })

  describe('syncSourceNow', () => {
    it('should POST to the sync-now endpoint', async () => {
      apiRequest.mockResolvedValue({ fetched: 42, error: null })

      const result = await syncSourceNow('agent-5', 3)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-5/dns/sync-sources/3/sync-now', {
        method: 'POST'
      })
      expect(result).toEqual({ fetched: 42, error: null })
    })

    it('should throw when sourceId is missing', async () => {
      await expect(syncSourceNow('agent-5')).rejects.toThrow('sourceId is required')
    })
  })

  describe('getSyncedRecords', () => {
    it('should GET the synced-records endpoint', async () => {
      apiRequest.mockResolvedValue([{ domain: 'a.com', record_type: 'A', value: '1.2.3.4' }])

      await getSyncedRecords('agent-6')

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/agents/agent-6/dns/synced-records', {
        method: 'GET'
      })
    })

    it('should throw when agentId is missing', async () => {
      await expect(getSyncedRecords()).rejects.toThrow('agentId is required')
    })
  })
})
