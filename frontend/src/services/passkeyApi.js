import { apiRequest } from '../config/api.js'

class PasskeyAPI {
  constructor() {
    // Using the central apiRequest system for all API calls
  }

  // Check if WebAuthn is supported by the browser
  isWebAuthnSupported() {
    return !!(navigator.credentials && navigator.credentials.create && navigator.credentials.get)
  }

  // Get detailed browser compatibility info
  getBrowserCompatibility() {
    const isSupported = this.isWebAuthnSupported()
    const userAgent = navigator.userAgent
    
    let browserInfo = 'Unknown Browser'
    let isCompatible = false

    // Chrome/Chromium
    if (userAgent.includes('Chrome') && !userAgent.includes('Edge')) {
      const chromeVersion = parseInt(userAgent.match(/Chrome\/(\d+)/)?.[1] || '0')
      browserInfo = `Chrome ${chromeVersion}`
      isCompatible = chromeVersion >= 67
    }
    // Firefox
    else if (userAgent.includes('Firefox')) {
      const firefoxVersion = parseInt(userAgent.match(/Firefox\/(\d+)/)?.[1] || '0')
      browserInfo = `Firefox ${firefoxVersion}`
      isCompatible = firefoxVersion >= 60
    }
    // Safari
    else if (userAgent.includes('Safari') && !userAgent.includes('Chrome')) {
      const safariVersion = parseInt(userAgent.match(/Version\/(\d+)/)?.[1] || '0')
      browserInfo = `Safari ${safariVersion}`
      isCompatible = safariVersion >= 14
    }
    // Edge
    else if (userAgent.includes('Edge') || userAgent.includes('Edg')) {
      const edgeVersion = parseInt(userAgent.match(/Edg?\/(\d+)/)?.[1] || '0')
      browserInfo = `Edge ${edgeVersion}`
      isCompatible = edgeVersion >= 79
    }

    return {
      isSupported,
      isCompatible,
      browserInfo,
      platform: this.getPlatformInfo()
    }
  }

  // Get platform information
  getPlatformInfo() {
    const platform = navigator.platform
    const userAgent = navigator.userAgent

    if (userAgent.includes('iPhone') || userAgent.includes('iPad')) {
      return 'iOS'
    } else if (userAgent.includes('Android')) {
      return 'Android'
    } else if (platform.includes('Win')) {
      return 'Windows'
    } else if (platform.includes('Mac')) {
      return 'macOS'
    } else if (platform.includes('Linux')) {
      return 'Linux'
    }
    return 'Unknown'
  }

  // Begin passkey registration
  async beginRegistration() {
    const response = await apiRequest('/api/v1/user/passkey/register/begin', {
      method: 'POST'
    })

    return await response.json()
  }

  // Finish passkey registration
  async finishRegistration(sessionId, name, credential) {
    const response = await apiRequest('/api/v1/user/passkey/register/finish', {
      method: 'POST',
      body: JSON.stringify({
        session_id: sessionId,
        name: name,
        credential: credential
      })
    })

    return await response.json()
  }

  // Begin passkey login with timeout and retry
  async beginLogin(userIdOrEmail, timeout = 30000) {
    const body = {}
    if (userIdOrEmail.includes('@')) {
      body.email = userIdOrEmail
    } else {
      body.user_id = userIdOrEmail
    }

    const controller = new AbortController()
    const timeoutId = setTimeout(() => controller.abort(), timeout)

    try {
      const response = await apiRequest('/api/v1/auth/passkey/login/begin', {
        method: 'POST',
        body: JSON.stringify(body),
        signal: controller.signal
      })

      clearTimeout(timeoutId)
      return await response.json()
    } catch (error) {
      clearTimeout(timeoutId)
      if (error.name === 'AbortError') {
        throw new Error('Request timed out. Please check your network connection.')
      }
      throw error
    }
  }

