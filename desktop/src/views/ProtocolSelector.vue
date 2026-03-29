<template>
  <div class="p-4">
    <h2 class="text-sm font-semibold text-gray-300 mb-4">VPN Protocol</h2>

    <div class="space-y-3">
      <button v-for="proto in protocols" :key="proto.id"
        @click="selectProtocol(proto.id)"
        :disabled="!proto.available"
        class="w-full p-4 rounded-xl border transition-all text-left"
        :class="[
          activeProtocol === proto.id ? 'border-primary-500/50 bg-primary-500/5' : 'border-gray-700/50 bg-gray-800/50',
          !proto.available ? 'opacity-40 cursor-not-allowed' : 'hover:bg-gray-800 cursor-pointer'
        ]">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-lg flex items-center justify-center" :class="proto.bgColor">
            <span class="text-sm font-bold" :class="proto.textColor">{{ proto.icon }}</span>
          </div>
          <div class="flex-1">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-white">{{ proto.name }}</span>
              <span v-if="activeProtocol === proto.id" class="px-1.5 py-0.5 rounded text-[9px] font-medium bg-primary-500/20 text-primary-300">Active</span>
              <span v-if="!proto.available" class="px-1.5 py-0.5 rounded text-[9px] font-medium bg-gray-700 text-gray-500">Not Available</span>
            </div>
            <p class="text-xs text-gray-500 mt-0.5">{{ proto.description }}</p>
          </div>
          <div v-if="activeProtocol === proto.id" class="w-5 h-5 rounded-full bg-primary-500 flex items-center justify-center">
            <svg class="w-3 h-3 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3">
              <path stroke-linecap="round" stroke-linejoin="round" d="M5 13l4 4L19 7" />
            </svg>
          </div>
        </div>

        <!-- Protocol details -->
        <div v-if="activeProtocol === proto.id" class="mt-3 pt-3 border-t border-gray-700/50 grid grid-cols-3 gap-3">
          <div class="text-center">
            <div class="text-xs text-gray-500">Speed</div>
            <div class="text-xs font-semibold" :class="proto.speedColor">{{ proto.speed }}</div>
          </div>
          <div class="text-center">
            <div class="text-xs text-gray-500">Security</div>
            <div class="text-xs font-semibold text-green-400">{{ proto.security }}</div>
          </div>
          <div class="text-center">
            <div class="text-xs text-gray-500">Stealth</div>
            <div class="text-xs font-semibold" :class="proto.stealthColor">{{ proto.stealth }}</div>
          </div>
        </div>
      </button>
    </div>

    <p v-if="error" class="mt-4 text-xs text-red-400 text-center">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { daemon, type DaemonStatus } from '@/services/daemon'

const props = defineProps<{ status: DaemonStatus | null }>()
const emit = defineEmits(['refresh'])
const error = ref('')

const activeProtocol = computed(() => props.status?.active_protocol || 'wireguard')
const availableProtocols = computed(() => props.status?.available_protocols || ['wireguard'])

const protocols = computed(() => [
  {
    id: 'wireguard',
    name: 'WireGuard',
    icon: 'WG',
    description: 'Modern, fast, and lightweight. Best for most users.',
    bgColor: 'bg-purple-500/20',
    textColor: 'text-purple-300',
    speed: 'Fastest',
    speedColor: 'text-green-400',
    security: 'High',
    stealth: 'Medium',
    stealthColor: 'text-yellow-400',
    available: availableProtocols.value.includes('wireguard'),
  },
  {
    id: 'openvpn',
    name: 'OpenVPN',
    icon: 'OV',
    description: 'Battle-tested and highly configurable. TCP mode for restrictive networks.',
    bgColor: 'bg-orange-500/20',
    textColor: 'text-orange-300',
    speed: 'Good',
    speedColor: 'text-yellow-400',
    security: 'High',
    stealth: 'High',
    stealthColor: 'text-green-400',
    available: availableProtocols.value.includes('openvpn'),
  },
  {
    id: 'ipsec',
    name: 'IKEv2/IPSec',
    icon: 'IK',
    description: 'Native OS support. Best for mobile with seamless reconnection.',
    bgColor: 'bg-blue-500/20',
    textColor: 'text-blue-300',
    speed: 'Fast',
    speedColor: 'text-green-400',
    security: 'Highest',
    stealth: 'Low',
    stealthColor: 'text-red-400',
    available: availableProtocols.value.includes('ipsec'),
  },
])

async function selectProtocol(protocol: string) {
  if (protocol === activeProtocol.value) return
  error.value = ''

  try {
    await daemon.setProtocol(protocol)
    emit('refresh')
  } catch (e: any) {
    error.value = e?.message || 'Failed to switch protocol'
  }
}
</script>
