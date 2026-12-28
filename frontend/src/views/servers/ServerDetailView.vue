<template>
  <div class="min-h-screen cfg-scope">
    <!-- Breadcrumb Navigation -->
    <div class="pt-2">
      <div class="py-4">
        <nav class="flex items-center space-x-2 text-sm">
          <router-link
            to="/sites"
            class="text-text-tertiary hover:text-text-secondary transition-colors"
          >
            Sites
          </router-link>
          <ChevronRightIcon class="h-4 w-4 text-text-tertiary" />
          <span class="text-text font-medium">{{ serverId }}</span>
        </nav>
      </div>
    </div>

    <!-- Agent Header -->
    <div class="ag-id">
      <div class="ag-ic">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="6" rx="2"/><path d="M7 7.5h.01M7 17.5h.01"/></svg>
      </div>
      <div class="ag-meta">
        <span class="k">// SITE · AGENT</span>
        <h1>{{ serverData.agent_hostname || serverId }}</h1>
        <div class="sub">{{ serverId }}</div>
      </div>
      <div class="ag-act">
        <span v-if="serverData.status === 'active'" class="st">Active</span>
        <span v-else style="font-family:var(--mono);font-size:12px;font-weight:600;color:var(--fg-3);text-transform:capitalize">{{ serverData.status || 'Unknown' }}</span>
        <button
          @click="showDecommissionConfirm = true"
          :disabled="actionLoading"
          class="btn btn-ghost btn-sm"
          title="Stop managing this agent and mark it decommissioned"
        >
          Decommission
        </button>
        <button
          @click="showDeleteConfirm = true"
          :disabled="actionLoading"
          class="btn btn-sm"
          style="background:var(--danger-fg);color:#fff"
          title="Permanently delete this agent (blocked while it still owns interfaces)"
        >
          Delete
        </button>
      </div>
    </div>

    <!-- KPI strip -->
    <div v-if="!loading" class="ag-kpis">
      <div class="ag-kpi"><div class="l">Public IPv4</div><div class="v">{{ serverData.public_ipv4 || 'N/A' }}</div></div>
      <div class="ag-kpi"><div class="l">Public IPv6</div><div class="v">{{ serverData.public_ipv6 || 'N/A' }}</div></div>
      <div class="ag-kpi"><div class="l">FQDN</div><div class="v">{{ serverData.public_fqdn || 'N/A' }}</div></div>
      <div class="ag-kpi"><div class="l">Endpoint</div><div class="v" style="text-transform:capitalize">{{ serverData.endpoint_preference || 'auto' }}</div></div>
    </div>

    <!-- Top tabs -->
    <nav class="ag-tabs">
      <router-link
        v-for="tab in tabs"
        :key="tab.id"
        :to="tab.to"
        class="ag-tab"
        :class="{ on: $route.path.startsWith(tab.to) }"
      >
        <component :is="tab.icon" />
        {{ tab.name }}
      </router-link>
    </nav>

    <!-- Tab Content -->
    <div class="py-8">
      <router-view :server-id="serverId" :server-data="serverData" />
    </div>

    <!-- Decommission confirmation -->
    <ConfirmationModal
      :isOpen="showDecommissionConfirm"
      title="Decommission Agent"
      :message="`Stop managing '${serverData.agent_hostname || serverId}': its connection is closed and its credentials are revoked, so it cannot reconnect until it is enrolled again. Its configuration is kept. Remove its interfaces and delete it separately for a full teardown.`"
      confirmText="Decommission"
      cancelText="Cancel"
      variant="danger"
      @confirm="confirmDecommission"
      @cancel="showDecommissionConfirm = false"
    />

    <!-- Delete confirmation -->
    <ConfirmationModal
      :isOpen="showDeleteConfirm"
      title="Delete Agent"
      :message="`Permanently delete '${serverData.agent_hostname || serverId}' and all its config, credentials, and security data. This cannot be undone. The delete is blocked while the agent still owns VPN interfaces.`"
      confirmText="Delete permanently"
      cancelText="Cancel"
      variant="danger"
      @confirm="confirmDelete"
      @cancel="showDeleteConfirm = false"
    />
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ChevronRightIcon,
  Cog6ToothIcon,
  DocumentTextIcon,
  Square3Stack3DIcon,
  MapIcon,
  ArrowUpCircleIcon
} from '@heroicons/vue/24/outline'
import { apiRequest } from '@/config/api.js'
import { useToast } from '@/composables/useToast'
import ConfirmationModal from '@/components/ui/ConfirmationModal.vue'

