import { z } from 'zod'
import { httpPost } from '@/shared/api/http.client'
import { toApiDate } from '@/shared/lib/date.util'

const createdBookingSchema = z.object({
  id: z.string(),
  status: z.string(),
  total_price: z.number(),
  expires_at: z.string(),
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

export type CreatedBooking = z.infer<typeof createdBookingSchema>
