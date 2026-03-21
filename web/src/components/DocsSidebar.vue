<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { getGuideType, getNavForGuide } from '../docs.js'
import {
  BookOpenIcon,
  RocketLaunchIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  UserGroupIcon,
  ChartBarIcon,
  Cog6ToothIcon,
  WifiIcon,
  EyeSlashIcon,
  CpuChipIcon,
  ServerIcon,
  CommandLineIcon,
  CircleStackIcon,
  CodeBracketIcon,
  DevicePhoneMobileIcon,
  LockClosedIcon,
  KeyIcon,
  WrenchScrewdriverIcon,
} from '@heroicons/vue/24/outline'

const props = defineProps({
  mobile: { type: Boolean, default: false }
})

const emit = defineEmits(['navigate'])
const route = useRoute()

const currentSlug = computed(() => route.params.slug || 'overview')
const currentGuide = computed(() => getGuideType(currentSlug.value))
const navSections = computed(() => getNavForGuide(currentGuide.value))

const groupIcons = {
  'Getting Started': RocketLaunchIcon,
  'VPN Configuration': WifiIcon,
  'Privacy & Overlay': EyeSlashIcon,
  'Security & Compliance': ShieldCheckIcon,
  'Network & Connectivity': GlobeAltIcon,
  'Users & Access': UserGroupIcon,
  'Monitoring': ChartBarIcon,
  'Administration': Cog6ToothIcon,
  'Architecture': CpuChipIcon,
  'API Reference': CodeBracketIcon,
  'WebSocket Protocol': CommandLineIcon,
  'Privycs Connect': DevicePhoneMobileIcon,
  'Frontend': BookOpenIcon,
  'Database': CircleStackIcon,
  'VPN Management': WifiIcon,
  'Security': LockClosedIcon,
  'Infrastructure': WrenchScrewdriverIcon,
  'Authentication': KeyIcon,
}

function handleClick() {
  if (props.mobile) {
    emit('navigate')
  }
}
</script>

<template>
  <nav class="py-4 px-3 space-y-6">
    <div v-for="group in navSections" :key="group.title">
      <div class="flex items-center gap-2 px-3 mb-2">
        <component
          :is="groupIcons[group.title] || BookOpenIcon"
          class="w-4 h-4 text-text-tertiary flex-shrink-0"
        />
        <span class="text-xs font-semibold uppercase tracking-wider text-text-tertiary">
          {{ group.title }}
        </span>
      </div>
      <ul class="space-y-0.5">
        <li v-for="item in group.items" :key="item.slug">
          <router-link
            :to="'/docs/' + item.slug"
            @click="handleClick"
            class="block px-3 py-2 rounded-lg text-sm transition-colors"
            :class="[
              currentSlug === item.slug
                ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400 font-medium'
                : 'text-text-secondary hover:bg-surface-hover hover:text-text'
            ]"
          >
            {{ item.title }}
          </router-link>
        </li>
      </ul>
    </div>
  </nav>
</template>
