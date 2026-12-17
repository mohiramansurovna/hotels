import { useState } from 'react'
import { z } from 'zod'
import { Link } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { useAuth } from '@/features/auth/auth.context'
import { cancelBooking as cancelBookingRequest, type CancelledBooking } from '@/features/bookings/api/booking.api'
import { HttpError } from '@/shared/api/http.client'
import { Badge } from '@/shared/components/ui/badge.component'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { formatPrice } from '@/shared/lib/format-price.util'
import {
  hotelDetailsSchema,
  searchResultSchema,
} from '@/features/catalog/api/catalog.schema'
import type { ChatUI } from '../api/chat.schema'

const availabilitySchema = z.object({
  room_id: z.string(),
  check_in: z.string(),
  check_out: z.string(),
  available: z.boolean(),
})

const bookingItemSchema = z.object({
  room_id: z.string(),
  quantity: z.number(),
  adults: z.number(),
  children: z.number(),
  check_in: z.string(),
  check_out: z.string(),
})

const bookingSchema = z.object({
  id: z.string(),
  status: z.string(),
  total_price: z.number(),
  expires_at: z.string(),
  items: z.array(bookingItemSchema),
})
type Booking = z.infer<typeof bookingSchema>

const orderSchema = z.object({
  order_number: z.number(),
  booking_id: z.string(),
  status: z.string(),
  amount: z.number(),
})

function ResultCard({ children }: { children: React.ReactNode }) {
  return <Card className="w-full space-y-2 p-3 text-sm shadow-none">{children}</Card>
}

function HotelListResult({ data }: { data: unknown }) {
  const parsed = searchResultSchema.safeParse(data)
  if (!parsed.success) return <InvalidResult />

  const result = parsed.data
  return (
    <ResultCard>
      <p className="font-medium">
        {result.total_results} {result.total_results === 1 ? 'hotel' : 'hotels'} found
      </p>
      {result.items.length > 0 ? (
        <ul className="space-y-2">
          {result.items.map((hotel) => {
            const cheapest = hotel.rooms.reduce<number | null>(
              (price, room) => price === null ? room.price_per_night : Math.min(price, room.price_per_night),
              null,
            )
            return (
              <li key={hotel.id}>
                <Link
                  to={`/hotels/${hotel.id}`}
                  className="block rounded-lg border p-2.5 hover:border-primary/60 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                  <span className="block font-medium">{hotel.name}</span>
                  <span className="block text-xs text-muted-foreground">
                    {hotel.address}, {hotel.city}
                  </span>
                  {cheapest !== null && (
                    <span className="mt-1 block text-xs">
                      From {formatPrice(cheapest)} per night
                    </span>
                  )}
                </Link>
              </li>
            )
          })}
        </ul>
      ) : (
        <p className="text-muted-foreground">No matching hotels were found.</p>
      )}
    </ResultCard>
  )
}

function HotelDetailsResult({ data }: { data: unknown }) {
  const parsed = hotelDetailsSchema.safeParse(data)
  if (!parsed.success) return <InvalidResult />

  const hotel = parsed.data
  return (
    <ResultCard>
      <div>
        <p className="font-medium">{hotel.name}</p>
        <p className="text-xs text-muted-foreground">{hotel.address}, {hotel.city}</p>
      </div>
      {hotel.description && <p>{hotel.description}</p>}
      {hotel.amenities.length > 0 && (
        <p className="text-xs text-muted-foreground">
          Amenities: {hotel.amenities.join(', ')}
        </p>
      )}
      <Link
        to={`/hotels/${hotel.id}`}
        className="inline-block text-sm font-medium text-primary underline-offset-4 hover:underline"
      >
        View hotel
      </Link>
    </ResultCard>
  )
}

function AvailabilityResult({ data }: { data: unknown }) {
  const parsed = availabilitySchema.safeParse(data)
  if (!parsed.success) return <InvalidResult />

  const result = parsed.data
  return (
    <ResultCard>
      <div className="flex items-center justify-between gap-2">
        <p className="font-medium">Room availability</p>
        <Badge variant={result.available ? 'default' : 'outline'}>
          {result.available ? 'Available' : 'Unavailable'}
        </Badge>
      </div>
      <p className="text-xs text-muted-foreground">
        {result.check_in} – {result.check_out}
      </p>
      <Link
        to={`/rooms/${result.room_id}`}
        className="text-xs font-medium text-primary underline-offset-4 hover:underline"
      >
        View room
      </Link>
    </ResultCard>
  )
}

function BookingResult({ data }: { data: unknown }) {
  const parsed = bookingSchema.safeParse(data)
  if (!parsed.success) return <InvalidResult />

  return <BookingCard booking={parsed.data} />
}

