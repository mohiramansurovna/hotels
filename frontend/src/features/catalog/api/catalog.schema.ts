import { z } from 'zod'

// Go encodes a nil slice as null, so treat null / missing as an empty list
const stringList = z
  .array(z.string())
  .nullish()
  .transform((value) => value ?? [])

// mirrors presenters.SearchRoomResultResponse
export const searchRoomSchema = z.object({
  id: z.string(),
  name: z.string(),
  capacity_adults: z.number(),
  capacity_children: z.number(),
  area_sqm: z.number(),
  beds: z.string(),
  amenities: stringList,
  photos: stringList,
  price_per_night: z.number(),
  total_price: z.number(),
})

const hotelBase = {
  id: z.string(),
  name: z.string(),
  city: z.string(),
  address: z.string(),
  stars: z.number(),
  description: z.string(),
  amenities: stringList,
  photos: stringList,
  check_in_time: z.string(),
  check_out_time: z.string(),
}

// mirrors presenters.SearchHotelResultResponse
export const searchHotelSchema = z.object({
  ...hotelBase,
  rooms: z
    .array(searchRoomSchema)
    .nullish()
    .transform((value) => value ?? []),
})

// mirrors presenters.SearchResultWithPaginationResponse
export const searchResultSchema = z.object({
  items: z
    .array(searchHotelSchema)
    .nullish()
    .transform((value) => value ?? []),
  page: z.number(),
  total_pages: z.number(),
  total_results: z.number(),
})

// mirrors presenters.HotelResponse.
// rooms are lenient because the backend currently returns the domain rooms.Room struct
export const hotelRoomSchema = z.object({
  id: z.string(),
  name: z.string(),
  capacity_adults: z.number().optional(),
  capacity_children: z.number().optional(),
  area_sqm: z.number().optional(),
  beds: z.string().optional(),
  amenities: stringList,
  photos: stringList,
  price_per_night: z.number().optional(),
  total_price: z.number().optional(),
})

export const hotelDetailsSchema = z.object({
  ...hotelBase,
  rooms: z
    .array(hotelRoomSchema)
    .nullish()
    .transform((value) => value ?? []),
})

export const roomDetailsSchema = z.object({
  id: z.string(),
  hotel_id: z.string(),
  name: z.string(),
  capacity_adults: z.number(),
  capacity_children: z.number(),
  area_sqm: z.number(),
  beds: z.string(),
  amenities: stringList,
  photos: stringList,
  price_per_night: z.number(),
})

export type SearchRoom = z.infer<typeof searchRoomSchema>
export type SearchHotel = z.infer<typeof searchHotelSchema>
export type SearchResult = z.infer<typeof searchResultSchema>
export type HotelRoom = z.infer<typeof hotelRoomSchema>
export type HotelDetails = z.infer<typeof hotelDetailsSchema>
export type RoomDetails = z.infer<typeof roomDetailsSchema>
