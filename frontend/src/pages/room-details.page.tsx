import { useState, type FormEvent } from 'react'
import { ArrowLeft, BedDouble, Maximize2, TriangleAlert, Users } from 'lucide-react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { checkRoomAvailability } from '@/features/catalog/api/catalog.api'
import { useBookingCart } from '@/features/bookings/booking-cart.context'
import { AmenityList } from '@/features/catalog/components/amenity-list.component'
import { HotelGallery } from '@/features/catalog/components/hotel-gallery.component'
import { useRoomDetails } from '@/features/catalog/hooks/use-room-details.hook'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'
import { Skeleton } from '@/shared/components/ui/skeleton.component'
import { StateMessage } from '@/shared/components/state-message.component'
import { formatDisplayDate, nightsBetween, pluralize, todayIso } from '@/shared/lib/date.util'
import { formatPrice } from '@/shared/lib/format-price.util'

export function RoomDetailsPage() {
  const { id = '' } = useParams()
  const [params] = useSearchParams()
  const { data: room, isPending, isError, error, refetch } = useRoomDetails(id)
  const { items: bookingItems, addRoom } = useBookingCart()
  const [checkIn, setCheckIn] = useState(params.get('check_in') ?? '')
  const [checkOut, setCheckOut] = useState(params.get('check_out') ?? '')
  const [formError, setFormError] = useState('')
  const availability = useMutation({
    mutationFn: (dates: { checkIn: string; checkOut: string }) =>
      checkRoomAvailability(id, dates.checkIn, dates.checkOut),
  })
  const nights = nightsBetween(checkIn, checkOut)
  const isInBookings = bookingItems.some((item) => item.roomId === id)

  function getGuestCount(value: string | null, fallback: number, minimum: number): number {
    const parsed = Number(value)
    return Number.isInteger(parsed) && parsed >= minimum && parsed <= 32767 ? parsed : fallback
  }

  function handleAddToBookings() {
    if (!room) return
    addRoom({
      roomId: room.id,
      roomName: room.name,
      pricePerNight: room.price_per_night,
      adults: getGuestCount(params.get('adults'), 1, 1),
      children: getGuestCount(params.get('children'), 0, 0),
    })
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!checkIn || !checkOut) {
      setFormError('Choose both a check-in and a check-out date.')
      return
    }
    if (checkIn < todayIso()) {
      setFormError('Check-in cannot be in the past.')
      return
    }
    if (nights === null) {
      setFormError('Check-out must be after check-in.')
      return
    }

    setFormError('')
    availability.mutate({ checkIn, checkOut })
  }

  function updateDates(update: () => void) {
    update()
    setFormError('')
    availability.reset()
  }

  const backToHotel = room
    ? { pathname: `/hotels/${room.hotel_id}`, search: params.toString() }
    : '/'

  return (
    <div className="mx-auto max-w-6xl space-y-6 px-4 py-8 sm:px-6">
      <Button asChild variant="ghost" size="sm" className="-ml-3">
        <Link to={backToHotel}>
          <ArrowLeft />
          Back to hotel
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
          title="Couldn't load this room"
          description={error instanceof Error ? error.message : 'Something went wrong.'}
        >
          <Button onClick={() => refetch()}>Try again</Button>
        </StateMessage>
      ) : (
        <>
          <header className="space-y-2">
            <h1 className="text-3xl font-semibold sm:text-4xl">{room.name}</h1>
            <p className="text-muted-foreground">Room details</p>
          </header>

          <HotelGallery photos={room.photos} name={room.name} />

          <div className="grid gap-8 lg:grid-cols-[1fr_20rem]">
            <Card className="space-y-5 p-5 shadow-none">
              <h2 className="text-xl font-semibold">Room features</h2>
              <ul className="flex flex-wrap gap-x-6 gap-y-3 text-sm text-muted-foreground">
                <li className="flex items-center gap-2">
                  <Users className="size-4" aria-hidden />
                  {pluralize(room.capacity_adults, 'adult')}
                  {room.capacity_children > 0 &&
                    `, ${pluralize(room.capacity_children, 'child', 'children')}`}
                </li>
                <li className="flex items-center gap-2">
                  <BedDouble className="size-4" aria-hidden />
                  {room.beds}
                </li>
                {room.area_sqm > 0 && (
                  <li className="flex items-center gap-2">
                    <Maximize2 className="size-4" aria-hidden />
                    {room.area_sqm} m²
                  </li>
                )}
              </ul>
              <AmenityList amenities={room.amenities} />
              <div>
                <p className="text-2xl font-semibold">{formatPrice(room.price_per_night)}</p>
                <p className="text-sm text-muted-foreground">per night</p>
                {nights !== null && (
                  <p className="mt-2 text-sm">
                    {formatPrice(room.price_per_night * nights)} for {pluralize(nights, 'night')}
                  </p>
                )}
              </div>
              <div className="space-y-2">
                <Button
                  type="button"
                  className="w-full"
                  onClick={handleAddToBookings}
                  disabled={isInBookings}
                >
                  {isInBookings ? 'Added to bookings' : 'Add to bookings'}
                </Button>
                {isInBookings && (
                  <p className="text-xs text-muted-foreground">
                    Change the room quantity from your current bookings.
                  </p>
                )}
              </div>
            </Card>

            <Card className="self-start space-y-4 p-5 shadow-none">
              <div>
                <h2 className="text-lg font-semibold">Check availability</h2>
                <p className="text-sm text-muted-foreground">
                  Choose your dates to check this room.
                </p>
              </div>
              <form onSubmit={handleSubmit} noValidate className="space-y-3">
                <div className="space-y-1.5">
                  <Label htmlFor="room-check-in">Check-in</Label>
                  <Input
                    id="room-check-in"
                    type="date"
                    min={todayIso()}
                    required
                    value={checkIn}
                    onChange={(event) =>
                      updateDates(() => setCheckIn(event.target.value))
                    }
                  />
                </div>
                <div className="space-y-1.5">
                  <Label htmlFor="room-check-out">Check-out</Label>
                  <Input
                    id="room-check-out"
                    type="date"
                    min={checkIn || todayIso()}
                    required
                    value={checkOut}
                    onChange={(event) =>
                      updateDates(() => setCheckOut(event.target.value))
                    }
                  />
                </div>
                <Button type="submit" className="w-full" disabled={availability.isPending}>
                  {availability.isPending ? 'Checking…' : 'Check availability'}
                </Button>
              </form>

              {formError && (
                <Alert variant="destructive">
                  <AlertDescription>{formError}</AlertDescription>
                </Alert>
              )}
              {availability.isError && (
                <Alert variant="destructive">
                  <AlertDescription>
                    {availability.error instanceof Error
                      ? availability.error.message
                      : 'Could not check availability. Please try again.'}
                  </AlertDescription>
                </Alert>
              )}
              {availability.isSuccess &&
                availability.variables?.checkIn === checkIn &&
                availability.variables.checkOut === checkOut && (
                  <Alert>
                    <AlertDescription role="status">
                      {availability.data
                        ? `This room is available from ${formatDisplayDate(checkIn)} to ${formatDisplayDate(checkOut)}.`
                        : 'This room is not available for the selected dates.'}
                    </AlertDescription>
                  </Alert>
                )}
            </Card>
          </div>
        </>
      )}
    </div>
  )
}
