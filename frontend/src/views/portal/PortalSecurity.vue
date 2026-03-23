<template>
  <div class="min-h-screen bg-background">
    <PortalSidebar />
    <div class="lg:pl-64">
      <div class="max-w-4xl mx-auto px-6 py-8">
        <h1 class="text-2xl font-bold text-text mb-6">Security Settings</h1>

        <!-- Change Password -->
        <div class="bg-surface border border-border rounded-xl p-6 mb-6">
          <h2 class="text-lg font-semibold text-text mb-4">Change Password</h2>
          <div class="space-y-4 max-w-md">
            <div>
              <label class="text-sm font-medium text-text mb-1 block">Current Password</label>
              <input v-model="passwordForm.current" type="password"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-600 bg-background text-sm" />
            </div>
            <div>
              <label class="text-sm font-medium text-text mb-1 block">New Password</label>
              <input v-model="passwordForm.newPassword" type="password"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-600 bg-background text-sm" />
            </div>
            <div>
              <label class="text-sm font-medium text-text mb-1 block">Confirm New Password</label>
              <input v-model="passwordForm.confirm" type="password"
                class="block w-full rounded-lg border-0 py-2.5 px-3 text-text ring-1 ring-inset ring-border focus:ring-2 focus:ring-primary-600 bg-background text-sm" />
            </div>
            <div v-if="passwordError" class="text-sm text-error-600">{{ passwordError }}</div>
            <div v-if="passwordSuccess" class="text-sm text-success-600">{{ passwordSuccess }}</div>
            <button @click="changePassword" :disabled="changingPassword"
              class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg disabled:opacity-50">
              {{ changingPassword ? 'Changing...' : 'Change Password' }}
            </button>
          </div>
        </div>

        <!-- Active Sessions -->
        <div class="bg-surface border border-border rounded-xl p-6">
          <h2 class="text-lg font-semibold text-text mb-4">Active Sessions</h2>
          <div v-if="sessions.length === 0" class="text-sm text-text-tertiary">No active sessions</div>
          <div v-else class="space-y-3">
            <div v-for="session in sessions" :key="session.id"
              class="flex items-center justify-between py-3 border-b border-border last:border-0">
              <div>
                <p class="text-sm text-text">{{ session.ip_address }}</p>
                <p class="text-xs text-text-tertiary truncate max-w-md">{{ session.user_agent }}</p>
              </div>
              <button @click="revokeSession(session.id)"
                class="px-3 py-1.5 text-xs font-medium text-error-600 border border-error-200 rounded-lg hover:bg-error-50 dark:hover:bg-error-900/20">
                Revoke
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import PortalSidebar from '@/components/layout/PortalSidebar.vue'

const passwordForm = ref({ current: '', newPassword: '', confirm: '' })
const passwordError = ref('')
const passwordSuccess = ref('')
const changingPassword = ref(false)
const sessions = ref([])

async function changePassword() {
  passwordError.value = ''
  passwordSuccess.value = ''

  if (passwordForm.value.newPassword !== passwordForm.value.confirm) {
    passwordError.value = 'Passwords do not match'
    return
  }
  if (passwordForm.value.newPassword.length < 8) {
    passwordError.value = 'Password must be at least 8 characters'
    return
  }

  changingPassword.value = true
  try {
    await apiRequest('/api/v1/self/password', {
      method: 'PUT',
      data: {
        current_password: passwordForm.value.current,
        new_password: passwordForm.value.newPassword
      }
    })
    passwordSuccess.value = 'Password changed successfully'
    passwordForm.value = { current: '', newPassword: '', confirm: '' }
  } catch (e) {
    passwordError.value = e.message || 'Failed to change password'
  } finally { changingPassword.value = false }
}

async function loadSessions() {
  try {
    const data = await apiRequest('/api/v1/self/sessions')
    sessions.value = data.sessions || []
  } catch { sessions.value = [] }
}

async function revokeSession(id) {
  try {
    await apiRequest(`/api/v1/self/sessions/${id}`, { method: 'DELETE' })
    sessions.value = sessions.value.filter(s => s.id !== id)
  } catch (e) { console.error('Failed to revoke session:', e) }
}

onMounted(loadSessions)
</script>
