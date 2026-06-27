import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  getOpenVPNInterfaces,
  getOpenVPNInterface,
  createOpenVPNInterface,
  updateOpenVPNInterface,
  deleteOpenVPNInterface,
  startOpenVPNInterface,
  stopOpenVPNInterface,
  restartOpenVPNInterface,
  reloadOpenVPNInterface,
  getOpenVPNInterfaceStatus,
  setOpenVPNAutostart,
  getOpenVPNClients,
  getOpenVPNClient,
  createOpenVPNClient,
  updateOpenVPNClient,
  deleteOpenVPNClient,
  disconnectOpenVPNClient,
  regenerateOpenVPNClientCert,
  revokeOpenVPNClientCert,
  downloadOpenVPNClientConfig,
  getOpenVPNClientQRCode,
  getUserOpenVPNConfigs,
  getOpenVPNCAs,
  getOpenVPNCA,
  createOpenVPNCA,
  deleteOpenVPNCA,
  renameOpenVPNCA,
  getOpenVPNCRL,
  generateOpenVPNDH,
  generateOpenVPNTLSAuth,
  updateOpenVPNCRL,
  getOpenVPNMetrics,
  getOpenVPNTopClients,
  getOpenVPNConnectionHistory,
  getOpenVPNHooks,
  updateOpenVPNHook
} from './openvpnApi'

