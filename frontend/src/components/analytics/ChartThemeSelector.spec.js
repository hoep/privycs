// @vitest-environment jsdom
/**
 * ChartThemeSelector — unit tests
 *
 * All theme state comes from the app-local `useChartTheme` composable, which
 * is vi.mock'd here with a controllable fake. We cover the component's own
 * orchestration logic (exposed through the rendered DOM + emitted store
 * calls):
 *   - compact vs full render (button+swatches vs tile grid)
 *   - selectTheme -> setTheme(id) and closes the compact dropdown
 *   - handleColorChange -> setCustomColor only for a valid #RRGGBB hex
 *   - openEditModal -> maps the theme.colors[] array into the name->hex form
 *   - saveTheme -> createTheme vs updateUserTheme depending on edit mode,
 *     and is a no-op for a blank name
 *   - confirmDeleteTheme + executeDeleteTheme -> deleteUserTheme(id)
 *
 * AppTooltip / AppColorPicker (app-local children) are stubbed via
 * mount-scoped global.stubs. setTimeout-based "modalJustOpened" guard is
 * driven with fake timers so nothing leaks.
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'

const calls = {
  setTheme: vi.fn(),
  setCustomColor: vi.fn(),
  resetCustomColors: vi.fn(),
  createTheme: vi.fn(),
  updateUserTheme: vi.fn(),
  deleteUserTheme: vi.fn(),
}

const fakeThemes = {
  ocean: {
    id: 'ocean',
    name: 'Ocean',
    description: 'Cool blues',
    colors: ['#111111', '#222222', '#333333', '#444444', '#555555', '#666666'],
  },
  mine: {
    id: 'mine',
    name: 'My Theme',
    description: 'Custom',
    colors: ['#0a0a0a', '#0b0b0b', '#0c0c0c', '#0d0d0d', '#0e0e0e', '#0f0f0f'],
    isUserCreated: true,
  },
}

const themeState = { activeThemeId: 'ocean' }

vi.mock('@/composables/useChartTheme', () => {
  const { computed, ref } = require('vue')
  return {
    useChartTheme: () => ({
      activeThemeId: computed(() => themeState.activeThemeId),
      activeTheme: computed(() => fakeThemes[themeState.activeThemeId]),
      setTheme: calls.setTheme,
      getAllThemes: () => Object.values(fakeThemes),
      CHART_THEMES: fakeThemes,
      customColors: ref({}),
      setCustomColor: calls.setCustomColor,
      resetCustomColors: calls.resetCustomColors,
      createTheme: calls.createTheme,
      updateUserTheme: calls.updateUserTheme,
      deleteUserTheme: calls.deleteUserTheme,
      isUserTheme: (id) => !!fakeThemes[id]?.isUserCreated,
    }),
  }
})

import ChartThemeSelector from './ChartThemeSelector.vue'

const STUBS = {
  AppTooltip: { template: '<div><slot /></div>' },
  AppColorPicker: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template: '<input class="cp-stub" />',
  },
}

function mountSelector(props = {}) {
  return mount(ChartThemeSelector, { props, global: { stubs: STUBS } })
}

beforeEach(() => {
  Object.values(calls).forEach((fn) => fn.mockReset())
  themeState.activeThemeId = 'ocean'
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('ChartThemeSelector', () => {
  it('renders the compact trigger with the active theme name', () => {
    const wrapper = mountSelector({ compact: true })
    expect(wrapper.find('.cts-trigger').exists()).toBe(true)
    expect(wrapper.find('.cts-trigger .txt').text()).toBe('Ocean')
    // full grid is not rendered in compact mode
    expect(wrapper.find('.cts-grid').exists()).toBe(false)
  })

  it('renders one tile per theme in full mode', () => {
    const wrapper = mountSelector({ compact: false })
    expect(wrapper.findAll('.cts-tile')).toHaveLength(2)
    expect(wrapper.text()).toContain('2 themes available')
  })

  it('selectTheme delegates to setTheme and closes the dropdown', async () => {
    const wrapper = mountSelector({ compact: true })
    await wrapper.find('.cts-trigger').trigger('click') // open dropdown
    const items = wrapper.findAll('.cts-menu-item')
    await items[1].trigger('click') // pick "My Theme"
    expect(calls.setTheme).toHaveBeenCalledWith('mine')
    // dropdown closed -> menu gone
    expect(wrapper.find('.cts-menu').exists()).toBe(false)
  })

  it('handleColorChange only forwards a valid #RRGGBB hex', () => {
    const wrapper = mountSelector({ compact: false })
    wrapper.vm.handleColorChange('primary', '#abcdef')
    expect(calls.setCustomColor).toHaveBeenCalledWith('primary', '#abcdef')

    calls.setCustomColor.mockReset()
    wrapper.vm.handleColorChange('primary', 'not-a-hex')
    wrapper.vm.handleColorChange('primary', '#fff')
    expect(calls.setCustomColor).not.toHaveBeenCalled()
  })

  it('openEditModal maps the colors[] array into the semantic name->hex form', () => {
    vi.useFakeTimers()
    const wrapper = mountSelector({ compact: false })
    wrapper.vm.openEditModal(fakeThemes.mine)
    expect(wrapper.vm.editingTheme.id).toBe('mine')
    expect(wrapper.vm.newThemeColors).toEqual({
      primary: '#0a0a0a',
      secondary: '#0b0b0b',
      success: '#0c0c0c',
      error: '#0d0d0d',
      warning: '#0e0e0e',
      info: '#0f0f0f',
    })
    vi.runAllTimers()
  })

  it('saveTheme calls updateUserTheme when editing an existing theme', () => {
    vi.useFakeTimers()
    const wrapper = mountSelector({ compact: false })
    wrapper.vm.openEditModal(fakeThemes.mine)
    wrapper.vm.newThemeName = 'Renamed'
    wrapper.vm.saveTheme()
    expect(calls.updateUserTheme).toHaveBeenCalledTimes(1)
    expect(calls.updateUserTheme.mock.calls[0][0]).toBe('mine')
    expect(calls.updateUserTheme.mock.calls[0][1].name).toBe('Renamed')
    expect(calls.createTheme).not.toHaveBeenCalled()
    vi.runAllTimers()
  })

  it('saveTheme calls createTheme when not editing and is a no-op for a blank name', () => {
    vi.useFakeTimers()
    const wrapper = mountSelector({ compact: false })
    wrapper.vm.openCreateModal()
    wrapper.vm.newThemeName = '   '
    wrapper.vm.saveTheme()
    expect(calls.createTheme).not.toHaveBeenCalled()

    wrapper.vm.newThemeName = 'Brand New'
    wrapper.vm.saveTheme()
    expect(calls.createTheme).toHaveBeenCalledTimes(1)
    expect(calls.createTheme.mock.calls[0][0]).toBe('Brand New')
    vi.runAllTimers()
  })

  it('confirmDeleteTheme then executeDeleteTheme deletes by id', () => {
    const wrapper = mountSelector({ compact: false })
    wrapper.vm.confirmDeleteTheme(fakeThemes.mine)
    expect(wrapper.vm.themeToDelete.id).toBe('mine')
    wrapper.vm.executeDeleteTheme()
    expect(calls.deleteUserTheme).toHaveBeenCalledWith('mine')
  })
})
