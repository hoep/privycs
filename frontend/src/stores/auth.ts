// Auth Store - Privycs 2.0
// Centralized authentication state management

import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import type { User, LoginCredentials, AuthToken } from '@/types/auth'
import directAuthService from '@/services/directAuth.service.js'

export const useAuthStore = defineStore('auth', () => {
  // State
  const user = ref<User | null>(null)
  const token = ref<string | null>(null)
  const refreshToken = ref<string | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  
  // Router instance
  const router = useRouter()
  
  // Computed
  const isAuthenticated = computed(() => !!token.value && !!user.value)
  
  const userRoles = computed(() => user.value?.roles || [])
  
  const hasRole = computed(() => (role: string) => {
    return userRoles.value.includes(role)
  })
  
  const hasPermission = computed(() => (permission: string) => {
    return user.value?.permissions?.includes(permission) || false
  })
  
  // Actions
  async function login(credentials: LoginCredentials) {
    isLoading.value = true
    error.value = null
    
    try {
      const response = await directAuthService.login(credentials)
      
      // Store tokens
      token.value = response.accessToken
      refreshToken.value = response.refreshToken
      user.value = response.user
      
      // Save to localStorage
      localStorage.setItem('auth-token', response.accessToken)
      localStorage.setItem('refresh-token', response.refreshToken)
      localStorage.setItem('user', JSON.stringify(response.user))
      
      // Load user avatar after login
      await loadUserAvatar()
      
      // Redirect to intended route or dashboard
      const redirect = router.currentRoute.value.query.redirect as string
      router.push(redirect || '/dashboard')
      
      return response
    } catch (err: any) {
      error.value = err.message || 'Login failed'
      throw err
    } finally {
      isLoading.value = false
    }
  }
  
  async function logout() {
    try {
      // Call logout API
      if (token.value) {
        await directAuthService.logout(token.value)
      }
    } catch (err) {
      console.error('Logout error:', err)
    } finally {
      // Clear local state
      user.value = null
      token.value = null
      refreshToken.value = null
      
      // Clear localStorage
      localStorage.removeItem('auth-token')
      localStorage.removeItem('refresh-token')
      localStorage.removeItem('user')
      
      // Redirect to login
      router.push('/login')
    }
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
      const response = await directAuthService.refreshToken(refreshToken.value)
      
      token.value = response.accessToken
      refreshToken.value = response.refreshToken
      
      // Update localStorage
      localStorage.setItem('auth-token', response.accessToken)
      localStorage.setItem('refresh-token', response.refreshToken)
      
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
      // TODO: Implement UpdateUser gRPC call
      throw new Error('Profile update not yet implemented')
      
      // const response = await grpcAuthService.updateProfile(profileData, token.value!)
      // user.value = { ...user.value!, ...response }
      // localStorage.setItem('user', JSON.stringify(user.value))
      // return response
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
      const config = await import('@/config/api').then(m => m.getAPIConfigAsync())
      const avatarApiUrl = config.API_BASE_URL
      
      // Use axios for consistency with other API calls
      const axios = await import('axios').then(m => m.default)
      const response = await axios.get(`${avatarApiUrl}/api/v1/user/avatar`, {
        headers: {
          'Authorization': `Bearer ${token.value}`
        }
      })
      
      if (response.data.success && response.data.avatar && user.value) {
        user.value.avatar = response.data.avatar
        localStorage.setItem('user', JSON.stringify(user.value))
      }
    } catch (error) {
      console.error('Failed to load user avatar:', error)
    }
  }

  // Initialize from localStorage
  function initAuth() {
    const storedToken = localStorage.getItem('auth-token')
    const storedRefreshToken = localStorage.getItem('refresh-token')
    const storedUser = localStorage.getItem('user')
    
    if (storedToken && storedUser) {
      token.value = storedToken
      refreshToken.value = storedRefreshToken
      
      try {
        user.value = JSON.parse(storedUser)
        // Load avatar after user is restored
        loadUserAvatar()
      } catch (err) {
        console.error('Failed to parse stored user:', err)
        logout()
      }
    }
  }
  
  // Initialize on store creation
  initAuth()
  
  return {
    // State
    user,
    token,
    isLoading,
    error,
    
    // Computed
    isAuthenticated,
    userRoles,
    hasRole,
    hasPermission,
    
    // Actions
    login,
    logout,
    register,
    refreshAccessToken,
    updateProfile,
    changePassword,
    initAuth,
    loadUserAvatar,
  }
})