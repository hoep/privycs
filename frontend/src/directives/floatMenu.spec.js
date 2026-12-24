// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import floatMenu from './floatMenu'

const rect = (left, top, width, height) => ({ left, top, width, height, right: left + width, bottom: top + height })

function setup(buttonRect, side, size = [200, 150]) {
  document.body.innerHTML = '<button id="b"></button><div id="m" aria-labelledby="b"></div>'
  const button = document.getElementById('b')
  const menu = document.getElementById('m')
  button.getBoundingClientRect = () => buttonRect
  Object.defineProperty(menu, 'offsetWidth', { value: size[0] })
  Object.defineProperty(menu, 'offsetHeight', { value: size[1] })
  floatMenu.mounted(menu, { value: side })
  return { button, menu }
}

describe('v-float-menu', () => {
  beforeEach(() => { window.innerWidth = 1000; window.innerHeight = 800 })
  afterEach(() => { vi.restoreAllMocks() })

  it('opens below the button, aligned with the named edge', () => {
    expect(setup(rect(500, 100, 40, 20), 'right').menu.style.left).toBe('340px')
    const { menu } = setup(rect(500, 100, 40, 20), 'left')
    expect(menu.style.left).toBe('500px')
    expect(menu.style.top).toBe('124px')
    expect(menu.style.position).toBe('fixed')
  })

  it('opens upwards at the bottom and stays inside the window', () => {
    const { menu } = setup(rect(950, 760, 40, 20), 'left')
    expect(menu.style.top).toBe('606px')
    expect(menu.style.left).toBe('792px')
  })

  it('follows the button and stops listening when it is closed', () => {
    const { button, menu } = setup(rect(500, 100, 40, 20), 'left')
    button.getBoundingClientRect = () => rect(300, 50, 40, 20)
    window.dispatchEvent(new Event('scroll'))
    expect(menu.style.left).toBe('300px')
    floatMenu.beforeUnmount(menu)
    button.getBoundingClientRect = () => rect(10, 50, 40, 20)
    window.dispatchEvent(new Event('scroll'))
    expect(menu.style.left).toBe('300px')
  })
})
