// Edit these to match the amenity strings in your seed data.
// `value` is sent to the backend as-is, `label` is what people see.
export type AmenityOption = { value: string; label: string }

export const hotelAmenityOptions: AmenityOption[] = [
  { value: 'wifi', label: 'Wi-Fi' },
  { value: 'pool', label: 'Pool' },
  { value: 'parking', label: 'Parking' },
  { value: 'spa', label: 'Spa' },
  { value: 'gym', label: 'Gym' },
  { value: 'breakfast', label: 'Breakfast' },
]

export const roomAmenityOptions: AmenityOption[] = [
  { value: 'air_conditioning', label: 'Air conditioning' },
  { value: 'balcony', label: 'Balcony' },
  { value: 'tv', label: 'TV' },
  { value: 'minibar', label: 'Minibar' },
  { value: 'bathtub', label: 'Bathtub' },
]
