<template>
  <div class="pcard wide">
    <div class="pcard-h">
      <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="8" cy="15" r="4"/><path d="M11 12l8-8M16 7l3 3"/></svg></span>
      <div>
        <b>Passkeys</b>
        <span>Keys that can sign in to your account</span>
      </div>
    </div>
    <div class="pcard-b" style="padding-top:8px">
      <div v-if="passkeyError" class="pnote err" style="margin:12px 0">{{ passkeyError }}</div>
      <div v-else-if="passkeys.length === 0" class="none">{{ loaded ? 'No passkeys yet.' : 'Loading…' }}</div>
      <div v-for="p in passkeys" :key="p.id" class="psess">
        <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="8" cy="15" r="4"/><path d="M11 12l8-8M16 7l3 3"/></svg></span>
        <div class="sm">
          <b>{{ p.name }}</b>
          <div class="meta">Added {{ when(p.created_at) }} · {{ p.last_used ? `last used ${when(p.last_used)}` : 'not used yet' }}</div>
        </div>
        <button class="revoke" :disabled="busy" @click="asked = { kind: 'passkey', id: p.id, name: p.name }">Remove</button>
      </div>
    </div>
  </div>

  <div class="pcard wide">
    <div class="pcard-h">
      <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="12" rx="2"/><path d="M8 21h8"/></svg></span>
      <div>
        <b>Linked TVs</b>
        <span>TVs that can load your VPN connections</span>
      </div>
      <router-link to="/link" class="pbtn pbtn-ghost link-tv">Link a TV</router-link>
    </div>
    <div class="pcard-b" style="padding-top:8px">
      <div v-if="tvError" class="pnote err" style="margin:12px 0">{{ tvError }}</div>
      <div v-else-if="tvs.length === 0" class="none">{{ loaded ? 'No linked TVs.' : 'Loading…' }}</div>
      <div v-for="tv in tvs" :key="tv.id" class="psess">
        <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="5" width="18" height="12" rx="2"/><path d="M8 21h8"/></svg></span>
        <div class="sm">
          <b>{{ tv.name }}</b>
          <div class="meta">Linked {{ when(tv.linked_at) }} · {{ tv.last_used_at ? `last used ${when(tv.last_used_at)}` : 'not used yet' }}</div>
        </div>
        <button class="revoke" :disabled="busy" @click="asked = { kind: 'tv', id: tv.id, name: tv.name }">Unlink</button>
      </div>
    </div>
  </div>

  <ConfirmationModal
    :is-open="!!asked"
    :title="shown.title"
    :message="shown.message"
    :confirm-text="shown.confirm"
    @confirm="remove"
    @cancel="asked = null"
  />
</template>

<script setup>
import { tr } from '@/i18n'
import { showDateTime } from '@/utils/dateTime'
import { ref, watch, onMounted } from 'vue'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import passkeyApi from '@/services/passkeyApi'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'

const emit = defineEmits(['passkeys-changed'])

const passkeys = ref([])
const tvs = ref([])
const passkeyError = ref('')
const tvError = ref('')
const loaded = ref(false)
const busy = ref(false)
const asked = ref(null)

// Kept while the dialog fades out.
const shown = ref({ title: '', message: '', confirm: '' })
watch(asked, (a) => {
  if (!a) return
  shown.value = a.kind === 'tv'
    ? {
        title: tr('Unlink TV'),
        message: tr('"{0}" can no longer load your connections. A connection that is already set up on it keeps working until you remove it under My Devices.', [a.name]),
        confirm: tr('Unlink')
      }
    : {
        title: tr('Remove passkey'),
        message: tr('You can no longer sign in with "{0}". Delete it in your browser or password manager as well.', [a.name]),
        confirm: tr('Remove')
      }
})

const when = (t) => (t ? showDateTime(t, { seconds: false }) : '-')

async function loadPasskeys() {
  try {
    passkeys.value = (await passkeyApi.listPasskeys())?.passkeys || []
    passkeyError.value = ''
  } catch (e) { passkeyError.value = tr('Your passkeys could not be loaded: {0}', [apiErrorText(e)]) }
}

async function loadTVs() {
  try {
    tvs.value = (await apiRequest('/api/v1/self/tvs'))?.tvs || []
    tvError.value = ''
  } catch (e) { tvError.value = tr('Your TVs could not be loaded: {0}', [apiErrorText(e)]) }
}

async function remove() {
  const { kind, id } = asked.value
  asked.value = null
  busy.value = true
  try {
    if (kind === 'tv') {
      await apiRequest(`/api/v1/self/tvs/${id}`, { method: 'DELETE' })
      await loadTVs()
    } else {
      await passkeyApi.deletePasskey(id)
      await loadPasskeys()
      emit('passkeys-changed')
    }
  } catch (e) {
    if (kind === 'tv') tvError.value = tr('The TV could not be unlinked: {0}', [apiErrorText(e)])
    else passkeyError.value = tr('The passkey could not be removed: {0}', [apiErrorText(e)])
  } finally { busy.value = false }
}

onMounted(async () => {
  await Promise.all([loadPasskeys(), loadTVs()])
  loaded.value = true
})

defineExpose({ loadPasskeys })
</script>

<style scoped>
.pf-scope .psess .sm .meta{word-break:normal;overflow-wrap:break-word}
.none{padding:18px 0;color:var(--fg-3);font-size:13px}
.pcard-h:has(.link-tv){flex-wrap:wrap}
.pcard-h:has(.link-tv)>div{flex:1 1 140px}
.link-tv{margin-left:auto;font-size:13px;padding:9px 16px;white-space:nowrap}
</style>
