<template>
  <div class="w-full max-w-md">
    <!-- MFA Challenge Form -->
    <div v-if="authStore.requiresMFA" class="space-y-6">
      <MFAChallenge
        :available-methods="authStore.availableMFAMethods"
        :preferred-method="authStore.preferredMFAMethod"
        :is-loading="authStore.isLoading"
        :error="authStore.error"
        @submit="handleMFASubmit"
        @error="handleMFAError"
      />
      <button
        @click="resetLogin"
        class="w-full text-center text-sm text-text-secondary hover:text-text"
      >
        ← Back to login
      </button>
    </div>

    <!-- Regular Login Form -->
    <div v-else class="space-y-6">
      <!-- Usernameless Passkey Login First -->
      <div class="space-y-4">
        <div class="text-center mb-4">
          <h3 class="text-lg font-semibold text-text mb-2">Welcome back!</h3>
          <p class="text-sm text-text-secondary">Sign in with your passkey or password</p>
        </div>
        
        <button
          type="button"
          @click="handleUsernamelessPasskey"
          :disabled="passkeyLoading"
          class="w-full flex justify-center items-center px-4 py-3 border-2 border-primary-300 rounded-lg text-sm font-medium text-primary-700 bg-primary-50 hover:bg-primary-100 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors duration-200"
          :class="{ 'opacity-50 cursor-not-allowed': passkeyLoading }"
        >
          <svg
            v-if="passkeyLoading"
            class="animate-spin -ml-1 mr-3 h-5 w-5 text-primary-700"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          <svg
            v-else
            class="h-5 w-5 mr-3 text-primary-700"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
          </svg>
          {{ passkeyLoading ? 'Authenticating...' : 'Sign in with Passkey' }}
        </button>

        <!-- OAuth Providers -->
        <div v-if="oauthProviders.length > 0" class="space-y-3">
          <div class="relative">
            <div class="absolute inset-0 flex items-center">
              <div class="w-full border-t border-border"></div>
            </div>
            <div class="relative flex justify-center text-sm">
              <span class="px-4 bg-background text-text-secondary">or continue with</span>
            </div>
          </div>

          <div class="grid gap-3" :class="oauthProviders.length === 1 ? 'grid-cols-1' : oauthProviders.length === 2 ? 'grid-cols-2' : 'grid-cols-1 sm:grid-cols-2'">
            <button
              v-for="provider in oauthProviders"
              :key="provider.id"
              @click="handleOAuthLogin(provider.id)"
              type="button"
              :disabled="oauthLoading"
              class="relative inline-flex items-center justify-center px-4 py-3 border rounded-lg text-sm font-medium focus:outline-none focus:ring-2 focus:ring-offset-2 transition-all duration-200 shadow-sm min-h-[44px]"
              :class="getProviderButtonClass(provider)"
            >
              <!-- Provider Icon -->
              <div class="h-5 w-5 mr-2.5 flex-shrink-0 flex items-center justify-center">
                <!-- Custom/Uploaded Icon -->
                <img
                  v-if="provider.icon_url && (provider.provider_type === 'custom' || provider.provider_type === 'authentik')"
                  :src="provider.icon_url"
                  :alt="provider.name"
                  class="h-5 w-5 object-contain"
                />
                
                <!-- GitHub Icon -->
                <svg
                  v-else-if="provider.provider_type === 'github'"
                  class="h-5 w-5"
                  fill="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
                </svg>
                
                <!-- Google Icon -->
                <svg
                  v-else-if="provider.provider_type === 'google'"
                  class="h-5 w-5"
                  viewBox="0 0 24 24"
                >
                  <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                  <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                  <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                  <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
                </svg>
                
                <!-- Microsoft Icon -->
                <svg
                  v-else-if="provider.provider_type === 'microsoft'"
                  class="h-5 w-5"
                  viewBox="0 0 24 24"
                >
                  <path fill="#F25022" d="M1 1h10v10H1z"/>
                  <path fill="#00A4EF" d="M13 1h10v10H13z"/>
                  <path fill="#7FBA00" d="M1 13h10v10H1z"/>
                  <path fill="#FFB900" d="M13 13h10v10H13z"/>
                </svg>
                
                <!-- Generic fallback icon -->
                <svg
                  v-else
                  class="h-5 w-5"
                  fill="currentColor"
                  viewBox="0 0 20 20"
                >
                  <path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"/>
                </svg>
              </div>
              <span>{{ provider.button_text || `Sign in with ${provider.name}` }}</span>
            </button>
          </div>
        </div>
        
        <div class="relative my-6">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-border"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-4 bg-background text-text-secondary">or use password</span>
          </div>
        </div>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-6">
      <div>
        <label for="email" class="block text-sm font-medium text-text-secondary">
          Email address
        </label>
        <div class="mt-1">
          <input
            id="email"
            v-model="form.email"
            type="email"
            autocomplete="email"
            required
            class="input"
            :class="{ 'border-danger-500': errors.email }"
            placeholder="Enter your email"
          />
        </div>
        <p v-if="errors.email" class="mt-1 text-sm text-danger-600">
          {{ errors.email }}
        </p>
      </div>

      <div>
        <label for="password" class="block text-sm font-medium text-text-secondary">
          Password
        </label>
        <div class="mt-1 relative">
          <input
            id="password"
            v-model="form.password"
            :type="showPassword ? 'text' : 'password'"
            autocomplete="current-password"
            required
            class="input pr-10"
            :class="{ 'border-danger-500': errors.password }"
            placeholder="Enter your password"
          />
          <button
            type="button"
            class="absolute inset-y-0 right-0 pr-3 flex items-center"
            @click="showPassword = !showPassword"
          >
            <EyeIcon
              v-if="!showPassword"
              class="h-5 w-5 text-text-tertiary hover:text-text-secondary"
            />
            <EyeSlashIcon
              v-else
              class="h-5 w-5 text-text-tertiary hover:text-text-secondary"
            />
          </button>
        </div>
        <p v-if="errors.password" class="mt-1 text-sm text-danger-600">
          {{ errors.password }}
        </p>
      </div>

      <div class="flex items-center justify-between">
        <div class="flex items-center">
          <input
            id="remember-me"
            v-model="form.rememberMe"
            type="checkbox"
            class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
          />
          <label for="remember-me" class="ml-2 block text-sm text-text-secondary">
            Remember me
          </label>
        </div>

        <div class="text-sm">
          <router-link
            to="/forgot-password"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            Forgot your password?
          </router-link>
        </div>
      </div>

      <!-- Error display -->
      <div v-if="authStore.error" class="rounded-md bg-danger-50 dark:bg-danger-900/20 p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-danger-400" />
          <div class="ml-3">
            <p class="text-sm text-danger-800 dark:text-danger-200">
              {{ authStore.error }}
            </p>
          </div>
        </div>
      </div>

      <div>
        <button
          type="submit"
          :disabled="authStore.isLoading"
          class="btn btn-primary w-full flex justify-center items-center"
          :class="{ 'opacity-50 cursor-not-allowed': authStore.isLoading }"
        >
          <svg
            v-if="authStore.isLoading"
            class="animate-spin -ml-1 mr-3 h-5 w-5 text-white"
            xmlns="http://www.w3.org/2000/svg"
            fill="none"
            viewBox="0 0 24 24"
          >
            <circle
              class="opacity-25"
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="4"
            ></circle>
            <path
              class="opacity-75"
              fill="currentColor"
              d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
            ></path>
          </svg>
          {{ authStore.isLoading ? 'Signing in...' : 'Sign in' }}
        </button>
      </div>

      <div class="text-center">
        <p class="text-sm text-text-secondary">
          Don't have an account?
          <router-link
            to="/register"
            class="font-medium text-primary-600 hover:text-primary-500"
          >
            Sign up
          </router-link>
        </p>
      </div>
    </form>

      </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { EyeIcon, EyeSlashIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import type { LoginCredentials } from '@/types/auth'
import MFAChallenge from '@/components/auth/MFAChallenge.vue'
import { apiRequest } from '@/config/api.js'

// Store
const authStore = useAuthStore()

// Form state
const form = reactive<LoginCredentials>({
  email: '',
  password: '',
  rememberMe: false
})

const showPassword = ref(false)
const passkeyLoading = ref(false)
const oauthProviders = ref([])
const oauthLoading = ref(false)

// Ensure focus when component mounts (especially after logout)
onMounted(async () => {
  // Force focus on the window when login page loads
  setTimeout(() => {
    window.focus()
    document.body.focus()
  }, 100)
  
  // Load OAuth providers - with fallback to empty array if not available
  try {
    const data = await apiRequest('/api/v1/oauth/providers?enabled_only=true')
    if (data && data.success) {
      oauthProviders.value = data.providers || []
    }
  } catch (error) {
    // OAuth providers might not be configured or endpoint might require auth
    // This is not critical - just don't show OAuth options
    oauthProviders.value = []
  }
})

// Form errors
const errors = reactive({
  email: '',
  password: ''
})

// Validation
const validateForm = () => {
  errors.email = ''
  errors.password = ''
  
  if (!form.email) {
    errors.email = 'Email is required'
    return false
  }
  
  if (!form.email.includes('@')) {
    errors.email = 'Please enter a valid email'
    return false
  }
  
  if (!form.password) {
    errors.password = 'Password is required'
    return false
  }
  
  if (form.password.length < 6) {
    errors.password = 'Password must be at least 6 characters'
    return false
  }
  
  return true
}

// Handle form submission
const handleSubmit = async () => {
  if (!validateForm()) return
  
  try {
    await authStore.login(form)
  } catch (error) {
    console.error('Login error:', error)
  }
}

// Handle MFA submission
const handleMFASubmit = async (payload: { method: string; code: string }) => {
  try {
    await authStore.verifyMFA(payload.method, payload.code)
  } catch (error) {
    console.error('MFA verification error:', error)
  }
}

// Handle MFA errors
const handleMFAError = (error: string) => {
  authStore.error = error
}

// Handle usernameless passkey login - completely inline to preserve user activation
const handleUsernamelessPasskey = async (event) => {
  if (passkeyLoading.value) return
  
  // Don't prevent default - let browser handle user activation naturally
  
  passkeyLoading.value = true
  authStore.error = ''
  
  try {
    // Import API inline to minimize delay
    const { passkeyApi } = await import('@/services/passkeyApi.js')
    
    // Call WebAuthn API directly in the same stack as user interaction
    const response = await passkeyApi.authenticateWithUsernamelessPasskey()
    
    if (response.success) {
      // Complete login with the authenticated user
      await authStore.loginWithPasskey(response)
    } else {
      throw new Error(response.message || 'Passkey authentication failed')
    }
  } catch (error) {
    console.error('Usernameless passkey login error:', error)
    let errorMessage = 'Passkey authentication failed'
    
    // Handle specific WebAuthn errors
    if (error.name === 'NotAllowedError') {
      errorMessage = 'Passkey authentication was cancelled or blocked'
    }
    
    if (error.message.includes('cancelled') || error.message.includes('abort')) {
      errorMessage = 'Passkey authentication was cancelled'
    } else if (error.message.includes('not supported')) {
      errorMessage = 'Passkeys are not supported on this device'
    } else if (error.message.includes('timeout')) {
      errorMessage = 'Passkey authentication timed out'
    } else if (error.message.includes('network')) {
      errorMessage = 'Network error during authentication'
    } else if (error.message) {
      errorMessage = error.message
    }
    
    authStore.error = errorMessage
  } finally {
    passkeyLoading.value = false
  }
}

// Handle OAuth login
const handleOAuthLogin = (providerId) => {
  oauthLoading.value = true
  // Redirect to OAuth start endpoint
  window.location.href = `/api/v1/oauth/start/${providerId}`
}


// Get provider button classes based on official brand guidelines
const getProviderButtonClass = (provider) => {
  if (oauthLoading.value) {
    return 'opacity-50 cursor-not-allowed border-gray-300 bg-gray-100 text-gray-400'
  }

  switch (provider.provider_type) {
    case 'google':
      // Google Identity Platform brand guidelines - white button with subtle border
      return 'border-gray-300 dark:border-gray-500 text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:ring-2 focus:ring-blue-500 focus:ring-offset-2'
    
    case 'github':
      // GitHub brand guidelines - dark button for light mode, lighter for dark mode
      return 'border-gray-800 dark:border-gray-500 text-white dark:text-gray-100 bg-gray-900 dark:bg-gray-700 hover:bg-gray-800 dark:hover:bg-gray-600 focus:ring-2 focus:ring-gray-500 focus:ring-offset-2'
    
    case 'microsoft':
      // Microsoft brand guidelines - clean white button with blue accent
      return 'border-gray-300 dark:border-gray-500 text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:ring-2 focus:ring-blue-500 focus:ring-offset-2'
    
    case 'authentik':
      // Authentik brand - orange accent
      return 'border-orange-400 dark:border-orange-500 text-white bg-orange-500 dark:bg-orange-600 hover:bg-orange-600 dark:hover:bg-orange-700 focus:ring-2 focus:ring-orange-500 focus:ring-offset-2'
    
    default:
      // Custom providers use neutral styling
      return 'border-gray-300 dark:border-gray-500 text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
  }
}

// Reset to login form
const resetLogin = () => {
  authStore.requiresMFA = false
  authStore.intermediateToken = null
  authStore.availableMFAMethods = []
  authStore.error = null
}
</script>