  // Begin usernameless passkey login (no email/username required)
  async beginUsernamelessLogin(timeout = 30000) {
    const body = {
      usernameless: true
    }

    const controller = new AbortController()
    const timeoutId = setTimeout(() => controller.abort(), timeout)

    try {
      const response = await apiRequest('/api/v1/auth/passkey/login/begin', {
        method: 'POST',
        body: JSON.stringify(body),
        signal: controller.signal
      })

      clearTimeout(timeoutId)
      return await response.json()
    } catch (error) {
      clearTimeout(timeoutId)
      if (error.name === 'AbortError') {
        throw new Error('Request timed out. Please check your network connection.')
      }
      throw error
    }
  }

  // Finish passkey login
  async finishLogin(sessionId, userIdOrEmail, credential) {
    const body = {
      session_id: sessionId,
      credential: credential
    }
    
    if (userIdOrEmail.includes('@')) {
      body.email = userIdOrEmail
    } else {
      body.user_id = userIdOrEmail
    }

    const response = await apiRequest('/api/v1/auth/passkey/login/finish', {
      method: 'POST',
      body: JSON.stringify(body)
    })

    return await response.json()
  }

  // Finish usernameless passkey login
  async finishUsernamelessLogin(sessionId, credential) {
    const body = {
      session_id: sessionId,
      credential: credential,
      usernameless: true
    }

    const response = await apiRequest('/api/v1/auth/passkey/login/finish', {
      method: 'POST',
      body: JSON.stringify(body)
    })

    return await response.json()
  }

  // List user's passkeys
  async listPasskeys() {
    const response = await apiRequest('/api/v1/user/passkey/list', {
      method: 'GET'
    })

    return await response.json()
  }

  // Delete a passkey
  async deletePasskey(passkeyId) {
    const response = await apiRequest(`/api/v1/user/passkey/${passkeyId}/delete`, {
      method: 'DELETE'
    })

    return await response.json()
  }

  // Register a new passkey with WebAuthn
  async registerPasskey(name) {
    if (!this.isWebAuthnSupported()) {
      throw new Error('WebAuthn is not supported by your browser')
    }

    try {
      // Step 1: Begin registration
      const beginResponse = await this.beginRegistration()
      
      if (!beginResponse.success) {
        throw new Error(beginResponse.message || 'Failed to start passkey registration')
      }

      const options = beginResponse.options
      const sessionId = beginResponse.session_id

      // Convert base64 strings to ArrayBuffers for WebAuthn API
      const publicKeyOptions = {
        ...options.publicKey,
        challenge: this.base64ToArrayBuffer(options.publicKey.challenge),
        user: {
          ...options.publicKey.user,
          id: this.base64ToArrayBuffer(options.publicKey.user.id)
        }
      }

      // Convert excludeCredentials if present
      if (publicKeyOptions.excludeCredentials) {
        publicKeyOptions.excludeCredentials = publicKeyOptions.excludeCredentials.map(cred => ({
          ...cred,
          id: this.base64ToArrayBuffer(cred.id)
        }))
      }

      // Step 2: Create credential with WebAuthn API
      const credential = await navigator.credentials.create({
        publicKey: publicKeyOptions
      })

      if (!credential) {
        throw new Error('Passkey registration was cancelled or failed')
      }

      // Step 3: Convert credential to the format expected by the backend
      const credentialData = {
        id: credential.id,
        rawId: this.arrayBufferToBase64(credential.rawId),
        response: {
          clientDataJSON: this.arrayBufferToBase64(credential.response.clientDataJSON),
          attestationObject: this.arrayBufferToBase64(credential.response.attestationObject)
        },
        type: credential.type
      }

      // Step 4: Finish registration
      const finishResponse = await this.finishRegistration(sessionId, name, credentialData)

      if (!finishResponse.success) {
        throw new Error(finishResponse.message || 'Failed to complete passkey registration')
      }

      return finishResponse
    } catch (error) {
      if (error.name === 'NotSupportedError') {
        throw new Error('This device does not support passkeys')
      } else if (error.name === 'NotAllowedError') {
        throw new Error('Passkey registration was cancelled by user')
      } else if (error.name === 'SecurityError') {
        throw new Error('Passkey registration failed due to security restrictions')
      } else if (error.name === 'AbortError') {
        throw new Error('Passkey registration was aborted')
      }
      throw error
    }
  }

