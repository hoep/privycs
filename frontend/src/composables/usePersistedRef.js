import { ref, watch } from 'vue'

/**
 * A ref whose value is persisted to localStorage under `key`. Used for time-range
 * filters so the user's selection is remembered across reloads/navigation.
 *
 * @param {string} key - localStorage key (namespaced, e.g. 'privycs:dash-activity-range')
 * @param {*} defaultValue - value used when nothing is stored yet
 */
export function usePersistedRef(key, defaultValue) {
  let initial = defaultValue
  try {
    const stored = localStorage.getItem(key)
    if (stored !== null) initial = JSON.parse(stored)
  } catch (e) {
    // ignore corrupt/inaccessible storage -- fall back to default
  }
  const state = ref(initial)
  watch(state, (v) => {
    try {
      localStorage.setItem(key, JSON.stringify(v))
    } catch (e) {
      // ignore quota/availability errors
    }
  })
  return state
}
