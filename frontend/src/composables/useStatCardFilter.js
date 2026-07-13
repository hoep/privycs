import { unref } from 'vue'

/**
 * Click-to-filter for KPI/stat cards.
 *
 * A card "owns" one value of an existing filter ref. The card is active while
 * the filter holds that value; clicking an active card clears the filter back
 * to the view's "show everything" sentinel (toggle-off).
 *
 * The composable never touches the view's rows -- it only reads and writes the
 * filter ref the view already owns, so the existing filtering/fetching logic
 * stays the single source of truth.
 *
 * @param {import('vue').Ref} filterRef  Filter ref the cards drive. Single-valued.
 * @param {object}   [options]
 * @param {*}        [options.allValue='']  Sentinel meaning "no filter". Views differ:
 *                                          '' (WebAccessView), 'all' (PeersView), null
 *                                          (UnifiedConnectionsView).
 * @param {Function} [options.onChange]     Ran after every change with the new value.
 *                                          Where views need side effects the filter ref
 *                                          alone cannot express: pagination rewind
 *                                          (currentPage = 1) and server-side refetch
 *                                          (loadData()).
 */
export function useStatCardFilter(filterRef, options = {}) {
  const { allValue = '', onChange } = options

  const isActive = (value) => unref(filterRef) === value

  // Toggling an already-active card falls back to allValue. Clicking the
  // all-card is therefore idempotent -- it resolves to allValue either way.
  const apply = (value) => {
    filterRef.value = isActive(value) ? allValue : value
    if (onChange) onChange(filterRef.value)
  }

  /**
   * Everything one clickable card needs. Spread it onto a <button>:
   *
   *   <button type="button" class="dx-kpi is-clickable" v-bind="statCard('active')">
   *
   * A native <button> already carries role=button, tabindex and Enter/Space
   * activation, so no role/tabindex/keydown handlers are added here: a manual
   * keydown.space handler on a button double-fires (keydown, then the native
   * click on keyup) and would cancel its own toggle.
   */
  const statCard = (value) => ({
    class: { 'is-active': isActive(value) },
    'aria-pressed': isActive(value),
    onClick: () => apply(value),
  })

  return { isActive, apply, statCard }
}