  // Authenticate with usernameless passkey (no email/username required)
  async authenticateWithUsernamelessPasskey() {
    if (!this.isWebAuthnSupported()) {
      throw new Error('WebAuthn is not supported in this browser')
    }

    try {
      // Step 1: Begin usernameless login
      const beginResponse = await this.beginUsernamelessLogin()
      if (!beginResponse.success) {
        throw new Error(beginResponse.message || 'Failed to begin usernameless passkey authentication')
      }

      const { session_id, options } = beginResponse

      // Step 2: Convert base64 strings to ArrayBuffers for WebAuthn API
      const publicKeyData = options.publicKey || options
      const publicKeyOptions = {
        ...publicKeyData,
        challenge: this.base64ToArrayBuffer(publicKeyData.challenge)
      }

      // No allowCredentials for usernameless - any registered passkey can be used

      // Step 3: Get credential from browser immediately - no delays or focus manipulation
      const credential = await navigator.credentials.get({
        publicKey: publicKeyOptions
      })

      if (!credential) {
        throw new Error('No passkey was selected or authentication was cancelled')
      }

      // Step 4: Convert credential to the format expected by the backend
      const credentialData = {
        id: credential.id,
        rawId: this.arrayBufferToBase64(credential.rawId),
        response: {
          clientDataJSON: this.arrayBufferToBase64(credential.response.clientDataJSON),
          authenticatorData: this.arrayBufferToBase64(credential.response.authenticatorData),
          signature: this.arrayBufferToBase64(credential.response.signature),
          userHandle: credential.response.userHandle ? this.arrayBufferToBase64(credential.response.userHandle) : null
        },
        type: credential.type
      }

      // Step 5: Finish usernameless authentication
      const finishResponse = await this.finishUsernamelessLogin(session_id, credentialData)

      if (!finishResponse.success) {
        throw new Error(finishResponse.message || 'Usernameless passkey authentication failed')
      }

      return finishResponse
    } catch (error) {
      console.error('Usernameless passkey authentication failed:', error)
      throw error
    }
  }

  // Authenticate with passkey for a specific user
  async authenticateWithPasskey(userIdOrEmail) {
    if (!this.isWebAuthnSupported()) {
      throw new Error('WebAuthn is not supported by your browser')
    }

    try {
      // Step 1: Begin login
      const beginResponse = await this.beginLogin(userIdOrEmail)
      
      if (!beginResponse.success) {
        throw new Error(beginResponse.message || 'Failed to start passkey authentication')
      }

      const options = beginResponse.options
      const sessionId = beginResponse.session_id

      // Fix: Backend sends {publicKey: {...}}, but we need the inner publicKey object
      const publicKeyData = options.publicKey || options

      // Convert base64 strings to ArrayBuffers for WebAuthn API
      const publicKeyOptions = {
        ...publicKeyData,
        challenge: this.base64ToArrayBuffer(publicKeyData.challenge)
      }

      // Convert allowCredentials if present
      if (publicKeyOptions.allowCredentials) {
        publicKeyOptions.allowCredentials = publicKeyOptions.allowCredentials.map(cred => ({
          ...cred,
          id: this.base64ToArrayBuffer(cred.id)
        }))
      }

      // Step 3: Get credential with WebAuthn API - let it handle focus internally
      const credential = await navigator.credentials.get({
        publicKey: publicKeyOptions
      })

      if (!credential) {
        throw new Error('Passkey authentication was cancelled or failed')
      }

      // Step 3: Convert credential to the format expected by the backend
      const credentialData = {
        id: credential.id,
        rawId: this.arrayBufferToBase64(credential.rawId),
        response: {
          clientDataJSON: this.arrayBufferToBase64(credential.response.clientDataJSON),
          authenticatorData: this.arrayBufferToBase64(credential.response.authenticatorData),
          signature: this.arrayBufferToBase64(credential.response.signature),
          userHandle: credential.response.userHandle ? this.arrayBufferToBase64(credential.response.userHandle) : null
        },
        type: credential.type
      }

      // Step 4: Finish login
      const finishResponse = await this.finishLogin(sessionId, userIdOrEmail, credentialData)

      if (!finishResponse.success) {
        throw new Error(finishResponse.message || 'Passkey authentication failed')
      }

      return finishResponse
    } catch (error) {
      if (error.name === 'NotSupportedError') {
        throw new Error('This device does not support passkeys')
      } else if (error.name === 'NotAllowedError') {
        throw new Error('Passkey authentication was cancelled by user')
      } else if (error.name === 'SecurityError') {
        throw new Error('Passkey authentication failed due to security restrictions')
      } else if (error.name === 'AbortError') {
        throw new Error('Passkey authentication was aborted')
      }
      throw error
    }
  }

