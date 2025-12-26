/**
 * ECharts Multi-Theme System with Dark Mode Support
 *
 * Supports multiple themes with automatic light/dark variants.
 * Import and call registerAllThemes() in main.js to register globally.
 */

import * as echarts from 'echarts/core'

// ============================================================================
// Theme Definitions
// ============================================================================

// Base axis styling for light mode
const lightAxisBase = {
  axisLine: { show: true, lineStyle: { color: '#cccccc' } },
  axisTick: { show: false, lineStyle: { color: '#333' } },
  axisLabel: { show: true, color: '#666666', rotate: 0 },
  splitLine: { show: true, lineStyle: { color: ['#eeeeee'] } },
  splitArea: { show: false, areaStyle: { color: ['rgba(250,250,250,0.05)', 'rgba(200,200,200,0.02)'] } }
}

// Base axis styling for dark mode
const darkAxisBase = {
  axisLine: { show: true, lineStyle: { color: '#4b5563' } },
  axisTick: { show: false, lineStyle: { color: '#6b7280' } },
  axisLabel: { show: true, color: '#9ca3af', rotate: 0 },
  splitLine: { show: true, lineStyle: { color: ['rgba(75, 85, 99, 0.3)'] } },
  splitArea: { show: false, areaStyle: { color: ['rgba(55, 65, 81, 0.1)', 'rgba(75, 85, 99, 0.05)'] } }
}

// Theme color palettes - synchronized with chartTheme.js store
const THEME_COLORS = {
  // Original Privycs 2.0 brand colors (default theme)
  privycs: ['#00cdab', '#1f8efa', '#00a389', '#ffc107', '#ee423d', '#7bd9a5'],
  // Custom user-defined theme
  custom: ['#6366f1', '#8b5cf6', '#22c55e', '#ef4444', '#f59e0b', '#3b82f6'],
  wonderland: ['#4ea397', '#22c3aa', '#7bd9a5', '#d0648a', '#f58db2', '#f2b3c9'],
  macarons: ['#2ec7c9', '#b6a2de', '#5ab1ef', '#ffb980', '#d87a80', '#8d98b3'],
  roma: ['#e01f54', '#001852', '#f5e8c8', '#b8d2c7', '#c6b38e', '#a4d8c2'],
  shine: ['#c12e34', '#e6b600', '#0098d9', '#2b821d', '#005eaa', '#339ca8'],
  vintage: ['#d87c7c', '#919e8b', '#d7ab82', '#6e7074', '#61a0a8', '#efa18d'],
  walden: ['#3fb1e3', '#6be6c1', '#626c91', '#a0a7e6', '#c4ebad', '#96dee8'],
  chalk: ['#fc97af', '#87f7cf', '#f7f494', '#72ccff', '#f7c5a0', '#d4a4eb'],
  infographic: ['#c1232b', '#27727b', '#fcce10', '#e87c25', '#b5c334', '#fe8463'],
  // New themes
  essos: ['#893448', '#d95850', '#eb8146', '#ffb248', '#f2d643', '#ebdba4'],
  westeros: ['#516b91', '#59c4e6', '#edafda', '#93b7e3', '#a5e7f0', '#cbb0e3'],
  purplePassion: ['#9b8bba', '#e098c7', '#8fd3e8', '#71669e', '#cc70af', '#7cb4cc'],
  azul: ['#0D47A1', '#1565C0', '#1976D2', '#1E88E5', '#42A5F5', '#64B5F6'],
  techBlue: ['#4992ff', '#7cffb2', '#fddd60', '#ff6e76', '#58d9f9', '#05c091'],
  greenland: ['#2E7D32', '#388E3C', '#43A047', '#4CAF50', '#66BB6A', '#81C784'],
  sunset: ['#FF5722', '#FF7043', '#FF8A65', '#FFAB91', '#FFC107', '#FFD54F'],
  sakura: ['#E91E63', '#F06292', '#F48FB1', '#F8BBD9', '#FCE4EC', '#AD1457'],
  monochrome: ['#212121', '#424242', '#616161', '#757575', '#9E9E9E', '#BDBDBD'],
  royal: ['#4A148C', '#6A1B9A', '#7B1FA2', '#8E24AA', '#FFD700', '#FFC107'],
  ocean: ['#006064', '#00838F', '#0097A7', '#00ACC1', '#00BCD4', '#26C6DA']
}

