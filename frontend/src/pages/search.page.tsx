import { useEffect, useState } from 'react'
import { SearchX, SlidersHorizontal, TriangleAlert } from 'lucide-react'
import { Button } from '@/shared/components/ui/button.component'
import { StateMessage } from '@/shared/components/state-message.component'
import { nightsBetween, pluralize } from '@/shared/lib/date.util'
import { FiltersPanel } from '@/features/catalog/components/filters-panel.component'
import { HotelCard } from '@/features/catalog/components/hotel-card.component'
import { HotelCardSkeleton } from '@/features/catalog/components/hotel-card-skeleton.component'
import { Pagination } from '@/features/catalog/components/pagination.component'
import { SearchForm } from '@/features/catalog/components/search-form.component'
import { useHotelSearch } from '@/features/catalog/hooks/use-hotel-search.hook'
import { useSearchFilters } from '@/features/catalog/hooks/use-search-filters.hook'

export function SearchPage() {
  const { filters, update, clearFilters, queryString } = useSearchFilters()
  const { data, isPending, isError, error, isFetching, refetch } = useHotelSearch(filters)
  const [filtersOpen, setFiltersOpen] = useState(false)

  const nights = filters.checkIn && filters.checkOut ? nightsBetween(filters.checkIn, filters.checkOut) : null

  // jump back to the top when the page changes
  useEffect(() => {
    window.scrollTo({ top: 0 })
  }, [filters.page])

  // re-mount the form when the URL changes from outside (back button, shared link)
  const formKey = [filters.city, filters.checkIn, filters.checkOut, filters.adults, filters.children].join('|')

  return (
    <>
      <section className="border-b bg-card">
        <div className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
          <h1 className="mb-5 text-3xl font-semibold sm:text-4xl">Find a place to stay</h1>
          <SearchForm
            key={formKey}
            initial={filters}
            onSubmit={(values) => update(values)}
          />
        </div>
      </section>

      <div className="mx-auto grid max-w-6xl gap-6 px-4 py-8 sm:px-6 lg:grid-cols-[18rem_1fr]">
        <aside className="lg:sticky lg:top-6 lg:self-start">
          <Button
            variant="outline"
            className="mb-3 w-full lg:hidden"
            aria-expanded={filtersOpen}
            onClick={() => setFiltersOpen((open) => !open)}
          >
            <SlidersHorizontal />
            {filtersOpen ? 'Hide filters' : 'Show filters'}
          </Button>
          <div className={filtersOpen ? 'block' : 'hidden lg:block'}>
            <FiltersPanel
              key={filters.maxPrice}
              filters={filters}
              onChange={update}
              onClear={clearFilters}
            />
          </div>
        </aside>

        <section aria-live="polite" className="min-w-0 space-y-4">
          {isPending ? (
            <div className="space-y-4">
              {Array.from({ length: 4 }, (_, index) => (
                <HotelCardSkeleton key={index} />
              ))}
            </div>
          ) : isError ? (
            <StateMessage
              icon={TriangleAlert}
              title="Couldn't load hotels"
              description={error instanceof Error ? error.message : 'Something went wrong.'}
            >
              <Button onClick={() => refetch()}>Try again</Button>
            </StateMessage>
          ) : data.items.length === 0 ? (
            <StateMessage
              icon={SearchX}
              title="No hotels match your search"
              description="Try different dates, a nearby city, or remove some filters."
            >
              <Button variant="outline" onClick={clearFilters}>
                Clear filters
              </Button>
            </StateMessage>
          ) : (
            <>
              <p className="text-sm text-muted-foreground">
                {pluralize(data.total_results, 'hotel')}
                {filters.city ? ` in ${filters.city}` : ''}
                {nights !== null ? `, ${pluralize(nights, 'night')}` : ''}
              </p>
              <div
                className={`space-y-4 transition-opacity ${isFetching ? 'opacity-60' : 'opacity-100'}`}
              >
                {data.items.map((hotel) => (
                  <HotelCard
                    key={hotel.id}
                    hotel={hotel}
                    nights={nights}
                    queryString={queryString}
                  />
                ))}
              </div>
              <Pagination
                page={data.page}
                totalPages={data.total_pages}
                onChange={(page) => update({ page })}
              />
            </>
          )}
        </section>
      </div>
    </>
  )
}
