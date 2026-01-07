<template>
  <div
    v-if="isVisible && geoData"
    class="fixed z-50 pointer-events-none"
    :style="tooltipPosition"
  >
    <div class="card overflow-hidden shadow-2xl" :style="{ width: hasCoordinates ? '480px' : '280px' }">
      <!-- Header with Country -->
      <div class="bg-gradient-to-r from-surface-secondary to-surface-tertiary dark:from-surface-secondary dark:to-surface px-3 py-2 border-b border-border">
        <div class="flex items-center space-x-2">
          <FlagIcon :country-code="geoData.country_code" size="md" />
          <h3 class="text-base font-semibold text-text">{{ geoData.country }}</h3>
        </div>
      </div>

      <!-- Content -->
      <div class="flex">
        <!-- Left Side - Data -->
        <div :class="['flex-1 p-4 flex flex-col justify-between bg-surface', hasCoordinates ? 'h-56' : 'h-auto']">
          <div class="space-y-3">
            <!-- IP Address (optional) -->
            <div v-if="geoData.ip" class="flex items-start space-x-2">
              <div class="flex-shrink-0 mt-0.5">
                <svg class="w-4 h-4 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v1m6 11h2m-6 0h-2v4m0-11v3m0 0h.01M12 12h4.01M12 12h-4.01M12 12V8m0 4v4m0 0h4.01M12 16h-4.01" />
                </svg>
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-xs font-medium text-text-secondary">IP Address</div>
                <div :class="[ipClass, 'font-mono text-text break-words']">{{ geoData.ip }}</div>
              </div>
            </div>

            <!-- City -->
            <div class="flex items-start space-x-2">
              <div class="flex-shrink-0 mt-0.5">
                <svg class="w-4 h-4 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                </svg>
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-xs font-medium text-text-secondary">City</div>
                <div :class="[cityClass, 'text-text break-words']">{{ geoData.city || 'Unknown' }}</div>
              </div>
            </div>

            <!-- Region -->
            <div v-if="geoData.region" class="flex items-start space-x-2">
              <div class="flex-shrink-0 mt-0.5">
                <svg class="w-4 h-4 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7" />
                </svg>
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-xs font-medium text-text-secondary">Region</div>
                <div :class="[regionClass, 'text-text break-words']">{{ geoData.region }}</div>
              </div>
            </div>

            <!-- Organization/ISP -->
            <div v-if="geoData.organization" class="flex items-start space-x-2">
              <div class="flex-shrink-0 mt-0.5">
                <svg class="w-4 h-4 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                </svg>
              </div>
              <div class="flex-1 min-w-0">
                <div class="text-xs font-medium text-text-secondary">ISP/Organization</div>
                <div :class="[organizationClass, 'text-text break-words']">{{ geoData.organization }}</div>
              </div>
            </div>
          </div>

          <!-- Coordinates at Bottom (only if coordinates available) -->
          <div v-if="hasCoordinates" class="flex items-start space-x-2 pt-3 border-t border-border">
            <div class="flex-shrink-0 mt-0.5">
              <svg class="w-4 h-4 text-text-secondary" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
            </div>
            <div class="flex-1 min-w-0">
              <div class="text-xs font-medium text-text-secondary">Coordinates</div>
              <div :class="[coordinatesClass, 'font-mono text-text break-words']">
                {{ geoData.latitude.toFixed(4) }}°N, {{ geoData.longitude.toFixed(4) }}°E
              </div>
            </div>
          </div>
        </div>

        <!-- Right Side - Map (only if coordinates available) -->
        <div v-if="hasCoordinates" class="flex-shrink-0 w-56 h-56 bg-surface-secondary relative border-l border-border">
          <div ref="mapContainer" :key="mapKey" class="w-full h-full"></div>
          <div class="absolute bottom-1.5 left-1.5 right-1.5 text-xs text-text-secondary bg-white/90 dark:bg-surface/80 px-1.5 py-0.5 rounded border border-border">
            <div class="flex items-center justify-center space-x-1">
              <svg class="w-3 h-3" fill="currentColor" viewBox="0 0 24 24">
                <path d="M12 2C8.13 2 5 5.13 5 9c0 5.25 7 13 7 13s7-7.75 7-13c0-3.87-3.13-7-7-7zm0 9.5c-1.38 0-2.5-1.12-2.5-2.5s1.12-2.5 2.5-2.5 2.5 1.12 2.5 2.5-1.12 2.5-2.5 2.5z"/>
              </svg>
              <span class="text-[10px]">{{ geoData.latitude.toFixed(2) }}°N, {{ geoData.longitude.toFixed(2) }}°E</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import FlagIcon from './FlagIcon.vue'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'