// Generate a light theme from a color palette
function createLightTheme(colors) {
  return {
    color: colors,
    backgroundColor: 'rgba(255,255,255,0)',
    textStyle: {},
    title: {
      textStyle: { color: '#666666' },
      subtextStyle: { color: '#999999' }
    },
    line: {
      itemStyle: { borderWidth: 2 },
      lineStyle: { width: 3 },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false
    },
    radar: {
      itemStyle: { borderWidth: 2 },
      lineStyle: { width: 3 },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false
    },
    bar: { itemStyle: { barBorderWidth: 0, barBorderColor: '#ccc' } },
    pie: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    scatter: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    boxplot: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    parallel: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    sankey: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    funnel: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    gauge: { itemStyle: { borderWidth: 0, borderColor: '#ccc' } },
    candlestick: {
      itemStyle: {
        color: colors[3] || '#d0648a',
        color0: 'transparent',
        borderColor: colors[3] || '#d0648a',
        borderColor0: colors[1] || '#22c3aa',
        borderWidth: 1
      }
    },
    graph: {
      itemStyle: { borderWidth: 0, borderColor: '#ccc' },
      lineStyle: { width: 1, color: '#cccccc' },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false,
      color: colors,
      label: { color: '#ffffff' }
    },
    map: {
      itemStyle: { areaColor: '#eeeeee', borderColor: '#999999', borderWidth: 0.5 },
      label: { color: '#28544e' },
      emphasis: {
        itemStyle: { areaColor: `rgba(${hexToRgb(colors[1])}, 0.25)`, borderColor: colors[1], borderWidth: 1 },
        label: { color: colors[0] }
      }
    },
    geo: {
      itemStyle: { areaColor: '#eeeeee', borderColor: '#999999', borderWidth: 0.5 },
      label: { color: '#28544e' },
      emphasis: {
        itemStyle: { areaColor: `rgba(${hexToRgb(colors[1])}, 0.25)`, borderColor: colors[1], borderWidth: 1 },
        label: { color: colors[0] }
      }
    },
    categoryAxis: lightAxisBase,
    valueAxis: lightAxisBase,
    logAxis: lightAxisBase,
    timeAxis: lightAxisBase,
    toolbox: {
      iconStyle: { borderColor: '#999999' },
      emphasis: { iconStyle: { borderColor: '#666666' } }
    },
    legend: { textStyle: { color: '#666666' } },
    tooltip: {
      backgroundColor: 'rgba(255, 255, 255, 0.95)',
      borderColor: 'rgba(0, 0, 0, 0.1)',
      borderWidth: 1,
      textStyle: { color: '#333333' },
      axisPointer: {
        lineStyle: { color: '#cccccc', width: 1 },
        crossStyle: { color: '#cccccc', width: 1 }
      }
    },
    timeline: {
      lineStyle: { color: colors[0], width: 1 },
      itemStyle: { color: colors[0], borderWidth: 1 },
      controlStyle: { color: colors[0], borderColor: colors[0], borderWidth: 0.5 },
      checkpointStyle: { color: colors[0], borderColor: `rgba(${hexToRgb(colors[1])}, 0.3)` },
      label: { color: colors[0] },
      emphasis: {
        itemStyle: { color: colors[0] },
        controlStyle: { color: colors[0], borderColor: colors[0], borderWidth: 0.5 },
        label: { color: colors[0] }
      }
    },
    visualMap: { color: [colors[3] || '#d0648a', colors[1] || '#22c3aa', colors[2] || '#adfff1'] },
    dataZoom: {
      backgroundColor: 'rgba(255,255,255,0)',
      dataBackgroundColor: 'rgba(222,222,222,1)',
      fillerColor: `rgba(${hexToRgb(colors[0])}, 0.2)`,
      handleColor: colors[0],
      handleSize: '100%',
      textStyle: { color: '#666666' }
    },
    markPoint: {
      label: { color: '#ffffff' },
      emphasis: { label: { color: '#ffffff' } }
    }
  }
}

