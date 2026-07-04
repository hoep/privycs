// Auth Store - Privycs
// Centralized authentication state management

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import type { User, LoginCredentials, AuthToken } from '@/types/auth'
import { authService } from '@/services/auth.service'

export const useAuthStore = defineStore('auth', () => {
  // State
  const user = ref<User | null>(null)
  const token = ref<string | null>(null)
  const refreshToken = ref<string | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const isInitialized = ref(false)
  const tokenExpirationTimer = ref<NodeJS.Timeout | null>(null)

  // Router instance
  const router = useRouter()

  // Computed
  // Auth is proven by the httpOnly auth-token cookie plus a user hydrated from the
  // cookie-authenticated /api/v1/auth/me probe (initAuth). token.value is only an
  // in-session convenience and is null after a hard reload, so isAuthenticated keys
  // off user.value alone -- the JWT is never persisted to localStorage.
  const isAuthenticated = computed(() => !!user.value)

  const userRoles = computed(() => {
    if (!user.value) return []
    // Handle both array (roles) and string (role) from backend
    if (Array.isArray((user.value as any).roles)) return (user.value as any).roles
    if (user.value.role) return [user.value.role]
    return []
  })

  const hasRole = computed(() => (role: string) => {
    return userRoles.value.includes(role)
  })

  const hasPermission = computed(() => (permission: string) => {
    return user.value?.permissions?.includes(permission) || false
  })

  // MFA state
  const requiresMFA = ref(false)
  const intermediateToken = ref<string | null>(null)
  const availableMFAMethods = ref<string[]>([])
  const preferredMFAMethod = ref<string>('')

  // Token expiration utilities
  function decodeJWT(token: string): any {
    try {
      const parts = token.split('.')
      if (parts.length !== 3) return null

      const payload = parts[1]
      const decoded = atob(payload.replace(/-/g, '+').replace(/_/g, '/'))
      return JSON.parse(decoded)
    } catch (error) {
      console.error('Failed to decode JWT token:', error)
      return null
    }
  }

  function setTokenExpirationTimer(token: string) {
    // Clear existing timer
    if (tokenExpirationTimer.value) {
      clearTimeout(tokenExpirationTimer.value)
      tokenExpirationTimer.value = null
    }

    const payload = decodeJWT(token)
    if (!payload || !payload.exp) {
      console.warn('Token has no expiration time')
      return
    }

    const expirationTime = payload.exp * 1000 // Convert to milliseconds
    const currentTime = Date.now()
    const timeUntilExpiration = expirationTime - currentTime

    if (timeUntilExpiration <= 0) {
      silentLogout()
      return
    }

    // Log out 30 seconds before token expires to prevent race conditions
    const logoutDelay = Math.max(timeUntilExpiration - 30000, 0)


    tokenExpirationTimer.value = setTimeout(() => {
      silentLogout()
    }, logoutDelay)
  }

  // Actions
  async function login(credentials: LoginCredentials) {
    isLoading.value = true
    error.value = null

    try {
      const response = await authService.login(credentials)

      if (!response.success) {
        throw new Error(response.message)
      }

      // Check if MFA is required
      if (response.requires_mfa) {
        requiresMFA.value = true
        intermediateToken.value = response.token
        availableMFAMethods.value = response.available_methods || []
        preferredMFAMethod.value = response.preferred_method || (availableMFAMethods.value.length > 0 ? availableMFAMethods.value[0] : '')
        return response
      }

      // Complete login
      await completeLogin(response)
      return response
    } catch (err: any) {
      error.value = err.message || 'Login failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function verifyMFA(method: string, code: string) {
    isLoading.value = true
    error.value = null

    try {
      let response

      if (method === 'totp') {
        response = await authService.verifyTOTP(intermediateToken.value!, code)
      } else if (method === 'backup-code') {
        response = await authService.verifyBackupCode(intermediateToken.value!, code)
      } else if (method === 'passkey') {
        // For passkey MFA, we need to trigger WebAuthn authentication
        const { passkeyApi } = await import('@/services/passkeyApi.js')

        // Extract user info from intermediate token to get email/userID
        let userIdentifier = ''
        try {
          if (intermediateToken.value && typeof intermediateToken.value === 'string' && intermediateToken.value.includes('.')) {
            const tokenParts = intermediateToken.value.split('.')
            if (tokenParts.length >= 2) {
              const tokenPayload = JSON.parse(atob(tokenParts[1]))
              userIdentifier = tokenPayload.email || tokenPayload.sub
            }
          }
        } catch (error) {
          console.error('JWT token parsing error:', error)
        }

        if (!userIdentifier) {
          throw new Error('Invalid token - unable to extract user identifier')
        }

        // Perform passkey authentication
        const passkeyResponse = await passkeyApi.authenticateWithPasskey(userIdentifier)

        // If successful, return the passkey response
        response = passkeyResponse
      } else {
        throw new Error('Unsupported MFA method')
      }

      if (!response.success) {
        throw new Error(response.message)
      }

      // Complete login with MFA token
      await completeLogin({
        success: true,
        token: response.token,
        refresh_token: response.refresh_token || null,
        user: response.user || null,
        message: response.message
      })

      // Reset MFA state
      requiresMFA.value = false
      intermediateToken.value = null
      availableMFAMethods.value = []
      preferredMFAMethod.value = ''

      return response
    } catch (err: any) {
      error.value = err.message || 'MFA verification failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function loginWithPasskey(loginData: any) {
    isLoading.value = true
    error.value = null

    try {
      // Complete login with passkey data
      await completeLogin(loginData)
      return loginData
    } catch (err: any) {
      error.value = err.message || 'Passkey login failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  // Accepts absolute URLs targeting the current host or any subdomain of
  // its registrable base (e.g. on app.privycs.com both app.privycs.com and
  // n8n.vpn1.example.com match; evil.com does not). See the comment
  // inside completeLogin for why we relaxed the old same-origin guard.
  function isSameBaseDomainRedirect(target: string): boolean {
    if (!target) return false
    let u: URL
    try { u = new URL(target) } catch (_) { return false }
    if (u.protocol !== 'https:' && u.protocol !== 'http:') return false
    const parts = window.location.hostname.split('.')
    const base = parts.length >= 3 ? parts.slice(1).join('.') : window.location.hostname
    return u.hostname === base || u.hostname.endsWith('.' + base)
  }

  async function completeLogin(response: any) {
    // Check for external redirect FIRST, before setting any reactive state.
    // Setting token.value triggers Vue watchers which can navigate the page away
    // before window.location.replace has a chance to execute.
    const redirect = router.currentRoute.value.query.redirect as string
    // Security: only allow same-origin redirects to prevent open redirect attacks
    if (redirect && redirect.startsWith('/') && !redirect.startsWith('//')) {
      // Set in-memory state then navigate to the internal path. The httpOnly
      // auth-token cookie (already set by the login response) carries auth; nothing
      // sensitive is written to localStorage.
      token.value = response.token
      refreshToken.value = response.refresh_token
      user.value = response.user
      isInitialized.value = true
      router.push(redirect)
      return
    }
    // Allow absolute redirects to us or one of our subdomains. The old
    // same-origin-only guard blocked the cross-subdomain flow that the
    // web-access reverse proxy uses (n8n.vpn1.example.com ->
    // app.privycs.com/login?redirect=https%3A%2F%2Fn8n.vpn1.example.com%2F
    // -> back to the subdomain). Now we accept any hostname ending with
    // the current host's registrable base - the auth-token cookie already
    // has Domain=.{base}, so anything in-scope for the cookie is in-scope
    // for the redirect. Arbitrary external redirects still rejected.
    if (redirect && isSameBaseDomainRedirect(redirect)) {
      // Full-page navigation to an in-scope subdomain. The auth-token cookie has
      // Domain=.{base}, so the target loads authenticated and bootstraps its user
      // via /api/v1/auth/me -- no token needs to cross in localStorage.
      window.location.replace(redirect)
      await new Promise(() => {})
    }

    // Store session state in-memory only (triggers Vue reactivity). The httpOnly
    // auth-token + refresh-token cookies set by the login response carry auth across
    // requests and reloads; the JWT is never written to localStorage.
    token.value = response.token
    refreshToken.value = response.refresh_token
    user.value = response.user
    isInitialized.value = true

    // In-session proactive-logout timer based on token expiration. After a reload
    // there is no JS token to decode, so expiry is instead caught by the API 401
    // handler (which redirects to /login).
    if (response.token) {
      setTokenExpirationTimer(response.token)
    }

    // Load user avatar if not already included in response
    if (!response.user?.avatar) {
      try {
        await loadUserAvatar()
      } catch (error) {
        console.warn('Failed to load user avatar:', error)
      }
    }

    // Role-based redirect after login
    if (redirect) {
      router.push(redirect)
    } else {
      const role = response.user?.role || 'user'
      if (role === 'api') {
        router.push('/api-access')
      } else if (role === 'user') {
        router.push('/portal')
      } else {
        router.push('/dashboard')
      }
    }
  }

  async function logout(skipApiCall = false) {
    try {
      // Always call the logout API (unless explicitly skipped) so the server
      // clears the httpOnly auth-token cookie -- gating this on token.value meant a
      // post-reload logout (token.value null) silently left the session cookie alive.
      if (!skipApiCall) {
        await authService.logout(token.value || undefined)
      }
    } catch (err) {
      console.error('Logout error:', err)
    } finally {
      // Clear expiration timer
      if (tokenExpirationTimer.value) {
        clearTimeout(tokenExpirationTimer.value)
        tokenExpirationTimer.value = null
      }

      // Clear local state
      user.value = null
      token.value = null
      refreshToken.value = null

      // Clear localStorage
      localStorage.removeItem('auth-token')
      localStorage.removeItem('refresh-token')
      localStorage.removeItem('user')

      // Force page refresh to ensure clean state for WebAuthn
      window.location.href = '/login'
    }
  }

  // Silent logout for when tokens are already invalidated (e.g., after JWT rotation)
  function silentLogout() {
    // Clear expiration timer
    if (tokenExpirationTimer.value) {
      clearTimeout(tokenExpirationTimer.value)
      tokenExpirationTimer.value = null
    }

    // Clear local state without API call
    user.value = null
    token.value = null
    refreshToken.value = null

    // Clear localStorage
    localStorage.removeItem('auth-token')
    localStorage.removeItem('refresh-token')
    localStorage.removeItem('user')

    // Force page refresh to ensure clean state for WebAuthn
    window.location.href = '/login'
  }

  async function register(userData: any) {
    isLoading.value = true
    error.value = null

    try {
      // TODO: Implement CreateUser gRPC call
      // const response = await grpcAuthService.register(userData)

      // For now, just throw an error
      throw new Error('Registration not yet implemented')

      // Auto-login after registration
      // await login({
      //   email: userData.email,
      //   password: userData.password
      // })

      // return response
    } catch (err: any) {
      error.value = err.message || 'Registration failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function refreshAccessToken() {
    if (!refreshToken.value) {
      throw new Error('No refresh token available')
    }

    try {
      const response = await authService.refreshToken(refreshToken.value)

      // In-memory only; the rotated auth-token + refresh-token cookies (set by the
      // refresh response) are what actually carry auth.
      token.value = response.token
      refreshToken.value = response.refresh_token

      // Set up new expiration timer for refreshed token
      if (response.token) {
        setTokenExpirationTimer(response.token)
      }

      return response
    } catch (err) {
      // Refresh failed, logout user
      await logout()
      throw err
    }
  }

  async function updateProfile(profileData: Partial<User>) {
    isLoading.value = true
    error.value = null

    try {
      // Update local user data immediately for UI responsiveness
      if (user.value) {
        user.value = { ...user.value, ...profileData }
      }

      return true
    } catch (err: any) {
      error.value = err.message || 'Profile update failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  async function changePassword(oldPassword: string, newPassword: string) {
    isLoading.value = true
    error.value = null

    try {
      // TODO: Implement ChangePassword gRPC call
      throw new Error('Password change not yet implemented')

      // await grpcAuthService.changePassword(oldPassword, newPassword, token.value!)
      // return true
    } catch (err: any) {
      error.value = err.message || 'Password change failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  // Load user avatar from API
  async function loadUserAvatar() {
    // Cookie-authenticated (apiRequest sends the auth-token cookie); no JS token
    // needed, so gate on the hydrated user, not token.value (null after reload).
    if (!user.value) return

    try {
      // Use standardized apiRequest for authenticated API calls
      const { apiRequest } = await import('@/config/api')
      const data = await apiRequest('/api/v1/user/avatar')

      if (data.success && data.avatar && user.value) {
        user.value.avatar = data.avatar
      }
    } catch (error) {
      console.error('Failed to load user avatar:', error)
    }
  }

  // Hydrate the user from the httpOnly auth-token cookie. Used by the OAuth
  // callback after the backend (oauth_api.go) has set the auth-token cookie -- no
  // JWT is read from JS storage. Throws when the cookie is missing/invalid.
  async function loadUserFromToken() {
    const res = await fetch('/api/v1/auth/me', {
      credentials: 'include',
      headers: { Accept: 'application/json' },
    })
    if (!res.ok) {
      user.value = null
      throw new Error('Not authenticated (no valid auth-token cookie)')
    }
    const data = await res.json()
    if (data?.user) {
      user.value = data.user
      isInitialized.value = true
      loadUserAvatar().catch(() => {})
    } else {
      throw new Error('Failed to load user')
    }
  }

  async function initAuth() {
    if (isInitialized.value) {
      return // Already initialized, don't run again
    }

    // Bootstrap the session from the httpOnly auth-token cookie: a GET to the
    // cookie-authenticated /api/v1/auth/me rehydrates the user on a hard reload.
    // Nothing is read from localStorage -- the JWT never lives there. A raw fetch
    // is used (not apiRequest) so a 401 for a logged-out visitor does not trigger
    // the global silent-logout redirect; the router guard handles redirection.
    try {
      const res = await fetch('/api/v1/auth/me', {
        credentials: 'include',
        headers: { Accept: 'application/json' },
      })
      if (res.ok) {
        const data = await res.json()
        if (data?.user) {
          user.value = data.user
          // Refresh avatar in the background (non-blocking).
          loadUserAvatar().catch(() => {})
        }
      }
    } catch (err) {
      // Network error or not authenticated -> leave user null; the router guard
      // redirects unauthenticated navigations to /login.
      user.value = null
    } finally {
      isInitialized.value = true
    }
  }

  // NOTE: initAuth() is called by router, not on store creation to prevent loops

  return {
    // State
    user,
    token,
    isLoading,
    error,
    requiresMFA,
    intermediateToken,
    availableMFAMethods,
    preferredMFAMethod,
    isInitialized,

    // Computed
    isAuthenticated,
    userRoles,
    hasRole,
    hasPermission,

    // Actions
    login,
    loginWithPasskey,
    verifyMFA,
    logout,
    silentLogout,
    register,
    refreshAccessToken,
    updateProfile,
    updateUser: updateProfile, // Alias for updateProfile
    changePassword,
    initAuth,
    loadUserFromToken,
    loadUserAvatar,
  }
})
