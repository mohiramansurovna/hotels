import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Bot, MessageCircle, Plus, Send, X } from 'lucide-react'
import {
  getChatSession,
  listChatSessions,
  sendChatMessage,
} from '@/features/chat/api/chat.api'
import type { ChatMessageRecord, ChatSession, ChatUI } from '@/features/chat/api/chat.schema'
import { HttpError } from '@/shared/api/http.client'
import { Alert, AlertDescription } from '@/shared/components/ui/alert.component'
import { Button } from '@/shared/components/ui/button.component'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/shared/components/ui/select.component'
import { Textarea } from '@/shared/components/ui/textarea.component'
import { ToolResult } from './tool-result.component'

type ChatMessage = {
  role: 'user' | 'assistant' | 'tool'
  text: string
  ui?: ChatUI
}

type ChatSidebarProps = {
  open: boolean
  accessToken: string | null
  onClose: () => void
}

function toChatMessages(records: ChatMessageRecord[]): ChatMessage[] {
  const result: ChatMessage[] = []
  for (const record of records) {
    if (record.role === 'tool') {
      if (record.ui) result.push({ role: 'tool', text: '', ui: record.ui })
      continue
    }

    result.push({
      role: record.role,
      text: record.content,
      ...(record.ui ? { ui: record.ui } : {}),
    })
  }
  return result
}

function getChatErrorMessage(error: unknown) {
  if (error instanceof HttpError) {
    if (error.status === 0) return "Can't reach the chat service. Check your connection and try again."
    if (error.status === 401) return 'Your sign-in has expired. Sign in again to continue chatting.'
    if (error.status === 403) return 'Complete your account profile before using chat.'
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
      try {
        const session = await getChatSession(response.session_id, accessToken)
        setMessages(toChatMessages(session.messages))
        setSessionLoadError(null)
      } catch (cause) {
        setSessionLoadError(getChatErrorMessage(cause))
      }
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
      setMessages(toChatMessages(result.messages))
    } catch (cause) {
      if (sessionRequestRef.current === requestID) {
        setSessionLoadError(getChatErrorMessage(cause))
        if (cause instanceof HttpError && cause.status === 404) setSessionId(null)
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
        <Select
          value={sessionsLoaded ? sessionId ?? 'new' : undefined}
          disabled={!sessionsLoaded || Boolean(sessionsError) || isLoadingSession || isSending}
          onValueChange={(value) => void selectSession(value === 'new' ? '' : value)}
        >
          <SelectTrigger id="chat-session-select" aria-label="Select a previous chat">
            <SelectValue
              placeholder={sessionsLoaded ? 'Choose a conversation' : 'Loading chats…'}
            />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="new">New conversation</SelectItem>
            {sessions.map((session) => (
              <SelectItem key={session.id} value={session.id}>
                {getSessionLabel(session)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        {sessionsLoaded && sessions.length === 0 && !sessionsError && (
          <p className="text-xs text-muted-foreground">No previous chats yet.</p>
        )}
        {sessionsError && (
          <Alert variant="destructive" className="px-3 py-2">
            <AlertDescription>{sessionsError}</AlertDescription>
          </Alert>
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
              {message.role === 'tool' && message.ui ? (
                <div className="w-full max-w-[88%]">
                  <ToolResult ui={message.ui} />
                </div>
              ) : (
                <div className="flex max-w-[88%] flex-col items-start gap-2">
                  {message.text && (
                    <p
                      className={`whitespace-pre-wrap rounded-2xl px-3.5 py-2.5 text-sm leading-6 ${
                        message.role === 'user'
                          ? 'rounded-br-sm bg-primary text-primary-foreground'
                          : 'rounded-bl-sm bg-muted text-foreground'
                      }`}
                    >
                      {message.text}
                    </p>
                  )}
                  {message.ui && (
                    <div className="w-full">
                      <ToolResult ui={message.ui} />
                    </div>
                  )}
                </div>
              )}
            </div>
          ))
        )}
        {isSending && (
          <p className="w-fit rounded-2xl rounded-bl-sm bg-muted px-3.5 py-2.5 text-sm text-muted-foreground">
            Thinking…
          </p>
        )}
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        {sessionLoadError && (
          <Alert variant="destructive">
            <AlertDescription>{sessionLoadError}</AlertDescription>
          </Alert>
        )}
        <div ref={bottomRef} />
      </div>

      <form onSubmit={handleSubmit} className="shrink-0 border-t p-4">
        <div className="flex items-end gap-2 rounded-xl border bg-background p-2 focus-within:ring-2 focus-within:ring-ring">
          <Textarea
            aria-label="Your message"
            className="min-h-10 max-h-32 flex-1 resize-none border-0 bg-transparent px-2 py-2 shadow-none focus-visible:ring-0"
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
