<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { SunIcon, MoonIcon, Bars3Icon, XMarkIcon } from '@heroicons/vue/24/outline'
import { BookOpenIcon, CodeBracketIcon, CommandLineIcon } from '@heroicons/vue/24/outline'
import { getGuideType } from './docs.js'

const route = useRoute()
const isDark = ref(false)
const mobileMenuOpen = ref(false)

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

onMounted(initTheme)
</script>

<template>
  <div class="min-h-screen bg-background text-text">
    <!-- Top Header (only on docs pages) -->
    <header v-if="isDocsPage" class="fixed top-0 left-0 right-0 z-50 bg-surface/95 backdrop-blur-sm border-b border-border h-14">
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

    <div :class="isDocsPage ? 'pt-14' : ''">
      <router-view
        :mobile-menu-open="mobileMenuOpen"
        :is-dark="isDark"
        @close-mobile="mobileMenuOpen = false"
        @toggle-theme="toggleTheme"
      />
    </div>
  </div>
</template>
