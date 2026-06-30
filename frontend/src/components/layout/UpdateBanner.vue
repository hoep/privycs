<template>
  <transition name="ub-fade">
    <div v-if="visible" class="ub" role="status">
      <div class="ub-row">
        <span class="ub-dot" aria-hidden="true"></span>
        <span class="ub-main">
          <strong>Privycs {{ release.latestVersion }}</strong> verfügbar
          <span class="ub-cur">· läuft {{ release.currentVersion }}</span>
        </span>

        <div class="ub-actions">
          <button class="ub-link" @click="showChanges = !showChanges">
            Änderungen
            <ChevronDownIcon class="ub-chev" :class="{ open: showChanges }" />
          </button>
          <button class="ub-link" @click="showCommand = !showCommand">Update-Befehl</button>
          <button class="ub-x" aria-label="Hinweis ausblenden" @click="dismiss">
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
          <button class="ub-copy" @click="copyCommand">{{ copied ? 'Kopiert' : 'Kopieren' }}</button>
        </div>
        <p class="ub-hint">Ersetze YOUR_DOWNLOAD_TOKEN durch dein Download-Token.</p>
      </div>
    </div>
  </transition>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { XMarkIcon, ChevronDownIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'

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

const updateCommand = computed(() => {
  const host = typeof window !== 'undefined' ? window.location.host : 'your-server'
  return `curl -fsSL -u 'dl:YOUR_DOWNLOAD_TOKEN' https://${host}/downloads/update.sh | sudo bash -s -- --token YOUR_DOWNLOAD_TOKEN`
})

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

onMounted(async () => {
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
})
</script>

<style scoped>
.ub {
  border-bottom: 1px solid var(--color-border, #e5e7eb);
  background: var(--color-surface-secondary, #f8fafc);
  border-left: 3px solid var(--color-primary, #6366f1);
  font-size: 0.8125rem;
}
.ub-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.5rem 1.5rem;
}
.ub-dot {
  width: 8px;
  height: 8px;
  border-radius: 9999px;
  background: var(--color-primary, #6366f1);
  flex: 0 0 auto;
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-primary, #6366f1) 20%, transparent);
}
.ub-main {
  color: var(--color-text-primary, #111827);
}
.ub-main strong {
  font-weight: 600;
}
.ub-cur {
  color: var(--color-text-secondary, #6b7280);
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
  color: var(--color-primary, #6366f1);
  font-weight: 500;
}
.ub-link:hover {
  background: color-mix(in srgb, var(--color-primary, #6366f1) 10%, transparent);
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
  color: var(--color-text-secondary, #6b7280);
}
.ub-x:hover {
  background: var(--color-surface, #fff);
}
.ub-xi {
  width: 16px;
  height: 16px;
}
.ub-panel {
  padding: 0.25rem 1.5rem 0.75rem 1.5rem;
  border-top: 1px dashed var(--color-border, #e5e7eb);
}
.ub-notes {
  margin: 0.5rem 0 0;
  padding-left: 1.1rem;
  list-style: disc;
  color: var(--color-text-secondary, #6b7280);
}
.ub-notes li {
  margin: 0.15rem 0;
}
.ub-cmd {
  margin-top: 0.5rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  background: var(--color-surface, #fff);
  border: 1px solid var(--color-border, #e5e7eb);
  border-radius: 0.375rem;
  padding: 0.4rem 0.6rem;
}
.ub-cmd code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.75rem;
  color: var(--color-text-primary, #111827);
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
  color: var(--color-primary, #6366f1);
  border: 1px solid var(--color-border, #e5e7eb);
}
.ub-copy:hover {
  background: color-mix(in srgb, var(--color-primary, #6366f1) 10%, transparent);
}
.ub-hint {
  margin: 0.4rem 0 0;
  font-size: 0.7rem;
  color: var(--color-text-secondary, #6b7280);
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
