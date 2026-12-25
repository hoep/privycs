<template>
  <transition name="ub-fade">
    <div v-if="visible" class="ub" role="status">
      <div class="ub-row">
        <span class="ub-badge">Update available</span>
        <span class="ub-main">
          <strong>Privycs {{ release.latestVersion }}</strong>
          <span class="ub-cur">· running {{ release.currentVersion }}</span>
        </span>

        <div class="ub-actions">
          <button class="ub-link" @click="showChanges = !showChanges">
            Changes
            <ChevronDownIcon class="ub-chev" :class="{ open: showChanges }" />
          </button>
          <button class="ub-link" @click="showCommand = !showCommand">Update command</button>
          <button class="ub-x" aria-label="Dismiss" @click="dismiss">
            <XMarkIcon class="ub-xi" />
          </button>
        </div>
      </div>

      <div v-if="showChanges && notes.length" class="ub-panel">
        <ul class="ub-notes">
          <li v-for="(n, i) in notes" :key="i">{{ n }}</li>
        </ul>
      </div>

      <div v-if="showCommand" class="ub-panel">
        <div class="ub-cmd">
          <code>{{ updateCommand }}</code>
          <button class="ub-copy" @click="copyCommand">{{ copied ? 'Copied' : 'Copy' }}</button>
        </div>
        <p class="ub-hint">Run on the server that hosts Privycs.</p>
      </div>
    </div>
  </transition>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, computed, onMounted, watch } from 'vue'
import { XMarkIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const release = ref(null)
const dismissed = ref(false)
const showChanges = ref(false)
const showCommand = ref(false)
const copied = ref(false)

const visible = computed(() => !!release.value?.available && !dismissed.value)

// Flatten the changelog notes (newest entry first, already ordered by the gateway).
const notes = computed(() => {
  const changes = release.value?.changes || []
  return changes.flatMap((c) => c.notes || [])
})

// Public update path: update.sh and every artifact come from the latest
// GitHub release, no download token needed (update.sh without --token).
const updateCommand = computed(() =>
  tr('curl -fsSL https://github.com/hoep/privycs/releases/latest/download/update.sh | sudo bash')
)

const dismissKey = computed(() => `privycs_update_dismissed_${release.value?.latestVersion || ''}`)

function dismiss() {
  dismissed.value = true
  try {
    localStorage.setItem(dismissKey.value, '1')
  } catch (e) {
    /* ignore storage failures */
  }
}

async function copyCommand() {
  const text = updateCommand.value
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
    } else {
      const ta = document.createElement('textarea')
      ta.value = text
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    copied.value = true
    setTimeout(() => (copied.value = false), 1500)
  } catch (e) {
    /* clipboard unavailable -- the command stays selectable */
  }
}

async function checkReleaseUpdate() {
  try {
    const r = await apiRequest('/api/v1/system/release-update', { method: 'GET' })
    if (r?.available) {
      // Honour a per-version dismissal: a NEW version re-shows the banner.
      let wasDismissed = false
      try {
        wasDismissed = localStorage.getItem(`privycs_update_dismissed_${r.latestVersion}`) === '1'
      } catch (e) {
        /* ignore */
      }
      dismissed.value = wasDismissed
      release.value = r
    }
  } catch (e) {
    // 403 for non-admins / network errors -> simply show nothing.
  }
}

// The endpoint is admin-only (RequireAdmin). Firing it before auth is established
// (component mounts in the shell right after login) returned a 401 that surfaced
// as a console error. Only check once authenticated -- and if auth arrives after
// mount, watch for it so the banner still appears on the first load.
onMounted(() => {
  if (authStore.isAuthenticated) {
    checkReleaseUpdate()
    return
  }
  const stop = watch(
    () => authStore.isAuthenticated,
    (ok) => {
      if (ok) {
        stop()
        checkReleaseUpdate()
      }
    }
  )
})
</script>

<style scoped>
/* Alert (amber) treatment -- matches the app-wide --warn-fg / rgba(245,158,11) palette. */
.ub {
  border-bottom: 1px solid rgba(245, 158, 11, 0.3);
  background: rgba(245, 158, 11, 0.08);
  border-left: 3px solid var(--warn-fg, #f59e0b);
  font-size: 0.8125rem;
}
.ub-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.5rem 1.5rem;
}
.ub-badge {
  flex: 0 0 auto;
  color: var(--warn-fg, #f59e0b);
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(245, 158, 11, 0.32);
  border-radius: 9999px;
  padding: 0.12rem 0.6rem;
  font-size: 0.7rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.03em;
}
.ub-main {
  color: var(--fg);
}
.ub-main strong {
  font-weight: 600;
}
.ub-cur {
  color: var(--fg-2);
  margin-left: 0.25rem;
}
.ub-actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.ub-link {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.2rem 0.5rem;
  border-radius: 0.375rem;
  color: var(--warn-fg, #f59e0b);
  font-weight: 500;
}
.ub-link:hover {
  background: rgba(245, 158, 11, 0.12);
}
.ub-chev {
  width: 14px;
  height: 14px;
  transition: transform 0.15s ease;
}
.ub-chev.open {
  transform: rotate(180deg);
}
.ub-x {
  display: inline-flex;
  padding: 0.25rem;
  border-radius: 0.375rem;
  color: var(--fg-2);
}
.ub-x:hover {
  background: rgba(245, 158, 11, 0.12);
  color: var(--warn-fg, #f59e0b);
}
.ub-xi {
  width: 16px;
  height: 16px;
}
.ub-panel {
  padding: 0.25rem 1.5rem 0.75rem 1.5rem;
  border-top: 1px dashed rgba(245, 158, 11, 0.3);
}
.ub-notes {
  margin: 0.5rem 0 0;
  padding-left: 1.1rem;
  list-style: disc;
  color: var(--fg-2);
}
.ub-notes li {
  margin: 0.15rem 0;
}
.ub-cmd {
  margin-top: 0.5rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: var(--surface-2);
  border: 1px solid var(--line);
  border-radius: 0.375rem;
  padding: 0.4rem 0.6rem;
}
.ub-cmd code {
  font-family: var(--mono);
  font-size: 0.75rem;
  color: var(--fg);
  overflow-x: auto;
  white-space: nowrap;
  flex: 1 1 auto;
}
.ub-copy {
  flex: 0 0 auto;
  padding: 0.2rem 0.55rem;
  border-radius: 0.375rem;
  font-size: 0.75rem;
  font-weight: 500;
  color: var(--warn-fg, #f59e0b);
  border: 1px solid rgba(245, 158, 11, 0.32);
}
.ub-copy:hover {
  background: rgba(245, 158, 11, 0.12);
}
.ub-hint {
  margin: 0.4rem 0 0;
  font-size: 0.7rem;
  color: var(--fg-2);
}
.ub-fade-enter-active,
.ub-fade-leave-active {
  transition: opacity 0.2s ease;
}
.ub-fade-enter-from,
.ub-fade-leave-to {
  opacity: 0;
}
</style>
