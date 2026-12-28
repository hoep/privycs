<template>
  <div class="min-h-screen">
    <!-- Header -->
    <div class="pt-2">
      <div class="py-6">
        <div class="flex items-center justify-between">
          <div>
            <span class="ekg">// {{ currentMode === 'help' ? 'HELP' : 'DOCUMENTATION' }}</span>
              <h1 class="text-2xl font-bold text-text">
              {{ currentMode === 'help' ? 'Help' : 'Documentation' }}
            </h1>
            <p class="mt-1 text-sm text-text-secondary">
              {{ currentMode === 'help' ? 'Administrator guides and help resources' : 'Technical platform documentation' }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Mode Tabs -->
    <div class="pt-2">
      <div class="">
        <nav class="tabs">
          <button
            @click="switchMode('help')"
            :class="[
              'flex items-center space-x-2 py-4 px-1 border-b-2 text-sm font-medium transition-colors',
              currentMode === 'help'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border'
            ]"
          >
            <QuestionMarkCircleIcon class="h-5 w-5" />
            <span>Help</span>
          </button>
          <button
            @click="switchMode('docs')"
            :class="[
              'flex items-center space-x-2 py-4 px-1 border-b-2 text-sm font-medium transition-colors',
              currentMode === 'docs'
                ? 'border-primary-500 text-primary-600 dark:text-primary-400'
                : 'border-transparent text-text-secondary hover:text-text hover:border-border'
            ]"
          >
            <BookOpenIcon class="h-5 w-5" />
            <span>Technical Docs</span>
          </button>
        </nav>
      </div>
    </div>

    <div class="py-8">
      <div class="flex flex-col lg:flex-row gap-6">
        <!-- Sidebar with document list -->
        <div class="w-full lg:w-80 flex-shrink-0">
          <div class="bg-surface rounded-lg shadow-sm border border-border lg:sticky lg:top-6">
            <!-- Search box -->
            <div class="p-4 border-b border-border">
              <div class="relative">
                <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-5 w-5 text-text-tertiary" />
                <input
                  v-model="searchQuery"
                  type="text"
                  :placeholder="currentMode === 'help' ? 'Search help...' : 'Search documentation...'"
                  class="w-full pl-10 pr-4 py-2 bg-surface-secondary border border-border rounded-lg text-sm text-text placeholder-text-tertiary focus:outline-none focus:ring-2 focus:ring-primary-500"
                />
              </div>
            </div>

            <!-- Document list -->
            <nav v-scroll-hint class="p-2 max-h-[calc(100vh-280px)] overflow-y-auto">
              <div v-for="doc in filteredDocuments" :key="doc.file" class="mb-1">
                <button
                  @click="selectDocument(doc)"
                  :class="[
                    'w-full text-left px-3 py-2 rounded-md text-sm transition-colors',
                    selectedDocument?.file === doc.file
                      ? 'bg-primary-50 dark:bg-primary-900/20 text-primary-600 dark:text-primary-400 font-medium'
                      : 'text-text hover:bg-surface-tertiary'
                  ]"
                >
                  <div class="flex items-center gap-2">
                    <component :is="doc.icon || DocumentTextIcon" class="h-4 w-4 flex-shrink-0" />
                    <span class="truncate">{{ doc.title }}</span>
                  </div>
                  <p v-if="doc.description" class="mt-1 text-xs text-text-secondary truncate">
                    {{ doc.description }}
                  </p>
                </button>
              </div>

              <!-- No results -->
              <div v-if="filteredDocuments.length === 0" class="p-4 text-center text-sm text-text-secondary">
                {{ currentMode === 'help' ? 'No help found' : 'No documentation found' }}
              </div>
            </nav>
          </div>
        </div>

        <!-- Main content area -->
        <div class="flex-1 min-w-0">
          <!-- Loading state -->
          <div v-if="loading" class="bg-surface rounded-lg shadow-sm border border-border p-8">
            <div class="flex items-center justify-center">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
              <span class="ml-3 text-text-secondary">
                {{ currentMode === 'help' ? 'Loading help...' : 'Loading documentation...' }}
              </span>
            </div>
          </div>

          <!-- Error state -->
          <div v-else-if="error" class="bg-surface rounded-lg shadow-sm border border-error-200 dark:border-error-800 p-8">
            <div class="flex items-center gap-3 text-primary-600 dark:text-primary-400">
              <ExclamationTriangleIcon class="h-6 w-6" />
              <div>
                <p class="font-medium">
                  {{ currentMode === 'help' ? 'Failed to load help' : 'Failed to load documentation' }}
                </p>
                <p class="text-sm mt-1">{{ error }}</p>
              </div>
            </div>
          </div>

          <!-- Document content -->
          <div v-else-if="selectedDocument && markdownContent" class="bg-surface rounded-lg shadow-sm border border-border">
            <!-- Document header -->
            <div class="px-6 py-4 border-b border-border">
              <h2 class="text-xl font-bold text-text">{{ selectedDocument.title }}</h2>
              <p v-if="selectedDocument.description" class="mt-1 text-sm text-text-secondary">
                {{ selectedDocument.description }}
              </p>
            </div>

            <!-- Markdown content -->
            <div class="prose prose-slate dark:prose-invert max-w-none p-6" v-html="markdownContent"></div>
          </div>

          <!-- Welcome state -->
          <div v-else class="bg-surface rounded-lg shadow-sm border border-border p-12">
            <div class="text-center">
              <component :is="currentMode === 'help' ? QuestionMarkCircleIcon : DocumentTextIcon" class="mx-auto h-16 w-16 text-text-tertiary" />
              <h3 class="mt-4 text-lg font-medium text-text">
                {{ currentMode === 'help' ? 'Welcome to Privycs Help' : 'Welcome to Privycs Documentation' }}
              </h3>
              <p class="mt-2 text-sm text-text-secondary max-w-md mx-auto">
                {{ currentMode === 'help'
                  ? 'Select a help topic from the sidebar for detailed guides and explanations.'
                  : 'Select a document from the sidebar to view comprehensive technical guides and API references.'
                }}
              </p>
              <button
                @click="selectDocument(currentDocuments[0])"
                class="mt-6 inline-flex items-center px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg text-sm font-medium transition-colors"
              >
                <BookOpenIcon class="h-5 w-5 mr-2" />
                {{ currentMode === 'help' ? 'Start: Welcome & Overview' : 'Start with Platform Overview' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { tr } from '@/i18n'
import { ref, computed, onMounted } from 'vue'
import {
  DocumentTextIcon,
  MagnifyingGlassIcon,
  ExclamationTriangleIcon,
  BookOpenIcon,
  QuestionMarkCircleIcon,
  HomeIcon,
  ChartBarIcon,
  ServerIcon,
  GlobeAltIcon,
  UsersIcon,
  ArrowsRightLeftIcon,
  ShieldCheckIcon,
  BellIcon,
  UserGroupIcon,
  Cog6ToothIcon,
  WrenchScrewdriverIcon,
  LightBulbIcon
} from '@heroicons/vue/24/outline'
import { marked } from 'marked'
import DOMPurify from 'dompurify'

interface DocumentItem {
  file: string
  title: string
  description: string
  icon?: any
}

// Current mode: 'help' (admin help) or 'docs' (technical docs)
const currentMode = ref<'help' | 'docs'>('help')

// Help Documents (Admin guides)
const helpDocuments = ref<DocumentItem[]>([
  {
    file: '00_START.md',
    title: tr('Welcome & Getting Started'),
    description: tr('Introduction to Privycs - What the system can do'),
    icon: HomeIcon
  },
  {
    file: '01_DASHBOARD.md',
    title: tr('Understanding Dashboard'),
    description: tr('Metrics, live status and monitoring'),
    icon: ChartBarIcon
  },
  {
    file: '02_SERVERS.md',
    title: tr('Server Management'),
    description: tr('Add, configure and monitor servers'),
    icon: ServerIcon
  },
  {
    file: '03_VPN_INTERFACES.md',
    title: tr('VPN Interfaces'),
    description: tr('Create and manage WireGuard interfaces'),
    icon: GlobeAltIcon
  },
  {
    file: '04_VPN_PEERS.md',
    title: tr('VPN Clients (Peers)'),
    description: tr('Connect and manage clients'),
    icon: UsersIcon
  },
  {
    file: '05_ROUTING.md',
    title: tr('Network Routing'),
    description: tr('4-layer routing system explained'),
    icon: ArrowsRightLeftIcon
  },
  {
    file: '06_SECURITY.md',
    title: tr('Security'),
    description: tr('Threat monitoring and protection measures'),
    icon: ShieldCheckIcon
  },
  {
    file: '07_ALERTS.md',
    title: tr('Notifications'),
    description: tr('Understand and manage alerts'),
    icon: BellIcon
  },
  {
    file: '08_USERS.md',
    title: tr('User Management'),
    description: tr('Users, roles and permissions'),
    icon: UserGroupIcon
  },
  {
    file: '09_SETTINGS.md',
    title: tr('System Settings'),
    description: tr('SSL, Email, OAuth and Tools'),
    icon: Cog6ToothIcon
  },
  {
    file: '10_TROUBLESHOOTING.md',
    title: tr('Troubleshooting'),
    description: tr('Common problems and solutions'),
    icon: WrenchScrewdriverIcon
  },
  {
    file: '11_BEST_PRACTICES.md',
    title: tr('Best Practices'),
    description: tr('Recommendations and optimizations'),
    icon: LightBulbIcon
  }
])

// Technical Documentation (English developer docs)
const technicalDocuments = ref<DocumentItem[]>([
  {
    file: 'INDEX.md',
    title: tr('Documentation Index'),
    description: tr('Complete navigation and overview')
  },
  {
    file: 'PLATFORM_OVERVIEW.md',
    title: tr('Platform Overview'),
    description: tr('Complete system architecture and capabilities')
  },
  {
    file: 'ROUTING_CONCEPTS.md',
    title: tr('Routing Architecture'),
    description: tr('4-layer routing system design')
  },
  {
    file: 'WIREGUARD_MANAGEMENT.md',
    title: tr('WireGuard Management'),
    description: tr('Interface and peer management')
  },
  {
    file: 'WIREGUARD_INTERFACE_TYPES.md',
    title: tr('Interface Types'),
    description: tr('Full-Tunnel, Site-to-Site, Overlay')
  },
  {
    file: 'THREAT_DETECTION.md',
    title: tr('Threat Detection'),
    description: tr('Suricata IDS and CrowdSec integration')
  },
  {
    file: 'API_REFERENCE.md',
    title: tr('API Reference'),
    description: tr('Complete REST API documentation')
  },
  {
    file: 'VPN_FEATURES_ROADMAP.md',
    title: tr('VPN Features Roadmap'),
    description: tr('Planned VPN enhancements')
  },
  {
    file: 'INSTALLATION_GUIDE.md',
    title: tr('Installation Guide'),
    description: tr('System installation and setup')
  },
  {
    file: 'DATABASE_SCHEMA.md',
    title: tr('Database Schema'),
    description: tr('Complete database documentation')
  },
  {
    file: 'WEBSOCKET_PROTOCOL.md',
    title: tr('WebSocket Protocol'),
    description: tr('Agent-Gateway communication')
  }
])

// State
const searchQuery = ref('')
const selectedDocument = ref<DocumentItem | null>(null)
const markdownContent = ref('')
const loading = ref(false)
const error = ref('')

// Computed
const currentDocuments = computed(() => {
  return currentMode.value === 'help' ? helpDocuments.value : technicalDocuments.value
})

const filteredDocuments = computed(() => {
  if (!searchQuery.value.trim()) {
    return currentDocuments.value
  }

  const query = searchQuery.value.toLowerCase()
  return currentDocuments.value.filter(doc =>
    doc.title.toLowerCase().includes(query) ||
    doc.description.toLowerCase().includes(query) ||
    doc.file.toLowerCase().includes(query)
  )
})

const currentFolder = computed(() => {
  return currentMode.value === 'help' ? 'help' : 'doku'
})

// Configure marked for better code highlighting
marked.setOptions({
  gfm: true,
  breaks: true,
  headerIds: true,
  mangle: false
})

// Load documentation file
const loadDocument = async (doc: DocumentItem) => {
  loading.value = true
  error.value = ''
  markdownContent.value = ''

  try {
    // Fetch the markdown file from the correct folder
    const response = await fetch(`/${currentFolder.value}/${doc.file}`)

    if (!response.ok) {
      throw new Error(tr('Failed to load document: {0}', [response.statusText]))
    }

    const markdown = await response.text()

    // Parse markdown to HTML
    const html = await marked.parse(markdown)

    // Sanitize HTML to prevent XSS
    markdownContent.value = DOMPurify.sanitize(html)

    loading.value = false
  } catch (err) {
    console.error('Error loading documentation:', err)
    error.value = err instanceof Error ? err.message : tr('Unknown error occurred')
    loading.value = false
  }
}

// Select document
const selectDocument = (doc: DocumentItem) => {
  selectedDocument.value = doc
  loadDocument(doc)
}

// Switch between help and docs mode
const switchMode = (mode: 'help' | 'docs') => {
  currentMode.value = mode
  searchQuery.value = ''
  selectedDocument.value = null
  markdownContent.value = ''

  // Auto-load first document
  if (currentDocuments.value.length > 0) {
    selectDocument(currentDocuments.value[0])
  }
}

// Initialize - load first help document by default
onMounted(() => {
  // Load first help document as default
  if (helpDocuments.value.length > 0) {
    selectDocument(helpDocuments.value[0])
  }
})
</script>

<style scoped>
/* Custom scrollbar for sidebar */
nav::-webkit-scrollbar {
  width: 6px;
}

nav::-webkit-scrollbar-track {
  background: transparent;
}

nav::-webkit-scrollbar-thumb {
  background: rgba(156, 163, 175, 0.3);
  border-radius: 3px;
}

nav::-webkit-scrollbar-thumb:hover {
  background: rgba(156, 163, 175, 0.5);
}

/* Prose styles for markdown content */
.prose {
  color: inherit;
}

.prose :deep(h1) {
  @apply text-3xl font-bold text-text mt-8 mb-4;
}

.prose :deep(h2) {
  @apply text-2xl font-bold text-text mt-6 mb-3 pb-2 border-b border-border;
}

.prose :deep(h3) {
  @apply text-xl font-semibold text-text mt-5 mb-2;
}

.prose :deep(h4) {
  @apply text-lg font-semibold text-text mt-4 mb-2;
}

.prose :deep(p) {
  @apply text-text my-3 leading-relaxed;
}

.prose :deep(a) {
  @apply text-primary-600 dark:text-primary-400 hover:text-info-700 dark:hover:text-info-300 underline;
}

.prose :deep(code) {
  @apply bg-surface-secondary text-sm px-1.5 py-0.5 rounded font-mono text-primary-600 dark:text-primary-400;
}

.prose :deep(pre) {
  @apply bg-surface text-text p-4 rounded-lg overflow-x-auto my-4;
}

.prose :deep(pre code) {
  @apply bg-transparent text-inherit px-0 py-0;
}

.prose :deep(ul) {
  @apply list-disc list-inside my-3 text-text;
}

.prose :deep(ol) {
  @apply list-decimal list-inside my-3 text-text;
}

.prose :deep(li) {
  @apply my-1;
}

.prose :deep(blockquote) {
  @apply border-l-4 border-border pl-4 italic text-text-secondary my-4;
}

.prose :deep(table) {
  @apply w-full border-collapse my-4;
}

.prose :deep(th) {
  @apply bg-surface-tertiary border border-border px-4 py-2 text-left font-semibold text-text;
}

.prose :deep(td) {
  @apply border border-border px-4 py-2 text-text;
}

.prose :deep(hr) {
  @apply border-border my-6;
}

.prose :deep(strong) {
  @apply font-semibold text-text;
}

.prose :deep(em) {
  @apply italic;
}
</style>
