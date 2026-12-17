import { useState, type FormEvent } from 'react'
import { Minus, Plus, ShoppingBag, Trash2, X } from 'lucide-react'
import { Link } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { createBooking } from '@/features/bookings/api/booking.api'
import { useBookingCart } from '@/features/bookings/booking-cart.context'
import { useAuth } from '@/features/auth/auth.context'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import { Card } from '@/shared/components/ui/card.component'
import { Input } from '@/shared/components/ui/input.component'
import { Label } from '@/shared/components/ui/label.component'
import { nightsBetween, pluralize, todayIso } from '@/shared/lib/date.util'
import { formatPrice } from '@/shared/lib/format-price.util'

type BookingSidebarProps = {
  open: boolean
  onClose: () => void
}

export function BookingSidebar({ open, onClose }: BookingSidebarProps) {
  const { accessToken } = useAuth()
  const { items, storageError, removeRoom, setQuantity, removeBookedItems } = useBookingCart()
  const [checkIn, setCheckIn] = useState('')
  const [checkOut, setCheckOut] = useState('')
  const [formError, setFormError] = useState('')
  const booking = useMutation({
    mutationFn: (input: {
      checkIn: string
      checkOut: string
      items: Array<{
        roomId: string
        quantity: number
        adults: number
        children: number
      }>
    }) => {
      if (!accessToken) throw new Error('Sign in to book these rooms.')
      return createBooking(input, accessToken)
    },
    onSuccess: (_result, input) => removeBookedItems(input.items),
  })
  const nights = nightsBetween(checkIn, checkOut)
  const total = nights === null
    ? null
    : items.reduce((sum, item) => sum + item.pricePerNight * item.quantity * nights, 0)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (items.length === 0) return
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
    booking.mutate({
      checkIn,
      checkOut,
      items: items.map(({ roomId, quantity, adults, children }) => ({
        roomId,
        quantity,
        adults,
        children,
      })),
    })
  }

  return (
    <aside
      id="booking-sidebar"
      aria-label="Current bookings"
      className={
        open
          ? 'fixed inset-x-0 bottom-0 top-14 z-40 flex min-h-0 flex-col border-l bg-card md:sticky md:top-0 md:h-[calc(100vh-3.5rem)] md:w-[24rem] md:shrink-0'
          : 'hidden'
      }
    >
      <div className="flex h-16 shrink-0 items-center gap-3 border-b px-4">
        <ShoppingBag className="size-5 text-muted-foreground" aria-hidden />
        <div className="min-w-0 flex-1">
          <h2 className="font-display font-semibold">Current bookings</h2>
          <p className="text-xs text-muted-foreground">
            {pluralize(items.length, 'room type')} saved
          </p>
        </div>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Close bookings"
          title="Close bookings"
          onClick={onClose}
        >
          <X />
        </Button>
      </div>

      <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
        {storageError && (
          <Alert variant="destructive">
            <AlertDescription>{storageError}</AlertDescription>
          </Alert>
        )}

        {items.length === 0 && !booking.data ? (
          <p className="my-auto text-center text-sm text-muted-foreground">
            Add room types from their details pages to start your booking.
          </p>
        ) : (
          <>
            {items.length > 0 && (
              <>
                <ul className="space-y-3">
                  {items.map((item) => (
                    <li key={item.roomId}>
                      <Card className="space-y-3 p-4 shadow-none">
                        <div className="flex items-start gap-2">
                          <div className="min-w-0 flex-1">
                            <h3 className="font-medium">{item.roomName}</h3>
                            <p className="text-sm text-muted-foreground">
                              {formatPrice(item.pricePerNight)} per night ·{' '}
                              {pluralize(item.adults, 'adult')}
                              {item.children > 0 && `, ${pluralize(item.children, 'child', 'children')}`}
                            </p>
                          </div>
                          <Button
                            variant="ghost"
                            size="icon"
                            aria-label={`Remove ${item.roomName}`}
                            title={`Remove ${item.roomName}`}
                            disabled={booking.isPending}
                            onClick={() => removeRoom(item.roomId)}
                          >
                            <Trash2 />
                          </Button>
                        </div>
                        <div className="flex items-center justify-between">
                          <span className="text-sm text-muted-foreground">Rooms</span>
                          <div className="flex items-center gap-2">
                            <Button
                              variant="outline"
                              size="icon"
                              className="size-8"
                              aria-label={`Decrease ${item.roomName} quantity`}
                              disabled={item.quantity <= 1 || booking.isPending}
                              onClick={() => setQuantity(item.roomId, item.quantity - 1)}
                            >
                              <Minus />
                            </Button>
                            <span className="min-w-5 text-center text-sm">{item.quantity}</span>
                            <Button
                              variant="outline"
                              size="icon"
                              className="size-8"
                              aria-label={`Increase ${item.roomName} quantity`}
                              disabled={item.quantity >= 1000 || booking.isPending}
                              onClick={() => setQuantity(item.roomId, item.quantity + 1)}
                            >
                              <Plus />
                            </Button>
                          </div>
                        </div>
                      </Card>
                    </li>
                  ))}
                </ul>

                <form onSubmit={handleSubmit} noValidate className="space-y-3 border-t pt-4">
                  <div>
                    <h3 className="font-semibold">Stay dates</h3>
                    <p className="text-xs text-muted-foreground">
                      Dates apply to every room in this booking.
                    </p>
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="booking-check-in">Check-in</Label>
                    <Input
                      id="booking-check-in"
                      type="date"
                      min={todayIso()}
                      required
                      disabled={booking.isPending}
                      value={checkIn}
                      onChange={(event) => {
                        setCheckIn(event.target.value)
                        setFormError('')
                        booking.reset()
                      }}
                    />
                  </div>
                  <div className="space-y-1.5">
                    <Label htmlFor="booking-check-out">Check-out</Label>
                    <Input
                      id="booking-check-out"
                      type="date"
                      min={checkIn || todayIso()}
                      required
                      disabled={booking.isPending}
                      value={checkOut}
                      onChange={(event) => {
                        setCheckOut(event.target.value)
                        setFormError('')
                        booking.reset()
                      }}
                    />
                  </div>

                  {nights !== null && total !== null && (
                    <p className="text-sm font-medium">
                      Estimated total: {formatPrice(total)} for {pluralize(nights, 'night')}
                    </p>
                  )}

                  {accessToken ? (
                    <Button type="submit" className="w-full" disabled={booking.isPending}>
                      {booking.isPending ? 'Booking rooms…' : 'Book rooms'}
                    </Button>
                  ) : (
                    <Button asChild className="w-full">
                      <Link to="/sign-in">Sign in to book rooms</Link>
                    </Button>
                  )}
                </form>
              </>
            )}

            {formError && (
              <Alert variant="destructive">
                <AlertDescription>{formError}</AlertDescription>
              </Alert>
            )}
            {booking.isError && (
              <Alert variant="destructive">
                <AlertDescription>
                  {booking.error instanceof Error
                    ? booking.error.message
                    : 'Could not book these rooms. Please try again.'}
                </AlertDescription>
              </Alert>
            )}
            {booking.isSuccess && (
              <Alert>
                <AlertDescription role="status">
                  Booking {booking.data.id} was created. It is held until{' '}
                  {new Intl.DateTimeFormat(undefined, {
                    dateStyle: 'medium',
                    timeStyle: 'short',
                  }).format(new Date(booking.data.expires_at))}
                  .
                </AlertDescription>
              </Alert>
            )}
          </>
        )}
      </div>
    </aside>
  )
}
