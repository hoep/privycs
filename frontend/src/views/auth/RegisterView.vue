<template>
  <div class="w-full max-w-md">
    <!-- Debug: Always show something -->
    <div v-if="false" class="text-error-500">DEBUG: RegisterView is rendering</div>

    <!-- Success Message -->
    <div v-if="registrationSuccess" class="text-center space-y-6">
      <div class="rounded-lg bg-success-50 dark:bg-success-900/20 p-6">
        <svg class="mx-auto h-12 w-12 text-success-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"></path>
        </svg>
        <h3 class="mt-4 text-lg font-semibold text-success-900 dark:text-success-100">Account Created!</h3>
        <p class="mt-2 text-sm text-success-700 dark:text-success-300">
          Your account has been created successfully. An administrator will review and activate your account shortly.
        </p>
        <p class="mt-2 text-xs text-success-600 dark:text-success-400">
          You will receive an email notification once your account is activated.
        </p>
      </div>
      <router-link
        to="/login"
        class="inline-flex justify-center rounded-md bg-primary-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-primary-500"
      >
        Back to Login
      </router-link>
    </div>

    <!-- Registration Form -->
    <div v-else>
      <div class="text-center mb-8">
        <h2 class="text-2xl font-bold text-text">Create your account</h2>
        <p class="mt-2 text-sm text-text-secondary">
          Join Privycs and secure your network infrastructure
        </p>
      </div>

      <!-- OAuth Options -->
      <div v-if="oauthProviders.length > 0" class="space-y-3 mb-6">
        <div class="relative">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-border"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-4 bg-background text-text-secondary">Sign up with</span>
          </div>
        </div>

        <div class="grid gap-3" :class="oauthProviders.length === 1 ? 'grid-cols-1' : oauthProviders.length === 2 ? 'grid-cols-2' : 'grid-cols-1 sm:grid-cols-2'">
          <button
            v-for="provider in oauthProviders"
            :key="provider.id"
            @click="handleOAuthSignup(provider)"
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
            <span>{{ provider.button_text || `Sign up with ${provider.name}` }}</span>
          </button>
        </div>

        <div class="relative">
          <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-border"></div>
          </div>
          <div class="relative flex justify-center text-sm">
            <span class="px-4 bg-background text-text-secondary">or use email</span>
          </div>
        </div>
      </div>

      <form @submit.prevent="handleSubmit" class="space-y-5">
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label for="firstName" class="block text-sm font-medium text-text-secondary">
              First name
            </label>
            <div class="mt-1">
              <input
                id="firstName"
                v-model="form.firstName"
                type="text"
                autocomplete="given-name"
                required
                class="input"
                placeholder="First name"
              />
            </div>
          </div>

          <div>
            <label for="lastName" class="block text-sm font-medium text-text-secondary">
              Last name
            </label>
            <div class="mt-1">
              <input
                id="lastName"
                v-model="form.lastName"
                type="text"
                autocomplete="family-name"
                required
                class="input"
                placeholder="Last name"
              />
            </div>
          </div>
        </div>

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
              placeholder="Enter your email"
            />
          </div>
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
              autocomplete="new-password"
              required
              class="input pr-10"
              :class="{ 'border-danger-500': passwordError }"
              placeholder="Create a strong password"
              @input="validatePassword"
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
          <!-- Password Requirements -->
          <div class="mt-2 text-xs space-y-1">
            <p :class="requirements.length ? 'text-success-600' : 'text-text-tertiary'">
              ✓ At least 8 characters
            </p>
            <p :class="requirements.uppercase ? 'text-success-600' : 'text-text-tertiary'">
              ✓ One uppercase letter
            </p>
            <p :class="requirements.lowercase ? 'text-success-600' : 'text-text-tertiary'">
              ✓ One lowercase letter
            </p>
            <p :class="requirements.number ? 'text-success-600' : 'text-text-tertiary'">
              ✓ One number
            </p>
            <p :class="requirements.special ? 'text-success-600' : 'text-text-tertiary'">
              ✓ One special character
            </p>
          </div>
          <p v-if="passwordError" class="mt-1 text-sm text-danger-600">{{ passwordError }}</p>
        </div>

        <div>
          <label for="confirmPassword" class="block text-sm font-medium text-text-secondary">
            Confirm Password
          </label>
          <div class="mt-1 relative">
            <input
              id="confirmPassword"
              v-model="form.confirmPassword"
              :type="showConfirmPassword ? 'text' : 'password'"
              autocomplete="new-password"
              required
              class="input pr-10"
              :class="{ 'border-danger-500': confirmPasswordError }"
              placeholder="Confirm your password"
              @input="validateConfirmPassword"
            />
            <button
              type="button"
              class="absolute inset-y-0 right-0 pr-3 flex items-center"
              @click="showConfirmPassword = !showConfirmPassword"
            >
              <EyeIcon
                v-if="!showConfirmPassword"
                class="h-5 w-5 text-text-tertiary hover:text-text-secondary"
              />
              <EyeSlashIcon
                v-else
                class="h-5 w-5 text-text-tertiary hover:text-text-secondary"
              />
            </button>
          </div>
          <p v-if="confirmPasswordError" class="mt-1 text-sm text-danger-600">{{ confirmPasswordError }}</p>
        </div>

        <div>
          <label class="flex items-center">
            <input
              v-model="form.terms"
              type="checkbox"
              required
              class="h-4 w-4 text-primary-600 focus:ring-primary-500 border-border rounded"
            />
            <span class="ml-2 block text-sm text-text-secondary">
              I agree to the
              <a href="#" class="text-primary-600 hover:text-primary-500">Terms of Service</a>
              and
              <a href="#" class="text-primary-600 hover:text-primary-500">Privacy Policy</a>
            </span>
          </label>
        </div>

        <div v-if="error" class="rounded-md bg-error-50 dark:bg-error-900/20 p-3">
          <p class="text-sm text-error-700 dark:text-error-300">{{ error }}</p>
        </div>

        <div>
          <button
            type="submit"
            :disabled="loading || !isFormValid"
            class="btn btn-primary w-full"
            :class="{ 'opacity-50 cursor-not-allowed': loading || !isFormValid }"
          >
            <span v-if="loading">Creating account...</span>
            <span v-else>Create Account</span>
          </button>
        </div>

        <div class="text-center">
          <p class="text-sm text-text-secondary">
            Already have an account?
            <router-link
              to="/login"
              class="font-medium text-primary-600 hover:text-primary-500"
            >
              Sign in
            </router-link>
          </p>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { EyeIcon, EyeSlashIcon } from '@heroicons/vue/24/outline'