function BookingListResult({ data }: { data: unknown }) {
  const parsed = z.array(bookingSchema).safeParse(data)
  if (!parsed.success) return <InvalidResult />

  return (
    <ResultCard>
      <p className="font-medium">
        {parsed.data.length} {parsed.data.length === 1 ? 'booking' : 'bookings'}
      </p>
      {parsed.data.length === 0 ? (
        <p className="text-muted-foreground">There are no bookings on your account yet.</p>
      ) : (
        <ul className="space-y-2">
          {parsed.data.map((booking) => (
            <BookingCard key={booking.id} booking={booking} compact />
          ))}
        </ul>
      )}
    </ResultCard>
  )
}

function BookingCard({ booking, compact = false }: { booking: Booking; compact?: boolean }) {
  const [updatedBooking, setUpdatedBooking] = useState<Booking | null>(null)
  const currentBooking = updatedBooking?.id === booking.id ? updatedBooking : booking

  const firstItem = currentBooking.items[0]
  const isCancelled = currentBooking.status === 'cancelled'
  const canCancel = ['pending', 'confirmed'].includes(currentBooking.status)
  const content = (
    <>
      <div className="flex items-center justify-between gap-2">
        {compact ? (
          <span className="font-medium">{formatPrice(currentBooking.total_price)}</span>
        ) : (
          <p className="font-medium">{isCancelled ? 'Booking cancelled' : 'Booking details'}</p>
        )}
        <Badge variant="outline">{currentBooking.status}</Badge>
      </div>
      <p className="text-xs text-muted-foreground">
        {firstItem
          ? `${firstItem.check_in} – ${firstItem.check_out}`
          : 'Dates unavailable'}
        {!compact && currentBooking.items.length > 1 && ` · ${currentBooking.items.length} room types`}
      </p>
      {!compact && (
        <>
          <p className="font-medium">{formatPrice(currentBooking.total_price)}</p>
          <p className="text-xs text-muted-foreground">
            Booking ID: <span className="break-all">{currentBooking.id}</span>
          </p>
        </>
      )}
      {canCancel && (
        <CancelBookingAction
          bookingId={currentBooking.id}
          onCancelled={(cancelled) => setUpdatedBooking(cancelled)}
        />
      )}
      {isCancelled && (
        <p className="text-xs text-muted-foreground">
          If you paid for this booking, your refund will be issued shortly.
        </p>
      )}
    </>
  )

  return compact
    ? <li className="space-y-2 rounded-lg border p-2.5">{content}</li>
    : <ResultCard>{content}</ResultCard>
}

function CancelBookingAction({
  bookingId,
  onCancelled,
}: {
  bookingId: string
  onCancelled: (booking: CancelledBooking) => void
}) {
  const { accessToken, signOut } = useAuth()
  const mutation = useMutation({
    mutationFn: async () => {
      if (!accessToken) throw new Error('Sign in to cancel this booking.')
      try {
        return await cancelBookingRequest(bookingId, accessToken)
      } catch (error) {
        if (error instanceof HttpError && error.status === 401) signOut()
        throw error
      }
    },
    onSuccess: onCancelled,
  })

  if (!accessToken) return null

  return (
    <div className="space-y-2">
      <Button
        type="button"
        variant="destructive"
        size="sm"
        disabled={mutation.isPending}
        onClick={() => mutation.mutate()}
      >
        {mutation.isPending ? 'Cancelling…' : 'Cancel booking'}
      </Button>
      {mutation.isError && (
        <p className="text-xs text-destructive" role="alert">
          {mutation.error instanceof Error
            ? mutation.error.message
            : 'Could not cancel this booking.'}
        </p>
      )}
    </div>
  )
}

function OrderResult({ data }: { data: unknown }) {
  const parsed = orderSchema.safeParse(data)
  if (!parsed.success) return <InvalidResult />

  const order = parsed.data
  return (
    <ResultCard>
      <div className="flex items-center justify-between gap-2">
        <p className="font-medium">Payment order #{order.order_number}</p>
        <Badge variant="outline">{order.status}</Badge>
      </div>
      <p>{formatPrice(order.amount)}</p>
      <p className="text-xs text-muted-foreground">
        Booking ID: <span className="break-all">{order.booking_id}</span>
      </p>
    </ResultCard>
  )
}

function InvalidResult() {
  return (
    <ResultCard>
      <p className="text-muted-foreground">This result could not be displayed.</p>
    </ResultCard>
  )
}

export function ToolResult({ ui }: { ui: ChatUI }) {
  switch (ui.type) {
    case 'hotel_list':
      return <HotelListResult data={ui.data} />
    case 'hotel_details':
      return <HotelDetailsResult data={ui.data} />
    case 'availability':
      return <AvailabilityResult data={ui.data} />
    case 'booking':
      return <BookingResult data={ui.data} />
    case 'booking_list':
      return <BookingListResult data={ui.data} />
    case 'order':
      return <OrderResult data={ui.data} />
    default:
      return <InvalidResult />
  }
}
