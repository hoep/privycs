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
          <AppSwitch :model-value="totpEnabled" @update:model-value="onTotpToggle" />
        </div>
        <!-- Passkey -->
        <div class="p2fa">
          <div class="l">
            <b>Passkey / WebAuthn
              <span class="badge" :class="passkeyEnabled ? 'on' : 'off'">{{ passkeyEnabled ? 'Active' : 'Not set up' }}</span>
            </b>
            <span>Sign in with Face ID, Touch ID or a security key</span>
          </div>
          <button class="pbtn pbtn-ghost" style="font-size:13px;padding:9px 16px" @click="askForPasskey">
            {{ passkeyEnabled ? 'Add Another' : 'Add Passkey' }}
          </button>
        </div>
        <div v-if="twoFAError" class="pnote err" style="margin-top:4px">{{ twoFAError }}</div>
        <div v-if="twoFASuccess" class="pnote ok" style="margin-top:4px">{{ twoFASuccess }}</div>
      </div>
    </div>

    <PortalSignInDevices ref="signInDevices" @passkeys-changed="loadProfile" />

    <!-- LANGUAGE -->
    <div class="pcard">
      <div class="pcard-h">
        <span class="ci"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.6 3.8 5.7 3.8 9S14.500 18.400 12 21c-2.500-2.600-3.800-5.700-3.800-9S9.500 5.600 12 3z"/></svg></span>
        <div>
          <b>Language</b>
          <span>The language of the portal</span>
        </div>
      </div>
      <div class="pcard-b">
        <AppListbox class="w-56 max-w-full" aria-label="Language" :model-value="chosenLanguage" :options="LANGUAGES" @update:model-value="setLanguage" />
        <div v-if="languageError" class="pnote err" style="margin-top:14px">{{ languageError }}</div>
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
        <div v-if="sessionsError" class="pnote err" style="margin:12px 0">{{ sessionsError }}</div>
        <div v-else-if="sessions.length === 0" style="padding:18px 0;color:var(--fg-3);font-size:13px">No active sessions.</div>
        <div v-for="session in sessions" :key="session.id" class="psess">
          <span class="si"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg></span>
          <div class="sm">
            <b>{{ shortAgent(session.user_agent) }} <span v-if="session.current" class="badge on">This device</span></b>
            <div class="meta">{{ session.ip_address }}</div>
          </div>
          <button v-if="!session.current" class="revoke" @click="revokeSession(session.id)">Revoke</button>
        </div>
      </div>
    </div>

    <DisableTotpDialog :show="showDisableTotp" @close="showDisableTotp = false" @disabled="onTotpDisabled" />

    <ConfirmOwnerDialog
      :show="showAddPasskey"
      field-id="add-passkey"
      caption="PASSKEY"
      title="Add Passkey"
      message="A passkey signs in to your account on its own. Please confirm that it is you."
      confirm-text="Continue"
      :action="addPasskey"
      @done="onPasskeyAdded"
      @close="showAddPasskey = false"
    >
      <PasskeyLockoutHint />
    </ConfirmOwnerDialog>

    <!-- TOTP SETUP MODAL -->
    <TransitionRoot as="template" :show="showTotpModal">
      <Dialog as="div" class="relative z-50" @close="closeTotpModal">
        <TransitionChild
          as="template"
          enter="ease-out duration-300"
          enter-from="opacity-0"
          enter-to="opacity-100"
          leave="ease-in duration-200"
          leave-from="opacity-100"
          leave-to="opacity-0"
        >
          <div class="fixed inset-0 bg-overlay transition-opacity" />
        </TransitionChild>

        <div class="fixed inset-0 z-10 overflow-y-auto">
          <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
            <TransitionChild
              as="template"
              enter="ease-out duration-300"
              enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
              enter-to="opacity-100 translate-y-0 sm:scale-100"
              leave="ease-in duration-200"
              leave-from="opacity-100 translate-y-0 sm:scale-100"
              leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            >
              <DialogPanel class="dlg dlg--sm">
                <div class="dlg-head">
                  <span class="gi">
                    <ShieldCheckIcon aria-hidden="true" />
                  </span>
                  <div>
                    <span class="k"><span class="br">[</span> TWO-FACTOR AUTH <span class="br">]</span></span>
                    <DialogTitle as="h3">Set up Authenticator App</DialogTitle>
                    <p class="sub">Scan the QR code with your authenticator app, then confirm with a 6-digit code.</p>
                  </div>
                  <button type="button" class="x" aria-label="Close" @click="closeTotpModal">
                    <XMarkIcon aria-hidden="true" />
                  </button>
                </div>

                <div class="dlg-body">
                  <!-- step: loading -->
                  <p v-if="totpStep === 'loading'" style="color:var(--fg-2);font-size:13.5px;margin:0">Generating your secret…</p>

                  <!-- step: scan + verify -->
                  <template v-else-if="totpStep === 'scan' && totpSetup">
                    <p style="color:var(--fg-2);font-size:13.5px;line-height:1.5;margin:0 0 4px">Scan this QR code with your authenticator app, then enter the 6-digit code to confirm.</p>
                    <div style="display:flex;justify-content:center;margin:18px 0">
                      <img :src="totpSetup.qr_code_url" alt="TOTP QR code" style="width:184px;height:184px;border:1px solid var(--line-2);border-radius:12px;background:#fff" />
                    </div>
                    <div v-if="totpSetup.manual_entry_key" style="margin-bottom:18px">
                      <label class="flabel">Manual entry key</label>
                      <code style="display:block;font-family:var(--mono);font-size:12.5px;color:var(--fg);background:var(--surface-2);border:1px solid var(--line-2);border-radius:9px;padding:10px 12px;word-break:break-all;user-select:all">{{ totpSetup.manual_entry_key }}</code>
                    </div>
                    <div>
                      <label class="flabel">6-digit code</label>
                      <input v-model="totpCode" class="inp mono" inputmode="numeric" maxlength="6" placeholder="000000" style="letter-spacing:.3em" />
                      <p v-if="totpError" class="fhint fhint-err">{{ totpError }}</p>
                    </div>
                  </template>

                  <!-- step: backup codes -->
                  <template v-else-if="totpStep === 'done'">
                    <div class="flex items-center gap-2 rounded-md bg-success-50 dark:bg-success-900/20 border border-success-300 dark:border-success-700 px-3 py-2.5 text-sm text-success-700 dark:text-success-400" style="margin-bottom:16px">
                      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="h-5 w-5 flex-none"><path d="M5 12l5 5L20 7"/></svg>
                      <span>Two-factor authentication is now enabled.</span>
                    </div>
                    <template v-if="totpSetup && totpSetup.backup_codes && totpSetup.backup_codes.length">
                      <label class="flabel">Backup codes — store these somewhere safe</label>
                      <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;font-family:var(--mono);font-size:13px">
                        <code v-for="c in totpSetup.backup_codes" :key="c" style="background:var(--surface-2);border:1px solid var(--line-2);border-radius:8px;padding:8px 10px;text-align:center;user-select:all">{{ c }}</code>
                      </div>
                    </template>
                  </template>
                </div>

                <div class="dlg-foot dlg-foot--end">
                  <div class="foot-btns">
                    <button v-if="totpStep !== 'done'" type="button" class="btn btn-ghost" @click="closeTotpModal">Cancel</button>
                    <button
                      v-if="totpStep === 'scan'"
                      type="button"
                      class="btn btn-primary"
                      :disabled="totpVerifying || totpCode.length !== 6"
                      :class="(totpVerifying || totpCode.length !== 6) ? 'btn-disabled' : ''"
                      @click="verifyTotp"
                    >
                      {{ totpVerifying ? 'Verifying…' : 'Verify & Enable' }}
                    </button>
                    <button v-if="totpStep === 'done'" type="button" class="btn btn-ghost" @click="closeTotpModal">Done</button>
                  </div>
                </div>
              </DialogPanel>
            </TransitionChild>
          </div>
        </div>
      </Dialog>
    </TransitionRoot>
  </PortalShell>
