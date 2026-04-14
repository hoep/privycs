<script setup>
import { ref, watch, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import { blogPosts } from '../docs-blog.js'
import { SunIcon, MoonIcon, ArrowLeftIcon, ClockIcon, ClipboardDocumentIcon } from '@heroicons/vue/24/outline'

const props = defineProps({
  isDark: { type: Boolean, default: false }
})
const emit = defineEmits(['toggleTheme'])

const route = useRoute()
const router = useRouter()
const content = ref('')
const loading = ref(true)
const post = ref(null)

async function loadPost() {
  const slug = route.params.slug
  post.value = blogPosts.find(p => p.slug === slug)

  if (!post.value) {
    router.push('/blog')
    return
  }

  loading.value = true
  try {
    const response = await fetch(`/blog/${slug}.md`)
    if (!response.ok) throw new Error('Not found')
    const markdown = await response.text()
    // Remove first heading (we show it separately)
    const lines = markdown.split('\n')
    let startIdx = 0
    if (lines[0]?.startsWith('# ')) startIdx = 1
    while (startIdx < lines.length && lines[startIdx]?.trim() === '') startIdx++
    // Parse markdown normally
    let html = marked.parse(lines.slice(startIdx).join('\n'))
    // Replace mermaid code blocks with <div class="mermaid"> for startOnLoad rendering
    html = html.replace(/<pre><code class="language-mermaid">([\s\S]*?)<\/code><\/pre>/g, (match, encoded) => {
      const tmp = document.createElement('textarea')
      tmp.innerHTML = encoded
      return `<div class="mermaid">${tmp.value}</div>`
    })
    content.value = html
    await nextTick()
    addCopyButtonsToBlogPost()
    // Load mermaid from CDN and render (same approach as the working test page)
    renderMermaidViaCDN()
  } catch (e) {
    content.value = '<p>Blog post not found.</p>'
  } finally {
    loading.value = false
  }
}

function copyToClipboard(text) {
  if (navigator.clipboard && window.isSecureContext) {
    return navigator.clipboard.writeText(text)
  }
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

function renderMermaidViaCDN() {
  // Wait 500ms for Vue to fully commit v-html to the DOM
  setTimeout(() => {
    const els = document.querySelectorAll('.mermaid')
    if (!els.length) return

    const isDark = document.documentElement.classList.contains('dark')
    function doRender() {
      window.mermaid.initialize({
        startOnLoad: false,
        securityLevel: 'loose',
        theme: 'base',
        themeVariables: {
          primaryColor: isDark ? '#134e4a' : '#ccfbf1',
          primaryTextColor: isDark ? '#f0fdfa' : '#0f172a',
          primaryBorderColor: isDark ? '#0d9488' : '#14b8a6',
          secondaryColor: isDark ? '#1e293b' : '#f1f5f9',
          secondaryTextColor: isDark ? '#e2e8f0' : '#334155',
          secondaryBorderColor: isDark ? '#475569' : '#cbd5e1',
          tertiaryColor: isDark ? '#0f172a' : '#ffffff',
          lineColor: isDark ? '#64748b' : '#94a3b8',
          textColor: isDark ? '#e2e8f0' : '#0f172a',
          mainBkg: isDark ? '#1e293b' : '#ffffff',
          nodeBorder: isDark ? '#0d9488' : '#14b8a6',
          clusterBkg: isDark ? '#0f172a' : '#f8fafc',
          clusterBorder: isDark ? '#334155' : '#e2e8f0',
          titleColor: isDark ? '#f0fdfa' : '#0f172a',
          edgeLabelBackground: isDark ? '#1e293b' : '#ffffff',
          fontSize: '14px',
        },
      })
      window.mermaid.run({ querySelector: '.mermaid' }).catch(() => {})
    }

    if (window.mermaid) {
      doRender()
      return
    }
    const script = document.createElement('script')
    script.src = 'https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js'
    script.onload = doRender
    document.head.appendChild(script)
  }, 500)
}

function addCopyButtonsToBlogPost() {
  const article = document.querySelector('article')
  if (!article) return
  article.querySelectorAll('pre').forEach(pre => {
    if (pre.closest('.code-block-wrapper')) return
    const wrapper = document.createElement('div')
    wrapper.className = 'code-block-wrapper'
    pre.parentNode.insertBefore(wrapper, pre)
    wrapper.appendChild(pre)
    const btn = document.createElement('button')
    btn.className = 'code-copy-btn'
    btn.title = 'Copy to clipboard'
    btn.innerHTML = `<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-4 h-4"><path stroke-linecap="round" stroke-linejoin="round" d="M15.666 3.888A2.25 2.25 0 0 0 13.5 2.25h-3c-1.03 0-1.9.693-2.166 1.638m7.332 0c.055.194.084.4.084.612v0a.75.75 0 0 1-.75.75H9.75a.75.75 0 0 1-.75-.75v0c0-.212.03-.418.084-.612m7.332 0c.646.049 1.288.11 1.927.184 1.1.128 1.907 1.077 1.907 2.185V19.5a2.25 2.25 0 0 1-2.25 2.25H6.75A2.25 2.25 0 0 1 4.5 19.5V6.257c0-1.108.806-2.057 1.907-2.185a48.208 48.208 0 0 1 1.927-.184" /></svg>`
    const checkSvg = `<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor" class="w-4 h-4"><path stroke-linecap="round" stroke-linejoin="round" d="m4.5 12.75 6 6 9-13.5" /></svg>`
    btn.addEventListener('click', async () => {
      const code = pre.querySelector('code')?.textContent || pre.textContent || ''
      try {
        await copyToClipboard(code)
        const originalHtml = btn.innerHTML
        btn.innerHTML = checkSvg
        btn.classList.add('copied')
        setTimeout(() => { btn.innerHTML = originalHtml; btn.classList.remove('copied') }, 2000)
      } catch (e) { console.warn('Copy failed:', e) }
    })
    wrapper.appendChild(btn)
  })
}

watch(() => route.params.slug, loadPost)
onMounted(loadPost)

// Find prev/next posts
const postIndex = ref(0)
watch(post, (p) => {
  if (p) postIndex.value = blogPosts.findIndex(bp => bp.slug === p.slug)
})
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
            <router-link to="/blog" class="px-3 py-1.5 text-sm text-text-secondary hover:text-text transition-colors">Blog</router-link>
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
      <div class="max-w-3xl mx-auto px-4 sm:px-6 lg:px-8">
        <!-- Back link -->
        <router-link to="/blog" class="inline-flex items-center gap-1 text-sm text-text-secondary hover:text-primary-600 mb-8 transition-colors">
          <ArrowLeftIcon class="w-4 h-4" />
          Back to Blog
        </router-link>

        <!-- Loading -->
        <div v-if="loading" class="flex justify-center py-20">
          <div class="animate-spin w-8 h-8 border-2 border-primary-600 border-t-transparent rounded-full"></div>
        </div>

        <!-- Post -->
        <article v-else-if="post">
          <div class="flex items-center gap-3 mb-6">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-primary-600/10 text-primary-600 dark:text-primary-400">
              {{ post.category }}
            </span>
            <span class="text-sm text-text-tertiary flex items-center gap-1">
              <ClockIcon class="w-3.5 h-3.5" />
              {{ post.readTime }}
            </span>
            <span class="text-sm text-text-tertiary">{{ post.date }}</span>
          </div>

          <h1 class="text-3xl sm:text-4xl font-bold text-text mb-8 leading-tight">{{ post.title }}</h1>

          <div class="prose-docs" v-html="content"></div>

          <!-- Prev/Next -->
          <div class="mt-16 pt-8 border-t border-border flex justify-between gap-4">
            <router-link
              v-if="postIndex > 0"
              :to="'/blog/' + blogPosts[postIndex - 1].slug"
              class="flex-1 p-4 rounded-xl border border-border hover:bg-surface-hover transition-colors group"
            >
              <div class="text-xs text-text-tertiary mb-1">Previous</div>
              <div class="text-sm font-medium text-text group-hover:text-primary-600 line-clamp-2">{{ blogPosts[postIndex - 1].title }}</div>
            </router-link>
            <div v-else class="flex-1"></div>

            <router-link
              v-if="postIndex < blogPosts.length - 1"
              :to="'/blog/' + blogPosts[postIndex + 1].slug"
              class="flex-1 p-4 rounded-xl border border-border hover:bg-surface-hover transition-colors group text-right"
            >
              <div class="text-xs text-text-tertiary mb-1">Next</div>
              <div class="text-sm font-medium text-text group-hover:text-primary-600 line-clamp-2">{{ blogPosts[postIndex + 1].title }}</div>
            </router-link>
            <div v-else class="flex-1"></div>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>
