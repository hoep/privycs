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
        We've sent a password reset link to <strong>{{ email }}</strong>.
        Please check your inbox and follow the instructions.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const email = ref('')
const isLoading = ref(false)
const emailSent = ref(false)

const handleSubmit = async () => {
  isLoading.value = true

  try {
    // TODO: Implement forgot password logic
    await new Promise(resolve => setTimeout(resolve, 1000)) // Mock delay
    emailSent.value = true
  } catch (error) {
    console.error('Forgot password error:', error)
  } finally {
    isLoading.value = false
  }
}
</script>
