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
        <div class="stile"><div class="l">Key Source</div><div class="v xs">{{ status.key_source || '-' }}</div></div>
        <div class="stile"><div class="l">Private Keys</div><div class="v">{{ status.encrypted_keys || 0 }}</div></div>
        <div class="stile"><div class="l">Preshared Keys</div><div class="v">{{ status.encrypted_psks || 0 }}</div></div>
        <div class="stile"><div class="l">Agent Keys</div><div class="v">{{ status.agent_keys || 0 }}</div></div>
      </div>

      <!-- Key details -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><path d="M12 2l8 3v5c0 5-3.5 8-8 10-4.5-2-8-5-8-10V5z" /><path d="M9 11l2 2 4-4" /></svg></span>
          <div><b>Current Master Key</b><div class="sub">The key itself never leaves the server</div></div>
        </div>
        <div class="scard-b">
          <label class="fl">Fingerprint</label>
          <div class="inp mono">{{ status.key_fingerprint || '-' }}</div>
          <p class="fh">A hash of the key. It changes when the key is rotated and reveals nothing of the key.</p>
        </div>
      </div>

      <!-- Rotate Master Key -->
      <div class="scard">
        <div class="scard-h">
          <span class="ci"><svg viewBox="0 0 24 24"><rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V7a4 4 0 1 1 8 0v4" /></svg></span>
          <div><b>Rotate Master Key</b><div class="sub">Re-encrypts all stored secrets · saved to /etc/privycs/secrets.env, effective immediately</div></div>
        </div>
        <div class="scard-b">
          <p class="fh" style="margin-top:0">
            The server creates a new random key, re-encrypts every stored secret with it and checks each value before it commits. If any value fails, nothing is changed.
            Back up <span class="mono">/etc/privycs/secrets.env</span> afterwards: without it the stored secrets cannot be decrypted.
          </p>

          <div v-if="keyError" class="text-sm text-error-600 bg-error-50 dark:bg-error-900/20 border border-error-200 dark:border-error-800 rounded-lg p-3 mt-3">
            {{ keyError }}
          </div>

          <div v-if="keyResult" class="text-sm rounded-lg p-3 mt-3"
            :class="keyResult.warning ? 'text-warning-700 bg-warning-50 dark:bg-warning-900/20 border border-warning-200 dark:border-warning-800' : 'text-success-700 bg-success-50 dark:bg-success-900/20 border border-success-200 dark:border-success-800'">
            <p class="font-semibold">Master key rotated: {{ keyResult.reencrypted }} values re-encrypted and verified</p>
            <p v-if="keyResult.warning" class="mt-1">{{ keyResult.warning }}</p>
          </div>

          <div class="btnbar" style="margin-top:16px">
            <span class="sp"></span>
            <button @click="rotateMasterKey" :disabled="changingKey" class="btn btn-danger btn-sm">
              {{ changingKey ? 'Re-encrypting…' : 'Rotate master key' }}
            </button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { useDialog } from '@/composables/useDialog'

const { showConfirm } = useDialog()
const loading = ref(true)
const status = ref({})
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

// The server generates the new key and writes it to secrets.env; the key is
// never sent to the browser.
async function rotateMasterKey() {
  const confirmed = await showConfirm({
    title: tr('Rotate master key'),
    message: tr('Every stored secret is re-encrypted with a new key. Back up /etc/privycs/secrets.env afterwards: without it the stored secrets cannot be decrypted. Continue?'),
    confirmText: tr('Rotate'),
    danger: true
  })
  if (!confirmed) return
  keyError.value = ''
  keyResult.value = null
  changingKey.value = true

  try {
    const data = await apiRequest('/api/v1/settings/encryption/master-key', {
      method: 'PUT',
      data: { generate: true }
    })
    keyResult.value = data
    await loadStatus()
  } catch (e) {
    keyError.value = e.message || tr('Failed to rotate the master key')
  } finally {
    changingKey.value = false
  }
}

onMounted(loadStatus)
</script>
