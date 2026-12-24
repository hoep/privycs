import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  getIPSecInterfacePPK,
  setIPSecInterfacePPK,
  rotateIPSecConnectionPPK,
  getIPSecInterfaces,
  listIPSecInterfaces,
  getIPSecInterface,
  createIPSecInterface,
  updateIPSecInterface,
  deleteIPSecInterface,
  startIPSecInterface,
  stopIPSecInterface,
  restartIPSecInterface,
  getIPSecInterfaceStatus,
  setIPSecInterfaceAutostart,
  getIPSecConnections,
  addIPSecConnection,
  removeIPSecConnection,
  terminateIPSecConnection,
  issueIPSecCertificate,
  revokeIPSecCertificate,
  downloadIPSecCertificate,
  getIPSecDaemonStats,

  listIPSecBypassNetworks,
  addIPSecBypassNetwork,
  addIPSecNetworks,
  getIPSecConnection,
  downloadIPSecPKCS12WithPassword,
  downloadIPSecIOSProfile,
  validateIPSecConfig,
  generateIPSecProposals,
  formatTrafficSelectors,
  getAuthMethodName,
  getSAStateInfo
} from './ipsecApi'

// ipsecApi.js imports from '@/config/api' -- mock that exact specifier.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/ipsec'

describe('ipsecApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('interface management', () => {
    it('getIPSecInterfaces forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await getIPSecInterfaces({ agent_id: 'a1' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, {
        method: 'GET',
        params: { agent_id: 'a1' }
      })
    })

    it('listIPSecInterfaces is an alias of getIPSecInterfaces', () => {
      expect(listIPSecInterfaces).toBe(getIPSecInterfaces)
    })

    it('getIPSecInterface requires id', async () => {
      await expect(getIPSecInterface()).rejects.toThrow('Interface ID is required')
    })

    it('createIPSecInterface requires agent_id', async () => {
      await expect(createIPSecInterface({})).rejects.toThrow('Agent ID is required')
    })

    it('createIPSecInterface requires interface_name', async () => {
      await expect(createIPSecInterface({ agent_id: 'a1' })).rejects.toThrow('Interface name is required')
    })

    it('createIPSecInterface requires auth_method', async () => {
      await expect(
        createIPSecInterface({ agent_id: 'a1', interface_name: 'c1' })
      ).rejects.toThrow('Authentication method is required')
    })

    it('createIPSecInterface requires local_id', async () => {
      await expect(
        createIPSecInterface({ agent_id: 'a1', interface_name: 'c1', auth_method: 'psk' })
      ).rejects.toThrow('Local identity is required')
    })

    it('createIPSecInterface rejects invalid auth_method', async () => {
      await expect(
        createIPSecInterface({ agent_id: 'a1', interface_name: 'c1', auth_method: 'bogus', local_id: '@x' })
      ).rejects.toThrow('Invalid auth method')
    })

    it('createIPSecInterface requires psk for psk auth', async () => {
      await expect(
        createIPSecInterface({ agent_id: 'a1', interface_name: 'c1', auth_method: 'psk', local_id: '@x' })
      ).rejects.toThrow('Pre-shared key is required for PSK authentication')
    })

    it('createIPSecInterface requires certs for pubkey auth', async () => {
      await expect(
        createIPSecInterface({ agent_id: 'a1', interface_name: 'c1', auth_method: 'pubkey', local_id: '@x' })
      ).rejects.toThrow('Local certificates or CA certificates are required')
    })

    it('createIPSecInterface accepts the certificate by id, as the wizard sends it', async () => {
      apiRequest.mockResolvedValue({})
      const data = { agent_id: 'a1', interface_name: 'c1', auth_method: 'pubkey', local_id: 'vpn.example', local_cert_id: 7, ca_id: 3 }
      await createIPSecInterface(data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'POST', data })
    })

    it('createIPSecInterface POSTs valid psk config', async () => {
      apiRequest.mockResolvedValue({})
      const data = { agent_id: 'a1', interface_name: 'c1', auth_method: 'psk', local_id: '@x', psk: 'secret' }
      await createIPSecInterface(data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'POST', data })
    })

    it('updateIPSecInterface PUTs', async () => {
      apiRequest.mockResolvedValue({})
      await updateIPSecInterface('if-1', { mobike: false })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1`, {
        method: 'PUT',
        data: { mobike: false }
      })
    })

    it('deleteIPSecInterface DELETEs', async () => {
      apiRequest.mockResolvedValue({})
      await deleteIPSecInterface('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1`, { method: 'DELETE' })
    })

    it('startIPSecInterface POSTs options as data', async () => {
      apiRequest.mockResolvedValue({})
      await startIPSecInterface('if-1', { timeout: 10 })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/start`, {
        method: 'POST',
        data: { timeout: 10 }
      })
    })

    it('stopIPSecInterface defaults options to empty object', async () => {
      apiRequest.mockResolvedValue({})
      await stopIPSecInterface('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/stop`, { method: 'POST', data: {} })
    })

    it('restartIPSecInterface POSTs', async () => {
      apiRequest.mockResolvedValue({})
      await restartIPSecInterface('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/restart`, { method: 'POST' })
    })

    it('getIPSecInterfaceStatus GETs status', async () => {
      apiRequest.mockResolvedValue({})
      await getIPSecInterfaceStatus('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/status`, { method: 'GET' })
    })

    it('setIPSecInterfaceAutostart PUTs the endpoint key "enabled"', async () => {
      // The handler reads "enabled"; {autostart} decoded as false and
      // switched autostart off on every toggle (0.9.6.45).
      apiRequest.mockResolvedValue({})
      await setIPSecInterfaceAutostart('if-1', true)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/autostart`, {
        method: 'PUT',
        data: { enabled: true }
      })
    })
  })

  describe('connections', () => {
    it('getIPSecConnections forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await getIPSecConnections({ state: 'installed' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/connections`, {
        method: 'GET',
        params: { state: 'installed' }
      })
    })

    it('addIPSecConnection requires interfaceId', async () => {
      await expect(addIPSecConnection('', { connection_name: 'x' })).rejects.toThrow('Interface ID is required')
    })

    it('addIPSecConnection requires connection_name', async () => {
      await expect(addIPSecConnection('if-1', {})).rejects.toThrow('Connection name is required')
    })

    it('addIPSecConnection POSTs', async () => {
      apiRequest.mockResolvedValue({})
      const data = { connection_name: 'child1' }
      await addIPSecConnection('if-1', data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/connections`, { method: 'POST', data })
    })

    it('removeIPSecConnection requires both ids', async () => {
      await expect(removeIPSecConnection('if-1')).rejects.toThrow('Connection ID is required')
    })

    it('removeIPSecConnection DELETEs', async () => {
      apiRequest.mockResolvedValue({})
      await removeIPSecConnection('if-1', 'conn-2')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/connections/conn-2`, {
        method: 'DELETE'
      })
    })

    it('terminateIPSecConnection POSTs options to global endpoint', async () => {
      apiRequest.mockResolvedValue({})
      await terminateIPSecConnection('conn-2', { force: true })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/connections/conn-2/terminate`, {
        method: 'POST',
        data: { force: true }
      })
    })
  })

  describe('certificates', () => {
    it('issueIPSecCertificate requires CA id', async () => {
      await expect(issueIPSecCertificate('', { common_name: 'cn', cert_type: 'server' })).rejects.toThrow(
        'CA ID is required'
      )
    })

    it('issueIPSecCertificate requires common_name', async () => {
      await expect(issueIPSecCertificate('ca-1', { cert_type: 'server' })).rejects.toThrow(
        'Common name is required'
      )
    })

    it('issueIPSecCertificate requires a certificate type', async () => {
      await expect(issueIPSecCertificate('ca-1', { common_name: 'cn' })).rejects.toThrow(
        'Certificate type is required'
      )
    })

    it('issueIPSecCertificate rejects invalid type', async () => {
      await expect(
        issueIPSecCertificate('ca-1', { common_name: 'cn', cert_type: 'gateway' })
      ).rejects.toThrow('Invalid certificate type')
    })

    it('issueIPSecCertificate maps cert_type to certificate_type and drops cert_type', async () => {
      apiRequest.mockResolvedValue({})
      await issueIPSecCertificate('ca-1', { common_name: 'cn', cert_type: 'client', san: 'x' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/ca/ca-1/certificates`, {
        method: 'POST',
        data: { common_name: 'cn', certificate_type: 'client', san: 'x' }
      })
      const sent = apiRequest.mock.calls[0][1].data
      expect(sent).not.toHaveProperty('cert_type')
    })

    it('revokeIPSecCertificate passes reason param when provided', async () => {
      apiRequest.mockResolvedValue({})
      await revokeIPSecCertificate('cert-1', { reason: 'compromised' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/certificates/cert-1`, {
        method: 'DELETE',
        params: { reason: 'compromised' }
      })
    })

    it('revokeIPSecCertificate uses empty params without reason', async () => {
      apiRequest.mockResolvedValue({})
      await revokeIPSecCertificate('cert-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/certificates/cert-1`, {
        method: 'DELETE',
        params: {}
      })
    })

    it('downloadIPSecCertificate passes default pem format', async () => {
      apiRequest.mockResolvedValue({})
      await downloadIPSecCertificate('cert-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/certificates/cert-1/download`, {
        method: 'GET',
        params: { format: 'pem' }
      })
    })
  })

  describe('statistics, routing, bypass, profiles', () => {
    it('getIPSecDaemonStats requires agentId', async () => {
      await expect(getIPSecDaemonStats()).rejects.toThrow('Agent ID is required')
    })

    it('getIPSecDaemonStats GETs agent stats', async () => {
      apiRequest.mockResolvedValue({})
      await getIPSecDaemonStats('a1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/agents/a1/stats`, { method: 'GET' })
    })


    it('listIPSecBypassNetworks builds query with default network_type', async () => {
      apiRequest.mockResolvedValue({})
      await listIPSecBypassNetworks('conn-1')
      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/connections/conn-1/bypass-networks?network_type=bypass`,
        { method: 'GET' }
      )
    })

    it('addIPSecBypassNetwork requires network', async () => {
      await expect(addIPSecBypassNetwork('conn-1', {})).rejects.toThrow('Network CIDR is required')
    })

    it('addIPSecBypassNetwork POSTs with network_type query', async () => {
      apiRequest.mockResolvedValue({})
      const data = { network: '10.0.0.0/8' }
      await addIPSecBypassNetwork('conn-1', data, 'excluded')
      expect(apiRequest).toHaveBeenCalledWith(
        `${API_BASE}/connections/conn-1/bypass-networks?network_type=excluded`,
        { method: 'POST', data }
      )
    })

    it('downloadIPSecIOSProfile requests blob', async () => {
      apiRequest.mockResolvedValue(new Blob(['x']))
      await downloadIPSecIOSProfile('conn-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/connections/conn-1/profile/ios`, {
        method: 'GET',
        responseType: 'blob'
      })
    })

    it('validateIPSecConfig POSTs config', async () => {
      apiRequest.mockResolvedValue({})
      const config = { ike_version: 2 }
      await validateIPSecConfig(config)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/validate`, { method: 'POST', data: config })
    })
  })

  describe('pure utility functions', () => {
    it('generateIPSecProposals returns the requested level and falls back to high', () => {
      expect(generateIPSecProposals('medium').ike).toContain('aes256-sha256-modp2048')
      expect(generateIPSecProposals('compatible').esp).toContain('3des-sha1')
      // unknown level -> high preset
      expect(generateIPSecProposals('bogus')).toEqual(generateIPSecProposals('high'))
    })

    it('formatTrafficSelectors describes any / dual-stack / specific', () => {
      expect(formatTrafficSelectors([])).toBe('any')
      expect(formatTrafficSelectors(null)).toBe('any')
      expect(formatTrafficSelectors(['0.0.0.0/0', '::/0'])).toBe('any (IPv4 + IPv6)')
      expect(formatTrafficSelectors(['0.0.0.0/0'])).toBe('any (IPv4)')
      expect(formatTrafficSelectors(['::/0'])).toBe('any (IPv6)')
      expect(formatTrafficSelectors(['10.0.0.0/24', '192.168.0.0/16'])).toBe('10.0.0.0/24, 192.168.0.0/16')
    })

    it('getAuthMethodName maps known methods and echoes unknown', () => {
      expect(getAuthMethodName('psk')).toBe('Pre-Shared Key')
      expect(getAuthMethodName('eap-tls')).toBe('EAP-TLS (Certificate)')
      expect(getAuthMethodName('custom')).toBe('custom')
    })

    it('getSAStateInfo maps known states and falls back to gray', () => {
      expect(getSAStateInfo('ESTABLISHED')).toEqual({ label: 'Established', color: 'success' })
      expect(getSAStateInfo('REKEYING')).toEqual({ label: 'Rekeying', color: 'info' })
      expect(getSAStateInfo('WEIRD')).toEqual({ label: 'WEIRD', color: 'gray' })
      expect(getSAStateInfo()).toEqual({ label: 'Unknown', color: 'gray' })
    })
  })

  it('propagates apiRequest errors', async () => {
    apiRequest.mockRejectedValue(new Error('vici down'))
    await expect(getIPSecInterfaces()).rejects.toThrow('vici down')
  })

  describe('post-quantum PPK', () => {
    it('reads and sets the PPK mode of an interface', async () => {
      apiRequest.mockResolvedValue({ mode: 'optional' })
      await getIPSecInterfacePPK(7)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/7/ppk`, { method: 'GET' })
      await setIPSecInterfacePPK(7, 'required')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/7/ppk`, { method: 'PUT', data: { mode: 'required' } })
    })

    it('refuses an unknown mode and missing ids before any request', async () => {
      apiRequest.mockClear()
      await expect(setIPSecInterfacePPK(7, 'on')).rejects.toThrow('Invalid PPK mode')
      await expect(getIPSecInterfacePPK()).rejects.toThrow('Interface ID is required')
      await expect(rotateIPSecConnectionPPK()).rejects.toThrow('Connection ID is required')
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('rotates one client key', async () => {
      apiRequest.mockResolvedValue({})
      await rotateIPSecConnectionPPK(42)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/connections/42/ppk/rotate`, { method: 'POST' })
    })
  })
})

describe('client downloads and networks', () => {
  it('returns the PKCS#12 bundle with the password from the header', async () => {
    const blob = new Blob(['x'])
    apiRequest.mockResolvedValue({ blob, headers: new Headers({ 'X-PKCS12-Password': 'example-value' }) })
    expect(await downloadIPSecPKCS12WithPassword(4)).toEqual({ blob, password: 'example-value' })
    expect(apiRequest).toHaveBeenLastCalledWith('/api/v1/ipsec/connections/4/profile/pkcs12',
      { method: 'GET', responseType: 'blob', withHeaders: true })
  })

  it('reads one connection', async () => {
    apiRequest.mockResolvedValue({ id: 4 })
    expect(await getIPSecConnection(4)).toEqual({ id: 4 })
    await expect(getIPSecConnection()).rejects.toThrow('Connection ID is required')
  })

  it('adds all networks and returns those that failed', async () => {
    apiRequest.mockImplementation((url, { data }) =>
      data.network === 'bad' ? Promise.reject(new Error('HTTP 400: invalid')) : Promise.resolve({}))
    expect(await addIPSecNetworks(4, ['10.0.0.0/24', 'bad', '10.1.0.0/24'], 'excluded')).toEqual(['bad (invalid)'])
  })
})
