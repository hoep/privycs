<script setup>
import { ref, watch, computed, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import mermaid from 'mermaid'
import { docsBySlug, getPrevNext } from '../docs.js'
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'

// Initialize mermaid (reconfigured per render for dark/light)
mermaid.initialize({ startOnLoad: false })

const props = defineProps({
  slug: { type: String, default: 'overview' }
})

const router = useRouter()
const content = ref('')
const loading = ref(true)
const error = ref(null)
const tocItems = ref([])

// Configure marked
marked.setOptions({
  gfm: true,
  breaks: false,
})

// Custom renderer to handle internal links and add IDs to headings
const renderer = new marked.Renderer()

renderer.link = function(href, title, text) {
  // Handle the object form that marked v14+ uses
  if (typeof href === 'object') {
    const token = href
    href = token.href
    title = token.title
    text = token.text
  }
  // Convert .md links to internal routes
  if (href && href.endsWith('.md')) {
    const slug = href.replace('.md', '').replace(/^\.\//, '')
    return `<a href="/docs/${slug}" class="internal-link" data-slug="${slug}">${text}</a>`
  }
  // External links open in new tab
  if (href && href.startsWith('http')) {
    return `<a href="${href}" target="_blank" rel="noopener noreferrer">${text}</a>`
  }
  // Anchor links
  if (href && href.startsWith('#')) {
    return `<a href="${href}">${text}</a>`
  }
  return `<a href="${href}">${text}</a>`
}

// Handle mermaid code blocks
renderer.code = function(code, language) {
  // Handle object form (marked v14+)
  if (typeof code === 'object') {
    const token = code
    code = token.text
    language = token.lang
  }
  if (language === 'mermaid') {
    // Store raw mermaid source as data attribute to avoid HTML escaping issues
    // Use a placeholder div that we'll populate with raw text in renderMermaidDiagrams
    const encoded = btoa(unescape(encodeURIComponent(code)))
    return `<div class="mermaid-container"><pre class="mermaid" data-source="${encoded}"></pre></div>\n`
  }
  // Default code block rendering
  const escaped = code.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  if (language) {
    return `<pre><code class="language-${language}">${escaped}</code></pre>\n`
  }
  return `<pre><code>${escaped}</code></pre>\n`
}

renderer.heading = function(text, level) {
  // Handle object form
  if (typeof text === 'object') {
    const token = text
    text = token.text
    level = token.depth
  }
  const id = text.toLowerCase()
    .replace(/<[^>]*>/g, '')
    .replace(/[^\w\s-]/g, '')
    .replace(/\s+/g, '-')
    .replace(/-+/g, '-')
    .trim()
  return `<h${level} id="${id}">${text}</h${level}>\n`
}

marked.use({ renderer })

function extractToc(markdown) {
  const headings = []
  const lines = markdown.split('\n')
  for (const line of lines) {
    const match = line.match(/^(#{2,3})\s+(.+)/)
    if (match) {
      const level = match[1].length
      const text = match[2].replace(/\*\*/g, '').replace(/`/g, '')
      const id = text.toLowerCase()
        .replace(/[^\w\s-]/g, '')
        .replace(/\s+/g, '-')
        .replace(/-+/g, '-')
        .trim()
      headings.push({ level, text, id })
    }
  }
  return headings
}

async function renderMermaidDiagrams() {
  const isDark = document.documentElement.classList.contains('dark')

  // Privycs color tokens
  const primary = '#0d9488'       // teal-600
  const primaryLight = '#5eead4'  // teal-300
  const textDark = '#f3f4f6'      // gray-100
  const textLight = '#111827'     // gray-900
  const surfaceDark = '#1e293b'   // slate-800
  const surfaceLight = '#ffffff'  // white
  const borderDark = '#475569'    // slate-600
  const borderLight = '#cbd5e1'   // slate-300
  const bgDark = '#0f172a'        // slate-900
  const bgLight = '#f8fafc'       // slate-50

  mermaid.initialize({
    startOnLoad: false,
    theme: 'base',
    securityLevel: 'loose',
    fontFamily: 'Inter, system-ui, sans-serif',
    flowchart: {
      useMaxWidth: true,
      htmlLabels: true,
      curve: 'basis',
      padding: 24,
      nodeSpacing: 30,
      rankSpacing: 40,
      defaultRenderer: 'dagre-wrapper',
    },
    sequence: {
      useMaxWidth: true,
      actorMargin: 60,
      mirrorActors: false,
      bottomMarginAdj: 10,
      messageMargin: 40,
      boxMargin: 8,
      noteMargin: 12,
      messageAlign: 'center',
      width: 180,
    },
    themeVariables: isDark ? {
      // -- DARK MODE --
      fontFamily: 'Inter, system-ui, sans-serif',
      fontSize: '13px',
      background: bgDark,
      // Nodes
      primaryColor: '#1e293b',
      primaryTextColor: '#e2e8f0',
      primaryBorderColor: '#0d9488',
      secondaryColor: '#1e293b',
      secondaryTextColor: '#e2e8f0',
      secondaryBorderColor: '#0d9488',
      tertiaryColor: '#1e293b',
      tertiaryTextColor: '#e2e8f0',
      tertiaryBorderColor: '#0d9488',
      // Lines
      lineColor: '#64748b',
      textColor: '#e2e8f0',
      // Flowchart nodes
      mainBkg: '#1e293b',
      nodeBorder: '#0d9488',
      nodeTextColor: '#e2e8f0',
      // Clusters
      clusterBkg: '#0f172a',
      clusterBorder: '#334155',
      titleColor: '#e2e8f0',
      // Sequence
      actorBkg: '#0d9488',
      actorTextColor: '#ffffff',
      actorBorder: '#0d9488',
      actorLineColor: '#475569',
      signalColor: '#64748b',
      signalTextColor: '#e2e8f0',
      labelBoxBkgColor: '#1e293b',
      labelBoxBorderColor: '#334155',
      labelTextColor: '#e2e8f0',
      loopTextColor: '#5eead4',
      noteBkgColor: '#1e3a5f',
      noteTextColor: '#e2e8f0',
      noteBorderColor: '#3b82f6',
      activationBkgColor: '#1e293b',
      activationBorderColor: '#0d9488',
      sequenceNumberColor: '#ffffff',
      // Other
      labelColor: '#e2e8f0',
      errorBkgColor: '#7f1d1d',
      errorTextColor: '#fca5a5',
    } : {
      // -- LIGHT MODE --
      fontFamily: 'Inter, system-ui, sans-serif',
      fontSize: '13px',
      background: '#ffffff',
      // Nodes - white bg, dark text, teal border
      primaryColor: '#ffffff',
      primaryTextColor: '#0f172a',
      primaryBorderColor: '#0d9488',
      secondaryColor: '#ffffff',
      secondaryTextColor: '#0f172a',
      secondaryBorderColor: '#0d9488',
      tertiaryColor: '#ffffff',
      tertiaryTextColor: '#0f172a',
      tertiaryBorderColor: '#0d9488',
      // Lines - darker for contrast
      lineColor: '#64748b',
      textColor: '#0f172a',
      // Flowchart nodes
      mainBkg: '#ffffff',
      nodeBorder: '#0d9488',
      nodeTextColor: '#0f172a',
      // Clusters
      clusterBkg: '#f8fafc',
      clusterBorder: '#cbd5e1',
      titleColor: '#0f172a',
      // Sequence
      actorBkg: '#0d9488',
      actorTextColor: '#ffffff',
      actorBorder: '#0d9488',
      actorLineColor: '#64748b',
      signalColor: '#475569',
      signalTextColor: '#0f172a',
      labelBoxBkgColor: '#ffffff',
      labelBoxBorderColor: '#e2e8f0',
      labelTextColor: '#0f172a',
      loopTextColor: '#0d9488',
      noteBkgColor: '#f0fdfa',
      noteTextColor: '#0f172a',
      noteBorderColor: '#0d9488',
      activationBkgColor: '#f0fdfa',
      activationBorderColor: '#0d9488',
      sequenceNumberColor: '#ffffff',
      // Other
      labelColor: '#0f172a',
      errorBkgColor: '#fef2f2',
      errorTextColor: '#991b1b',
    }
  })

  const elements = document.querySelectorAll('.mermaid')
  if (elements.length === 0) return

  for (let i = 0; i < elements.length; i++) {
    const el = elements[i]
    // Decode from base64 data attribute (preserves <br/> and special chars)
    const encoded = el.getAttribute('data-source')
    const code = encoded
      ? decodeURIComponent(escape(atob(encoded)))
      : el.textContent
    const id = `mermaid-${Date.now()}-${i}`
    try {
      const { svg } = await mermaid.render(id, code)
      el.innerHTML = svg
      el.classList.add('mermaid-rendered')
    } catch (e) {
      console.warn('Mermaid render error:', e)
      el.innerHTML = `<pre class="text-text-tertiary text-sm p-4">${code.replace(/</g, '&lt;')}</pre>`
    }
  }
}

async function loadContent() {
  loading.value = true
  error.value = null

  const doc = docsBySlug[props.slug]
  if (!doc) {
    error.value = 'Page not found'
    loading.value = false
    return
  }

  try {
    const response = await fetch(`/docs/${doc.file}`)
    if (!response.ok) throw new Error(`Failed to load ${doc.file}`)
    const markdown = await response.text()

    // Remove the first heading (title) and nav links line since we show them separately
    const lines = markdown.split('\n')
    let startIdx = 0
    for (let i = 0; i < Math.min(lines.length, 5); i++) {
      if (lines[i].startsWith('# ')) { startIdx = i + 1; continue }
      if (lines[i].startsWith('[Back to')) { startIdx = i + 1; continue }
      if (lines[i].trim() === '---' && i <= startIdx + 1) { startIdx = i + 1; continue }
      if (lines[i].trim() === '') { startIdx = i + 1; continue }
      break
    }
    const cleanedMarkdown = lines.slice(startIdx).join('\n')

    tocItems.value = extractToc(cleanedMarkdown)
    content.value = marked.parse(cleanedMarkdown)
    loading.value = false

    await nextTick()
    // Attach click handlers for internal links
    const container = document.querySelector('.markdown-body')
    if (container) {
      container.querySelectorAll('a.internal-link').forEach(link => {
        link.addEventListener('click', (e) => {
          e.preventDefault()
          const slug = link.dataset.slug
          router.push(`/docs/${slug}`)
        })
      })
    }
    // Render mermaid diagrams
    await renderMermaidDiagrams()
  } catch (err) {
    error.value = err.message
    loading.value = false
  }
}

const prevNext = computed(() => getPrevNext(props.slug))
const currentDoc = computed(() => docsBySlug[props.slug])

watch(() => props.slug, loadContent)
onMounted(loadContent)
</script>

<template>
  <div class="flex gap-8">
    <!-- Main content -->
    <div class="flex-1 min-w-0">
      <!-- Loading -->
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="animate-spin w-8 h-8 border-2 border-primary-600 border-t-transparent rounded-full"></div>
      </div>

      <!-- Error -->
      <div v-else-if="error" class="bg-danger-50 dark:bg-danger-950/30 border border-danger-200 dark:border-danger-800 rounded-lg p-6">
        <h2 class="text-lg font-semibold text-danger-700 dark:text-danger-400 mb-2">Error Loading Page</h2>
        <p class="text-danger-600 dark:text-danger-300">{{ error }}</p>
      </div>

      <!-- Content -->
      <div v-else>
        <!-- Page title -->
        <h1 class="text-3xl font-bold text-text mb-8">{{ currentDoc?.title }}</h1>

        <!-- Rendered markdown -->
        <div class="prose-docs markdown-body" v-html="content"></div>

        <!-- Prev/Next navigation -->
        <div class="mt-12 pt-6 border-t border-border flex items-center justify-between gap-4">
          <router-link
            v-if="prevNext.prev"
            :to="'/docs/' + prevNext.prev.slug"
            class="flex items-center gap-2 px-4 py-3 rounded-lg border border-border hover:bg-surface-hover transition-colors group flex-1"
          >
            <ChevronLeftIcon class="w-4 h-4 text-text-tertiary group-hover:text-primary-600" />
            <div class="text-left">
              <div class="text-xs text-text-tertiary">Previous</div>
              <div class="text-sm font-medium text-text group-hover:text-primary-600">{{ prevNext.prev.title }}</div>
            </div>
          </router-link>
          <div v-else class="flex-1"></div>

          <router-link
            v-if="prevNext.next"
            :to="'/docs/' + prevNext.next.slug"
            class="flex items-center justify-end gap-2 px-4 py-3 rounded-lg border border-border hover:bg-surface-hover transition-colors group flex-1 text-right"
          >
            <div>
              <div class="text-xs text-text-tertiary">Next</div>
              <div class="text-sm font-medium text-text group-hover:text-primary-600">{{ prevNext.next.title }}</div>
            </div>
            <ChevronRightIcon class="w-4 h-4 text-text-tertiary group-hover:text-primary-600" />
          </router-link>
          <div v-else class="flex-1"></div>
        </div>
      </div>
    </div>

    <!-- Table of Contents (desktop only) -->
    <div v-if="tocItems.length > 2" class="hidden xl:block w-56 flex-shrink-0">
      <div class="sticky top-20">
        <h4 class="text-xs font-semibold uppercase tracking-wider text-text-tertiary mb-3">On this page</h4>
        <ul class="space-y-1 border-l border-border">
          <li v-for="item in tocItems" :key="item.id">
            <a
              :href="'#' + item.id"
              class="block text-sm text-text-tertiary hover:text-primary-600 dark:hover:text-primary-400 transition-colors"
              :class="[
                item.level === 2 ? 'pl-3 py-1' : 'pl-6 py-0.5 text-xs'
              ]"
            >
              {{ item.text }}
            </a>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>