const router = useRouter()

interface OAuthProvider {
  id: string
  name: string
  provider_type: string
  icon_url: string
  button_text?: string
  enabled: boolean
}

const form = reactive({
  email: '',
  password: '',
  confirmPassword: '',
  firstName: '',
  lastName: '',
  terms: false
})

const requirements = reactive({
  length: false,
  uppercase: false,
  lowercase: false,
  number: false,
  special: false
})

const loading = ref(false)
const error = ref('')
const passwordError = ref('')
const confirmPasswordError = ref('')
const registrationSuccess = ref(false)
const oauthProviders = ref<OAuthProvider[]>([])
const oauthLoading = ref(false)
const showPassword = ref(false)
const showConfirmPassword = ref(false)

const isFormValid = computed(() => {
  return requirements.length &&
         requirements.uppercase &&
         requirements.lowercase &&
         requirements.number &&
         requirements.special &&
         form.password === form.confirmPassword &&
         form.terms &&
         form.email &&
         form.firstName &&
         form.lastName
})

const validatePassword = () => {
  const password = form.password
  requirements.length = password.length >= 8
  requirements.uppercase = /[A-Z]/.test(password)
  requirements.lowercase = /[a-z]/.test(password)
  requirements.number = /[0-9]/.test(password)
  requirements.special = /[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]/.test(password)

  if (password && !isFormValid.value && form.confirmPassword) {
    passwordError.value = 'Password does not meet requirements'
  } else {
    passwordError.value = ''
  }

  validateConfirmPassword()
}

