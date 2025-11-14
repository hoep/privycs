# Bulk Peer Actions Integration Guide

This guide explains how to integrate the `PeerBulkActions.vue` component into `PeersView.vue` for multi-select peer operations.

## Features Implemented

✅ **Backend API:**
- Bulk peer operations endpoint: `POST /api/v1/vpn/interfaces/{id}/peers/bulk`
- Supports: `add`, `remove`, `update` operations
- Progress tracking with partial success handling
- RequireAuthentication middleware
- Max 1000 peers per operation

✅ **Frontend Component:**
- `PeerBulkActions.vue` with Tailwind CSS + Headless UI
- Dark/Light mode support
- Floating action bar (appears when peers selected)
- Delete confirmation modal with progress
- Results toast notification
- Export and update actions (placeholders)

## Integration Steps for PeersView.vue

### Step 1: Import the Component

```vue
<script setup>
import PeerBulkActions from '@/components/peers/PeerBulkActions.vue'
// ... other imports
</script>
```

### Step 2: Add State for Multi-Select

```javascript
// Add to reactive state
const selectedPeers = ref([])

// Toggle peer selection
const togglePeerSelection = (peer) => {
  const index = selectedPeers.value.findIndex(p => p.id === peer.id)
  if (index > -1) {
    selectedPeers.value.splice(index, 1)
  } else {
    selectedPeers.value.push(peer)
  }
}

// Select all peers
const selectAll = () => {
  selectedPeers.value = [...filteredPeers.value]
}

// Clear selection
const clearSelection = () => {
  selectedPeers.value = []
}

// Check if peer is selected
const isPeerSelected = (peer) => {
  return selectedPeers.value.some(p => p.id === peer.id)
}
```

### Step 3: Add Checkbox Column to Table

In the table header:

```vue
<thead>
  <tr>
    <!-- Checkbox Column -->
    <th scope="col" class="relative px-7 sm:w-12 sm:px-6">
      <input
        type="checkbox"
        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600"
        :checked="selectedPeers.length === filteredPeers.length && filteredPeers.length > 0"
        :indeterminate="selectedPeers.length > 0 && selectedPeers.length < filteredPeers.length"
        @change="selectedPeers.length === filteredPeers.length ? clearSelection() : selectAll()"
      />
    </th>
    <!-- Other columns -->
    <th>Peer Name</th>
    <th>Status</th>
    <!-- ... -->
  </tr>
</thead>
```

In the table body:

```vue
<tbody>
  <tr v-for="peer in filteredPeers" :key="peer.id">
    <!-- Checkbox Cell -->
    <td class="relative px-7 sm:w-12 sm:px-6">
      <input
        type="checkbox"
        class="absolute left-4 top-1/2 -mt-2 h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-600"
        :checked="isPeerSelected(peer)"
        @change="togglePeerSelection(peer)"
      />
    </td>
    <!-- Other cells -->
    <td>{{ peer.peer_name }}</td>
    <td>
      <span v-if="peer.is_connected" class="badge-success">Connected</span>
      <span v-else class="badge-error">Disconnected</span>
    </td>
    <!-- ... -->
  </tr>
</tbody>
```

### Step 4: Add the Bulk Actions Component

At the end of the template (before closing `</template>`):

```vue
<!-- Bulk Actions Component -->
<PeerBulkActions
  :selected-peers="selectedPeers"
  :interface-id="currentInterfaceId"
  @clear-selection="clearSelection"
  @bulk-operation-complete="handleBulkOperationComplete"
/>
```

### Step 5: Handle Bulk Operation Completion

```javascript
const handleBulkOperationComplete = (result) => {
  console.log('Bulk operation completed:', result)

  // Refresh peer list
  fetchPeers()

  // Show success notification
  if (result.partial_success) {
    alert(`Bulk operation partially successful: ${result.success_count}/${result.total_count} succeeded`)
  } else if (result.success_count === result.total_count) {
    alert(`Bulk operation successful: All ${result.total_count} peers processed`)
  } else {
    alert(`Bulk operation failed: ${result.failure_count}/${result.total_count} failed`)
  }
}
```

### Step 6: Get Current Interface ID

You'll need to track which interface the peers belong to:

```javascript
// Option 1: From route params
const route = useRoute()
const currentInterfaceId = computed(() => parseInt(route.params.interfaceId || 0))

// Option 2: From selected interface in UI
const currentInterfaceId = ref(0)
// Set when user selects an interface filter

// Option 3: From first peer's interface_id
const currentInterfaceId = computed(() => {
  return filteredPeers.value[0]?.interface_id || 0
})
```

## API Request Format

### Bulk Delete Example

```javascript
POST /api/v1/vpn/interfaces/1/peers/bulk

{
  "type": "remove",
  "peers": [
    { "id": 101 },
    { "id": 102 },
    { "id": 103 }
  ]
}
```

### Bulk Add Example

```javascript
POST /api/v1/vpn/interfaces/1/peers/bulk

{
  "type": "add",
  "peers": [
    {
      "peer_name": "Client 001",
      "public_key": "abcd1234...",
      "allowed_ips": "10.0.1.2/32",
      "endpoint": "1.2.3.4:51820",
      "persistent_keepalive": 25,
      "peer_type": "client"
    },
    {
      "peer_name": "Client 002",
      "public_key": "efgh5678...",
      "allowed_ips": "10.0.1.3/32"
    }
  ]
}
```

### Response Format

```javascript
{
  "total_count": 100,
  "success_count": 95,
  "failure_count": 5,
  "partial_success": true,
  "started_at": "2025-11-14T10:00:00Z",
  "completed_at": "2025-11-14T10:00:15Z",
  "duration_ms": 15234,
  "results": [
    {
      "index": 0,
      "peer_id": 1001,
      "peer_name": "Client 001",
      "public_key": "abcd1234...",
      "success": true
    },
    {
      "index": 1,
      "peer_id": 1002,
      "success": false,
      "error": "duplicate public key"
    }
  ]
}
```

## Styling Notes

The component uses Tailwind CSS with dark mode support:

- `bg-white dark:bg-gray-800` - Background colors
- `text-gray-900 dark:text-white` - Text colors
- `border-gray-200 dark:border-gray-700` - Border colors
- Transitions for smooth animations
- Responsive design (mobile-first)

## Future Enhancements

Currently implemented as placeholders (alert dialogs):

1. **Export Configurations** - Export selected peer configs as .zip
2. **Update Keep-Alive** - Batch update persistent_keepalive values
3. **Update Endpoint** - Batch update peer endpoints
4. **Move to Interface** - Move peers to different interface

These can be implemented by adding new bulk operation types to the backend API.

## Testing

Test the integration with:

1. Select single peer → Delete (should work)
2. Select multiple peers → Delete (should work)
3. Select all peers → Delete (should work)
4. Partial failures (delete non-existent peer ID)
5. Progress tracking (watch progress bar during operation)
6. Dark mode toggle (ensure styling works in both modes)

## Troubleshooting

**Issue:** Bulk Actions bar doesn't appear

**Solution:** Ensure `selectedPeers` array is properly updated when checkboxes are toggled.

**Issue:** API returns 403 Forbidden

**Solution:** Check that the auth token is properly set in localStorage and included in request headers.

**Issue:** Operation succeeds but peers still appear in list

**Solution:** Ensure `handleBulkOperationComplete` calls `fetchPeers()` to refresh the list.

## Complete Example

See `/frontend/src/components/peers/PeerBulkActions.vue` for the component implementation.

For a complete integration example, refer to the TODOS_WIREGUARD.md task description (Task 2.2).
