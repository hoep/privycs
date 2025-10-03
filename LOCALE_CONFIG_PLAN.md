# Locale & User Preferences Configuration Plan

## Current State
- **Hardcoded**: `en-US` locale in components
- **Location**: Individual components (e.g., ServerOverviewTab.vue)
- **Scope**: Only number formatting

## Future Implementation Plan

### Phase 1: Global Locale Composable (High Priority)
**File**: `/frontend/src/composables/useLocale.js`

```javascript
// useLocale.js - Global locale management
import { ref, computed } from 'vue'

const currentLocale = ref('en-US') // Default

export function useLocale() {
  const formatNumber = (num: number, options = {}) => {
    return num.toLocaleString(currentLocale.value, {
      minimumFractionDigits: 1,
      maximumFractionDigits: 1,
      ...options
    })
  }

  const formatBytes = (bytes: number) => {
    if (bytes === 0) return '0 B'
    const k = 1024
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    const value = bytes / Math.pow(k, i)
    return formatNumber(value) + ' ' + sizes[i]
  }

  const formatDate = (date: Date, format = 'short') => {
    return new Intl.DateTimeFormat(currentLocale.value, {
      dateStyle: format,
      timeStyle: format
    }).format(date)
  }

  const formatCurrency = (amount: number, currency = 'USD') => {
    return new Intl.NumberFormat(currentLocale.value, {
      style: 'currency',
      currency
    }).format(amount)
  }

  const setLocale = (locale: string) => {
    currentLocale.value = locale
    localStorage.setItem('user-locale', locale)
  }

  return {
    locale: computed(() => currentLocale.value),
    formatNumber,
    formatBytes,
    formatDate,
    formatCurrency,
    setLocale
  }
}
```

**Usage Example**:
```javascript
// In any component
import { useLocale } from '@/composables/useLocale'

const { formatNumber, formatBytes } = useLocale()

// Use in template
{{ formatNumber(metrics.cpu) }}%
{{ formatBytes(metrics.network_rx) }}
```

### Phase 2: User Preferences Store (Medium Priority)
**File**: `/frontend/src/stores/preferences.ts`

```typescript
// preferences.ts - Pinia store for user preferences
import { defineStore } from 'pinia'
import { ref } from 'vue'

interface UserPreferences {
  locale: string
  timezone: string
  dateFormat: 'short' | 'medium' | 'long'
  numberFormat: 'standard' | 'compact'
  theme: 'light' | 'dark' | 'auto'
  refreshInterval: number // milliseconds
  defaultView: string
}

export const usePreferencesStore = defineStore('preferences', () => {
  const preferences = ref<UserPreferences>({
    locale: 'en-US',
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    dateFormat: 'short',
    numberFormat: 'standard',
    theme: 'auto',
    refreshInterval: 5000,
    defaultView: 'dashboard'
  })

  const loadPreferences = async () => {
    try {
      // Load from localStorage first (immediate)
      const stored = localStorage.getItem('user-preferences')
      if (stored) {
        preferences.value = { ...preferences.value, ...JSON.parse(stored) }
      }

      // Then sync with backend
      const response = await apiRequest('/api/v1/user/preferences')
      preferences.value = { ...preferences.value, ...response }
    } catch (error) {
      console.error('Failed to load preferences:', error)
    }
  }

  const savePreferences = async (updates: Partial<UserPreferences>) => {
    preferences.value = { ...preferences.value, ...updates }

    // Save to localStorage immediately
    localStorage.setItem('user-preferences', JSON.stringify(preferences.value))

    // Sync with backend
    try {
      await apiRequest('/api/v1/user/preferences', {
        method: 'POST',
        data: preferences.value
      })
    } catch (error) {
      console.error('Failed to save preferences:', error)
    }
  }

  return {
    preferences,
    loadPreferences,
    savePreferences
  }
})
```

### Phase 3: User Settings UI (Medium Priority)
**File**: `/frontend/src/views/UserSettingsView.vue` (Extend existing)