// Generate a dark theme from a color palette
function createDarkTheme(colors) {
  return {
    color: colors,
    backgroundColor: 'rgba(0,0,0,0)',
    textStyle: {},
    title: {
      textStyle: { color: '#e5e7eb' },
      subtextStyle: { color: '#9ca3af' }
    },
    line: {
      itemStyle: { borderWidth: 2 },
      lineStyle: { width: 3 },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false
    },
    radar: {
      itemStyle: { borderWidth: 2 },
      lineStyle: { width: 3 },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false
    },
    bar: { itemStyle: { barBorderWidth: 0, barBorderColor: '#4b5563' } },
    pie: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    scatter: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    boxplot: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    parallel: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    sankey: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    funnel: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    gauge: { itemStyle: { borderWidth: 0, borderColor: '#4b5563' } },
    candlestick: {
      itemStyle: {
        color: colors[3] || '#d0648a',
        color0: 'transparent',
        borderColor: colors[3] || '#d0648a',
        borderColor0: colors[1] || '#22c3aa',
        borderWidth: 1
      }
    },
    graph: {
      itemStyle: { borderWidth: 0, borderColor: '#4b5563' },
      lineStyle: { width: 1, color: '#6b7280' },
      symbolSize: 8,
      symbol: 'emptyCircle',
      smooth: false,
      color: colors,
      label: { color: '#ffffff' }
    },
    map: {
      itemStyle: { areaColor: '#374151', borderColor: '#6b7280', borderWidth: 0.5 },
      label: { color: colors[2] || '#7bd9a5' },
      emphasis: {
        itemStyle: { areaColor: `rgba(${hexToRgb(colors[1])}, 0.35)`, borderColor: colors[1], borderWidth: 1 },
        label: { color: colors[1] }
      }
    },
    geo: {
      itemStyle: { areaColor: '#374151', borderColor: '#6b7280', borderWidth: 0.5 },
      label: { color: colors[2] || '#7bd9a5' },
      emphasis: {
        itemStyle: { areaColor: `rgba(${hexToRgb(colors[1])}, 0.35)`, borderColor: colors[1], borderWidth: 1 },
        label: { color: colors[1] }
      }
    },
    categoryAxis: darkAxisBase,
    valueAxis: darkAxisBase,
    logAxis: darkAxisBase,
    timeAxis: darkAxisBase,
    toolbox: {
      iconStyle: { borderColor: '#9ca3af' },
      emphasis: { iconStyle: { borderColor: '#e5e7eb' } }
    },
    legend: { textStyle: { color: '#e5e7eb' } },
    tooltip: {
      backgroundColor: 'rgba(17, 24, 39, 0.95)',
      borderColor: 'rgba(75, 85, 99, 0.5)',
      borderWidth: 1,
      textStyle: { color: '#f3f4f6' },
      axisPointer: {
        lineStyle: { color: '#6b7280', width: 1 },
        crossStyle: { color: '#6b7280', width: 1 }
      }
    },
    timeline: {
      lineStyle: { color: colors[1], width: 1 },
      itemStyle: { color: colors[1], borderWidth: 1 },
      controlStyle: { color: colors[1], borderColor: colors[1], borderWidth: 0.5 },
      checkpointStyle: { color: colors[1], borderColor: `rgba(${hexToRgb(colors[1])}, 0.4)` },
      label: { color: colors[1] },
      emphasis: {
        itemStyle: { color: colors[1] },
        controlStyle: { color: colors[1], borderColor: colors[1], borderWidth: 0.5 },
        label: { color: colors[1] }
      }
    },
    visualMap: { color: [colors[3] || '#d0648a', colors[1] || '#22c3aa', colors[2] || '#7bd9a5'] },
    dataZoom: {
      backgroundColor: 'rgba(55, 65, 81, 0.3)',
      dataBackgroundColor: 'rgba(75, 85, 99, 0.5)',
      fillerColor: `rgba(${hexToRgb(colors[0])}, 0.3)`,
      handleColor: colors[1],
      handleSize: '100%',
      textStyle: { color: '#9ca3af' }
    },
    markPoint: {
      label: { color: '#ffffff' },
      emphasis: { label: { color: '#ffffff' } }
    }
  }
}

