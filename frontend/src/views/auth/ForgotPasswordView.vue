<template>
  <div class="w-full max-w-md">
    <div class="text-center mb-8">
      <h2 class="text-2xl font-bold text-text">Forgot your password?</h2>
      <p class="mt-2 text-sm text-text-secondary">
        No worries! Enter your email and we'll send you a reset link.
      </p>
    </div>

    <form @submit.prevent="handleSubmit" class="space-y-6">
      <div>
        <label for="email" class="block text-sm font-medium text-text-secondary">
          Email address
        </label>
        <div class="mt-1">
          <input
            id="email"
            v-model="email"
            type="email"
            autocomplete="email"
            required
            class="input"
            placeholder="Enter your email address"
          />
        </div>
      </div>

      <div>
        <button
          type="submit"
          :disabled="isLoading"
          class="btn btn-primary w-full"
          :class="{ 'opacity-50 cursor-not-allowed': isLoading }"
        >
          {{ isLoading ? 'Sending...' : 'Send Reset Link' }}
        </button>
      </div>

      <div class="text-center">
        <router-link
          to="/login"
          class="text-sm text-primary-600 hover:text-[var(--teal)] font-medium"
        >
          ← Back to login
        </router-link>
      </div>
    </form>

    <!-- Success message -->
    <div v-if="emailSent" class="mt-6 rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
      <div class="text-sm text-primary-800 dark:text-primary-200">
        If an account exists for <strong>{{ email }}</strong>, a password reset link
        is on its way. Please check your inbox and follow the instructions.
      </div>
    </div>

    <!-- Error message -->
    <div v-if="errorMsg" class="mt-6 rounded-md p-4" style="background:rgba(238,66,61,.08);border:1px solid rgba(238,66,61,.3)">
      <div class="text-sm" style="color:var(--danger-fg)">{{ errorMsg }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref } from 'vue'
import { apiRequest } from '@/config/api'

const email = ref('')
const isLoading = ref(false)
const emailSent = ref(false)
const errorMsg = ref('')

const handleSubmit = async () => {
  isLoading.value = true
  errorMsg.value = ''

  try {
    // The backend always returns a generic success (it never reveals whether the
    // account exists); it stores a reset token and emails a reset link.
    await apiRequest('/api/v1/auth/forgot-password', {
      method: 'POST',
      data: { email: email.value },
    })
    emailSent.value = true
  } catch (error) {
    // Only a transport/server error reaches here.
    errorMsg.value = tr('Could not send the reset link right now. Please try again later.')
    console.error('Forgot password error:', error)
  } finally {
    isLoading.value = false
  }
}
</script>
