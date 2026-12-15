import { httpGet } from '@/shared/api/http.client'
import type { SearchFilters } from '../catalog.types'
import { buildSearchParams, PAGE_SIZE } from '../lib/search-params.util'
import { hotelDetailsSchema, searchResultSchema } from './catalog.schema'

// GET /catalog/
export async function searchHotels(filters: SearchFilters, signal?: AbortSignal) {
  const params = buildSearchParams(filters)
  params.set('page', String(filters.page))
  params.set('limit', String(PAGE_SIZE))

  return searchResultSchema.parse(await httpGet('/catalog/', { params, signal }))
}

// GET /catalog/{id}
export async function getHotel(id: string, signal?: AbortSignal) {
  return hotelDetailsSchema.parse(await httpGet(`/catalog/${encodeURIComponent(id)}`, { signal }))
}
