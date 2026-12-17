import { ArrowLeft, Clock, MapPin, TriangleAlert } from 'lucide-react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { Skeleton } from '@/shared/components/ui/skeleton.component'
import { StateMessage } from '@/shared/components/state-message.component'
import { formatDisplayDate, nightsBetween } from '@/shared/lib/date.util'
import { AmenityList } from '@/features/catalog/components/amenity-list.component'
import { HotelGallery } from '@/features/catalog/components/hotel-gallery.component'
import { RoomCard } from '@/features/catalog/components/room-card.component'
import { StarRating } from '@/features/catalog/components/star-rating.component'
import { useHotelDetails } from '@/features/catalog/hooks/use-hotel-details.hook'

export function HotelDetailsPage() {
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const { data: hotel, isPending, isError, error, refetch } = useHotelDetails(id)

  const checkIn = params.get('check_in') ?? ''
  const checkOut = params.get('check_out') ?? ''
  const nights = checkIn && checkOut ? nightsBetween(checkIn, checkOut) : null
  const backTo = { pathname: '/', search: params.toString() }

  return (
    <div className="mx-auto max-w-6xl space-y-6 px-4 py-8 sm:px-6">
      <Button asChild variant="ghost" size="sm" className="-ml-3">
        <Link to={backTo}>
          <ArrowLeft />
          Back to results
        </Link>
      </Button>

      {isPending ? (
        <div className="space-y-4">
          <Skeleton className="h-9 w-1/2" />
          <Skeleton className="aspect-[16/9] w-full" />
          <Skeleton className="h-24 w-full" />
        </div>
      ) : isError ? (
        <StateMessage
          icon={TriangleAlert}
          title="Couldn't load this hotel"
          description={error instanceof Error ? error.message : 'Something went wrong.'}
        >
          <Button onClick={() => refetch()}>Try again</Button>
        </StateMessage>
      ) : (
        <>
          <header className="space-y-2">
            <h1 className="text-3xl font-semibold sm:text-4xl">{hotel.name}</h1>
            <StarRating stars={hotel.stars} />
            <p className="flex items-center gap-1.5 text-muted-foreground">
              <MapPin className="size-4 shrink-0" aria-hidden />
              {hotel.address}, {hotel.city}
            </p>
          </header>

          <HotelGallery photos={hotel.photos} name={hotel.name} />

          <div className="grid gap-8 lg:grid-cols-[1fr_16rem]">
            <div className="space-y-4">
              <h2 className="text-xl font-semibold">About this hotel</h2>
              <p className="max-w-prose leading-relaxed">{hotel.description}</p>
              <AmenityList amenities={hotel.amenities} />
            </div>

            <Card className="self-start shadow-none">
              <dl className="space-y-3 p-5 text-sm">
                <div className="flex items-center gap-2">
                  <Clock className="size-4 text-muted-foreground" aria-hidden />
                  <dt className="text-muted-foreground">Check-in from</dt>
                  <dd className="ml-auto font-medium">{hotel.check_in_time}</dd>
                </div>
                <div className="flex items-center gap-2">
                  <Clock className="size-4 text-muted-foreground" aria-hidden />
                  <dt className="text-muted-foreground">Check-out by</dt>
                  <dd className="ml-auto font-medium">{hotel.check_out_time}</dd>
                </div>
              </dl>
            </Card>
          </div>

          <section className="space-y-4">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
              <h2 className="text-xl font-semibold">Rooms</h2>
              {nights !== null && (
                <p className="text-sm text-muted-foreground">
                  {formatDisplayDate(checkIn)} – {formatDisplayDate(checkOut)}
                </p>
              )}
            </div>

            {hotel.rooms.length === 0 ? (
              <p className="text-muted-foreground">No rooms are listed for this hotel yet.</p>
            ) : (
              <div className="space-y-4">
                {hotel.rooms.map((room) => (
                  <RoomCard key={room.id} room={room} nights={nights} queryString={params.toString()} />
                ))}
              </div>
            )}
          </section>
        </>
      )}
    </div>
  )
}