const route = useRoute()
const router = useRouter()
const { addToast } = useToast()
const serverId = computed(() => route.params.serverId as string)

// Agent lifecycle (decommission / delete) -- destructive admin actions.
const showDecommissionConfirm = ref(false)
const showDeleteConfirm = ref(false)
const actionLoading = ref(false)

const confirmDecommission = async () => {
  showDecommissionConfirm.value = false
  actionLoading.value = true
  try {
    const resp = await apiRequest(`/api/v1/admin/agents/${serverId.value}/decommission`, { method: 'POST' })
    const remaining = resp?.remaining_interfaces
    const total = remaining ? (remaining.wireguard + remaining.openvpn + remaining.ipsec) : 0
    addToast(
      total > 0
        ? tr('Agent decommissioned. It still owns {0} interface(s) -- remove them before deleting.', [total])
        : tr('Agent decommissioned successfully.'),
      'success'
    )
    await loadServerData()
  } catch (err: any) {
    addToast(tr('Failed to decommission agent: {0}', [err?.message || err]), 'error')
  } finally {
    actionLoading.value = false
  }
}

const confirmDelete = async () => {
  showDeleteConfirm.value = false
  actionLoading.value = true
  try {
    await apiRequest(`/api/v1/admin/agents/${serverId.value}`, { method: 'DELETE' })
    addToast(tr('Agent deleted successfully.'), 'success')
    router.push('/sites')
  } catch (err: any) {
    // 409: agent still owns interfaces -> surface the guard message.
    const msg = err?.message || String(err)
    addToast(tr('Failed to delete agent: {0}', [msg]), 'error')
  } finally {
    actionLoading.value = false
  }
}

// Computed: the shell is reused when navigating from one site to another.
const tabs = computed(() => [
  {
    id: 'overview',
    name: tr('Overview'),
    icon: Square3Stack3DIcon,
    to: `/sites/${serverId.value}/overview`
  },
  {
    id: 'config',
    name: tr('Configuration'),
    icon: Cog6ToothIcon,
    to: `/sites/${serverId.value}/config`
  },
  {
    id: 'routing',
    name: tr('Routing'),
    icon: MapIcon,
    to: `/sites/${serverId.value}/routing`
  },
  {
    id: 'updates',
    name: tr('Updates'),
    icon: ArrowUpCircleIcon,
    to: `/sites/${serverId.value}/updates`
  },
  {
    id: 'logs',
    name: tr('Logs'),
    icon: DocumentTextIcon,
    to: `/sites/${serverId.value}/logs`
  }
])

const loading = ref(true)
const serverData = ref({
  agent_id: '',
  agent_hostname: '',
  agent_public_ip: '',
  public_ipv4: '',
  public_ipv6: '',
  public_fqdn: '',
  endpoint_preference: 'auto',
  status: 'unknown'
})

const loadServerData = async () => {
  try {
    loading.value = true
    const response = await apiRequest(`/api/v1/admin/agent/${serverId.value}/config`)
    if (response.agent) {
      serverData.value = response.agent
    }
  } catch (error) {
    console.error('Failed to load server data:', error)
  } finally {
    loading.value = false
  }
}

const handleEndpointConfigUpdate = (event) => {
  if (event.detail.agentId === serverId.value) {
    // Update serverData immediately with the new values
    serverData.value = {
      ...serverData.value,
      public_ipv4: event.detail.public_ipv4,
      public_ipv6: event.detail.public_ipv6,
      public_fqdn: event.detail.public_fqdn,
      endpoint_preference: event.detail.endpoint_preference
    }
  }
}

// Going from /sites/A/... straight to /sites/B/... keeps this component;
// load the new site instead of showing the previous one.
watch(serverId, (next, prev) => {
  if (next && next !== prev) loadServerData()
})

onMounted(() => {
  loadServerData()
  // Listen for endpoint configuration updates
  window.addEventListener('endpoint-config-updated', handleEndpointConfigUpdate)
})

onUnmounted(() => {
  // Cleanup event listener
  window.removeEventListener('endpoint-config-updated', handleEndpointConfigUpdate)
})
</script>
