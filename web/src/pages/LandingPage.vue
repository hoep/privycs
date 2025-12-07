<script setup>
import { ref } from 'vue'
import {
  Dialog,
  DialogPanel,
  Disclosure,
  DisclosureButton,
  DisclosurePanel,
} from '@headlessui/vue'
import {
  Bars3Icon,
  XMarkIcon,
  ShieldCheckIcon,
  GlobeAltIcon,
  BoltIcon,
  CpuChipIcon,
  ServerIcon,
  UserGroupIcon
} from '@heroicons/vue/24/outline'

const mobileMenuOpen = ref(false)

const navigation = [
  { name: 'Product', href: '#product' },
  { name: 'Features', href: '#features' },
  { name: 'Security', href: '#security' },
  { name: 'Pricing', href: '#pricing' },
]

const features = [
  {
    name: 'Zero Trust Architecture',
    description: 'Never trust, always verify. Our advanced access control ensures that only authenticated and authorized users can access your resources.',
    icon: ShieldCheckIcon,
  },
  {
    name: 'Global Mesh Network',
    description: 'Deploy gateways instantly across multiple regions. Our smart routing protocol finds the fastest path for your traffic.',
    icon: GlobeAltIcon,
  },
  {
    name: 'Lightning Fast',
    description: 'Built on WireGuard® for high-performance, low-latency secure networking that doesn\'t slow you down.',
    icon: BoltIcon,
  },
  {
    name: 'Real-time Analytics',
    description: 'Gain deep visibility into your network traffic with instant metrics, threat detection, and audit logs.',
    icon: CpuChipIcon,
  },
  {
    name: 'Seamless Integration',
    description: 'Integrates with your existing identity providers (OIDC, SAML) and infrastructure without complex reconfiguration.',
    icon: ServerIcon,
  },
  {
    name: 'Team Management',
    description: 'Granular user management and role-based access control (RBAC) designed for growing engineering teams.',
    icon: UserGroupIcon,
  },
]
</script>

