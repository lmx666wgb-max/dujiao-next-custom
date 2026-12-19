import type { SupportAttachment, SupportMessage } from './support.types'

const MAX_IMAGE_BYTES = 5 * 1024 * 1024
const MAX_IMAGE_EDGE = 1920
const COMPRESS_THRESHOLD = 1.5 * 1024 * 1024

const ALLOWED_IMAGE_TYPES = new Set(['image/jpeg', 'image/png', 'image/gif', 'image/webp'])

export function isOwnMessage(message: SupportMessage): boolean {
  const type = String(message.author?.type || '').toLowerCase()
  return type === 'contact' || type === 'visitor'
}

export function isHtmlMessage(message: SupportMessage): boolean {
  return String(message.content_type || '').toLowerCase() === 'html'
}

/**
 * 纯文本显示内容。HTML 消息优先用后端生成的 text_content，
 * 避免把客服编辑器发出的 <p> 等标签直接展示给客户。
 */
export function messageText(message: SupportMessage): string {
  if (isHtmlMessage(message)) {
    const plain = String(message.text_content || '').trim()
    if (plain) return plain
    return htmlToPlainText(String(message.content || ''))
  }
  return String(message.content || message.text_content || '')
}

export function htmlToPlainText(html: string): string {
  const source = String(html || '').trim()
  if (!source) return ''
  const withBreaks = source
    .replace(/<(script|style)[^>]*>[\s\S]*?<\/\1>/gi, '')
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|div|li|blockquote|pre|h[1-6])>/gi, '\n')
    .replace(/<[^>]+>/g, '')
  return decodeHtmlEntities(withBreaks)
    .replace(/[ \t]+\n/g, '\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
}