</template>

<script setup>
import { applyLanguage, language, LANGUAGES, tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import { TransitionRoot, TransitionChild, Dialog, DialogPanel, DialogTitle } from '@headlessui/vue'
import { ShieldCheckIcon, XMarkIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import { useAuthStore } from '@/stores/auth'
import PortalShell from '@/components/layout/PortalShell.vue'
import AppListbox from '@/components/ui/AppListbox.vue'
import AppSwitch from '@/components/ui/AppSwitch.vue'
import ConfirmOwnerDialog from '@/components/ui/ConfirmOwnerDialog.vue'
import PasskeyLockoutHint from '@/components/auth/PasskeyLockoutHint.vue'
import DisableTotpDialog from '@/components/ui/DisableTotpDialog.vue'
import PortalSignInDevices from '@/components/portal/PortalSignInDevices.vue'
import passkeyApi from '@/services/passkeyApi'

const authStore = useAuthStore()

/* ---- profile / capabilities ---- */
const passwordChangeAllowed = ref(true)
const isLdap = ref(false)
const isOauth = ref(false)
const totpEnabled = ref(false)
const passkeyEnabled = ref(false)

const externalIdentityNote = computed(() => {
  if (isLdap.value) return tr('Your password is managed by your organization’s directory (LDAP/Active Directory) and cannot be changed here. Please use your directory account to update it.')
  if (isOauth.value) return tr('You sign in with single sign-on (OAuth), so your password is managed by your identity provider and cannot be changed here.')
  return tr('Your password is managed by your identity provider and cannot be changed here.')
})

const chosenLanguage = ref(language())
const languageError = ref('')
const setLanguage = async (value) => {
  languageError.value = ''
  try {
    await apiRequest('/api/v1/user/settings', { method: 'PATCH', body: JSON.stringify({ language: value }) })
    chosenLanguage.value = value
    applyLanguage(value)
  } catch (error) {
    languageError.value = apiErrorText(error) || tr('Failed to save settings. Please try again.')
  }
}

async function loadProfile() {
  try {
    const data = await apiRequest('/api/v1/self/profile')
    const p = data.profile || {}
    passwordChangeAllowed.value = p.password_change_allowed !== false
    isLdap.value = !!p.ldap_source
    isOauth.value = !!p.oauth_linked
    totpEnabled.value = !!p.totp_enabled
    passkeyEnabled.value = !!p.passkey_enabled
  } catch (e) {
    // Without the status the switches below would show "Not set up".
    twoFAError.value = tr('Your security settings could not be loaded: {0}', [apiErrorText(e)])
  }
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
const strengthLabel = computed(() => ['—', tr('Weak'), tr('Fair'), tr('Good'), tr('Strong')][strength.value])

async function changePassword() {
  passwordError.value = ''
  passwordSuccess.value = ''
  if (passwordForm.value.newPassword !== passwordForm.value.confirm) {
    passwordError.value = tr('Passwords do not match')
    return
  }
  changingPassword.value = true
  try {
    const data = await apiRequest('/api/v1/self/password', {
      method: 'PUT',
      data: {
        current_password: passwordForm.value.current,
        new_password: passwordForm.value.newPassword,
      },
    })
    passwordSuccess.value = data?.message || tr('Password changed successfully')
    loadSessions()
    passwordForm.value = { current: '', newPassword: '', confirm: '' }
  } catch (e) {
    passwordError.value = apiErrorText(e)
  } finally { changingPassword.value = false }
}

/* ---- two-factor ---- */
const twoFAError = ref('')
const twoFASuccess = ref('')
const showDisableTotp = ref(false)
const showAddPasskey = ref(false)
const signInDevices = ref(null)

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
  else showDisableTotp.value = true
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
    if (!data.success) throw new Error(data.message || tr('Failed to start setup'))
    totpSetup.value = data
    totpStep.value = 'scan'
  } catch (e) {
    closeTotpModal()
    twoFAError.value = apiErrorText(e)
    await loadProfile()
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
    if (!data.success) throw new Error(data.message || tr('Verification failed'))
    totpEnabled.value = true
    totpStep.value = 'done'
    twoFASuccess.value = tr('Two-factor authentication enabled.')
  } catch (e) {
    totpError.value = apiErrorText(e)
  } finally { totpVerifying.value = false }
}

function onTotpDisabled() {
  totpEnabled.value = false
  twoFASuccess.value = tr('Two-factor authentication disabled.')
}

function closeTotpModal() {
  showTotpModal.value = false
}

function askForPasskey() {
  twoFAError.value = ''
  twoFASuccess.value = ''
  showAddPasskey.value = true
}

async function addPasskey(proof) {
  const res = await passkeyApi.registerPasskey(`Passkey ${showDate(new Date())}`, proof)
  if (res && res.success === false) throw new Error(res.message || tr('Passkey registration failed'))
}

function onPasskeyAdded() {
  passkeyEnabled.value = true
  twoFASuccess.value = tr('Passkey added successfully.')
  signInDevices.value?.loadPasskeys()
}

/* ---- sessions ---- */
const sessions = ref([])
const sessionsError = ref('')

function shortAgent(ua) {
  if (!ua) return tr('Unknown device')
  let browser = tr('Browser')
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
  return os ? tr('{0} on {1}', [browser, os]) : browser
}

async function loadSessions() {
  try {
    const data = await apiRequest('/api/v1/self/sessions')
    sessions.value = data.sessions || []
    sessionsError.value = ''
  } catch (e) { sessionsError.value = apiErrorText(e) }
}

async function revokeSession(id) {
  try {
    await apiRequest(`/api/v1/self/sessions/${id}`, { method: 'DELETE' })
    sessions.value = sessions.value.filter(s => s.id !== id)
  } catch (e) { sessionsError.value = apiErrorText(e) }
}

onMounted(() => {
  loadProfile()
  loadSessions()
})
</script>
