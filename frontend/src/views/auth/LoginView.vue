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
              :style="getProviderButtonStyle(provider)"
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

                <!-- Apple Icon -->
                <svg
                  v-else-if="provider.provider_type === 'apple'"
                  class="h-5 w-5"
                  fill="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path d="M17.05 20.28c-.98.95-2.05.8-3.08.35-1.09-.46-2.09-.48-3.24 0-1.44.62-2.2.44-3.06-.35C2.79 15.25 3.51 7.59 9.05 7.31c1.35.07 2.29.74 3.08.8 1.18-.24 2.31-.93 3.57-.84 1.51.12 2.65.72 3.4 1.8-3.12 1.87-2.38 5.98.48 7.13-.57 1.5-1.31 2.99-2.54 4.09l.01-.01zM12.03 7.25c-.15-2.23 1.66-4.07 3.74-4.25.29 2.58-2.34 4.5-3.74 4.25z"/>
                </svg>

                <!-- Discord Icon -->
                <svg
                  v-else-if="provider.provider_type === 'discord'"
                  class="h-5 w-5"
                  fill="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path d="M20.317 4.37a19.791 19.791 0 0 0-4.885-1.515a.074.074 0 0 0-.079.037c-.21.375-.444.864-.608 1.25a18.27 18.27 0 0 0-5.487 0a12.64 12.64 0 0 0-.617-1.25a.077.077 0 0 0-.079-.037A19.736 19.736 0 0 0 3.677 4.37a.07.07 0 0 0-.032.027C.533 9.046-.32 13.58.099 18.057a.082.082 0 0 0 .031.057a19.9 19.9 0 0 0 5.993 3.03a.078.078 0 0 0 .084-.028a14.09 14.09 0 0 0 1.226-1.994a.076.076 0 0 0-.041-.106a13.107 13.107 0 0 1-1.872-.892a.077.077 0 0 1-.008-.128a10.2 10.2 0 0 0 .372-.292a.074.074 0 0 1 .077-.01c3.928 1.793 8.18 1.793 12.062 0a.074.074 0 0 1 .078.01c.12.098.246.198.373.292a.077.077 0 0 1-.006.127a12.299 12.299 0 0 1-1.873.892a.077.077 0 0 0-.041.107c.36.698.772 1.362 1.225 1.993a.076.076 0 0 0 .084.028a19.839 19.839 0 0 0 6.002-3.03a.077.077 0 0 0 .032-.054c.5-5.177-.838-9.674-3.549-13.66a.061.061 0 0 0-.031-.03zM8.02 15.33c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.956-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.956 2.418-2.157 2.418zm7.975 0c-1.183 0-2.157-1.085-2.157-2.419c0-1.333.955-2.419 2.157-2.419c1.21 0 2.176 1.096 2.157 2.42c0 1.333-.946 2.418-2.157 2.418z"/>
                </svg>

                <!-- GitLab Icon -->
                <svg
                  v-else-if="provider.provider_type === 'gitlab'"
                  class="h-5 w-5"
                  viewBox="0 0 24 24"
                >
                  <path fill="#E24329" d="M23.955 13.587l-1.342-4.135-2.664-8.189a.455.455 0 0 0-.867 0L16.418 9.45H7.582L4.918 1.263a.455.455 0 0 0-.867 0L1.387 9.452.045 13.587a.924.924 0 0 0 .331 1.023L12 23.054l11.624-8.443a.924.924 0 0 0 .331-1.024"/>
                  <path fill="#FC6D26" d="M12 23.054l4.418-13.605H7.582z"/>
                  <path fill="#FCA326" d="M12 23.054l-4.418-13.605H1.387z"/>
                  <path fill="#FC6D26" d="M1.387 9.452l-1.342 4.135a.924.924 0 0 0 .331 1.023L12 23.054z"/>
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
      <div v-if="authStore.error && !isAccountDisabled" class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
        <div class="flex">
          <ExclamationTriangleIcon class="h-5 w-5 text-error-400" />
          <div class="ml-3">
            <p class="text-sm text-error-800 dark:text-error-200">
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

  <!-- Account Disabled Modal -->
  <TransitionRoot as="template" :show="showDisabledModal">
    <Dialog class="relative z-50" @close="closeDisabledModal">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 w-screen overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="relative transform overflow-hidden rounded-lg bg-surface px-4 pt-5 pb-4 text-left shadow-xl ring-1 ring-border transition-all sm:my-8 sm:w-full sm:max-w-lg sm:p-6">
              <div>
                <div class="mx-auto flex size-12 items-center justify-center rounded-full bg-primary-100 dark:bg-primary-900/30">
                  <LockClosedIcon class="size-6 text-primary-600 dark:text-primary-400" aria-hidden="true" />
                </div>
                <div class="mt-3 text-center sm:mt-5">
                  <DialogTitle as="h3" class="text-base font-semibold text-text">
                    Account Disabled
                  </DialogTitle>
                  <div class="mt-2">
                    <p class="text-sm text-text-secondary">
                      Your account has been disabled by an administrator. Please contact support for assistance.
                    </p>
                  </div>
                </div>
              </div>
              <div class="mt-5 sm:mt-6">
                <button
                  type="button"
                  class="inline-flex w-full justify-center rounded-md bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-500"
                  @click="closeDisabledModal"
                >
                  OK
                </button>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { EyeIcon, EyeSlashIcon, ExclamationTriangleIcon, LockClosedIcon } from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useAuthStore } from '@/stores/auth'
