<template>
  <nav aria-label="Breadcrumb">
    <ol class="flex items-center space-x-2">
      <li v-for="(crumb, index) in breadcrumbs" :key="index">
        <div class="flex items-center">
          <!-- Separator -->
          <ChevronRightIcon
            v-if="index > 0"
            class="h-4 w-4 text-text-tertiary mx-2"
          />
          
          <!-- Breadcrumb item -->
          <router-link
            v-if="index < breadcrumbs.length - 1"
            :to="crumb.to"
            class="text-sm text-text-secondary hover:text-text transition-colors"
          >
            {{ crumb.label }}
          </router-link>
          
          <!-- Current page (last item) -->
          <span
            v-else
            class="text-sm font-medium text-text"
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
    { label: 'Home', to: '/dashboard' }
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
      label,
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