# VPN Shared Components

Reusable Vue 3 components for VPN management UI across WireGuard and OpenVPN views.

## Components

### 1. VPNProtocolBadge

Display protocol badges with consistent styling across the application.

**Props:**
- `protocol` (String, required): Protocol type - 'wireguard', 'openvpn', 'ipsec', 'l2tp'
- `variant` (String, default: 'default'): Badge style - 'default', 'outline', 'solid'
- `size` (String, default: 'md'): Badge size - 'sm', 'md', 'lg'
- `showIcon` (Boolean, default: true): Show protocol icon

**Usage:**
```vue
<script setup>
import { VPNProtocolBadge } from '@/components/vpn'
</script>

<template>
  <!-- Default badge -->
  <VPNProtocolBadge protocol="wireguard" />

  <!-- Outline variant -->
  <VPNProtocolBadge protocol="openvpn" variant="outline" />

  <!-- Solid variant without icon -->
  <VPNProtocolBadge protocol="ipsec" variant="solid" :showIcon="false" />
</template>
```

**Color Schemes:**
- **WireGuard**: Blue
- **OpenVPN**: Purple
- **IPsec**: Green
- **L2TP**: Orange

---

### 2. VPNStatusIndicator

Display connection/certificate status with animated indicators.

**Props:**
- `status` (String, required): Status type - 'active', 'inactive', 'starting', 'stopping', 'error', 'connected', 'disconnected', 'connecting', 'valid', 'revoked', 'expired'
- `showLabel` (Boolean, default: true): Show status text label
- `showAnimation` (Boolean, default: true): Enable pulse animation for active/connected states
- `size` (String, default: 'md'): Indicator size - 'sm', 'md', 'lg'
- `secondaryText` (String, optional): Additional text (e.g., uptime, connection time)

**Usage:**
```vue
<script setup>
import { VPNStatusIndicator } from '@/components/vpn'
</script>

<template>
  <!-- Interface status with animation -->
  <VPNStatusIndicator status="active" />

  <!-- Client connection status -->
  <VPNStatusIndicator
    status="connected"
    secondaryText="since 2h 34m"
  />

  <!-- Certificate status without label -->
  <VPNStatusIndicator
    status="valid"
    :showLabel="false"
    size="sm"
  />

  <!-- Error state without animation -->
  <VPNStatusIndicator
    status="error"
    :showAnimation="false"
  />
</template>
```

**Status Colors:**
- **Active/Connected/Valid**: Green (with pulse animation)
- **Inactive/Disconnected**: Gray
- **Starting/Connecting**: Blue/Yellow
- **Stopping**: Orange
- **Error/Revoked**: Red
- **Expired**: Orange

---

### 3. VPNTrafficChart

Visualize traffic statistics with bar or line charts.

**Props:**
- `chartType` (String, default: 'bar'): Chart type - 'bar', 'line'
- `bytesReceived` (Number, default: 0): Total bytes received
- `bytesSent` (Number, default: 0): Total bytes sent
- `maxBytes` (Number, optional): Maximum value for percentage calculation
- `dataPoints` (Array, default: []): Time-series data for line chart
  - Format: `[{ timestamp: Date, rx: Number, tx: Number }, ...]`
- `title` (String, default: 'Traffic Statistics'): Chart title
- `subtitle` (String, optional): Chart subtitle
- `rxLabel` (String, default: 'Received'): Label for received data
- `txLabel` (String, default: 'Sent'): Label for sent data
- `showHeader` (Boolean, default: true): Show chart header with legend
- `showGrid` (Boolean, default: true): Show grid lines (line chart only)
- `showStats` (Boolean, default: false): Show summary statistics cards
- `showTimeLabels` (Boolean, default: true): Show time labels (line chart only)
- `chartWidth` (Number, default: 600): Chart width in pixels
- `chartHeight` (Number, default: 200): Chart height in pixels

**Usage:**

**Bar Chart (Simple):**
```vue
<script setup>
import { ref } from 'vue'
import { VPNTrafficChart } from '@/components/vpn'

const traffic = ref({
  received: 1024 * 1024 * 150, // 150 MB
  sent: 1024 * 1024 * 95        // 95 MB
})
</script>

<template>
  <VPNTrafficChart
    chartType="bar"
    :bytesReceived="traffic.received"
    :bytesSent="traffic.sent"
    :showStats="true"
  />
</template>
```

