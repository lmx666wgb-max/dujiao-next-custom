export interface SupportSession {
  session_token: string
  api_base: string
  ws_path: string
  inbox_id: string
}

export interface SupportAttachment {
  uuid?: string
  name?: string
  size?: number
  content_type?: string
  url?: string
  thumbnail_url?: string
}

export interface SupportAuthor {
  id?: number
  first_name?: string
  last_name?: string
  type?: string
  avatar_url?: string | null
}

export interface SupportMessage {
  id?: number
  uuid: string
  conversation_uuid: string
  created_at: string
  content?: string
  text_content?: string
  content_type?: string
  status?: string
  author?: SupportAuthor
  attachments?: SupportAttachment[]
}

export interface SupportConversation {
  uuid: string
  status?: string
  created_at?: string
  last_message?: {
    content?: string
    created_at?: string
    attachments?: SupportAttachment[]
  }
  unread_message_count?: number
}

export interface SupportConversationDetail {
  conversation: SupportConversation
  messages: SupportMessage[]
}

export interface SupportEvent {
  type: string
  data?: unknown
}
