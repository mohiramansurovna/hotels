import { createContext, useContext, useState, type ReactNode } from 'react'
import { signInWithPassword } from './api/auth.api'

type AuthContextValue = {
  accessToken: string | null
  signIn: (email: string, password: string) => Promise<void>
  signOut: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)
const ACCESS_TOKEN_KEY = 'hotels.accessToken'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [accessToken, setAccessToken] = useState(() => sessionStorage.getItem(ACCESS_TOKEN_KEY))

  async function signIn(email: string, password: string) {
    const token = await signInWithPassword(email, password)
    sessionStorage.setItem(ACCESS_TOKEN_KEY, token)
    setAccessToken(token)
  }

  function signOut() {
    sessionStorage.removeItem(ACCESS_TOKEN_KEY)
    setAccessToken(null)
  }

  return (
    <AuthContext.Provider value={{ accessToken, signIn, signOut }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth must be used within AuthProvider')
  return context
}
