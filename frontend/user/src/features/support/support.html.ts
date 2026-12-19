import DOMPurify from 'dompurify'

const ALLOWED_TAGS = [
  'p', 'br', 'strong', 'b', 'em', 'i', 'u', 's', 'del', 'ins',
  'ul', 'ol', 'li', 'blockquote', 'code', 'pre', 'a', 'span',
]

let hookInstalled = false

function installHook(): void {
  if (hookInstalled) return
  hookInstalled = true
  DOMPurify.addHook('afterSanitizeAttributes', (node) => {
    if (node.tagName !== 'A') return
    const href = String(node.getAttribute('href') || '').trim()
    if (!/^(?:https?:|mailto:)/i.test(href)) {
      node.removeAttribute('href')
      return
    }
    node.setAttribute('target', '_blank')
    node.setAttribute('rel', 'noopener noreferrer nofollow')
  })
}

function hasVisibleContent(html: string): boolean {
  if (!html) return false
  const container = document.createElement('div')
  container.innerHTML = html
  return String(container.textContent || '').replace(/\u00a0/g, ' ').trim().length > 0
}

/**
 * 仅用于清洗 Libredesk 客服回复的 HTML 消息（content_type=html）。
 * 纯文本消息不要走这里，避免把用户输入的 <p> 当成标签解析。
 */
export function sanitizeSupportHtml(raw: string): string {
  const source = String(raw || '').trim()
  if (!source) return ''
  installHook()
  const clean = DOMPurify.sanitize(source, {
    ALLOWED_TAGS,
    ALLOWED_ATTR: ['href', 'title'],
    ALLOW_DATA_ATTR: false,
    FORBID_TAGS: ['script', 'style', 'iframe', 'object', 'embed', 'form', 'input', 'img', 'svg', 'math'],
    FORBID_ATTR: ['style', 'class', 'id', 'onerror', 'onclick', 'onload'],
    ALLOWED_URI_REGEXP: /^(?:https?:|mailto:)/i,
  })
  return hasVisibleContent(clean) ? clean : ''
}