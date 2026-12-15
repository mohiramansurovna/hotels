import { Link } from 'react-router-dom'
import { ImageOff, MapPin } from 'lucide-react'
import { Card } from '@/shared/components/ui/card.component'
import { formatPrice } from '@/shared/lib/format-price.util'
import { pluralize } from '@/shared/lib/date.util'
import type { SearchHotel } from '../api/catalog.schema'
import { AmenityList } from './amenity-list.component'
import { StarRating } from './star-rating.component'

type HotelCardProps = {
  hotel: SearchHotel
  nights: number | null
  // current search query string, carried to the details page so dates and guests stay
  queryString: string
}

export function HotelCard({ hotel, nights, queryString }: HotelCardProps) {
  const cover = hotel.photos[0]
  const cheapest = hotel.rooms.reduce<SearchHotel['rooms'][number] | null>(
    (best, room) => (best === null || room.price_per_night < best.price_per_night ? room : best),
    null,
  )

  return (
    <Link
      to={`/hotels/${hotel.id}${queryString ? `?${queryString}` : ''}`}
      className="group block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 ring-offset-background"
    >
      <Card className="flex flex-col overflow-hidden transition-colors group-hover:border-primary/60 md:flex-row">
        <div className="h-48 shrink-0 bg-muted md:h-auto md:w-64">
          {cover ? (
            <img src={cover} alt="" className="size-full object-cover" loading="lazy" />
          ) : (
            <div className="flex size-full items-center justify-center text-muted-foreground">
              <ImageOff className="size-7" aria-hidden />
            </div>
          )}
        </div>

        <div className="flex flex-1 flex-col gap-3 p-5 sm:flex-row sm:justify-between">
          <div className="min-w-0 space-y-2">
            <div className="space-y-1">
              <h2 className="text-xl font-semibold leading-tight group-hover:text-primary">
                {hotel.name}
              </h2>
              <StarRating stars={hotel.stars} />
            </div>
            <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
              <MapPin className="size-3.5 shrink-0" aria-hidden />
              <span className="truncate">
                {hotel.address}, {hotel.city}
              </span>
            </p>
            <p className="line-clamp-2 text-sm">{hotel.description}</p>
            <AmenityList amenities={hotel.amenities} max={4} />
          </div>

          <div className="flex shrink-0 flex-col justify-end sm:items-end sm:text-right">
            {cheapest ? (
              <>
                <p className="text-sm text-muted-foreground">From</p>
                <p className="text-2xl font-semibold leading-none">
                  {formatPrice(cheapest.price_per_night)}
                </p>
                <p className="text-sm text-muted-foreground">per night</p>
                {nights !== null && cheapest.total_price > 0 && (
                  <p className="mt-1 text-sm">
                    {formatPrice(cheapest.total_price)} for {pluralize(nights, 'night')}
                  </p>
                )}
                <p className="mt-2 text-xs text-muted-foreground">
                  {pluralize(hotel.rooms.length, 'room type')} available
                </p>
              </>
            ) : (
              <p className="text-sm text-muted-foreground">No rooms available</p>
            )}
          </div>
        </div>
      </Card>
    </Link>
  )
}