const props = defineProps({
  geoData: {
    type: Object,
    default: null
  },
  targetElement: {
    type: [HTMLElement, null],
    default: null
  },
  isVisible: {
    type: Boolean,
    default: false
  }
})

const mapContainer = ref(null)
let map = null
let marker = null
let initTimeout = null
let hideTimeout = null

// Unique key for map container to force re-render
const mapKey = computed(() => {
  if (!props.geoData) return 'no-data'
  return `map-${props.geoData.ip}-${Date.now()}`
})

// Dynamic text size based on content length
const getTextClass = (text, threshold = 30) => {
  if (!text) return 'text-sm'
  return text.length > threshold ? 'text-xs' : 'text-sm'
}

const ipClass = computed(() => getTextClass(props.geoData?.ip, 20))
const cityClass = computed(() => getTextClass(props.geoData?.city, 25))
const regionClass = computed(() => getTextClass(props.geoData?.region, 30))
const organizationClass = computed(() => getTextClass(props.geoData?.organization, 35))
const coordinatesClass = computed(() => 'text-sm') // Always same size

// Check if coordinates are available (for conditional map display)
const hasCoordinates = computed(() => {
  return props.geoData?.latitude != null && props.geoData?.longitude != null
})

const tooltipPosition = computed(() => {
  if (!props.targetElement) {
    return { top: '50%', left: '50%', transform: 'translate(-50%, -50%)' }
  }

  const rect = props.targetElement.getBoundingClientRect()
  const tooltipWidth = hasCoordinates.value ? 480 : 280
  const tooltipHeight = hasCoordinates.value ? 240 : 200

  let left = rect.left + (rect.width / 2) - (tooltipWidth / 2)
  let top = rect.bottom + 10

  // Adjust if tooltip goes off screen
  if (left + tooltipWidth > window.innerWidth) {
    left = window.innerWidth - tooltipWidth - 20
  }
  if (left < 20) {
    left = 20
  }

  // If tooltip goes off bottom, show above
  if (top + tooltipHeight > window.innerHeight) {
    top = rect.top - tooltipHeight - 10
  }

  return {
    left: `${left}px`,
    top: `${top}px`
  }
})

const initMap = async () => {
  // Clear any pending initialization
  if (initTimeout) {
    clearTimeout(initTimeout)
    initTimeout = null
  }

  // Skip map initialization if no coordinates or container
  if (!mapContainer.value || !props.geoData || !hasCoordinates.value) return

  // If map already exists, destroy it first
  if (map) {
    destroyMap()
  }

  await nextTick()

  // Wait a bit to ensure DOM is ready
  initTimeout = setTimeout(async () => {
    if (!mapContainer.value) return

    try {
        // Clear the container completely to prevent Leaflet errors
        mapContainer.value.innerHTML = ''
        if (mapContainer.value._leaflet_id) {
          delete mapContainer.value._leaflet_id
        }

        // Create map
        map = L.map(mapContainer.value, {
          center: [props.geoData.latitude, props.geoData.longitude],
          zoom: 13,
          zoomControl: true,
          attributionControl: true,
          scrollWheelZoom: false,
          dragging: true,
          doubleClickZoom: false
        })

        // Add OpenStreetMap tile layer
        L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
          attribution: '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
          maxZoom: 19
        }).addTo(map)

        // Custom marker icon
        const customIcon = L.divIcon({
          className: 'custom-marker',
          html: `
            <div style="position: relative;">
              <svg width="32" height="42" viewBox="0 0 32 42" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M16 0C7.163 0 0 7.163 0 16C0 27 16 42 16 42C16 42 32 27 32 16C32 7.163 24.837 0 16 0Z" fill="#3B82F6"/>
                <circle cx="16" cy="16" r="6" fill="white"/>
              </svg>
            </div>
          `,
          iconSize: [32, 42],
          iconAnchor: [16, 42],
          popupAnchor: [0, -42]
        })

        // Add marker
        marker = L.marker([props.geoData.latitude, props.geoData.longitude], {
          icon: customIcon
        }).addTo(map)

        // Force map to update size
        setTimeout(() => {
          if (map) {
            map.invalidateSize()
          }
        }, 100)
      } catch (error) {
        console.error('[GeolocationTooltip] Failed to initialize map:', error)
      }
  }, 100)
}

