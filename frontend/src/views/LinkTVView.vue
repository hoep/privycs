<template>
  <div class="min-h-screen flex items-center justify-center bg-surface-secondary px-4 py-12">
    <div class="w-full max-w-md bg-card rounded-2xl shadow-lg border border-border p-8">
      <!-- Header -->
      <div class="text-center mb-6">
        <div class="mx-auto w-14 h-14 rounded-xl bg-primary-600 flex items-center justify-center mb-4">
          <TvIcon class="w-8 h-8 text-white" />
        </div>
        <h1 class="text-2xl font-bold text-content-primary">Link a TV</h1>
        <p class="text-sm text-content-secondary mt-2">
          Enter the code shown on your TV to authorize it on your account.
        </p>
      </div>

      <!-- Success state -->
      <div v-if="linked" class="text-center">
        <div class="mx-auto w-14 h-14 rounded-full bg-success-100 dark:bg-success-900/20 flex items-center justify-center mb-4">
          <CheckCircleIcon class="w-9 h-9 text-success-600 dark:text-success-400" />
        </div>
        <p class="text-lg font-semibold text-content-primary">{{ linkedLabel }} linked</p>
        <p class="text-sm text-content-secondary mt-2">
          You can return to your TV &mdash; it will connect automatically.
        </p>
        <button
          class="mt-6 w-full py-2.5 rounded-lg border border-border text-content-secondary hover:bg-surface-secondary transition-colors"
          @click="resetForAnother"
        >
          Link another TV
        </button>
      </div>

      <!-- Entry form -->
      <form v-else @submit.prevent="submit">
        <label class="block text-sm font-medium text-content-secondary mb-2" for="tv-code">
          Code from your TV
        </label>
        <input
          id="tv-code"
          v-model="code"
          type="text"
          autocomplete="one-time-code"
          autocapitalize="characters"
          spellcheck="false"
          placeholder="XXXX-XXXX"
          class="w-full text-center tracking-[0.3em] uppercase font-mono text-xl px-4 py-3 rounded-lg bg-surface-secondary border border-border text-content-primary focus:outline-none focus:ring-2 focus:ring-primary-500"
          :disabled="loading"
        />

        <p v-if="error" class="mt-3 text-sm text-error-600 dark:text-error-400">{{ error }}</p>

        <button
          type="submit"
          class="mt-6 w-full py-2.5 rounded-lg bg-primary-600 text-white font-medium hover:bg-primary-700 transition-colors disabled:opacity-50"
          :disabled="loading || !code.trim()"
        >
          {{ loading ? 'Linking...' : 'Link this TV' }}
        </button>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { TvIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const route = useRoute()
const code = ref('')
const loading = ref(false)
const error = ref('')
const linked = ref(false)
const linkedLabel = ref('this TV')

// Prefill from ?code= so verification_uri_complete is a one-tap link.
onMounted(() => {
  const q = route.query.code
  if (typeof q === 'string' && q) {
    code.value = q.toUpperCase()
  }
})

const submit = async () => {
  error.value = ''
  loading.value = true
  try {
    const resp = await apiRequest('/api/v1/tv/device/approve', {
      method: 'POST',
      body: JSON.stringify({ user_code: code.value.trim() })
    })
    linkedLabel.value = resp?.label || 'TV'
    linked.value = true
  } catch (err) {
    // Map the gateway's status messages to friendly text.
    const msg = (err?.message || '').toLowerCase()
    if (msg.includes('not found')) {
      error.value = "That code wasn't found. Check it and try again."
    } else if (msg.includes('expired')) {
      error.value = 'That code has expired. Start over on your TV to get a new one.'
    } else if (msg.includes('already')) {
      error.value = 'That code was already used. Start over on your TV for a new one.'
    } else {
      error.value = err?.message || 'Could not link the TV. Please try again.'
    }
  } finally {
    loading.value = false
  }
}

const resetForAnother = () => {
  code.value = ''
  error.value = ''
  linked.value = false
}
</script>
