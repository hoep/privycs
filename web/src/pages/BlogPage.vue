<script setup>
import { blogPosts } from '../docs-blog.js'
import { ClockIcon, ArrowRightIcon, NewspaperIcon } from '@heroicons/vue/24/outline'
import { SunIcon, MoonIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  isDark: { type: Boolean, default: false }
})
const emit = defineEmits(['toggleTheme'])
</script>

<template>
  <div class="min-h-screen">
    <!-- Nav -->
    <nav class="fixed top-0 left-0 right-0 z-50 bg-surface/80 backdrop-blur-md border-b border-border/50">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <router-link to="/" class="flex items-center gap-3">
            <img src="/privycs.png" alt="Privycs" class="w-9 h-9 rounded-lg" />
            <span class="font-bold text-xl text-text">Privycs</span>
          </router-link>
          <div class="flex items-center gap-2">
            <router-link to="/" class="px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Home</router-link>
            <router-link to="/docs/overview" class="px-4 py-2 text-sm font-medium text-white bg-primary-600 hover:bg-primary-700 rounded-lg transition-colors">Documentation</router-link>
            <button @click="emit('toggleTheme')" class="p-2 rounded-lg text-text-secondary hover:bg-surface-hover transition-colors">
              <MoonIcon v-if="!isDark" class="w-5 h-5" />
              <SunIcon v-else class="w-5 h-5" />
            </button>
          </div>
        </div>
      </div>
    </nav>

    <div class="pt-24 pb-20">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <div class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary-600/10 text-primary-600 dark:text-primary-400 text-sm font-medium mb-4">
            <NewspaperIcon class="w-4 h-4" />
            Blog
          </div>
          <h1 class="text-4xl font-bold text-text mb-4">Privycs Blog</h1>
          <p class="text-lg text-text-secondary">Feature deep dives, architecture insights, and best practices.</p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          <router-link
            v-for="post in blogPosts"
            :key="post.slug"
            :to="'/blog/' + post.slug"
            class="group flex flex-col rounded-2xl border border-border bg-surface p-6 hover:border-primary-500/30 hover:shadow-lg transition-all duration-300"
          >
            <div class="flex items-center gap-2 mb-3">
              <span class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-primary-600/10 text-primary-600 dark:text-primary-400">
                {{ post.category }}
              </span>
              <span class="text-xs text-text-tertiary flex items-center gap-1">
                <ClockIcon class="w-3 h-3" />
                {{ post.readTime }}
              </span>
            </div>
            <h2 class="text-lg font-semibold text-text mb-2 group-hover:text-primary-600 dark:group-hover:text-primary-400 transition-colors leading-snug">
              {{ post.title }}
            </h2>
            <p class="text-sm text-text-secondary leading-relaxed mb-4 flex-1">{{ post.excerpt }}</p>
            <div class="flex items-center justify-between mt-auto pt-4 border-t border-border/50">
              <span class="text-xs text-text-tertiary">{{ post.date }}</span>
              <span class="inline-flex items-center gap-1 text-sm font-medium text-primary-600 dark:text-primary-400">
                Read
                <ArrowRightIcon class="w-3.5 h-3.5 group-hover:translate-x-1 transition-transform" />
              </span>
            </div>
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>
