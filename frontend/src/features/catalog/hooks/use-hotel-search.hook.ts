import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { searchHotels } from '../api/catalog.api'
import { catalogKeys } from '../api/catalog.keys'
import type { SearchFilters } from '../catalog.types'

export function useHotelSearch(filters: SearchFilters) {
  return useQuery({
    queryKey: catalogKeys.search(filters),
    queryFn: ({ signal }) => searchHotels(filters, signal),
    placeholderData: keepPreviousData,
  })
}
