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
    it('completes login, persists tokens and routes by role', async () => {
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
      expect(store.token).toBe(token)
      expect(store.user?.email).toBe('a@b.c')
      expect(store.isAuthenticated).toBe(true)
      expect(localStorage.getItem('auth-token')).toBe(token)
      expect(localStorage.getItem('refresh-token')).toBe('refresh-1')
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
    it('merges into the current user and persists', async () => {
      const store = useAuthStore()
      store.user = { id: '1', email: 'a@b.c', role: 'admin' } as any
      const ok = await store.updateProfile({ email: 'new@b.c' } as any)
      expect(ok).toBe(true)
      expect(store.user?.email).toBe('new@b.c')
      expect(JSON.parse(localStorage.getItem('user') as string).email).toBe('new@b.c')
    })

    it('returns true even with no current user (no-op merge)', async () => {
      const store = useAuthStore()
      await expect(store.updateProfile({ email: 'x' } as any)).resolves.toBe(true)
    })
  })

  describe('refreshAccessToken', () => {
    it('throws when no refresh token is available', async () => {
      const store = useAuthStore()
      await expect(store.refreshAccessToken()).rejects.toThrow('No refresh token available')
    })

    it('updates tokens on a successful refresh', async () => {
      vi.useFakeTimers()
      const newToken = makeJWT({ exp: Math.floor(Date.now() / 1000) + 3600 })
      ;(authService.refreshToken as any).mockResolvedValue({ token: newToken, refresh_token: 'r-new' })
      const store = useAuthStore()
      // refreshToken is an internal ref; hydrate it via initAuth from localStorage.
      localStorage.setItem('auth-token', 'old')
      localStorage.setItem('refresh-token', 'r-old')
      localStorage.setItem('user', JSON.stringify({ id: '1', role: 'admin' }))
      await store.initAuth()
      const res = await store.refreshAccessToken()
      expect(res.token).toBe(newToken)
      expect(store.token).toBe(newToken)
      expect(localStorage.getItem('auth-token')).toBe(newToken)
      expect(localStorage.getItem('refresh-token')).toBe('r-new')
    })
  })

  describe('initAuth', () => {
    it('hydrates user/token from localStorage and marks initialized', async () => {
      vi.useFakeTimers()
      ;(apiRequest as any).mockResolvedValue({ success: false })
      const token = makeJWT({ exp: Math.floor(Date.now() / 1000) + 3600 })
      localStorage.setItem('auth-token', token)
      localStorage.setItem('refresh-token', 'r')
      localStorage.setItem('user', JSON.stringify({ id: '1', email: 'a@b.c', role: 'admin' }))
      const store = useAuthStore()
      await store.initAuth()
      expect(store.token).toBe(token)
      expect(store.user?.email).toBe('a@b.c')
      expect(store.isInitialized).toBe(true)
    })

    it('clears state when the stored user JSON is corrupt', async () => {
      localStorage.setItem('auth-token', 'tok')
      localStorage.setItem('user', '{not-json')
      const store = useAuthStore()
      await store.initAuth()
      expect(store.user).toBeNull()
      expect(store.token).toBeNull()
      expect(localStorage.getItem('auth-token')).toBeNull()
      expect(store.isInitialized).toBe(true)
    })

    it('is idempotent once initialized', async () => {
      const store = useAuthStore()
      await store.initAuth()
      expect(store.isInitialized).toBe(true)
      // A second call returns early without touching localStorage again.
      localStorage.setItem('auth-token', 'late')
      localStorage.setItem('user', JSON.stringify({ id: 'x' }))
      await store.initAuth()
      expect(store.token).toBeNull()
    })
  })

  describe('loadUserAvatar', () => {
    it('does nothing without an authenticated user/token', async () => {
      const store = useAuthStore()
      await store.loadUserAvatar()
      expect(apiRequest).not.toHaveBeenCalled()
    })

    it('writes the avatar onto the user when the API returns one', async () => {
      // Hydrate token + user via initAuth, then resolve the avatar fetch.
      localStorage.setItem('auth-token', 'tok')
      localStorage.setItem('user', JSON.stringify({ id: '1', email: 'a@b.c' }))
      ;(apiRequest as any).mockResolvedValue({ success: true, avatar: 'data:img' })
      const store = useAuthStore()
      await store.initAuth()
      await store.loadUserAvatar()
      expect(store.user?.avatar).toBe('data:img')
    })
  })

  describe('loadUserFromToken', () => {
    it('throws when no token is stored', async () => {
      const store = useAuthStore()
      await expect(store.loadUserFromToken()).rejects.toThrow('No token found')
    })

    it('loads the profile and sets the user on success', async () => {
      vi.useFakeTimers()
      const token = makeJWT({ exp: Math.floor(Date.now() / 1000) + 3600 })
      localStorage.setItem('auth-token', token)
      ;(apiRequest as any).mockResolvedValue({ success: true, profile: { id: '9', email: 'p@q.r' } })
      const store = useAuthStore()
      await store.loadUserFromToken()
      expect(store.user?.email).toBe('p@q.r')
      expect(store.token).toBe(token)
    })

    it('clears the invalid token when the profile load fails', async () => {
      localStorage.setItem('auth-token', 'bad')
      ;(apiRequest as any).mockResolvedValue({ success: false })
      const store = useAuthStore()
      await expect(store.loadUserFromToken()).rejects.toThrow()
      expect(localStorage.getItem('auth-token')).toBeNull()
      expect(store.token).toBeNull()
    })
  })
})
