<template>
  <div class="flex items-center justify-center p-6" style="min-height: calc(100vh - 80px)">
    <div class="max-w-lg w-full bg-surface border border-border rounded-2xl p-8 text-center">
      <div class="w-16 h-16 mx-auto mb-4 rounded-full bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
        <CommandLineIcon class="w-8 h-8 text-primary-600" />
      </div>
      <h1 class="text-2xl font-bold text-text mb-2">API Access Only</h1>
      <p class="text-text-secondary mb-6">
        Your account has API-only access. Use the token below for API requests.
        The web dashboard is not available for this role.
      </p>

      <!-- Token display -->
      <div class="bg-surface-secondary dark:bg-surface-tertiary/50 rounded-lg p-4 mb-6">
        <label class="text-xs font-medium text-text-tertiary block mb-2 text-left">Bearer Token</label>
        <div class="flex items-center gap-2">
          <input :value="token" readonly
            class="flex-1 font-mono text-xs bg-transparent text-text border-0 focus:ring-0 p-0 truncate" />
          <button @click="copyToken"
            class="px-3 py-1.5 text-xs font-medium text-primary-600 border border-primary-300 rounded-lg hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] flex-shrink-0">
            {{ copied ? 'Copied' : 'Copy' }}
          </button>
        </div>
      </div>

      <div class="text-left bg-surface-secondary dark:bg-surface-tertiary/50 rounded-lg p-4 mb-6">
        <label class="text-xs font-medium text-text-tertiary block mb-2">Example Usage</label>
        <pre class="text-xs font-mono text-text-secondary overflow-x-auto">curl -H "Authorization: Bearer $TOKEN" \
  https://your-server/api/v1/agents/status</pre>
      </div>

      <button @click="logout"
        class="px-6 py-2.5 text-sm font-medium text-text-secondary border border-border rounded-lg hover:bg-surface-hover">
        Sign Out
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { CommandLineIcon } from '@heroicons/vue/24/outline'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()
const copied = ref(false)

const token = computed(() => authStore.token || localStorage.getItem('auth-token') || '')

function copyToken() {
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(token.value)
  } else {
    const textarea = document.createElement('textarea')
    textarea.value = token.value
    textarea.style.position = 'fixed'
    textarea.style.left = '-9999px'
    document.body.appendChild(textarea)
    textarea.select()
    document.execCommand('copy')
    document.body.removeChild(textarea)
  }
  copied.value = true
  setTimeout(() => { copied.value = false }, 2000)
}

function logout() {
  authStore.logout()
  router.push('/login')
}
</script>
