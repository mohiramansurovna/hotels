import { env } from '@/shared/config/env.config'

export class HttpError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'HttpError'
    this.status = status
  }
}

type GetOptions = {
  params?: URLSearchParams
  signal?: AbortSignal
  token?: string
}

async function readErrorMessage(response: Response): Promise<string> {
  try {
    const body: unknown = await response.json()
    if (body && typeof body === 'object' && 'error' in body && typeof body.error === 'string') {
      return body.error
    }
  } catch {
    // body was not JSON, fall through
  }
  return `Request failed (${response.status})`
}

export async function httpGet(path: string, options: GetOptions = {}): Promise<unknown> {
  const query = options.params?.toString()
  const url = `${env.apiUrl}${path}${query ? `?${query}` : ''}`
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (options.token) headers.Authorization = `Bearer ${options.token}`

  let response: Response
  try {
    response = await fetch(url, {
      signal: options.signal,
      headers,
    })
  } catch (cause) {
    if (cause instanceof DOMException && cause.name === 'AbortError') throw cause
    throw new HttpError(0, "Can't reach the server. Check your connection and try again.")
  }

  if (!response.ok) {
    throw new HttpError(response.status, await readErrorMessage(response))
  }

  return response.json()
}

export async function httpPut(path: string, body: unknown, token: string): Promise<unknown> {
  let response: Response
  try {
    response = await fetch(`${env.apiUrl}${path}`, {
      method: 'PUT',
      headers: {
        Accept: 'application/json',
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    })
  } catch (cause) {
    throw new HttpError(
      0,
      cause instanceof DOMException && cause.name === 'AbortError'
        ? 'Request was cancelled.'
        : "Can't reach the server. Check your connection and try again.",
    )
  }

  if (!response.ok) {
    throw new HttpError(response.status, await readErrorMessage(response))
  }

  return response.json()
}

export async function httpPost(path: string, body: unknown, token: string): Promise<unknown> {
  let response: Response
  try {
    response = await fetch(`${env.apiUrl}${path}`, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        Authorization: `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(body),
    })
  } catch (cause) {
    throw new HttpError(
      0,
      cause instanceof DOMException && cause.name === 'AbortError'
        ? 'Request was cancelled.'
        : "Can't reach the server. Check your connection and try again.",
    )
  }

  if (!response.ok) {
    throw new HttpError(response.status, await readErrorMessage(response))
  }

  return response.json()
}
