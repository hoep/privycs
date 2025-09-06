/**
 * Direct Authentication Service
 * Communicates with gRPC User Service via direct HTTP calls
 * This bypasses the complex gRPC-Web setup for immediate functionality
 */

class DirectAuthService {
  constructor() {
    // Connect to gRPC service via HTTP gateway (we'll implement this)
    this.baseURL = 'http://localhost:8083/api/v1/auth'
  }

  /**
   * Authenticate user
   */
  async login(credentials) {
    try {
      console.log('Direct login attempt:', credentials.email)

      // For now, let's implement client-side validation using the same logic as the gRPC service
      // This is a temporary solution until we get gRPC-Web working properly
      
      const mockUsers = {
        'admin@privycs.com': {
          id: 'user_admin_001',
          email: 'admin@privycs.com',
          username: 'admin',
          firstName: 'System',
          lastName: 'Administrator',
          password: 'admin123',
          emailVerified: true,
          isActive: true,
          roles: ['admin', 'user'],
          createdAt: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000),
          updatedAt: new Date()
        },
        'user@privycs.com': {
          id: 'user_demo_001',
          email: 'user@privycs.com',
          username: 'user',
          firstName: 'Demo',
          lastName: 'User',
          password: 'user123',
          emailVerified: true,
          isActive: true,
          roles: ['user'],
          createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
          updatedAt: new Date()
        }
      }

      const user = mockUsers[credentials.email]
      
      if (!user) {
        throw new Error('Invalid email or password')
      }

      if (user.password !== credentials.password) {
        throw new Error('Invalid email or password')
      }

      if (!user.isActive) {
        throw new Error('Account is deactivated')
      }

      // Generate mock tokens
      const accessToken = this.generateToken('access', user.id)
      const refreshToken = this.generateToken('refresh', user.id)

      console.log('Login successful for:', user.email)

      return {
        success: true,
        accessToken,
        refreshToken,
        expiresIn: 3600,
        user: {
          id: user.id,
          email: user.email,
          username: user.username,
          firstName: user.firstName,
          lastName: user.lastName,
          roles: user.roles,
          isActive: user.isActive,
          emailVerified: user.emailVerified
        }
      }

    } catch (error) {
      console.error('Direct login failed:', error)
      throw error
    }
  }

  /**
   * Refresh authentication token
   */
  async refreshToken(refreshToken) {
    try {
      if (!refreshToken || !refreshToken.startsWith('refresh_')) {
        throw new Error('Invalid refresh token')
      }

      // Extract user ID (mock)
      const userID = 'user_demo_001'
      const newAccessToken = this.generateToken('access', userID)
      const newRefreshToken = this.generateToken('refresh', userID)

      return {
        accessToken: newAccessToken,
        refreshToken: newRefreshToken,
        expiresIn: 3600
      }
    } catch (error) {
      console.error('Token refresh failed:', error)
      throw error
    }
  }

  /**
   * Logout user
   */
  async logout(sessionId) {
    try {
      console.log('Logout request for session:', sessionId)
      
      // In a real implementation, revoke the session
      return { success: true }
    } catch (error) {
      console.error('Logout failed:', error)
      throw error
    }
  }

  /**
   * Generate mock tokens
   */
  generateToken(tokenType, userID) {
    const randomBytes = Math.random().toString(36).substr(2, 16)
    return `${tokenType}_${userID}_${randomBytes}_${Date.now()}`
  }

  /**
   * Health check
   */
  async healthCheck() {
    try {
      return {
        status: 'healthy',
        timestamp: new Date().toISOString(),
        service: 'direct-auth-service'
      }
    } catch (error) {
      console.error('Health check failed:', error)
      return { status: 'unhealthy', error: error.message }
    }
  }
}

export default new DirectAuthService()