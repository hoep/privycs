<template>
  <div class="flex items-start justify-center p-6" style="min-height: calc(100vh - 80px)">
    <div class="max-w-2xl w-full bg-surface border border-border rounded-2xl p-8">
      <div class="text-center mb-8">
        <div class="w-16 h-16 mx-auto mb-4 rounded-full bg-primary-100 dark:bg-primary-900/30 flex items-center justify-center">
          <CommandLineIcon class="w-8 h-8 text-primary-600" />
        </div>
        <h1 class="text-2xl font-bold text-text mb-2">API Access</h1>
        <p class="text-text-secondary">
          Your account has API-only access. Create a long-lived API key below and use it
          for API requests. The web dashboard is not available for this role.
        </p>
      </div>

      <!-- Newly created key: shown exactly once -->
      <div v-if="newKey" class="border border-primary-300 rounded-lg p-4 mb-6"
        style="background: rgba(0,205,171,0.06)">
        <div class="flex items-center gap-2 text-sm font-semibold text-text mb-1">
          <CheckCircleIcon class="w-5 h-5 text-primary-600" />
          API Key Created
        </div>
        <p class="text-xs text-text-secondary mb-3">Copy this key now. It will not be shown again.</p>
        <div class="flex items-center gap-2">
          <input :value="newKey" readonly
            class="flex-1 font-mono text-xs bg-surface-secondary dark:bg-surface-tertiary/50 text-text border border-border rounded-lg px-3 py-2 select-all truncate" />
          <button @click="copyText(newKey)"
            class="px-3 py-2 text-xs font-medium text-primary-600 border border-primary-300 rounded-lg hover:bg-[rgba(0,205,171,0.08)] flex-shrink-0">
            {{ copied ? 'Copied' : 'Copy' }}
          </button>
        </div>
      </div>

      <!-- Key list -->
      <div class="bg-surface-secondary dark:bg-surface-tertiary/50 rounded-lg p-4 mb-6">
        <div class="flex items-center justify-between mb-3">
          <label class="text-xs font-medium text-text-tertiary">Your API Keys</label>
          <button @click="generate" :disabled="creating"
            class="px-3 py-1.5 text-xs font-medium text-primary-600 border border-primary-300 rounded-lg hover:bg-[rgba(0,205,171,0.08)] disabled:opacity-50">
            {{ creating ? 'Generating…' : 'Generate API Key' }}
          </button>
        </div>

        <div v-if="loading" class="flex items-center justify-center py-8">
          <div class="h-6 w-6 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
        </div>

        <div v-else-if="keys.length === 0" class="text-center py-8 text-sm text-text-secondary">
          No API keys yet. Click “Generate API Key” to create one.
        </div>

        <ul v-else class="space-y-2">
          <li v-for="k in keys" :key="k.id"
            class="flex items-center gap-3 bg-surface border border-border rounded-lg px-3 py-2"
            :class="{ 'opacity-60': k.revoked_at }">
            <KeyIcon class="w-4 h-4 text-primary-600 flex-shrink-0" />
            <div class="flex-1 min-w-0 text-left">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="text-sm font-medium text-text truncate">{{ k.name }}</span>
                <span class="font-mono text-[11px] text-text-tertiary bg-surface-secondary rounded px-1.5 py-0.5">{{ k.key_prefix }}…</span>
                <span v-if="k.revoked_at" class="text-[10px] font-semibold uppercase text-error-500">revoked</span>
              </div>
              <div class="font-mono text-[11px] text-text-tertiary mt-0.5 flex gap-3 flex-wrap">
                <span>{{ k.request_count || 0 }} requests</span>
                <span v-if="k.last_used_at">last used {{ formatRelative(k.last_used_at) }}</span>
                <span v-if="k.expires_at">expires {{ formatRelative(k.expires_at) }}</span>
              </div>
            </div>
            <button v-if="!k.revoked_at" @click="revoke(k)" title="Revoke key"
              class="p-1.5 text-text-tertiary hover:text-error-500 flex-shrink-0">
              <TrashIcon class="w-4 h-4" />
            </button>
          </li>
        </ul>
      </div>

      <!-- Usage example -->
      <div class="text-left bg-surface-secondary dark:bg-surface-tertiary/50 rounded-lg p-4 mb-6">
        <label class="text-xs font-medium text-text-tertiary block mb-2">Example Usage</label>
        <pre class="text-xs font-mono text-text-secondary overflow-x-auto">curl -H "Authorization: Bearer $API_KEY" \
  https://your-server/api/v1/agents/status</pre>
      </div>

      <div class="text-center">
        <button @click="logout"
          class="px-6 py-2.5 text-sm font-medium text-text-secondary border border-border rounded-lg hover:bg-surface-hover">
          Sign Out
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, onMounted } from 'vue'
import { CommandLineIcon, CheckCircleIcon, KeyIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useAuthStore } from '@/stores/auth'
import { useRouter } from 'vue-router'
import { useToast } from '@/composables/useToast'

