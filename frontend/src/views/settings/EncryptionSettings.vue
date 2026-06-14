<template>
  <div>
    <div class="mb-6">
      <h2 class="text-xl font-semibold text-text">Encryption & Master Key</h2>
      <p class="text-sm text-text-secondary mt-1">Manage the master encryption key used to protect private keys, preshared keys, and secrets in the database</p>
    </div>

    <!-- Current Status -->
    <div class="bg-surface border border-border rounded-xl p-6 mb-6">
      <h3 class="text-sm font-semibold text-text mb-4">Current Encryption Status</h3>

      <div v-if="loading" class="flex items-center justify-center py-8">
        <div class="animate-spin w-6 h-6 border-2 border-primary-600 border-t-transparent rounded-full" />
      </div>

      <div v-else class="space-y-4">
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Key Source</p>
            <p class="text-sm font-semibold text-text">{{ status.key_source || '-' }}</p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Key Length</p>
            <p class="text-sm font-semibold text-text">{{ status.key_length || 0 }} characters</p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Key (masked)</p>
            <p class="text-sm font-mono text-text truncate">{{ status.key_masked || '-' }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Encrypted Private Keys</p>
            <p class="text-2xl font-bold text-text">{{ status.encrypted_keys || 0 }}</p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Encrypted Preshared Keys</p>
            <p class="text-2xl font-bold text-text">{{ status.encrypted_psks || 0 }}</p>
          </div>
          <div class="bg-surface-secondary rounded-lg p-4">
            <p class="text-xs text-text-tertiary uppercase tracking-wider mb-1">Agent Keys</p>
            <p class="text-2xl font-bold text-text">{{ status.agent_keys || 0 }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Change Master Key -->
    <div class="bg-surface border border-border rounded-xl p-6 mb-6">
      <h3 class="text-sm font-semibold text-text mb-1">Change Master Key</h3>
      <p class="text-xs text-text-secondary mb-4">Changing the master key will re-encrypt all stored secrets. The new key is saved to /etc/privycs/secrets.env and takes effect immediately.</p>

      <div class="space-y-4 max-w-xl">
        <div>
          <label class="text-sm font-medium text-text mb-1.5 block">New Master Key</label>
          <div class="flex gap-2">
            <input v-model="newKey" type="text"
              class="flex-1 rounded-lg border-0 py-2.5 px-3 text-sm font-mono text-text ring-1 ring-inset ring-border bg-background focus:ring-2 focus:ring-primary-600"
              placeholder="Enter or generate a new master key..." />
            <button @click="generateKey" :disabled="generating"
              class="px-4 py-2.5 text-sm font-medium text-primary-600 border border-primary-300 dark:border-primary-700 rounded-lg hover:bg-[rgba(0,205,171,0.08)] hover:bg-[rgba(0,205,171,0.12)] transition-colors whitespace-nowrap">
              {{ generating ? 'Generating...' : 'Generate' }}
            </button>
          </div>
          <p v-if="newKey" class="mt-1 text-xs text-text-tertiary">{{ newKey.length }} characters</p>
        </div>

        <div v-if="keyError" class="text-sm text-error-600 bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-3">
          {{ keyError }}
        </div>

        <div v-if="keyResult" class="text-sm rounded-lg p-3"
          :class="keyResult.error_count > 0 ? 'text-warning-700 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800' : 'text-success-700 bg-success-50 dark:bg-success-900/20 border border-success-200 dark:border-success-800'">
          <p class="font-semibold">Re-encryption complete: {{ keyResult.reencrypted }} fields updated</p>
          <p v-if="keyResult.error_count > 0" class="mt-1">{{ keyResult.error_count }} errors (some keys may need re-reading from agents)</p>
          <ul v-if="keyResult.errors && keyResult.errors.length > 0" class="mt-2 space-y-0.5 text-xs">
            <li v-for="(err, i) in keyResult.errors.slice(0, 5)" :key="i">{{ err }}</li>
            <li v-if="keyResult.errors.length > 5">... and {{ keyResult.errors.length - 5 }} more</li>
          </ul>
        </div>

        <button @click="changeMasterKey" :disabled="!newKey || newKey.length < 32 || changingKey"
          class="px-6 py-2.5 text-sm font-semibold text-white bg-danger-600 hover:bg-danger-700 rounded-lg disabled:opacity-50 disabled:cursor-not-allowed transition-colors">
          {{ changingKey ? 'Re-encrypting...' : 'Apply New Key & Re-Encrypt All Data' }}
        </button>
      </div>
    </div>

  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api'

const loading = ref(true)
const status = ref({})
const newKey = ref('')
const generating = ref(false)
const changingKey = ref(false)
const keyError = ref('')
const keyResult = ref(null)

async function loadStatus() {
  loading.value = true
  try {
    const data = await apiRequest('/api/v1/settings/encryption')
    status.value = data
  } catch (e) {
    console.error('Failed to load encryption status:', e)
  } finally {
    loading.value = false
  }
}

async function generateKey() {
  generating.value = true
  try {
    const data = await apiRequest('/api/v1/settings/encryption/generate-key', { method: 'POST' })
    if (data.key) {
      newKey.value = data.key
    }
  } catch (e) {
    console.error('Failed to generate key:', e)
  } finally {
    generating.value = false
  }
}

async function changeMasterKey() {
  if (!newKey.value || newKey.value.length < 32) return
  keyError.value = ''
  keyResult.value = null
  changingKey.value = true

  try {
    const data = await apiRequest('/api/v1/settings/encryption/master-key', {
      method: 'PUT',
      data: { new_key: newKey.value }
    })
    keyResult.value = data
    newKey.value = ''
    await loadStatus()
  } catch (e) {
    keyError.value = e.message || 'Failed to change master key'
  } finally {
    changingKey.value = false
  }
}


onMounted(loadStatus)
</script>
