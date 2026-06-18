<template>
  <PortalShell crumb="Security">
    <span class="pk">[ Security ]</span>
    <h1 class="ph1">Security Settings</h1>
    <p class="ph1-sub">Keep your account protected with a strong password and two-factor authentication.</p>

    <!-- CHANGE PASSWORD -->
    <div class="pcard" :class="{ 'is-disabled': !passwordChangeAllowed }" style="margin-top:24px">
      <div class="pcard-h">
        <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="5" y="11" width="14" height="10" rx="2"/><path d="M8 11V7a4 4 0 1 1 8 0v4"/></svg></span>
        <div>
          <b>Change Password</b>
          <span>Use 12+ characters with a mix of letters, numbers &amp; symbols</span>
        </div>
      </div>
      <div class="pcard-b">
        <!-- Externally-managed identities cannot change a local password here -->
        <div v-if="!passwordChangeAllowed" class="pnote info">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 8h.01M11 12h1v4h1"/></svg>
          <span>{{ externalIdentityNote }}</span>
        </div>

        <template v-else>
          <div class="pfield">
            <label>Current Password</label>
            <input class="pinp" type="password" v-model="passwordForm.current" autocomplete="current-password" placeholder="••••••••••••" />
          </div>
          <div class="pfield">
            <label>New Password</label>
            <input class="pinp" type="password" v-model="passwordForm.newPassword" autocomplete="new-password" placeholder="••••••••••••" />
            <div class="pmeter">
              <i v-for="n in 4" :key="n" :class="{ on: n <= strength }" />
            </div>
            <div class="pmeter-l">Strength: {{ strengthLabel }}</div>
          </div>
          <div class="pfield">
            <label>Confirm New Password</label>
            <input class="pinp" type="password" v-model="passwordForm.confirm" autocomplete="new-password" placeholder="••••••••••••" />
          </div>
          <div v-if="passwordError" class="pnote err" style="margin-bottom:14px">{{ passwordError }}</div>
          <div v-if="passwordSuccess" class="pnote ok" style="margin-bottom:14px">{{ passwordSuccess }}</div>
          <button class="pbtn pbtn-primary" :disabled="changingPassword" @click="changePassword">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M5 12l5 5L20 7"/></svg>
            {{ changingPassword ? 'Changing…' : 'Change Password' }}
          </button>
        </template>
      </div>
    </div>

    <!-- TWO-FACTOR -->
    <div class="pcard">
      <div class="pcard-h">
        <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 2L4 6v6c0 5 3.4 8 8 10 4.6-2 8-5 8-10V6z"/><path d="M9 12l2 2 4-4"/></svg></span>
        <div>
          <b>Two-Factor Authentication</b>
          <span>Add a second layer of protection to your account</span>
        </div>
      </div>
      <div class="pcard-b">
        <!-- TOTP -->
        <div class="p2fa">
          <div class="l">
            <b>Authenticator App (TOTP)
              <span class="badge" :class="totpEnabled ? 'on' : 'off'">{{ totpEnabled ? 'Enabled' : 'Not set up' }}</span>
            </b>
            <span>Codes from your authenticator app (Google Authenticator, 1Password, …)</span>
          </div>
          <AppSwitch :model-value="totpEnabled" :disabled="totpBusy" @update:model-value="onTotpToggle" />
        </div>
        <!-- Passkey -->
        <div class="p2fa">
          <div class="l">
            <b>Passkey / WebAuthn
              <span class="badge" :class="passkeyEnabled ? 'on' : 'off'">{{ passkeyEnabled ? 'Active' : 'Not set up' }}</span>
            </b>
            <span>Sign in with Face ID, Touch ID or a security key</span>
          </div>
          <button class="pbtn pbtn-ghost" style="font-size:13px;padding:9px 16px" :disabled="passkeyBusy" @click="addPasskey">
            {{ passkeyBusy ? 'Waiting…' : (passkeyEnabled ? 'Add Another' : 'Add Passkey') }}
          </button>
        </div>
        <div v-if="twoFAError" class="pnote err" style="margin-top:4px">{{ twoFAError }}</div>
        <div v-if="twoFASuccess" class="pnote ok" style="margin-top:4px">{{ twoFASuccess }}</div>
      </div>
    </div>

    <!-- ACTIVE SESSIONS -->
    <div class="pcard wide">
      <div class="pcard-h">
        <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg></span>
        <div>
          <b>Active Sessions</b>
          <span>Devices currently signed in to your portal</span>
        </div>
      </div>
      <div class="pcard-b" style="padding-top:8px">
        <div v-if="sessions.length === 0" style="padding:18px 0;color:var(--fg-3);font-size:13px">No active sessions.</div>
        <div v-for="session in sessions" :key="session.id" class="psess">
          <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg></span>
          <div class="sm">
            <b>{{ shortAgent(session.user_agent) }}</b>
            <div class="meta">{{ session.ip_address }}</div>
          </div>
          <button class="revoke" @click="revokeSession(session.id)">Revoke</button>
        </div>
      </div>
    </div>

    <!-- TOTP SETUP MODAL -->
    <TransitionRoot :show="showTotpModal" as="template">
      <Dialog as="div" class="relative" style="z-index:80" @close="closeTotpModal">
        <TransitionChild as="template"
          enter="ease-out duration-200" enter-from="opacity-0" enter-to="opacity-100"
          leave="ease-in duration-150" leave-from="opacity-100" leave-to="opacity-0">
          <div class="pf-mov" />
        </TransitionChild>
        <div class="pf-mod">
          <TransitionChild as="template"
            enter="ease-out duration-200" enter-from="opacity-0 scale-95" enter-to="opacity-100 scale-100"
            leave="ease-in duration-150" leave-from="opacity-100 scale-100" leave-to="opacity-0 scale-95">
            <DialogPanel class="pf-mbox" style="max-width:460px">
              <div class="pf-mbox-h">
                <span class="ci" style="background:rgba(0,205,171,.12);color:var(--teal)"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 2L4 6v6c0 5 3.4 8 8 10 4.6-2 8-5 8-10V6z"/><path d="M9 12l2 2 4-4"/></svg></span>
                <DialogTitle as="b">Set up Authenticator App</DialogTitle>
              </div>
              <div class="pf-mbox-b">
                <!-- step: loading -->
                <p v-if="totpStep === 'loading'">Generating your secret…</p>

                <!-- step: scan + verify -->
                <template v-else-if="totpStep === 'scan' && totpSetup">
                  <p>Scan this QR code with your authenticator app, then enter the 6-digit code to confirm.</p>
                  <div style="display:flex;justify-content:center;margin:18px 0">
                    <img :src="totpSetup.qr_code_url" alt="TOTP QR code" style="width:184px;height:184px;border:1px solid var(--line-2);border-radius:12px;background:#fff" />
                  </div>
                  <div class="pfield" v-if="totpSetup.manual_entry_key">
                    <label>Manual entry key</label>
                    <code style="display:block;font-family:var(--mono);font-size:12.5px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:9px;padding:10px 12px;word-break:break-all;user-select:all">{{ totpSetup.manual_entry_key }}</code>
                  </div>
                  <div class="pfield">
                    <label>6-digit code</label>
                    <input class="pinp" inputmode="numeric" maxlength="6" v-model="totpCode" placeholder="000000" style="font-family:var(--mono);letter-spacing:.3em" />
                  </div>
                  <div v-if="totpError" class="pnote err">{{ totpError }}</div>
                </template>

                <!-- step: backup codes -->
                <template v-else-if="totpStep === 'done'">
                  <div class="pnote ok" style="margin-bottom:14px"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12l5 5L20 7"/></svg><span>Two-factor authentication is now enabled.</span></div>
                  <template v-if="totpSetup && totpSetup.backup_codes && totpSetup.backup_codes.length">
                    <div class="pfield"><label>Backup codes — store these somewhere safe</label></div>
                    <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;font-family:var(--mono);font-size:13px">
                      <code v-for="c in totpSetup.backup_codes" :key="c" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:8px;padding:8px 10px;text-align:center;user-select:all">{{ c }}</code>
                    </div>
                  </template>
                </template>

                <div class="pf-mbox-f">
                  <button v-if="totpStep !== 'done'" class="pf-mbtn pf-mbtn-ghost" @click="closeTotpModal">Cancel</button>
                  <button v-if="totpStep === 'scan'" class="pf-mbtn pf-mbtn-danger" style="background:var(--teal);color:#04231d" :disabled="totpVerifying || totpCode.length !== 6" @click="verifyTotp">
                    {{ totpVerifying ? 'Verifying…' : 'Verify &amp; Enable' }}
                  </button>
                  <button v-if="totpStep === 'done'" class="pf-mbtn pf-mbtn-ghost" @click="closeTotpModal">Done</button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </Dialog>
    </TransitionRoot>
  </PortalShell>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { apiRequest } from '@/config/api'
