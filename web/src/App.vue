<script setup>
import { ref, onMounted, watch } from 'vue'
import { SunIcon, MoonIcon, Bars3Icon, XMarkIcon } from '@heroicons/vue/24/outline'

const isDark = ref(false)
const mobileMenuOpen = ref(false)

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
    <!-- Top Header -->
    <header class="fixed top-0 left-0 right-0 z-50 bg-surface/95 backdrop-blur-sm border-b border-border h-14">
      <div class="flex items-center justify-between h-full px-4 lg:px-6">
        <!-- Left: Mobile menu + Logo -->
        <div class="flex items-center gap-3">
          <button
            @click="mobileMenuOpen = !mobileMenuOpen"
            class="lg:hidden p-1.5 rounded-lg text-text-secondary hover:bg-surface-hover"
          >
            <Bars3Icon v-if="!mobileMenuOpen" class="w-5 h-5" />
            <XMarkIcon v-else class="w-5 h-5" />
          </button>
          <router-link to="/docs/overview" class="flex items-center gap-2.5">
            <img src="/privycs.png" alt="Privycs" class="w-8 h-8 rounded-lg" />
            <span class="font-semibold text-text text-lg">Privycs</span>
            <span class="text-text-tertiary text-sm hidden sm:inline">Documentation</span>
          </router-link>
        </div>

        <!-- Right: Theme toggle -->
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

    <!-- Main content with sidebar -->
    <div class="pt-14">
      <router-view :mobile-menu-open="mobileMenuOpen" @close-mobile="mobileMenuOpen = false" />
    </div>
  </div>
</template>
