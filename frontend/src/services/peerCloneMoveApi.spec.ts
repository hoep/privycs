import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { previewPeerCloneMove, executePeerCloneMove } from './peerCloneMoveApi'

// peerCloneMoveApi.ts imports apiRequest from '@/config/api' (app-local) -- safe to mock.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const mockedApiRequest = vi.mocked(apiRequest)

describe('peerCloneMoveApi', () => {
  beforeEach(() => {
    mockedApiRequest.mockResolvedValue({})
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('previewPeerCloneMove POSTs the request to the preview endpoint', async () => {
    const req = { peer_ids: [1, 2], target_interface_id: 9, mode: 'clone' as const }
    await previewPeerCloneMove(req)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/peers/clone-move/preview', {
      method: 'POST',
      data: req
    })
  })

  it('previewPeerCloneMove forwards the request body verbatim', async () => {
    const req = {
      peer_ids: [5],
      target_interface_id: 3,
      mode: 'move' as const,
      protocol: 'wireguard' as const,
      allow_reassign: true
    }
    await previewPeerCloneMove(req)
    expect(mockedApiRequest.mock.calls[0][1]).toMatchObject({ data: req })
  })

  it('previewPeerCloneMove resolves with the preview payload from apiRequest', async () => {
    const preview = {
      mode: 'clone',
      target_interface: 'wg0',
      target_agent: 'agent-1',
      allow_reassign: false,
      peers: []
    }
    mockedApiRequest.mockResolvedValue(preview)
    const res = await previewPeerCloneMove({ peer_ids: [1], target_interface_id: 1, mode: 'clone' })
    expect(res).toEqual(preview)
  })

  it('executePeerCloneMove POSTs the request to the execute endpoint', async () => {
    const req = { peer_ids: [1], target_interface_id: 9, mode: 'move' as const }
    await executePeerCloneMove(req)
    expect(mockedApiRequest).toHaveBeenCalledWith('/api/v1/peers/clone-move/execute', {
      method: 'POST',
      data: req
    })
  })

  it('executePeerCloneMove returns the execution summary from apiRequest', async () => {
    const response = {
      mode: 'move',
      results: [],
      summary: { total: 2, success: 2, failed: 0 }
    }
    mockedApiRequest.mockResolvedValue(response)
    const res = await executePeerCloneMove({ peer_ids: [1, 2], target_interface_id: 4, mode: 'move' })
    expect(res.summary).toEqual({ total: 2, success: 2, failed: 0 })
  })

  it('preview and execute hit different endpoints for the same request', async () => {
    const req = { peer_ids: [1], target_interface_id: 2, mode: 'clone' as const }
    await previewPeerCloneMove(req)
    await executePeerCloneMove(req)
    expect(mockedApiRequest.mock.calls[0][0]).toBe('/api/v1/peers/clone-move/preview')
    expect(mockedApiRequest.mock.calls[1][0]).toBe('/api/v1/peers/clone-move/execute')
  })

  it('propagates a rejected apiRequest from execute', async () => {
    mockedApiRequest.mockRejectedValue(new Error('conflict'))
    await expect(
      executePeerCloneMove({ peer_ids: [1], target_interface_id: 2, mode: 'clone' })
    ).rejects.toThrow('conflict')
  })
})
