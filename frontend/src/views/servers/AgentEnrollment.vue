<template>
  <div class="min-h-screen bg-surface-secondary">
    <!-- Header -->
    <div class="bg-surface border-b border-border">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center space-x-3">
          <div class="w-10 h-10 bg-primary-600 rounded-lg flex items-center justify-center">
            <KeyIcon class="w-6 h-6 text-white" />
          </div>
          <div>
            <h1 class="text-2xl font-semibold text-text">Agent Enrollment</h1>
            <p class="text-sm text-text-secondary">Manage enrollment tokens for zero-config agent setup</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Content -->
    <div class="max-w-7xl mx-auto px-6 py-8">
      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Active Tokens</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.active }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-primary-100 dark:bg-primary-900/30 rounded-lg">
                  <KeyIcon class="h-7 w-7 text-primary-600 dark:text-primary-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Ready for agent installation</p>
          </div>
          <div class="h-1 bg-primary-500"></div>
        </div>

        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Enrolled (30d)</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.used }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-success-100 dark:bg-success-900/30 rounded-lg">
                  <CheckCircleIcon class="h-7 w-7 text-success-600 dark:text-success-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Agents enrolled via tokens</p>
          </div>
          <div class="h-1 bg-success-500"></div>
        </div>

        <div class="card relative overflow-hidden rounded-xl shadow-sm hover:shadow-md transition-shadow">
          <div class="p-6 h-[130px] flex flex-col justify-between">
            <div class="flex items-start justify-between">
              <div class="flex-1 min-w-0">
                <p class="text-xs font-semibold text-text-secondary uppercase tracking-wider">Expired</p>
                <p class="mt-3 text-4xl font-bold text-text tabular-nums leading-tight">{{ stats.expired }}</p>
              </div>
              <div class="flex-shrink-0 ml-4">
                <div class="p-2.5 bg-warning-100 dark:bg-warning-900/30 rounded-lg">
                  <ClockIcon class="h-7 w-7 text-warning-600 dark:text-warning-400" />
                </div>
              </div>
            </div>
            <p class="text-xs text-text-secondary truncate">Tokens past expiry date</p>
          </div>
          <div class="h-1 bg-warning-500"></div>
        </div>
      </div>

      <!-- Token List -->
      <div class="card">
        <div class="p-6 border-b border-border">
          <div class="flex items-center justify-between">
            <div>
              <h3 class="text-lg font-semibold text-text">Enrollment Tokens</h3>
              <p class="mt-1 text-sm text-text-secondary">Manage agent enrollment tokens</p>
            </div>
            <button
              @click="showCreateModal = true"
              class="inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium rounded-lg transition-colors"
            >
              <PlusIcon class="h-5 w-5 mr-2" />
              Create Token
            </button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full">
            <thead>
              <tr class="border-b border-border">
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Label</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Location</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Expires</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Uses</th>
                <th class="px-6 py-3 text-left text-xs font-semibold text-text-secondary uppercase tracking-wider">Status</th>
                <th class="px-6 py-3 text-right text-xs font-semibold text-text-secondary uppercase tracking-wider">Actions</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-border">
              <tr v-if="loading" class="text-center">
                <td colspan="6" class="px-6 py-8 text-text-secondary">Loading tokens...</td>
              </tr>
              <tr v-else-if="tokens.length === 0" class="text-center">
                <td colspan="6" class="px-6 py-8 text-text-secondary">No enrollment tokens yet. Create one to get started.</td>
              </tr>
              <tr v-for="token in tokens" :key="token.id" class="hover:bg-surface-secondary transition-colors">
                <td class="px-6 py-4">
                  <div class="text-sm font-medium text-text">{{ token.label }}</div>
                  <div v-if="token.used_by_agent_id" class="text-xs text-text-tertiary mt-1">{{ token.used_by_agent_id }}</div>
                </td>
                <td class="px-6 py-4 text-sm text-text-secondary">{{ token.location || '--' }}</td>
                <td class="px-6 py-4 text-sm text-text-secondary">{{ formatExpiry(token.expires_at) }}</td>
                <td class="px-6 py-4 text-sm text-text-secondary">{{ token.use_count }}/{{ token.max_uses }}</td>
                <td class="px-6 py-4">
                  <span :class="getStatusClasses(token)" class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                    {{ getStatus(token) }}
                  </span>
                </td>
                <td class="px-6 py-4 text-right">
                  <div class="flex items-center justify-end space-x-2">
                    <button
                      v-if="getStatus(token) === 'Active'"
                      @click="showInstallCommand(token)"
                      class="px-3 py-1 text-xs font-medium text-primary-600 bg-primary-50 dark:bg-primary-900/20 rounded-md hover:bg-primary-100 dark:hover:bg-primary-900/30 transition-colors"
                    >
                      Copy Command
                    </button>
                    <button
                      v-if="getStatus(token) === 'Active'"
                      @click="revokeToken(token.id)"
                      class="px-3 py-1 text-xs font-medium text-error-600 bg-error-50 dark:bg-error-900/20 rounded-md hover:bg-error-100 dark:hover:bg-error-900/30 transition-colors"
                    >
                      Revoke
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- Modals -->
    <CreateTokenModal
      :open="showCreateModal"
      @close="showCreateModal = false"
      @created="onTokenCreated"
    />
    <InstallCommandModal
      :open="showInstallModal"
      :token="selectedToken"
      @close="showInstallModal = false"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { KeyIcon, CheckCircleIcon, ClockIcon, PlusIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import CreateTokenModal from '@/components/enrollment/CreateTokenModal.vue'
import InstallCommandModal from '@/components/enrollment/InstallCommandModal.vue'

const { addToast } = useToast()
const loading = ref(true)
const tokens = ref([])
const stats = reactive({ active: 0, used: 0, expired: 0 })
const showCreateModal = ref(false)
const showInstallModal = ref(false)
const selectedToken = ref(null)

const loadTokens = async () => {
  try {
    loading.value = true
    const response = await apiRequest('/api/v1/admin/enrollment-tokens')
    tokens.value = response.tokens || []
    if (response.stats) {
      stats.active = response.stats.active || 0
      stats.used = response.stats.used || 0
      stats.expired = response.stats.expired || 0
    }
  } catch (err) {
    console.error('Failed to load enrollment tokens:', err)
  } finally {
    loading.value = false
  }
}

const onTokenCreated = (token) => {
  showCreateModal.value = false
  selectedToken.value = token
  showInstallModal.value = true
  loadTokens()
}

const showInstallCommand = (token) => {
  selectedToken.value = token
  showInstallModal.value = true
}

const revokeToken = async (id) => {
  try {
    await apiRequest(`/api/v1/admin/enrollment-tokens/${id}`, { method: 'DELETE' })
    addToast('Token revoked successfully', 'success')
    loadTokens()
  } catch (err) {
    addToast(`Failed to revoke token: ${err.message}`, 'error')
  }
}

const getStatus = (token) => {
  if (token.is_revoked) return 'Revoked'
  if (new Date(token.expires_at) < new Date()) return 'Expired'
  if (token.use_count >= token.max_uses) return 'Used'
  return 'Active'
}

const getStatusClasses = (token) => {
  const status = getStatus(token)
  switch (status) {
    case 'Active': return 'bg-success-100 text-success-700 dark:bg-success-900/30 dark:text-success-400'
    case 'Used': return 'bg-primary-100 text-primary-700 dark:bg-primary-900/30 dark:text-primary-400'
    case 'Expired': return 'bg-warning-100 text-warning-700 dark:bg-warning-900/30 dark:text-warning-400'
    case 'Revoked': return 'bg-error-100 text-error-700 dark:bg-error-900/30 dark:text-error-400'
    default: return 'bg-surface-tertiary text-text-secondary'
  }
}

const formatExpiry = (dateStr) => {
  if (!dateStr) return 'Unknown'
  const date = new Date(dateStr)
  const now = new Date()
  const diff = date.getTime() - now.getTime()
  const hours = Math.floor(diff / (1000 * 60 * 60))
  const days = Math.floor(hours / 24)

  if (diff <= 0) return 'Expired'
  if (days > 0) return `${days}d ${hours % 24}h left`
  if (hours > 0) return `${hours}h left`
  const mins = Math.floor(diff / (1000 * 60))
  return `${mins}m left`
}

onMounted(loadTokens)
</script>
