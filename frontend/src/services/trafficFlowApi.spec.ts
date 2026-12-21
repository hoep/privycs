// @vitest-environment node
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'
import * as api from './trafficFlowApi'

const BASE = '/api/v1/traffic-flows'
const mockApiRequest = vi.mocked(apiRequest)

describe('trafficFlowApi', () => {
  beforeEach(() => {
    mockApiRequest.mockReset()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('listFlows', () => {
    it('builds query params from all provided filters and stringifies page', async () => {
      mockApiRequest.mockResolvedValue({ flows: [{ dst_ip: '1.1.1.1' }], page: 2, table: 'flows_raw' })
      const res = await api.listFlows({ agent_id: 'a1', protocol: 'tcp', dst_port: '443', time_range: '1h', page: 2 })
      expect(mockApiRequest).toHaveBeenCalledWith(BASE, {
        params: { agent_id: 'a1', protocol: 'tcp', dst_port: '443', time_range: '1h', page: '2' }
      })
      expect(res).toEqual({ flows: [{ dst_ip: '1.1.1.1' }], page: 2, table: 'flows_raw', total_count: 1 })
    })

    it('omits unset filters and applies defaults for missing response fields', async () => {
      mockApiRequest.mockResolvedValue({})
      const res = await api.listFlows()
      expect(mockApiRequest).toHaveBeenCalledWith(BASE, { params: {} })
      expect(res).toEqual({ flows: [], page: 1, table: '', total_count: 0 })
    })

    it('does not include page when it is 0 (falsy)', async () => {
      mockApiRequest.mockResolvedValue({})
      await api.listFlows({ page: 0 })
      expect(mockApiRequest).toHaveBeenCalledWith(BASE, { params: {} })
    })
  })

  describe('getTopDestinations', () => {
    it('forwards time_range, agent_id, protocol and unwraps destinations', async () => {
      mockApiRequest.mockResolvedValue({ destinations: [{ dst_ip: '8.8.8.8' }] })
      const res = await api.getTopDestinations('24h', 'a1', 'udp')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/top-destinations`, {
        params: { time_range: '24h', agent_id: 'a1', protocol: 'udp' }
      })
      expect(res).toEqual([{ dst_ip: '8.8.8.8' }])
    })

    it('defaults to [] and sends empty params when no args', async () => {
      mockApiRequest.mockResolvedValue({})
      expect(await api.getTopDestinations()).toEqual([])
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/top-destinations`, { params: {} })
    })
  })

  describe('getTopSources', () => {
    it('forwards time_range and agent_id and unwraps sources', async () => {
      mockApiRequest.mockResolvedValue({ sources: [{ src_ip: '10.0.0.1', flows: 3 }] })
      const res = await api.getTopSources('1h', 'a2')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/top-sources`, {
        params: { time_range: '1h', agent_id: 'a2' }
      })
      expect(res).toEqual([{ src_ip: '10.0.0.1', flows: 3 }])
    })
  })

  describe('getFlowsByAgent', () => {
    it('hits the per-agent route with the time_range param', async () => {
      mockApiRequest.mockResolvedValue({ flows: [{ dst_ip: '2.2.2.2' }] })
      const res = await api.getFlowsByAgent('agent-7', '6h')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/by-agent/agent-7`, {
        params: { time_range: '6h' }
      })
      expect(res).toEqual([{ dst_ip: '2.2.2.2' }])
    })

    it('defaults to [] when flows missing and sends empty params', async () => {
      mockApiRequest.mockResolvedValue({})
      expect(await api.getFlowsByAgent('agent-7')).toEqual([])
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/by-agent/agent-7`, { params: {} })
    })
  })

  describe('getFlowSummary', () => {
    it('forwards all params and unwraps response.summary', async () => {
      const summary = { total_flows: 5, unique_destinations: 2, total_rx_bytes: 10, total_tx_bytes: 20, protocols: { tcp: 3 }, table: 't' }
      mockApiRequest.mockResolvedValue({ summary })
      const res = await api.getFlowSummary('1h', 'a1', 'tcp')
      expect(mockApiRequest).toHaveBeenCalledWith(`${BASE}/summary`, {
        params: { time_range: '1h', agent_id: 'a1', protocol: 'tcp' }
      })
      expect(res).toEqual(summary)
    })
  })
})
