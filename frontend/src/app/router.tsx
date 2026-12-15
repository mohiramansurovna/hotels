import { createBrowserRouter } from 'react-router-dom'
import { HotelDetailsPage } from '@/pages/hotel-details.page'
import { NotFoundPage } from '@/pages/not-found.page'
import { SearchPage } from '@/pages/search.page'
import { RootLayout } from './root.layout'

export const router = createBrowserRouter([
  {
    element: <RootLayout />,
    children: [
      { path: '/', element: <SearchPage /> },
      { path: '/hotels/:id', element: <HotelDetailsPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])
