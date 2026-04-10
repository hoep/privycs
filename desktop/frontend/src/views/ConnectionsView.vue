<template>
  <div class="p-4 overflow-y-auto max-h-[calc(100vh-7rem)]">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-sm font-semibold text-gray-300">Connections</h2>
      <router-link to="/add" class="text-xs text-primary-400 hover:text-primary-300 flex items-center gap-1">
        <PlusIcon class="w-4 h-4" />
        Add
      </router-link>
    </div>

    <div v-if="connections.length === 0" class="text-center mt-12">
      <DocumentTextIcon class="w-12 h-12 mx-auto text-gray-600 mb-3" />
      <p class="text-sm text-gray-400 mb-4">No saved connections</p>
      <router-link to="/add"
        class="btn-primary px-4 py-2 text-xs">
        Import Config
      </router-link>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="conn in connections"
        :key="conn.id"
        class="card p-4 transition-all border-2"
        :class="isActive(conn.id) ? 'border-primary-500/30' : 'border-transparent'"
      >
        <!-- Header: name + status + actions -->
        <div class="flex items-center justify-between mb-2">
          <div class="flex items-center gap-2 min-w-0">
            <div class="w-2 h-2 rounded-full flex-shrink-0"
              :class="isActive(conn.id) && vpn.status?.connected ? 'bg-green-400' : 'bg-gray-600'">
            </div>
            <h3
              v-if="editingId !== conn.id"
              @dblclick="startRename(conn)"
              class="text-sm font-medium text-white truncate cursor-pointer"
              title="Double-click to rename"
            >{{ conn.name }}</h3>
            <input
              v-else
              v-model="editName"
              @blur="saveRename(conn.id)"
              @keyup.enter="saveRename(conn.id)"
              @keyup.escape="editingId = ''"
              class="text-sm font-medium text-white bg-gray-700 border border-primary-500 rounded px-1 py-0 w-full focus:outline-none"
              ref="renameInput"
            />
          </div>
          <div class="flex items-center gap-1.5 flex-shrink-0">
            <button
              @click="startRename(conn)"
              class="p-1 text-gray-500 hover:text-primary-400 transition-colors"
              title="Rename connection"
            >
              <PencilIcon class="w-3.5 h-3.5" />
            </button>
            <!-- Add protocol button -->
            <router-link
              :to="{ path: '/add', query: { connectionId: conn.id } }"
              class="p-1 text-gray-500 hover:text-primary-400 transition-colors"
              title="Add protocol config"
            >
              <PlusIcon class="w-3.5 h-3.5" />
            </router-link>
            <button
              @click="remove(conn.id)"
              class="p-1 text-gray-500 hover:text-red-400 transition-colors"
              title="Delete connection"
            >
              <TrashIcon class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <!-- Protocol badges — click to connect with that protocol -->
        <div class="flex flex-wrap gap-1.5 mb-2">
          <button
            v-for="pc in conn.protocols"
            :key="pc.protocol"
            @click="connectWith(conn.id, pc.protocol)"
            class="group flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-medium transition-all"
            :class="isActiveProtocol(conn.id, pc.protocol)
              ? protocolBadgeActive(pc.protocol)
              : 'bg-gray-700/50 text-gray-500 hover:text-gray-300'"
          >
            <ProtocolIcon :protocol="pc.protocol" size="xs" />
            {{ protocolLabel(pc.protocol) }}
            <span v-if="pc.server_address" class="text-[9px] opacity-60 hidden group-hover:inline">
              {{ pc.server_address }}
            </span>
          </button>
        </div>

        <!-- Active protocol server info -->
        <div v-if="activeConfig(conn)" class="text-[11px] text-gray-500">
          {{ activeConfig(conn)?.server_address || activeConfig(conn)?.filename }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import { useVpnStore } from '@/stores/vpn'
import { ListConnections, ActivateConnection, Connect, DeleteConnection, RenameConnection } from '../../wailsjs/go/main/App'
import ProtocolIcon from '@/components/ProtocolIcon.vue'
import {
  PlusIcon,
  PencilIcon,
  DocumentTextIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'

const vpn = useVpnStore()
const connections = ref<any[]>([])
const editingId = ref('')
const editName = ref('')
const renameInput = ref<HTMLInputElement | null>(null)

async function loadConnections() {
  try {
    connections.value = await ListConnections() || []
  } catch {
    connections.value = []
  }
}

function isActive(id: string): boolean {
  return vpn.status?.connection_id === id
}

function isActiveProtocol(connId: string, protocol: string): boolean {
  return isActive(connId) && vpn.status?.active_protocol === protocol
}

function activeConfig(conn: any): any {
  if (!conn.protocols) return null
  return conn.protocols.find((p: any) => p.protocol === conn.active_protocol) || conn.protocols[0]
}

async function connectWith(connId: string, protocol: string) {
  try {
    await ActivateConnection(connId, protocol)
    await Connect('')
    await vpn.fetchStatus()
    await loadConnections()
  } catch (e: any) {
    console.error('Connect failed:', e)
  }
}

async function remove(id: string) {
  try {
    await DeleteConnection(id)
    await loadConnections()
    await vpn.fetchStatus()
  } catch (e: any) {
    console.error('Delete failed:', e)
  }
}

function protocolLabel(proto: string): string {
  switch (proto) {
    case 'wireguard': return 'WireGuard'
    case 'openvpn': return 'OpenVPN'
    case 'ipsec': return 'IPSec'
    default: return proto
  }
}

async function startRename(conn: any) {
  editingId.value = conn.id
  editName.value = conn.name
  await nextTick()
  if (renameInput.value) {
    renameInput.value.focus()
    renameInput.value.select()
  }
}

async function saveRename(id: string) {
  if (editingId.value !== id) return
  const newName = editName.value.trim()
  if (newName && newName !== '') {
    try {
      await RenameConnection(id, newName)
      await loadConnections()
      await vpn.fetchStatus()
    } catch (e: any) {
      console.error('Rename failed:', e)
    }
  }
  editingId.value = ''
}

function protocolBadgeActive(proto: string): string {
  switch (proto) {
    case 'wireguard': return 'bg-red-900/20 text-red-300 ring-1 ring-red-500/30'
    case 'openvpn': return 'bg-orange-500/20 text-orange-300 ring-1 ring-orange-500/30'
    case 'ipsec': return 'bg-blue-500/20 text-blue-300 ring-1 ring-blue-500/30'
    default: return 'bg-gray-500/20 text-gray-300'
  }
}

onMounted(loadConnections)
</script>