// openvpnApi.js imports from '@/config/api' (no .js extension) -- mock that
// exact specifier so the SUT's apiRequest is the mocked one.
vi.mock('@/config/api', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '@/config/api'

const API_BASE = '/api/v1/openvpn'

describe('openvpnApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('interface management', () => {
    it('getOpenVPNInterfaces forwards params', async () => {
      apiRequest.mockResolvedValue({ status: 'success', data: { interfaces: [] } })
      const params = { agent_id: 'a1', status: 'active' }
      const res = await getOpenVPNInterfaces(params)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'GET', params })
      expect(res).toEqual({ status: 'success', data: { interfaces: [] } })
    })

    it('getOpenVPNInterfaces defaults params to empty object', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNInterfaces()
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'GET', params: {} })
    })

    it('getOpenVPNInterface requires id', async () => {
      await expect(getOpenVPNInterface()).rejects.toThrow('Interface ID is required')
    })

    it('getOpenVPNInterface fetches by id', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNInterface('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1`, { method: 'GET' })
    })

    it('createOpenVPNInterface requires agent_id', async () => {
      await expect(createOpenVPNInterface({})).rejects.toThrow('Agent ID is required')
    })

    it('createOpenVPNInterface requires interface_name', async () => {
      await expect(createOpenVPNInterface({ agent_id: 'a1' })).rejects.toThrow('Interface name is required')
    })

    it('createOpenVPNInterface requires listen_port for server mode', async () => {
      await expect(
        createOpenVPNInterface({ agent_id: 'a1', interface_name: 'vpn0' })
      ).rejects.toThrow('Listen port is required for server and hybrid modes')
    })

    it('createOpenVPNInterface allows client mode without listen_port', async () => {
      apiRequest.mockResolvedValue({})
      const data = { agent_id: 'a1', interface_name: 'vpn0', interface_mode: 'client' }
      await createOpenVPNInterface(data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'POST', data })
    })

    it('createOpenVPNInterface rejects out-of-range listen_port', async () => {
      await expect(
        createOpenVPNInterface({ agent_id: 'a1', interface_name: 'vpn0', listen_port: 70000 })
      ).rejects.toThrow('Listen port must be between 1 and 65535')
    })

    it('createOpenVPNInterface posts valid data', async () => {
      apiRequest.mockResolvedValue({})
      const data = { agent_id: 'a1', interface_name: 'vpn0', listen_port: 1194 }
      await createOpenVPNInterface(data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces`, { method: 'POST', data })
    })

    it('updateOpenVPNInterface requires id', async () => {
      await expect(updateOpenVPNInterface(null, {})).rejects.toThrow('Interface ID is required')
    })

    it('updateOpenVPNInterface PUTs partial data', async () => {
      apiRequest.mockResolvedValue({})
      await updateOpenVPNInterface('if-1', { max_clients: 5 })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1`, {
        method: 'PUT',
        data: { max_clients: 5 }
      })
    })

    it('deleteOpenVPNInterface requires id', async () => {
      await expect(deleteOpenVPNInterface()).rejects.toThrow('Interface ID is required')
    })

    it('deleteOpenVPNInterface DELETEs', async () => {
      apiRequest.mockResolvedValue({})
      await deleteOpenVPNInterface('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1`, { method: 'DELETE' })
    })
  })

  describe('interface control', () => {
    it.each([
      ['startOpenVPNInterface', startOpenVPNInterface, 'start'],
      ['stopOpenVPNInterface', stopOpenVPNInterface, 'stop'],
      ['restartOpenVPNInterface', restartOpenVPNInterface, 'restart'],
      ['reloadOpenVPNInterface', reloadOpenVPNInterface, 'reload']
    ])('%s POSTs to the control endpoint', async (_name, fn, action) => {
      apiRequest.mockResolvedValue({})
      await fn('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/${action}`, { method: 'POST' })
    })

    it.each([
      ['startOpenVPNInterface', startOpenVPNInterface],
      ['stopOpenVPNInterface', stopOpenVPNInterface],
      ['restartOpenVPNInterface', restartOpenVPNInterface],
      ['reloadOpenVPNInterface', reloadOpenVPNInterface]
    ])('%s requires id', async (_name, fn) => {
      await expect(fn()).rejects.toThrow('Interface ID is required')
    })

    it('getOpenVPNInterfaceStatus GETs status', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNInterfaceStatus('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/status`, { method: 'GET' })
    })

    it('setOpenVPNAutostart requires boolean', async () => {
      await expect(setOpenVPNAutostart('if-1', 'yes')).rejects.toThrow('Autostart must be a boolean value')
    })

    it('setOpenVPNAutostart PUTs autostart', async () => {
      apiRequest.mockResolvedValue({})
      await setOpenVPNAutostart('if-1', true)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/autostart`, {
        method: 'PUT',
        data: { autostart: true }
      })
    })
  })

  describe('client management', () => {
    it('getOpenVPNClients forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNClients({ interface_id: 'if-1' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/clients`, {
        method: 'GET',
        params: { interface_id: 'if-1' }
      })
    })

    it('getOpenVPNClient requires id', async () => {
      await expect(getOpenVPNClient()).rejects.toThrow('Client ID is required')
    })

    it('createOpenVPNClient requires interfaceId', async () => {
      await expect(createOpenVPNClient('', { client_name: 'c1' })).rejects.toThrow('Interface ID is required')
    })

    it('createOpenVPNClient requires client_name', async () => {
      await expect(createOpenVPNClient('if-1', {})).rejects.toThrow('Client name is required')
    })

    it('createOpenVPNClient rejects invalid client_name', async () => {
      await expect(
        createOpenVPNClient('if-1', { client_name: 'bad name!' })
      ).rejects.toThrow('Client name can only contain letters, numbers, dots, dashes, and underscores')
    })

    it('createOpenVPNClient POSTs to interface clients endpoint', async () => {
      apiRequest.mockResolvedValue({})
      const data = { client_name: 'valid_name.1' }
      await createOpenVPNClient('if-1', data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/clients`, { method: 'POST', data })
    })

    it('updateOpenVPNClient PUTs', async () => {
      apiRequest.mockResolvedValue({})
      await updateOpenVPNClient('c1', { assigned_ip: '10.8.0.5' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/clients/c1`, {
        method: 'PUT',
        data: { assigned_ip: '10.8.0.5' }
      })
    })

    it.each([
      ['deleteOpenVPNClient', deleteOpenVPNClient, 'DELETE', ''],
      ['disconnectOpenVPNClient', disconnectOpenVPNClient, 'POST', '/disconnect'],
      ['regenerateOpenVPNClientCert', regenerateOpenVPNClientCert, 'POST', '/regenerate-cert'],
      ['revokeOpenVPNClientCert', revokeOpenVPNClientCert, 'POST', '/revoke']
    ])('%s targets client endpoint', async (_name, fn, method, suffix) => {
      apiRequest.mockResolvedValue({})
      await fn('c1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/clients/c1${suffix}`, { method })
    })

    it('getOpenVPNClientQRCode GETs qrcode', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNClientQRCode('c1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/clients/c1/qrcode`, { method: 'GET' })
    })

    it('getUserOpenVPNConfigs requires userId', async () => {
      await expect(getUserOpenVPNConfigs()).rejects.toThrow('User ID is required')
    })

    it('getUserOpenVPNConfigs GETs user configs', async () => {
      apiRequest.mockResolvedValue({})
      await getUserOpenVPNConfigs('u1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/users/u1/configs`, { method: 'GET' })
    })
  })

  describe('downloadOpenVPNClientConfig', () => {
    let originalFetch
    beforeEach(() => {
      originalFetch = global.fetch
      window.localStorage.setItem('auth-token', 'jwt-token')
    })
    afterEach(() => {
      global.fetch = originalFetch
      window.localStorage.removeItem('auth-token')
    })

    it('requires id', async () => {
      await expect(downloadOpenVPNClientConfig()).rejects.toThrow('Client ID is required')
    })

    it('fetches config with bearer token and returns text', async () => {
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        text: vi.fn().mockResolvedValue('client\nremote ...')
      })
      const result = await downloadOpenVPNClientConfig('c1')
      expect(global.fetch).toHaveBeenCalledWith(
        `${API_BASE}/clients/c1/config`,
        expect.objectContaining({
          method: 'GET',
          headers: { Authorization: 'Bearer jwt-token' }
        })
      )
      expect(result).toBe('client\nremote ...')
    })

    it('throws with status on non-ok response', async () => {
      global.fetch = vi.fn().mockResolvedValue({ ok: false, status: 404, statusText: 'Not Found' })
      await expect(downloadOpenVPNClientConfig('c1')).rejects.toThrow('Failed to download config: Not Found')
    })
  })

  describe('PKI management', () => {
    it('getOpenVPNCAs forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNCAs({ agent_id: 'a1' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas`, { method: 'GET', params: { agent_id: 'a1' } })
    })

    it('getOpenVPNCA requires id', async () => {
      await expect(getOpenVPNCA()).rejects.toThrow('CA ID is required')
    })

    it('createOpenVPNCA requires name', async () => {
      await expect(createOpenVPNCA({ agent_id: 'a1' })).rejects.toThrow('CA name is required')
    })

    it('createOpenVPNCA requires agent_id', async () => {
      await expect(createOpenVPNCA({ name: 'CA' })).rejects.toThrow('Agent ID is required')
    })

    it('createOpenVPNCA rejects invalid key_size', async () => {
      await expect(createOpenVPNCA({ name: 'CA', agent_id: 'a1', key_size: 1024 })).rejects.toThrow(
        'Key size must be 2048 or 4096'
      )
    })

    it('createOpenVPNCA POSTs', async () => {
      apiRequest.mockResolvedValue({})
      const data = { name: 'CA', agent_id: 'a1', key_size: 4096 }
      await createOpenVPNCA(data)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas`, { method: 'POST', data })
    })

    it('deleteOpenVPNCA DELETEs', async () => {
      apiRequest.mockResolvedValue({})
      await deleteOpenVPNCA('ca-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1`, { method: 'DELETE' })
    })

    it('renameOpenVPNCA requires new name', async () => {
      await expect(renameOpenVPNCA('ca-1', '   ')).rejects.toThrow('New name is required')
    })

    it('renameOpenVPNCA PATCHes trimmed name', async () => {
      apiRequest.mockResolvedValue({})
      await renameOpenVPNCA('ca-1', '  New CA  ')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/rename`, {
        method: 'PATCH',
        data: { name: 'New CA' }
      })
    })

    it('getOpenVPNCRL omits params when no format', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNCRL('ca-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/crl`, { method: 'GET' })
    })

    it('getOpenVPNCRL passes format param when provided', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNCRL('ca-1', 'json')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/crl`, {
        method: 'GET',
        params: { format: 'json' }
      })
    })

    it('generateOpenVPNDH rejects invalid key size', async () => {
      await expect(generateOpenVPNDH('ca-1', 1024)).rejects.toThrow('Key size must be 2048 or 4096')
    })

    it('generateOpenVPNDH POSTs default key size', async () => {
      apiRequest.mockResolvedValue({})
      await generateOpenVPNDH('ca-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/generate-dh`, {
        method: 'POST',
        data: { key_size: 2048 }
      })
    })

    it('generateOpenVPNTLSAuth POSTs', async () => {
      apiRequest.mockResolvedValue({})
      await generateOpenVPNTLSAuth('ca-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/generate-tls-auth`, { method: 'POST' })
    })

    it('updateOpenVPNCRL POSTs', async () => {
      apiRequest.mockResolvedValue({})
      await updateOpenVPNCRL('ca-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/cas/ca-1/update-crl`, { method: 'POST' })
    })
  })

  describe('analytics & hooks', () => {
    it('getOpenVPNMetrics forwards params', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNMetrics({ agent_id: 'a1' })
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/metrics`, { method: 'GET', params: { agent_id: 'a1' } })
    })

    it('getOpenVPNTopClients rejects out-of-range limit', async () => {
      await expect(getOpenVPNTopClients('if-1', 200)).rejects.toThrow('Limit must be between 1 and 100')
    })

    it('getOpenVPNTopClients GETs with default limit', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNTopClients('if-1')
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/top-clients`, {
        method: 'GET',
        params: { limit: 10 }
      })
    })

    it('getOpenVPNConnectionHistory rejects out-of-range hours', async () => {
      await expect(getOpenVPNConnectionHistory('if-1', 1000)).rejects.toThrow('Hours must be between 1 and 720')
    })

    it('getOpenVPNConnectionHistory GETs with hours', async () => {
      apiRequest.mockResolvedValue({})
      await getOpenVPNConnectionHistory('if-1', 48)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/connection-history`, {
        method: 'GET',
        params: { hours: 48 }
      })
    })

    it('getOpenVPNHooks requires interfaceId', async () => {
      await expect(getOpenVPNHooks()).rejects.toThrow('Interface ID is required')
    })

    it('updateOpenVPNHook rejects invalid hook type', async () => {
      await expect(updateOpenVPNHook('if-1', 'bogus', {})).rejects.toThrow(
        'Hook type must be one of: client-connect, client-disconnect, auth'
      )
    })

    it('updateOpenVPNHook PUTs hook config', async () => {
      apiRequest.mockResolvedValue({})
      const config = { enabled: true, script: '/x.sh' }
      await updateOpenVPNHook('if-1', 'auth', config)
      expect(apiRequest).toHaveBeenCalledWith(`${API_BASE}/interfaces/if-1/hooks/auth`, {
        method: 'PUT',
        data: config
      })
    })
  })

  it('propagates apiRequest errors', async () => {
    apiRequest.mockRejectedValue(new Error('boom'))
    await expect(getOpenVPNInterfaces()).rejects.toThrow('boom')
  })
})
