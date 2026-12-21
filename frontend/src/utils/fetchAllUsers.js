import { apiRequest } from '@/config/api'

// The users API pages (default 50, at most 100 per page). Lists that read a
// single page silently lost every user past the first 50.
export async function fetchAllUsers(params = new URLSearchParams()) {
  const all = []
  for (let page = 1; page <= 1000; page++) {
    params.set('page', String(page))
    params.set('page_size', '100')
    const data = await apiRequest(`/api/v1/users?${params.toString()}`)
    const batch = data?.users || []
    all.push(...batch)
    if (batch.length < 100 || all.length >= (data?.total_count ?? 0)) break
  }
  return all
}
