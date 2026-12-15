import type { SearchFilters } from '../catalog.types'

export const PAGE_SIZE = 10

function toPositiveInt(value: string | null): number {
  const parsed = Number.parseInt(value ?? '', 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 0
}

// The URL and the backend use the same param names, so one pair of functions serves both.
export function parseSearchFilters(params: URLSearchParams): SearchFilters {
  return {
    city: params.get('city') ?? '',
    checkIn: params.get('check_in') ?? '',
    checkOut: params.get('check_out') ?? '',
    adults: toPositiveInt(params.get('adults')),
    children: toPositiveInt(params.get('children')),
    maxPrice: toPositiveInt(params.get('max_price')),
    hotelAmenities: params.getAll('hotel_amenities'),
    roomAmenities: params.getAll('room_amenities'),
    page: toPositiveInt(params.get('page')) || 1,
  }
}

export function buildSearchParams(filters: SearchFilters): URLSearchParams {
  const params = new URLSearchParams()

  if (filters.city) params.set('city', filters.city)
  if (filters.checkIn) params.set('check_in', filters.checkIn)
  if (filters.checkOut) params.set('check_out', filters.checkOut)
  if (filters.adults > 0) params.set('adults', String(filters.adults))
  if (filters.children > 0) params.set('children', String(filters.children))
  if (filters.maxPrice > 0) params.set('max_price', String(filters.maxPrice))
  for (const amenity of filters.hotelAmenities) params.append('hotel_amenities', amenity)
  for (const amenity of filters.roomAmenities) params.append('room_amenities', amenity)
  if (filters.page > 1) params.set('page', String(filters.page))

  return params
}
