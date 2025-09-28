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

          <div class="grid gap-3" :class="oauthProviders.length === 1 ? 'grid-cols-1' : 'grid-cols-2'">
            <button
              v-for="provider in oauthProviders"
              :key="provider.id"
              @click="handleOAuthLogin(provider.id)"
              type="button"
              :disabled="oauthLoading"
              class="relative inline-flex items-center justify-center px-4 py-2 border border-border rounded-lg text-sm font-medium text-text bg-card hover:bg-accent focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors duration-200"
              :class="{ 'opacity-50 cursor-not-allowed': oauthLoading }"
            >
              <img
                v-if="provider.icon_url"
                :src="provider.icon_url"
                :alt="provider.name"
                class="h-5 w-5 mr-2"
              />
              <svg
                v-else
                class="h-5 w-5 mr-2"
                fill="currentColor"
                viewBox="0 0 20 20"
              >
                <path d="M10 12a2 2 0 100-4 2 2 0 000 4z"/>
                <path fill-rule="evenodd" d="M.458 10C1.732 5.943 5.522 3 10 3s8.268 2.943 9.542 7c-1.274 4.057-5.064 7-9.542 7S1.732 14.057.458 10zM14 10a4 4 0 11-8 0 4 4 0 018 0z" clip-rule="evenodd"/>
              </svg>
              {{ provider.button_text || `Sign in with ${provider.name}` }}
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

// Reset to login form
const resetLogin = () => {
  authStore.requiresMFA = false
  authStore.intermediateToken = null
  authStore.availableMFAMethods = []
  authStore.error = null
}
</script>