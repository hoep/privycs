<template>
  <div class="w-full max-w-md">
    <div class="text-center mb-8">
      <h2 class="text-2xl font-bold text-text">Reset your password</h2>
      <p class="mt-2 text-sm text-text-secondary">
        Choose a new password for your account.
      </p>
    </div>

    <form v-if="!done" @submit.prevent="handleSubmit" class="space-y-6">
      <div>
        <label for="new-password" class="block text-sm font-medium text-text-secondary">
          New password
        </label>
        <div class="mt-1">
          <input
            id="new-password"
            v-model="newPassword"
            type="password"
            autocomplete="new-password"
            required
            class="input"
            placeholder="Enter a new password"
          />
        </div>
      </div>

      <div>
        <label for="confirm-password" class="block text-sm font-medium text-text-secondary">
          Confirm password
        </label>
        <div class="mt-1">
          <input
            id="confirm-password"
            v-model="confirmPassword"
            type="password"
            autocomplete="new-password"
            required
            class="input"
            placeholder="Re-enter the new password"
          />
        </div>
      </div>

      <div v-if="errorMsg" class="rounded-md p-3" style="background:rgba(238,66,61,.08);border:1px solid rgba(238,66,61,.3)">
        <div class="text-sm" style="color:var(--danger-fg)">{{ errorMsg }}</div>
      </div>

      <div>
        <button
          type="submit"
          :disabled="isLoading || !token"
          class="btn btn-primary w-full"
          :class="{ 'opacity-50 cursor-not-allowed': isLoading || !token }"
        >
          {{ isLoading ? 'Resetting...' : 'Reset Password' }}
        </button>
      </div>

      <div v-if="!token" class="text-center text-sm" style="color:var(--danger-fg)">
        This reset link is missing its token. Request a new link.
      </div>

      <div class="text-center">
        <router-link to="/login" class="text-sm text-primary-600 hover:text-[var(--teal)] font-medium">
          ← Back to login
        </router-link>
      </div>
    </form>

    <!-- Success -->
    <div v-else class="text-center space-y-6">
      <div class="rounded-md bg-primary-50 dark:bg-primary-900/20 p-4">
        <div class="text-sm text-primary-800 dark:text-primary-200">
          Your password has been reset. You can now sign in with your new password.
        </div>
      </div>
      <router-link to="/login" class="btn btn-primary w-full">Go to login</router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import { apiRequest } from '@/config/api'

const route = useRoute()
const token = computed(() => String(route.query.token || ''))

const newPassword = ref('')
const confirmPassword = ref('')
const isLoading = ref(false)
const errorMsg = ref('')
const done = ref(false)

const handleSubmit = async () => {
  errorMsg.value = ''
  if (newPassword.value !== confirmPassword.value) {
    errorMsg.value = tr('Passwords do not match.')
    return
  }
  if (!token.value) {
    errorMsg.value = tr('This reset link is missing its token.')
    return
  }

  isLoading.value = true
  try {
    await apiRequest('/api/v1/auth/reset-password', {
      method: 'POST',
      data: { token: token.value, new_password: newPassword.value },
    })
    done.value = true
  } catch (error: any) {
    // Surface the backend message (invalid/expired token, weak password).
    errorMsg.value = error?.message || tr('Could not reset your password. The link may have expired.')
    console.error('Reset password error:', error)
  } finally {
    isLoading.value = false
  }
}
</script>
