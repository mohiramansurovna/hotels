import { BedDouble, Maximize2, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { formatPrice } from '@/shared/lib/format-price.util'
import { pluralize } from '@/shared/lib/date.util'
import type { HotelRoom } from '../api/catalog.schema'
import { AmenityList } from './amenity-list.component'

type RoomCardProps = {
  room: HotelRoom
  nights: number | null
  queryString?: string
}

export function RoomCard({ room, nights, queryString = '' }: RoomCardProps) {
  const cover = room.photos[0]
  const perNight = room.price_per_night
  // use the backend total when it exists, otherwise work it out from the chosen dates
  const total =
    room.total_price && room.total_price > 0
      ? room.total_price
      : perNight !== undefined && nights !== null
        ? perNight * nights
        : null

  return (
    <Card className="flex flex-col overflow-hidden sm:flex-row">
      {cover && (
        <img
          src={cover}
          alt=""
          className="h-44 w-full shrink-0 bg-muted object-cover sm:h-auto sm:w-52"
          loading="lazy"
        />
      )}

      <div className="flex flex-1 flex-col gap-3 p-5 sm:flex-row sm:justify-between">
        <div className="min-w-0 space-y-3">
          <h3 className="text-lg font-semibold">{room.name}</h3>
          <ul className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
            {room.capacity_adults !== undefined && (
              <li className="flex items-center gap-1.5">
                <Users className="size-4" aria-hidden />
                {pluralize(room.capacity_adults, 'adult')}
                {room.capacity_children ? `, ${pluralize(room.capacity_children, 'child', 'children')}` : ''}
              </li>
            )}
            {room.beds && (
              <li className="flex items-center gap-1.5">
                <BedDouble className="size-4" aria-hidden />
                {room.beds}
              </li>
            )}
            {room.area_sqm ? (
              <li className="flex items-center gap-1.5">
                <Maximize2 className="size-4" aria-hidden />
                {room.area_sqm} m²
              </li>
            ) : null}
          </ul>
          <AmenityList amenities={room.amenities} max={6} />
        </div>

        {perNight !== undefined && (
          <div className="shrink-0 sm:text-right">
            <p className="text-2xl font-semibold leading-none">{formatPrice(perNight)}</p>
            <p className="text-sm text-muted-foreground">per night</p>
            {total !== null && nights !== null && (
              <p className="mt-2 text-sm">
                {formatPrice(total)} for {pluralize(nights, 'night')}
              </p>
            )}
          </div>
        )}
        <div className="flex shrink-0 items-end">
          <Button asChild variant="outline">
            <Link to={`/rooms/${encodeURIComponent(room.id)}${queryString ? `?${queryString}` : ''}`}>
              View room details
            </Link>
          </Button>
        </div>
      </div>
    </Card>
  )
}
