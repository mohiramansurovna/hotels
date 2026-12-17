import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Bot, MessageCircle, Plus, Send, X } from 'lucide-react'
import {
  getChatSession,
  listChatSessions,
  sendChatMessage,
} from '@/features/chat/api/chat.api'
import type { ChatSession } from '@/features/chat/api/chat.schema'
import { HttpError } from '@/shared/api/http.client'
import { Button } from '@/shared/components/ui/button.component'

type ChatMessage = {
  role: 'user' | 'assistant'
  text: string
}

type ChatSidebarProps = {
  open: boolean
  accessToken: string | null
  onClose: () => void
}

function getChatErrorMessage(error: unknown) {
  if (error instanceof HttpError) {
    if (error.status === 0) return "Can't reach the chat service. Check your connection and try again."
    if (error.status === 401) return 'Your sign-in has expired. Sign in again to continue chatting.'
    if (error.status === 404) return 'This chat session is no longer available. Start a new chat.'
    if (error.status >= 500) return 'The hotel assistant is temporarily unavailable. Please try again shortly.'
    return error.message
  }

  return error instanceof Error ? error.message : 'We could not send your message. Please try again.'
}

function getSessionLabel(session: ChatSession) {
  const title = session.title.trim()
  if (title) return title.length > 72 ? `${title.slice(0, 69)}…` : title
  return `Chat from ${new Date(session.created_at).toLocaleDateString()}`
}

