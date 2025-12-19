<script setup>
import { ref } from 'vue'
import {
  BookOpenIcon,
  ShieldCheckIcon,
  ServerStackIcon,
  SignalIcon,
  Bars3Icon,
  XMarkIcon
} from '@heroicons/vue/24/outline'
import MarkdownRenderer from '@/components/MarkdownRenderer.vue'

const sidebarOpen = ref(false)
const currentDoc = ref('/doku/PLATFORM_OVERVIEW.md') // Default starting page

const navigation = [
  { name: 'Platform Overview', href: '#', file: '/doku/PLATFORM_OVERVIEW.md', icon: BookOpenIcon },
  { name: 'WireGuard Management', href: '#', file: '/doku/WIREGUARD_MANAGEMENT.md', icon: ServerStackIcon },
  { name: 'Threat Detection', href: '#', file: '/doku/THREAT_DETECTION.md', icon: ShieldCheckIcon },
  { name: 'Routing & Overlays', href: '#', file: '/doku/PLATFORM_OVERVIEW.md', icon: SignalIcon }, // Re-using Overview for now as specific routing doc wasn't found, or use a placeholder
]

const selectDoc = (file) => {
  currentDoc.value = file
  sidebarOpen.value = false
}
</script>

<template>
  <div class="h-screen flex overflow-hidden bg-white dark:bg-slate-900">
    <!-- Off-canvas menu for mobile -->
    <div v-if="sidebarOpen" class="relative z-50 lg:hidden" role="dialog" aria-modal="true">
      <div class="fixed inset-0 bg-gray-900/80" @click="sidebarOpen = false"></div>
      <div class="fixed inset-0 flex">
        <div class="relative mr-16 flex w-full max-w-xs flex-1 transform transition-all duration-300 ease-in-out">
          <div class="flex flex-col grow overflow-y-auto bg-slate-900 px-6 pb-2 ring-1 ring-white/10">
             <div class="flex h-16 shrink-0 items-center">
                <span class="font-bold text-xl text-white">PrivyCS Docs</span>
             </div>
             <nav class="flex-1 flex flex-col">
                <ul role="list" class="flex flex-1 flex-col gap-y-7">
                   <li>
                      <ul role="list" class="-mx-2 space-y-1">
                         <li v-for="item in navigation" :key="item.name">
                            <button @click="selectDoc(item.file)"
                                :class="[currentDoc === item.file ? 'bg-indigo-700 text-white' : 'text-gray-400 hover:text-white hover:bg-indigo-700', 'group flex gap-x-3 rounded-md p-2 text-sm leading-6 font-semibold w-full text-left']">
                               <component :is="item.icon" class="h-6 w-6 shrink-0" aria-hidden="true" />
                               {{ item.name }}
                            </button>
                         </li>
                      </ul>
                   </li>
                </ul>
             </nav>
          </div>
          <button type="button" class="absolute left-full top-0 flex w-16 justify-center pt-5" @click="sidebarOpen = false">
             <span class="sr-only">Close sidebar</span>
             <XMarkIcon class="h-6 w-6 text-white" aria-hidden="true" />
          </button>
        </div>
      </div>
    </div>

    <!-- Static sidebar for desktop -->
    <div class="hidden lg:fixed lg:inset-y-0 lg:z-50 lg:flex lg:w-72 lg:flex-col">
       <div class="flex grow flex-col gap-y-5 overflow-y-auto bg-slate-900 px-6 pb-4 border-r border-white/5">
          <div class="flex h-16 shrink-0 items-center gap-2">
             <div class="h-8 w-8 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center">
                <span class="text-white font-bold text-lg">P</span>
             </div>
             <span class="font-bold text-xl text-white tracking-tight">PrivyCS Docs</span>
          </div>
          <nav class="flex flex-1 flex-col">
             <ul role="list" class="flex flex-1 flex-col gap-y-7">
                <li>
                   <ul role="list" class="-mx-2 space-y-1">
                      <li v-for="item in navigation" :key="item.name">
                         <button @click="selectDoc(item.file)"
                           :class="[currentDoc === item.file ? 'bg-indigo-500/10 text-indigo-400 ring-1 ring-inset ring-indigo-500/20' : 'text-gray-400 hover:text-white hover:bg-slate-800', 'group flex gap-x-3 rounded-md p-2 text-sm leading-6 font-semibold w-full text-left transition-all']">
                            <component :is="item.icon" class="h-6 w-6 shrink-0" aria-hidden="true" />
                            {{ item.name }}
                         </button>
                      </li>
                   </ul>
                </li>
                 <li class="mt-auto">
                    <router-link to="/" class="group -mx-2 flex gap-x-3 rounded-md p-2 text-sm leading-6 font-semibold text-gray-400 hover:bg-slate-800 hover:text-white">
                        <span class="truncate">← Back to Home</span>
                    </router-link>
                 </li>
             </ul>
          </nav>
       </div>
    </div>

    <!-- Main area -->
    <div class="flex flex-1 flex-col lg:pl-72 h-full">
      <div class="sticky top-0 z-40 flex h-16 shrink-0 items-center justify-between gap-x-4 border-b border-gray-200 dark:border-slate-700 bg-white dark:bg-slate-900 px-4 shadow-sm sm:gap-x-6 sm:px-6 lg:hidden">
         <button type="button" class="-m-2.5 p-2.5 text-gray-700 dark:text-gray-200" @click="sidebarOpen = true">
            <span class="sr-only">Open sidebar</span>
            <Bars3Icon class="h-6 w-6" aria-hidden="true" />
         </button>
         <span class="font-semibold text-gray-900 dark:text-white">Documentation</span>
      </div>

      <main class="flex-1 overflow-y-auto bg-white dark:bg-slate-900">
         <div class="mx-auto max-w-4xl px-4 py-10 sm:px-6 lg:px-8 lg:py-12">
            <!-- Documentation Content -->
            <div class="prose prose-slate dark:prose-invert max-w-none">
               <MarkdownRenderer :src="currentDoc" />
            </div>
         </div>
      </main>
    </div>
  </div>
</template>
