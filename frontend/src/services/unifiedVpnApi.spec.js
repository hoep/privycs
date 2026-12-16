import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  listInterfaces,
  getInterfaceStats,
  getInterface,
  createInterface,
  updateInterface,
  deleteInterface,
  startInterface,
  stopInterface,
  restartInterface,
  getInterfaceStatus,
  setInterfaceAutostart,
  listConnections,
  getTopTalkers,
  getInterfaceConnections,
  getConnection,
  createConnection,
  updateConnection,
  deleteConnection,
  disconnectConnection,
  downloadConnectionConfig,
  generateWireGuardKeyPair,
  listOpenVPNCAs,
  createOpenVPNCA,
  listExitPoints,
  getExitPointStats,
  getExitPoint,
  getInterfaceExitPoints,
  getProtocolDisplayName,
  getProtocolIcon,
  formatTransferBytes
} from './unifiedVpnApi'

// unifiedVpnApi.js imports from '../config/api' -- mock that exact specifier.
vi.mock('../config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api'

describe('unifiedVpnApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('interface operations', () => {
    it('listInterfaces forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await listInterfaces({ protocol: 'wireguard', page: 2 })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces', {
        method: 'GET',
        params: { protocol: 'wireguard', page: 2 }
      })
    })

    it('getInterfaceStats GETs aggregate stats', async () => {
      apiRequest.mockResolvedValue({})
      await getInterfaceStats()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/stats', { method: 'GET' })
    })

    it('getInterface targets protocol + id', async () => {
      apiRequest.mockResolvedValue({})
      await getInterface('openvpn', 5)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/openvpn/5', { method: 'GET' })
    })

    it('createInterface POSTs data', async () => {
      apiRequest.mockResolvedValue({})
      const data = { protocol: 'wireguard', agent_id: 'a1' }
      await createInterface(data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces', { method: 'POST', data })
    })

    it('updateInterface PUTs by protocol + id', async () => {
      apiRequest.mockResolvedValue({})
      const data = { autostart: true }
      await updateInterface('ipsec', 9, data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/ipsec/9', { method: 'PUT', data })
    })

    it('deleteInterface DELETEs by protocol + id', async () => {
      apiRequest.mockResolvedValue({})
      await deleteInterface('wireguard', 3)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/wireguard/3', { method: 'DELETE' })
    })

    it('deleteInterface with force removes from the console only', async () => {
      apiRequest.mockResolvedValue({})
      await deleteInterface('ipsec', 4, { force: true })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/ipsec/4?force=true', { method: 'DELETE' })
    })

    it.each([
      ['startInterface', startInterface, 'start'],
      ['stopInterface', stopInterface, 'stop'],
      ['restartInterface', restartInterface, 'restart']
    ])('%s POSTs to the control endpoint', async (_name, fn, action) => {
      apiRequest.mockResolvedValue({})
      await fn('openvpn', 4)
      expect(apiRequest).toHaveBeenCalledWith(`/api/v1/vpn/interfaces/openvpn/4/${action}`, { method: 'POST' })
    })

    it('getInterfaceStatus GETs status', async () => {
      apiRequest.mockResolvedValue({})
      await getInterfaceStatus('wireguard', 1)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/wireguard/1/status', { method: 'GET' })
    })

    it('setInterfaceAutostart PUTs autostart flag', async () => {
      apiRequest.mockResolvedValue({})
      await setInterfaceAutostart('wireguard', 1, false)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/wireguard/1/autostart', {
        method: 'PUT',
        data: { autostart: false }
      })
    })
  })

  describe('connection operations', () => {
    it('listConnections forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await listConnections({ is_connected: true })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections', {
        method: 'GET',
        params: { is_connected: true }
      })
    })

    it('getTopTalkers passes default limit', async () => {
      apiRequest.mockResolvedValue({})
      await getTopTalkers()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/top-talkers', { method: 'GET', params: { limit: 7 } })
    })

    it('getTopTalkers passes custom limit', async () => {
      apiRequest.mockResolvedValue({})
      await getTopTalkers(3)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/top-talkers', { method: 'GET', params: { limit: 3 } })
    })

    it('getInterfaceConnections GETs interface connections', async () => {
      apiRequest.mockResolvedValue({})
      await getInterfaceConnections('openvpn', 8)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/openvpn/8/connections', { method: 'GET' })
    })

    it('getConnection GETs by protocol + id', async () => {
      apiRequest.mockResolvedValue({})
      await getConnection('ipsec', 2)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections/ipsec/2', { method: 'GET' })
    })

    it('createConnection POSTs to interface connections', async () => {
      apiRequest.mockResolvedValue({})
      const data = { connection_name: 'c1' }
      await createConnection('wireguard', 8, data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/wireguard/8/connections', {
        method: 'POST',
        data
      })
    })

    it('updateConnection PUTs', async () => {
      apiRequest.mockResolvedValue({})
      const data = { allowed_ips: '10.0.0.2/32' }
      await updateConnection('wireguard', 6, data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections/wireguard/6', { method: 'PUT', data })
    })

    it('deleteConnection DELETEs', async () => {
      apiRequest.mockResolvedValue({})
      await deleteConnection('openvpn', 6)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections/openvpn/6', { method: 'DELETE' })
    })

    it('disconnectConnection POSTs disconnect', async () => {
      apiRequest.mockResolvedValue({})
      await disconnectConnection('openvpn', 6)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections/openvpn/6/disconnect', { method: 'POST' })
    })

    it('downloadConnectionConfig requests blob', async () => {
      apiRequest.mockResolvedValue(new Blob(['x']))
      await downloadConnectionConfig('wireguard', 6)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/connections/wireguard/6/config', {
        method: 'GET',
        responseType: 'blob'
      })
    })
  })

  describe('protocol helpers', () => {
    it('generateWireGuardKeyPair POSTs keypair endpoint', async () => {
      apiRequest.mockResolvedValue({})
      await generateWireGuardKeyPair()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/protocols/wireguard/keypair', { method: 'POST' })
    })

    it('listOpenVPNCAs GETs CAs', async () => {
      apiRequest.mockResolvedValue({})
      await listOpenVPNCAs()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/protocols/openvpn/cas', { method: 'GET' })
    })

    it('createOpenVPNCA POSTs CA data', async () => {
      apiRequest.mockResolvedValue({})
      const data = { name: 'CA' }
      await createOpenVPNCA(data)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/protocols/openvpn/cas', { method: 'POST', data })
    })
  })

  describe('exit point operations', () => {
    it('listExitPoints forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await listExitPoints({ protocol: 'wireguard' })
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/exits', {
        method: 'GET',
        params: { protocol: 'wireguard' }
      })
    })

    it('getExitPointStats GETs stats', async () => {
      apiRequest.mockResolvedValue({})
      await getExitPointStats()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/exits/stats', { method: 'GET' })
    })

    it('getExitPoint GETs by protocol + id', async () => {
      apiRequest.mockResolvedValue({})
      await getExitPoint('wireguard', 'e1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/exits/wireguard/e1', { method: 'GET' })
    })

    it('getInterfaceExitPoints GETs interface exits', async () => {
      apiRequest.mockResolvedValue({})
      await getInterfaceExitPoints('wireguard', 8)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/vpn/interfaces/wireguard/8/exits', { method: 'GET' })
    })
  })

  describe('pure utility functions', () => {
    it('getProtocolDisplayName maps known protocols and falls through', () => {
      expect(getProtocolDisplayName('wireguard')).toBe('WireGuard')
      expect(getProtocolDisplayName('openvpn')).toBe('OpenVPN')
      expect(getProtocolDisplayName('ipsec')).toBe('IPSec')
      expect(getProtocolDisplayName('mystery')).toBe('mystery')
    })

    it('getProtocolIcon maps known protocols and defaults to GlobeAltIcon', () => {
      expect(getProtocolIcon('wireguard')).toBe('ShieldCheckIcon')
      expect(getProtocolIcon('openvpn')).toBe('LockClosedIcon')
      expect(getProtocolIcon('ipsec')).toBe('KeyIcon')
      expect(getProtocolIcon('mystery')).toBe('GlobeAltIcon')
    })

    it('formatTransferBytes formats byte magnitudes', () => {
      expect(formatTransferBytes(0)).toBe('0 B')
      expect(formatTransferBytes(1024)).toBe('1 KB')
      expect(formatTransferBytes(1536)).toBe('1.5 KB')
      expect(formatTransferBytes(1048576)).toBe('1 MB')
      expect(formatTransferBytes(1610612736)).toBe('1.5 GB')
    })
  })

  it('propagates apiRequest errors', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    await expect(listInterfaces()).rejects.toThrow('boom')
  })
})
