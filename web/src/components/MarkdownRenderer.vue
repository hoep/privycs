<script setup>
import { computed } from 'vue'
import { parseMarkdown } from '@/utils/markdown'

const props = defineProps({
  src: {
    type: String,
    required: true
  }
})

// Since we cannot fetch files from disk in the browser easily without a backend or raw-loader, 
// and the requirement is to use the existing markdown files at runtime or build time,
// we need a strategy. 
// For this "High Fidelity" simulation, we will fetch the public file via HTTP.
// Vite serves `public/doku` at `/doku`.
// So `props.src` like `/doku/FILE.md` should be fetchable.

import { ref, watch, onMounted } from 'vue'

const content = ref('')
const loading = ref(true)
const error = ref(null)

const loadContent = async () => {
    loading.value = true
    error.value = null
    try {
        const response = await fetch(props.src)
        if (!response.ok) throw new Error(`Failed to load ${props.src}`)
        const text = await response.text()
        content.value = parseMarkdown(text)
    } catch (e) {
        error.value = e.message
        content.value = ''
    } finally {
        loading.value = false
    }
}

watch(() => props.src, loadContent)
onMounted(loadContent)

</script>

<template>
  <div class="markdown-body">
    <div v-if="loading" class="animate-pulse space-y-4">
        <div class="h-8 bg-gray-200 dark:bg-slate-700 rounded w-3/4"></div>
        <div class="h-4 bg-gray-200 dark:bg-slate-700 rounded w-full"></div>
        <div class="h-4 bg-gray-200 dark:bg-slate-700 rounded w-5/6"></div>
    </div>
    <div v-else-if="error" class="p-4 bg-red-50 dark:bg-red-900/20 text-red-600 dark:text-red-400 rounded-lg">
        Error loading documentation: {{ error }}
    </div>
    <div v-else v-html="content" class="prose prose-slate dark:prose-invert max-w-none"></div>
  </div>
</template>

<style>
/* Add some basic markdown styles or rely on Tailwind Typography plugin */
.markdown-body h1 {
    @apply text-3xl font-bold mb-6 mt-8 text-gray-900 dark:text-white;
}
.markdown-body h2 {
    @apply text-2xl font-semibold mb-4 mt-8 text-gray-900 dark:text-white border-b border-gray-200 dark:border-slate-700 pb-2;
}
.markdown-body h3 {
    @apply text-xl font-semibold mb-3 mt-6 text-gray-900 dark:text-gray-100;
}
.markdown-body p {
    @apply mb-4 leading-relaxed text-gray-700 dark:text-gray-300;
}
.markdown-body ul {
    @apply list-disc list-inside mb-4 space-y-1 text-gray-700 dark:text-gray-300;
}
.markdown-body li {
    @apply ml-4;
}
.markdown-body code {
    @apply bg-gray-100 dark:bg-slate-800 rounded px-1.5 py-0.5 text-sm font-mono text-indigo-600 dark:text-indigo-400;
}
.markdown-body pre {
    @apply bg-gray-900 text-gray-100 p-4 rounded-lg overflow-x-auto mb-6;
}
.markdown-body pre code {
    @apply bg-transparent text-gray-100 p-0 text-sm;
}
.markdown-body a {
    @apply text-indigo-600 dark:text-indigo-400 hover:underline;
}
.markdown-body blockquote {
    @apply border-l-4 border-indigo-500 pl-4 py-1 my-4 bg-gray-50 dark:bg-slate-800/50 italic text-gray-600 dark:text-gray-400;
}
</style>
