<template>
  <!-- MFA Challenge -->
  <div v-if="authStore.requiresMFA" class="card">
    <div class="lead-k">Two-factor <span class="ln"></span></div>
    <h1>Verify it's you</h1>
    <p class="sub">Enter your second factor to finish signing in.</p>
    <MFAChallenge
      :available-methods="authStore.availableMFAMethods"
      :preferred-method="authStore.preferredMFAMethod"
      :is-loading="authStore.isLoading"
      :error="authStore.error"
      @submit="handleMFASubmit"
      @error="handleMFAError"
    />
    <button type="button" @click="resetLogin" class="link" style="display:block;margin-top:18px;background:none;border:0;cursor:pointer">&larr; Back to login</button>
  </div>

  <!-- Login -->
  <div v-else class="card">
    <div class="lead-k">Sign in <span class="ln"></span></div>
    <h1>Welcome back</h1>
    <p class="sub">Sign in to your Privycs console.</p>

    <div v-if="isAccountLocked" class="auth-locked">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/></svg>
      <span>{{ authStore.error }}</span>
    </div>
    <div v-else-if="authStore.error && !isAccountDisabled" class="auth-err">{{ authStore.error }}</div>

    <form @submit.prevent="handleSubmit">
      <div class="field">
        <label for="email">Email address</label>
        <div class="inp">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="m3 7 9 6 9-6"/></svg>
          <input id="email" v-model="form.email" type="email" autocomplete="email" required placeholder="Enter your email" />
        </div>
        <p v-if="errors.email" class="auth-err" style="margin:8px 0 0;padding:0;border:0;background:none">{{ errors.email }}</p>
      </div>

      <div class="field">
        <label for="password">Password</label>
        <div class="inp">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="4" y="11" width="16" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/></svg>
          <input id="password" v-model="form.password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" required placeholder="Enter your password" />
          <button type="button" class="eye" @click="showPassword = !showPassword">
            <EyeIcon v-if="!showPassword" />
            <EyeSlashIcon v-else />
          </button>
        </div>
        <p v-if="errors.password" class="auth-err" style="margin:8px 0 0;padding:0;border:0;background:none">{{ errors.password }}</p>
      </div>

      <div class="row">
        <AppCheckbox v-model="form.rememberMe" label="Remember me" />
        <router-link to="/forgot-password" class="link">Forgot your password?</router-link>
      </div>

      <button type="submit" :disabled="authStore.isLoading" class="btn btn-primary">
        <svg v-if="authStore.isLoading" class="animate-spin" style="width:18px;height:18px" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
        {{ authStore.isLoading ? 'Signing in...' : 'Sign in' }}
      </button>
    </form>

    <!-- Alternative auth -->
    <div class="divider"><span class="ln"></span><span>OR</span><span class="ln"></span></div>
    <div class="alts">
      <button v-if="passkeySupported" type="button" class="alt" @click="handleUsernamelessPasskey" :disabled="passkeyLoading">
        <svg v-if="passkeyLoading" class="animate-spin" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"></path></svg>
        <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/></svg>
        {{ passkeyLoading ? 'Authenticating...' : 'Passkey' }}
      </button>
      <button
        v-for="provider in oauthProviders"
        :key="provider.id"
        type="button"
        class="alt"
        @click="handleOAuthLogin(provider.id)"
        :disabled="oauthLoading"
      >
        <img v-if="provider.icon_url && (provider.provider_type === 'custom' || provider.provider_type === 'authentik')" :src="provider.icon_url" :alt="provider.name" class="object-contain" />
        <svg v-else-if="provider.provider_type === 'github'" fill="currentColor" viewBox="0 0 24 24"><path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/></svg>
        <svg v-else-if="provider.provider_type === 'google'" viewBox="0 0 24 24"><path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/><path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/><path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/><path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/></svg>
        <svg v-else-if="provider.provider_type === 'apple'" fill="currentColor" viewBox="0 0 24 24"><path d="M17.05 20.28c-.98.95-2.05.8-3.08.35-1.09-.46-2.09-.48-3.24 0-1.44.62-2.2.44-3.06-.35C2.79 15.25 3.51 7.59 9.05 7.31c1.35.07 2.29.74 3.08.8 1.18-.24 2.31-.93 3.57-.84 1.51.12 2.65.72 3.4 1.8-3.12 1.87-2.38 5.98.48 7.13-.57 1.5-1.31 2.99-2.54 4.09l.01-.01zM12.03 7.25c-.15-2.23 1.66-4.07 3.74-4.25.29 2.58-2.34 4.5-3.74 4.25z"/></svg>
        <svg v-else fill="currentColor" viewBox="0 0 20 20"><path fill-rule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clip-rule="evenodd"/></svg>
        <span>{{ provider.button_text || provider.name }}</span>
      </button>
    </div>

    <div class="mfa">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>
      Multi-factor authentication is enforced where enabled on your account.
    </div>

    <div class="signup">Don't have an account? <router-link to="/register" class="link">Sign up</router-link></div>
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
            <DialogPanel class="dlg dlg--sm">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <LockClosedIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> ACCOUNT · DISABLED <span class="br">]</span></span>
                  <DialogTitle as="h2">Account Disabled</DialogTitle>
                </div>
                <button type="button" class="x" aria-label="Close" @click="closeDisabledModal">
                  <XMarkIcon class="h-5 w-5" />
                </button>
              </div>

              <!-- ================= BODY ================= -->
              <div class="dlg-body">
                <p style="margin:0;color:var(--fg-2);font-size:14px;line-height:1.55">
                  Your account has been disabled by an administrator. Please contact support for assistance.
                </p>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <button type="button" class="btn btn-primary" @click="closeDisabledModal">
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
import { tr } from '@/i18n'
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { EyeIcon, EyeSlashIcon, ExclamationTriangleIcon, LockClosedIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'
import { useAuthStore } from '@/stores/auth'
import type { LoginCredentials } from '@/types/auth'
import MFAChallenge from '@/components/auth/MFAChallenge.vue'
import AppCheckbox from '@/components/ui/AppCheckbox.vue'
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

// Offer the passkey button only where WebAuthn exists. Feature detection, not a
// browser-version table: the version thresholds the removed PasskeyLogin
// component carried (Chrome 67, Firefox 60) date from 2018 and would exclude
// nobody today, while still misjudging any browser they did not enumerate.
// Checked once at setup because the capability cannot change while the page
// lives, and read synchronously so the button is never briefly offered.
const passkeySupported = ref(
  typeof navigator !== 'undefined' &&
    !!(navigator.credentials && navigator.credentials.create && navigator.credentials.get)
)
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
    // Auto-redirect only when a REAL session exists. Determine that from the
    // httpOnly auth-token cookie via initAuth() (a /api/v1/auth/me probe) -- NOT
    // from the csrf-token cookie, which is set for every visitor (including logged
    // out) and therefore caused a redirect loop after logout: /dashboard -> guard
    // -> /login?redirect=/dashboard -> here -> /dashboard -> ...
    if (!authStore.isInitialized) {
      await authStore.initAuth()
    }
    if (authStore.isAuthenticated) {
      window.location.href = redirect
      return
    }
  }

  // Force focus on the window when login page loads
  setTimeout(() => {
    // Guard against a torn-down environment: in unit tests this 100ms timer can
    // fire after jsdom is disposed, where `window`/`document` no longer exist
    // (ReferenceError). In production both are always present, so this is a no-op.
    if (typeof window === 'undefined' || typeof document === 'undefined') return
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
    errors.email = tr('Email is required')
    return false
  }

  if (!form.email || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(form.email)) {
    errors.email = tr('Please enter a valid email address')
    return false
  }

  if (!form.password) {
    errors.password = tr('Password is required')
    return false
  }

  if (form.password.length < 8) {
    errors.password = tr('Password must be at least 8 characters')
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
      throw new Error(response.message || tr('Passkey authentication failed'))
    }
  } catch (error) {
    console.error('Usernameless passkey login error:', error)
    let errorMessage = tr('Passkey authentication failed')

    // Handle specific WebAuthn errors
    if (error.name === 'NotAllowedError') {
      errorMessage = tr('Passkey authentication was cancelled or blocked')
    }

    if (error.message.includes('cancelled') || error.message.includes('abort')) {
      errorMessage = tr('Passkey authentication was cancelled')
    } else if (error.message.includes('not supported')) {
      errorMessage = tr('Passkeys are not supported on this device')
    } else if (error.message.includes('timeout')) {
      errorMessage = tr('Passkey authentication timed out')
    } else if (error.message.includes('network')) {
      errorMessage = tr('Network error during authentication')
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

// Detect account lockout (too many failed login attempts) so it can be shown
// distinctly from a normal "invalid credentials" error.
const isAccountLocked = computed(() => {
  return !!authStore.error && authStore.error.toLowerCase().includes('locked')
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