**Add Locale & Preferences Section**:
```vue
<template>
  <div class="space-y-6">
    <!-- Existing sections... -->

    <!-- Locale & Regional Settings -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-6">
      <h3 class="text-lg font-semibold mb-4">Locale & Regional Settings</h3>

      <div class="space-y-4">
        <!-- Language/Locale -->
        <div>
          <label class="block text-sm font-medium mb-2">Language & Region</label>
          <select v-model="preferences.locale" @change="updateLocale">
            <option value="en-US">English (United States)</option>
            <option value="en-GB">English (United Kingdom)</option>
            <option value="de-DE">Deutsch (Deutschland)</option>
            <option value="fr-FR">Français (France)</option>
            <option value="es-ES">Español (España)</option>
            <option value="ja-JP">日本語 (日本)</option>
            <option value="zh-CN">中文 (中国)</option>
          </select>
        </div>

        <!-- Timezone -->
        <div>
          <label class="block text-sm font-medium mb-2">Timezone</label>
          <select v-model="preferences.timezone">
            <option value="auto">Auto-detect</option>
            <option value="America/New_York">Eastern Time (US)</option>
            <option value="America/Chicago">Central Time (US)</option>
            <option value="America/Los_Angeles">Pacific Time (US)</option>
            <option value="Europe/London">London (GMT)</option>
            <option value="Europe/Berlin">Berlin (CET)</option>
            <option value="Asia/Tokyo">Tokyo (JST)</option>
          </select>
        </div>

        <!-- Date Format -->
        <div>
          <label class="block text-sm font-medium mb-2">Date Format</label>
          <select v-model="preferences.dateFormat">
            <option value="short">Short (10/3/25)</option>
            <option value="medium">Medium (Oct 3, 2025)</option>
            <option value="long">Long (October 3, 2025)</option>
          </select>
        </div>

        <!-- Number Format -->
        <div>
          <label class="block text-sm font-medium mb-2">Number Format</label>
          <select v-model="preferences.numberFormat">
            <option value="standard">Standard (1,234.5)</option>
            <option value="compact">Compact (1.2K)</option>
          </select>
        </div>

        <!-- Preview -->
        <div class="mt-4 p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
          <p class="text-sm font-medium mb-2">Preview:</p>
          <ul class="text-sm space-y-1 text-gray-600 dark:text-gray-300">
            <li>Number: {{ formatNumber(1234.567) }}</li>
            <li>Date: {{ formatDate(new Date()) }}</li>
            <li>Size: {{ formatBytes(1234567890) }}</li>
          </ul>
        </div>
      </div>
    </div>

    <!-- Display Preferences -->
    <div class="bg-white dark:bg-gray-800 rounded-xl p-6">
      <h3 class="text-lg font-semibold mb-4">Display Preferences</h3>

      <div class="space-y-4">
        <!-- Refresh Interval -->
        <div>
          <label class="block text-sm font-medium mb-2">
            Metrics Refresh Interval
          </label>
          <select v-model.number="preferences.refreshInterval">
            <option :value="1000">1 second (High CPU)</option>
            <option :value="3000">3 seconds</option>
            <option :value="5000">5 seconds (Recommended)</option>
            <option :value="10000">10 seconds</option>
            <option :value="30000">30 seconds</option>
          </select>
        </div>

        <!-- Default View -->
        <div>
          <label class="block text-sm font-medium mb-2">Default Landing Page</label>
          <select v-model="preferences.defaultView">
            <option value="dashboard">Dashboard</option>
            <option value="servers">Servers</option>
            <option value="interfaces">Interfaces</option>
            <option value="peers">Peers</option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { usePreferencesStore } from '@/stores/preferences'
import { useLocale } from '@/composables/useLocale'

const preferencesStore = usePreferencesStore()
const { formatNumber, formatDate, formatBytes, setLocale } = useLocale()

const preferences = ref(preferencesStore.preferences)

const updateLocale = () => {
  setLocale(preferences.value.locale)
  preferencesStore.savePreferences({ locale: preferences.value.locale })
}

onMounted(() => {
  preferencesStore.loadPreferences()
})
</script>
```

### Phase 4: Backend API for Preferences (Low Priority)
**File**: `/cmd/gateway/user_preferences_handlers.go`

