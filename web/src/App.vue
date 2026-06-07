<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useHead } from '@unhead/vue'
import { SunIcon, MoonIcon, Bars3Icon, XMarkIcon } from '@heroicons/vue/24/outline'
import { BookOpenIcon, CodeBracketIcon, CommandLineIcon, GlobeAltIcon, CurrencyEuroIcon } from '@heroicons/vue/24/outline'
import { getGuideType } from './docs.js'
import { headForPath } from './seo.js'
import SiteFooter from './components/SiteFooter.vue'

const route = useRoute()

// Per-route <head>. App.vue is the layout for every route, so its
// setup runs once per route during vite-ssg prerender with that
// route active — @unhead/vue therefore writes correct, static
// title / description / canonical / Open-Graph / Twitter tags into
// each generated index.html (no JS needed by crawlers / social).
// Per-route <head> incl. JSON-LD (Organization + WebSite + page-type
// node) — fully owned by seo.js so structured data is not duplicated.
useHead(computed(() => headForPath(route.path)))

const isDark = ref(false)
const mobileMenuOpen = ref(false)
const showCookieBanner = ref(false)

function checkCookieConsent() {
  const consent = localStorage.getItem('privycs-cookie-consent')
  if (!consent) {
    showCookieBanner.value = true
  }
}

function acceptCookies() {
  localStorage.setItem('privycs-cookie-consent', 'accepted')
  showCookieBanner.value = false
}

function declineCookies() {
  localStorage.setItem('privycs-cookie-consent', 'declined')
  showCookieBanner.value = false
}

const isDocsPage = computed(() => route.path.startsWith('/docs'))
const isLandingPage = computed(() => route.path === '/')

const currentGuide = computed(() => {
  const slug = route.params.slug || 'overview'
  return getGuideType(slug)
})

function initTheme() {
  const saved = localStorage.getItem('privycs-docs-theme')
  if (saved === 'dark' || (!saved && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
  }
  applyTheme()
}

function toggleTheme() {
  isDark.value = !isDark.value
  applyTheme()
  localStorage.setItem('privycs-docs-theme', isDark.value ? 'dark' : 'light')
}

function applyTheme() {
  if (isDark.value) {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
}

onMounted(() => {
  initTheme()
  checkCookieConsent()
})
</script>

<template>
  <div class="min-h-screen bg-background text-text">
    <!-- Old docs top header — disabled: the redesigned DocsView (.pcx) now
         ships its own sticky nav + sidebar, so this Tailwind header would
         double up on /docs. Kept gated for reference. -->
    <header v-if="false" class="fixed top-0 left-0 right-0 z-50 bg-surface/95 backdrop-blur-sm border-b border-border h-14">
      <div class="flex items-center justify-between h-full px-4 lg:px-6">
        <div class="flex items-center gap-3">
          <button
            @click="mobileMenuOpen = !mobileMenuOpen"
            class="lg:hidden p-1.5 rounded-lg text-text-secondary hover:bg-surface-hover"
          >
            <Bars3Icon v-if="!mobileMenuOpen" class="w-5 h-5" />
            <XMarkIcon v-else class="w-5 h-5" />
          </button>
          <router-link to="/" class="flex items-center gap-2.5">
            <img src="/privycs.png" alt="Privycs" class="w-8 h-8 rounded-lg" />
            <span class="font-semibold text-text text-lg hidden sm:inline">Privycs</span>
          </router-link>
        </div>

        <nav class="flex items-center gap-1">
          <router-link
            to="/docs/overview"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
            :class="currentGuide === 'admin'
              ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <BookOpenIcon class="w-4 h-4" />
            <span class="hidden sm:inline">Admin Guide</span>
            <span class="sm:hidden">Admin</span>
          </router-link>
          <router-link
            to="/docs/tech-architecture"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
            :class="currentGuide === 'tech'
              ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <CodeBracketIcon class="w-4 h-4" />
            <span class="hidden sm:inline">Technical Guide</span>
            <span class="sm:hidden">Tech</span>
          </router-link>
          <router-link
            to="/docs/api-authentication"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
            :class="currentGuide === 'api'
              ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <CommandLineIcon class="w-4 h-4" />
            <span class="hidden sm:inline">API Reference</span>
            <span class="sm:hidden">API</span>
          </router-link>
          <router-link
            to="/ipv6-test"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
            :class="$route.path === '/ipv6-test'
              ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <GlobeAltIcon class="w-4 h-4" />
            <span class="hidden sm:inline">IPv6 Test</span>
            <span class="sm:hidden">IPv6</span>
          </router-link>
          <router-link
            to="/app/pricing"
            class="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-sm font-medium transition-colors"
            :class="$route.path === '/app/pricing'
              ? 'bg-primary-600/10 text-primary-600 dark:text-primary-400'
              : 'text-text-secondary hover:bg-surface-hover hover:text-text'"
          >
            <CurrencyEuroIcon class="w-4 h-4" />
            <span>Pricing</span>
          </router-link>
        </nav>

        <button
          @click="toggleTheme"
          class="p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors"
          :title="isDark ? 'Switch to light mode' : 'Switch to dark mode'"
        >
          <MoonIcon v-if="!isDark" class="w-5 h-5" />
          <SunIcon v-else class="w-5 h-5" />
        </button>
      </div>
    </header>

    <div>
      <router-view
        :mobile-menu-open="mobileMenuOpen"
        :is-dark="isDark"
        @close-mobile="mobileMenuOpen = false"
        @toggle-theme="toggleTheme"
      />
    </div>

    <!-- Site-wide footer — Legal Notice / Privacy Policy + GitHub,
         reachable from every page. The redesigned landing (/), app (/app) and
         blog (/blog) pages ship their own footer, so the global one is gated
         off there to avoid a duplicate. /docs keeps it (no own footer). -->
    <SiteFooter v-if="!isLandingPage && !$route.path.startsWith('/app') && !$route.path.startsWith('/blog')" />

    <!-- Cookie Consent Banner -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="translate-y-full opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-full opacity-0"
    >
      <div v-if="showCookieBanner" class="fixed bottom-0 left-0 right-0 z-[100] p-4">
        <div class="max-w-4xl mx-auto bg-surface border border-border rounded-xl shadow-2xl p-5">
          <div class="flex flex-col sm:flex-row items-start sm:items-center gap-4">
            <div class="flex-1 text-sm text-text-secondary leading-relaxed">
              This website uses local storage (localStorage) only for your theme preference (light/dark). <strong class="text-text">No cookies</strong> are set. We run a self-hosted, cookieless analytics tool (Matomo) with <strong class="text-text">IP anonymization</strong>; <strong class="text-text">no data is shared</strong> with third parties.
              <router-link to="/docs/privacy" class="text-primary-700 dark:text-primary-400 underline ml-1">Privacy Policy</router-link>
            </div>
            <div class="flex items-center gap-3 shrink-0">
              <button
                @click="declineCookies"
                class="px-4 py-2 text-sm font-medium text-text-secondary hover:text-text border border-border rounded-lg hover:bg-surface-hover transition-colors"
              >
                Decline
              </button>
              <button
                @click="acceptCookies"
                class="px-5 py-2 text-sm font-medium text-white bg-primary-700 hover:bg-primary-800 rounded-lg transition-colors"
              >
                Accept
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>