const destroyMap = () => {
  // Clear any pending initialization
  if (initTimeout) {
    clearTimeout(initTimeout)
    initTimeout = null
  }

  try {
    if (marker) {
      marker.remove()
      marker = null
    }
    if (map) {
      map.remove()
      map = null
    }
  } catch (error) {
    console.error('[GeolocationTooltip] Error destroying map:', error)
    // Force reset
    marker = null
    map = null
  }
}

watch(() => props.isVisible, async (visible) => {
  // Clear any pending hide timeout
  if (hideTimeout) {
    clearTimeout(hideTimeout)
    hideTimeout = null
  }

  if (visible && props.geoData) {
    await nextTick()
    initMap()
  } else {
    // Debounce the hide to prevent flicker
    hideTimeout = setTimeout(() => {
      destroyMap()
    }, 150)
  }
})

watch(() => props.geoData, async (newData) => {
  if (newData && props.isVisible) {
    destroyMap()
    await nextTick()
    initMap()
  }
})

onUnmounted(() => {
  if (hideTimeout) {
    clearTimeout(hideTimeout)
    hideTimeout = null
  }
  destroyMap()
})
</script>

<style scoped>
/* Leaflet overrides for light/dark theme */
:deep(.leaflet-control-attribution) {
  background: rgba(255, 255, 255, 0.8) !important;
  color: #6B7280 !important;
  font-size: 10px !important;
}

:deep(.leaflet-control-attribution a) {
  color: #3B82F6 !important;
}

:deep(.leaflet-control-zoom) {
  border: none !important;
  background: rgba(255, 255, 255, 0.9) !important;
}

:deep(.leaflet-control-zoom a) {
  background: rgba(249, 250, 251, 0.95) !important;
  border: 1px solid rgba(209, 213, 219, 0.5) !important;
  color: #1F2937 !important;
  font-size: 18px !important;
  font-weight: bold !important;
}

:deep(.leaflet-control-zoom a:hover) {
  background: rgba(243, 244, 246, 1) !important;
  color: #111827 !important;
}

/* Dark mode overrides */
.dark :deep(.leaflet-control-attribution) {
  background: rgba(17, 24, 39, 0.8) !important;
  color: #9CA3AF !important;
}

.dark :deep(.leaflet-control-attribution a) {
  color: #60A5FA !important;
}

.dark :deep(.leaflet-control-zoom) {
  background: rgba(17, 24, 39, 0.9) !important;
}

.dark :deep(.leaflet-control-zoom a) {
  background: rgba(31, 41, 55, 0.95) !important;
  border: 1px solid rgba(75, 85, 99, 0.5) !important;
  color: #E5E7EB !important;
}

.dark :deep(.leaflet-control-zoom a:hover) {
  background: rgba(55, 65, 81, 1) !important;
  color: white !important;
}

:deep(.custom-marker) {
  background: none !important;
  border: none !important;
}
</style>
