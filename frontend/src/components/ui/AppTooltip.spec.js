// @vitest-environment jsdom
/**
 * AppTooltip — unit tests
 *
 * @floating-ui/vue wrapper. We mock the floating-ui module so positioning
 * is deterministic in jsdom, and mount with attachTo:document.body so the
 * Teleport target exists. Assert: slot always renders, the tooltip text is
 * hidden until hover/focus, mouseenter/focusin reveal it, mouseleave/
 * focusout hide it, and with no text the bare slot wrapper (.contents) is
 * used with no teleported tooltip.
 */
import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// Deterministic floating-ui: no real DOM measurement.
vi.mock('@floating-ui/vue', () => ({
  useFloating: () => ({ floatingStyles: { value: { position: 'absolute', top: '0px', left: '0px' } } }),
  autoUpdate: vi.fn(),
  offset: vi.fn(),
  flip: vi.fn(),
  shift: vi.fn(),
}))

import AppTooltip from './AppTooltip.vue'

function mountTooltip(props = {}) {
  return mount(AppTooltip, {
    props,
    slots: { default: '<button class="trigger">Hover me</button>' },
    attachTo: document.body,
  })
}

describe('AppTooltip', () => {
  it('always renders the trigger slot content', () => {
    const wrapper = mountTooltip({ text: 'Helpful context' })
    expect(wrapper.find('.trigger').exists()).toBe(true)
  })

  it('does not show the tooltip text until interaction', () => {
    mountTooltip({ text: 'Helpful context' })
    // Tooltip lives in a teleport to body; not visible before hover/focus.
    expect(document.body.textContent).not.toContain('Helpful context')
  })

  it('reveals the tooltip on mouseenter and hides on mouseleave', async () => {
    const wrapper = mountTooltip({ text: 'Tip text' })
    const trigger = wrapper.get('span.inline-flex')
    await trigger.trigger('mouseenter')
    expect(document.body.textContent).toContain('Tip text')
    await trigger.trigger('mouseleave')
    expect(document.body.textContent).not.toContain('Tip text')
    wrapper.unmount()
  })

  it('reveals the tooltip on focusin and hides on focusout', async () => {
    const wrapper = mountTooltip({ text: 'Focus tip' })
    const trigger = wrapper.get('span.inline-flex')
    await trigger.trigger('focusin')
    expect(document.body.textContent).toContain('Focus tip')
    await trigger.trigger('focusout')
    expect(document.body.textContent).not.toContain('Focus tip')
    wrapper.unmount()
  })

  it('renders the bare slot via .contents when no text is provided', () => {
    const wrapper = mountTooltip({ text: '' })
    expect(wrapper.find('span.contents').exists()).toBe(true)
    // No interactive trigger wrapper when disabled-by-empty-text.
    expect(wrapper.find('span.inline-flex').exists()).toBe(false)
    wrapper.unmount()
  })

  it('accepts a valid placement prop without error', () => {
    const wrapper = mountTooltip({ text: 'x', placement: 'bottom' })
    expect(wrapper.props('placement')).toBe('bottom')
    wrapper.unmount()
  })
})
