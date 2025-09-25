<template>
  <div class="w-full max-w-md">
    <!-- MFA Challenge Form -->
    <div v-if="authStore.requiresMFA" class="space-y-6">
      <MFAChallenge
        :available-methods="authStore.availableMFAMethods"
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
    <form v-else @submit.prevent="handleSubmit" class="space-y-6">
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

    <!-- Demo credentials -->
    <div class="mt-8 p-4 bg-surface-secondary rounded-md">
      <h4 class="text-sm font-medium text-text mb-2">Demo Credentials</h4>
      <div class="text-xs text-text-secondary space-y-1">
        <p><strong>Admin:</strong> admin@privycs.com / admin123</p>
        <p><strong>User:</strong> user@privycs.com / user123</p>
      </div>
      <button
        @click="fillDemo('admin')"
        class="mt-2 text-xs text-primary-600 hover:text-primary-500"
      >
        Fill admin credentials
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { EyeIcon, EyeSlashIcon, ExclamationTriangleIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import type { LoginCredentials } from '@/types/auth'
import MFAChallenge from '@/components/auth/MFAChallenge.vue'

// Store
const authStore = useAuthStore()

// Form state
const form = reactive<LoginCredentials>({
  email: '',
  password: '',
  rememberMe: false
})

const showPassword = ref(false)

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

// Fill demo credentials
const fillDemo = (type: 'admin' | 'user') => {
  if (type === 'admin') {
    form.email = 'admin@privycs.com'
    form.password = 'admin123'
  } else {
    form.email = 'user@privycs.com'
    form.password = 'user123'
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

// Reset to login form
const resetLogin = () => {
  authStore.requiresMFA = false
  authStore.intermediateToken = null
  authStore.availableMFAMethods = []
  authStore.error = null
}
</script>