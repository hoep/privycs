<template>
  <div class="min-h-screen flex items-center justify-center bg-surface py-12 px-4 sm:px-6 lg:px-8">
    <div class="max-w-md w-full space-y-8">
      <div class="text-center">
        <div v-if="isLoading" class="space-y-4">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-500 mx-auto"></div>
          <h2 class="text-xl font-medium text-text">
            Completing OAuth Login...
          </h2>
          <p class="text-sm text-text-secondary">
            Please wait while we verify your authentication.
          </p>
        </div>
        
        <div v-else-if="error" class="space-y-4">
          <div class="text-red-500 dark:text-red-400">
            <svg class="h-12 w-12 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.732-.833-2.5 0L4.268 19.5c-.77.833.192 2.5 1.732 2.5z" />
            </svg>
          </div>
          <h2 class="text-xl font-medium text-red-900 dark:text-red-100">
            OAuth Login Failed
          </h2>
          <p class="text-sm text-red-600 dark:text-red-300">
            {{ error }}
          </p>
          <button
            @click="redirectToLogin"
            class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-500 hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 dark:focus:ring-offset-surface"
          >
            Back to Login
          </button>
        </div>

        <div v-else-if="success" class="space-y-4">
          <div class="text-green-500 dark:text-green-400">
            <svg class="h-12 w-12 mx-auto" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
          </div>
          <h2 class="text-xl font-medium text-green-900 dark:text-green-100">
            Login Successful
          </h2>
          <p class="text-sm text-green-600 dark:text-green-300">
            Redirecting to dashboard...
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isLoading = ref(true)
const error = ref('')
const success = ref(false)

const redirectToLogin = () => {
  router.push('/login')
}

onMounted(async () => {
  
  try {
    // Debug: Log all query parameters
    
    // Get token from URL parameters (Backend should pass this as query param)
    const token = route.query.token as string
    const authMethod = route.query.auth_method as string || 'oauth'
    const errorParam = route.query.error as string
    
    // Also check URL hash for token (some OAuth implementations use hash)
    const hashParams = new URLSearchParams(window.location.hash.substring(1))
    const hashToken = hashParams.get('token') || hashParams.get('access_token')
    
    
    if (errorParam) {
      throw new Error(decodeURIComponent(errorParam))
    }
    
    const finalToken = token || hashToken
    if (!finalToken) {
      throw new Error('No authentication token received from OAuth provider. Check backend OAuth callback implementation.')
    }
    
    // Use existing auth store methods to handle the token
    // This preserves all existing authentication logic
    localStorage.setItem('auth-token', finalToken)
    localStorage.setItem('auth-method', authMethod)
    
    // Load user profile using existing auth store method
    await authStore.loadUserFromToken()
    
    success.value = true
    
    // Redirect to dashboard after successful login
    setTimeout(() => {
      const redirectTo = (route.query.redirect as string) || '/dashboard'
      router.push(redirectTo)
    }, 1500)
    
  } catch (err) {
    console.error('OAuth callback error:', err)
    error.value = err.message || 'Failed to complete OAuth login'
  } finally {
    isLoading.value = false
  }
})
</script>