const authStore = useAuthStore()
const router = useRouter()
const toast = useToast()

const keys = ref([])
const loading = ref(false)
const creating = ref(false)
const newKey = ref('')
const copied = ref(false)

async function fetchKeys() {
  loading.value = true
  try {
    const res = await apiRequest('/api/v1/auth/api-keys')
    keys.value = res?.keys || res || []
  } catch (e) {
    keys.value = []
    toast.error(tr('Failed to load API keys'))
  } finally {
    loading.value = false
  }
}

async function generate() {
  creating.value = true
  try {
    // No user_id: the backend scopes the key to the authenticated user (self-service).
    const res = await apiRequest('/api/v1/auth/api-keys', {
      method: 'POST',
      body: JSON.stringify({ name: `API key ${new Date().toISOString().slice(0, 10)}`, scopes: ['read'] }),
    })
    if (res?.key) {
      newKey.value = res.key
      await fetchKeys()
    } else {
      toast.error(tr('Key creation returned no value'))
    }
  } catch (e) {
    toast.error(tr('Failed to create API key'))
  } finally {
    creating.value = false
  }
}

async function revoke(k) {
  try {
    await apiRequest(`/api/v1/auth/api-keys/${k.id}`, { method: 'DELETE' })
    if (newKey.value) newKey.value = ''
    await fetchKeys()
    toast.success(tr('API key revoked'))
  } catch (e) {
    toast.error(tr('Failed to revoke API key'))
  }
}

function copyText(text) {
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(text)
  } else {
    const el = document.createElement('textarea')
    el.value = text
    el.style.position = 'fixed'
    el.style.left = '-9999px'
    document.body.appendChild(el)
    el.select()
    document.execCommand('copy')
    document.body.removeChild(el)
  }
  copied.value = true
  setTimeout(() => { copied.value = false }, 2000)
}

function formatRelative(dateStr) {
  if (!dateStr) return ''
  try {
    const d = new Date(dateStr)
    const secs = Math.floor((Date.now() - d.getTime()) / 1000)
    if (secs < 0) {
      const days = Math.ceil(Math.abs(secs) / 86400)
      return days <= 1 ? 'tomorrow' : days <= 30 ? tr('in {0}d', [days]) : showDate(d)
    }
    if (secs < 60) return tr('just now')
    const m = Math.floor(secs / 60)
    if (m < 60) return tr('{0}m ago', [m])
    const h = Math.floor(m / 60)
    if (h < 24) return tr('{0}h ago', [h])
    const days = Math.floor(h / 24)
    return days < 30 ? tr('{0}d ago', [days]) : showDate(d)
  } catch {
    return dateStr
  }
}

function logout() {
  authStore.logout()
  router.push('/login')
}

onMounted(fetchKeys)
</script>
