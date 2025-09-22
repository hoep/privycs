// API Service - HTTP Client with JWT Authentication
import { useAuthStore } from '@/stores/auth'

class ApiService {
  private baseURL: string

  constructor() {
    this.baseURL = import.meta.env.VITE_GATEWAY_URL || '/api'
  }

  async request(endpoint: string, options: RequestInit = {}): Promise<any> {
    const authStore = useAuthStore()
    
    // Prepare headers
    const headers = new Headers(options.headers)
    headers.set('Content-Type', 'application/json')
    
    // Add Authorization header if token exists
    if (authStore.token) {
      headers.set('Authorization', `Bearer ${authStore.token}`)
    }

    // Make request
    const response = await fetch(`${this.baseURL}${endpoint}`, {
      ...options,
      headers
    })

    // Handle 401 Unauthorized - try to refresh token
    if (response.status === 401 && authStore.token) {
      try {
        await authStore.refreshAccessToken()
        
        // Retry request with new token
        headers.set('Authorization', `Bearer ${authStore.token}`)
        const retryResponse = await fetch(`${this.baseURL}${endpoint}`, {
          ...options,
          headers
        })
        
        if (!retryResponse.ok) {
          throw new Error(`API Error: ${retryResponse.status}`)
        }
        
        return retryResponse.json()
      } catch (error) {
        // Refresh failed, redirect to login
        authStore.logout()
        throw new Error('Authentication failed')
      }
    }

    if (!response.ok) {
      const errorData = await response.json().catch(() => ({}))
      throw new Error(errorData.message || `API Error: ${response.status}`)
    }

    return response.json()
  }

  async get(endpoint: string): Promise<any> {
    return this.request(endpoint, { method: 'GET' })
  }

  async post(endpoint: string, data?: any): Promise<any> {
    return this.request(endpoint, {
      method: 'POST',
      body: data ? JSON.stringify(data) : undefined
    })
  }

  async put(endpoint: string, data?: any): Promise<any> {
    return this.request(endpoint, {
      method: 'PUT',
      body: data ? JSON.stringify(data) : undefined
    })
  }

  async delete(endpoint: string): Promise<any> {
    return this.request(endpoint, { method: 'DELETE' })
  }
}

export const apiService = new ApiService()