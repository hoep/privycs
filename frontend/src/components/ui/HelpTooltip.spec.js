// @vitest-environment jsdom
/**
 * HelpTooltip — unit tests
 *
 * A question-mark trigger that teleports a positioned tooltip to <body> while
 * hovered/focused. We assert: the tooltip is hidden until hover/focus, the
 * text prop renders, hover-out/blur hides it again, and the computed
 * `arrowClasses` branch per `position` prop. The heroicons child is rendered
 * for real (no vi.mock) — it emits a deterministic <svg> and carries no shared
 * state, so there is nothing to leak across files.
 */
import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import HelpTooltip from './HelpTooltip.vue'

function mountTooltip(props = {}) {
  return mount(HelpTooltip, {
    props: { text: 'Help text', ...props },
    // Teleport target is document.body; attachTo keeps it queryable + cleaned up.
    attachTo: document.body,
  })
}

describe('HelpTooltip', () => {
  it('renders the trigger button with the help icon and no tooltip initially', () => {
    const wrapper = mountTooltip()
    const btn = wrapper.get('button[type="button"]')
    expect(btn.exists()).toBe(true)
    // The heroicon renders as an <svg> inside the trigger button.
    expect(btn.find('svg').exists()).toBe(true)
    // Teleported content lives on body; nothing visible before hover.
    expect(document.body.textContent).not.toContain('Help text')
    wrapper.unmount()
  })

  it('shows the tooltip text on mouseenter', async () => {
    const wrapper = mountTooltip({ text: 'Explains the field' })
    await wrapper.get('button').trigger('mouseenter')
    await nextTick()
    expect(document.body.textContent).toContain('Explains the field')
    wrapper.unmount()
  })

  it('hides the tooltip again on mouseleave', async () => {
    const wrapper = mountTooltip({ text: 'Visible then gone' })
    await wrapper.get('button').trigger('mouseenter')
    await nextTick()
    expect(document.body.textContent).toContain('Visible then gone')
    await wrapper.get('button').trigger('mouseleave')
    await nextTick()
    expect(document.body.textContent).not.toContain('Visible then gone')
    wrapper.unmount()
  })

  it('shows the tooltip on focus and hides on blur', async () => {
    const wrapper = mountTooltip({ text: 'Focus help' })
    await wrapper.get('button').trigger('focus')
    await nextTick()
    expect(document.body.textContent).toContain('Focus help')
    await wrapper.get('button').trigger('blur')
    await nextTick()
    expect(document.body.textContent).not.toContain('Focus help')
    wrapper.unmount()
  })

  it('uses the top arrow classes by default', async () => {
    const wrapper = mountTooltip()
    await wrapper.get('button').trigger('mouseenter')
    await nextTick()
    const arrow = document.body.querySelector('.absolute.w-2.h-2')
    expect(arrow).not.toBeNull()
    // top variant anchors the arrow to the bottom edge.
    expect(arrow.className).toContain('-bottom-1')
    wrapper.unmount()
  })

  it('uses the right arrow classes when position=right', async () => {
    const wrapper = mountTooltip({ position: 'right' })
    await wrapper.get('button').trigger('mouseenter')
    await nextTick()
    const arrow = document.body.querySelector('.absolute.w-2.h-2')
    expect(arrow.className).toContain('-left-1')
    wrapper.unmount()
  })

  it('uses the bottom arrow classes when position=bottom', async () => {
    const wrapper = mountTooltip({ position: 'bottom' })
    await wrapper.get('button').trigger('mouseenter')
    await nextTick()
    const arrow = document.body.querySelector('.absolute.w-2.h-2')
    expect(arrow.className).toContain('-top-1')
    wrapper.unmount()
  })
})
