<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900">
    <!-- Header -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6 py-6">
        <div class="flex items-center justify-between">
          <div>
            <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
              {{ currentMode === 'help' ? 'Hilfe' : 'Documentation' }}
            </h1>
            <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
              {{ currentMode === 'help' ? 'Administrator-Anleitungen und Hilfe' : 'Technical platform documentation' }}
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Mode Tabs -->
    <div class="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-6">
        <nav class="flex space-x-8">
          <button
            @click="switchMode('help')"
            :class="[
              'flex items-center space-x-2 py-4 px-1 border-b-2 text-sm font-medium transition-colors',
              currentMode === 'help'
                ? 'border-blue-500 text-blue-600 dark:text-blue-400'
                : 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300'
            ]"
          >
            <QuestionMarkCircleIcon class="h-5 w-5" />
            <span>Hilfe (Deutsch)</span>
          </button>
          <button
            @click="switchMode('docs')"
            :class="[
              'flex items-center space-x-2 py-4 px-1 border-b-2 text-sm font-medium transition-colors',
              currentMode === 'docs'
                ? 'border-blue-500 text-blue-600 dark:text-blue-400'
                : 'border-transparent text-gray-500 dark:text-gray-400 hover:text-gray-700 dark:hover:text-gray-300 hover:border-gray-300'
            ]"
          >
            <BookOpenIcon class="h-5 w-5" />
            <span>Technical Docs</span>
          </button>
        </nav>
      </div>
    </div>

    <div class="max-w-7xl mx-auto px-6 py-8">
      <div class="flex gap-6">
        <!-- Sidebar with document list -->
        <div class="w-80 flex-shrink-0">
          <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 sticky top-6">
            <!-- Search box -->
            <div class="p-4 border-b border-gray-200 dark:border-gray-700">
              <div class="relative">
                <MagnifyingGlassIcon class="absolute left-3 top-1/2 transform -translate-y-1/2 h-5 w-5 text-gray-400" />
                <input
                  v-model="searchQuery"
                  type="text"
                  :placeholder="currentMode === 'help' ? 'Hilfe durchsuchen...' : 'Search documentation...'"
                  class="w-full pl-10 pr-4 py-2 bg-gray-50 dark:bg-gray-900 border border-gray-300 dark:border-gray-600 rounded-lg text-sm text-gray-900 dark:text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
            </div>

            <!-- Document list -->
            <nav class="p-2 max-h-[calc(100vh-280px)] overflow-y-auto">
              <div v-for="doc in filteredDocuments" :key="doc.file" class="mb-1">
                <button
                  @click="selectDocument(doc)"
                  :class="[
                    'w-full text-left px-3 py-2 rounded-md text-sm transition-colors',
                    selectedDocument?.file === doc.file
                      ? 'bg-blue-50 dark:bg-blue-900/20 text-blue-600 dark:text-blue-400 font-medium'
                      : 'text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-700'
                  ]"
                >
                  <div class="flex items-center gap-2">
                    <component :is="doc.icon || DocumentTextIcon" class="h-4 w-4 flex-shrink-0" />
                    <span class="truncate">{{ doc.title }}</span>
                  </div>
                  <p v-if="doc.description" class="mt-1 text-xs text-gray-500 dark:text-gray-400 truncate">
                    {{ doc.description }}
                  </p>
                </button>
              </div>

              <!-- No results -->
              <div v-if="filteredDocuments.length === 0" class="p-4 text-center text-sm text-gray-500 dark:text-gray-400">
                {{ currentMode === 'help' ? 'Keine Hilfe gefunden' : 'No documentation found' }}
              </div>
            </nav>
          </div>
        </div>

        <!-- Main content area -->
        <div class="flex-1 min-w-0">
          <!-- Loading state -->
          <div v-if="loading" class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-8">
            <div class="flex items-center justify-center">
              <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
              <span class="ml-3 text-gray-600 dark:text-gray-400">
                {{ currentMode === 'help' ? 'Hilfe wird geladen...' : 'Loading documentation...' }}
              </span>
            </div>
          </div>

          <!-- Error state -->
          <div v-else-if="error" class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-red-200 dark:border-red-800 p-8">
            <div class="flex items-center gap-3 text-red-600 dark:text-red-400">
              <ExclamationTriangleIcon class="h-6 w-6" />
              <div>
                <p class="font-medium">
                  {{ currentMode === 'help' ? 'Fehler beim Laden der Hilfe' : 'Failed to load documentation' }}
                </p>
                <p class="text-sm mt-1">{{ error }}</p>
              </div>
            </div>
          </div>

          <!-- Document content -->
          <div v-else-if="selectedDocument && markdownContent" class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700">
            <!-- Document header -->
            <div class="px-6 py-4 border-b border-gray-200 dark:border-gray-700">
              <h2 class="text-xl font-bold text-gray-900 dark:text-white">{{ selectedDocument.title }}</h2>
              <p v-if="selectedDocument.description" class="mt-1 text-sm text-gray-500 dark:text-gray-400">
                {{ selectedDocument.description }}
              </p>
            </div>

            <!-- Markdown content -->
            <div class="prose prose-slate dark:prose-invert max-w-none p-6" v-html="markdownContent"></div>
          </div>

          <!-- Welcome state -->
          <div v-else class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 p-12">
            <div class="text-center">
              <component :is="currentMode === 'help' ? QuestionMarkCircleIcon : DocumentTextIcon" class="mx-auto h-16 w-16 text-gray-400" />
              <h3 class="mt-4 text-lg font-medium text-gray-900 dark:text-white">
                {{ currentMode === 'help' ? 'Willkommen zur Privycs Hilfe' : 'Welcome to Privycs Documentation' }}
              </h3>
              <p class="mt-2 text-sm text-gray-500 dark:text-gray-400 max-w-md mx-auto">
                {{ currentMode === 'help'
                  ? 'Wählen Sie ein Hilfethema aus der Seitenleiste für detaillierte Anleitungen und Erklärungen.'
                  : 'Select a document from the sidebar to view comprehensive technical guides and API references.'
                }}
              </p>
              <button
                @click="selectDocument(currentDocuments[0])"
                class="mt-6 inline-flex items-center px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm font-medium transition-colors"
              >
                <BookOpenIcon class="h-5 w-5 mr-2" />
                {{ currentMode === 'help' ? 'Start: Willkommen' : 'Start with Platform Overview' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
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

// Current mode: 'help' (German admin help) or 'docs' (English technical docs)
const currentMode = ref<'help' | 'docs'>('help')

// German Help Documents (Admin guides)
const helpDocuments = ref<DocumentItem[]>([
  {
    file: '00_START.md',
    title: 'Willkommen & Erste Schritte',
    description: 'Einstieg in Privycs - Was kann das System',
    icon: HomeIcon
  },
  {
    file: '01_DASHBOARD.md',
    title: 'Dashboard verstehen',
    description: 'Metriken, Live-Status und Überwachung',
    icon: ChartBarIcon
  },
  {
    file: '02_SERVERS.md',
    title: 'Server-Verwaltung',
    description: 'Server hinzufügen, konfigurieren und überwachen',
    icon: ServerIcon
  },
  {
    file: '03_VPN_INTERFACES.md',
    title: 'VPN-Schnittstellen',
    description: 'WireGuard Interfaces erstellen und verwalten',
    icon: GlobeAltIcon
  },
  {
    file: '04_VPN_PEERS.md',
    title: 'VPN-Clients (Peers)',
    description: 'Clients verbinden und verwalten',
    icon: UsersIcon
  },
  {
    file: '05_ROUTING.md',
    title: 'Netzwerk-Routing',
    description: '4-Ebenen Routing-System erklärt',
    icon: ArrowsRightLeftIcon
  },
  {
    file: '06_SECURITY.md',
    title: 'Sicherheit',
    description: 'Bedrohungsüberwachung und Schutzmaßnahmen',
    icon: ShieldCheckIcon
  },
  {
    file: '07_ALERTS.md',
    title: 'Benachrichtigungen',
    description: 'Alerts verstehen und verwalten',
    icon: BellIcon
  },
  {
    file: '08_USERS.md',
    title: 'Benutzerverwaltung',
    description: 'Benutzer, Rollen und Berechtigungen',
    icon: UserGroupIcon
  },
  {
    file: '09_SETTINGS.md',
    title: 'System-Einstellungen',
    description: 'SSL, E-Mail, OAuth und Tools',
    icon: Cog6ToothIcon
  },
  {
    file: '10_TROUBLESHOOTING.md',
    title: 'Problemlösung',
    description: 'Häufige Probleme und Lösungen',
    icon: WrenchScrewdriverIcon
  },
  {
    file: '11_BEST_PRACTICES.md',
    title: 'Best Practices',
    description: 'Empfehlungen und Optimierungen',
    icon: LightBulbIcon
  }
])

// Technical Documentation (English developer docs)
const technicalDocuments = ref<DocumentItem[]>([
  {
    file: 'INDEX.md',
    title: 'Documentation Index',
    description: 'Complete navigation and overview'
  },
  {
    file: 'PLATFORM_OVERVIEW.md',
    title: 'Platform Overview',
    description: 'Complete system architecture and capabilities'
  },
  {
    file: 'ROUTING_CONCEPTS.md',
    title: 'Routing Architecture',
    description: '4-layer routing system design'
  },
  {
    file: 'WIREGUARD_MANAGEMENT.md',
    title: 'WireGuard Management',
    description: 'Interface and peer management'
  },
  {
    file: 'WIREGUARD_INTERFACE_TYPES.md',
    title: 'Interface Types',
    description: 'Full-Tunnel, Site-to-Site, Overlay'
  },
  {
    file: 'THREAT_DETECTION.md',
    title: 'Threat Detection',
    description: 'Suricata IDS and CrowdSec integration'
  },
  {
    file: 'API_REFERENCE.md',
    title: 'API Reference',
    description: 'Complete REST API documentation'
  },
  {
    file: 'VPN_FEATURES_ROADMAP.md',
    title: 'VPN Features Roadmap',
    description: 'Planned VPN enhancements'
  },
  {
    file: 'INSTALLATION_GUIDE.md',
    title: 'Installation Guide',
    description: 'System installation and setup'
  },
  {
    file: 'DATABASE_SCHEMA.md',
    title: 'Database Schema',
    description: 'Complete database documentation'
  },
  {
    file: 'WEBSOCKET_PROTOCOL.md',
    title: 'WebSocket Protocol',
    description: 'Agent-Gateway communication'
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
      throw new Error(`Failed to load document: ${response.statusText}`)
    }

    const markdown = await response.text()

    // Parse markdown to HTML
    const html = await marked.parse(markdown)

    // Sanitize HTML to prevent XSS
    markdownContent.value = DOMPurify.sanitize(html)

    loading.value = false
  } catch (err) {
    console.error('Error loading documentation:', err)
    error.value = err instanceof Error ? err.message : 'Unknown error occurred'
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
  @apply text-3xl font-bold text-gray-900 dark:text-white mt-8 mb-4;
}

.prose :deep(h2) {
  @apply text-2xl font-bold text-gray-900 dark:text-white mt-6 mb-3 pb-2 border-b border-gray-200 dark:border-gray-700;
}

.prose :deep(h3) {
  @apply text-xl font-semibold text-gray-900 dark:text-white mt-5 mb-2;
}

.prose :deep(h4) {
  @apply text-lg font-semibold text-gray-900 dark:text-white mt-4 mb-2;
}

.prose :deep(p) {
  @apply text-gray-700 dark:text-gray-300 my-3 leading-relaxed;
}

.prose :deep(a) {
  @apply text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 underline;
}

.prose :deep(code) {
  @apply bg-gray-100 dark:bg-gray-900 text-sm px-1.5 py-0.5 rounded font-mono text-red-600 dark:text-red-400;
}

.prose :deep(pre) {
  @apply bg-gray-900 dark:bg-gray-950 text-gray-100 p-4 rounded-lg overflow-x-auto my-4;
}

.prose :deep(pre code) {
  @apply bg-transparent text-gray-100 px-0 py-0;
}

.prose :deep(ul) {
  @apply list-disc list-inside my-3 text-gray-700 dark:text-gray-300;
}

.prose :deep(ol) {
  @apply list-decimal list-inside my-3 text-gray-700 dark:text-gray-300;
}

.prose :deep(li) {
  @apply my-1;
}

.prose :deep(blockquote) {
  @apply border-l-4 border-gray-300 dark:border-gray-600 pl-4 italic text-gray-600 dark:text-gray-400 my-4;
}

.prose :deep(table) {
  @apply w-full border-collapse my-4;
}

.prose :deep(th) {
  @apply bg-gray-100 dark:bg-gray-800 border border-gray-300 dark:border-gray-600 px-4 py-2 text-left font-semibold text-gray-900 dark:text-white;
}

.prose :deep(td) {
  @apply border border-gray-300 dark:border-gray-600 px-4 py-2 text-gray-700 dark:text-gray-300;
}

.prose :deep(hr) {
  @apply border-gray-300 dark:border-gray-600 my-6;
}

.prose :deep(strong) {
  @apply font-semibold text-gray-900 dark:text-white;
}

.prose :deep(em) {
  @apply italic;
}
</style>
