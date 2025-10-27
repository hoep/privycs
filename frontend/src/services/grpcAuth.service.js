// Import the generated protobuf files as modules (they will set up global proto namespace)
import '../proto/generated/proto/common/common_pb.js'
import '../proto/generated/proto/user/user_pb.js'
import { UserServiceClient } from '../proto/generated/proto/user/user_grpc_web_pb.js'

// Access the protobuf message classes via the global proto namespace
// The CommonJS generated files export to window.proto
const { proto } = window

/**
 * gRPC-Web Authentication Service
 * Direct connection to UserService gRPC endpoints
 */
class GRPCAuthService {
  constructor() {
    // Connect to Gateway which provides API endpoints
    // Use current origin for gRPC-Web - nginx will proxy to gateway
    this.client = new UserServiceClient(window.location.origin, null, null)
  }

  /**
   * Authenticate user with gRPC UserService
   */
  async login(credentials) {
    try {
      const request = new proto.privycs.user.v1.LoginRequest()

      // Set request metadata
      const metadata = new proto.privycs.common.v1.RequestMetadata()
      metadata.setRequestId(this.generateRequestId())
      metadata.setTimestamp(new Date().toISOString())
      metadata.setClientInfo('Privycs-Web-Frontend-v1.0')
      request.setMetadata(metadata)

      // Set login credentials
      request.setEmail(credentials.email)
      request.setPassword(credentials.password)
      request.setDeviceId(this.getDeviceId())
      request.setRememberMe(credentials.rememberMe || false)

      // Make gRPC call
      const response = await new Promise((resolve, reject) => {
        this.client.login(request, {}, (err, response) => {
          if (err) {
            console.error('gRPC Login Error:', err)
            reject(err)
          } else {
            resolve(response)
          }
        })
      })

      // Convert gRPC response to frontend format
      const user = response.getUser()
      return {
        success: true,
        accessToken: response.getAccessToken(),
        refreshToken: response.getRefreshToken(),
        expiresIn: response.getExpiresIn(),
        user: {
          id: user.getId(),
          email: user.getEmail(),
          username: user.getUsername(),
          firstName: user.getFirstName(),
          lastName: user.getLastName(),
          roles: user.getRolesList(),
          isActive: user.getIsActive(),
          emailVerified: user.getEmailVerified()
        },
        mfaRequired: response.getMfaRequired(),
        mfaToken: response.getMfaToken()
      }
    } catch (error) {
      console.error('Authentication failed:', error)

      // Handle different error types
      if (error.code === 16) { // UNAUTHENTICATED
        throw new Error('Invalid email or password')
      } else if (error.code === 3) { // INVALID_ARGUMENT
        throw new Error('Please check your login credentials')
      } else if (error.code === 14) { // UNAVAILABLE
        throw new Error('Authentication service is currently unavailable')
      }

      throw new Error(error.message || 'Login failed')
    }
  }

  /**
   * Refresh authentication token
   */
  async refreshToken(refreshToken) {
    try {
      const request = new proto.privycs.user.v1.RefreshTokenRequest()

      const metadata = new proto.privycs.common.v1.RequestMetadata()
      metadata.setRequestId(this.generateRequestId())
      metadata.setTimestamp(new Date().toISOString())
      request.setMetadata(metadata)
      request.setRefreshToken(refreshToken)

      const response = await new Promise((resolve, reject) => {
        this.client.refreshToken(request, {}, (err, response) => {
          if (err) {
            reject(err)
          } else {
            resolve(response)
          }
        })
      })

      return {
        accessToken: response.getAccessToken(),
        refreshToken: response.getRefreshToken(),
        expiresIn: response.getExpiresIn()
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
      const request = new proto.privycs.user.v1.LogoutRequest()

      const metadata = new proto.privycs.common.v1.RequestMetadata()
      metadata.setRequestId(this.generateRequestId())
      metadata.setTimestamp(new Date().toISOString())
      request.setMetadata(metadata)
      request.setSessionId(sessionId)

      await new Promise((resolve, reject) => {
        this.client.logout(request, {}, (err, response) => {
          if (err) {
            reject(err)
          } else {
            resolve(response)
          }
        })
      })

      return { success: true }
    } catch (error) {
      console.error('Logout failed:', error)
      throw error
    }
  }

  /**
   * Validate token
   */
  async validateToken(token) {
    try {
      const request = new proto.privycs.user.v1.ValidateTokenRequest()

      const metadata = new proto.privycs.common.v1.RequestMetadata()
      metadata.setRequestId(this.generateRequestId())
      metadata.setTimestamp(new Date().toISOString())
      request.setMetadata(metadata)
      request.setToken(token)

      const response = await new Promise((resolve, reject) => {
        this.client.validateToken(request, {}, (err, response) => {
          if (err) {
            reject(err)
          } else {
            resolve(response)
          }
        })
      })

      return {
        valid: response.getValid(),
        userId: response.getUserId(),
        permissions: response.getPermissionsList(),
        expiresAt: response.getExpiresAt()
      }
    } catch (error) {
      console.error('Token validation failed:', error)
      throw error
    }
  }

  /**
   * Generate unique request ID
   */
  generateRequestId() {
    return `req_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
  }

  /**
   * Get or generate device ID
   */
  getDeviceId() {
    let deviceId = localStorage.getItem('privycs_device_id')
    if (!deviceId) {
      deviceId = `device_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
      localStorage.setItem('privycs_device_id', deviceId)
    }
    return deviceId
  }

  /**
   * Health check for gRPC service
   */
  async healthCheck() {
    try {
      const request = new proto.privycs.common.v1.HealthCheckRequest()
      request.setService('user-service')

      const response = await new Promise((resolve, reject) => {
        this.client.healthCheck(request, {}, (err, response) => {
          if (err) {
            reject(err)
          } else {
            resolve(response)
          }
        })
      })

      return {
        status: response.getStatus(),
        timestamp: response.getTimestamp(),
        version: response.getVersion()
      }
    } catch (error) {
      console.error('Health check failed:', error)
      return { status: 'unhealthy', error: error.message }
    }
  }
}

export default new GRPCAuthService()
