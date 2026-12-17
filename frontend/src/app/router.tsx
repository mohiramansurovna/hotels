import { createBrowserRouter } from 'react-router-dom'
import { AccountPage } from '@/pages/account.page'
import { HotelDetailsPage } from '@/pages/hotel-details.page'
import { NotFoundPage } from '@/pages/not-found.page'
import { RegisterPage } from '@/pages/register.page'
import { RoomDetailsPage } from '@/pages/room-details.page'
import { SearchPage } from '@/pages/search.page'
import { SignInPage } from '@/pages/sign-in.page'
import { RootLayout } from './root.layout'

export const router = createBrowserRouter([
  {
    element: <RootLayout />,
    children: [
      { path: '/', element: <SearchPage /> },
      { path: '/hotels/:id', element: <HotelDetailsPage /> },
      { path: '/rooms/:id', element: <RoomDetailsPage /> },
      { path: '/sign-in', element: <SignInPage /> },
      { path: '/register', element: <RegisterPage /> },
      { path: '/account', element: <AccountPage /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
])
