// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

// --- Collaborator mocks ----------------------------------------------------
// The store calls useRouter() at creation time, so vue-router must be mocked
// to return a router whose currentRoute/query/push are controllable.
const routerPush = vi.fn()
const currentRoute = { value: { query: {} as Record<string, unknown> } }
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: routerPush, currentRoute })
}))

// authService is the network seam for login/MFA/refresh/logout.
vi.mock('@/services/auth.service', () => ({
  authService: {
    login: vi.fn(),
    logout: vi.fn(),
    verifyTOTP: vi.fn(),
    verifyBackupCode: vi.fn(),
    refreshToken: vi.fn()
  }
}))

// loadUserAvatar / loadUserFromToken pull apiRequest in via dynamic import.
vi.mock('@/config/api', () => ({ apiRequest: vi.fn() }))

import { authService } from '@/services/auth.service'
import { apiRequest } from '@/config/api'
import { useAuthStore } from './auth'

// Build a signed-looking JWT with the given exp (seconds). Only the payload is
// real base64url JSON; the header/sig are placeholders -- decodeJWT only reads
// the payload segment.
function makeJWT (payload: Record<string, unknown>): string {
  const b64 = (o: unknown) =>
    btoa(JSON.stringify(o)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
  return `${b64({ alg: 'HS256', typ: 'JWT' })}.${b64(payload)}.sig`
}

describe('auth store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    localStorage.clear()
    currentRoute.value.query = {}
    // Silence the jsdom "navigation not implemented" noise from logout flows.
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  describe('initial state + isAuthenticated', () => {
    it('is unauthenticated with no token/user', () => {
      const store = useAuthStore()
      expect(store.isAuthenticated).toBe(false)
      expect(store.user).toBeNull()
      expect(store.token).toBeNull()
    })
  })

  describe('userRoles getter', () => {
    it('returns [] when no user', () => {
      const store = useAuthStore()
      expect(store.userRoles).toEqual([])
    })

    it('reads an array roles field', () => {
      const store = useAuthStore()
      store.user = { roles: ['admin', 'user'] } as any
      expect(store.userRoles).toEqual(['admin', 'user'])
    })

    it('wraps a single string role into an array', () => {
      const store = useAuthStore()
      store.user = { role: 'api' } as any
      expect(store.userRoles).toEqual(['api'])
    })
  })

  describe('hasRole / hasPermission getters', () => {
    it('hasRole reflects the user roles', () => {
      const store = useAuthStore()
      store.user = { roles: ['admin'] } as any
      expect(store.hasRole('admin')).toBe(true)
      expect(store.hasRole('user')).toBe(false)
    })

    it('hasPermission checks the permissions list with a safe default', () => {
      const store = useAuthStore()
      expect(store.hasPermission('anything')).toBe(false)
      store.user = { permissions: ['servers:read'] } as any
      expect(store.hasPermission('servers:read')).toBe(true)
      expect(store.hasPermission('servers:write')).toBe(false)
    })
  })

  describe('login - MFA branch', () => {
    it('stores intermediate state and does not complete login when MFA is required', async () => {
      ;(authService.login as any).mockResolvedValue({
        success: true,
        requires_mfa: true,
        token: 'intermediate-token',
        available_methods: ['totp', 'backup-code'],
        preferred_method: 'totp'
      })
      const store = useAuthStore()
      const res = await store.login({ email: 'a@b.c', password: 'x' } as any)
      expect(store.requiresMFA).toBe(true)
      expect(store.intermediateToken).toBe('intermediate-token')
      expect(store.availableMFAMethods).toEqual(['totp', 'backup-code'])
      expect(store.preferredMFAMethod).toBe('totp')
      expect(store.isAuthenticated).toBe(false)
      expect(res.requires_mfa).toBe(true)
      expect(store.isLoading).toBe(false)
    })

    it('defaults preferred method to the first available when none specified', async () => {
      ;(authService.login as any).mockResolvedValue({
        success: true,
        requires_mfa: true,
        token: 't',
        available_methods: ['backup-code']
      })
      const store = useAuthStore()
      await store.login({ email: 'a@b.c', password: 'x' } as any)
      expect(store.preferredMFAMethod).toBe('backup-code')
    })
  })

  describe('login - failure handling', () => {
    it('throws and records error when the service reports failure', async () => {
      ;(authService.login as any).mockResolvedValue({ success: false, message: 'bad creds' })
      const store = useAuthStore()
      await expect(store.login({ email: 'a@b.c', password: 'x' } as any)).rejects.toThrow('bad creds')
      expect(store.error).toBe('bad creds')
      expect(store.isLoading).toBe(false)
    })

    it('propagates a thrown network error', async () => {
      ;(authService.login as any).mockRejectedValue(new Error('network down'))
      const store = useAuthStore()
      await expect(store.login({ email: 'a@b.c', password: 'x' } as any)).rejects.toThrow('network down')
      expect(store.error).toBe('network down')
    })
  })

  describe('login - happy path (no MFA, role-based redirect)', () => {
    it('completes login in-memory and routes by role', async () => {
      vi.useFakeTimers()
      const token = makeJWT({ exp: Math.floor(Date.now() / 1000) + 3600 })
      ;(authService.login as any).mockResolvedValue({
        success: true,
        requires_mfa: false,
        token,
        refresh_token: 'refresh-1',
        user: { id: '1', email: 'a@b.c', role: 'admin', avatar: 'data:avatar' }
      })
      const store = useAuthStore()
      await store.login({ email: 'a@b.c', password: 'x' } as any)
      // Session state lives in-memory; auth is carried by the httpOnly cookie, so
      // nothing is written to localStorage anymore.
      expect(store.token).toBe(token)
      expect(store.user?.email).toBe('a@b.c')
      expect(store.isAuthenticated).toBe(true)
      expect(routerPush).toHaveBeenCalledWith('/dashboard')
    })
  })

  describe('verifyMFA', () => {
    it('rejects an unsupported method', async () => {
      const store = useAuthStore()
      store.intermediateToken = 'it'
      await expect(store.verifyMFA('carrier-pigeon', '000000')).rejects.toThrow('Unsupported MFA method')
      expect(store.error).toBe('Unsupported MFA method')
    })

    it('throws when the TOTP verification is unsuccessful', async () => {
      ;(authService.verifyTOTP as any).mockResolvedValue({ success: false, message: 'invalid code' })
      const store = useAuthStore()
      store.intermediateToken = 'it'
      await expect(store.verifyMFA('totp', '123456')).rejects.toThrow('invalid code')
    })

    it('completes login and clears MFA state on a successful TOTP', async () => {
      vi.useFakeTimers()
      const token = makeJWT({ exp: Math.floor(Date.now() / 1000) + 3600 })
      ;(authService.verifyTOTP as any).mockResolvedValue({
        success: true,
        token,
        refresh_token: 'r2',
        user: { id: '2', email: 'm@f.a', role: 'user', avatar: 'x' }
      })
      const store = useAuthStore()
      store.requiresMFA = true
      store.intermediateToken = 'it'
      store.availableMFAMethods = ['totp']
      await store.verifyMFA('totp', '654321')
      expect(store.token).toBe(token)
      expect(store.requiresMFA).toBe(false)
      expect(store.intermediateToken).toBeNull()
      expect(store.availableMFAMethods).toEqual([])
      expect(routerPush).toHaveBeenCalledWith('/portal') // role: user
    })
  })

  describe('register / changePassword (not yet implemented)', () => {
    it('register rejects with a not-implemented error', async () => {
      const store = useAuthStore()
      await expect(store.register({} as any)).rejects.toThrow('Registration not yet implemented')
      expect(store.error).toBe('Registration not yet implemented')
    })

    it('changePassword rejects with a not-implemented error', async () => {
      const store = useAuthStore()
      await expect(store.changePassword('old', 'new')).rejects.toThrow('Password change not yet implemented')
    })
  })

  describe('updateProfile', () => {
    it('merges into the current user in-memory', async () => {
      const store = useAuthStore()
      store.user = { id: '1', email: 'a@b.c', role: 'admin' } as any
      const ok = await store.updateProfile({ email: 'new@b.c' } as any)
      expect(ok).toBe(true)
      expect(store.user?.email).toBe('new@b.c')
    })

    it('returns true even with no current user (no-op merge)', async () => {
      const store = useAuthStore()
      await expect(store.updateProfile({ email: 'x' } as any)).resolves.toBe(true)
    })
  })

  describe('session renewal', () => {
    const me = (minutes: number) => ({
      ok: true,
      status: 200,
      json: async () => ({ user: { id: 'u1', role: 'user' }, session: { expires_at: '2030-01-01T00:00:00Z', timeout_minutes: minutes } })
    })
    const refreshed = { ok: true, status: 200, json: async () => ({ token: 't2', refresh_token: 'r2' }) }

    it('exchanges the cookie and learns the new end of the session', async () => {
      const fetchMock = vi.fn().mockResolvedValueOnce(refreshed).mockResolvedValueOnce(me(30))
      vi.stubGlobal('fetch', fetchMock)
      const store = useAuthStore()
      expect(await store.renewSession()).toBe(true)
      expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/auth/refresh')
      expect(store.token).toBe('t2')
      expect(store.sessionExpiresAt).toBe(Date.parse('2030-01-01T00:00:00Z'))
      expect(localStorage.getItem('session-timeout-minutes')).toBe('30')
    })

    it('tells a refusal from a server that cannot be reached', async () => {
      const store = useAuthStore()
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 401 }))
      expect(await store.renewSession()).toBe(false)
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 502 }))
      await expect(store.renewSession()).rejects.toThrow('502')
    })

    it('after a reload only renews the expired session of someone who is never signed out', async () => {
      const denied = { ok: false, status: 401 }
      const fetchMock = vi.fn().mockResolvedValue(denied)
      vi.stubGlobal('fetch', fetchMock)
      localStorage.setItem('session-timeout-minutes', '30')
      await useAuthStore().initAuth()
      expect(fetchMock).toHaveBeenCalledTimes(1)

      setActivePinia(createPinia())
      localStorage.setItem('session-timeout-minutes', '0')
      vi.stubGlobal('fetch', vi.fn()
        .mockResolvedValueOnce(denied).mockResolvedValueOnce(refreshed).mockResolvedValue(me(0)))
      const store = useAuthStore()
      await store.initAuth()
      expect(store.isAuthenticated).toBe(true)
    })
  })

  describe('initAuth', () => {
    it('hydrates the user from /api/v1/auth/me and marks initialized', async () => {
      // Cookie-authenticated probe: the httpOnly auth-token cookie carries auth, so
      // initAuth rehydrates the user from /api/v1/auth/me -- not from localStorage.
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ success: true, user: { id: '1', email: 'a@b.c', role: 'admin' } })
      }) as any
      const store = useAuthStore()
      await store.initAuth()
      expect(store.user?.email).toBe('a@b.c')
      expect(store.isAuthenticated).toBe(true)
      expect(store.isInitialized).toBe(true)
    })

    it('leaves the user null when /api/v1/auth/me is not ok (logged out)', async () => {
      global.fetch = vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) }) as any
      const store = useAuthStore()
      await store.initAuth()
      expect(store.user).toBeNull()
      expect(store.isAuthenticated).toBe(false)
      expect(store.isInitialized).toBe(true)
    })

    it('is idempotent once initialized', async () => {
      const fetchMock = vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) })
      global.fetch = fetchMock as any
      const store = useAuthStore()
      await store.initAuth()
      expect(store.isInitialized).toBe(true)
      const callsAfterFirst = fetchMock.mock.calls.length
      // A second call returns early without probing /api/v1/auth/me again.
      await store.initAuth()
      expect(fetchMock.mock.calls.length).toBe(callsAfterFirst)
      expect(store.user).toBeNull()
    })
  })

  describe('loadUserAvatar', () => {
    it('does nothing without an authenticated user', async () => {
      const store = useAuthStore()
      await store.loadUserAvatar()
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('writes the avatar onto the user when the API returns one', async () => {
      // The guard is on the hydrated user (not a JS token); set it in-memory.
      ;(apiRequest as any).mockResolvedValue({ success: true, avatar: 'data:img' })
      const store = useAuthStore()
      store.user = { id: '1', email: 'a@b.c' } as any
      await store.loadUserAvatar()
      expect(store.user?.avatar).toBe('data:img')
    })
  })

  describe('loadUserFromToken', () => {
    it('throws and nulls the user when /api/v1/auth/me is not ok', async () => {
      global.fetch = vi.fn().mockResolvedValue({ ok: false, json: async () => ({}) }) as any
      const store = useAuthStore()
      await expect(store.loadUserFromToken()).rejects.toThrow()
      expect(store.user).toBeNull()
    })

    it('loads the user from /api/v1/auth/me on success', async () => {
      // OAuth callback path: the backend set the auth-token cookie, so the user is
      // hydrated from the cookie-authenticated probe, not from localStorage.
      global.fetch = vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ success: true, user: { id: '9', email: 'p@q.r' } })
      }) as any
      const store = useAuthStore()
      await store.loadUserFromToken()
      expect(store.user?.email).toBe('p@q.r')
      expect(store.isInitialized).toBe(true)
    })

    it('throws when the probe is ok but carries no user', async () => {
      global.fetch = vi.fn().mockResolvedValue({ ok: true, json: async () => ({ success: true }) }) as any
      const store = useAuthStore()
      await expect(store.loadUserFromToken()).rejects.toThrow()
      expect(store.user).toBeNull()
    })
  })
})
