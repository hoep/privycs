<template>
  <div>
    <!-- Stat Cards -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total API Keys</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ apiKeys.length }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                <KeyIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">All API keys across all users</p>
        </div>
        <div class="h-1 bg-primary-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Keys</p>
              <p class="mt-3 text-4xl font-bold text-success-600 dark:text-success-400 tabular-nums leading-tight">{{ activeCount }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Non-revoked, non-expired keys</p>
        </div>
        <div class="h-1 bg-success-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Total Requests</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ totalRequests.toLocaleString() }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-info-100 dark:bg-info-900/30 rounded-lg">
                <CommandLineIcon class="h-7 w-7 text-info-600 dark:text-info-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Aggregated API key usage</p>
        </div>
        <div class="h-1 bg-info-500"></div>
      </div>
      <div class="relative overflow-hidden card hover:shadow-md transition-shadow">
        <div class="p-6 h-[150px] flex flex-col justify-between">
          <div class="flex items-start justify-between">
            <div class="flex-1 min-w-0">
              <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Users With Keys</p>
              <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ uniqueUsers }}</p>
            </div>
            <div class="flex-shrink-0 ml-4">
              <div class="p-2.5 bg-secondary-100 dark:bg-secondary-900/30 rounded-lg">
                <UsersIcon class="h-7 w-7 text-secondary-600 dark:text-secondary-400" />
              </div>
            </div>
          </div>
          <p class="text-xs text-text-secondary truncate">Distinct users with active keys</p>
        </div>
        <div class="h-1 bg-secondary-500"></div>
      </div>
    </div>

    <!-- Header + Create Button -->
    <div class="card">
      <div class="px-6 py-5 border-b border-border">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
              <KeyIcon class="w-5 h-5 text-white" />
            </div>
            <div>
              <h2 class="text-lg font-semibold text-text">API Keys</h2>
              <p class="text-sm text-text-secondary">Manage API keys for programmatic access and desktop client config sync</p>
            </div>
          </div>
          <button @click="showCreateModal = true"
            class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors">
            <PlusIcon class="h-4 w-4 mr-2" />
            Create Key
          </button>
        </div>
      </div>

      <!-- Loading -->
      <div v-if="loading" class="flex items-center justify-center py-12">
        <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
      </div>

      <!-- Empty -->
      <div v-else-if="apiKeys.length === 0" class="text-center py-12 px-6">
        <KeyIcon class="mx-auto h-12 w-12 text-text-tertiary" />
        <h3 class="mt-4 text-sm font-medium text-text">No API keys</h3>
        <p class="mt-2 text-sm text-text-secondary">Create an API key for a user to enable desktop client config sync.</p>
      </div>

      <!-- Keys List -->
      <div v-else class="divide-y divide-border">
        <div v-for="key in apiKeys" :key="key.id"
          class="px-6 py-4 flex items-center justify-between hover:bg-surface-hover transition-colors">
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-3 flex-wrap">
              <span class="text-sm font-semibold text-text">{{ key.name }}</span>
              <code class="text-xs px-2 py-0.5 rounded-md bg-surface-secondary text-text-secondary font-mono">{{ key.key_prefix }}...</code>
              <span v-for="scope in (key.scopes || [])" :key="scope"
                :class="[
                  'text-[10px] px-1.5 py-0.5 rounded-full font-medium',
                  scope === 'admin' ? 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300' :
                  scope === 'write' ? 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-300' :
                  'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-300'
                ]">{{ scope }}</span>
              <span v-if="key.revoked_at" class="text-[10px] px-2 py-0.5 rounded-full bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-300">Revoked</span>
            </div>
            <div class="flex items-center gap-4 mt-1 text-xs text-text-tertiary flex-wrap">
              <span class="flex items-center gap-1">
                <UserIcon class="h-3 w-3" />
                {{ key.user_email || key.user_id }}
              </span>
              <span>{{ key.request_count || 0 }} requests</span>
              <span v-if="key.last_used_at">Last used: {{ formatRelative(key.last_used_at) }}</span>
              <span v-if="key.expires_at">Expires: {{ formatRelative(key.expires_at) }}</span>
              <span>Created: {{ formatRelative(key.created_at) }}</span>
            </div>
          </div>
          <button v-if="!key.revoked_at" @click="revokeKey(key)"
            class="p-2 rounded-lg text-error-500 hover:text-error-700 hover:bg-error-50 dark:hover:bg-error-900/20 transition-colors flex-shrink-0"
            title="Revoke key">
            <TrashIcon class="h-4 w-4" />
          </button>
        </div>
      </div>
    </div>

    <!-- Newly Created Key Banner -->
    <div v-if="newlyCreatedKey" class="card border-2 border-success-500 mt-6">
      <div class="px-6 py-5">
        <div class="flex items-center gap-2 mb-3">
          <CheckCircleIcon class="h-5 w-5 text-success-500" />
          <span class="text-sm font-semibold text-text">API Key Created</span>
        </div>
        <p class="text-xs text-text-secondary mb-3">Copy this key now. It will not be shown again.</p>
        <div class="flex items-center gap-2">
          <code class="flex-1 text-sm font-mono px-3 py-2 rounded-lg bg-surface-secondary text-text border border-border select-all break-all">{{ newlyCreatedKey }}</code>
          <button @click="copyKey" class="px-3 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors flex-shrink-0">
            Copy
          </button>
        </div>
      </div>
    </div>

    <!-- Create API Key Modal -->
    <TransitionRoot as="template" :show="showCreateModal">
      <Dialog class="relative z-50" @close="showCreateModal = false">
        <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0" enter-to="opacity-100" leave="ease-in duration-200" leave-from="opacity-100" leave-to="opacity-0">
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>
        <div class="fixed inset-0 z-50 overflow-y-auto">
          <div class="flex min-h-full items-center justify-center p-4">
            <TransitionChild as="template" enter="ease-out duration-300" enter-from="opacity-0 translate-y-4 sm:scale-95" enter-to="opacity-100 translate-y-0 sm:scale-100" leave="ease-in duration-200" leave-from="opacity-100 translate-y-0 sm:scale-100" leave-to="opacity-0 translate-y-4 sm:scale-95">
              <DialogPanel class="w-full max-w-md transform rounded-xl bg-surface p-6 shadow-xl transition-all">
                <DialogTitle class="text-lg font-semibold text-text mb-4">Create API Key</DialogTitle>

                <div class="space-y-4">
                  <!-- User Selection -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-1">User</label>
                    <Listbox v-model="form.userId">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500">
                          <span class="block truncate">{{ selectedUserLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                          </span>
                        </ListboxButton>
                        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                          <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-surface border border-border py-1 text-sm shadow-lg focus:outline-none">
                            <ListboxOption v-for="u in allUsers" :key="u.id" :value="u.id" as="template" v-slot="{ active, selected }">
                              <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-10']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ u.email }}</span>
                                <span v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3" :class="active ? 'text-white' : 'text-primary-600'">
                                  <CheckIcon class="h-5 w-5" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Key Name -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-1">Key Name</label>
                    <input v-model="form.name" type="text" placeholder="e.g. Desktop App" maxlength="255"
                      class="w-full rounded-lg bg-surface-secondary border border-border px-3 py-2.5 text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500" />
                  </div>

                  <!-- Scopes -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-2">Scopes</label>
                    <div class="flex gap-4">
                      <label v-for="scope in ['read', 'write', 'admin']" :key="scope" class="flex items-center gap-2 cursor-pointer">
                        <input type="checkbox" :value="scope" v-model="form.scopes"
                          class="rounded border-border text-primary-600 focus:ring-primary-500 h-4 w-4" />
                        <span class="text-sm text-text">{{ scope }}</span>
                      </label>
                    </div>
                  </div>

                  <!-- Expiry -->
                  <div>
                    <label class="block text-sm font-medium text-text-secondary mb-1">Expiration</label>
                    <Listbox v-model="form.expiryDays">
                      <div class="relative">
                        <ListboxButton class="relative w-full cursor-pointer rounded-lg bg-surface-secondary border border-border py-2.5 pl-3 pr-10 text-left text-sm text-text focus:outline-none focus:ring-2 focus:ring-primary-500">
                          <span class="block truncate">{{ expiryLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                          </span>
                        </ListboxButton>
                        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                          <ListboxOptions class="absolute z-10 mt-1 max-h-60 w-full overflow-auto rounded-lg bg-surface border border-border py-1 text-sm shadow-lg focus:outline-none">
                            <ListboxOption v-for="opt in expiryOptions" :key="opt.value" :value="opt.value" as="template" v-slot="{ active, selected }">
                              <li :class="[active ? 'bg-primary-600 text-white' : 'text-text', 'relative cursor-pointer select-none py-2 pl-3 pr-10']">
                                <span :class="[selected ? 'font-semibold' : 'font-normal', 'block truncate']">{{ opt.label }}</span>
                                <span v-if="selected" class="absolute inset-y-0 right-0 flex items-center pr-3" :class="active ? 'text-white' : 'text-primary-600'">
                                  <CheckIcon class="h-5 w-5" />
                                </span>
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>
                </div>

                <div class="flex justify-end gap-3 mt-6">
                  <button @click="showCreateModal = false"
                    class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-lg hover:bg-surface-hover transition-colors">
                    Cancel
                  </button>
                  <button @click="createKey" :disabled="!form.userId || !form.name || creating"
                    class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg transition-colors disabled:opacity-50">
                    {{ creating ? 'Creating...' : 'Create Key' }}
                  </button>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>

    <ConfirmationModal
      :is-open="revokeConfirmOpen"
      title="Revoke API key"
      :message="`Revoke &quot;${revokeTarget?.name || ''}&quot; (${revokeTarget?.key_prefix || ''}...)? This cannot be undone.`"
      confirm-text="Revoke"
      variant="danger"
      @confirm="executeRevokeKey"
      @cancel="revokeConfirmOpen = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle, Listbox, ListboxButton, ListboxOptions, ListboxOption } from '@headlessui/vue'
import {
  KeyIcon,
  PlusIcon,
  TrashIcon,
  UsersIcon,
  UserIcon,
  CheckCircleIcon,
  CheckIcon,
  ChevronUpDownIcon,
  CommandLineIcon,
} from '@heroicons/vue/24/outline'

const apiKeys = ref<any[]>([])
const allUsers = ref<any[]>([])
const loading = ref(false)
const showCreateModal = ref(false)
const newlyCreatedKey = ref('')
const creating = ref(false)

const form = ref({
  userId: '',
  name: '',
  scopes: ['read'] as string[],
  expiryDays: 0,
})

const activeCount = computed(() => apiKeys.value.filter(k => !k.revoked_at && (!k.expires_at || new Date(k.expires_at) > new Date())).length)
const totalRequests = computed(() => apiKeys.value.reduce((sum: number, k: any) => sum + (k.request_count || 0), 0))
const uniqueUsers = computed(() => new Set(apiKeys.value.filter(k => !k.revoked_at).map((k: any) => k.user_id)).size)

const expiryOptions = [
  { value: 0, label: 'Never expires' },
  { value: 30, label: '30 days' },
  { value: 90, label: '90 days' },
  { value: 180, label: '180 days' },
  { value: 365, label: '1 year' },
  { value: 730, label: '2 years' },
]

const expiryLabel = computed(() => {
  const opt = expiryOptions.find(o => o.value === form.value.expiryDays)
  return opt ? opt.label : 'Never expires'
})

const selectedUserLabel = computed(() => {
  if (!form.value.userId) return 'Select a user...'
  const u = allUsers.value.find((u: any) => u.id === form.value.userId)
  return u ? u.email : form.value.userId
})

function formatRelative(dateStr: string) {
  if (!dateStr) return ''
  try {
    const d = new Date(dateStr)
    const now = new Date()
    const seconds = Math.floor((now.getTime() - d.getTime()) / 1000)
    if (seconds < 0) {
      // Future date (expiry)
      const days = Math.ceil(Math.abs(seconds) / 86400)
      if (days <= 1) return 'tomorrow'
      if (days <= 30) return `in ${days}d`
      return d.toLocaleDateString()
    }
    if (seconds < 60) return 'just now'
    const minutes = Math.floor(seconds / 60)
    if (minutes < 60) return `${minutes}m ago`
    const hours = Math.floor(minutes / 60)
    if (hours < 24) return `${hours}h ago`
    const days = Math.floor(hours / 24)
    if (days < 30) return `${days}d ago`
    return d.toLocaleDateString()
  } catch {
    return dateStr
  }
}

async function fetchKeys() {
  loading.value = true
  try {
    const response = await apiRequest('/api/v1/auth/api-keys')
    apiKeys.value = response?.keys || response || []
  } catch (e) {
    console.error('Failed to fetch API keys:', e)
    apiKeys.value = []
  } finally {
    loading.value = false
  }
}

async function fetchUsers() {
  try {
    const response = await apiRequest('/api/v1/users?page_size=500')
    const userList = response?.users || []
    allUsers.value = userList.filter((u: any) => u.is_active).sort((a: any, b: any) => a.email.localeCompare(b.email))
  } catch (e) {
    console.error('Failed to fetch users:', e)
    allUsers.value = []
  }
}

async function createKey() {
  if (!form.value.userId || !form.value.name) return
  creating.value = true
  try {
    const payload: any = {
      name: form.value.name,
      scopes: form.value.scopes.length > 0 ? form.value.scopes : ['read'],
      user_id: form.value.userId,
    }
    if (form.value.expiryDays > 0) {
      payload.expires_in_days = form.value.expiryDays
    }
    const response = await apiRequest('/api/v1/auth/api-keys', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    if (response?.key) {
      newlyCreatedKey.value = response.key
      showCreateModal.value = false
      form.value = { userId: '', name: '', scopes: ['read'], expiryDays: 0 }
      await fetchKeys()
    }
  } catch (e: any) {
    console.error('Failed to create API key:', e)
  } finally {
    creating.value = false
  }
}

// v0.9.0.15 Headless-UI sweep: confirm via ConfirmationModal.
const revokeConfirmOpen = ref(false)
const revokeTarget = ref<any>(null)
function revokeKey(key: any) {
  revokeTarget.value = key
  revokeConfirmOpen.value = true
}
async function executeRevokeKey() {
  revokeConfirmOpen.value = false
  const k = revokeTarget.value
  if (!k) return
  try {
    await apiRequest(`/api/v1/auth/api-keys/${k.id}`, { method: 'DELETE' })
    await fetchKeys()
    newlyCreatedKey.value = ''
  } catch (e: any) {
    console.error('Failed to revoke API key:', e)
  } finally {
    revokeTarget.value = null
  }
}

function copyKey() {
  if (navigator.clipboard && newlyCreatedKey.value) {
    navigator.clipboard.writeText(newlyCreatedKey.value)
  } else {
    const el = document.createElement('textarea')
    el.value = newlyCreatedKey.value
    document.body.appendChild(el)
    el.select()
    document.execCommand('copy')
    document.body.removeChild(el)
  }
}

onMounted(() => {
  fetchKeys()
  fetchUsers()
})
</script>
