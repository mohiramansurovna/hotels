import { httpGet } from '@/shared/api/http.client'
import { toApiDate } from '@/shared/lib/date.util'
import type { SearchFilters } from '../catalog.types'
import { buildSearchParams, PAGE_SIZE } from '../lib/search-params.util'
import { hotelDetailsSchema, roomDetailsSchema, searchResultSchema } from './catalog.schema'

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

// GET /catalog/room/{id}
export async function getRoom(id: string, signal?: AbortSignal) {
  return roomDetailsSchema.parse(
    await httpGet(`/catalog/room/${encodeURIComponent(id)}`, { signal }),
  )
}

// GET /catalog/room/{id}/available
export async function checkRoomAvailability(id: string, checkIn: string, checkOut: string) {
  const params = new URLSearchParams({
    checkIn: toApiDate(checkIn),
    checkOut: toApiDate(checkOut),
  })
  const result: unknown = await httpGet(
    `/catalog/room/${encodeURIComponent(id)}/available`,
    { params },
  )
  if (typeof result !== 'boolean') {
    throw new Error('The availability service returned an unexpected response.')
  }
  return result
}
