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
        <div class="fixed inset-0 lp-backdrop transition-opacity" />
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
            <DialogPanel class="set-scope lp-panel w-full max-w-lg transform transition-all">
              <div class="lp-body">
                <div class="kick" style="margin-bottom:6px">[ LINK PROVIDER ]</div>
                <DialogTitle as="h3" class="ttl lp-title">
                  Link Provider to Interface
                </DialogTitle>
                <p class="txt lp-sub">
                  Link <span class="lp-name">{{ provider.provider_name }}</span> to a WireGuard interface and configure routing strategy.
                </p>

                <div class="lp-form">
                  <!-- Interface Selection -->
                  <div>
                    <label class="fl">Select Interface</label>
                    <AppListbox
                      v-model="selectedInterface"
                      :options="sortedInterfaces.map(iface => ({ value: iface, label: iface.interface_name }))"
                      placeholder="Select an interface..."
                    />
                  </div>

                  <!-- Routing Strategy -->
                  <div>
                    <label class="fl">Routing Strategy</label>
                    <AppListbox
                      v-model="routingStrategy"
                      :options="strategies.map(s => ({ value: s.value, label: s.label }))"
                      placeholder="Select strategy..."
                    />
                    <p class="fh">{{ strategies.find(s => s.value === routingStrategy)?.description }}</p>
                  </div>

                  <!-- Error Message -->
                  <div v-if="error" class="lp-error">
                    <ExclamationCircleIcon class="h-5 w-5 lp-error-icon" />
                    <p class="txt lp-error-text">{{ error }}</p>
                  </div>
                </div>

                <div class="lp-actions">
                  <button
                    type="button"
                    @click="$emit('close')"
                    class="btn btn-ghost btn-sm"
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    :disabled="!selectedInterface || linking"
                    @click="handleLink"
                    class="btn btn-primary btn-sm"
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
import { ExclamationCircleIcon } from '@heroicons/vue/24/outline';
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
/* Dim backdrop (per console modal spec). */
.lp-backdrop { background: rgba(0, 0, 0, .55); }

/* Panel surface — console token styling (no overflow:hidden so the
   AppListbox dropdown is not clipped). */
.lp-panel {
  background: var(--card);
  border: 1px solid var(--line);
  border-radius: 16px;
  box-shadow: 0 30px 80px -30px rgba(0, 0, 0, .65);
  max-height: 88vh;
  overflow-y: auto;
  scrollbar-width: none;
}
.lp-panel::-webkit-scrollbar { width: 0; height: 0; display: none; }
.lp-body { padding: 24px; }
.lp-title { font-size: 16px; margin-bottom: 6px; }
.lp-sub { margin-bottom: 18px; }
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
.lp-error-text { color: var(--danger-fg); }

/* Footer */
.lp-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 22px;
}
</style>
