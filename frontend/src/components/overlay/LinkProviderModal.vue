<template>
  <TransitionRoot :show="show" as="template">
    <Dialog as="div" class="relative z-50" @close="$emit('close')">
      <TransitionChild
        as="template"
        enter="ease-out duration-300"
        enter-from="opacity-0"
        enter-to="opacity-100"
        leave="ease-in duration-200"
        leave-from="opacity-100"
        leave-to="opacity-0"
      >
        <div class="fixed inset-0 bg-overlay transition-opacity" />
      </TransitionChild>

      <div class="fixed inset-0 z-10 overflow-y-auto">
        <div class="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
          <TransitionChild
            as="template"
            enter="ease-out duration-300"
            enter-from="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
            enter-to="opacity-100 translate-y-0 sm:scale-100"
            leave="ease-in duration-200"
            leave-from="opacity-100 translate-y-0 sm:scale-100"
            leave-to="opacity-0 translate-y-4 sm:translate-y-0 sm:scale-95"
          >
            <DialogPanel class="dlg dlg--sm">
              <!-- ================= HEADER ================= -->
              <div class="dlg-head">
                <span class="gi">
                  <LinkIcon aria-hidden="true" />
                </span>
                <div>
                  <span class="k"><span class="br">[</span> OVERLAY · LINK PROVIDER <span class="br">]</span></span>
                  <DialogTitle as="h3">Link Provider to Interface</DialogTitle>
                  <p class="sub">
                    Link <span class="lp-name">{{ provider.provider_name }}</span> to a WireGuard interface and configure routing strategy.
                  </p>
                </div>
                <button type="button" class="x" aria-label="Close" @click="$emit('close')">
                  <XMarkIcon aria-hidden="true" />
                </button>
              </div>

              <div class="dlg-body">
                <div class="lp-form">
                  <!-- Interface Selection -->
                  <div>
                    <label class="flabel">Select Interface</label>
                    <AppListbox
                      v-model="selectedInterface"
                      :options="sortedInterfaces.map(iface => ({ value: iface, label: iface.interface_name }))"
                      placeholder="Select an interface..."
                    />
                  </div>

                  <!-- Routing Strategy -->
                  <div>
                    <label class="flabel">Routing Strategy</label>
                    <AppListbox
                      v-model="routingStrategy"
                      :options="strategies.map(s => ({ value: s.value, label: s.label }))"
                      placeholder="Select strategy..."
                    />
                    <p class="fhint">{{ strategies.find(s => s.value === routingStrategy)?.description }}</p>
                  </div>

                  <!-- Error Message -->
                  <div v-if="error" class="lp-error">
                    <ExclamationCircleIcon class="h-5 w-5 lp-error-icon" />
                    <p class="lp-error-text">{{ error }}</p>
                  </div>
                </div>
              </div>

              <!-- ================= FOOTER ================= -->
              <div class="dlg-foot dlg-foot--end">
                <div class="foot-btns">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="btn btn-ghost"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    :disabled="!selectedInterface || linking"
                    :class="['btn btn-primary', (!selectedInterface || linking) ? 'btn-disabled' : '']"
                    @click="handleLink"
                  >
                    <span v-if="linking">Linking...</span>
                    <span v-else>Link Provider</span>
                  </button>
                </div>
              </div>
            </DialogPanel>
          </TransitionChild>
        </div>
      </div>
    </Dialog>
  </TransitionRoot>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import { Dialog, DialogPanel, DialogTitle, TransitionRoot, TransitionChild } from '@headlessui/vue';
import { ExclamationCircleIcon, XMarkIcon, LinkIcon } from '@heroicons/vue/24/outline';
import { apiRequest } from '@/config/api';
import { linkRoutingInterfaces } from '@/services/overlayRoutingApi';
import AppListbox from '@/components/ui/AppListbox.vue';

const props = defineProps({
  show: Boolean,
  provider: {
    type: Object,
    required: true
  }
});

const emit = defineEmits(['close', 'linked']);

const interfaces = ref([]);
const sortedInterfaces = computed(() =>
  [...(interfaces.value ?? [])].sort((a, b) =>
    String(a.interface_name).localeCompare(String(b.interface_name), undefined, { sensitivity: 'base', numeric: true })
  )
);
const selectedInterface = ref(null);
const routingStrategy = ref('round-robin');
const linking = ref(false);
const error = ref(null);

const strategies = [
  { value: 'round-robin', label: 'Round Robin', description: 'Distribute traffic evenly' },
  { value: 'failover', label: 'Failover', description: 'Use first provider, failover if unavailable' },
  { value: 'geo-based', label: 'Geo-Based', description: 'Route based on peer country' },
  { value: 'manual', label: 'Manual', description: 'Manually control routing' }
];

const strategyLabels = {
  'round-robin': 'Round Robin',
  'failover': 'Failover',
  'geo-based': 'Geo-Based',
  'manual': 'Manual'
};

async function loadInterfaces() {
  try {
    const data = await apiRequest('/api/v1/interfaces', {
      method: 'GET'
    });
    interfaces.value = data.interfaces || [];
  } catch (err) {
    console.error('Failed to load interfaces:', err);
    error.value = 'Failed to load interfaces';
  }
}

async function handleLink() {
  if (!selectedInterface.value) return;

  linking.value = true;
  error.value = null;

  try {
    await linkRoutingInterfaces(selectedInterface.value.id, {
      routing_interface_ids: [props.provider.id],
      routing_strategy: routingStrategy.value,
      current_provider_id: props.provider.id
    });

    emit('linked');
  } catch (err) {
    console.error('Failed to link provider:', err);
    error.value = err.message || 'Failed to link provider to interface';
  } finally {
    linking.value = false;
  }
}

onMounted(() => {
  loadInterfaces();
});
</script>

<style scoped>
.lp-name { font-weight: 600; color: var(--teal); }

.lp-form { display: flex; flex-direction: column; gap: 18px; }

/* Error banner */
.lp-error {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 13px 15px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: rgba(239, 68, 68, .08);
}
.lp-error-icon { color: var(--danger-fg); flex: none; }
.lp-error-text { font-size: 13px; color: var(--danger-fg); }
</style>