function decodeHtmlEntities(value: string): string {
  return value
    .replace(/&nbsp;/gi, ' ')
    .replace(/&lt;/gi, '<')
    .replace(/&gt;/gi, '>')
    .replace(/&quot;/gi, '"')
    .replace(/&#0*39;|&apos;/gi, "'")
    .replace(/&amp;/gi, '&')
    .replace(/&#x([0-9a-f]+);/gi, (_, hex: string) => safeCodePoint(parseInt(hex, 16)))
    .replace(/&#(\d+);/g, (_, dec: string) => safeCodePoint(parseInt(dec, 10)))
}

function safeCodePoint(code: number): string {
  if (!Number.isFinite(code) || code < 0 || code > 0x10ffff) return ''
  try {
    return String.fromCodePoint(code)
  } catch {
    return ''
  }
}

export function messageAttachments(message: SupportMessage): SupportAttachment[] {
  return Array.isArray(message.attachments) ? message.attachments : []
}

export function imageAttachments(message: SupportMessage): SupportAttachment[] {
  return messageAttachments(message).filter((item) => {
    if (!item?.url) return false
    const type = String(item.content_type || '').toLowerCase()
    if (type.startsWith('image/')) return true
    return /\.(jpe?g|png|gif|webp)(\?|$)/i.test(item.url)
  })
}

export function normalizeAttachmentURL(raw?: string): string {
  const value = String(raw || '').trim()
  if (!value) return ''
  if (value.startsWith('/support-media/')) return value
  try {
    const url = new URL(value, window.location.origin)
    if (url.pathname.startsWith('/uploads/')) {
      return `/support-media${url.pathname}${url.search}${url.hash}`
    }
    if (url.origin === window.location.origin) {
      return `${url.pathname}${url.search}${url.hash}`
    }
    return raw as string
  } catch {
    return value
  }
}

export function formatMessageTime(iso?: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const now = new Date()
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  const startOfMessageDay = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
  const diffDays = Math.round((startOfToday - startOfMessageDay) / 86400000)
  const time = date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', hour12: false })
  if (diffDays === 0) return time
  if (diffDays === 1) return `昨天 ${time}`
  if (date.getFullYear() === now.getFullYear()) {
    return `${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${time}`
  }
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${time}`
}

export function shouldShowTimeDivider(previous: SupportMessage | null, current: SupportMessage): boolean {
  if (!previous) return true
  const prev = new Date(previous.created_at).getTime()
  const next = new Date(current.created_at).getTime()
  if (Number.isNaN(prev) || Number.isNaN(next)) return false
  return next - prev > 10 * 60 * 1000
}

export function mergeMessages(existing: SupportMessage[], incoming: SupportMessage[]): SupportMessage[] {
  const map = new Map<string, SupportMessage>()
  for (const message of [...existing, ...incoming]) {
    if (!message?.uuid) continue
    map.set(message.uuid, message)
  }
  return [...map.values()].sort((a, b) => {
    const left = new Date(a.created_at).getTime()
    const right = new Date(b.created_at).getTime()
    return (Number.isNaN(left) ? 0 : left) - (Number.isNaN(right) ? 0 : right)
  })
}

export function isNearBottom(element: HTMLElement | null, threshold = 80): boolean {
  if (!element) return true
  return element.scrollHeight - element.scrollTop - element.clientHeight <= threshold
}

export function scrollToBottom(element: HTMLElement | null, smooth = false): void {
  if (!element) return
  element.scrollTo({
    top: element.scrollHeight,
    behavior: smooth ? 'smooth' : 'auto',
  })
}

export function supportsImage(file: File): boolean {
  return ALLOWED_IMAGE_TYPES.has(String(file.type || '').toLowerCase())
}

export async function prepareImage(file: File): Promise<File> {
  if (!supportsImage(file)) {
    throw new Error('请选择 JPG、PNG、GIF 或 WebP 图片')
  }
  if (file.size > MAX_IMAGE_BYTES && file.type === 'image/gif') {
    throw new Error('图片不能超过 5MB')
  }

  if (file.type === 'image/gif') {
    if (file.size <= MAX_IMAGE_BYTES) return file
    throw new Error('图片不能超过 5MB')
  }

  let bitmap: ImageBitmap | null = null
  try {
    bitmap = await createImageBitmap(file)
  } catch {
    bitmap = null
  }

  const tooLargeDimensions = !!bitmap && Math.max(bitmap.width, bitmap.height) > MAX_IMAGE_EDGE
  if (!tooLargeDimensions && file.size <= COMPRESS_THRESHOLD) {
    bitmap?.close()
    if (file.size <= MAX_IMAGE_BYTES) return file
    throw new Error('图片不能超过 5MB')
  }

  let sourceWidth = bitmap?.width || 0
  let sourceHeight = bitmap?.height || 0
  let source: CanvasImageSource | null = bitmap
  if (!source) {
    const image = await loadImage(file)
    sourceWidth = image.naturalWidth || image.width
    sourceHeight = image.naturalHeight || image.height
    source = image
  }
  if (!sourceWidth || !sourceHeight) {
    bitmap?.close()
    throw new Error('无法读取这张图片')
  }

  const scale = Math.min(1, MAX_IMAGE_EDGE / Math.max(sourceWidth, sourceHeight))
  const width = Math.max(1, Math.round(sourceWidth * scale))
  const height = Math.max(1, Math.round(sourceHeight * scale))
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const context = canvas.getContext('2d')
  if (!context) {
    bitmap?.close()
    throw new Error('图片处理失败')
  }
  context.fillStyle = '#ffffff'
  context.fillRect(0, 0, width, height)
  context.drawImage(source, 0, 0, width, height)
  bitmap?.close()

  const blob = await canvasToBlob(canvas, 'image/jpeg', 0.82)
  if (!blob) throw new Error('图片处理失败')
  if (blob.size > MAX_IMAGE_BYTES) throw new Error('图片不能超过 5MB')
  const baseName = (file.name || 'image').replace(/\.[^.]+$/, '')
  return new File([blob], `${baseName}.jpg`, { type: 'image/jpeg', lastModified: Date.now() })
}

function loadImage(file: File): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const url = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      URL.revokeObjectURL(url)
      resolve(image)
    }
    image.onerror = () => {
      URL.revokeObjectURL(url)
      reject(new Error('无法读取这张图片'))
    }
    image.src = url
  })
}

function canvasToBlob(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality))
}

let audioContext: AudioContext | null = null

export function unlockSupportAudio(): void {
  try {
    if (!audioContext) {
      const Ctor = window.AudioContext || (window as any).webkitAudioContext
      if (!Ctor) return
      audioContext = new Ctor()
    }
    if (audioContext.state === 'suspended') {
      void audioContext.resume()
    }
  } catch {
    audioContext = null
  }
}

export function playSupportChime(): void {
  if (!audioContext || audioContext.state !== 'running') return
  try {
    const start = audioContext.currentTime
    const gain = audioContext.createGain()
    gain.gain.setValueAtTime(0.0001, start)
    gain.gain.exponentialRampToValueAtTime(0.05, start + 0.02)
    gain.gain.exponentialRampToValueAtTime(0.0001, start + 0.36)
    gain.connect(audioContext.destination)

    const first = audioContext.createOscillator()
    first.type = 'sine'
    first.frequency.setValueAtTime(880, start)
    first.connect(gain)
    first.start(start)
    first.stop(start + 0.18)

    const second = audioContext.createOscillator()
    second.type = 'sine'
    second.frequency.setValueAtTime(660, start + 0.14)
    second.connect(gain)
    second.start(start + 0.14)
    second.stop(start + 0.36)
  } catch {
    // 浏览器禁止播放时静默失败。
  }
}
