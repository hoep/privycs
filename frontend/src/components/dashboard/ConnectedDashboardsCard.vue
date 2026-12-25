<template>
  <div class="panel">
    <div class="ph">
      <span class="hl"><span class="gi"><ComputerDesktopIcon /></span> Connected Dashboards</span>
      <button class="btn btn-ghost btn-sm" :disabled="isLoading" title="Refresh" @click="load">
        <ArrowPathIcon :class="{ 'animate-spin': isLoading }" style="width:14px;height:14px" />
      </button>
    </div>

    <div class="pb" style="padding-top:6px">
      <!-- Summary -->
      <div class="dc-sum">
        <div class="dc-stat"><div class="l">Connected</div><div class="v">{{ count }}</div></div>
        <div class="dc-stat"><div class="l">Authenticated</div><div class="v ok">{{ authenticated }}</div></div>
        <div class="dc-stat"><div class="l">Anonymous</div><div class="v" :class="{ warn: (count - authenticated) > 0 }">{{ count - authenticated }}</div></div>
      </div>

      <!-- Client list -->
      <div v-if="error" class="empty"><p>{{ error }}</p></div>
      <div v-else-if="!clients.length && !isLoading" class="empty">
        <p>No dashboard sessions connected.</p>
      </div>
      <div v-else class="dc-list">
        <div v-for="(c, i) in clients" :key="i" class="dc-row" :class="{ anon: !c.authenticated }">
          <span class="ei" :class="c.authenticated ? 'ok' : 'warn'">
            <component :is="c.authenticated ? LockClosedIcon : LockOpenIcon" />
          </span>
          <div class="eb">
            <div class="et">{{ c.authenticated ? c.email : 'Unauthenticated (no live updates)' }}</div>
            <div class="em">{{ formatIP(c.ip) }}</div>
          </div>
          <span class="when">{{ relativeSince(c.connected_since) }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '@/config/api.js'
import { formatIP } from '@/utils/ipFormat.js'
import { ComputerDesktopIcon, ArrowPathIcon, LockClosedIcon, LockOpenIcon } from '@heroicons/vue/24/outline'

const clients = ref([])
const count = ref(0)
const authenticated = ref(0)
const isLoading = ref(false)
const error = ref('')

const load = async () => {
  isLoading.value = true
  error.value = ''
  try {
    const res = await apiRequest('/api/v1/admin/dashboard-clients')
    clients.value = res.clients || []
    count.value = res.count || 0
    authenticated.value = res.authenticated || 0
  } catch (e) {
    error.value = tr('Could not load connected dashboards.')
  } finally {
    isLoading.value = false
  }
}

// Human-readable "connected N ago" from an RFC3339 timestamp.
const relativeSince = (ts) => {
  if (!ts) return ''
  const then = new Date(ts).getTime()
  if (Number.isNaN(then)) return ''
  const secs = Math.max(0, Math.floor((Date.now() - then) / 1000))
  if (secs < 60) return `${secs}s`
  const mins = Math.floor(secs / 60)
  if (mins < 60) return `${mins}m`
  const hrs = Math.floor(mins / 60)
  if (hrs < 24) return `${hrs}h`
  return `${Math.floor(hrs / 24)}d`
}

let timer = null
onMounted(() => {
  load()
  timer = setInterval(load, 15000)
})
onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.dc-sum {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}
.dc-stat {
  flex: 1;
  border: 1px solid var(--line, #26304a);
  border-radius: 8px;
  padding: 8px 10px;
  background: var(--card, transparent);
}
.dc-stat .l {
  font-size: 11px;
  color: var(--fg-3, #7a8699);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.dc-stat .v {
  font-family: var(--mono, monospace);
  font-size: 20px;
  font-weight: 700;
}
.dc-stat .v.ok {
  color: var(--teal, #34d399);
}
.dc-stat .v.warn {
  color: var(--warn, #f59e0b);
}
.dc-list {
  max-height: 18rem;
  overflow-y: auto;
}
.dc-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 2px;
  border-bottom: 1px solid var(--line, #1c2438);
}
.dc-row.anon {
  opacity: 0.7;
}
.dc-row .ei {
  width: 26px;
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  flex: 0 0 auto;
}
.dc-row .ei.ok {
  color: var(--teal, #34d399);
}
.dc-row .ei.warn {
  color: var(--warn, #f59e0b);
}
.dc-row .ei svg {
  width: 15px;
  height: 15px;
}
.dc-row .eb {
  flex: 1;
  min-width: 0;
}
.dc-row .et {
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.dc-row .em {
  font-family: var(--mono, monospace);
  font-size: 11px;
  color: var(--fg-3, #7a8699);
}
.dc-row .when {
  font-family: var(--mono, monospace);
  font-size: 11px;
  color: var(--fg-3, #7a8699);
  flex: 0 0 auto;
}
</style>
