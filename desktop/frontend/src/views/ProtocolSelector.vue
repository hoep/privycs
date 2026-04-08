<template>
  <div class="p-4 overflow-y-auto max-h-[calc(100vh-7rem)]">
    <div class="flex items-center gap-2 mb-4">
      <button @click="$router.back()" class="text-gray-400 hover:text-white">
        <ArrowLeftIcon class="w-5 h-5" />
      </button>
      <h2 class="text-sm font-semibold text-gray-300">Select Protocol</h2>
    </div>

    <div class="space-y-3">
      <button
        v-for="proto in protocols"
        :key="proto.name"
        @click="selectProtocol(proto.name)"
        :disabled="!proto.available"
        class="w-full text-left bg-gray-800/50 rounded-xl p-4 transition-all border-2"
        :class="[
          vpn.status?.active_protocol === proto.name
            ? 'border-primary-500/50 bg-primary-500/5'
            : proto.available
              ? 'border-transparent hover:border-gray-600'
              : 'border-transparent opacity-40 cursor-not-allowed'
        ]"
      >
        <div class="flex items-start justify-between">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 rounded-lg flex items-center justify-center" :class="proto.iconBg">
              <component :is="proto.icon" class="w-5 h-5" :class="proto.iconColor" />
            </div>
            <div>
              <h3 class="text-sm font-semibold text-white">{{ proto.displayName }}</h3>
              <p class="text-xs text-gray-400 mt-0.5">{{ proto.description }}</p>
            </div>
          </div>
          <div v-if="vpn.status?.active_protocol === proto.name" class="mt-1">
            <CheckCircleIcon class="w-5 h-5 text-primary-400" />
          </div>
        </div>
        <div class="mt-2 flex items-center gap-2 ml-[52px]">
          <span class="text-[10px] font-medium px-1.5 py-0.5 rounded"
            :class="proto.available ? 'bg-green-500/20 text-green-400' : 'bg-red-500/20 text-red-400'">
            {{ proto.available ? 'Available' : 'Not Installed' }}
          </span>
          <span class="text-[10px] text-gray-500">{{ proto.transport }}</span>
        </div>
      </button>
    </div>

    <p v-if="vpn.status?.connected" class="mt-4 text-xs text-gray-500 text-center">
      Switching protocol will disconnect the current session
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, markRaw } from 'vue'
import { useRouter } from 'vue-router'
import { useVpnStore } from '@/stores/vpn'
import {
  ArrowLeftIcon,
  ShieldCheckIcon,
  LockClosedIcon,
  GlobeAltIcon,
  CheckCircleIcon,
} from '@heroicons/vue/24/outline'

const router = useRouter()
const vpn = useVpnStore()

const protocols = computed(() => {
  const available = vpn.protocols || []
  const availableMap = new Map(available.map((p: any) => [p.name, p.available]))

  return [
    {
      name: 'wireguard',
      displayName: 'WireGuard',
      description: 'Fast, modern VPN with state-of-the-art cryptography',
      transport: 'UDP 51820',
      available: availableMap.get('wireguard') ?? false,
      icon: markRaw(ShieldCheckIcon),
      iconBg: 'bg-purple-500/20',
      iconColor: 'text-purple-400',
    },
    {
      name: 'openvpn',
      displayName: 'OpenVPN',
      description: 'Flexible protocol with TCP/UDP, works behind firewalls',
      transport: 'UDP/TCP 1194',
      available: availableMap.get('openvpn') ?? false,
      icon: markRaw(LockClosedIcon),
      iconBg: 'bg-orange-500/20',
      iconColor: 'text-orange-400',
    },
    {
      name: 'ipsec',
      displayName: 'IPSec / IKEv2',
      description: 'Native OS support, enterprise standard protocol',
      transport: 'UDP 500/4500',
      available: availableMap.get('ipsec') ?? false,
      icon: markRaw(GlobeAltIcon),
      iconBg: 'bg-blue-500/20',
      iconColor: 'text-blue-400',
    },
  ]
})

async function selectProtocol(name: string) {
  await vpn.switchProtocol(name)
  router.push('/connection')
}
</script>
