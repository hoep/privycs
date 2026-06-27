import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listPeerTemplates,
  listTemplatesByInterface,
  getPeerTemplate,
  createPeerTemplate,
  updatePeerTemplate,
  deletePeerTemplate
} from './peerTemplatesApi'

// peerTemplatesApi.js imports apiRequest from '../config/api'. Co-located
// under src/services/, the relative specifier resolves to '@/config/api';
// the mock must use the SAME specifier the source uses.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('peerTemplatesApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('listPeerTemplates', () => {
    it('GETs the peer-templates list endpoint', async () => {
      apiRequest.mockResolvedValue({ templates: [], count: 0 })

      const result = await listPeerTemplates()

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/peer-templates', { method: 'GET' })
      expect(result).toEqual({ templates: [], count: 0 })
    })

    it('propagates errors', async () => {
      apiRequest.mockRejectedValue(new Error('nope'))
      await expect(listPeerTemplates()).rejects.toThrow('nope')
    })
  })

  describe('listTemplatesByInterface', () => {
    it('GETs templates scoped to the interface id', async () => {
      apiRequest.mockResolvedValue({ templates: [] })
      await listTemplatesByInterface(11)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/11/templates', { method: 'GET' })
    })
  })

  describe('getPeerTemplate', () => {
    it('GETs a single template by id', async () => {
      apiRequest.mockResolvedValue({ id: 4 })
      await getPeerTemplate(4)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/peer-templates/4', { method: 'GET' })
    })
  })

  describe('createPeerTemplate', () => {
    it('POSTs the template data', async () => {
      const data = { template_name: 't', interface_id: 1, tunnel_type: 'split' }
      apiRequest.mockResolvedValue({ id: 8 })

      await createPeerTemplate(data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/peer-templates', {
        method: 'POST',
        data
      })
    })
  })

  describe('updatePeerTemplate', () => {
    it('PUTs updates to the template id', async () => {
      const data = { description: 'x' }
      apiRequest.mockResolvedValue({ success: true })

      await updatePeerTemplate(8, data)

      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/peer-templates/8', {
        method: 'PUT',
        data
      })
    })
  })

  describe('deletePeerTemplate', () => {
    it('DELETEs the template id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await deletePeerTemplate(8)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/peer-templates/8', { method: 'DELETE' })
    })
  })
})
