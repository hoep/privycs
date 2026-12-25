<template>
  <!-- Rendered inside AuthLayout (console mesh + card chrome), matching the
       redesigned login. Card structure mirrors LoginView's console-kit card. -->
  <div class="card tv-link">
    <!-- Success state -->
    <template v-if="linked">
      <div class="lead-k">Linked <span class="ln"></span></div>
      <div class="tv-ok"><CheckCircleIcon /></div>
      <h1>{{ linkedLabel }} linked</h1>
      <p class="sub">You can return to your TV &mdash; it will connect automatically.</p>
      <button class="btn btn-primary" @click="resetForAnother">Link another TV</button>
    </template>

    <!-- Entry / confirm form -->
    <template v-else>
      <div class="lead-k">Link a device <span class="ln"></span></div>
      <h1>Link your TV</h1>
      <p class="sub">Enter the code shown on your Apple&nbsp;TV or Android&nbsp;TV to authorize it on your account.</p>

      <div v-if="error" class="auth-err">{{ error }}</div>

      <form @submit.prevent="submit">
        <div class="field">
          <label for="tv-code">Code from your TV</label>
          <div class="inp tv-code-inp">
            <input
              id="tv-code"
              v-model="code"
              type="text"
              autocomplete="one-time-code"
              autocapitalize="characters"
              spellcheck="false"
              placeholder="XXXX-XXXX"
              :disabled="loading"
            />
          </div>
        </div>

        <button type="submit" class="btn btn-primary" :disabled="loading || !code.trim()">
          <svg v-if="loading" class="animate-spin" style="width:18px;height:18px" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 0 1 8-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 0 1 4 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
          {{ loading ? 'Linking…' : 'Link this TV' }}
        </button>
      </form>
    </template>
  </div>
</template>

<script setup>
import { originalMessage, tr } from '@/i18n'
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'

const route = useRoute()
const code = ref('')
const loading = ref(false)
const error = ref('')
const linked = ref(false)
const linkedLabel = ref(tr('this TV'))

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
    linkedLabel.value = resp?.label || tr('TV')
    linked.value = true
  } catch (err) {
    // Map the gateway's status messages to friendly text.
    const msg = originalMessage(err).toLowerCase()
    if (msg.includes('not found')) {
      error.value = tr("That code wasn't found. Check it and try again.")
    } else if (msg.includes('expired')) {
      error.value = tr('That code has expired. Start over on your TV to get a new one.')
    } else if (msg.includes('already')) {
      error.value = tr('That code was already used. Start over on your TV for a new one.')
    } else {
      error.value = err?.message || tr('Could not link the TV. Please try again.')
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

<style scoped>
/* Code entry: centered, spaced, monospace — like an OTP field. The console-kit
   .inp normally hosts a leading icon; we drop it here for a centered code. */
.tv-code-inp input {
  text-align: center;
  text-transform: uppercase;
  letter-spacing: 0.28em;
  font-family: 'Fira Code', ui-monospace, monospace;
  font-size: 1.3rem;
  font-weight: 500;
}
.tv-code-inp input::placeholder {
  letter-spacing: 0.28em;
  font-weight: 400;
}

/* Success check — teal console accent */
.tv-ok {
  width: 56px;
  height: 56px;
  margin: 4px 0 18px;
  border-radius: 9999px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgb(0, 205, 171);
  background: rgba(0, 205, 171, 0.1);
  border: 1px solid rgba(0, 205, 171, 0.28);
}
.tv-ok svg {
  width: 32px;
  height: 32px;
}
.tv-link h1 {
  margin-top: 6px;
}
</style>
