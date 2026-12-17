// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'
import * as api from './siteToSiteApi'

const BASE = '/api/v1/site-to-site'
const mockApiRequest = vi.mocked(apiRequest)

describe('siteToSiteApi', () => {
  beforeEach(() => {
    mockApiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('createQuickLink POSTs the payload as JSON and returns the raw response', async () => {
    mockApiRequest.mockResolvedValue({ link_id: 'L1' })
    const payload = {
      site_a: { agent_id: 'a', tunnel_address: '10.100.50.254/24', lan_networks: ['192.168.1.0/24'] },
      site_b: { agent_id: 'b', tunnel_address: '10.100.50.1/24', lan_networks: ['192.168.2.0/24'] },
      server_side: 'a' as const,
      link_name: 'office-link'
    }
    const res = await api.createQuickLink(payload)
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/quick-link`, {
      method: 'POST',
      body: JSON.stringify(payload)
    })
    expect(res).toEqual({ link_id: 'L1' })
  })

  it('listLinks unwraps response.links and defaults to []', async () => {
    mockApiRequest.mockResolvedValueOnce({ links: [{ id: '1' }] })
    expect(await api.listLinks()).toEqual([{ id: '1' }])
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links`)

    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.listLinks()).toEqual([])
  })

  it('listLinksMeta returns links plus gateway hostname with defaults', async () => {
    mockApiRequest.mockResolvedValueOnce({ links: [{ id: '1' }], gateway_hostname: 'gw.local' })
    expect(await api.listLinksMeta()).toEqual({ links: [{ id: '1' }], gatewayHostname: 'gw.local' })

    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.listLinksMeta()).toEqual({ links: [], gatewayHostname: '' })
  })

  it('getLink unwraps response.link', async () => {
    mockApiRequest.mockResolvedValue({ link: { id: '5', link_name: 'x' } })
    const res = await api.getLink('5')
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links/5`)
    expect(res).toEqual({ id: '5', link_name: 'x' })
  })

  it('updateLink PUTs the payload as JSON', async () => {
    mockApiRequest.mockResolvedValue({})
    const payload = {
      site_a: { tunnel_address: '10.100.50.254/24', lan_networks: [] },
      site_b: { tunnel_address: '10.100.50.1/24', lan_networks: [] },
      server_side: 'b' as const,
      link_name: 'renamed'
    }
    await api.updateLink('5', payload)
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links/5`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    })
  })

  it('deleteLink DELETEs the link route', async () => {
    mockApiRequest.mockResolvedValue({})
    await api.deleteLink('9')
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links/9`, { method: 'DELETE' })
  })

  it('getAvailableAgents unwraps response.agents and defaults to []', async () => {
    mockApiRequest.mockResolvedValueOnce({ agents: [{ agent_id: 'a' }] })
    expect(await api.getAvailableAgents()).toEqual([{ agent_id: 'a' }])

    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.getAvailableAgents()).toEqual([])
  })

  it('suggestSubnet returns the API subnet, or empty when none is provided', async () => {
    mockApiRequest.mockResolvedValueOnce({ subnet: '10.100.60.0/24' })
    expect(await api.suggestSubnet()).toBe('10.100.60.0/24')

    // The gateway now derives the suggestion from the operator-configurable
    // tunnel pool and always returns one, so the client does NOT fabricate a
    // hardcoded default -- it returns '' when the API provides nothing.
    mockApiRequest.mockResolvedValueOnce({})
    expect(await api.suggestSubnet()).toBe('')
  })

  it('downloadExternalConfig fetches a blob and triggers a browser download', async () => {
    // jsdom's Blob has no text(); browsers' does. Stand in for the response.
    mockApiRequest.mockResolvedValue({ text: async () => '[Interface]' })

    const createObjectURL = vi.fn(() => 'blob:fake')
    const revokeObjectURL = vi.fn()
    const origCreate = URL.createObjectURL
    const origRevoke = URL.revokeObjectURL
    URL.createObjectURL = createObjectURL
    URL.revokeObjectURL = revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    try {
      await api.downloadExternalConfig('L1', 'a', 'site-a.conf')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links/L1/config/a`, { responseType: 'blob' })
      // The download is built from the fetched text (fetchExternalConfig).
      const saved = createObjectURL.mock.calls[0][0] as Blob
      expect(saved.size).toBe('[Interface]'.length)
      expect(clickSpy).toHaveBeenCalledOnce()
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:fake')
    } finally {
      URL.createObjectURL = origCreate
      URL.revokeObjectURL = origRevoke
      clickSpy.mockRestore()
    }
  })

  it('fetchExternalConfig returns the config text', async () => {
    mockApiRequest.mockResolvedValue({ text: async () => '[Peer]\nEndpoint = vpn.example.com:51831\n' })
    const text = await api.fetchExternalConfig('L1', 'b')
    expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/links/L1/config/b`, { responseType: 'blob' })
    expect(text).toContain('Endpoint = vpn.example.com:51831')
  })
})
