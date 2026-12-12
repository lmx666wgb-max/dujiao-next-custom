import { userApi } from '../../api/client'
import type {
  SupportConversation,
  SupportConversationDetail,
  SupportMessage,
  SupportSession,
} from './support.types'

export class SupportApiError extends Error {
  status: number

  constructor(message: string, status = 0) {
    super(message)
    this.name = 'SupportApiError'
    this.status = status
  }
}

export async function createSupportSession(): Promise<SupportSession> {
  const response = await userApi.post('/support/session')
  const data = response?.data?.data as SupportSession | undefined
  if (!data?.session_token || !data?.inbox_id) {
    throw new SupportApiError('客服会话创建失败')
  }
  return data
}

async function widgetRequest<T>(
  session: SupportSession,
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('Authorization', `Bearer ${session.session_token}`)
  headers.set('X-Libredesk-Inbox-ID', session.inbox_id)
  headers.set('Accept', 'application/json')

  let response: Response
  try {
    response = await fetch(`${session.api_base}${path}`, {
      ...init,
      headers,
      credentials: 'omit',
      cache: 'no-store',
    })
  } catch {
    throw new SupportApiError('网络连接失败，请稍后重试')
  }

  const text = await response.text()
  let payload: any = null
  if (text) {
    try {
      payload = JSON.parse(text)
    } catch {
      payload = null
    }
  }

  if (!response.ok) {
    const message = String(payload?.message || payload?.msg || '客服服务暂时不可用')
    throw new SupportApiError(message, response.status)
  }
  if (payload?.status === 'error') {
    throw new SupportApiError(String(payload?.message || '客服服务暂时不可用'), response.status)
  }
  return (payload?.data ?? payload) as T
}

export function listConversations(session: SupportSession): Promise<SupportConversation[]> {
  return widgetRequest<SupportConversation[]>(session, '/api/v1/widget/chat/conversations')
}

export function getConversation(session: SupportSession, uuid: string): Promise<SupportConversationDetail> {
  return widgetRequest<SupportConversationDetail>(
    session,
    `/api/v1/widget/chat/conversations/${encodeURIComponent(uuid)}`,
  )
}

export function initConversation(session: SupportSession, message: string): Promise<SupportConversationDetail> {
  return widgetRequest<SupportConversationDetail>(session, '/api/v1/widget/chat/conversations/init', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message }),
  })
}

export function sendTextMessage(
  session: SupportSession,
  conversationUUID: string,
  message: string,
): Promise<SupportMessage> {
  return widgetRequest<SupportMessage>(
    session,
    `/api/v1/widget/chat/conversations/${encodeURIComponent(conversationUUID)}/message`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ message }),
    },
  )
}

export function uploadImage(
  session: SupportSession,
  conversationUUID: string,
  file: File,
): Promise<SupportMessage> {
  const form = new FormData()
  form.append('conversation_uuid', conversationUUID)
  form.append('files', file, file.name || 'image.jpg')
  return widgetRequest<SupportMessage>(session, '/api/v1/widget/media/upload', {
    method: 'POST',
    body: form,
  })
}

export async function updateLastSeen(session: SupportSession, conversationUUID: string): Promise<void> {
  await widgetRequest<unknown>(
    session,
    `/api/v1/widget/chat/conversations/${encodeURIComponent(conversationUUID)}/update-last-seen`,
    { method: 'POST' },
  )
}
