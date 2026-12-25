<template>
  <PortalShell crumb="Dashboard">
    <span class="pk">[ Account Overview ]</span>
    <h1 class="ph1">Welcome back, {{ firstName }}</h1>
    <p class="ph1-sub">Manage your VPN devices, sessions and security settings.</p>

    <div v-if="loadError" class="pnote err" style="margin-top:18px">Some information could not be loaded: {{ loadError }}</div>

    <!-- Stat cards -->
    <div class="pstats">
      <div class="pstat">
        <div class="top">
          <span class="l">Connected Now</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M5 12.5a10 10 0 0 1 14 0M8 15.5a6 6 0 0 1 8 0M2 9.5a14 14 0 0 1 20 0"/><circle cx="12" cy="18.5" r="1" fill="currentColor"/></svg></span>
        </div>
        <div class="v teal">{{ devices ? connectedCount : '–' }}</div>
        <div class="acc"></div>
      </div>
      <div class="pstat">
        <div class="top">
          <span class="l">Total Devices</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/></svg></span>
        </div>
        <div class="v">{{ devices ? devices.length : '–' }}</div>
        <div class="acc"></div>
      </div>
      <div class="pstat">
        <div class="top">
          <span class="l">Active Sessions</span>
          <span class="mk"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg></span>
        </div>
        <div class="v">{{ sessions ? sessions.length : '–' }}</div>
        <div class="acc"></div>
      </div>
    </div>

    <!-- Quick actions -->
    <div class="pquick">
      <router-link to="/portal/devices" class="pqc">
        <span class="qi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/><path d="M11 18h2"/></svg></span>
        <div><b>My Devices</b><span>View &amp; manage your VPN connections</span></div>
        <span class="ar"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg></span>
      </router-link>
      <router-link to="/portal/security" class="pqc">
        <span class="qi"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg></span>
        <div><b>Security</b><span>Password, passkeys &amp; sessions</span></div>
        <span class="ar"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M9 6l6 6-6 6"/></svg></span>
      </router-link>
    </div>

    <!-- Recent activity (real, from /self/activity) -->
    <div class="pseclabel">Recent Activity</div>
    <div v-if="activity.length === 0" class="pempty" style="padding:32px 20px">
      <span>{{ loadError ? 'Recent activity is not available.' : 'No recent activity yet.' }}</span>
    </div>
    <div v-else class="pcard wide" style="margin:0">
      <div class="pcard-b" style="padding:6px 22px">
        <div v-for="(a, i) in activity" :key="i" class="psess">
          <span class="si" :style="{ color: a.success ? 'var(--ok-fg)' : 'var(--warn-fg)' }">
            <svg v-if="a.success" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M5 12l5 5L20 7"/></svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9"><path d="M12 8v5M12 16h.01M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z"/></svg>
          </span>
          <div class="sm">
            <b>{{ actionLabel(a) }}</b>
            <div class="meta">{{ a.ip_address || '—' }}</div>
          </div>
          <span class="ts">{{ relTime(a.created_at) }}</span>
        </div>
      </div>
    </div>
  </PortalShell>
</template>

<script setup>
import { tr } from '@/i18n'
import { showDate } from '@/utils/dateTime'
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'
import PortalShell from '@/components/layout/PortalShell.vue'

const authStore = useAuthStore()
// null: not (yet) loaded
const devices = ref(null)
const sessions = ref(null)
const activity = ref([])
const loadError = ref('')

const firstName = computed(() => {
  const u = authStore.user
  return u?.firstName || u?.first_name || u?.email?.split('@')[0] || 'there'
})
const connectedCount = computed(() => (devices.value || []).filter(d => d.is_connected).length)

// Map raw auth-audit action keys to human labels.
const ACTION_LABELS = {
  login: tr('Signed in'),
  failed_login: tr('Failed sign-in attempt'),
  logout: tr('Signed out'),
  password_change: tr('Password changed'),
  token_refresh: tr('Session refreshed'),
  mfa_verified: tr('Two-factor verified'),
  mfa_login: tr('Signed in with two-factor code'),
  device_removed: tr('Device removed'),
}
function actionLabel(a) {
  return ACTION_LABELS[a.action] || (a.action || tr('Activity')).replace(/_/g, ' ')
}

function relTime(ts) {
  if (!ts) return ''
  const t = new Date(ts).getTime()
  if (Number.isNaN(t)) return ''
  const s = Math.floor((Date.now() - t) / 1000)
  if (s < 60) return tr('now')
  if (s < 3600) return tr('{0}m ago', [Math.floor(s / 60)])
  if (s < 86400) return tr('{0}h ago', [Math.floor(s / 3600)])
  if (s < 604800) return tr('{0}d ago', [Math.floor(s / 86400)])
  return showDate(ts)
}

const load = (what) => apiRequest(`/api/v1/self/${what}`)
  .then(data => data[what] || [])
  .catch(e => { loadError.value = apiErrorText(e); return null })

onMounted(async () => {
  const [devData, sessData, actData] = await Promise.all([load('devices'), load('sessions'), load('activity')])
  devices.value = devData
  sessions.value = sessData
  activity.value = actData || []
})
</script>
