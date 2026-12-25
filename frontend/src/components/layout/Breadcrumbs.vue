<template>
  <nav aria-label="Breadcrumb">
    <ol class="flex min-w-0 items-center space-x-2">
      <!-- A phone shows the current page and its parent: the whole path pushed
           the user menu off the screen. The parent is shortened first. -->
      <li
        v-for="(crumb, index) in breadcrumbs"
        :key="index"
        :class="[
          index < breadcrumbs.length - 2 ? 'hidden flex-shrink-0 md:block' : 'min-w-0',
          index === breadcrumbs.length - 2 ? 'shrink-[6]' : '',
        ]"
      >
        <div class="flex min-w-0 items-center">
          <!-- Separator -->
          <ChevronRightIcon
            v-if="index > 0"
            class="h-4 w-4 flex-shrink-0 text-text-tertiary mx-2"
            :class="index < breadcrumbs.length - 1 ? 'hidden md:block' : ''"
          />

          <!-- Breadcrumb item -->
          <router-link
            v-if="index < breadcrumbs.length - 1"
            :to="crumb.to"
            class="truncate text-sm text-text-secondary hover:text-text transition-colors"
          >
            {{ crumb.label }}
          </router-link>

          <!-- Current page (last item) -->
          <span
            v-else
            class="truncate text-sm font-medium text-text"
            :title="crumb.label"
            aria-current="page"
          >
            {{ crumb.label }}
          </span>
        </div>
      </li>
    </ol>
  </nav>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronRightIcon } from '@heroicons/vue/20/solid'

interface Breadcrumb {
  label: string
  to: string
}

const route = useRoute()

// Generate breadcrumbs from route
const breadcrumbs = computed<Breadcrumb[]>(() => {
  const crumbs: Breadcrumb[] = [
    { label: tr('Home'), to: '/dashboard' }
  ]

  // Parse route path to generate breadcrumbs
  const pathSegments = route.path.split('/').filter(Boolean)
  let currentPath = ''

  pathSegments.forEach((segment, index) => {
    currentPath += `/${segment}`

    // Skip if it's the dashboard (already added as Home)
    if (segment === 'dashboard') return

    // Format segment name
    const label = segment
      .split('-')
      .map(word => word.charAt(0).toUpperCase() + word.slice(1))
      .join(' ')

    crumbs.push({
      label: tr(label),
      to: currentPath,
    })
  })

  // Override with route meta if available
  if (route.meta.breadcrumbs) {
    return route.meta.breadcrumbs as Breadcrumb[]
  }

  return crumbs
})
</script>
