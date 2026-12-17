import type { ReactNode } from 'react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AuthProvider } from '@/features/auth/auth.context'
import { BookingCartProvider } from '@/features/bookings/booking-cart.context'
import { HttpError } from '@/shared/api/http.client'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      // retrying a 4xx never helps, only retry network and server errors
      retry: (failureCount, error) =>
        !(error instanceof HttpError && error.status >= 400 && error.status < 500) &&
        failureCount < 2,
    },
  },
})

export function Providers({ children }: { children: ReactNode }) {
  return (
    <BookingCartProvider>
      <AuthProvider>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </AuthProvider>
    </BookingCartProvider>
  )
}