import { useAuthStore } from '@/stores/auth'
import PortalShell from '@/components/layout/PortalShell.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import passkeyApi from '@/services/passkeyApi'

const authStore = useAuthStore()

/* ---- profile / capabilities ---- */
const passwordChangeAllowed = ref(true)
const isLdap = ref(false)
const isOauth = ref(false)
const totpEnabled = ref(false)
const passkeyEnabled = ref(false)

const externalIdentityNote = computed(() => {
  if (isLdap.value) return 'Your password is managed by your organization’s directory (LDAP/Active Directory) and cannot be changed here. Please use your directory account to update it.'
  if (isOauth.value) return 'You sign in with single sign-on (OAuth), so your password is managed by your identity provider and cannot be changed here.'
  return 'Your password is managed by your identity provider and cannot be changed here.'
})

async function loadProfile() {
  try {
    const data = await apiRequest('/api/v1/self/profile')
    const p = data.profile || {}
    passwordChangeAllowed.value = p.password_change_allowed !== false
    isLdap.value = !!p.ldap_source
    isOauth.value = !!p.oauth_linked
    totpEnabled.value = !!p.totp_enabled
    passkeyEnabled.value = !!p.passkey_enabled
  } catch { /* keep defaults */ }
}

/* ---- change password ---- */
const passwordForm = ref({ current: '', newPassword: '', confirm: '' })
const passwordError = ref('')
const passwordSuccess = ref('')
const changingPassword = ref(false)

