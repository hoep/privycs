<template>
  <div class="set-pane">
    <div class="pane-h">
      <div class="l">
        <span class="pk">[ SECURITY ]</span>
        <h2>Encryption &amp; Master Key</h2>
        <p>Master key protecting private keys, preshared keys and secrets stored in the database.</p>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="animate-spin w-6 h-6 border-2 border-primary-600 border-t-transparent rounded-full" />
    </div>

    <template v-else>
      <!-- Key inventory -->
      <div class="stiles">
        <div class="stile"><div class="l">Key Source</div><div class="v" style="font-size:15px">{{ status.key_source || '-' }}</div></div>
        <div class="stile"><div class="l">Private Keys</div><div class="v">{{ status.encrypted_keys || 0 }}</div></div>
        <div class="stile"><div class="l">Preshared Keys</div><div class="v">{{ status.encrypted_psks || 0 }}</div></div>
        <div class="stile"><div class="l">Agent Keys</div><div class="v">{{ status.agent_keys || 0 }}</div></div>
      </div>

      <!-- Key details (preserved from the previous status panel) -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><path d="M12 2l8 3v5c0 5-3.5 8-8 10-4.5-2-8-5-8-10V5z" /><path d="M9 11l2 2 4-4" /></svg></span>
          <div><b>Current Master Key</b><div class="sub">Source &amp; fingerprint of the active key</div></div>
        </div>
        <div class="scard-b">
          <div class="sgrid2">
            <div><label class="fl">Key Length</label><div class="inp mono">{{ status.key_length || 0 }} characters</div></div>
            <div><label class="fl">Key (masked)</label><div class="inp mono" style="overflow:auto">{{ status.key_masked || '-' }}</div></div>
          </div>
        </div>
      </div>

      <!-- Change Master Key -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V7a4 4 0 1 1 8 0v4" /></svg></span>
          <div><b>Change Master Key</b><div class="sub">Re-encrypts all stored secrets · saved to /etc/privycs/secrets.env, effective immediately</div></div>
        </div>
        <div class="scard-b">
          <label class="fl">New Master Key</label>
          <div class="btnbar" style="margin-top:0">
            <input v-model="newKey" type="text" class="inp mono" style="flex:1" placeholder="Enter or generate a new master key…" />
            <button @click="generateKey" :disabled="generating" class="btn btn-ghost btn-sm">{{ generating ? 'Generating…' : 'Generate' }}</button>
          </div>
          <p v-if="newKey" class="fh">{{ newKey.length }} characters</p>

          <div v-if="keyError" class="text-sm text-error-600 bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-3 mt-3">
            {{ keyError }}
          </div>

          <div v-if="keyResult" class="text-sm rounded-lg p-3 mt-3"
            :class="keyResult.error_count > 0 ? 'text-warning-700 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800' : 'text-success-700 bg-success-50 dark:bg-success-900/20 border border-success-200 dark:border-success-800'">
            <p class="font-semibold">Re-encryption complete: {{ keyResult.reencrypted }} fields updated</p>
            <p v-if="keyResult.error_count > 0" class="mt-1">{{ keyResult.error_count }} errors (some keys may need re-reading from agents)</p>
            <ul v-if="keyResult.errors && keyResult.errors.length > 0" class="mt-2 space-y-0.5 text-xs">
              <li v-for="(err, i) in keyResult.errors.slice(0, 5)" :key="i">{{ err }}</li>
              <li v-if="keyResult.errors.length > 5">… and {{ keyResult.errors.length - 5 }} more</li>
            </ul>
          </div>

          <div class="btnbar" style="margin-top:16px">
            <span class="sp"></span>
            <button @click="changeMasterKey" :disabled="!newKey || newKey.length < 32 || changingKey" class="btn btn-danger btn-sm">
              {{ changingKey ? 'Re-encrypting…' : 'Apply New Key & Re-Encrypt All Data' }}
            </button>
          </div>
        </div>
      </div>
    </template>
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
