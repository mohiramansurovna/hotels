import { httpGet, httpPost } from '@/shared/api/http.client'
import {
  chatSessionMessagesSchema,
  chatSessionsSchema,
  sendChatMessageResponseSchema,
} from './chat.schema'

type SendChatMessageInput = {
  session_id?: string
  text: string
}

export async function sendChatMessage(input: SendChatMessageInput, token: string) {
  return sendChatMessageResponseSchema.parse(
    await httpPost('/chat/messages', input, token),
  )
}

export async function listChatSessions(token: string) {
  return chatSessionsSchema.parse(await httpGet('/chat/sessions', { token }))
}

export async function getChatSession(sessionID: string, token: string) {
  return chatSessionMessagesSchema.parse(
    await httpGet(`/chat/sessions/${encodeURIComponent(sessionID)}`, { token }),
  )
}
