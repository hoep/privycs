import { describe, it, expect, vi, beforeEach } from 'vitest'

// passkeyApi.js imports apiRequest from '../config/api.js' (WITH the .js
// extension). The mock specifier must match exactly.
vi.mock('../config/api.js', () => ({
  apiRequest: vi.fn()
}))

import { apiRequest } from '../config/api.js'
import passkeyApi from './passkeyApi'

describe('passkeyApi', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('beginRegistration', () => {
    it('should POST the register/begin endpoint', async () => {
      apiRequest.mockResolvedValue({ success: true })
      const r = await passkeyApi.beginRegistration()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/passkey/register/begin', {
        method: 'POST'
      })
      expect(r).toEqual({ success: true })
    })
  })

  describe('finishRegistration', () => {
    it('should POST session_id, name and credential', async () => {
      apiRequest.mockResolvedValue({ success: true })
      const cred = { id: 'c1' }
      await passkeyApi.finishRegistration('sess-1', 'My Key', cred)
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/passkey/register/finish', {
        method: 'POST',
        body: JSON.stringify({ session_id: 'sess-1', name: 'My Key', credential: cred })
      })
    })
  })

  describe('beginLogin', () => {
    it('should send an email body when the identifier contains @', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.beginLogin('user@example.com')
      const [url, opts] = apiRequest.mock.calls[0]
      expect(url).toBe('/api/v1/auth/passkey/login/begin')
      expect(opts.method).toBe('POST')
      expect(JSON.parse(opts.body)).toEqual({ email: 'user@example.com' })
      expect(opts.signal).toBeInstanceOf(AbortSignal)
    })

    it('should send a user_id body when the identifier has no @', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.beginLogin('user_123')
      const body = JSON.parse(apiRequest.mock.calls[0][1].body)
      expect(body).toEqual({ user_id: 'user_123' })
    })

    it('should translate an AbortError into a timeout message', async () => {
      const abort = new Error('aborted')
      abort.name = 'AbortError'
      apiRequest.mockRejectedValue(abort)
      await expect(passkeyApi.beginLogin('user@example.com')).rejects.toThrow(
        'Request timed out. Please check your network connection.'
      )
    })

    it('should rethrow non-abort errors unchanged', async () => {
      apiRequest.mockRejectedValue(new Error('500'))
      await expect(passkeyApi.beginLogin('user@example.com')).rejects.toThrow('500')
    })
  })

  describe('beginUsernamelessLogin', () => {
    it('should POST with usernameless:true', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.beginUsernamelessLogin()
      const body = JSON.parse(apiRequest.mock.calls[0][1].body)
      expect(body).toEqual({ usernameless: true })
    })
  })

  describe('finishLogin', () => {
    it('should include email + session_id + credential for an email identifier', async () => {
      apiRequest.mockResolvedValue({ success: true })
      const cred = { id: 'c1' }
      await passkeyApi.finishLogin('sess-2', 'user@example.com', cred)
      const body = JSON.parse(apiRequest.mock.calls[0][1].body)
      expect(body).toEqual({ session_id: 'sess-2', credential: cred, email: 'user@example.com' })
      expect(apiRequest.mock.calls[0][0]).toBe('/api/v1/auth/passkey/login/finish')
    })

    it('should include user_id for a non-email identifier', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.finishLogin('sess-2', 'uid-9', { id: 'c1' })
      const body = JSON.parse(apiRequest.mock.calls[0][1].body)
      expect(body.user_id).toBe('uid-9')
      expect(body.email).toBeUndefined()
    })
  })

  describe('finishUsernamelessLogin', () => {
    it('should POST session_id, credential and usernameless flag', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.finishUsernamelessLogin('sess-3', { id: 'c1' })
      const body = JSON.parse(apiRequest.mock.calls[0][1].body)
      expect(body).toEqual({ session_id: 'sess-3', credential: { id: 'c1' }, usernameless: true })
    })
  })

  describe('listPasskeys', () => {
    it('should GET the passkey list', async () => {
      apiRequest.mockResolvedValue([])
      await passkeyApi.listPasskeys()
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/passkey/list', { method: 'GET' })
    })
  })

  describe('deletePasskey', () => {
    it('should DELETE the passkey by id', async () => {
      apiRequest.mockResolvedValue({ success: true })
      await passkeyApi.deletePasskey('pk-1')
      expect(apiRequest).toHaveBeenCalledWith('/api/v1/user/passkey/pk-1/delete', {
        method: 'DELETE'
      })
    })

    it('should propagate apiRequest errors', async () => {
      apiRequest.mockRejectedValue(new Error('404'))
      await expect(passkeyApi.deletePasskey('pk-1')).rejects.toThrow('404')
    })
  })

  describe('base64 helpers (round-trip)', () => {
    it('arrayBufferToBase64 then base64ToArrayBuffer should round-trip bytes', () => {
      const original = new Uint8Array([0, 1, 2, 250, 255]).buffer
      const b64 = passkeyApi.arrayBufferToBase64(original)
      expect(typeof b64).toBe('string')
      // base64url: no +, /, or = padding
      expect(b64).not.toMatch(/[+/=]/)
      const back = new Uint8Array(passkeyApi.base64ToArrayBuffer(b64))
      expect(Array.from(back)).toEqual([0, 1, 2, 250, 255])
    })

    it('base64ToArrayBuffer should throw on invalid input', () => {
      expect(() => passkeyApi.base64ToArrayBuffer(null)).toThrow(
        'Invalid base64 input for ArrayBuffer conversion'
      )
    })
  })

  describe('guessDeviceType', () => {
    it('should classify a YubiKey by name', () => {
      expect(passkeyApi.guessDeviceType('My YubiKey 5', null).label).toBe('YubiKey')
    })

    it('should classify Touch/Face ID names as biometric', () => {
      expect(passkeyApi.guessDeviceType('Touch ID', null).type).toBe('biometric')
    })

    it('should classify Windows Hello', () => {
      expect(passkeyApi.guessDeviceType('Windows Login', null).label).toBe('Windows Hello')
    })

    it('should fall back to a generic passkey for unknown names', () => {
      const r = passkeyApi.guessDeviceType('Some Authenticator', null)
      expect(r.type).toBe('unknown')
      expect(r.label).toBe('Passkey')
    })
  })

  describe('getAuthToken', () => {
    it('should prefer localStorage over sessionStorage', () => {
      window.localStorage.setItem('auth-token', 'local-tok')
      expect(passkeyApi.getAuthToken()).toBe('local-tok')
      window.localStorage.removeItem('auth-token')
    })

    it('should fall back to sessionStorage when localStorage is empty', () => {
      window.localStorage.removeItem('auth-token')
      window.sessionStorage.setItem('auth-token', 'sess-tok')
      expect(passkeyApi.getAuthToken()).toBe('sess-tok')
      window.sessionStorage.removeItem('auth-token')
    })
  })
})