import type { LoginCredentials } from '@/types/auth'
import MFAChallenge from '@/components/auth/MFAChallenge.vue'
import { apiRequest } from '@/config/api.js'

// Router
const route = useRoute()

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
const showDisabledModal = ref(false)

// Whether a `?redirect=` URL points at us or one of our subdomains.
// The open-redirect guard that used to check startsWith(window.location.origin)
// blocked legitimate cross-subdomain flows: a web-access target like
// https://n8n.vpn1.example.com/ redirects the unauth visitor to
// https://app.privycs.com/login?redirect=... , but app.privycs.com is NOT
// the same origin as n8n.vpn1.example.com, so the guard skipped the
// post-login redirect and the user was stranded on the app dashboard.
//
// We still refuse arbitrary external redirects: the target's hostname must
// end with the current hostname's registrable base (e.g. privycs.com). The
// auth-token cookie is already Domain=.{base}, so any hostname ending in
// that base is inherently in-scope for the same browser principal.
function isSafeRedirect(target: string): boolean {
  if (!target) return false
  let u: URL
  try {
    u = new URL(target, window.location.origin)
  } catch (_) {
    return false
  }
  if (u.protocol !== 'https:' && u.protocol !== 'http:') return false
  const base = baseDomain(window.location.hostname)
  const host = u.hostname
  return host === base || host.endsWith('.' + base)
}

function baseDomain(host: string): string {
  // "app.privycs.com" -> "privycs.com"
  // "app.vpn.privycs.com" -> "vpn.privycs.com" (matches getCookieDomain on
  // the backend: the last-two-labels heuristic is approximate but good
  // enough for the deployments we ship; a public suffix list would be more
  // rigorous but pulling PSL into the SPA is overkill for a login guard).
  const parts = host.split('.')
  if (parts.length >= 3) return parts.slice(1).join('.')
  return host
}