<template>
  <div class="bg-slate-900 text-white selection:bg-indigo-500 selection:text-white">
    <!-- Header -->
    <header class="absolute inset-x-0 top-0 z-50">
      <nav class="flex items-center justify-between p-6 lg:px-8" aria-label="Global">
        <div class="flex lg:flex-1">
          <a href="#" class="-m-1.5 p-1.5">
            <span class="sr-only">PrivyCS</span>
            <div class="flex items-center gap-3">
                 <img class="h-8 w-auto" src="https://tailwindui.com/img/logos/mark.svg?color=indigo&shade=500" alt="" />
                 <span class="text-xl font-bold tracking-tight text-white">PrivyCS</span>
            </div>
          </a>
        </div>
        <div class="flex lg:hidden">
          <button type="button" class="-m-2.5 inline-flex items-center justify-center rounded-md p-2.5 text-gray-300 hover:text-white" @click="mobileMenuOpen = true">
            <span class="sr-only">Open main menu</span>
            <Bars3Icon class="h-6 w-6" aria-hidden="true" />
          </button>
        </div>
        <div class="hidden lg:flex lg:gap-x-12">
          <a v-for="item in navigation" :key="item.name" :href="item.href" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors duration-200">{{ item.name }}</a>
           <router-link to="/docs" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors duration-200">Documentation</router-link>
        </div>
        <div class="hidden lg:flex lg:flex-1 lg:justify-end gap-4">
          <a href="#" class="text-sm font-semibold leading-6 text-white pt-2">Log in</a>
          <a href="#" class="rounded-full bg-indigo-600 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 transition-all">Get Started</a>
        </div>
      </nav>
      <Dialog as="div" class="lg:hidden" @close="mobileMenuOpen = false" :open="mobileMenuOpen">
        <div class="fixed inset-0 z-50" />
        <DialogPanel class="fixed inset-y-0 right-0 z-50 w-full overflow-y-auto bg-slate-900 px-6 py-6 sm:max-w-sm sm:ring-1 sm:ring-white/10">
          <div class="flex items-center justify-between">
            <a href="#" class="-m-1.5 p-1.5">
              <span class="sr-only">PrivyCS</span>
              <img class="h-8 w-auto" src="https://tailwindui.com/img/logos/mark.svg?color=indigo&shade=500" alt="" />
            </a>
            <button type="button" class="-m-2.5 rounded-md p-2.5 text-gray-400 hover:text-white" @click="mobileMenuOpen = false">
              <span class="sr-only">Close menu</span>
              <XMarkIcon class="h-6 w-6" aria-hidden="true" />
            </button>
          </div>
          <div class="mt-6 flow-root">
            <div class="-my-6 divide-y divide-gray-500/10">
              <div class="space-y-2 py-6">
                <a v-for="item in navigation" :key="item.name" :href="item.href" class="-mx-3 block rounded-lg px-3 py-2 text-base font-semibold leading-7 text-white hover:bg-slate-800">{{ item.name }}</a>
                <router-link to="/docs" class="-mx-3 block rounded-lg px-3 py-2 text-base font-semibold leading-7 text-white hover:bg-slate-800">Documentation</router-link>
              </div>
              <div class="py-6">
                <a href="#" class="-mx-3 block rounded-lg px-3 py-2.5 text-base font-semibold leading-7 text-white hover:bg-slate-800">Log in</a>
              </div>
            </div>
          </div>
        </DialogPanel>
      </Dialog>
    </header>

    <main>
      <!-- Hero section -->
      <div class="relative isolate pt-14">
        <svg class="absolute inset-0 -z-10 h-full w-full stroke-white/10 [mask-image:radial-gradient(100%_100%_at_top_right,white,transparent)]" aria-hidden="true">
          <defs>
            <pattern id="983e3e4c-de6d-4c3f-8d64-b9761d1534cc" width="200" height="200" x="50%" y="-1" patternUnits="userSpaceOnUse">
              <path d="M.5 200V.5H200" fill="none" />
            </pattern>
          </defs>
          <svg x="50%" y="-1" class="overflow-visible fill-gray-800/20">
            <path d="M-200 0h201v201h-201Z M600 0h201v201h-201Z M-400 600h201v201h-201Z M200 800h201v201h-201Z" stroke-width="0" />
          </svg>
          <rect width="100%" height="100%" stroke-width="0" fill="url(#983e3e4c-de6d-4c3f-8d64-b9761d1534cc)" />
        </svg>
        <div class="absolute left-[calc(50%-4rem)] top-10 -z-10 transform-gpu blur-3xl sm:left-[calc(50%-18rem)] lg:left-48 lg:top-[calc(50%-30rem)] xl:left-[calc(50%-24rem)]" aria-hidden="true">
          <div class="aspect-[1108/632] w-[69.25rem] bg-gradient-to-r from-[#80caff] to-[#4f46e5] opacity-20" style="clip-path: polygon(73.6% 51.7%, 91.7% 11.8%, 100% 46.4%, 97.4% 82.2%, 92.5% 84.9%, 75.7% 64%, 55.3% 47.5%, 46.5% 49.4%, 45% 62.9%, 50.3% 87.2%, 21.3% 64.1%, 0.1% 100%, 5.4% 51.1%, 21.4% 63.9%, 58.9% 0.2%, 73.6% 51.7%)" />
        </div>
        <div class="mx-auto max-w-7xl px-6 pb-24 pt-10 sm:pb-32 lg:flex lg:px-8 lg:py-40">
          <div class="mx-auto max-w-2xl flex-shrink-0 lg:mx-0 lg:max-w-xl lg:pt-8">
            <img class="h-11" src="https://tailwindui.com/img/logos/mark.svg?color=indigo&shade=500" alt="PrivyCS" />
            
            <div class="mt-24 sm:mt-32 lg:mt-16">
              <a href="#" class="inline-flex space-x-6">
                <span class="rounded-full bg-indigo-500/10 px-3 py-1 text-sm font-semibold leading-6 text-indigo-400 ring-1 ring-inset ring-indigo-500/20">What's new</span>
                <span class="inline-flex items-center space-x-2 text-sm font-medium leading-6 text-gray-300">
                  <span>Just shipped v1.0</span>
                  <svg class="h-5 w-5 text-gray-500" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                    <path fill-rule="evenodd" d="M7.21 14.77a.75.75 0 01.02-1.06L11.16 8 7.23 4.29a.75.75 0 011.04-1.08l4.5 4.25a.75.75 0 010 1.08l-4.5 4.25a.75.75 0 01-1.06-.02z" clip-rule="evenodd" />
                  </svg>
                </span>
              </a>
            </div>
            
            <h1 class="mt-10 text-4xl font-bold tracking-tight text-white sm:text-6xl">
              Secure Access for <br />
              <span class="text-transparent bg-clip-text bg-gradient-to-r from-indigo-400 to-cyan-400">Modern Teams</span>
            </h1>
            <p class="mt-6 text-lg leading-8 text-gray-300">
              PrivyCS redefines corporate VPNs. Zero trust security, instant deployment, and a developer-friendly experience. Stop managing certificates and start securing your network.
            </p>
            <div class="mt-10 flex items-center gap-x-6">
              <a href="#" class="rounded-full bg-indigo-600 px-8 py-3.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-500 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-600 transition-all transform hover:scale-105">Get started</a>
              <a href="#" class="text-sm font-semibold leading-6 text-white flex items-center gap-2 group">Live Demo <span aria-hidden="true" class="group-hover:translate-x-1 transition-transform">→</span></a>
            </div>
          </div>
          <div class="mx-auto mt-16 flex max-w-2xl sm:mt-24 lg:ml-10 lg:mt-0 lg:mr-0 lg:max-w-none lg:flex-none xl:ml-32">
            <div class="max-w-3xl flex-none sm:max-w-5xl lg:max-w-none">
              <div class="-m-2 rounded-xl bg-gray-900/5 p-2 ring-1 ring-inset ring-gray-900/10 lg:-m-4 lg:rounded-2xl lg:p-4">
                <img src="/doku/doku_dashboard_1765037673152.png" alt="App screenshot" width="2432" height="1442" class="w-[76rem] rounded-md shadow-2xl ring-1 ring-gray-900/10" />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Logo cloud -->
      <div class="bg-slate-900 py-24 sm:py-32 border-t border-white/5">
        <div class="mx-auto max-w-7xl px-6 lg:px-8">
          <h2 class="text-center text-lg font-semibold leading-8 text-white">Trusted by the world’s most innovative teams</h2>
          <div class="mx-auto mt-10 grid max-w-lg grid-cols-4 items-center gap-x-8 gap-y-10 sm:max-w-xl sm:grid-cols-6 sm:gap-x-10 lg:mx-0 lg:max-w-none lg:grid-cols-5">
            <img class="col-span-2 max-h-12 w-full object-contain lg:col-span-1 opacity-50 hover:opacity-100 transition-opacity" src="https://tailwindui.com/img/logos/158x48/transistor-logo-white.svg" alt="Transistor" width="158" height="48" />
            <img class="col-span-2 max-h-12 w-full object-contain lg:col-span-1 opacity-50 hover:opacity-100 transition-opacity" src="https://tailwindui.com/img/logos/158x48/reform-logo-white.svg" alt="Reform" width="158" height="48" />
            <img class="col-span-2 max-h-12 w-full object-contain lg:col-span-1 opacity-50 hover:opacity-100 transition-opacity" src="https://tailwindui.com/img/logos/158x48/tuple-logo-white.svg" alt="Tuple" width="158" height="48" />
            <img class="col-span-2 max-h-12 w-full object-contain sm:col-start-2 lg:col-span-1 opacity-50 hover:opacity-100 transition-opacity" src="https://tailwindui.com/img/logos/158x48/savvycal-logo-white.svg" alt="SavvyCal" width="158" height="48" />
            <img class="col-span-2 col-start-2 max-h-12 w-full object-contain sm:col-start-auto lg:col-span-1 opacity-50 hover:opacity-100 transition-opacity" src="https://tailwindui.com/img/logos/158x48/statamic-logo-white.svg" alt="Statamic" width="158" height="48" />
          </div>
        </div>
      </div>

      <!-- Feature section -->
      <div id="features" class="mx-auto mt-32 max-w-7xl px-6 sm:mt-40 lg:px-8 pb-32">
        <div class="mx-auto max-w-2xl lg:mx-0">
          <h2 class="text-base font-semibold leading-7 text-indigo-400">Everything you need</h2>
          <p class="mt-2 text-3xl font-bold tracking-tight text-white sm:text-4xl">No compromises.</p>
          <p class="mt-6 text-lg leading-8 text-gray-300">
            PrivyCS is built for engineers, by engineers. We don't just provide a VPN; we provide a complete network security platform.
          </p>
        </div>
        <dl class="mx-auto mt-16 grid max-w-2xl grid-cols-1 gap-x-8 gap-y-16 text-base leading-7 sm:grid-cols-2 lg:mx-0 lg:max-w-none lg:grid-cols-3">
          <div v-for="feature in features" :key="feature.name" class="relative pl-9 group">
            <dt class="inline font-semibold text-white">
              <component :is="feature.icon" class="absolute left-1 top-1 h-5 w-5 text-indigo-500 group-hover:text-indigo-400 transition-colors" aria-hidden="true" />
              {{ feature.name }}
            </dt>
            <dd class="inline text-gray-400 group-hover:text-gray-300 transition-colors">{{ feature.description }}</dd>
          </div>
        </dl>
      </div>

      <!-- CTA section -->
      <div class="relative isolate mt-32 px-6 py-32 sm:mt-56 sm:px-8">
        <svg class="absolute inset-0 -z-10 h-full w-full stroke-white/10 [mask-image:radial-gradient(100%_100%_at_top_right,white,transparent)]" aria-hidden="true">
             <rect width="100%" height="100%" stroke-width="0" fill="#0f172a" />
             <!-- Subtle darker variant for footer area -->
        </svg>
        <div class="absolute top-0 left-1/2 -z-10 -translate-x-1/2 blur-3xl xl:-top-6" aria-hidden="true">
            <div class="aspect-[1155/678] w-[72.1875rem] bg-gradient-to-tr from-[#ff80b5] to-[#9089fc] opacity-30" style="clip-path: polygon(74.1% 44.1%, 100% 61.6%, 97.5% 26.9%, 85.5% 0.1%, 80.7% 2%, 72.5% 32.5%, 60.2% 62.4%, 52.4% 68.1%, 47.5% 58.3%, 45.2% 34.5%, 27.5% 76.7%, 0.1% 64.9%, 17.9% 100%, 27.6% 76.8%, 76.1% 97.7%, 74.1% 44.1%)" />
        </div>
        
        <div class="mx-auto max-w-2xl text-center">
          <h2 class="text-3xl font-bold tracking-tight text-white sm:text-4xl">Ready to secure your network?</h2>
          <p class="mx-auto mt-6 max-w-xl text-lg leading-8 text-gray-300">
            Join thousands of teams who trust PrivyCS for their infrastructure access. Start your free trial today.
          </p>
          <div class="mt-10 flex items-center justify-center gap-x-6">
            <a href="#" class="rounded-full bg-white px-8 py-3.5 text-sm font-semibold text-gray-900 shadow-sm hover:bg-gray-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white transition-all transform hover:scale-105">Get started</a>
            <a href="#" class="text-sm font-semibold leading-6 text-white group">Contact Sales <span aria-hidden="true" class="group-hover:translate-x-1 transition-transform inline-block">→</span></a>
          </div>
        </div>
      </div>
      
      <!-- Footer -->
      <footer class="bg-slate-900 border-t border-white/10" aria-labelledby="footer-heading">
        <h2 id="footer-heading" class="sr-only">Footer</h2>
        <div class="mx-auto max-w-7xl px-6 pb-8 pt-16 sm:pt-24 lg:px-8 lg:pt-32">
            <div class="xl:grid xl:grid-cols-3 xl:gap-8">
            <div class="space-y-8">
                <div class="flex items-center gap-3">
                    <img class="h-7" src="https://tailwindui.com/img/logos/mark.svg?color=indigo&shade=500" alt="PrivyCS" />
                    <span class="text-lg font-bold text-white">PrivyCS</span>
                </div>
                <p class="text-sm leading-6 text-gray-300">
                Data security and access control for the modern web.
                </p>
                <div class="flex space-x-6">
                <!-- Social icons would go here -->
                </div>
            </div>
            </div>
            <div class="mt-16 border-t border-white/10 pt-8 sm:mt-20 lg:mt-24">
            <p class="text-xs leading-5 text-gray-400">&copy; 2024 PrivyCS Inc. All rights reserved.</p>
            </div>
        </div>
        </footer>
    </main>
  </div>
</template>

<style scoped>
/* Optional: Additional custom styles or overrides if needed */
</style>
