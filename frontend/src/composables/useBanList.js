// One page of the bans in force, sorted and searched by the server. A site has
// tens of thousands of automatic bans, so the browser never holds the list.
import { tr } from '@/i18n'
import { computed, onScopeDispose, reactive, watch } from 'vue'
import { apiRequest } from '@/config/api'
import { apiErrorText } from '@/utils/apiErrorText'

const SEARCH_DELAY = 300

/**
 * @param {'manual'|'automatic'} kind
 * @param {() => string} agentId site to show, empty for all sites
 * @param {(bans: Object[]) => void} onLoaded called after every loaded page
 */
export function useBanList (kind, agentId = () => '', onLoaded = () => {}) {
  const list = reactive({
    bans: [],
    total: 0,
    page: 1,
    perPage: 10,
    sortColumn: null,
    sortOrder: null,
    search: '',
    error: ''
  })
  list.totalPages = computed(() => Math.max(1, Math.ceil(list.total / list.perPage)))
  list.first = computed(() => (list.total ? (list.page - 1) * list.perPage + 1 : 0))
  list.last = computed(() => Math.min(list.page * list.perPage, list.total))

  let request = 0
  list.load = async () => {
    const current = ++request
    const params = new URLSearchParams({ kind, limit: list.perPage, offset: (list.page - 1) * list.perPage })
    if (agentId()) params.set('agent_id', agentId())
    if (list.search.trim()) params.set('search', list.search.trim())
    if (list.sortColumn) {
      params.set('sort', list.sortColumn)
      params.set('order', list.sortOrder)
    }
    try {
      const data = await apiRequest(`/api/v1/admin/crowdsec/bans?${params}`)
      if (current !== request) return
      list.bans = data.bans || []
      list.total = data.total || 0
      list.error = ''
      // The last entry of the last page is gone.
      if (list.page > list.totalPages) {
        list.page = list.totalPages
        return
      }
      onLoaded(list.bans)
    } catch (error) {
      if (current !== request) return
      // The old page stays: an empty table would read as "nothing is banned".
      list.error = apiErrorText(error) || tr('The bans could not be loaded')
    }
  }

  // Ascending, descending, unsorted.
  list.sortBy = (column) => {
    if (list.sortColumn !== column) {
      list.sortColumn = column
      list.sortOrder = 'asc'
    } else if (list.sortOrder === 'asc') {
      list.sortOrder = 'desc'
    } else {
      list.sortColumn = null
      list.sortOrder = null
    }
  }

  // Page 1 of the new selection; a changed page loads by itself.
  const restart = () => {
    if (list.page === 1) return list.load()
    list.page = 1
  }
  let timer
  watch(() => list.page, () => list.load())
  watch(() => [list.sortColumn, list.sortOrder, agentId()], restart)
  watch(() => list.search, () => {
    clearTimeout(timer)
    timer = setTimeout(restart, SEARCH_DELAY)
  })
  onScopeDispose(() => clearTimeout(timer))
  return list
}
