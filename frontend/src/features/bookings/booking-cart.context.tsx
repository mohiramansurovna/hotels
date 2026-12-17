import { createContext, useContext, useRef, useState, type ReactNode } from 'react'
import { z } from 'zod'

const BOOKING_CART_KEY = 'hotels.bookingItems'

const bookingCartItemSchema = z.object({
  roomId: z.string(),
  roomName: z.string(),
  pricePerNight: z.number().nonnegative(),
  quantity: z.number().int().min(1).max(1000),
  adults: z.number().int().min(1).max(32767),
  children: z.number().int().min(0).max(32767),
})

const bookingCartSchema = z.array(bookingCartItemSchema)

export type BookingCartItem = z.infer<typeof bookingCartItemSchema>
type NewBookingCartItem = Omit<BookingCartItem, 'quantity'>

type BookingCartContextValue = {
  items: BookingCartItem[]
  storageError: string | null
  addRoom: (item: NewBookingCartItem) => boolean
  removeRoom: (roomId: string) => void
  setQuantity: (roomId: string, quantity: number) => void
  removeBookedItems: (items: Array<Pick<BookingCartItem, 'roomId' | 'quantity'>>) => void
}

const BookingCartContext = createContext<BookingCartContextValue | null>(null)

function readStoredItems(): BookingCartItem[] {
  try {
    const stored = localStorage.getItem(BOOKING_CART_KEY)
    if (!stored) return []

    const parsed: unknown = JSON.parse(stored)
    const result = bookingCartSchema.safeParse(parsed)
    if (result.success) return result.data

    console.error('Stored booking items are invalid.', result.error)
    localStorage.removeItem(BOOKING_CART_KEY)
  } catch (error) {
    console.error('Could not read stored booking items.', error)
  }

  return []
}

export function BookingCartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<BookingCartItem[]>(readStoredItems)
  const [storageError, setStorageError] = useState<string | null>(null)
  const itemsRef = useRef(items)

  function saveItems(nextItems: BookingCartItem[]) {
    itemsRef.current = nextItems
    setItems(nextItems)
    try {
      localStorage.setItem(BOOKING_CART_KEY, JSON.stringify(nextItems))
      if (storageError !== null) setStorageError(null)
    } catch (error) {
      console.error('Could not save booking items.', error)
      setStorageError('Your booking list could not be saved in this browser.')
    }
  }

  function addRoom(item: NewBookingCartItem): boolean {
    const currentItems = itemsRef.current
    if (currentItems.some((existing) => existing.roomId === item.roomId)) return false
    saveItems([...currentItems, { ...item, quantity: 1 }])
    return true
  }

  function removeRoom(roomId: string) {
    saveItems(itemsRef.current.filter((item) => item.roomId !== roomId))
  }

  function setQuantity(roomId: string, quantity: number) {
    if (!Number.isInteger(quantity) || quantity < 1 || quantity > 1000) return
    saveItems(
      itemsRef.current.map((item) => (item.roomId === roomId ? { ...item, quantity } : item)),
    )
  }

  function removeBookedItems(bookedItems: Array<Pick<BookingCartItem, 'roomId' | 'quantity'>>) {
    saveItems(
      itemsRef.current.flatMap((item) => {
        const booked = bookedItems.find((bookedItem) => bookedItem.roomId === item.roomId)
        if (!booked) return [item]
        const remainingQuantity = item.quantity - booked.quantity
        return remainingQuantity > 0 ? [{ ...item, quantity: remainingQuantity }] : []
      }),
    )
  }

  return (
    <BookingCartContext.Provider
      value={{ items, storageError, addRoom, removeRoom, setQuantity, removeBookedItems }}
    >
      {children}
    </BookingCartContext.Provider>
  )
}

export function useBookingCart() {
  const context = useContext(BookingCartContext)
  if (!context) throw new Error('useBookingCart must be used within BookingCartProvider')
  return context
}
