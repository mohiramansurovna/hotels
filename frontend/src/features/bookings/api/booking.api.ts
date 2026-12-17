import { z } from 'zod'
import { httpPost } from '@/shared/api/http.client'
import { toApiDate } from '@/shared/lib/date.util'

const createdBookingSchema = z.object({
  id: z.string(),
  status: z.string(),
  total_price: z.number(),
  expires_at: z.string(),
})

const bookingItemSchema = z.object({
  room_id: z.string(),
  quantity: z.number(),
  adults: z.number(),
  children: z.number(),
  price_per_night: z.number(),
  total_price: z.number(),
  check_in: z.string(),
  check_out: z.string(),
})

const cancelledBookingSchema = createdBookingSchema.extend({
  items: z.array(bookingItemSchema),
})

type CreateBookingInput = {
  checkIn: string
  checkOut: string
  items: Array<{
    roomId: string
    quantity: number
    adults: number
    children: number
  }>
}

export async function createBooking(input: CreateBookingInput, token: string) {
  const result = await httpPost(
    '/bookings/',
    {
      check_in: toApiDate(input.checkIn),
      check_out: toApiDate(input.checkOut),
      items: input.items.map(({ roomId, ...item }) => ({
        room_id: roomId,
        ...item,
      })),
    },
    token,
  )

  return createdBookingSchema.parse(result)
}

export async function cancelBooking(bookingId: string, token: string) {
  const result = await httpPost(`/bookings/${encodeURIComponent(bookingId)}/cancel`, {}, token)
  return cancelledBookingSchema.parse(result)
}

export type CreatedBooking = z.infer<typeof createdBookingSchema>
export type CancelledBooking = z.infer<typeof cancelledBookingSchema>
