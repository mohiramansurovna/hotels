export type SearchFilters = {
  city: string
  checkIn: string // YYYY-MM-DD, empty when not set
  checkOut: string // YYYY-MM-DD, empty when not set
  adults: number // 0 = no filter
  children: number // 0 = no filter
  maxPrice: number // 0 = no filter, price per night
  hotelAmenities: string[]
  roomAmenities: string[]
  page: number
}
