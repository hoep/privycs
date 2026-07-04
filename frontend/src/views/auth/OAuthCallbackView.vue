<template>
  <!-- Compact OAuth Status Overlay -->
  <div class="fixed inset-0 bg-overlay backdrop-blur-sm z-50 flex items-center justify-center p-4">
    <div class="bg-surface rounded-lg shadow-xl border border-border max-w-sm w-full mx-auto">

      <!-- Loading State -->
      <div v-if="isLoading" class="p-6 text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-500 mx-auto mb-4"></div>
        <h3 class="text-lg font-medium text-text mb-2">
          Completing OAuth Login
        </h3>
        <p class="text-sm text-text-secondary">
          Verifying authentication...
        </p>
      </div>

      <!-- Pending Approval State -->
      <div v-else-if="pendingApproval" class="p-6 text-center">
        <div class="mx-auto mb-4 w-12 h-12 rounded-full bg-warning-100 dark:bg-warning-900/20 flex items-center justify-center">
          <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>
        <h3 class="text-lg font-medium text-warning-900 dark:text-warning-100 mb-2">
          Account Pending Approval
        </h3>
        <p class="text-sm text-warning-700 dark:text-warning-300 mb-4">
          Your account has been created successfully and is pending admin approval. You will receive an email notification once your account is activated.
        </p>
        <button
          @click="redirectToLogin"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-500 hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
        >
          Back to Login
        </button>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="p-6 text-center">
        <div class="mx-auto mb-4 w-12 h-12 rounded-full bg-error-100 dark:bg-error-900/20 flex items-center justify-center">
          <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.732-.833-2.5 0L4.268 19.5c-.77.833.192 2.5 1.732 2.5z" />
          </svg>
        </div>
        <h3 class="text-lg font-medium text-error-900 dark:text-error-100 mb-2">
          OAuth Login Failed
        </h3>
        <p class="text-sm text-error-600 dark:text-error-300 mb-4">
          {{ error }}
        </p>
        <button
          @click="redirectToLogin"
          class="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-primary-500 hover:bg-primary-600 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-primary-500 transition-colors"
        >
          Back to Login
        </button>
      </div>

      <!-- Success State -->
      <div v-else-if="success" class="p-6 text-center">
        <div class="mx-auto mb-4 w-12 h-12 rounded-full bg-success-100 dark:bg-success-900/20 flex items-center justify-center">
          <svg class="h-6 w-6 text-primary-600 dark:text-primary-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
          </svg>
        </div>
        <h3 class="text-lg font-medium text-success-900 dark:text-success-100 mb-2">
          Login Successful
        </h3>
        <p class="text-sm text-success-600 dark:text-success-300">
          Redirecting to dashboard...
        </p>
        <!-- Progress bar -->
        <div class="mt-4 w-full bg-success-200 dark:bg-success-900/30 rounded-full h-1">
          <div class="bg-success-500 h-1 rounded-full animate-pulse" :style="{ width: '100%' }"></div>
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
const pendingApproval = ref(false)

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
      // Check for pending approval status
      if (errorParam === 'pending_approval') {
        // Clear any existing auth tokens/cookies to prevent auto-login
        // DO NOT call authStore.logout() as it redirects to /login
        localStorage.removeItem('auth-token')
        localStorage.removeItem('auth-method')
        localStorage.removeItem('refresh-token')
        localStorage.removeItem('user')

        // Clear auth store state directly without redirect
        authStore.user = null
        authStore.token = null
        authStore.refreshToken = null

        pendingApproval.value = true
        isLoading.value = false
        return
      }
      throw new Error(decodeURIComponent(errorParam))
    }

    const finalToken = token || hashToken
    if (!finalToken) {
      throw new Error('No authentication token received from OAuth provider. Check backend OAuth callback implementation.')
    }

    // The backend OAuth callback (oauth_api.go) has already set the httpOnly
    // auth-token cookie; hydrate the user from it via /api/v1/auth/me. The JWT is
    // never written to localStorage. auth-method is a non-credential UI hint.
    localStorage.setItem('auth-method', authMethod)

    // Load user profile from the auth-token cookie.
    await authStore.loadUserFromToken()

    success.value = true

    // Redirect to dashboard after successful login
    // Validate redirect URL to prevent open redirect attacks
    setTimeout(() => {
      const redirectTo = (route.query.redirect as string) || '/dashboard'
      // Only allow relative paths starting with / (not //) to prevent open redirects
      if (redirectTo && redirectTo.startsWith('/') && !redirectTo.startsWith('//')) {
        router.push(redirectTo)
      } else {
        router.push('/dashboard')
      }
    }, 1500)

  } catch (err) {
    console.error('OAuth callback error:', err)
    error.value = err.message || 'Failed to complete OAuth login'
  } finally {
    isLoading.value = false
  }
})
</script>
