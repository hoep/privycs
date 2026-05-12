<script setup>
import { ref, watch, computed, onMounted, onUnmounted, nextTick, createApp, h } from 'vue'
import { useRouter } from 'vue-router'
import { marked } from 'marked'
import { docsBySlug, getPrevNext } from '../docs.js'
import { ChevronLeftIcon, ChevronRightIcon } from '@heroicons/vue/24/outline'
import ArchDiagram from './diagrams/ArchDiagram.vue'
import SeqDiagram from './diagrams/SeqDiagram.vue'
import * as diagramData from './diagrams/diagramData.js'

// Map of diagram names to their data and component type
const diagramMap = {
  'connect-enroll-flow': { component: ArchDiagram, data: diagramData.connectEnrollFlow },
  'connect-enroll-sequence': { component: SeqDiagram, data: diagramData.connectEnrollSequence },
  'websocket-auth-sequence': { component: SeqDiagram, data: diagramData.websocketAuthSequence },
  'system-overview': { component: ArchDiagram, data: diagramData.systemOverview },
  'comm-patterns-sequence': { component: SeqDiagram, data: diagramData.commPatternsSequence },
  'aggregation-pipeline': { component: ArchDiagram, data: diagramData.aggregationPipeline },
  'overlay-privacy-flow': { component: ArchDiagram, data: diagramData.overlayPrivacyFlow },
  'agent-startup-flow': { component: ArchDiagram, data: diagramData.agentStartupFlow },
  'gateway-message-router': { component: ArchDiagram, data: diagramData.gatewayMessageRouter },
  'peer-health-flow': { component: ArchDiagram, data: diagramData.peerHealthFlow },
  'pq-safety-decision-tree': { component: ArchDiagram, data: diagramData.pqSafetyDecisionTree },
  'pq-safety-ppk-distribution': { component: SeqDiagram, data: diagramData.pqSafetyPpkDistribution },
}

