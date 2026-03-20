<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import DocsSidebar from '../components/DocsSidebar.vue'
import MarkdownContent from '../components/MarkdownContent.vue'
import { TransitionRoot } from '@headlessui/vue'

const props = defineProps({
  slug: { type: String, default: 'overview' },
  mobileMenuOpen: { type: Boolean, default: false }
})

const emit = defineEmits(['closeMobile'])

const route = useRoute()
const currentSlug = computed(() => route.params.slug || 'overview')
</script>

<template>
  <div class="flex min-h-[calc(100vh-3.5rem)]">
    <!-- Desktop Sidebar -->
    <aside class="hidden lg:block w-64 flex-shrink-0 border-r border-border bg-surface overflow-y-auto sticky top-14 h-[calc(100vh-3.5rem)] scrollbar-hide">
      <DocsSidebar />
    </aside>

    <!-- Mobile Sidebar Overlay -->
    <TransitionRoot
      :show="mobileMenuOpen"
      as="template"
    >
      <div class="fixed inset-0 z-40 lg:hidden">
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-black/50 backdrop-blur-sm"
          @click="emit('closeMobile')"
        ></div>

        <!-- Sidebar panel -->
        <div class="fixed inset-y-0 left-0 w-72 bg-surface border-r border-border shadow-xl overflow-y-auto pt-14 z-50">
          <DocsSidebar :mobile="true" @navigate="emit('closeMobile')" />
        </div>
      </div>
    </TransitionRoot>

    <!-- Main Content -->
    <main class="flex-1 min-w-0 px-6 lg:px-12 xl:px-20 py-8">
      <MarkdownContent :slug="currentSlug" />
    </main>
  </div>
</template>
