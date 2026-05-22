<script setup>
// Site-wide footer. Rendered once from App.vue so the legal links
// (Legal Notice / Privacy Policy) and the GitHub link are reachable
// from EVERY page — required for the Impressum to be easily findable.
import IconGithub from './IconGithub.vue'

const year = new Date().getFullYear()
</script>

<template>
  <footer class="border-t border-border bg-surface py-8">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex flex-col sm:flex-row items-center justify-between gap-4">
        <div class="flex items-center gap-2">
          <img src="/privycs.png" alt="" width="24" height="24" loading="lazy" decoding="async" class="w-6 h-6 rounded" />
          <span class="text-sm text-text-secondary">Privycs — Secure. Private. Simple.</span>
        </div>
        <div class="flex flex-wrap items-center justify-center gap-x-6 gap-y-2 text-sm text-text-secondary">
          <router-link to="/app" class="hover:text-primary-700 transition-colors">Apps</router-link>
          <router-link to="/docs/overview" class="hover:text-primary-700 transition-colors">Documentation</router-link>
          <router-link to="/blog" class="hover:text-primary-700 transition-colors">Blog</router-link>
          <a
            href="https://github.com/hoep/privycs-vpn"
            target="_blank"
            rel="noopener"
            class="inline-flex items-center gap-1.5 hover:text-primary-700 transition-colors"
          >
            <IconGithub class="w-4 h-4" />
            GitHub
          </a>
        </div>
      </div>
      <div class="flex flex-wrap items-center justify-center gap-x-6 gap-y-2 mt-4 pt-4 border-t border-border text-xs text-text-secondary">
        <router-link to="/docs/legal-notice" class="hover:text-primary-700 transition-colors">Legal Notice</router-link>
        <router-link to="/docs/privacy" class="hover:text-primary-700 transition-colors">Privacy Policy</router-link>
        <span>&copy; {{ year }} Privycs Maintainer</span>
      </div>
    </div>
  </footer>
</template>