**Line Chart (Time Series):**
```vue
<script setup>
import { ref } from 'vue'
import { VPNTrafficChart } from '@/components/vpn'

const trafficHistory = ref([
  { timestamp: new Date('2025-01-01T10:00:00'), rx: 1024 * 500, tx: 1024 * 300 },
  { timestamp: new Date('2025-01-01T10:05:00'), rx: 1024 * 750, tx: 1024 * 450 },
  { timestamp: new Date('2025-01-01T10:10:00'), rx: 1024 * 1200, tx: 1024 * 800 },
  { timestamp: new Date('2025-01-01T10:15:00'), rx: 1024 * 900, tx: 1024 * 600 },
])
</script>

<template>
  <VPNTrafficChart
    chartType="line"
    :dataPoints="trafficHistory"
    title="Last Hour Traffic"
    subtitle="Real-time network statistics"
    :showGrid="true"
    :showStats="true"
  />
</template>
```

**Customized Chart:**
```vue
<VPNTrafficChart
  chartType="bar"
  :bytesReceived="clientStats.rx"
  :bytesSent="clientStats.tx"
  :maxBytes="1024 * 1024 * 1024"
  title="Client Traffic"
  rxLabel="Download"
  txLabel="Upload"
  :showHeader="true"
  :showStats="true"
/>
```

---

## Integration Examples

### Interface Detail View

```vue
<script setup>
import { VPNProtocolBadge, VPNStatusIndicator, VPNTrafficChart } from '@/components/vpn'
import { ref } from 'vue'

const interface_data = ref({
  protocol: 'wireguard',
  status: 'active',
  bytesReceived: 1024 * 1024 * 500,
  bytesSent: 1024 * 1024 * 300
})
</script>

<template>
  <div class="space-y-6">
    <!-- Header with protocol and status -->
    <div class="flex items-center space-x-3">
      <VPNProtocolBadge :protocol="interface_data.protocol" />
      <VPNStatusIndicator :status="interface_data.status" />
    </div>

    <!-- Traffic visualization -->
    <VPNTrafficChart
      chartType="bar"
      :bytesReceived="interface_data.bytesReceived"
      :bytesSent="interface_data.bytesSent"
      :showStats="true"
    />
  </div>
</template>
```

### Client List View

```vue
<script setup>
import { VPNStatusIndicator } from '@/components/vpn'
</script>

<template>
  <table>
    <tbody>
      <tr v-for="client in clients" :key="client.id">
        <td>{{ client.name }}</td>
        <td>
          <VPNStatusIndicator
            :status="client.is_connected ? 'connected' : 'disconnected'"
            size="sm"
          />
        </td>
        <td>
          <VPNStatusIndicator
            :status="client.certificate_revoked ? 'revoked' : 'valid'"
            size="sm"
          />
        </td>
      </tr>
    </tbody>
  </table>
</template>
```

### Dashboard Overview

```vue
<script setup>
import { VPNProtocolBadge } from '@/components/vpn'
</script>

<template>
  <div class="grid grid-cols-2 gap-6">
    <div class="card">
      <VPNProtocolBadge protocol="wireguard" variant="solid" />
      <h3>WireGuard VPN</h3>
      <p>Modern kernel-based VPN</p>
    </div>

    <div class="card">
      <VPNProtocolBadge protocol="openvpn" variant="solid" />
      <h3>OpenVPN</h3>
      <p>Enterprise SSL/TLS VPN</p>
    </div>
  </div>
</template>
```

---

## Styling

All components support:
- **Dark Mode**: Automatic dark mode support via Tailwind CSS
- **Responsive**: Mobile-friendly and responsive design
- **Animations**: Smooth transitions and pulse animations
- **Accessibility**: Semantic HTML and proper color contrast

---

## Helper Functions

The components include built-in helper functions:

### formatBytes(bytes, decimals)
Converts bytes to human-readable format (KB, MB, GB, etc.)

**Example:**
```javascript
formatBytes(1024 * 1024 * 150, 2)
// Returns: "150.00 MB"
```

### formatTime(timestamp)
Formats Date/timestamp to localized time string

**Example:**
```javascript
formatTime(new Date())
// Returns: "14:30" (based on locale)
```

---

## Best Practices

1. **Consistent Protocol Names**: Always use lowercase protocol names ('wireguard', 'openvpn')
2. **Status Mapping**: Map backend status strings to component-supported statuses
3. **Traffic Data**: Provide data in bytes for automatic formatting
4. **Dark Mode**: Components automatically adapt to dark mode
5. **Performance**: Use `v-if` for conditional rendering of charts with large datasets
6. **Accessibility**: Always provide meaningful labels for screen readers

---

## Contributing

When adding new features to these components:
1. Maintain backwards compatibility
2. Add TypeScript prop validation where appropriate
3. Update this README with new props and examples
4. Test in both light and dark modes
5. Ensure mobile responsiveness
