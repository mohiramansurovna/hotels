import type { SearchFilters } from '../catalog.types'

export const catalogKeys = {
  all: ['catalog'] as const,
  search: (filters: SearchFilters) => [...catalogKeys.all, 'search', filters] as const,
  details: (id: string) => [...catalogKeys.all, 'details', id] as const,
  roomDetails: (id: string) => [...catalogKeys.all, 'room-details', id] as const,
}
