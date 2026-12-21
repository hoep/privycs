// @vitest-environment jsdom
import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

vi.mock('@/config/api', () => ({
  apiRequest: vi.fn().mockResolvedValue({ available: true, latestVersion: '0.9.6.99', currentVersion: '0.9.6.1', changes: [] })
}))

import UpdateBanner from './UpdateBanner.vue'

describe('UpdateBanner update command', () => {
  it('shows the public GitHub update command without a download token', async () => {
    setActivePinia(createPinia())
    const w = mount(UpdateBanner)
    await flushPromises()
    w.vm.showCommand = true
    await flushPromises()
    const cmd = w.vm.updateCommand
    expect(cmd).toBe('curl -fsSL https://github.com/hoep/privycs/releases/latest/download/update.sh | sudo bash')
    expect(cmd).not.toContain('TOKEN')
    expect(w.text()).not.toContain('YOUR_DOWNLOAD_TOKEN')
  })
})
