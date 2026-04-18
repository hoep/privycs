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
  const isAuthenticated = computed(() => !!token.value && !!user.value)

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
      // Store credentials then navigate to internal path
      localStorage.setItem('auth-token', response.token)
      if (response.refresh_token) localStorage.setItem('refresh-token', response.refresh_token)
      if (response.user) localStorage.setItem('user', JSON.stringify(response.user))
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
      localStorage.setItem('auth-token', response.token)
      if (response.refresh_token) localStorage.setItem('refresh-token', response.refresh_token)
      if (response.user) localStorage.setItem('user', JSON.stringify(response.user))
      window.location.replace(redirect)
      await new Promise(() => {})
    }

    // Store tokens (triggers Vue reactivity -- only for internal redirects)
    token.value = response.token
    refreshToken.value = response.refresh_token
    user.value = response.user

    // Save to localStorage
    localStorage.setItem('auth-token', response.token)
    localStorage.setItem('refresh-token', response.refresh_token)
    localStorage.setItem('user', JSON.stringify(response.user))

    // Set up automatic logout timer based on token expiration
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
      // Call logout API only if not skipping and token exists
      if (!skipApiCall && token.value) {
        await authService.logout(token.value)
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

      token.value = response.token
      refreshToken.value = response.refresh_token

      // Update localStorage
      localStorage.setItem('auth-token', response.token)
      localStorage.setItem('refresh-token', response.refresh_token)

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
        localStorage.setItem('user', JSON.stringify(user.value))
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
    if (!user.value || !token.value) return

    try {
      // Use standardized apiRequest for authenticated API calls
      const { apiRequest } = await import('@/config/api')
      const data = await apiRequest('/api/v1/user/avatar')

      if (data.success && data.avatar && user.value) {
        user.value.avatar = data.avatar
        localStorage.setItem('user', JSON.stringify(user.value))
      }
    } catch (error) {
      console.error('Failed to load user avatar:', error)
    }
  }

  // Initialize from localStorage only - NO API CALLS
  // Load user from token for OAuth callback
  async function loadUserFromToken() {
    const storedToken = localStorage.getItem('auth-token')
    if (!storedToken) {
      throw new Error('No token found')
    }

    token.value = storedToken

    try {
      // Try to get user profile from API
      const { apiRequest } = await import('@/config/api')
      const response = await apiRequest('/api/v1/user/profile')

      if (response.success && response.profile) {
        user.value = response.profile
        localStorage.setItem('user', JSON.stringify(response.profile))

        // Set up expiration timer for loaded token
        setTokenExpirationTimer(storedToken)
      } else {
        throw new Error('Failed to load user profile')
      }
    } catch (error) {
      console.error('Failed to load user from token:', error)
      // Clear invalid token
      localStorage.removeItem('auth-token')
      localStorage.removeItem('user')
      token.value = null
      throw error
    }
  }

  async function initAuth() {
    if (isInitialized.value) {
      return // Already initialized, don't run again
    }

    const storedToken = localStorage.getItem('auth-token')
    const storedRefreshToken = localStorage.getItem('refresh-token')
    const storedUser = localStorage.getItem('user')


    if (storedToken && storedUser) {
      token.value = storedToken
      refreshToken.value = storedRefreshToken

      try {
        user.value = JSON.parse(storedUser)

        // Set up expiration timer for existing token
        setTokenExpirationTimer(storedToken)

        // Refresh avatar in background (non-blocking) — ensures avatar is current
        // even if it was uploaded in another session or the localStorage is stale
        loadUserAvatar().catch(() => {})
      } catch (err) {
        console.error('Failed to parse stored user:', err)
        // Clear local state without API call
        user.value = null
        token.value = null
        refreshToken.value = null
        localStorage.removeItem('auth-token')
        localStorage.removeItem('refresh-token')
        localStorage.removeItem('user')
      }
    }

    isInitialized.value = true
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