const validateConfirmPassword = () => {
  if (form.confirmPassword && form.password !== form.confirmPassword) {
    confirmPasswordError.value = 'Passwords do not match'
  } else {
    confirmPasswordError.value = ''
  }
}

const handleSubmit = async () => {
  if (!isFormValid.value) {
    error.value = 'Please fix the errors before submitting'
    return
  }

  loading.value = true
  error.value = ''

  try {
    const response = await fetch('/api/v1/auth/register', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        email: form.email,
        password: form.password,
        first_name: form.firstName,
        last_name: form.lastName
      })
    })

    const data = await response.json()

    if (response.ok) {
      registrationSuccess.value = true
    } else {
      error.value = data.message || 'Registration failed. Please try again.'
    }
  } catch (err) {
    console.error('Registration error:', err)
    error.value = 'Registration failed. Please try again.'
  } finally {
    loading.value = false
  }
}

const fetchOAuthProviders = async () => {
  try {
    const response = await fetch('/api/v1/oauth/providers')
    if (response.ok) {
      const data = await response.json()
      oauthProviders.value = data.providers?.filter((p: OAuthProvider) => p.enabled) || []
    }
  } catch (err) {
    console.error('Failed to fetch OAuth providers:', err)
  }
}

// Get provider button classes based on official brand guidelines
const getProviderButtonClass = (provider: OAuthProvider) => {
  if (oauthLoading.value) {
    return 'opacity-50 cursor-not-allowed border-gray-300 bg-gray-100 text-gray-400'
  }

  switch (provider.provider_type) {
    case 'google':
      // Google Identity Platform brand guidelines - white button with subtle border
      return 'border-gray-300 dark:border-gray-500 text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:ring-2 focus:ring-info-500 focus:ring-offset-2'

    case 'github':
      // GitHub brand guidelines - dark button for light mode, lighter for dark mode
      return 'border-gray-800 dark:border-gray-500 text-white dark:text-gray-100 bg-gray-900 dark:bg-gray-700 hover:bg-gray-800 dark:hover:bg-gray-600 focus:ring-2 focus:ring-gray-500 focus:ring-offset-2'

    case 'gitlab':
      // GitLab brand guidelines - warning/red accent
      return 'border-warning-600 dark:border-warning-500 text-white bg-warning-600 dark:bg-warning-700 hover:bg-warning-700 dark:hover:bg-warning-800 focus:ring-2 focus:ring-warning-500 focus:ring-offset-2'

    case 'discord':
      // Discord brand guidelines - secondary color
      return 'border-secondary-600 dark:border-secondary-500 text-white bg-secondary-600 dark:bg-secondary-700 hover:bg-secondary-700 dark:hover:bg-secondary-800 focus:ring-2 focus:ring-secondary-500 focus:ring-offset-2'

    case 'apple':
      // Apple brand guidelines - black button for light mode, white for dark mode
      return 'border-gray-900 dark:border-gray-300 text-white dark:text-gray-900 bg-gray-900 dark:bg-white hover:bg-gray-800 dark:hover:bg-gray-100 focus:ring-2 focus:ring-gray-500 focus:ring-offset-2'

    case 'authentik':
      // Authentik brand - warning accent
      return 'border-warning-400 dark:border-warning-500 text-white bg-warning-500 dark:bg-warning-600 hover:bg-warning-600 dark:hover:bg-warning-700 focus:ring-2 focus:ring-warning-500 focus:ring-offset-2'

    default:
      // Custom providers use neutral styling
      return 'border-gray-300 dark:border-gray-500 text-gray-700 dark:text-gray-200 bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2'
  }
}

const handleOAuthSignup = (provider: OAuthProvider) => {
  oauthLoading.value = true
  // Add mode=signup to force OAuth provider to show login prompt
  window.location.href = `/api/v1/oauth/start/${provider.id}?mode=signup`
}

onMounted(() => {
  fetchOAuthProviders()
})
</script>