const strength = computed(() => {
  const v = passwordForm.value.newPassword
  let s = 0
  if (v.length >= 8) s++
  if (v.length >= 12) s++
  if (/[0-9]/.test(v) && /[a-zA-Z]/.test(v)) s++
  if (/[^a-zA-Z0-9]/.test(v)) s++
  return s
})
const strengthLabel = computed(() => ['—', 'Weak', 'Fair', 'Good', 'Strong'][strength.value])

async function changePassword() {
  passwordError.value = ''
  passwordSuccess.value = ''
  if (passwordForm.value.newPassword !== passwordForm.value.confirm) {
    passwordError.value = 'Passwords do not match'
    return
  }
  if (passwordForm.value.newPassword.length < 8) {
    passwordError.value = 'Password must be at least 8 characters'
    return
  }
  changingPassword.value = true
  try {
    await apiRequest('/api/v1/self/password', {
      method: 'PUT',
      data: {
        current_password: passwordForm.value.current,
        new_password: passwordForm.value.newPassword,
      },
    })
    passwordSuccess.value = 'Password changed successfully'
    passwordForm.value = { current: '', newPassword: '', confirm: '' }
  } catch (e) {
    passwordError.value = e.message || 'Failed to change password'
  } finally { changingPassword.value = false }
}

/* ---- two-factor ---- */
const twoFAError = ref('')
const twoFASuccess = ref('')
const totpBusy = ref(false)
const passkeyBusy = ref(false)

// TOTP setup modal state
const showTotpModal = ref(false)
const totpStep = ref('loading') // loading | scan | done
const totpSetup = ref(null)
const totpCode = ref('')
const totpError = ref('')
const totpVerifying = ref(false)

