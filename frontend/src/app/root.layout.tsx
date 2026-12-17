import { useLayoutEffect, useState } from 'react'
import { MessageCircle, Moon, Sun } from 'lucide-react'
import { Link, Outlet, ScrollRestoration } from 'react-router-dom'
import { useAuth } from '@/features/auth/auth.context'
import { ChatSidebar } from '@/features/chat/components/chat-sidebar.component'
import { Button } from '@/shared/components/ui/button.component'

type Theme = 'light' | 'dark'

function getInitialTheme(): Theme {
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'light' || savedTheme === 'dark') return savedTheme
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function RootLayout() {
  const { accessToken, signOut } = useAuth()
  const [theme, setTheme] = useState<Theme>(getInitialTheme)
  const [chatOpen, setChatOpen] = useState(false)

  useLayoutEffect(() => {
    document.documentElement.dataset.theme = theme
    document.documentElement.style.colorScheme = theme
    localStorage.setItem('theme', theme)
  }, [theme])

  return (
    <div className="flex min-h-screen flex-col">
      <header className="border-b bg-primary text-primary-foreground">
        <div className="mx-auto flex h-14 max-w-6xl items-center px-4 sm:px-6">
          <Link
            to="/"
            className="font-display text-xl font-semibold tracking-tight focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-foreground"
          >
            Hotels
          </Link>
          {accessToken ? (
            <>
              <Button
                asChild
                variant="ghost"
                className="ml-auto text-primary-foreground hover:bg-primary-foreground/15"
              >
                <Link to="/account">Account</Link>
              </Button>
              <Button
                variant="ghost"
                className="text-primary-foreground hover:bg-primary-foreground/15"
                onClick={() => {
                  setChatOpen(false)
                  signOut()
                }}
              >
                Sign out
              </Button>
            </>
          ) : (
            <Button
              asChild
              variant="ghost"
              className="ml-auto text-primary-foreground hover:bg-primary-foreground/15"
            >
              <Link to="/sign-in">Sign in</Link>
            </Button>
          )}
          {accessToken && (
            <Button
              variant="ghost"
              size="icon"
              className="text-primary-foreground hover:bg-primary-foreground/15"
              aria-label={chatOpen ? 'Close chat' : 'Open chat'}
              aria-controls="chat-sidebar"
              aria-expanded={chatOpen}
              title={chatOpen ? 'Close chat' : 'Open chat'}
              onClick={() => setChatOpen((open) => !open)}
            >
              <MessageCircle />
            </Button>
          )}
          <Button
            variant="ghost"
            size="icon"
            className="text-primary-foreground hover:bg-primary-foreground/15"
            aria-label="Toggle dark mode"
            aria-pressed={theme === 'dark'}
            title={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
            onClick={() => setTheme((current) => (current === 'dark' ? 'light' : 'dark'))}
          >
            {theme === 'dark' ? <Sun /> : <Moon />}
          </Button>
        </div>
      </header>
      <div className="flex min-h-0 flex-1">
        <main className="min-w-0 flex-1">
          <Outlet />
        </main>
        <ChatSidebar
          key={accessToken ? 'authenticated' : 'anonymous'}
          open={chatOpen && Boolean(accessToken)}
          accessToken={accessToken}
          onClose={() => setChatOpen(false)}
        />
      </div>
      <ScrollRestoration />
    </div>
  )
}
