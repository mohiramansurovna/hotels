import { z } from 'zod'

export const sendChatMessageResponseSchema = z.object({
  session_id: z.string().min(1),
  reply: z.string(),
})

export const chatSessionSchema = z.object({
  id: z.string().min(1),
  title: z.string(),
  created_at: z.string(),
  updated_at: z.string(),
})

export const chatSessionsSchema = z.array(chatSessionSchema)

export const chatUI = z.object({
  type: z.string(),
  data: z.unknown().optional(),
})

export const chatMessageSchema = z.object({
  seq: z.number(),
  role: z.enum(['user', 'assistant', 'tool']),
  content: z.string(),
  created_at: z.string(),
  ui: chatUI.optional(),
})

export const chatSessionMessagesSchema = z.object({
  session_id: z.string().min(1),
  messages: z.array(chatMessageSchema),
})

export type SendChatMessageResponse = z.infer<typeof sendChatMessageResponseSchema>
export type ChatSession = z.infer<typeof chatSessionSchema>
export type ChatUI = z.infer<typeof chatUI>
export type ChatMessageRecord = z.infer<typeof chatMessageSchema>