export function ChatSidebar({ open, accessToken, onClose }: ChatSidebarProps) {
  const [sessionId, setSessionId] = useState<string | null>(null)
  const [sessions, setSessions] = useState<ChatSession[]>([])
  const [sessionsLoaded, setSessionsLoaded] = useState(false)
  const [sessionsError, setSessionsError] = useState<string | null>(null)
  const [sessionsRevision, setSessionsRevision] = useState(0)
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [draft, setDraft] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [isSending, setIsSending] = useState(false)
  const [isLoadingSession, setIsLoadingSession] = useState(false)
  const [sessionLoadError, setSessionLoadError] = useState<string | null>(null)
  const bottomRef = useRef<HTMLDivElement>(null)
  const sessionRequestRef = useRef(0)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, isSending])

  useEffect(() => {
    if (!open || !accessToken) return

    let active = true
    listChatSessions(accessToken)
      .then((result) => {
        if (!active) return
        setSessions(result)
        setSessionsError(null)
        setSessionsLoaded(true)
      })
      .catch((cause: unknown) => {
        if (!active) return
        setSessionsError(getChatErrorMessage(cause))
        setSessionsLoaded(true)
      })

    return () => {
      active = false
    }
  }, [open, accessToken, sessionsRevision])

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const text = draft.trim()
    if (!text || !accessToken || isSending || isLoadingSession) return

    setDraft('')
    setError(null)
    setSessionLoadError(null)
    setMessages((current) => [...current, { role: 'user', text }])
    setIsSending(true)

    try {
      const response = await sendChatMessage(
        { session_id: sessionId ?? undefined, text },
        accessToken,
      )
      setSessionId(response.session_id)
      setMessages((current) => [...current, { role: 'assistant', text: response.reply }])
      setSessionsRevision((revision) => revision + 1)
    } catch (cause) {
      setError(getChatErrorMessage(cause))
    } finally {
      setIsSending(false)
    }
  }

  async function selectSession(nextSessionID: string) {
    const requestID = ++sessionRequestRef.current
    setError(null)
    setSessionLoadError(null)

    if (!nextSessionID) {
      setSessionId(null)
      setMessages([])
      setIsLoadingSession(false)
      return
    }
    if (!accessToken) return

    setSessionId(nextSessionID)
    setMessages([])
    setIsLoadingSession(true)

    try {
      const result = await getChatSession(nextSessionID, accessToken)
      if (sessionRequestRef.current !== requestID) return
      setSessionId(result.session_id)
      setMessages(
        result.messages
          .flatMap((message) => {
            if (message.role !== 'user' && message.role !== 'assistant') return []
            return [{ role: message.role, text: message.content }]
          }),
      )
    } catch (cause) {
      if (sessionRequestRef.current === requestID) {
        setSessionLoadError(getChatErrorMessage(cause))
      }
    } finally {
      if (sessionRequestRef.current === requestID) setIsLoadingSession(false)
    }
  }

  function startNewChat() {
    sessionRequestRef.current += 1
    setSessionId(null)
    setMessages([])
    setDraft('')
    setError(null)
    setSessionLoadError(null)
    setIsLoadingSession(false)
  }

  return (
    <aside
      id="chat-sidebar"
      aria-label="Hotel assistant chat"
      className={
        open
          ? 'fixed inset-x-0 bottom-0 top-14 z-40 flex min-h-0 flex-col border-l bg-card md:sticky md:top-0 md:h-[calc(100vh-3.5rem)] md:w-[22rem] md:shrink-0'
          : 'hidden'
      }
    >
      <div className="flex h-16 shrink-0 items-center gap-3 border-b px-4">
        <div className="flex size-9 items-center justify-center rounded-full bg-secondary text-secondary-foreground">
          <Bot aria-hidden="true" className="size-5" />
        </div>
        <div className="min-w-0 flex-1">
          <h2 className="font-display font-semibold">Hotel assistant</h2>
          <p className="text-xs text-muted-foreground">Here to help with your stay</p>
        </div>
        <Button
          variant="ghost"
          size="icon"
          aria-label="Start a new chat"
          title="Start a new chat"
          onClick={startNewChat}
        >
          <Plus />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          className="md:hidden"
          aria-label="Close chat"
          title="Close chat"
          onClick={onClose}
        >
          <X />
        </Button>
      </div>

      <div className="shrink-0 space-y-2 border-b px-4 py-3">
        <label className="sr-only" htmlFor="chat-session-select">
          Select a previous chat
        </label>
        <select
          id="chat-session-select"
          className="h-10 w-full rounded-md border border-input bg-card px-3 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-not-allowed disabled:opacity-60"
          value={sessionId ?? ''}
          disabled={!sessionsLoaded || sessions.length === 0 || isLoadingSession || isSending}
          onChange={(event) => void selectSession(event.target.value)}
        >
          <option value="">
            {sessionsLoaded
              ? sessions.length > 0
                ? 'New conversation'
                : 'No previous chats'
              : 'Loading chats…'}
          </option>
          {sessions.map((session) => (
            <option key={session.id} value={session.id}>
              {getSessionLabel(session)}
            </option>
          ))}
        </select>
        {sessionsError && (
          <p role="alert" className="text-sm text-destructive">
            {sessionsError}
          </p>
        )}
      </div>

      <div
        className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4"
        aria-live="polite"
        aria-relevant="additions text"
      >
        {isLoadingSession ? (
          <p className="my-auto text-center text-sm text-muted-foreground">Loading conversation…</p>
        ) : messages.length === 0 ? (
          <div className="my-auto flex flex-col items-center px-4 text-center">
            <div className="mb-4 flex size-12 items-center justify-center rounded-full bg-secondary text-secondary-foreground">
              <MessageCircle aria-hidden="true" className="size-6" />
            </div>
            <h3 className="mb-2 text-lg font-semibold">How can I help?</h3>
            <p className="text-sm leading-6 text-muted-foreground">
              Ask me about hotels, stays, or planning your next trip.
            </p>
          </div>
        ) : (
          messages.map((message, index) => (
            <div
              key={`${index}-${message.role}`}
              className={`flex ${message.role === 'user' ? 'justify-end' : 'justify-start'}`}
            >
              <p
                className={`max-w-[88%] whitespace-pre-wrap rounded-2xl px-3.5 py-2.5 text-sm leading-6 ${
                  message.role === 'user'
                    ? 'rounded-br-sm bg-primary text-primary-foreground'
                    : 'rounded-bl-sm bg-muted text-foreground'
                }`}
              >
                {message.text}
              </p>
            </div>
          ))
        )}
        {isSending && (
          <p className="w-fit rounded-2xl rounded-bl-sm bg-muted px-3.5 py-2.5 text-sm text-muted-foreground">
            Thinking…
          </p>
        )}
        {error && (
          <p role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
            {error}
          </p>
        )}
        {sessionLoadError && (
          <p role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 p-3 text-sm text-destructive">
            {sessionLoadError}
          </p>
        )}
        <div ref={bottomRef} />
      </div>

      <form onSubmit={handleSubmit} className="shrink-0 border-t p-4">
        <div className="flex items-end gap-2 rounded-xl border bg-background p-2 focus-within:ring-2 focus-within:ring-ring">
          <textarea
            aria-label="Your message"
            className="max-h-32 min-h-10 flex-1 resize-none bg-transparent px-2 py-2 text-sm outline-none placeholder:text-muted-foreground"
            placeholder="Write a message…"
            rows={1}
            value={draft}
            disabled={!accessToken || isSending || isLoadingSession}
            onChange={(event) => setDraft(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter' && !event.shiftKey) {
                event.preventDefault()
                event.currentTarget.form?.requestSubmit()
              }
            }}
          />
          <Button
            type="submit"
            size="icon"
            aria-label="Send message"
            disabled={!draft.trim() || isSending || isLoadingSession || !accessToken}
          >
            <Send />
          </Button>
        </div>
        <p className="mt-2 text-center text-xs text-muted-foreground">
          Enter to send · Shift + Enter for a new line
        </p>
      </form>
    </aside>
  )
}