function onTotpToggle(next) {
  twoFAError.value = ''
  twoFASuccess.value = ''
  if (next) startTotpSetup()
  else disableTotp()
}

async function startTotpSetup() {
  showTotpModal.value = true
  totpStep.value = 'loading'
  totpSetup.value = null
  totpCode.value = ''
  totpError.value = ''
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/setup', {
      method: 'POST',
      data: { email: authStore.user?.email || '' },
    })
    if (!data.success) throw new Error(data.message || 'Failed to start setup')
    totpSetup.value = data
    totpStep.value = 'scan'
  } catch (e) {
    closeTotpModal()
    twoFAError.value = e.message || 'Failed to start TOTP setup'
  }
}

async function verifyTotp() {
  if (totpCode.value.length !== 6) return
  totpVerifying.value = true
  totpError.value = ''
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/verify', {
      method: 'POST',
      data: { code: totpCode.value },
    })
    if (!data.success) throw new Error(data.message || 'Verification failed')
    totpEnabled.value = true
    totpStep.value = 'done'
    twoFASuccess.value = 'Two-factor authentication enabled.'
  } catch (e) {
    totpError.value = e.message || 'Invalid code, please try again'
  } finally { totpVerifying.value = false }
}

async function disableTotp() {
  totpBusy.value = true
  try {
    const data = await apiRequest('/api/v1/user/mfa/totp/disable', { method: 'POST' })
    if (!data.success) throw new Error(data.message || 'Failed to disable')
    totpEnabled.value = false
    twoFASuccess.value = 'Two-factor authentication disabled.'
  } catch (e) {
    twoFAError.value = e.message || 'Failed to disable TOTP'
    // re-sync real state on failure
    await loadProfile()
  } finally { totpBusy.value = false }
}

function closeTotpModal() {
  showTotpModal.value = false
}

async function addPasskey() {
  twoFAError.value = ''
  twoFASuccess.value = ''
  passkeyBusy.value = true
  try {
    const name = `Passkey ${new Date().toLocaleDateString()}`
    const res = await passkeyApi.registerPasskey(name)
    if (res && res.success === false) throw new Error(res.message || 'Passkey registration failed')
    passkeyEnabled.value = true
    twoFASuccess.value = 'Passkey added successfully.'
  } catch (e) {
    twoFAError.value = e.message || 'Passkey registration was cancelled or failed'
  } finally { passkeyBusy.value = false }
}

/* ---- sessions ---- */
const sessions = ref([])

function shortAgent(ua) {
  if (!ua) return 'Unknown device'
  let browser = 'Browser'
  if (/Firefox/i.test(ua)) browser = 'Firefox'
  else if (/Edg/i.test(ua)) browser = 'Edge'
  else if (/Chrome/i.test(ua)) browser = 'Chrome'
  else if (/Safari/i.test(ua)) browser = 'Safari'
  else if (/Privycs|okhttp|CFNetwork/i.test(ua)) browser = 'Privycs App'
  let os = ''
  if (/Windows/i.test(ua)) os = 'Windows'
  else if (/Mac OS X|Macintosh/i.test(ua)) os = 'macOS'
  else if (/Android/i.test(ua)) os = 'Android'
  else if (/iPhone|iPad|iOS/i.test(ua)) os = 'iOS'
  else if (/Linux/i.test(ua)) os = 'Linux'
  return os ? `${browser} on ${os}` : browser
}

async function loadSessions() {
  try {
    const data = await apiRequest('/api/v1/self/sessions')
    sessions.value = data.sessions || []
  } catch { sessions.value = [] }
}

async function revokeSession(id) {
  try {
    await apiRequest(`/api/v1/self/sessions/${id}`, { method: 'DELETE' })
    sessions.value = sessions.value.filter(s => s.id !== id)
  } catch (e) { console.error('Failed to revoke session:', e) }
}

onMounted(() => {
  loadProfile()
  loadSessions()
})
</script>
