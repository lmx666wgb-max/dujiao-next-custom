import { getImageUrl } from './image'

const SITE_ICON_LINK_ID = 'site-favicon'
const SITE_ICON_STORAGE_KEY = 'dujiao_site_icon'
const DEFAULT_SITE_ICON = '/favicon.ico'

export function resolveSiteIconHref(value: unknown): string {
  const icon = String(value || '').trim()
  return icon ? getImageUrl(icon) : DEFAULT_SITE_ICON
}

export function applySiteIcon(value: unknown) {
  let link = document.getElementById(SITE_ICON_LINK_ID) as HTMLLinkElement | null
  if (!link) {
    link = document.createElement('link')
    link.id = SITE_ICON_LINK_ID
    link.rel = 'icon'
    document.head.appendChild(link)
  }
  const href = resolveSiteIconHref(value)
  if (link.getAttribute('href') !== href) {
    link.setAttribute('href', href)
  }
  try {
    if (String(value || '').trim()) {
      localStorage.setItem(SITE_ICON_STORAGE_KEY, href)
    } else {
      localStorage.removeItem(SITE_ICON_STORAGE_KEY)
    }
  } catch (e) {}
}
