import { useQuery } from '@tanstack/react-query'
import { getHotel } from '../api/catalog.api'
import { catalogKeys } from '../api/catalog.keys'

export function useHotelDetails(id: string) {
  return useQuery({
    queryKey: catalogKeys.details(id),
    queryFn: ({ signal }) => getHotel(id, signal),
    enabled: id !== '',
  })
}