// Helper: Convert hex to RGB string
function hexToRgb(hex) {
  if (!hex) return '128, 128, 128'
  const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex)
  return result
    ? `${parseInt(result[1], 16)}, ${parseInt(result[2], 16)}, ${parseInt(result[3], 16)}`
    : '128, 128, 128'
}

// ============================================================================
// Theme Registration
// ============================================================================

/**
 * Register all themes with ECharts (light and dark variants)
 */
export function registerAllThemes() {
  Object.entries(THEME_COLORS).forEach(([name, colors]) => {
    echarts.registerTheme(name, createLightTheme(colors))
    echarts.registerTheme(`${name}-dark`, createDarkTheme(colors))
  })
}

/**
 * Register a single theme dynamically with ECharts
 * Used for user-created themes that need to be registered after initial load
 * @param {string} themeId - Unique theme identifier
 * @param {string[]} colors - Array of 6 color hex values
 */
export function registerDynamicTheme(themeId, colors) {
  if (!themeId || !colors || !Array.isArray(colors)) {
    console.warn('[ECharts] Invalid theme registration:', themeId, colors)
    return false
  }

  // Add to THEME_COLORS for future reference
  THEME_COLORS[themeId] = colors

  // Register both light and dark variants
  echarts.registerTheme(themeId, createLightTheme(colors))
  echarts.registerTheme(`${themeId}-dark`, createDarkTheme(colors))

  console.log('[ECharts] Registered dynamic theme:', themeId)
  return true
}

// Legacy function name for backward compatibility
export function registerWonderlandThemes() {
  registerAllThemes()
}

/**
 * Get theme name for ECharts based on theme ID and dark mode
 * @param {string} themeId - Theme identifier (e.g., 'privycs', 'wonderland', 'macarons')
 * @param {boolean} isDark - Whether dark mode is active
 * @returns {string} Full theme name for ECharts
 */
export function getThemeName(themeId, isDark) {
  const validThemeId = THEME_COLORS[themeId] ? themeId : 'privycs'
  return isDark ? `${validThemeId}-dark` : validThemeId
}

// Legacy function for backward compatibility
export function getWonderlandTheme(isDark) {
  return getThemeName('wonderland', isDark)
}

/**
 * Get colors for a specific theme
 * @param {string} themeId - Theme identifier
 * @returns {string[]} Array of color hex values
 */
export function getThemeColors(themeId) {
  return THEME_COLORS[themeId] || THEME_COLORS.privycs
}

// ============================================================================
// Exports
// ============================================================================

// Export all theme color palettes
export { THEME_COLORS }

// Export wonderland colors for backward compatibility
export const wonderlandColors = {
  primary: '#4ea397',
  secondary: '#22c3aa',
  tertiary: '#7bd9a5',
  accent1: '#d0648a',
  accent2: '#f58db2',
  accent3: '#f2b3c9',
  success: '#22c3aa',
  warning: '#f58db2',
  danger: '#d0648a',
  info: '#4ea397'
}

// Export default chart colors (wonderland) for backward compatibility
export const chartColors = THEME_COLORS.wonderland

export default {
  registerAllThemes,
  registerDynamicTheme,
  registerWonderlandThemes,
  getThemeName,
  getWonderlandTheme,
  getThemeColors,
  THEME_COLORS,
  wonderlandColors,
  chartColors
}
