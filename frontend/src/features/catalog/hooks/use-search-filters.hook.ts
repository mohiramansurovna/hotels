import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { SearchFilters } from '../catalog.types'
import { buildSearchParams, parseSearchFilters } from '../lib/search-params.util'

// Search filters live in the URL, so results can be shared and survive a refresh.
export function useSearchFilters() {
  const [params, setParams] = useSearchParams()
  const filters = useMemo(() => parseSearchFilters(params), [params])

  // Any change goes back to page 1 unless the patch sets the page itself.
  const update = useCallback(
    (patch: Partial<SearchFilters>) => {
      setParams((previous) =>
        buildSearchParams({ ...parseSearchFilters(previous), page: 1, ...patch }),
      )
    },
    [setParams],
  )

  const clearFilters = useCallback(() => {
    update({ maxPrice: 0, hotelAmenities: [], roomAmenities: [] })
  }, [update])

  return { filters, update, clearFilters, queryString: params.toString() }
}
