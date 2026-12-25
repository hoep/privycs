<!--
  PortalShell — self-service portal layout (sidebar + header + content slot).
  Scoped entirely under .pf-scope (see self-service-kit.css). Replaces the old
  top-bar PortalSidebar. Used by every /portal page; the page passes its
  breadcrumb label and renders its body in the default slot.

  Only the proven Headless-UI wrappers are used for interactive controls inside
  pages; the shell chrome here is plain semantic markup + the design kit.
-->
<template>
  <div class="pf-scope">
    <!-- SIDEBAR -->
    <aside class="psb">
      <router-link to="/portal" class="psb-brand">
        <img src="/privycs.png" alt="Privycs" />
        <b>Privycs</b><span class="pp">Portal</span>
      </router-link>

      <div class="psb-grp"><span class="sl">//</span> Account</div>
      <nav class="psb-nav">
        <router-link
          v-for="item in navItems" :key="item.to"
          :to="item.to"
          class="pnav"
          :class="{ on: isActive(item) }"
          :aria-label="item.label"
          :title="item.label"
        >
          <span v-html="item.icon" />
          <span>{{ item.label }}</span>
          <span v-if="item.to === '/portal/devices' && deviceCount > 0" class="cnt">{{ deviceCount }}</span>
        </router-link>
      </nav>

      <div class="psb-foot">
        <div class="puser">
          <div class="av">{{ initials }}</div>
          <div class="um">
            <div class="un">{{ displayName }}</div>
            <div class="ue">{{ userEmail }}</div>
          </div>
        </div>
        <button class="psignout" aria-label="Sign Out" @click="logout">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l-5-5 5-5M5 12h12"/></svg>
          <span>Sign Out</span>
        </button>
      </div>
    </aside>

    <!-- MAIN -->
    <div class="pmain">
      <header class="phdr">
        <div class="crumbs">Portal <span class="s">/</span> <b>{{ crumbLabel }}</b></div>
        <div class="phdr-r">
          <span class="pchip"><span class="pdot"></span> Protected</span>
          <button class="pib" type="button" :aria-label="isDark ? 'Switch to light mode' : 'Switch to dark mode'" @click="toggleTheme">
            <svg v-if="isDark" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.9 4.9l1.4 1.4m11.3 11.3l1.4 1.4M2 12h2m16 0h2M6.3 17.7l-1.4 1.4M19.1 4.9l-1.4 1.4"/></svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1111.2 3 7 7 0 0021 12.8z"/></svg>
          </button>
          <router-link to="/portal/security" class="pib" aria-label="Account">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="8" r="4"/><path d="M4 20c0-4 4-6 8-6s8 2 8 6"/></svg>
          </router-link>
        </div>
      </header>

      <main class="pcontent">
        <div class="pwrap">
          <slot />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup>
import { tr } from '@/i18n'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUIThemeStore } from '@/stores/uiTheme'
import { apiRequest } from '@/config/api'

const props = defineProps({
  // Optional explicit breadcrumb; falls back to the route's meta.title.
  crumb: { type: String, default: '' },
})

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const theme = useUIThemeStore()

const navItems = [
  { to: '/portal', label: tr('Dashboard'), exact: true, icon: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 12l9-9 9 9M5 10v10h5v-6h4v6h5V10"/></svg>' },
  { to: '/portal/devices', label: tr('My Devices'), icon: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><rect x="7" y="2.5" width="10" height="19" rx="2.4"/><path d="M11 18h2"/></svg>' },
  { to: '/portal/security', label: tr('Security'), icon: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3l8 3v5c0 5-3.4 8-8 10-4.6-2-8-5-8-10V6z"/><path d="M9 12l2 2 4-4"/></svg>' },
]

function isActive(item) {
  return item.exact ? route.path === item.to : route.path.startsWith(item.to)
}

const crumbLabel = computed(() => props.crumb || route.meta?.title || tr('Dashboard'))

const displayName = computed(() => {
  const u = authStore.user
  const f = u?.firstName || u?.first_name
  const l = u?.lastName || u?.last_name
  if (f || l) return [f, l].filter(Boolean).join(' ')
  return u?.email?.split('@')[0] || tr('User')
})
const userEmail = computed(() => authStore.user?.email || '')
const initials = computed(() => {
  const n = displayName.value.trim()
  const parts = n.split(/\s+/)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return (n.slice(0, 2) || 'U').toUpperCase()
})

const isDark = computed(() => theme.currentMode === 'dark')
function toggleTheme() {
  theme.setMode(isDark.value ? 'light' : 'dark')
}

function logout() {
  authStore.logout()
}

// Device count for the sidebar badge (one lightweight call, real data).
const deviceCount = ref(0)
onMounted(async () => {
  try {
    const data = await apiRequest('/api/v1/self/devices')
    deviceCount.value = (data.devices || []).length
  } catch { deviceCount.value = 0 }
})
</script>
