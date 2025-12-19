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
  <div class="bg-slate-900 text-white min-h-screen font-sans selection:bg-indigo-500 selection:text-white">
    <!-- Navbar -->
    <header class="absolute inset-x-0 top-0 z-50">
      <nav class="flex items-center justify-between p-6 lg:px-8" aria-label="Global">
        <div class="flex lg:flex-1">
          <a href="#" class="-m-1.5 p-1.5 flex items-center gap-2">
            <span class="sr-only">PrivyCS</span>
            <div class="h-8 w-8 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center">
              <svg class="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
              </svg>
            </div>
            <span class="font-bold text-xl tracking-tight">PrivyCS</span>
          </a>
        </div>
        <div class="flex lg:hidden">
          <button type="button" class="-m-2.5 inline-flex items-center justify-center rounded-md p-2.5 text-gray-400" @click="mobileMenuOpen = true">
            <span class="sr-only">Open main menu</span>
            <Bars3Icon class="h-6 w-6" aria-hidden="true" />
          </button>
        </div>
        <div class="hidden lg:flex lg:gap-x-12">
          <a href="#features" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors">Platform</a>
          <a href="#threat-intel" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors">Threat Intel</a>
          <a href="#architecture" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors">Architecture</a>
          <router-link to="/docs" class="text-sm font-semibold leading-6 text-gray-300 hover:text-white transition-colors">Documentation</router-link>
        </div>
        <div class="hidden lg:flex lg:flex-1 lg:justify-end gap-x-4">
          <router-link to="/login" class="text-sm font-semibold leading-6 text-white hover:text-indigo-300 transition-colors">Log in <span aria-hidden="true">&rarr;</span></router-link>
        </div>
      </nav>
      <Dialog as="div" class="lg:hidden" @close="mobileMenuOpen = false" :open="mobileMenuOpen">
        <div class="fixed inset-0 z-50" />
        <DialogPanel class="fixed inset-y-0 right-0 z-50 w-full overflow-y-auto bg-gray-900 px-6 py-6 sm:max-w-sm sm:ring-1 sm:ring-white/10">
          <div class="flex items-center justify-between">
            <a href="#" class="-m-1.5 p-1.5 flex items-center gap-2">
              <span class="sr-only">PrivyCS</span>
              <div class="h-8 w-8 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center">
                <svg class="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                </svg>
              </div>
              <span class="font-bold text-xl">PrivyCS</span>
            </a>
            <button type="button" class="-m-2.5 rounded-md p-2.5 text-gray-400" @click="mobileMenuOpen = false">
              <span class="sr-only">Close menu</span>
              <XMarkIcon class="h-6 w-6" aria-hidden="true" />
            </button>
          </div>
          <div class="mt-6 flow-root">
            <div class="-my-6 divide-y divide-gray-500/10">
              <div class="space-y-2 py-6">
                <a href="#features" class="-mx-3 block rounded-lg px-3 py-2 text-base font-semibold leading-7 text-white hover:bg-gray-800">Platform</a>
                <a href="#threat-intel" class="-mx-3 block rounded-lg px-3 py-2 text-base font-semibold leading-7 text-white hover:bg-gray-800">Threat Intel</a>
                <router-link to="/docs" class="-mx-3 block rounded-lg px-3 py-2 text-base font-semibold leading-7 text-white hover:bg-gray-800">Documentation</router-link>
              </div>
              <div class="py-6">
                <router-link to="/login" class="-mx-3 block rounded-lg px-3 py-2.5 text-base font-semibold leading-7 text-white hover:bg-gray-800">Log in</router-link>
              </div>
            </div>
          </div>
        </DialogPanel>
      </Dialog>
    </header>

    <main>
      <!-- Hero section -->
      <div class="relative isolate pt-14">
        <div class="absolute inset-x-0 -top-40 -z-10 transform-gpu overflow-hidden blur-3xl sm:-top-80" aria-hidden="true">
          <div class="relative left-[calc(50%-11rem)] aspect-[1155/678] w-[36.125rem] -translate-x-1/2 rotate-[30deg] bg-gradient-to-tr from-[#ff80b5] to-[#9089fc] opacity-20 sm:left-[calc(50%-30rem)] sm:w-[72.1875rem]" style="clip-path: polygon(74.1% 44.1%, 100% 61.6%, 97.5% 26.9%, 85.5% 0.1%, 80.7% 2%, 72.5% 32.5%, 60.2% 62.4%, 52.4% 68.1%, 47.5% 58.3%, 45.2% 34.5%, 27.5% 76.7%, 0.1% 64.9%, 17.9% 100%, 27.6% 76.8%, 76.1% 97.7%, 74.1% 44.1%)" />
        </div>
        
        <div class="py-24 sm:py-32 lg:pb-40">
          <div class="mx-auto max-w-7xl px-6 lg:px-8">
            <div class="mx-auto max-w-2xl text-center">
              <div class="mb-8 flex justify-center">
                <div class="relative rounded-full px-3 py-1 text-sm leading-6 text-gray-400 ring-1 ring-white/10 hover:ring-white/20">
                  New: Unified Threat Taxonomy & Geo-Routing <a href="#threat-intel" class="font-semibold text-indigo-400"><span class="absolute inset-0" aria-hidden="true" />Read more <span aria-hidden="true">&rarr;</span></a>
                </div>
              </div>
              <h1 class="font-display text-4xl font-bold tracking-tight text-white sm:text-6xl">
                Securing the Edge with <br />
                <span class="text-transparent bg-clip-text bg-gradient-to-r from-indigo-400 to-cyan-400">Integrated Threat Defense</span>
              </h1>
              <p class="mt-6 text-lg leading-8 text-gray-300">
                The first VPN platform combining <strong>WireGuard®</strong> performance with <strong>Suricata IDS</strong> and <strong>CrowdSec</strong> intelligence. Manage 4-Layer routing architectures and auto-ban threats in real-time.
              </p>
              <div class="mt-10 flex items-center justify-center gap-x-6">
                <router-link to="/register" class="rounded-md bg-indigo-500 px-3.5 py-2.5 text-sm font-semibold text-white shadow-sm hover:bg-indigo-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-indigo-400 transition-all">Get Started</router-link>
                <router-link to="/docs" class="text-sm font-semibold leading-6 text-white hover:text-indigo-300 transition-colors">Documentation <span aria-hidden="true">→</span></router-link>
              </div>
            </div>
            
            <!-- Hero Interface Preview -->
            <div class="mt-16 flow-root sm:mt-24">
              <div class="-m-2 rounded-xl bg-gray-900/50 p-2 ring-1 ring-inset ring-white/10 lg:-m-4 lg:rounded-2xl lg:p-4">
                <div class="rounded-md shadow-2xl ring-1 ring-white/10 overflow-hidden bg-gray-800">
                  <!-- Mockup: Threat Dashboard -->
                  <div class="flex items-center justify-between border-b border-gray-700 px-4 py-3 bg-gray-900">
                    <div class="flex items-center gap-2">
                       <span class="w-3 h-3 rounded-full bg-red-500"></span>
                       <span class="w-3 h-3 rounded-full bg-yellow-500"></span>
                       <span class="w-3 h-3 rounded-full bg-green-500"></span>
                    </div>
                    <div class="text-xs text-gray-500 font-mono">PrivyCS - Threat Intelligence Dashboard</div>
                    <div class="w-16"></div>
                  </div>
                  <div class="p-6 grid grid-cols-1 lg:grid-cols-3 gap-6">
                     <!-- Panel 1: Stats -->
                     <div class="col-span-1 space-y-4">
                        <div class="bg-gray-900/50 p-4 rounded-lg border border-gray-700">
                          <div class="text-xs text-gray-400 uppercase">Active Bans</div>
                          <div class="text-2xl font-bold text-red-400 mt-1">1,204</div>
                          <div class="text-xs text-red-500 mt-1">+12 in last hour</div>
                        </div>
                        <div class="bg-gray-900/50 p-4 rounded-lg border border-gray-700">
                          <div class="text-xs text-gray-400 uppercase">Suricata Alerts</div>
                          <div class="text-2xl font-bold text-orange-400 mt-1">45</div>
                          <div class="text-xs text-orange-500 mt-1">5 Critical</div>
                        </div>
                         <div class="bg-gray-900/50 p-4 rounded-lg border border-gray-700">
                          <div class="text-xs text-gray-400 uppercase">Traffic Throughput</div>
                          <div class="text-2xl font-bold text-blue-400 mt-1">1.2 Gbps</div>
                          <div class="text-xs text-blue-500 mt-1">Peak: 2.4 Gbps</div>
                        </div>
                     </div>
                     <!-- Panel 2: Live Feed -->
                     <div class="col-span-2 bg-gray-900/50 rounded-lg border border-gray-700 overflow-hidden">
                        <div class="px-4 py-3 border-b border-gray-700 bg-gray-800/50 flex justify-between">
                           <span class="text-sm font-semibold text-gray-200">Live Threat Feed (Unified Taxonomy)</span>
                           <span class="text-xs text-green-400 flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-green-400 animate-pulse"></span> Live</span>
                        </div>
                        <div class="p-0">
                           <table class="w-full text-left text-xs">
                              <thead class="bg-gray-800 text-gray-400">
                                 <tr>
                                    <th class="px-4 py-2">Timestamp</th>
                                    <th class="px-4 py-2">Source</th>
                                    <th class="px-4 py-2">Taxonomy Category</th>
                                    <th class="px-4 py-2">Source IP</th>
                                    <th class="px-4 py-2">Action</th>
                                 </tr>
                              </thead>
                              <tbody class="divide-y divide-gray-700 font-mono text-gray-300">
                                 <tr class="bg-red-900/10">
                                    <td class="px-4 py-2 text-gray-500">10:42:01</td>
                                    <td class="px-4 py-2 text-orange-400">Suricata</td>
                                    <td class="px-4 py-2"><span class="px-1.5 py-0.5 rounded bg-red-900/30 text-red-400 border border-red-800">EXEC-001 (RCE)</span></td>
                                    <td class="px-4 py-2">192.168.1.104</td>
                                    <td class="px-4 py-2 text-red-400 font-bold">Auto-Ban (4h)</td>
                                 </tr>
                                 <tr>
                                    <td class="px-4 py-2 text-gray-500">10:41:55</td>
                                    <td class="px-4 py-2 text-purple-400">CrowdSec</td>
                                    <td class="px-4 py-2"><span class="px-1.5 py-0.5 rounded bg-purple-900/30 text-purple-400 border border-purple-800">ACCESS-001 (SSH BF)</span></td>
                                    <td class="px-4 py-2">45.2.12.99</td>
                                    <td class="px-4 py-2 text-yellow-400">Decision Added</td>
                                 </tr>
                                  <tr>
                                    <td class="px-4 py-2 text-gray-500">10:41:42</td>
                                    <td class="px-4 py-2 text-orange-400">Suricata</td>
                                    <td class="px-4 py-2"><span class="px-1.5 py-0.5 rounded bg-blue-900/30 text-blue-400 border border-blue-800">RECON-002 (Portscan)</span></td>
                                    <td class="px-4 py-2">10.0.0.5</td>
                                    <td class="px-4 py-2 text-gray-400">Log</td>
                                 </tr>
                              </tbody>
                           </table>
                        </div>
                     </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Feature section: Unified Taxonomy -->
      <div id="threat-intel" class="mx-auto mt-8 max-w-7xl px-6 sm:mt-16 lg:px-8">
        <div class="mx-auto max-w-2xl lg:text-center">
          <h2 class="text-base font-semibold leading-7 text-indigo-400">Advanced Security</h2>
          <p class="mt-2 text-3xl font-bold tracking-tight text-white sm:text-4xl">Unified Threat Taxonomy</p>
          <p class="mt-6 text-lg leading-8 text-gray-300">
            PrivyCS standardizes alerts from Suricata and CrowdSec into 6 core domains, allowing for uniform policy enforcement and simplified analysis.
          </p>
        </div>
        <div class="mx-auto mt-16 max-w-2xl sm:mt-20 lg:mt-24 lg:max-w-none">
          <dl class="grid max-w-xl grid-cols-1 gap-x-8 gap-y-16 lg:max-w-none lg:grid-cols-3">
            
            <!-- Domain 1 -->
            <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-indigo-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M21 21l-5.197-5.197m0 0A7.5 7.5 0 105.196 5.196a7.5 7.5 0 0010.607 10.607z" />
                    </svg>
                </div>
                Reconnaissance
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Detection of network mapping, port scanning (Nmap), and vulnerability probing before the actual attack begins.</p>
                <p class="mt-2 text-xs font-mono text-indigo-400">RECON-001, RECON-002</p>
              </dd>
            </div>

            <!-- Domain 2 -->
             <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-red-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" />
                    </svg>
                </div>
                Unauthorized Access
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Prevention of brute-force attacks (SSH, HTTP), credential stuffing, and SQL/Command injection attempts.</p>
                 <p class="mt-2 text-xs font-mono text-red-400">ACCESS-001, ACCESS-006</p>
              </dd>
            </div>

            <!-- Domain 3 -->
             <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-orange-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M3.75 13.5l10.5-11.25L12 10.5h8.25L9.75 21.75 12 13.5H3.75z" />
                    </svg>
                </div>
                Execution & Exploitation
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Blocking Remote Code Execution (RCE), Zero-Day exploits, and known CVEs detected by Suricata signatures.</p>
                 <p class="mt-2 text-xs font-mono text-orange-400">EXEC-001, EXEC-004</p>
              </dd>
            </div>

             <!-- Domain 4 -->
             <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-purple-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M8.25 3v1.5M4.5 8.25H3m18 0h-1.5M4.5 12H3m18 0h-1.5m-15 3.75H3m18 0h-1.5M8.25 19.5V21M12 3v1.5m0 15V21m3.75-18v1.5m0 15V21m-9-1.5h10.5a2.25 2.25 0 002.25-2.25V6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v10.5a2.25 2.25 0 002.25 2.25z" />
                    </svg>
                </div>
                Command & Control (C2)
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Identifying and severing connections to known Botnet controllers, Malware C2 servers, and DNS tunneling.</p>
                 <p class="mt-2 text-xs font-mono text-purple-400">C2-001, C2-005</p>
              </dd>
            </div>

             <!-- Domain 5 -->
             <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-blue-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M12 16.5V9.75m0 0l3 3m-3-3l-3 3M6.75 19.5a4.5 4.5 0 01-1.41-8.775 5.25 5.25 0 0110.233-2.33 3 3 0 013.758 3.848A3.752 3.752 0 0118 19.5H6.75z" />
                    </svg>
                </div>
                Exfiltration
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Monitoring for large unexpected data transfers and unauthorized access to sensitive file segments.</p>
                 <p class="mt-2 text-xs font-mono text-blue-400">EXFIL-001</p>
              </dd>
            </div>

             <!-- Domain 6 -->
             <div class="flex flex-col">
              <dt class="flex items-center gap-x-3 text-base font-semibold leading-7 text-white">
                <div class="h-10 w-10 flex items-center justify-center rounded-lg bg-pink-600">
                   <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" class="w-6 h-6 text-white">
                      <path stroke-linecap="round" stroke-linejoin="round" d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                    </svg>
                </div>
                Impact
              </dt>
              <dd class="mt-4 flex flex-auto flex-col text-base leading-7 text-gray-400">
                <p class="flex-auto">Mitigating DDoS attacks, Ransomware activity, and other destructive actions against infrastructure.</p>
                 <p class="mt-2 text-xs font-mono text-pink-400">IMPACT-004</p>
              </dd>
            </div>

          </dl>
        </div>
      </div>

      <!-- Feature section: Architecture -->
      <div id="architecture" class="mt-32 sm:mt-56">
        <div class="mx-auto max-w-7xl px-6 lg:px-8">
          <div class="mx-auto max-w-2xl sm:text-center">
            <h2 class="text-base font-semibold leading-7 text-indigo-400">Infrastructure</h2>
            <p class="mt-2 text-3xl font-bold tracking-tight text-white sm:text-4xl">4-Layer Routing Architecture</p>
            <p class="mt-6 text-lg leading-8 text-gray-300">
              Simplify complex network topologies with our layered approach. From physical networks to abstract route templates and agent groups.
            </p>
          </div>
        </div>
        <div class="relative overflow-hidden pt-16">
          <div class="mx-auto max-w-7xl px-6 lg:px-8">
            <div class="grid grid-cols-1 gap-y-16 gap-x-8 sm:gap-y-20 lg:grid-cols-2 lg:items-center">
                <div class="space-y-8">
                    <!-- Layer 1 -->
                    <div class="flex gap-4">
                        <div class="flex-none text-2xl font-bold text-gray-600">01</div>
                        <div>
                            <h3 class="text-lg font-semibold text-white">Networks Layer</h3>
                            <p class="mt-1 text-gray-400">Define your physical and logical infrastructure subnets. Tag them for geo-routing rules.</p>
                        </div>
                    </div>
                     <!-- Layer 2 -->
                    <div class="flex gap-4">
                        <div class="flex-none text-2xl font-bold text-gray-600">02</div>
                        <div>
                            <h3 class="text-lg font-semibold text-white">Route Templates</h3>
                            <p class="mt-1 text-gray-400">Create reusable routing logic. "Route 10.0.0.0/8 via Gateway A". Version controlled.</p>
                        </div>
                    </div>
                     <!-- Layer 3 -->
                    <div class="flex gap-4">
                        <div class="flex-none text-2xl font-bold text-gray-600">03</div>
                        <div>
                            <h3 class="text-lg font-semibold text-white">Agent Groups</h3>
                            <p class="mt-1 text-gray-400">Segment your fleet. Apply templates to "All Edge Nodes" or "Frankfurt Datacenter" dynamically.</p>
                        </div>
                    </div>
                     <!-- Layer 4 -->
                    <div class="flex gap-4">
                        <div class="flex-none text-2xl font-bold text-gray-600">04</div>
                        <div>
                            <h3 class="text-lg font-semibold text-white">Assignments & Overlay</h3>
                            <p class="mt-1 text-gray-400">Roll out changes with audit logs. Establish overlay meshes with a single click.</p>
                        </div>
                    </div>
                </div>
              <div class="relative rounded-xl bg-gray-900/50 p-2 ring-1 ring-inset ring-white/10 lg:rounded-2xl lg:p-4">
                  <!-- Visual representation of Routing -->
                  <div class="bg-gray-800 rounded-lg p-6 font-mono text-sm leading-relaxed text-gray-300 border border-gray-700">
                      <div class="text-indigo-400 font-bold mb-2"># Route Template: "Secure-Interconnect"</div>
                      <div class="pl-4 border-l-2 border-indigo-900 mb-4">
                          <span class="text-purple-400">destination_network:</span> 10.200.0.0/16<br/>
                          <span class="text-purple-400">via_gateway:</span> <span class="text-yellow-300">$nearest_active_gateway</span><br/>
                          <span class="text-purple-400">failover_metric:</span> 10<br/>
                          <span class="text-purple-400">health_check:</span> ping<br/>
                      </div>
                      <div class="text-green-400 font-bold mb-2"># Active Assignment</div>
                       <div class="pl-4 border-l-2 border-green-900">
                          <span class="text-blue-400">target_group:</span> "Edge-Europe-North"<br/>
                          <span class="text-blue-400">status:</span> <span class="bg-green-900 text-green-300 px-1 rounded">Synced (42 agents)</span><br/>
                       </div>
                  </div>
              </div>
            </div>
          </div>
        </div>
      </div>

       <!-- Footer -->
       <footer class="bg-slate-900 border-t border-white/10 mt-32" aria-labelledby="footer-heading">
        <h2 id="footer-heading" class="sr-only">Footer</h2>
        <div class="mx-auto max-w-7xl px-6 pb-8 pt-16 sm:pt-24 lg:px-8 lg:pt-32">
            <div class="xl:grid xl:grid-cols-3 xl:gap-8">
            <div class="space-y-8">
                <div class="flex items-center gap-3">
                    <div class="h-8 w-8 rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center">
                      <svg class="w-5 h-5 text-white" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                      </svg>
                    </div>
                    <span class="text-lg font-bold text-white">PrivyCS</span>
                </div>
                <p class="text-sm leading-6 text-gray-300">
                Secure access for the modern edge.
                </p>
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
