<template>
  <div class="panel" style="position:relative">
    <div class="ph">
      <span class="hl">
        <span class="gi"><ShieldExclamationIcon /></span> Routing Delivery
      </span>
      <span v-if="!loading && total > 0" class="ri-badge">{{ total }}</span>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-12">
      <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-r-transparent"></div>
    </div>

    <div v-else-if="loadError && !intents.length" class="empty">
      <h3>Delivery state unknown</h3>
      <p>{{ loadError }}</p>
    </div>

    <div v-else v-scroll-hint class="pb" style="overflow-y:auto;max-height:300px">
      <template v-if="intents.length">
        <div v-for="it in intents" :key="`${it.agent_id}-${it.protocol}-${it.client_id}-${it.command}`" class="ri-row">
          <div class="r1">
            <!-- Teal while the agent is offline: the debt settles by itself on
                 reconnect. Amber once the agent IS online, because then delivery
                 is genuinely stuck rather than merely waiting. -->
            <span class="cdot" :style="{ background: it.agent_online ? 'var(--warn-fg)' : 'var(--teal)' }"></span>
            <span class="who">{{ it.protocol }} #{{ it.client_id }}</span>
            <span class="age">{{ relativeAge(it.desired_at) }}</span>
          </div>
          <div class="meta">
            <span class="truncate">{{ it.agent_id }}</span>
            <span>{{ it.agent_online ? `${it.attempts} attempt${it.attempts === 1 ? '' : 's'}` : 'agent offline' }}</span>
          </div>
          <div v-if="it.last_error" class="err" :title="it.last_error">{{ it.last_error }}</div>
        </div>

        <p v-if="total > intents.length" class="ri-more">
          {{ total - intents.length }} more not shown
        </p>
      </template>

      <div v-else class="empty">
        <div class="ic">
          <CheckCircleIcon />
        </div>
        <h3>All rules delivered</h3>
        <p>Every connected client has the routing it was promised</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { ShieldExclamationIcon, CheckCircleIcon } from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'

// Clients whose routing or access rules were recorded as owed but never
// confirmed by their agent. An empty card is the normal state; anything listed
// here is a client running without rules the rest of the UI shows as applied.

const loading = ref(true)
const loadError = ref('')
const total = ref(0)
const intents = ref([])
let timer = null

const relativeAge = (iso) => {
  const then = new Date(iso).getTime()
  if (Number.isNaN(then)) return ''
  const mins = Math.max(0, Math.floor((Date.now() - then) / 60000))
  if (mins < 60) return `${mins}m`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}h`
  return `${Math.floor(hours / 24)}d`
}

const load = async () => {
  try {
    const resp = await apiRequest('/api/v1/routing-intents/outstanding')
    total.value = resp?.total || 0
    intents.value = resp?.intents || []
    loadError.value = ''
  } catch (error) {
    loadError.value = apiErrorText(error)
    // A failed poll leaves the previous view in place rather than flashing an
    // empty "all delivered" card, which would read as good news.
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = setInterval(load, 30000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.ri-badge {
  margin-left: auto;
  font-family: var(--mono);
  font-size: 11px;
  font-weight: 700;
  color: var(--ink-2);
  background: var(--warn-fg);
  border-radius: 999px;
  padding: 2px 8px;
}

.ri-row {
  padding: 10px 0;
  border-bottom: 1px solid var(--line);
}
.ri-row:last-of-type { border-bottom: 0; }

.ri-row .r1 {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ri-row .cdot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  flex: none;
}
.ri-row .who {
  font-size: 13px;
  font-weight: 600;
  color: var(--fg);
}
.ri-row .age {
  margin-left: auto;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
}
.ri-row .meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 4px;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
}
.ri-row .err {
  margin-top: 4px;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--warn-fg);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ri-more {
  margin-top: 10px;
  font-family: var(--mono);
  font-size: 11px;
  color: var(--fg-4);
  text-align: center;
}
</style>
