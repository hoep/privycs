<template>
  <div>
    <!-- Stat Cards -->
    <div class="dx-kpis">
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total API Keys</span>
          <span class="mk"><KeyIcon /></span>
        </div>
        <div class="v">{{ apiKeys.length }}</div>
        <div class="d">All API keys across all users</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Active Keys</span>
          <span class="mk"><CheckCircleIcon /></span>
        </div>
        <div class="v">{{ activeCount }}</div>
        <div class="d">Non-revoked, non-expired keys</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Total Requests</span>
          <span class="mk"><CommandLineIcon /></span>
        </div>
        <div class="v">{{ totalRequests.toLocaleString() }}</div>
        <div class="d">Aggregated API key usage</div>
      </div>
      <div class="dx-kpi">
        <div class="top">
          <span class="l">Users With Keys</span>
          <span class="mk"><UsersIcon /></span>
        </div>
        <div class="v">{{ uniqueUsers }}</div>
        <div class="d">Distinct users with active keys</div>
      </div>
    </div>

    <!-- Header + Create Button + Keys List -->
    <div class="panel" style="margin:0;padding:0;background:transparent;border:0">
      <div class="section-head" style="border:1px solid var(--line);border-radius:18px 18px 0 0;background:var(--card);padding:20px 22px;border-bottom:0">
        <div class="sl">
          <span class="sgi"><KeyIcon /></span>
          <div>
            <h3>API Keys</h3>
            <div class="sd">Manage API keys for programmatic access and desktop client config sync</div>
          </div>
        </div>
        <button @click="showCreateModal = true" class="btn btn-primary btn-sm">
          <PlusIcon />
          Create Key
        </button>
      </div>

      <div class="akwrap">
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
        <template v-else>
          <div v-for="key in apiKeys" :key="key.id" class="akcard" :class="{ rev: key.revoked_at }">
            <span class="aki"><KeyIcon /></span>
            <div class="akm">
              <div class="akn">
                <b>{{ key.name }}</b>
                <span class="kp">{{ key.key_prefix }}...</span>
                <span v-for="scope in (key.scopes || [])" :key="scope"
                  class="scope"
                  :class="scope === 'admin' ? 'write' : scope">{{ scope }}</span>
                <span v-if="key.revoked_at" class="scope revoked">revoked</span>
              </div>
              <div class="akmeta">
                <span class="u">
                  <UserIcon />
                  {{ key.user_email || key.user_id }}
                </span>
                <span>{{ key.request_count || 0 }} requests</span>
                <span v-if="key.last_used_at">Last used: {{ formatRelative(key.last_used_at) }}</span>
                <span v-if="key.expires_at">Expires: {{ formatRelative(key.expires_at) }}</span>
                <span>Created: {{ formatRelative(key.created_at) }}</span>
              </div>
            </div>
            <button v-if="!key.revoked_at" @click="revokeKey(key)" class="akdel" title="Revoke key">
              <TrashIcon />
            </button>
          </div>
        </template>
      </div>
    </div>

    <!-- Newly Created Key Banner -->
    <div v-if="newlyCreatedKey" class="akbanner">
      <div class="akbanner-head">
        <CheckCircleIcon class="h-5 w-5" style="color:var(--teal)" />
        <span>API Key Created</span>
      </div>
      <p class="akbanner-note">Copy this key now. It will not be shown again.</p>
      <div class="akbanner-row">
        <code class="akbanner-code select-all">{{ newlyCreatedKey }}</code>
        <button @click="copyKey" class="btn btn-primary btn-sm">Copy</button>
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
              <DialogPanel class="w-full max-w-md transform rounded-2xl bg-surface border border-border shadow-2xl transition-all" style="overflow:visible">
                <div class="px-6 py-4 border-b border-border">
                  <div class="flex items-start justify-between">
                    <div>
                      <div style="font-family:var(--mono);font-size:10px;letter-spacing:.16em;text-transform:uppercase;color:var(--teal);margin-bottom:6px">[ API KEY ]</div>
                      <DialogTitle class="text-lg font-semibold text-text">Create API Key</DialogTitle>
                      <p class="mt-1 text-sm" style="color:var(--fg-3)">Generate a key for programmatic access and desktop client config sync</p>
                    </div>
                    <button type="button" class="rounded-[8px] focus:outline-none focus:ring-2 focus:ring-[var(--teal)]" style="color:var(--fg-3)" @mouseover="$event.currentTarget.style.color='var(--fg)'" @mouseout="$event.currentTarget.style.color='var(--fg-3)'" @click="showCreateModal = false">
                      <XMarkIcon class="h-6 w-6" />
                    </button>
                  </div>
                </div>

                <div class="px-6 py-6">
                  <!-- User Selection -->
                  <div class="lf">
                    <label>User</label>
                    <Listbox v-model="form.userId">
                      <div class="relative">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center" style="padding-right:36px">
                          <span class="block truncate">{{ selectedUserLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                          </span>
                        </ListboxButton>
                        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                          <ListboxOptions class="absolute z-[9999] mt-1 max-h-60 w-full overflow-auto dx-menu">
                            <ListboxOption v-for="u in allUsers" :key="u.id" :value="u.id" as="template" v-slot="{ active, selected }">
                              <li :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="block truncate">{{ u.email }}</span>
                                <CheckIcon v-if="selected" class="ml-auto" />
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>

                  <!-- Key Name -->
                  <div class="lf">
                    <label>Key Name</label>
                    <input v-model="form.name" type="text" placeholder="e.g. Desktop App" maxlength="255" class="linp" />
                  </div>

                  <!-- Scopes -->
                  <div class="lf">
                    <AppCheckboxGroup
                      v-model="form.scopes"
                      label="Scopes"
                      layout="inline"
                      :options="['read', 'write', 'admin']"
                    />
                  </div>

                  <!-- Expiry -->
                  <div class="lf" style="margin-bottom:0">
                    <label>Expiration</label>
                    <Listbox v-model="form.expiryDays">
                      <div class="relative">
                        <ListboxButton class="linp relative cursor-pointer text-left flex items-center" style="padding-right:36px">
                          <span class="block truncate">{{ expiryLabel }}</span>
                          <span class="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-3">
                            <ChevronUpDownIcon class="h-5 w-5 text-text-tertiary" />
                          </span>
                        </ListboxButton>
                        <transition leave-active-class="transition duration-100 ease-in" leave-from-class="opacity-100" leave-to-class="opacity-0">
                          <ListboxOptions class="absolute z-[9999] mt-1 max-h-60 w-full overflow-auto dx-menu">
                            <ListboxOption v-for="opt in expiryOptions" :key="opt.value" :value="opt.value" as="template" v-slot="{ active, selected }">
                              <li :class="[{ active }, selected ? 'font-semibold' : '']">
                                <span class="block truncate">{{ opt.label }}</span>
                                <CheckIcon v-if="selected" class="ml-auto" />
                              </li>
                            </ListboxOption>
                          </ListboxOptions>
                        </transition>
                      </div>
                    </Listbox>
                  </div>
                </div>

                <div class="px-6 py-4 border-t border-border flex justify-end items-center gap-3">
                  <button @click="showCreateModal = false" class="btn btn-sm btn-ghost">
                    Cancel
                  </button>
                  <button @click="createKey" :disabled="!form.userId || !form.name || creating" class="btn btn-sm btn-primary">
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
import AppCheckboxGroup from '@/components/ui/AppCheckboxGroup.vue'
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
  XMarkIcon,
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

<style scoped>
/* ===== KPI stat cards (mockup .dx-kpis / .dx-kpi) ===== */
.dx-kpis{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:22px}
@media(max-width:1100px){.dx-kpis{grid-template-columns:1fr 1fr}}
@media(max-width:680px){.dx-kpis{grid-template-columns:1fr}}
.dx-kpi :deep(.mk) svg,.dx-kpi .mk svg{width:18px;height:18px}

/* ===== api keys (mockup .akcard*) ===== */
.akwrap{border:1px solid var(--line);border-top:0;border-radius:0 0 18px 18px;background:var(--card);padding:18px 20px}
.akcard{display:flex;align-items:center;gap:16px;border:1px solid var(--line);border-radius:14px;background:var(--card);padding:18px 20px;margin-bottom:12px;transition:.25s}
:global(body.light) .akcard{background:#fff}
.akcard:last-child{margin-bottom:0}
.akcard:hover{border-color:var(--line-teal)}
.akcard .aki{width:40px;height:40px;border-radius:11px;background:rgba(0,205,171,.1);color:var(--teal);display:flex;align-items:center;justify-content:center;flex:none}
.akcard .aki svg{width:19px;height:19px}
.akcard .akm{flex:1;min-width:0}
.akcard .akn{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
.akcard .akn b{font-size:14.5px;font-weight:600;color:var(--fg)}
.akcard .akn .kp{font-family:var(--mono);font-size:11.5px;color:var(--fg-4);background:var(--surface-2);border:1px solid var(--line);border-radius:6px;padding:2px 8px}
:global(body.light) .akcard .akn .kp{background:#f4f8f7}
.scope{font-family:var(--mono);font-size:10px;font-weight:600;padding:2px 8px;border-radius:6px;border:1px solid;text-transform:uppercase}
.scope.tv{color:var(--teal);background:rgba(0,205,171,.1);border-color:var(--line-teal)}
.scope.read{color:#7fd0ff;background:rgba(59,130,246,.12);border-color:rgba(59,130,246,.3)}
.scope.write{color:var(--warn-fg);background:rgba(245,158,11,.12);border-color:rgba(245,158,11,.3)}
.scope.revoked{color:var(--danger-fg);background:rgba(238,66,61,.12);border-color:rgba(238,66,61,.3)}
.akcard .akmeta{font-family:var(--mono);font-size:11px;color:var(--fg-4);margin-top:6px;display:flex;gap:16px;flex-wrap:wrap}
.akcard .akmeta .u{color:var(--fg-3);display:inline-flex;align-items:center;gap:5px}
.akcard .akmeta .u svg{width:12px;height:12px}
.akcard .akdel{width:34px;height:34px;border-radius:9px;border:1px solid var(--line);background:transparent;color:var(--fg-4);cursor:pointer;display:flex;align-items:center;justify-content:center;flex:none;transition:.15s}
.akcard .akdel:hover{border-color:rgba(238,66,61,.4);color:var(--danger-fg);background:rgba(238,66,61,.08)}
.akcard .akdel svg{width:16px;height:16px}
.akcard.rev{opacity:.62}

/* ===== section header (mockup .section-head / .sgi) ===== */
.section-head{display:flex;align-items:center;justify-content:space-between;gap:16px;padding:18px 0;flex-wrap:wrap}
.section-head .sl{display:flex;align-items:center;gap:13px}
.section-head .sgi{width:40px;height:40px;border-radius:11px;background:var(--teal);color:#04231d;display:flex;align-items:center;justify-content:center;flex:none}
.section-head .sgi svg{width:20px;height:20px}
.section-head h3{font-size:17px;font-weight:700;margin:0}
.section-head .sd{font-size:12.5px;color:var(--fg-3);margin-top:3px}

/* ===== newly-created-key reveal banner ===== */
.akbanner{margin-top:16px;border:1px solid var(--line-teal);border-radius:14px;background:rgba(0,205,171,.06);padding:18px 20px}
.akbanner-head{display:flex;align-items:center;gap:8px;font-size:13.5px;font-weight:600;color:var(--fg);margin-bottom:8px}
.akbanner-note{font-size:11.5px;color:var(--fg-3);margin-bottom:12px}
.akbanner-row{display:flex;align-items:center;gap:10px}
.akbanner-code{flex:1;min-width:0;font-family:var(--mono);font-size:13px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line);border-radius:10px;padding:11px 13px;word-break:break-all}
:global(body.light) .akbanner-code{background:#fff}

/* ===== form fields (modal — mockup .lf / .linp), copied from UsersView ===== */
.lf{margin-bottom:18px}
.lf>label{display:block;font-size:12.5px;font-weight:500;color:var(--fg-2);margin-bottom:7px}
.linp{width:100%;font-family:var(--sans);font-size:14px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:10px;padding:11px 13px;transition:border-color .2s,box-shadow .2s;outline:none}
:global(body.light) .linp{background:#fff}
.linp::placeholder{color:var(--fg-4)}
.linp:focus{border-color:var(--teal);box-shadow:0 0 0 3px rgba(0,205,171,.16)}

/* ===== dropdown menu (Listbox options), copied from UsersView .dx-menu ===== */
.dx-menu{min-width:220px;background:var(--card);border:1px solid var(--line-2);border-radius:12px;box-shadow:0 22px 50px -18px rgba(0,0,0,.6);overflow:hidden;padding:7px}
:global(body.light) .dx-menu{background:#fff}
.dx-menu :deep(li){display:flex;align-items:center;gap:11px;width:100%;font-size:13.5px;color:var(--fg-2);padding:11px 13px;border-radius:9px;background:transparent;border:0;cursor:pointer;text-align:left;transition:.15s}
.dx-menu :deep(li.active){background:rgba(0,205,171,.1);color:var(--teal)}
.dx-menu :deep(svg){width:16px;height:16px;flex:none}
</style>