  // Get current auth token from localStorage
  getAuthToken() {
    return localStorage.getItem('auth-token') || sessionStorage.getItem('auth-token')
  }

  // Helper function to convert base64 to ArrayBuffer
  base64ToArrayBuffer(base64) {
    if (!base64 || typeof base64 !== 'string') {
      throw new Error('Invalid base64 input for ArrayBuffer conversion')
    }
    
    try {
      // Remove padding and convert base64url to base64
      let base64Cleaned = base64.replace(/-/g, '+').replace(/_/g, '/')
      
      // Add padding if needed
      while (base64Cleaned.length % 4) {
        base64Cleaned += '='
      }
      
      const binary = atob(base64Cleaned)
      const bytes = new Uint8Array(binary.length)
      for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i)
      }
      
      return bytes.buffer
    } catch (error) {
      throw new Error(`Failed to convert base64 to ArrayBuffer: ${error.message}`)
    }
  }

  // Helper function to convert ArrayBuffer to base64
  arrayBufferToBase64(buffer) {
    const bytes = new Uint8Array(buffer)
    let binary = ''
    bytes.forEach(byte => binary += String.fromCharCode(byte))
    return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=/g, '')
  }

  // Format passkey for display
  formatPasskeyForDisplay(passkey) {
    return {
      id: passkey.id,
      name: passkey.name,
      createdAt: new Date(passkey.created_at).toLocaleDateString(),
      lastUsed: passkey.last_used ? new Date(passkey.last_used).toLocaleDateString() : 'Never',
      signCount: passkey.sign_count,
      deviceType: this.guessDeviceType(passkey.name, passkey.aaguid)
    }
  }

  // Guess device type from name and AAGUID
  guessDeviceType(name, aaguid) {
    const nameLower = name.toLowerCase()
    
    if (nameLower.includes('yubikey')) {
      return { type: 'security-key', icon: '🔑', label: 'YubiKey' }
    } else if (nameLower.includes('touch') || nameLower.includes('face')) {
      return { type: 'biometric', icon: '👆', label: 'Biometric' }
    } else if (nameLower.includes('windows')) {
      return { type: 'platform', icon: '💻', label: 'Windows Hello' }
    } else if (nameLower.includes('iphone') || nameLower.includes('ipad')) {
      return { type: 'platform', icon: '📱', label: 'Touch/Face ID' }
    } else if (nameLower.includes('android')) {
      return { type: 'platform', icon: '🤖', label: 'Android' }
    } else {
      return { type: 'unknown', icon: '🔐', label: 'Passkey' }
    }
  }
}

export const passkeyApi = new PasskeyAPI()
export default passkeyApi