```go
// GET /api/v1/user/preferences
func (g *Gateway) handleGetUserPreferences(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("user_id").(string)

    var prefs UserPreferences
    err := g.db.QueryRow(`
        SELECT locale, timezone, date_format, number_format, theme,
               refresh_interval, default_view
        FROM user_preferences
        WHERE user_id = $1
    `, userID).Scan(&prefs.Locale, &prefs.Timezone, &prefs.DateFormat,
        &prefs.NumberFormat, &prefs.Theme, &prefs.RefreshInterval, &prefs.DefaultView)

    if err == sql.ErrNoRows {
        // Return defaults
        prefs = UserPreferences{
            Locale: "en-US",
            Timezone: "UTC",
            DateFormat: "short",
            NumberFormat: "standard",
            Theme: "auto",
            RefreshInterval: 5000,
            DefaultView: "dashboard",
        }
    }

    json.NewEncoder(w).Encode(prefs)
}

// POST /api/v1/user/preferences
func (g *Gateway) handleUpdateUserPreferences(w http.ResponseWriter, r *http.Request) {
    userID := r.Context().Value("user_id").(string)

    var prefs UserPreferences
    json.NewDecoder(r.Body).Decode(&prefs)

    _, err := g.db.Exec(`
        INSERT INTO user_preferences (user_id, locale, timezone, date_format,
            number_format, theme, refresh_interval, default_view, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
        ON CONFLICT (user_id) DO UPDATE SET
            locale = $2, timezone = $3, date_format = $4,
            number_format = $5, theme = $6, refresh_interval = $7,
            default_view = $8, updated_at = NOW()
    `, userID, prefs.Locale, prefs.Timezone, prefs.DateFormat,
       prefs.NumberFormat, prefs.Theme, prefs.RefreshInterval, prefs.DefaultView)

    if err != nil {
        http.Error(w, "Failed to save preferences", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
}
```

**Database Migration**:
```sql
-- Migration: 020_user_preferences.sql
CREATE TABLE IF NOT EXISTS user_preferences (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) UNIQUE NOT NULL,
    locale VARCHAR(10) DEFAULT 'en-US',
    timezone VARCHAR(50) DEFAULT 'UTC',
    date_format VARCHAR(20) DEFAULT 'short',
    number_format VARCHAR(20) DEFAULT 'standard',
    theme VARCHAR(10) DEFAULT 'auto',
    refresh_interval INTEGER DEFAULT 5000,
    default_view VARCHAR(50) DEFAULT 'dashboard',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_user_prefs_user_id ON user_preferences(user_id);
```

## Implementation Priority

### **Immediate (This Sprint)**
1. ✅ Set default locale to `en-US` (DONE)
2. Create `useLocale()` composable
3. Replace all hardcoded formatting

### **Short-term (Next Sprint)**
1. Create Preferences Store
2. Add User Settings UI section
3. LocalStorage persistence

### **Medium-term (Future)**
1. Backend API for preferences
2. Database migration
3. Multi-language UI support

### **Long-term (Optional)**
1. Full i18n integration (vue-i18n)
2. RTL language support
3. Currency preferences per user

## Affected Components

**Currently Hardcoded**:
- `/views/servers/tabs/ServerOverviewTab.vue` ✅ (Updated)
- `/views/DashboardView.vue` (TODO)
- `/components/charts/BandwidthEChart.vue` (TODO)
- `/components/charts/ConnectedClientsChart.vue` (TODO)
- `/views/InterfacesView.vue` (TODO)

**Migration Path**:
1. Create `useLocale()` composable
2. Update all components to use it
3. Add preferences UI
4. Connect to backend

## Benefits

### **User Experience**
- ✅ Consistent number formatting across app
- ✅ Personalized regional settings
- ✅ Saved preferences across sessions
- ✅ Preview before applying changes

### **Developer Experience**
- ✅ Single source of truth for formatting
- ✅ Easy to add new locale-dependent features
- ✅ Type-safe with TypeScript
- ✅ Reusable composable pattern

### **Business Value**
- ✅ International user support
- ✅ Professional appearance
- ✅ User retention (saved preferences)
- ✅ Compliance with regional standards