// Auto-detect diagram name from mermaid source content
function detectDiagramName(slug, mermaidIndex) {
  const mapping = {
    'tech-connect': ['connect-enroll-flow', 'connect-enroll-sequence'],
    'tech-websocket': ['websocket-auth-sequence'],
    'tech-architecture': ['system-overview', 'comm-patterns-sequence', 'aggregation-pipeline'],
    'tech-database': ['aggregation-pipeline'],
    'monitoring': ['aggregation-pipeline'],
    'overview': ['system-overview'],
    'overlay-privacy': ['overlay-privacy-flow'],
    'tech-agent': ['agent-startup-flow'],
    'tech-gateway': ['gateway-message-router'],
    'peer-health-reporting': ['peer-health-flow'],
    'pq-safety': ['pq-safety-decision-tree', 'pq-safety-ppk-distribution'],
  }
  const names = mapping[slug]
  return names ? names[mermaidIndex] || null : null
}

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
  // Convert .md links to internal routes. Accept both plain (foo.md) and
  // anchor (foo.md#section) forms — the previous endsWith('.md') check
  // dropped the latter, leaving the browser to treat the link as a
  // relative file download.
  if (href && /\.md(#|$)/.test(href)) {
    const [path, hash] = href.split('#', 2)
    const slug = path.replace(/\.md$/, '').replace(/^\.\//, '')
    const target = hash ? `/docs/${slug}#${hash}` : `/docs/${slug}`
    return `<a href="${target}" class="internal-link" data-slug="${slug}">${text}</a>`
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
    // Replace mermaid blocks with diagram mount points
    const diagramName = detectDiagramName(props.slug, mermaidCounter++)
    if (diagramName && diagramMap[diagramName]) {
      return `<div class="diagram-mount" data-diagram="${diagramName}"></div>\n`
    }
    // Fallback: show code block if no matching diagram
    const escaped2 = code.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    return `<div class="code-block-wrapper"><pre><code>${escaped2}</code></pre></div>\n`
  }
  // Default code block rendering
  const escaped = code.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  if (language) {
    return `<div class="code-block-wrapper"><pre><code class="language-${language}">${escaped}</code></pre></div>\n`
  }
  return `<div class="code-block-wrapper"><pre><code>${escaped}</code></pre></div>\n`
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

function mountDiagrams() {
  const container = document.querySelector('.markdown-body')
  if (!container) return

  container.querySelectorAll('.diagram-mount').forEach(el => {
    const name = el.getAttribute('data-diagram')
    const entry = diagramMap[name]
    if (!entry) return

    const { component, data } = entry
    const app = createApp({ render: () => h(component, data) })
    app.mount(el)
    mountedDiagramApps.push(app)
  })
}

// Legacy mermaid render function (kept as dead code reference, no longer called)
async function renderMermaidDiagrams_legacy() {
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
      // -- LIGHT MODE -- (maximum readability: very light fills, near-black text)
      fontFamily: 'Inter, system-ui, sans-serif',
      fontSize: '13px',
      background: '#ffffff',
      // Primary nodes - light teal
      primaryColor: '#f0fdfa',
      primaryTextColor: '#0f172a',
      primaryBorderColor: '#0d9488',
      // Secondary nodes - light blue
      secondaryColor: '#f0f9ff',
      secondaryTextColor: '#0f172a',
      secondaryBorderColor: '#0ea5e9',
      // Tertiary nodes - light violet
      tertiaryColor: '#faf5ff',
      tertiaryTextColor: '#0f172a',
      tertiaryBorderColor: '#8b5cf6',
      // Lines and text
      lineColor: '#475569',
      textColor: '#0f172a',
      // Flowchart
      mainBkg: '#f0fdfa',
      nodeBorder: '#0d9488',
      nodeTextColor: '#0f172a',
      // ALL derived backgrounds forced light (prevents Mermaid darkening)
      nodeBkg: '#f0fdfa',
      defaultLinkColor: '#475569',
      edgeLabelBackground: '#ffffff',
      // Clusters
      clusterBkg: '#f8fafc',
      clusterBorder: '#94a3b8',
      titleColor: '#0f172a',
      // Sequence
      actorBkg: '#0d9488',
      actorTextColor: '#ffffff',
      actorBorder: '#0d9488',
      actorLineColor: '#475569',
      signalColor: '#334155',
      signalTextColor: '#0f172a',
      labelBoxBkgColor: '#f8fafc',
      labelBoxBorderColor: '#cbd5e1',
      labelTextColor: '#0f172a',
      loopTextColor: '#0d9488',
      noteBkgColor: '#f0f9ff',
      noteTextColor: '#0f172a',
      noteBorderColor: '#0ea5e9',
      activationBkgColor: '#f0fdfa',
      activationBorderColor: '#0d9488',
      sequenceNumberColor: '#ffffff',
      // Critical: force all composite/state backgrounds light
      compositeBackground: '#ffffff',
      compositeTitleBackground: '#f8fafc',
      compositeBorder: '#94a3b8',
      altBackground: '#f8fafc',
      fillType0: '#f0fdfa',
      fillType1: '#f0f9ff',
      fillType2: '#faf5ff',
      fillType3: '#fefce8',
      fillType4: '#fdf2f8',
      fillType5: '#f0fdf4',
      fillType6: '#fff7ed',
      fillType7: '#f8fafc',
      // Other
      labelColor: '#0f172a',
      errorBkgColor: '#fef2f2',
      errorTextColor: '#991b1b',
      // Relation/class diagrams
      classText: '#0f172a',
      relationColor: '#475569',
      relationLabelBackground: '#ffffff',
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

// Tab languages that get grouped into tabbed code blocks
const TAB_LANGS = { curl: 'cURL', php: 'PHP', perl: 'Perl', javascript: 'JavaScript' }

// Post-process HTML: group consecutive code blocks with tab languages into tab containers
function groupCodeBlocksIntoTabs(html) {
  // Split HTML by <pre> blocks while preserving them
  const preRegex = /<pre><code class="language-(curl|php|perl|javascript)">([\s\S]*?)<\/code><\/pre>/g
  const parts = []
  let lastIndex = 0
  let match

  // Collect all code block positions
  const blocks = []
  while ((match = preRegex.exec(html)) !== null) {
    blocks.push({
      start: match.index,
      end: match.index + match[0].length,
      lang: match[1],
      code: match[2],
      full: match[0]
    })
  }

  if (blocks.length < 2) return html // Need at least 2 to group

  // Find consecutive groups (blocks within 10 chars of each other = only whitespace between)
  const groups = []
  let currentGroup = [blocks[0]]

  for (let i = 1; i < blocks.length; i++) {
    const gap = html.substring(blocks[i-1].end, blocks[i].start).trim()
    if (gap === '' && TAB_LANGS[blocks[i].lang]) {
      currentGroup.push(blocks[i])
    } else {
      if (currentGroup.length >= 2) groups.push([...currentGroup])
      currentGroup = [blocks[i]]
    }
  }
  if (currentGroup.length >= 2) groups.push(currentGroup)

  if (groups.length === 0) return html

  // Replace groups with tab containers (process from end to preserve indices)
  let result = html
  for (let g = groups.length - 1; g >= 0; g--) {
    const group = groups[g]
    const tabId = `codetab-${g}-${Date.now()}`

    // Build tab buttons
    let buttons = '<div class="code-tab-buttons">'
    group.forEach((block, i) => {
      const label = TAB_LANGS[block.lang] || block.lang
      buttons += `<button class="code-tab-btn${i === 0 ? ' active' : ''}" data-tab="${tabId}-${i}" onclick="this.parentElement.querySelectorAll('.code-tab-btn').forEach(b=>b.classList.remove('active'));this.classList.add('active');this.closest('.code-tabs').querySelectorAll('.code-tab-panel').forEach(p=>p.classList.add('hidden'));this.closest('.code-tabs').querySelector('[data-panel=&quot;${tabId}-${i}&quot;]').classList.remove('hidden')">${label}</button>`
    })
    buttons += '</div>'

    // Build tab panels
    let panels = ''
    group.forEach((block, i) => {
      panels += `<div class="code-tab-panel${i > 0 ? ' hidden' : ''}" data-panel="${tabId}-${i}"><pre><code class="language-${block.lang}">${block.code}</code></pre></div>`
    })

    const tabContainer = `<div class="code-tabs">${buttons}${panels}</div>`

    // Replace the group in the HTML
    const groupStart = group[0].start
    const groupEnd = group[group.length - 1].end
    result = result.substring(0, groupStart) + tabContainer + result.substring(groupEnd)
  }

  return result
}

let mermaidCounter = 0
const mountedDiagramApps = []

async function loadContent() {
  mermaidCounter = 0
  // Clean up previously mounted diagram apps
  mountedDiagramApps.forEach(app => app.unmount())
  mountedDiagramApps.length = 0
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
    let html = marked.parse(cleanedMarkdown)
    html = groupCodeBlocksIntoTabs(html)
    content.value = html
    loading.value = false

    await nextTick()
    // Attach click handlers for internal links
    const container = document.querySelector('.markdown-body')
    if (container) {
      container.querySelectorAll('a.internal-link').forEach(link => {
        link.addEventListener('click', (e) => {
          e.preventDefault()
          // Preserve the anchor fragment when navigating — the marked
          // renderer writes foo.md#section into href="/docs/foo#section",
          // and the router's scrollBehavior handles hash-scrolling.
          const slug = link.dataset.slug
          const href = link.getAttribute('href') || `/docs/${slug}`
          const hashIdx = href.indexOf('#')
          const hash = hashIdx >= 0 ? href.slice(hashIdx) : ''
          router.push(`/docs/${slug}${hash}`)
        })
      })
      // Attach copy-to-clipboard handlers
      attachCopyButtons(container)
    }
    // Mount Vue diagram components into placeholders
    mountDiagrams()
  } catch (err) {
    error.value = err.message
    loading.value = false
  }
}

function copyToClipboard(text) {
  if (navigator.clipboard && window.isSecureContext) {
    return navigator.clipboard.writeText(text)
  }
  // HTTP fallback
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.style.position = 'fixed'
  textarea.style.left = '-9999px'
  document.body.appendChild(textarea)
  textarea.select()
  document.execCommand('copy')
  document.body.removeChild(textarea)
  return Promise.resolve()
}

const COPY_SVG = '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" width="16" height="16"><path stroke-linecap="round" stroke-linejoin="round" d="M15.666 3.888A2.25 2.25 0 0 0 13.5 2.25h-3c-1.03 0-1.9.693-2.166 1.638m7.332 0c.055.194.084.4.084.612v0a.75.75 0 0 1-.75.75H9.75a.75.75 0 0 1-.75-.75v0c0-.212.03-.418.084-.612m7.332 0c.646.049 1.288.11 1.927.184 1.1.128 1.907 1.077 1.907 2.185V19.5a2.25 2.25 0 0 1-2.25 2.25H6.75A2.25 2.25 0 0 1 4.5 19.5V6.257c0-1.108.806-2.057 1.907-2.185a48.208 48.208 0 0 1 1.927-.184" /></svg>'
const CHECK_SVG = '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" width="16" height="16"><path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" /></svg>'

function attachCopyButtons(container) {
  // Add copy buttons to all code-block-wrappers and code-tab-panels
  const targets = container.querySelectorAll('.code-block-wrapper, .code-tab-panel')
  targets.forEach(wrapper => {
    if (wrapper.querySelector('.code-copy-btn')) return // already has one
    const codeEl = wrapper.querySelector('code')
    if (!codeEl) return

    const btn = document.createElement('button')
    btn.className = 'code-copy-btn'
    btn.title = 'Copy to clipboard'
    btn.innerHTML = COPY_SVG
    btn.addEventListener('click', async () => {
      const text = codeEl.textContent || ''
      try {
        await copyToClipboard(text)
        btn.innerHTML = CHECK_SVG
        btn.classList.add('copied')
        setTimeout(() => {
          btn.innerHTML = COPY_SVG
          btn.classList.remove('copied')
        }, 2000)
      } catch (e) {
        console.warn('Copy failed:', e)
      }
    })
    wrapper.appendChild(btn)
  })
}

const prevNext = computed(() => getPrevNext(props.slug))
const currentDoc = computed(() => docsBySlug[props.slug])

watch(() => props.slug, loadContent)
onMounted(loadContent)

// Clean up mounted diagram apps on unmount
onUnmounted(() => {
  mountedDiagramApps.forEach(app => app.unmount())
  mountedDiagramApps.length = 0
})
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
