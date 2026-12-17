import { useQuery } from '@tanstack/react-query'
import { getRoom } from '../api/catalog.api'
import { catalogKeys } from '../api/catalog.keys'

export function useRoomDetails(id: string) {
  return useQuery({
    queryKey: catalogKeys.roomDetails(id),
    queryFn: ({ signal }) => getRoom(id, signal),
    enabled: id !== '',
  })
}
