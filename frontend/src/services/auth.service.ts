// Auth Service - Privycs
// gRPC-based authentication service

import type {
  LoginCredentials,
  RegisterData,
  AuthResponse,
  User
} from '@/types/auth'
import { apiRequest } from '../config/api.js'

class AuthService {

  async login(credentials: LoginCredentials): Promise<AuthResponse> {
    return await apiRequest('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(credentials),
    })
  }

  async register(userData: RegisterData): Promise<AuthResponse> {
    return await apiRequest('/api/v1/auth/register', {
      method: 'POST',
      body: JSON.stringify(userData),
    })
  }

  async logout(token?: string): Promise<void> {
    // Auth rides the httpOnly auth-token cookie (+ CSRF) via apiRequest, which is
    // what the server clears on logout. A Bearer header is only added when an
    // in-session token is available (token.value is null after a hard reload).
    await apiRequest('/api/v1/auth/logout', {
      method: 'POST',
      ...(token ? { headers: { Authorization: `Bearer ${token}` } } : {}),
    })
  }

  async verifyTOTP(intermediateToken: string, code: string): Promise<AuthResponse> {
    return await apiRequest('/api/v1/auth/mfa/totp', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${intermediateToken}`,
      },
      body: JSON.stringify({ code }),
    })
  }

  async verifyBackupCode(intermediateToken: string, code: string): Promise<AuthResponse> {
    return await apiRequest('/api/v1/auth/mfa/backup-code', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${intermediateToken}`,
      },
      body: JSON.stringify({ code }),
    })
  }

  async refreshToken(refreshToken: string): Promise<AuthResponse> {
    return await apiRequest('/api/v1/auth/refresh', {
      method: 'POST',
      body: JSON.stringify({ refreshToken }),
    })
  }

  async updateProfile(profileData: Partial<User>, token: string): Promise<User> {
    return await apiRequest('/api/v1/auth/profile', {
      method: 'PUT',
      headers: {
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify(profileData),
    })
  }

  async changePassword(oldPassword: string, newPassword: string, token: string): Promise<void> {
    await apiRequest('/api/v1/auth/change-password', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify({ oldPassword, newPassword }),
    })
  }

  async forgotPassword(email: string): Promise<void> {
    await apiRequest('/api/v1/auth/forgot-password', {
      method: 'POST',
      body: JSON.stringify({ email }),
    })
  }

  async resetPassword(token: string, password: string): Promise<void> {
    await apiRequest('/api/v1/auth/reset-password', {
      method: 'POST',
      body: JSON.stringify({ token, password }),
    })
  }
}

export const authService = new AuthService()