// Ensure focus when component mounts (especially after logout)
onMounted(async () => {
  // If there's an external redirect AND the user is already authenticated (e.g., after
  // Chrome's credential manager reloaded the page following a successful passkey login),
  // redirect immediately. The HttpOnly auth-token cookie was set by the backend.
  const redirect = route.query.redirect as string
  if (redirect && isSafeRedirect(redirect)) {
    // Auto-redirect only when localStorage ALREADY has the token. The
    // previous logic also auto-redirected when the `/auth/status`
    // endpoint confirmed a valid HttpOnly cookie but localStorage was
    // empty - that created an infinite loop: LoginView saw cookie auth
    // and redirected to /dashboard, but the dashboard navigation guard
    // checks `localStorage.getItem('auth-token')` which was still empty,
    // so it bounced back to /login. Dropping the cookie-only auto-
    // redirect keeps the user on the login form in that edge case; once
    // they log in explicitly, localStorage gets populated and the
    // dashboard guard stops rejecting them.
    const hasToken = !!localStorage.getItem('auth-token')
    if (hasToken) {
      window.location.href = redirect
      return
    }
  }

  // Force focus on the window when login page loads
  setTimeout(() => {
    window.focus()
    document.body.focus()
  }, 100)

  // Check for account_disabled error in URL params (from OAuth redirect)
  const errorType = route.query.error as string
  const errorMessage = route.query.message as string

  if (errorType === 'account_disabled' || (errorMessage && errorMessage.toLowerCase().includes('disabled'))) {
    showDisabledModal.value = true
  } else if (errorType && errorMessage) {
    // Set other errors in authStore for display
    authStore.error = decodeURIComponent(errorMessage.replace(/\+/g, ' '))
  }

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

  if (!form.email || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.email = 'Please enter a valid email address'
    return false
  }

  if (!form.password) {
    errors.password = 'Password is required'
    return false
  }

  if (form.password.length < 8) {
    errors.password = 'Password must be at least 8 characters'
    return false
  }

  return true
}

// Handle form submission
const handleSubmit = async () => {
  if (!validateForm()) return

  try {
    const response = await authStore.login(form)
    // If login returned (no MFA needed) and there's an external redirect,
    // the completeLogin in auth store handles it. But as a safety net:
    const redirect = route.query.redirect as string
    if (redirect && isSafeRedirect(redirect)) {
      window.location.href = redirect
    }
  } catch (error) {
    console.error('Login error:', error)
  }
}

// Handle MFA submission
const handleMFASubmit = async (payload: { method: string; code: string }) => {
  try {
    const mfaResponse = await authStore.verifyMFA(payload.method, payload.code)
    // External redirect check (same pattern as passkey)
    const redirect = route.query.redirect as string
    if (redirect && isSafeRedirect(redirect)) {
      window.location.replace(redirect)
    }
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
      // Branching on redirect kind:
      //
      // 1. Relative path ("/dashboard"): the in-SPA router guard checks
      //    localStorage for the auth token; the passkey/login/finish
      //    response only sets an HttpOnly cookie, so we MUST go through
      //    loginWithPasskey to populate localStorage before navigating.
      //    Going straight to window.location.href without the store
      //    update causes the dashboard guard to bounce back to /login and
      //    re-prompt the passkey - the user sees "login failed" even
      //    though the WebAuthn dance succeeded.
      //
      // 2. Absolute cross-subdomain URL (https://n8n.vpn1.example.com/):
      //    the target is a third-party app behind our reverse proxy. The
      //    proxy reads the HttpOnly auth-token cookie (Domain=.privycs.com),
      //    so we do NOT need localStorage on the target origin at all.
      //    window.location.href is the right move - Vue state on the
      //    source origin is irrelevant to the proxied destination.
      const redirect = route.query.redirect as string
      const isRelativeRedirect = typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')
      if (redirect && isSafeRedirect(redirect) && !isRelativeRedirect) {
        window.location.href = redirect
        return
      }
      // Internal path OR no redirect: populate the auth store and let the
      // router take over. loginWithPasskey writes localStorage + token.value.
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


// Get provider button style with custom colors
const getProviderButtonStyle = (provider) => {
  // If custom button_color is provided, use it
  if (provider.button_color && provider.button_color !== '#000000') {
    const opacity = (provider.button_opacity ?? 100) / 100

    // Convert hex to RGB for opacity support
    const hex = provider.button_color.replace('#', '')
    const r = parseInt(hex.substring(0, 2), 16)
    const g = parseInt(hex.substring(2, 4), 16)
    const b = parseInt(hex.substring(4, 6), 16)

    // Detect dark mode
    const isDarkMode = document.documentElement.classList.contains('dark') ||
                       window.matchMedia('(prefers-color-scheme: dark)').matches

    // Use configured text colors based on theme
    const textColor = isDarkMode
      ? (provider.button_text_color_dark || '#FFFFFF')
      : (provider.button_text_color || '#000000')

    return {
      backgroundColor: `rgba(${r}, ${g}, ${b}, ${opacity})`,
      borderColor: `rgba(${r}, ${g}, ${b}, ${Math.min(opacity + 0.2, 1)})`,
      color: textColor
    }
  }

  // Otherwise return empty object - let CSS classes handle styling
  return {}
}

// Get provider button classes based on official brand guidelines
const getProviderButtonClass = (provider) => {
  if (oauthLoading.value) {
    return 'opacity-50 cursor-not-allowed border-border bg-surface-secondary text-text-tertiary'
  }

  // If custom color is set, use neutral classes (styling is handled by getProviderButtonStyle)
  if (provider.button_color && provider.button_color !== '#000000') {
    return 'hover:opacity-90 focus:ring-2 focus:ring-offset-2'
  }

  // Default brand colors for known providers
  switch (provider.provider_type) {
    case 'google':
      // Google Identity Platform brand guidelines - white button with subtle border
      return 'border-border text-text bg-surface hover:bg-surface-tertiary focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'

    case 'github':
      // GitHub brand guidelines - dark button for light mode, lighter for dark mode
      return 'border-text dark:border-border-secondary text-white dark:text-text-inverse bg-text dark:bg-surface-hover hover:bg-text-secondary dark:hover:bg-text-tertiary focus:ring-2 focus:ring-border focus:ring-offset-2'

    case 'gitlab':
      // GitLab brand guidelines - warning/red accent
      return 'border-primary-600 dark:border-primary-500 text-white bg-primary-600 dark:bg-primary-700 hover:bg-primary-700 dark:hover:bg-primary-800 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'

    case 'discord':
      // Discord brand guidelines - secondary color
      return 'border-primary-600 dark:border-primary-500 text-white bg-primary-600 dark:bg-primary-700 hover:bg-primary-700 dark:hover:bg-primary-800 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'

    case 'apple':
      // Apple brand guidelines - black button for light mode, white for dark mode
      return 'border-text dark:border-border-secondary text-white dark:text-text bg-text dark:bg-white hover:bg-text-secondary dark:hover:bg-surface-tertiary focus:ring-2 focus:ring-border focus:ring-offset-2'

    case 'authentik':
      // Authentik brand - warning accent
      return 'border-primary-400 dark:border-primary-500 text-white bg-primary-500 dark:bg-primary-600 hover:bg-primary-600 dark:hover:bg-primary-700 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'

    default:
      // Custom providers use neutral styling
      return 'border-border text-text bg-surface hover:bg-surface-tertiary focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
  }
}

// Reset to login form
const resetLogin = () => {
  authStore.requiresMFA = false
  authStore.intermediateToken = null
  authStore.availableMFAMethods = []
  authStore.error = null
}

// Detect account disabled error
const isAccountDisabled = computed(() => {
  return authStore.error?.toLowerCase().includes('disabled') ||
         authStore.error?.toLowerCase().includes('deactivated')
})

// Watch for account disabled error and show modal
watch(isAccountDisabled, (disabled) => {
  if (disabled) {
    showDisabledModal.value = true
  }
})

// Close modal and clear error
const closeDisabledModal = () => {
  showDisabledModal.value = false
  authStore.error = null
}
</script>
